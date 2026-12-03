package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// deepFake answers every call with reply (or err) and records what it was asked.
type deepFake struct {
	mu      sync.Mutex
	reply   string
	err     error
	plain   int      // Complete calls
	efforts []string // CompleteEffort calls, by effort
	prompts []string // user message of every call
}

func (f *deepFake) answer() (ChatReply, error) {
	if f.err != nil {
		return ChatReply{}, f.err
	}
	return ChatReply{Content: f.reply}, nil
}

func (f *deepFake) Complete(_ context.Context, msgs []ChatMessage) (ChatReply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.plain++
	f.prompts = append(f.prompts, msgs[len(msgs)-1].Content)
	return f.answer()
}

func (f *deepFake) CompleteEffort(_ context.Context, msgs []ChatMessage, effort string) (ChatReply, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.efforts = append(f.efforts, effort)
	f.prompts = append(f.prompts, msgs[len(msgs)-1].Content)
	return f.answer()
}

func (f *deepFake) Model() string { return "fake" }

const deepStandardReply = `{"verdict":"standard_approach","confidence":0.8,"shared":"subtask-1 brute force","reasons":["both enumerate subsequences"]}`

// writeDeepFixture writes llm.json and results.json into dir.
func writeDeepFixture(t *testing.T, dir, llm, results string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "llm.json"), []byte(llm), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "results.json"), []byte(results), 0o644))
}

func deepSide(user string, subs ...ReviewSubmission) PairSide {
	return PairSide{Username: user, Submissions: subs}
}

func deepSub(id uint, src string, points float64, at time.Time) ReviewSubmission {
	return ReviewSubmission{ID: id, ProblemID: 1, ProblemCode: "knap", Language: "CPP17", Result: "AC",
		Points: points, Date: at, Source: src}
}

func readLLMPairs(t *testing.T, dir string) []map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "llm.json"))
	require.NoError(t, err)
	var doc struct {
		Pairs []map[string]any `json:"pairs"`
	}
	require.NoError(t, json.Unmarshal(raw, &doc))
	return doc.Pairs
}

var deepProblem = models.Problem{ID: 1, Code: "knap", Name: "Knapsack", Points: 100, TimeLimit: 1, MemoryLimit: 256000,
	Description: "Subtasks:\n\n| Subtask | Points | Constraints |\n|---|---|---|\n| 1 | 30 | N <= 10 |\n| 2 | 70 | N <= 2000 |"}

var deepT0 = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func TestDeepCheck_SelectsEvidencePairs(t *testing.T) {
	dir := t.TempDir()
	writeDeepFixture(t, dir,
		`{"model":"m","pairs":[
		  {"match":1,"a":"alice","b":"bob","verdict":"likely_copied"},
		  {"match":2,"a":"carol","b":"dave","verdict":"independent"},
		  {"match":3,"a":"alice","b":"carol","verdict":"independent"}]}`,
		`{"pairs":[
		  {"match":1,"pct_a":10,"pct_b":10},
		  {"match":2,"pct_a":60,"pct_b":10},
		  {"match":3,"pct_a":10,"pct_b":10}]}`)
	subs := map[string]PairSide{
		"alice": deepSide("alice", deepSub(1, "print(1)", 100, deepT0)),
		"bob":   deepSide("bob", deepSub(2, "print(2)", 100, deepT0.Add(time.Minute))),
		"carol": deepSide("carol", deepSub(3, "print(3)", 100, deepT0)),
		"dave":  deepSide("dave", deepSub(4, "print(4)", 100, deepT0)),
	}
	fake := &deepFake{reply: deepStandardReply}
	require.NoError(t, DeepCheckPairs(context.Background(), fake, dir, deepProblem, subs))

	pairs := readLLMPairs(t, dir)
	require.Len(t, pairs, 3)
	require.Contains(t, pairs[0], "deep")
	require.Contains(t, pairs[1], "deep")
	require.NotContains(t, pairs[2], "deep")
	require.Len(t, fake.efforts, 2)
}

func TestDeepCheck_PromptHasSubtasksAndOverlap(t *testing.T) {
	dir := t.TempDir()
	writeDeepFixture(t, dir,
		`{"model":"m","pairs":[{"match":1,"a":"alice","b":"bob","verdict":"likely_copied"}]}`,
		`{"pairs":[{"match":1,"pct_a":70,"pct_b":70}]}`)
	long := strings.Repeat("x := 1 // filler line\n", 1000)
	subs := map[string]PairSide{
		"alice": deepSide("alice", deepSub(1, long+"END_MARKER_ALICE", 100, deepT0)),
		"bob":   deepSide("bob", deepSub(2, long+"END_MARKER_BOB", 100, deepT0.Add(5*time.Minute))),
	}
	fake := &deepFake{reply: deepStandardReply}
	require.NoError(t, DeepCheckPairs(context.Background(), fake, dir, deepProblem, subs))

	require.Len(t, fake.prompts, 1)
	prompt := fake.prompts[0]
	require.Contains(t, prompt, "| 1 | 30 | N <= 10 |")
	require.Contains(t, prompt, "| 2 | 70 | N <= 2000 |")
	require.Contains(t, prompt, "Overlap small=")
	require.Contains(t, prompt, " large=")
	require.Contains(t, prompt, "END_MARKER_ALICE")
	require.Contains(t, prompt, "END_MARKER_BOB")
}

func TestDeepCheck_WritesDeepField(t *testing.T) {
	dir := t.TempDir()
	writeDeepFixture(t, dir,
		`{"model":"m","generated_at":"now","pairs":[{"match":1,"a":"alice","b":"bob","score":7.5,"verdict":"likely_copied","confidence":0.9,"reasons":["x"]}]}`,
		`{"pairs":[{"match":1,"pct_a":70,"pct_b":70}]}`)
	subs := map[string]PairSide{
		"alice": deepSide("alice", deepSub(1, "print(1)", 100, deepT0)),
		"bob":   deepSide("bob", deepSub(2, "print(1)", 100, deepT0.Add(time.Minute))),
	}
	require.NoError(t, DeepCheckPairs(context.Background(), &deepFake{reply: deepStandardReply}, dir, deepProblem, subs))

	pairs := readLLMPairs(t, dir)
	require.Len(t, pairs, 1)
	deep, ok := pairs[0]["deep"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "standard_approach", deep["verdict"])
	require.Equal(t, "subtask-1 brute force", deep["shared"])
	require.Equal(t, []any{"both enumerate subsequences"}, deep["reasons"])
	require.Contains(t, deep, "overlap_small")
	require.Contains(t, deep, "overlap_large")
	// Existing fields are kept as they were.
	require.Equal(t, "likely_copied", pairs[0]["verdict"])
	require.Equal(t, 7.5, pairs[0]["score"])
	require.Equal(t, 0.9, pairs[0]["confidence"])
	require.Equal(t, []any{"x"}, pairs[0]["reasons"])
	require.Equal(t, "alice", pairs[0]["a"])
	raw, err := os.ReadFile(filepath.Join(dir, "llm.json"))
	require.NoError(t, err)
	require.Contains(t, string(raw), `"model":"m"`)
	require.Contains(t, string(raw), `"generated_at":"now"`)
}

func TestDeepCheck_ErrorIsRecorded(t *testing.T) {
	dir := t.TempDir()
	writeDeepFixture(t, dir,
		`{"model":"m","pairs":[{"match":1,"a":"alice","b":"bob","verdict":"likely_copied"}]}`,
		`{"pairs":[{"match":1,"pct_a":70,"pct_b":70}]}`)
	subs := map[string]PairSide{
		"alice": deepSide("alice", deepSub(1, "print(1)", 100, deepT0)),
		"bob":   deepSide("bob", deepSub(2, "print(1)", 100, deepT0.Add(time.Minute))),
	}
	fake := &deepFake{err: errors.New("provider down")}
	require.NoError(t, DeepCheckPairs(context.Background(), fake, dir, deepProblem, subs))

	deep := readLLMPairs(t, dir)[0]["deep"].(map[string]any)
	require.Equal(t, "error", deep["verdict"])
	require.Len(t, deep["reasons"], 1)
	require.Contains(t, deep["reasons"].([]any)[0], "provider down")

	// An unparseable reply is recorded the same way.
	dir2 := t.TempDir()
	writeDeepFixture(t, dir2,
		`{"model":"m","pairs":[{"match":1,"a":"alice","b":"bob","verdict":"likely_copied"}]}`,
		`{"pairs":[{"match":1,"pct_a":70,"pct_b":70}]}`)
	require.NoError(t, DeepCheckPairs(context.Background(), &deepFake{reply: "not json"}, dir2, deepProblem, subs))
	require.Equal(t, "error", readLLMPairs(t, dir2)[0]["deep"].(map[string]any)["verdict"])
}

func TestDeepCheck_UsesMaxEffort(t *testing.T) {
	dir := t.TempDir()
	writeDeepFixture(t, dir,
		`{"model":"m","pairs":[{"match":1,"a":"alice","b":"bob","verdict":"unclear"}]}`,
		`{"pairs":[{"match":1,"pct_a":10,"pct_b":10}]}`)
	subs := map[string]PairSide{
		"alice": deepSide("alice", deepSub(1, "print(1)", 100, deepT0)),
		"bob":   deepSide("bob", deepSub(2, "print(1)", 100, deepT0.Add(time.Minute))),
	}
	fake := &deepFake{reply: deepStandardReply}
	require.NoError(t, DeepCheckPairs(context.Background(), fake, dir, deepProblem, subs))
	require.Equal(t, []string{"max"}, fake.efforts)
	require.Equal(t, 0, fake.plain, "Complete must not be used when CompleteEffort is available")
}

// blockingFake blocks every call until its ctx is done.
type blockingFake struct{ deepFake }

func (f *blockingFake) CompleteEffort(ctx context.Context, _ []ChatMessage, _ string) (ChatReply, error) {
	f.mu.Lock()
	f.efforts = append(f.efforts, pairDeepEffort)
	f.mu.Unlock()
	<-ctx.Done()
	return ChatReply{}, ctx.Err()
}

func TestDeepCheck_TimeBudget(t *testing.T) {
	src := "print(1)"
	wantSmall, wantLarge := Overlap(ShapeOf(src), ShapeOf(src))
	subs := map[string]PairSide{
		"alice": deepSide("alice", deepSub(1, src, 100, deepT0)),
		"bob":   deepSide("bob", deepSub(2, src, 100, deepT0.Add(time.Minute))),
	}
	llm := `{"model":"m","pairs":[{"match":1,"a":"alice","b":"bob","verdict":"likely_copied"}]}`
	results := `{"pairs":[{"match":1,"pct_a":70,"pct_b":70}]}`

	t.Run("expired context skips the calls", func(t *testing.T) {
		dir := t.TempDir()
		writeDeepFixture(t, dir, llm, results)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		fake := &deepFake{reply: deepStandardReply}
		require.NoError(t, DeepCheckPairs(ctx, fake, dir, deepProblem, subs))

		require.Empty(t, fake.efforts)
		require.Equal(t, 0, fake.plain)
		deep := readLLMPairs(t, dir)[0]["deep"].(map[string]any)
		require.Equal(t, "error", deep["verdict"])
		require.Equal(t, []any{pairDeepBudgetReason}, deep["reasons"])
		require.Equal(t, wantSmall, deep["overlap_small"])
		require.Equal(t, wantLarge, deep["overlap_large"])
	})

	t.Run("a call blocked past the deadline is cut off", func(t *testing.T) {
		dir := t.TempDir()
		writeDeepFixture(t, dir, llm, results)
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		start := time.Now()
		require.NoError(t, DeepCheckPairs(ctx, &blockingFake{}, dir, deepProblem, subs))
		require.Less(t, time.Since(start), 5*time.Second)

		deep := readLLMPairs(t, dir)[0]["deep"].(map[string]any)
		require.Equal(t, "error", deep["verdict"])
		require.Equal(t, []any{pairDeepBudgetReason}, deep["reasons"])
	})
}
