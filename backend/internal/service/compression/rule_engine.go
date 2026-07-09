package compression

import (
	"regexp"
	"strings"
)

// ---------------------------------------------------------------------------
// Fence helpers (code-block protection). A "fence" is a ``` delimiter.
// ---------------------------------------------------------------------------

func containsFence(s string) bool {
	return strings.Contains(s, "```")
}

// splitFences splits s into alternating [prose, code, prose, code, ...]
// segments. The "```" delimiters are removed; callers re-add them. An
// unmatched trailing fence leaves the final segment as prose (lenient).
func splitFences(s string) []string {
	// strings.Split on "```" already yields alternating prose/code/prose...
	// when the fence count is even (balanced). For odd counts the last
	// segment is still returned; applyToProse treats even indices as prose.
	return strings.Split(s, "```")
}

// ---------------------------------------------------------------------------
// LiteEngine — whitespace / separator normalization only. Safe for all
// languages including CJK. Target: ~10-15% on verbose prompts.
// ---------------------------------------------------------------------------

// LiteEngine is the zero-dependency baseline compressor.
type LiteEngine struct{}

func (LiteEngine) Name() string { return "lite" }

func (LiteEngine) Compress(text string, _ Mode) string {
	return normalizeWhitespace(text)
}

// normalizeWhitespace collapses runs of spaces/tabs, trims trailing
// per-line space, and reduces 3+ blank lines to a single blank line.
// Newlines are preserved (they carry paragraph structure).
func normalizeWhitespace(s string) string {
	if s == "" {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, ln := range lines {
		// trim trailing whitespace; collapse internal runs of spaces/tabs
		ln = strings.TrimRight(ln, " \t\r")
		ln = collapseSpaces(ln)
		lines[i] = ln
	}
	out := strings.Join(lines, "\n")
	// collapse 3+ newlines to 2 (one blank line)
	for strings.Contains(out, "\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
	}
	return strings.TrimRight(out, "\n") + tailNewlines(s)
}

// tailNewlines preserves a single trailing newline if the original had one,
// so we don't change "ends with \n" semantics for tools that rely on it.
func tailNewlines(orig string) string {
	if strings.HasSuffix(orig, "\n") {
		return "\n"
	}
	return ""
}

var spaceRun = regexp.MustCompile(`[ \t]{2,}`)

func collapseSpaces(s string) string {
	return spaceRun.ReplaceAllString(s, " ")
}

// ---------------------------------------------------------------------------
// RuleEngine — Caveman-class rule-based prose compression. Applies a curated
// table of safe verbose→concise substitutions (English-focused; CJK falls
// through to whitespace normalization only). Target: ~30-50% (standard),
// ~50-70% (aggressive, adds redundancy trimming).
// ---------------------------------------------------------------------------

// RuleEngine is the rule-based compressor. The zero value is ready to use.
type RuleEngine struct{}

func (RuleEngine) Name() string { return "rule" }

func (e RuleEngine) Compress(text string, mode Mode) string {
	if text == "" {
		return text
	}
	out := normalizeWhitespace(text)
	if mode == ModeLite {
		return out
	}
	out = applyRules(out)
	out = normalizeWhitespace(out)
	if mode == ModeAggressive {
		out = trimRedundancy(out)
	}
	return out
}

type rule struct {
	re   *regexp.Regexp
	repl string
}

// ruleTable is compiled once at package init. Each entry rewrites a verbose
// phrase to a concise equivalent. Rules are case-insensitive and
// word-boundary anchored so "in order to" won't touch "border town".
// Deletion rules (repl == "") remove filler phrases.
var ruleTable = func() []rule {
	phrases := []struct {
		phrase string
		repl   string
	}{
		// verbose connectors / prepositions
		{"in order to", "to"},
		{"due to the fact that", "because"},
		{"owing to the fact that", "because"},
		{"in the event that", "if"},
		{"in spite of the fact that", "although"},
		{"regardless of the fact that", "although"},
		{"with regard to", "about"},
		{"with reference to", "about"},
		{"with respect to", "about"},
		{"in connection with", "about"},
		{"in relation to", "about"},
		{"in terms of", "for"},
		{"for the purpose of", "for"},
		{"for the reason that", "because"},
		{"by means of", "by"},
		{"by virtue of", "by"},
		{"in lieu of", "instead of"},
		{"in the absence of", "without"},
		{"prior to", "before"},
		{"subsequent to", "after"},
		{"in the vicinity of", "near"},
		{"as per", "per"},
		{"in accordance with", "per"},
		{"in light of", "given"},
		{"on behalf of", "for"},

		// filler openers (deleted)
		{"it is worth noting that", ""},
		{"it should be noted that", ""},
		{"it is important to note that", ""},
		{"please note that", ""},
		{"it goes without saying that", ""},
		{"needless to say", ""},
		{"as a matter of fact", ""},
		{"as previously mentioned", ""},
		{"as mentioned earlier", ""},
		{"as mentioned above", ""},
		{"in other words", ""},
		{"that is to say", ""},
		{"to put it another way", ""},
		{"in the process of", ""},

		// verbose quantifiers
		{"a large number of", "many"},
		{"a great deal of", "much"},
		{"a majority of", "most"},
		{"the majority of", "most"},
		{"a number of", "several"},
		{"an adequate number of", "enough"},
		{"in the near future", "soon"},
		{"at this point in time", "now"},
		{"at the present time", "now"},
		{"at this moment in time", "now"},
		{"until such time as", "until"},
		{"on a regular basis", "regularly"},
		{"on a daily basis", "daily"},
		{"on a weekly basis", "weekly"},

		// verbose verbs
		{"is able to", "can"},
		{"are able to", "can"},
		{"was able to", "could"},
		{"were able to", "could"},
		{"has the ability to", "can"},
		{"have the ability to", "can"},
		{"make a decision", "decide"},
		{"take into consideration", "consider"},
		{"give consideration to", "consider"},
		{"come to a conclusion", "conclude"},
		{"perform an analysis of", "analyze"},
		{"conduct an investigation of", "investigate"},
		{"bring to a conclusion", "finish"},
		{"make use of", "use"},
		{"take advantage of", "use"},

		// inflated vocabulary
		{"utilize", "use"},
		{"utilized", "used"},
		{"utilization", "use"},
		{"demonstrate", "show"},
		{"demonstrates", "shows"},
		{"approximately", "about"},
		{"facilitate", "help"},
		{"terminate", "end"},
		{"endeavor", "try"},
		{"ascertain", "learn"},
		{"initiate", "start"},
		{"remuneration", "pay"},
		{"subsequently", "then"},
		{"nevertheless", "but"},

		// weak intensifiers / hedges (deleted)
		{"basically", ""},
		{"essentially", ""},
		{"actually", ""},
		{"really", ""},
		{"very", ""},
		{"quite", ""},
		{"just", ""},
		{"currently", ""},
		{"presently", ""},
	}
	out := make([]rule, 0, len(phrases))
	for _, p := range phrases {
		// \b on CJK is harmless (no-op); English phrases are the real targets.
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(p.phrase) + `\b`)
		out = append(out, rule{re: re, repl: p.repl})
	}
	return out
}()

// applyRules runs the rule table over s. Deletion rules leave a single space
// in place of the phrase; a final normalizeWhitespace pass tidies up.
func applyRules(s string) string {
	for _, r := range ruleTable {
		if r.repl == "" {
			// delete phrase + collapse one adjacent space to avoid doubles
			s = r.re.ReplaceAllString(s, " ")
		} else {
			s = r.re.ReplaceAllString(s, r.repl)
		}
	}
	return s
}

// trimRedundancy is the aggressive-mode pass: drops empty lines and removes a
// line when it duplicates the previous non-blank line (case-insensitive,
// whitespace-normalized compare). Conservative — only exact-ish dupes.
func trimRedundancy(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	var prev string
	for _, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == "" {
			continue
		}
		fold := strings.ToLower(collapseSpaces(t))
		if fold == prev {
			continue
		}
		out = append(out, ln)
		prev = fold
	}
	return strings.Join(out, "\n")
}
