package compression

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestLiteEngine_NormalizesWhitespace(t *testing.T) {
	in := "a   b\n\n\n\nc\t\t d"
	got := LiteEngine{}.Compress(in, ModeLite)
	assert.Equal(t, "a b\n\nc d", got)
}

func TestRuleEngine_StandardRewritesVerbosePhrases(t *testing.T) {
	in := "In order to proceed, we need to utilize the API. Basically it works."
	got := RuleEngine{}.Compress(in, ModeStandard)
	assert.Contains(t, got, "to proceed")
	assert.Contains(t, got, "use the API")
	assert.NotContains(t, got, "utilize")
	assert.NotContains(t, got, "in order to")
	assert.NotContains(t, got, "Basically")
	assert.Less(t, len(got), len(in))
}

func TestRuleEngine_AggressiveDedupsConsecutiveLines(t *testing.T) {
	in := "do the thing\ndo the thing\nthen more\nthen more\nthen more\nunique"
	got := RuleEngine{}.Compress(in, ModeAggressive)
	assert.Equal(t, "do the thing\nthen more\nunique", got)
}

func TestRuleEngine_PreservesCJK(t *testing.T) {
	in := "你好   世界\t\t在 这里"
	got := RuleEngine{}.Compress(in, ModeStandard)
	// CJK has no English verbose phrases; only whitespace normalization applies
	assert.Equal(t, "你好 世界 在 这里", got)
}

func TestRewriteRequestBody_OpenAIStringContent(t *testing.T) {
	body := []byte(`{"model":"gpt-4","messages":[` +
		`{"role":"system","content":"You are helpful. Basically, in order to proceed, utilize the tool."},` +
		`{"role":"user","content":"Hello   world"}]}`)

	out, st, err := RewriteRequestBody(body, RuleEngine{}, Options{Mode: ModeStandard})
	require.NoError(t, err)

	sys := gjson.GetBytes(out, "messages.0.content").String()
	assert.NotContains(t, sys, "utilize")
	assert.NotContains(t, sys, "in order to")
	assert.Contains(t, sys, "use the tool")
	assert.NotContains(t, sys, "Basically")

	usr := gjson.GetBytes(out, "messages.1.content").String()
	assert.Equal(t, "Hello world", usr)

	assert.Greater(t, st.SavedChars, 0)
	assert.Greater(t, st.SavedPercent, 0.0)
	assert.GreaterOrEqual(t, st.FieldsTouched, 1)
	assert.Equal(t, "rule", st.Engine)
	assert.Equal(t, ModeStandard, st.Mode)
	// model + non-text fields preserved
	assert.Equal(t, "gpt-4", gjson.GetBytes(out, "model").String())
}

func TestRewriteRequestBody_OpenAIMultimodalArrayContent(t *testing.T) {
	body := []byte(`{"messages":[{"role":"user","content":[` +
		`{"type":"text","text":"Please note that we need to utilize the API."},` +
		`{"type":"image_url","image_url":{"url":"https://x/y.png"}}]}]}`)

	out, _, err := RewriteRequestBody(body, RuleEngine{}, Options{Mode: ModeStandard})
	require.NoError(t, err)

	txt := gjson.GetBytes(out, "messages.0.content.0.text").String()
	assert.NotContains(t, txt, "utilize")
	assert.Contains(t, txt, "use the API")
	// image part untouched
	assert.Equal(t, "https://x/y.png",
		gjson.GetBytes(out, "messages.0.content.1.image_url.url").String())
}

func TestRewriteRequestBody_AnthropicShape(t *testing.T) {
	body := []byte(`{"system":"You are basically helpful.",` +
		`"messages":[{"role":"user","content":[{"type":"text","text":"In order to test"}]}]}`)

	out, _, err := RewriteRequestBody(body, RuleEngine{}, Options{Mode: ModeStandard})
	require.NoError(t, err)

	assert.NotContains(t, gjson.GetBytes(out, "system").String(), "basically")
	txt := gjson.GetBytes(out, "messages.0.content.0.text").String()
	assert.Contains(t, txt, "to test")
	assert.NotContains(t, txt, "In order to")
}

func TestRewriteRequestBody_PreservesCodeBlocks(t *testing.T) {
	content := "Explain:\n```go\nfunc in order to() {}\n```\nBasically done."
	body, err := json.Marshal(map[string]any{
		"messages": []map[string]any{
			{"role": "user", "content": content},
		},
	})
	require.NoError(t, err)

	out, _, err := RewriteRequestBody(body, RuleEngine{}, Options{Mode: ModeStandard})
	require.NoError(t, err)

	got := gjson.GetBytes(out, "messages.0.content").String()
	// fenced code untouched
	assert.Contains(t, got, "func in order to() {}")
	// prose filler removed
	assert.NotContains(t, got, "Basically")
}

func TestRewriteRequestBody_ModeOffReturnsBodyUnchanged(t *testing.T) {
	body := []byte(`{"messages":[{"role":"user","content":"utilize basically"}]}`)
	out, st, err := RewriteRequestBody(body, RuleEngine{}, Options{Mode: ModeOff})
	require.NoError(t, err)
	assert.Equal(t, body, out)
	assert.Equal(t, 0, st.FieldsTouched)
	assert.Equal(t, 0, st.SavedChars)
}

func TestRewriteRequestBody_NilEngineIsNoOp(t *testing.T) {
	body := []byte(`{"messages":[{"role":"user","content":"x"}]}`)
	out, st, err := RewriteRequestBody(body, nil, Options{Mode: ModeStandard})
	require.NoError(t, err)
	assert.Equal(t, body, out)
	assert.Equal(t, 0, st.FieldsTouched)
}

func TestRewriteRequestBody_InvalidJSONReturnsError(t *testing.T) {
	body := []byte(`{not json`)
	out, _, err := RewriteRequestBody(body, RuleEngine{}, Options{Mode: ModeStandard})
	require.Error(t, err)
	assert.Equal(t, body, out)
}

func TestRewriteRequestBody_UnknownShapePassesThrough(t *testing.T) {
	body := []byte(`{"foo":"bar","baz":[1,2,3]}`)
	out, st, err := RewriteRequestBody(body, RuleEngine{}, Options{Mode: ModeStandard})
	require.NoError(t, err)
	assert.Equal(t, body, out)
	assert.Equal(t, 0, st.FieldsTouched)
}

func TestRewriteRequestBody_LiteEngineOnlyNormalizes(t *testing.T) {
	body := []byte(`{"messages":[{"role":"user","content":"hello   world"}]}`)
	out, _, err := RewriteRequestBody(body, LiteEngine{}, Options{Mode: ModeLite})
	require.NoError(t, err)
	assert.Equal(t, "hello world",
		gjson.GetBytes(out, "messages.0.content").String())
}

func TestOptions_WithDefaults(t *testing.T) {
	o := Options{}.WithDefaults()
	assert.Equal(t, ModeStandard, o.Mode)
	assert.Equal(t, 200_000, o.MaxInputChars)

	o2 := Options{Mode: ModeAggressive, MaxInputChars: 50}.WithDefaults()
	assert.Equal(t, ModeAggressive, o2.Mode)
	assert.Equal(t, 50, o2.MaxInputChars)
}

func TestRewriteRequestBody_MaxInputCharsSkipsOversizedField(t *testing.T) {
	big := "utilize basically " 
	for len(big) < 100 {
		big += "utilize basically "
	}
	body := []byte(`{"messages":[{"role":"user","content":"` + big + `"}]}`)
	out, st, err := RewriteRequestBody(body, RuleEngine{},
		Options{Mode: ModeStandard, MaxInputChars: 10})
	require.NoError(t, err)
	// oversized field untouched
	assert.Contains(t, gjson.GetBytes(out, "messages.0.content").String(), "utilize")
	assert.Equal(t, 0, st.FieldsTouched)
}
