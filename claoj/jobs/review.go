package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
)

// ReviewEvidence is one cited finding. Submissions holds the IDs it cites.
type ReviewEvidence struct {
	Kind        string `json:"kind"`
	Text        string `json:"text"`
	Submissions []uint `json:"submissions"`
}

// ReviewProblem is the model's ownership call on one submission.
type ReviewProblem struct {
	Submission uint   `json:"submission"`
	Verdict    string `json:"verdict"`
}

// Review is the validated verdict of one contest review. Advisory only.
type Review struct {
	Verdict         string           `json:"verdict"`
	Summary         string           `json:"summary"`
	Evidence        []ReviewEvidence `json:"evidence"`
	Problems        []ReviewProblem  `json:"problems,omitempty"`
	Note            string           `json:"note,omitempty"`
	ReasoningTokens int              `json:"reasoning_tokens"`
}

// reviewVerdicts are the only verdicts the model may give. "error" and
// "not_reviewed" are set by our code, never taken from the model.
var reviewVerdicts = map[string]bool{"clean": true, "suspicious": true, "likely_cheat": true}

var reviewProblemVerdicts = map[string]bool{"own": true, "unclear": true, "not_own": true}

// ParseReview decodes a model reply into a Review. Evidence items that fail to
// decode or cite any ID outside allowed are dropped; a likely_cheat left with
// fewer than two items is downgraded to suspicious.
func ParseReview(raw string, allowed map[uint]bool) (Review, error) {
	var wire struct {
		Verdict  string            `json:"verdict"`
		Summary  string            `json:"summary"`
		Evidence []json.RawMessage `json:"evidence"`
		Problems []ReviewProblem   `json:"problems"`
	}
	if err := json.Unmarshal([]byte(aiGenExtractCode(raw)), &wire); err != nil {
		return Review{}, fmt.Errorf("bad JSON: %w", err)
	}
	if !reviewVerdicts[wire.Verdict] {
		return Review{}, fmt.Errorf("unknown verdict %q", wire.Verdict)
	}
	rev := Review{Verdict: wire.Verdict, Summary: wire.Summary}
	for _, item := range wire.Evidence {
		var ev ReviewEvidence
		if json.Unmarshal(item, &ev) != nil || len(ev.Submissions) == 0 {
			continue
		}
		if slices.ContainsFunc(ev.Submissions, func(id uint) bool { return !allowed[id] }) {
			continue
		}
		rev.Evidence = append(rev.Evidence, ev)
	}
	if rev.Verdict == "likely_cheat" && len(rev.Evidence) < 2 {
		rev.Verdict = "suspicious"
	}
	for _, p := range wire.Problems {
		if allowed[p.Submission] && reviewProblemVerdicts[p.Verdict] {
			rev.Problems = append(rev.Problems, p)
		}
	}
	return rev, nil
}

// RunReview asks rv for a review. A reply that fails ParseReview is sent back
// once for JSON only; a second failure, or any call error, gives an "error" verdict.
func RunReview(ctx context.Context, rv Reviewer, system, user string, allowed map[uint]bool) Review {
	msgs := []ChatMessage{{Role: "system", Content: system}, {Role: "user", Content: user}}
	reply, err := rv.Complete(ctx, msgs)
	if err != nil {
		return Review{Verdict: "error", Note: aiGenClip(err.Error(), 200)}
	}
	tokens := reply.ReasoningTokens
	rev, perr := ParseReview(reply.Content, allowed)
	if perr != nil {
		msgs = append(msgs,
			ChatMessage{Role: "assistant", Content: reply.Content},
			ChatMessage{Role: "user", Content: "Invalid JSON: " + perr.Error() + ". Reply with the JSON object only, no other text."})
		reply, err = rv.Complete(ctx, msgs)
		if err != nil {
			return Review{Verdict: "error", Note: aiGenClip(err.Error(), 200), ReasoningTokens: tokens}
		}
		tokens += reply.ReasoningTokens
		rev, perr = ParseReview(reply.Content, allowed)
		if perr != nil {
			return Review{Verdict: "error", Note: aiGenClip("bad reply: "+perr.Error(), 200), ReasoningTokens: tokens}
		}
	}
	rev.ReasoningTokens = tokens
	return rev
}

// reviewLanguage is the language the review summary is written in.
func reviewLanguage() string {
	if lang := os.Getenv("COMPARE50_LLM_LANGUAGE"); lang != "" {
		return lang
	}
	return "English"
}
