package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/CLAOJ/claoj/models"
)

// PairSide is one contestant on one problem and language: all their attempts.
// The compared source is the best attempt (highest points, then lowest ID), as in RunContestMoss.
type PairSide struct {
	Username    string
	Submissions []ReviewSubmission
}

// PairDeep is the deep check of one compare50 pair. Advisory only.
type PairDeep struct {
	Verdict    string   `json:"verdict"`
	Confidence float64  `json:"confidence"`
	Shared     string   `json:"shared"`
	Reasons    []string `json:"reasons"`
	Small      float64  `json:"overlap_small"`
	Large      float64  `json:"overlap_large"`
}

var pairDeepVerdicts = map[string]bool{"copied": true, "standard_approach": true, "independent": true, "unclear": true}

// pairDeepEffort is the reasoning effort of the deep check: few pairs, highest stakes.
const pairDeepEffort = "max"

// pairDeepBudgetReason is the reason recorded for a pair the deep pass did not check in time.
const pairDeepBudgetReason = "not checked: time budget"

// DeepCheckPairs adds a "deep" field to the pairs of llm.json in reportDir that have
// evidence (verdict likely_copied or unclear, or a match of at least 50% in results.json).
// subs holds the contestants of p in one language, keyed by SubmissionFolder(username).
// Calls run in parallel; a failed call or reply is recorded as verdict "error". Once ctx is
// done, pairs not yet started, and calls cut off by it, are recorded as "error" with the
// time-budget reason. Every checked pair gets its overlap, error or not.
func DeepCheckPairs(ctx context.Context, rv Reviewer, reportDir string, p models.Problem, subs map[string]PairSide) error {
	llmPath := filepath.Join(reportDir, "llm.json")
	raw, err := os.ReadFile(llmPath)
	if err != nil {
		return err
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return fmt.Errorf("llm.json: %w", err)
	}
	var wire struct {
		Pairs []map[string]any `json:"pairs"` // written back with "deep" set
	}
	if err := json.Unmarshal(raw, &wire); err != nil {
		return fmt.Errorf("llm.json: %w", err)
	}
	var read struct {
		Pairs []struct {
			Match   int    `json:"match"`
			A       string `json:"a"`
			B       string `json:"b"`
			Verdict string `json:"verdict"`
		} `json:"pairs"`
	}
	if err := json.Unmarshal(raw, &read); err != nil {
		return fmt.Errorf("llm.json: %w", err)
	}
	pct := map[int][2]float64{}
	var results struct {
		Pairs []struct {
			Match int     `json:"match"`
			PctA  float64 `json:"pct_a"`
			PctB  float64 `json:"pct_b"`
		} `json:"pairs"`
	}
	if b, err := os.ReadFile(filepath.Join(reportDir, "results.json")); err == nil {
		if err := json.Unmarshal(b, &results); err != nil {
			return fmt.Errorf("results.json: %w", err)
		}
		for _, r := range results.Pairs {
			pct[r.Match] = [2]float64{r.PctA, r.PctB}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	type job struct {
		idx          int
		a, b         PairSide
		srcA, srcB   ReviewSubmission
		small, large float64
	}
	var jobs []job
	for i, m := range read.Pairs {
		pc := pct[m.Match]
		if m.Verdict != "likely_copied" && m.Verdict != "unclear" && pc[0] < 50 && pc[1] < 50 {
			continue
		}
		ka, kb := sideKey(m.A, subs), sideKey(m.B, subs)
		if ka == "" || kb == "" || ka == kb {
			continue
		}
		a, b := subs[ka], subs[kb]
		sa, okA := bestAttempt(a)
		sb, okB := bestAttempt(b)
		if !okA || !okB {
			continue
		}
		small, large := Overlap(ShapeOf(sa.Source), ShapeOf(sb.Source))
		jobs = append(jobs, job{idx: i, a: a, b: b, srcA: sa, srcB: sb, small: small, large: large})
	}
	if len(jobs) == 0 {
		return nil
	}

	system := fmt.Sprintf(pairDeepSystem, reviewLanguage())
	maxChars := reviewMaxChars()
	deeps := make([]PairDeep, len(jobs))
	var wg sync.WaitGroup
	sem := make(chan struct{}, aiGenWorkers)
	for k, j := range jobs {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			d := PairDeep{Verdict: "error", Reasons: []string{pairDeepBudgetReason}}
			if ctx.Err() == nil {
				d = deepOne(ctx, rv, system, deepPrompt(p, j.a, j.b, j.srcA, j.srcB, j.small, j.large, maxChars))
			}
			d.Small, d.Large = j.small, j.large
			deeps[k] = d
		}()
	}
	wg.Wait()

	for k, j := range jobs {
		wire.Pairs[j.idx]["deep"] = deeps[k]
	}
	pairsRaw, err := json.Marshal(wire.Pairs)
	if err != nil {
		return err
	}
	top["pairs"] = pairsRaw
	out, err := json.Marshal(top)
	if err != nil {
		return err
	}
	return os.WriteFile(llmPath, out, 0o644)
}

// sideKey finds the subs key among the components of an llm.json path, from the end
// (the path ends in the folder or in main.<ext>). "" when none matches.
func sideKey(path string, subs map[string]PairSide) string {
	parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' })
	for i := len(parts) - 1; i >= 0; i-- {
		if _, ok := subs[parts[i]]; ok {
			return parts[i]
		}
	}
	return ""
}

// bestAttempt is the attempt compare50 compared: highest points, then lowest ID.
func bestAttempt(side PairSide) (ReviewSubmission, bool) {
	var best ReviewSubmission
	ok := false
	for _, s := range side.Submissions {
		if !ok || s.Points > best.Points || (s.Points == best.Points && s.ID < best.ID) {
			best, ok = s, true
		}
	}
	return best, ok
}

// deepOne makes one call and parses its reply. It returns verdict "error" with the reason
// on failure (the time-budget reason when ctx is done). The overlap is not set here; the caller fills it.
func deepOne(ctx context.Context, rv Reviewer, system, user string) PairDeep {
	msgs := []ChatMessage{{Role: "system", Content: system}, {Role: "user", Content: user}}
	var reply ChatReply
	var err error
	if er, ok := rv.(EffortReviewer); ok {
		reply, err = er.CompleteEffort(ctx, msgs, pairDeepEffort)
	} else {
		reply, err = rv.Complete(ctx, msgs)
	}
	if err == nil {
		var d PairDeep
		d, err = parsePairDeep(reply.Content)
		if err == nil {
			return d
		}
	}
	if ctx.Err() != nil {
		return PairDeep{Verdict: "error", Reasons: []string{pairDeepBudgetReason}}
	}
	return PairDeep{Verdict: "error", Reasons: []string{aiGenClip(err.Error(), 200)}}
}

func parsePairDeep(raw string) (PairDeep, error) {
	var wire struct {
		Verdict    string   `json:"verdict"`
		Confidence float64  `json:"confidence"`
		Shared     string   `json:"shared"`
		Reasons    []string `json:"reasons"`
	}
	if err := json.Unmarshal([]byte(aiGenExtractCode(raw)), &wire); err != nil {
		return PairDeep{}, fmt.Errorf("bad JSON: %w", err)
	}
	if !pairDeepVerdicts[wire.Verdict] {
		return PairDeep{}, fmt.Errorf("unknown verdict %q", wire.Verdict)
	}
	return PairDeep{Verdict: wire.Verdict, Confidence: wire.Confidence, Shared: wire.Shared, Reasons: wire.Reasons}, nil
}

// deepPrompt is the user message: the statement, the overlap, who came first, each side's
// attempts and both compared sources. Sources are cut only beyond half of maxChars each.
func deepPrompt(p models.Problem, a, b PairSide, srcA, srcB ReviewSubmission, small, large float64, maxChars int) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# PROBLEM %s — %s (%g pts, %g s, %d KB)\n\n%s\n\n", p.Code, p.Name, p.Points, p.TimeLimit, p.MemoryLimit, p.Description)

	fmt.Fprintf(&sb, "## OVERLAP\nOverlap small=%s large=%s (identifiers ignored; small = share of the smaller program, large = share of the larger one).\n",
		pctStr(small), pctStr(large))
	firstA, firstB := firstAttempt(a), firstAttempt(b)
	if firstA.Date.After(firstB.Date) {
		fmt.Fprintf(&sb, "%s submitted first (%s); %s followed %s later.\n\n",
			b.Username, firstB.Date.UTC().Format(time.RFC3339), a.Username, firstA.Date.Sub(firstB.Date).Round(time.Minute))
	} else {
		fmt.Fprintf(&sb, "%s submitted first (%s); %s followed %s later.\n\n",
			a.Username, firstA.Date.UTC().Format(time.RFC3339), b.Username, firstB.Date.Sub(firstA.Date).Round(time.Minute))
	}

	writeSide := func(side PairSide, compared ReviewSubmission) {
		fmt.Fprintf(&sb, "## CONTESTANT %s\nAttempts on this problem (time, verdict, lines):\n", side.Username)
		for _, s := range sortedSubs(side.Submissions) {
			fmt.Fprintf(&sb, "- #%d %s, %s, %s, %d lines\n", s.ID, s.Date.UTC().Format(time.RFC3339), s.Result, s.Language, strings.Count(s.Source, "\n")+1)
		}
		sb.WriteString("\n" + fenceSource(fmt.Sprintf("#### Compared source: #%d", compared.ID), clipSource(compared.Source, maxChars/2)) + "\n\n")
	}
	writeSide(a, srcA)
	writeSide(b, srcB)
	return sb.String()
}

func firstAttempt(side PairSide) ReviewSubmission { return sortedSubs(side.Submissions)[0] }

func clipSource(src string, n int) string {
	if len(src) <= n {
		return src
	}
	return src[:n] + "\n... (truncated)"
}
