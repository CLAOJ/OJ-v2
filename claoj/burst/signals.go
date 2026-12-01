package burst

import (
	"math"
	"regexp"
	"strings"
)

// Weights only sort the review queue; fingerprints and lifetime share lead.
const (
	weightFingerprint = 3.0
	weightLifetime    = 2.0
	weightCascade     = 1.0
	weightHardness    = 1.0
	weightBlank       = 0.5
)

// aiMarkers are C++ style markers, each with the log-odds it adds when present
// or absent: AI = the 74 LLM references in plagiarism_ai_reference plus 27
// confirmed AI ACs, human = 7,137 C++ ACs from before 2023 (pre-ChatGPT).
// Fitted 2026-12-02, each capped at +-3 so no marker decides alone.
var aiMarkers = []struct {
	name            string
	re              *regexp.Regexp // nil: computed in aiFeatures
	present, absent float64
}{
	{"cin_guard", regexp.MustCompile(`if\s*\(\s*!\s*\(\s*cin\s*>>|if\s*\(\s*cin\s*>>`), 3.00, -0.37},
	{"tie_nullptr", regexp.MustCompile(`cin\.tie\(\s*nullptr\s*\)`), 3.00, -0.93},
	{"size_t", regexp.MustCompile(`\bsize_t\b`), 3.00, -0.13},
	{"vector_ll", regexp.MustCompile(`vector<long long>`), 3.00, -0.28},
	{"auto_bind", regexp.MustCompile(`auto\s*&?\s*\[`), 2.79, -0.04},
	{"const_ref", regexp.MustCompile(`const\s+(auto|vector<[^>]+>|string)\s*&`), 1.96, -0.04},
	{"constexpr", regexp.MustCompile(`\bconstexpr\b`), 1.75, -0.02},
	{"ULL", regexp.MustCompile(`\d(ULL|LL)\b`), 1.64, -0.27},
	{"spaced_ops", nil, 1.46, -0.35},
	{"sync_false", regexp.MustCompile(`sync_with_stdio\(\s*false\s*\)`), 1.45, -0.86},
	{"emplace", regexp.MustCompile(`emplace_back`), 1.16, -0.02},
	{"nl_char", regexp.MustCompile(`<<\s*'\\n'`), 1.16, -0.80},
	{"many_headers", nil, 1.03, -0.09},
	{"long_long_decl", regexp.MustCompile(`\blong long\s+\w+\s*[=;,]`), 0.94, -0.67},
	{"preinc_loop", regexp.MustCompile(`for\s*\([^;]*;[^;]*;\s*\+\+\w+\s*\)`), 0.90, -0.49},
	{"iostream", regexp.MustCompile(`#include\s*<iostream>`), 0.57, -0.17},
	{"four_space", nil, 0.57, -2.74},
	{"eng_comment", regexp.MustCompile(`//\s*[A-Z][a-z]+ `), 0.56, -0.04},
	{"long_names", nil, 0.16, -2.12},
	{"bits", regexp.MustCompile(`bits/stdc\+\+`), -0.21, 0.66},
	{"endl", regexp.MustCompile(`\bendl\b`), -0.80, 0.06},
	{"postinc_loop", regexp.MustCompile(`for\s*\([^;]*;[^;]*;\s*\w+\+\+\s*\)`), -1.30, 0.92},
	{"freopen", regexp.MustCompile(`freopen`), -1.92, 0.27},
	{"int_main_alt", regexp.MustCompile(`int32_t\s+main|signed\s+main`), -2.31, 0.09},
	{"tie_0", regexp.MustCompile(`cin\.tie\(\s*(0|NULL)\s*\)`), -2.81, 0.99},
	{"sync_0", regexp.MustCompile(`sync_with_stdio\(\s*0\s*\)`), -3.00, 0.70},
	{"define_ll", regexp.MustCompile(`#define\s+(ll|int)\b|typedef\s+long\s+long`), -3.00, 0.38},
	{"macro_fn", regexp.MustCompile(`#define\s+\w+\s*\(`), -3.00, 0.43},
	{"tabs", nil, -3.00, 0.29},
}

// aiThreshold flags 0.5% of pre-2023 human ACs; it caught 62% of the LLM
// references and 93% of the confirmed AI ACs.
const aiThreshold = 7.0

var (
	includeRe   = regexp.MustCompile(`#include`)
	spacedStrip = regexp.MustCompile(`#include.*|".*?"|'.*?'|->|\w\.\w`)
	tightOp     = regexp.MustCompile(`\w(=|<|\+|-|\*)\w`)
	lowerIdent  = regexp.MustCompile(`\b[a-z_][a-z_0-9]*\b`)
)

func aiFeatures(src string) map[string]bool {
	f := map[string]bool{}
	for _, m := range aiMarkers {
		if m.re != nil {
			f[m.name] = m.re.MatchString(src)
		}
	}
	fourSpace, indented := true, false
	for _, l := range strings.Split(src, "\n") {
		if strings.TrimSpace(l) == "" {
			continue
		}
		if strings.HasPrefix(l, "\t") {
			f["tabs"] = true
		}
		if strings.HasPrefix(l, " ") {
			indented = true
			if (len(l)-len(strings.TrimLeft(l, " ")))%4 != 0 {
				fourSpace = false
			}
		}
	}
	f["four_space"] = indented && fourSpace && !f["tabs"]
	f["spaced_ops"] = !tightOp.MatchString(spacedStrip.ReplaceAllString(src, "")) && strings.Contains(src, " = ")
	f["many_headers"] = len(includeRe.FindAllStringIndex(src, -1)) >= 3 && !f["bits"]
	seen, long := map[string]bool{}, 0
	for _, id := range lowerIdent.FindAllString(src, -1) {
		if !seen[id] && len(id) >= 6 && !strings.Contains(id, "_") {
			long++
		}
		seen[id] = true
	}
	f["long_names"] = long >= 4
	return f
}

// AIScore sums the marker log-odds for a C++ source.
func AIScore(src string) float64 {
	f := aiFeatures(strings.ReplaceAll(src, "\r", ""))
	score := 0.0
	for _, m := range aiMarkers {
		if f[m.name] {
			score += m.present
		} else {
			score += m.absent
		}
	}
	return score
}

// AIFingerprint reports C++ code whose style markers score as AI-written.
// Non-C++ code (no #include) never matches: the markers are C++-only.
func AIFingerprint(src string) bool {
	return includeRe.MatchString(src) && AIScore(src) > aiThreshold
}

// CascadeIndent matches pasted code whose lines keep indenting deeper.
func CascadeIndent(src string) bool {
	var indents []int
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		indents = append(indents, len(line)-len(strings.TrimLeft(line, " ")))
	}
	if len(indents) < 6 {
		return false
	}
	deeper := 0
	for i := 1; i < len(indents); i++ {
		if indents[i] > indents[i-1] {
			deeper++
		}
	}
	return float64(deeper)/float64(len(indents)-1) > 0.6
}

// IsBlankTemplate reports an untouched language template.
func IsBlankTemplate(src, template string) bool {
	return strings.TrimSpace(src) == strings.TrimSpace(template)
}

type Signals struct {
	Problems         int     `json:"problems"`
	LifetimeShare    float64 `json:"lifetime_share"`
	HardnessJump     bool    `json:"hardness_jump"`
	FingerprintShare float64 `json:"fingerprint_share"`
	CascadeIndent    int     `json:"cascade_indent"`
	BlankTemplates   int     `json:"blank_templates"`
}

func ScoreOf(s Signals) float64 {
	hardness := 0.0
	if s.HardnessJump {
		hardness = 1
	}
	return weightFingerprint*s.FingerprintShare +
		weightLifetime*s.LifetimeShare +
		weightCascade*math.Min(1, float64(s.CascadeIndent)/5) +
		weightHardness*hardness +
		weightBlank*math.Min(1, float64(s.BlankTemplates)/3)
}
