// Package compression provides transparent, format-aware prompt compression
// for the TOPGO Gateway. It is the Go-native counterpart to OmniRoute's
// compression pipeline (RTK / Caveman / LLMLingua-2), exposed as a pluggable
// Engine interface so heavier ML-based engines (e.g. an ONNX-backed
// LLMLingua-2 engine) can be added later without touching call sites.
//
// Design goals:
//   - Zero coupling to ent/wire/gateway internals: call sites hand over a raw
//     request body []byte and receive a rewritten []byte back.
//   - Format-aware: understands OpenAI Chat Completions (messages[].content),
//     OpenAI Responses (input[].content[].{text,input_text}, top-level
//     instructions), and Anthropic Messages (messages[].content[].text,
//     top-level system string/array). Any other JSON is passed through intact.
//   - Idempotent and side-effect free; safe for concurrent use.
//
// Integration point — call RewriteRequestBody at the top of the gateway
// ingress, before json.Unmarshal of the request:
//
//	if comp != nil {
//	    var st compression.Stats
//	    body, st, _ = compression.RewriteRequestBody(body, comp, compression.Options{Mode: compression.ModeStandard})
//	    _ = st // -> usage log / telemetry
//	}
package compression

import (
	"encoding/json"
	"fmt"

	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
)

// Mode controls how aggressively an Engine compresses text.
type Mode string

const (
	ModeOff        Mode = "off"        // no compression
	ModeLite       Mode = "lite"       // whitespace / separator trim only, ~10-15%
	ModeStandard   Mode = "standard"   // rule-based prose compression, ~30-50%
	ModeAggressive Mode = "aggressive" // rules + redundancy trimming, ~50-70%
)

// Options configures a compression pass. The zero value is NOT usable —
// always go through Options{}.WithDefaults() (RewriteRequestBody does this
// internally when Mode == "").
type Options struct {
	Mode Mode
	// CompressCode, when false (the default), leaves fenced ```code``` blocks
	// and inline `code` untouched. Set true to also run rules over code
	// (risky; intended for ModeAggressive experiments only).
	CompressCode bool
	// MaxInputChars caps compression of a single text field; fields larger
	// than this pass through unchanged. 0 => 200k. Guards against
	// pathological inputs.
	MaxInputChars int
}

// WithDefaults returns opts with sane defaults applied.
func (o Options) WithDefaults() Options {
	if o.Mode == "" {
		o.Mode = ModeStandard
	}
	if o.MaxInputChars == 0 {
		o.MaxInputChars = 200_000
	}
	return o
}

// Stats reports the aggregate result of a compression pass for observability.
type Stats struct {
	Engine       string `json:"engine"`
	Mode         Mode   `json:"mode"`
	InputChars   int    `json:"input_chars"`
	OutputChars  int    `json:"output_chars"`
	SavedChars   int    `json:"saved_chars"`
	SavedPercent float64`json:"saved_percent"`
	FieldsTouched int   `json:"fields_touched"`
}

func (s *Stats) record(in, out string) {
	s.InputChars += len(in)
	s.OutputChars += len(out)
	s.SavedChars += len(in) - len(out)
	s.FieldsTouched++
}

func (s *Stats) finalize() {
	if s.InputChars > 0 {
		s.SavedPercent = float64(s.SavedChars) / float64(s.InputChars) * 100
	}
}

// Engine compresses a single text value. Implementations must be safe for
// concurrent use. The mode is passed per-call so one engine can serve all
// modes (engines that do not distinguish modes simply ignore it).
type Engine interface {
	Name() string
	Compress(text string, mode Mode) string
}

// RewriteRequestBody parses body as JSON and compresses the text content of
// known chat request shapes. Unknown shapes are returned unchanged. The
// original key order and all non-text fields are preserved (point edits via
// sjson). On any parse error the original body is returned with a zero-value
// Stats and the error.
func RewriteRequestBody(body []byte, engine Engine, opts Options) ([]byte, Stats, error) {
	var st Stats
	if engine == nil || len(body) == 0 {
		return body, st, nil
	}
	opts = opts.WithDefaults()
	if opts.Mode == ModeOff {
		return body, st, nil
	}
	if !gjson.ValidBytes(body) {
		return body, st, fmt.Errorf("compression: invalid JSON body (%d bytes)", len(body))
	}
	st.Engine = engine.Name()
	st.Mode = opts.Mode

	// OpenAI Chat Completions / Anthropic Messages: messages[].content
	if gjson.GetBytes(body, "messages").Exists() {
		body = rewriteMessageArray(body, "messages", engine, opts, &st)
	}
	// OpenAI Responses: input[].content
	if gjson.GetBytes(body, "input").Exists() {
		body = rewriteMessageArray(body, "input", engine, opts, &st)
	}
	// OpenAI Responses top-level instructions (string).
	if v := gjson.GetBytes(body, "instructions"); v.Exists() && v.Type == gjson.String {
		body = rewriteScalar(body, "instructions", v.String(), engine, opts, &st)
	}
	// Anthropic top-level system: string OR array of {type:"text", text:"..."}.
	if v := gjson.GetBytes(body, "system"); v.Exists() {
		switch {
		case v.Type == gjson.String:
			body = rewriteScalar(body, "system", v.String(), engine, opts, &st)
		case v.IsArray():
			body = rewriteTextParts(body, "system", engine, opts, &st)
		}
	}

	st.finalize()
	return body, st, nil
}

// rewriteMessageArray walks `messages` or `input` and compresses each
// element's content. Content may be a plain string (OpenAI CC) or an array
// of parts (OpenAI multimodal / Anthropic).
func rewriteMessageArray(body []byte, arrPath string, engine Engine, opts Options, st *Stats) []byte {
	n := gjson.GetBytes(body, arrPath+".#").Int()
	for i := int64(0); i < n; i++ {
		contentPath := fmt.Sprintf("%s.%d.content", arrPath, i)
		content := gjson.GetBytes(body, contentPath)
		if !content.Exists() {
			continue
		}
		switch {
		case content.Type == gjson.String:
			body = rewriteScalar(body, contentPath, content.String(), engine, opts, st)
		case content.IsArray():
			body = rewriteTextParts(body, contentPath, engine, opts, st)
		}
	}
	return body
}

// rewriteTextParts walks an array of content parts and compresses the .text
// / .input_text / .text fields used by OpenAI and Anthropic part shapes.
func rewriteTextParts(body []byte, arrPath string, engine Engine, opts Options, st *Stats) []byte {
	n := gjson.GetBytes(body, arrPath+".#").Int()
	for i := int64(0); i < n; i++ {
		for _, key := range []string{"text", "input_text"} {
			p := fmt.Sprintf("%s.%d.%s", arrPath, i, key)
			v := gjson.GetBytes(body, p)
			if v.Exists() && v.Type == gjson.String {
				body = rewriteScalar(body, p, v.String(), engine, opts, st)
			}
		}
	}
	return body
}

// rewriteScalar compresses a single string field at path and writes it back.
func rewriteScalar(body []byte, path, in string, engine Engine, opts Options, st *Stats) []byte {
	out := compressField(in, engine, opts)
	if out == in {
		return body
	}
	if b, err := sjson.SetBytes(body, path, out); err == nil {
		st.record(in, out)
		return b
	}
	return body
}

// compressField applies per-field policy (size cap, code-block protection)
// then delegates to the engine.
func compressField(text string, engine Engine, opts Options) string {
	if text == "" {
		return text
	}
	if opts.MaxInputChars > 0 && len(text) > opts.MaxInputChars {
		return text
	}
	if !opts.CompressCode {
		return applyToProse(text, func(s string) string { return engine.Compress(s, opts.Mode) })
	}
	return engine.Compress(text, opts.Mode)
}

// applyToProse splits s on fenced code blocks (```...```) and applies fn only
// to the prose (non-code) segments, reassembling with fences intact. Inline
// `code` spans are left in place — they are part of prose but the engine is
// expected to be conservative around backticks.
func applyToProse(s string, fn func(string) string) string {
	if !containsFence(s) {
		return fn(s)
	}
	parts := splitFences(s)
	var b []byte
	for i, seg := range parts {
		if i%2 == 0 {
			b = append(b, fn(seg)...)
		} else {
			b = append(b, "```"...)
			b = append(b, seg...)
			b = append(b, "```"...)
		}
	}
	return string(b)
}

// DecodeRequest is a convenience helper for callers that want to inspect the
// (possibly compressed) body as a generic value before forwarding. It is
// optional and not used by RewriteRequestBody itself.
func DecodeRequest(body []byte) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, err
	}
	return m, nil
}
