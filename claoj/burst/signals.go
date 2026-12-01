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

var aiInputGuard = regexp.MustCompile(`if\s*\(\s*!\s*\(\s*cin\s*>>|if\s*\(\s*cin\s*>>`)

// AIFingerprint matches the ChatGPT-style input guard with per-header includes.
func AIFingerprint(src string) bool {
	return aiInputGuard.MatchString(src) &&
		strings.Contains(src, "<iostream>") && !strings.Contains(src, "bits/stdc++")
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
