package jobs

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

const (
	aiGenSystemPrompt = "You solve competitive programming problems. Reply with one complete program that reads standard input and writes standard output. Reply with code only, no explanation."
	aiGenWorkers      = 4
	aiGenTimeout      = 10 * time.Minute // "max" thinking took 386 s on prod
	aiGenMaxBody      = 4 << 20          // thinking replies carry ~250 KB of reasoning
)

// aiGenEfforts is the thinking level of each generated reference, fastest
// first: "off" disables thinking, the rest are DeepSeek reasoning_effort
// values (prod, entertain: off 32 s, low 160 s, high 227 s, max 386 s; medium
// came out like high). One reference per level.
var aiGenEfforts = []string{"off", "minimal", "low", "high", "max"}

// ReviewRefEfforts are the reference levels the LLM review uses (contest and
// burst); cached levels from other runs are still reused.
var ReviewRefEfforts = []string{"off", "max"}

// aiGenDefaultWaits mirrors compare50's _llm.py RETRY_WAITS default.
var aiGenDefaultWaits = []time.Duration{5 * time.Second, 15 * time.Second, 30 * time.Second}

type GenerateInput struct {
	Statement     string
	Language      string  // judge_language.common_name
	TimeLimit     float64 // seconds
	MemoryLimitKB int
	Effort        string // one of aiGenEfforts; "" or "off" = no thinking
}

type Generator interface {
	Generate(ctx context.Context, in GenerateInput) (string, error) // code only
	Model() string
}

// LLMGeneratorFromEnv returns nil unless COMPARE50_LLM_URL, _KEY, _MODEL are all set.
func LLMGeneratorFromEnv() Generator {
	url, key, model := os.Getenv("COMPARE50_LLM_URL"), os.Getenv("COMPARE50_LLM_KEY"), os.Getenv("COMPARE50_LLM_MODEL")
	if url == "" || key == "" || model == "" {
		return nil
	}
	return newLLMGenerator(url, key, model)
}

// LLMReviewerFromEnv returns nil unless URL and KEY are set and a model is
// given by COMPARE50_LLM_REVIEW_MODEL or, failing that, COMPARE50_LLM_MODEL.
func LLMReviewerFromEnv() Reviewer {
	url, key := os.Getenv("COMPARE50_LLM_URL"), os.Getenv("COMPARE50_LLM_KEY")
	model := os.Getenv("COMPARE50_LLM_REVIEW_MODEL")
	if model == "" {
		model = os.Getenv("COMPARE50_LLM_MODEL")
	}
	if url == "" || key == "" || model == "" {
		return nil
	}
	return llmReviewer{g: newLLMGenerator(url, key, model), model: model}
}

func newLLMGenerator(url, key, model string) *llmGenerator {
	return &llmGenerator{url: strings.TrimRight(url, "/") + "/chat/completions", key: key, model: model,
		waits: aiGenRetryWaits(), client: &http.Client{Timeout: aiGenTimeout}}
}

// ChatMessage is one turn of a chat request.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatReply is the first choice of a chat response plus its token usage.
type ChatReply struct {
	Content         string
	PromptTokens    int
	CachedTokens    int
	ReasoningTokens int
}

// Reviewer is the chat model used for the contest review. Effort and
// temperature are fixed by the implementation.
type Reviewer interface {
	Complete(ctx context.Context, msgs []ChatMessage) (ChatReply, error)
	Model() string
}

// EffortReviewer is a Reviewer that also takes the reasoning effort per call.
type EffortReviewer interface {
	CompleteEffort(ctx context.Context, msgs []ChatMessage, effort string) (ChatReply, error)
}

type llmReviewer struct {
	g     *llmGenerator
	model string
}

func (r llmReviewer) Complete(ctx context.Context, msgs []ChatMessage) (ChatReply, error) {
	return r.g.Complete(ctx, r.model, msgs, "high", 0.2)
}

func (r llmReviewer) Model() string { return r.model }

func (r llmReviewer) CompleteEffort(ctx context.Context, msgs []ChatMessage, effort string) (ChatReply, error) {
	return r.g.Complete(ctx, r.model, msgs, effort, 0.2)
}

// aiGenRetryWaits reads COMPARE50_LLM_RETRY_WAITS (comma-separated seconds) like the fork.
func aiGenRetryWaits() []time.Duration {
	raw, ok := os.LookupEnv("COMPARE50_LLM_RETRY_WAITS")
	if !ok {
		return aiGenDefaultWaits
	}
	waits := []time.Duration{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if sec, err := strconv.ParseFloat(part, 64); err == nil {
			waits = append(waits, time.Duration(sec*float64(time.Second)))
		}
	}
	return waits
}

type llmGenerator struct {
	url    string
	key    string
	model  string
	waits  []time.Duration
	client *http.Client
}

func (g *llmGenerator) Model() string { return g.model }

func (g *llmGenerator) Generate(ctx context.Context, in GenerateInput) (string, error) {
	msgs := []ChatMessage{
		{Role: "system", Content: aiGenSystemPrompt},
		// Statement first, language last: another language of the same
		// problem then reuses the cached prefix.
		{Role: "user", Content: fmt.Sprintf("%s\n\nTime limit: %g seconds\nMemory limit: %d KB\nLanguage: %s",
			in.Statement, in.TimeLimit, in.MemoryLimitKB, in.Language)},
	}
	reply, err := g.Complete(ctx, g.model, msgs, in.Effort, 0.8)
	if err != nil {
		return "", err
	}
	return aiGenExtractCode(reply.Content), nil
}

// Complete sends one chat request with reasoning_effort set to effort. ""
// and "off" send "none" (no thinking). Thinking is only ever controlled this
// way, never with a provider-specific thinking object.
func (g *llmGenerator) Complete(ctx context.Context, model string, msgs []ChatMessage, effort string, temperature float64) (ChatReply, error) {
	if effort == "" || effort == "off" {
		effort = "none"
	}
	body, err := json.Marshal(map[string]any{
		"model":            model,
		"temperature":      temperature,
		"messages":         msgs,
		"reasoning_effort": effort,
	})
	if err != nil {
		return ChatReply{}, err
	}
	raw, err := g.post(ctx, body)
	if err != nil {
		return ChatReply{}, err
	}
	var reply struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens        int `json:"prompt_tokens"`
			PromptTokensDetails struct {
				CachedTokens int `json:"cached_tokens"`
			} `json:"prompt_tokens_details"`
			CompletionTokensDetails struct {
				ReasoningTokens int `json:"reasoning_tokens"`
			} `json:"completion_tokens_details"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &reply); err != nil {
		return ChatReply{}, fmt.Errorf("bad response: %w", err)
	}
	if len(reply.Choices) == 0 {
		return ChatReply{}, errors.New("response has no choices")
	}
	u := reply.Usage
	log.Printf("llm model=%s effort=%s prompt_tokens=%d cached_tokens=%d reasoning_tokens=%d",
		model, effort, u.PromptTokens, u.PromptTokensDetails.CachedTokens, u.CompletionTokensDetails.ReasoningTokens)
	return ChatReply{
		Content:         reply.Choices[0].Message.Content,
		PromptTokens:    u.PromptTokens,
		CachedTokens:    u.PromptTokensDetails.CachedTokens,
		ReasoningTokens: u.CompletionTokensDetails.ReasoningTokens,
	}, nil
}

// post retries 429 and 5xx responses after each wait in g.waits, then gives up.
func (g *llmGenerator) post(ctx context.Context, body []byte) ([]byte, error) {
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.url, bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+g.key)
		resp, err := g.client.Do(req)
		if err != nil {
			return nil, err
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, aiGenMaxBody))
		resp.Body.Close()
		if resp.StatusCode/100 == 2 {
			return data, readErr
		}
		if aiGenRetryable(resp.StatusCode) && attempt < len(g.waits) {
			select {
			case <-time.After(g.waits[attempt]):
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, aiGenClip(string(data), 200))
	}
}

// aiGenExtractCode returns the inside of the first ``` fence (info string dropped),
// or the whole reply trimmed when there is no fence.
func aiGenExtractCode(reply string) string {
	open := strings.Index(reply, "```")
	if open < 0 {
		return strings.TrimSpace(reply)
	}
	rest := reply[open+3:]
	if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
		rest = rest[nl+1:]
	}
	if end := strings.Index(rest, "```"); end >= 0 {
		rest = rest[:end]
	}
	return strings.TrimSpace(rest)
}

// aiGenerateBudget is the total time all of a run's generation calls may take
// (a var so tests can shrink it). It stays under the job's asynq timeout
// (mossJobTimeout) with room for the compare50 runs. A full set of 5 levels
// for 5 problems x 2 languages took over 20 min on prod.
var aiGenerateBudget = 75 * time.Minute

var errAIBudget = errors.New("time budget")

// aiGenJob is one generation call: target index and its input.
type aiGenJob struct {
	t  int
	in GenerateInput
}

type aiGenTarget struct {
	Problem models.Problem
	Lang    string
}

// EnsureReferences tops up "generated" references for one problem x language.
func EnsureReferences(ctx context.Context, tx *gorm.DB, gen Generator, p models.Problem, lang string, efforts []string) (note string, err error) {
	notes, err := EnsureAllReferences(ctx, tx, gen, []aiGenTarget{{p, lang}}, aiGenerateBudget, efforts)
	return notes[[2]string{p.Code, lang}], err
}

// EnsureAllReferences tops up references to len(efforts) for every target
// through one shared pool of aiGenWorkers, within budget in total. Calls
// not finished in time are abandoned and their target gets a "time budget" note.
// Notes are keyed by {problem code, language}; "" means fine. Only DB failures
// return an error.
func EnsureAllReferences(ctx context.Context, tx *gorm.DB, gen Generator, targets []aiGenTarget, budget time.Duration, efforts []string) (map[[2]string]string, error) {
	notes := map[[2]string]string{}
	var jobs []aiGenJob
	for i, t := range targets {
		key := [2]string{t.Problem.Code, t.Lang}
		if gen == nil {
			notes[key] = "no_llm"
			continue
		}
		p := t.Problem
		if utf8.RuneCountInString(strings.TrimSpace(p.Description)) < aiStatementMinChars {
			notes[key] = "no_statement"
			continue
		}
		var have []sql.NullString
		if err := tx.Model(&models.PlagiarismAIReference{}).
			Where("problem_id = ? AND language = ? AND origin = ?", p.ID, t.Lang, "generated").
			Pluck("model", &have).Error; err != nil {
			return nil, err
		}
		done := map[string]bool{}
		for _, m := range have {
			if k := strings.LastIndexByte(m.String, '/'); k >= 0 {
				done[m.String[k+1:]] = true
			}
		}
		slots := len(efforts) - len(have) // untagged older refs still count
		for _, e := range efforts {
			if slots <= 0 {
				break
			}
			if done[e] {
				continue
			}
			slots--
			jobs = append(jobs, aiGenJob{i, GenerateInput{Statement: p.Description, Language: t.Lang,
				TimeLimit: p.TimeLimit, MemoryLimitKB: int(p.MemoryLimit), Effort: e}})
		}
	}
	// Fastest levels first across all targets, so a tight budget still leaves
	// every problem its cheap references.
	sort.SliceStable(jobs, func(a, b int) bool {
		return slices.Index(efforts, jobs[a].in.Effort) < slices.Index(efforts, jobs[b].in.Effort)
	})
	if len(jobs) == 0 {
		return notes, nil
	}

	bctx, cancel := context.WithTimeout(ctx, budget)
	defer cancel()
	sources := make([]string, len(jobs))
	errs := make([]error, len(jobs))
	firstErr := map[int]error{}
	missed := map[int][]string{} // target -> levels cut off by the budget
	// One level at a time (jobs are sorted by level): DeepSeek reuses the
	// prompt cache only after a request with the same prefix has finished, and
	// all thinking levels share one cache (off does not). So per problem only
	// "off" and the first thinking level pay for the prompt; later levels hit
	// (prod: 1152 of 1299 prompt tokens). Problems never share a prefix, so
	// they still run in parallel within a level.
	for start := 0; start < len(jobs); {
		end := start
		for end < len(jobs) && jobs[end].in.Effort == jobs[start].in.Effort {
			end++
		}
		ins := make([]GenerateInput, end-start)
		for k := range ins {
			ins[k] = jobs[start+k].in
		}
		runAIGenLevel(bctx, gen, ins, sources[start:end], errs[start:end])
		// Store each level as it finishes, so a run cut short (redeploy, job
		// timeout) keeps what it paid for.
		if err := storeAIGenLevel(tx, gen.Model(), targets, jobs[start:end], sources[start:end], errs[start:end], firstErr, missed); err != nil {
			return nil, err
		}
		start = end
	}
	// Running out of time is not a failure: the next run generates the
	// missing levels. A real error wins over it.
	for t, levels := range missed {
		notes[[2]string{targets[t].Problem.Code, targets[t].Lang}] = "generation_incomplete: " + strings.Join(levels, ", ")
	}
	for t, err := range firstErr {
		notes[[2]string{targets[t].Problem.Code, targets[t].Lang}] = "generation_failed: " + aiGenClip(err.Error(), 200)
	}
	return notes, nil
}

func storeAIGenLevel(tx *gorm.DB, model string, targets []aiGenTarget, jobs []aiGenJob, sources []string, errs []error, firstErr map[int]error, missed map[int][]string) error {
	now := time.Now()
	for i, j := range jobs {
		src, err := sources[i], errs[i]
		if err == nil && strings.TrimSpace(src) == "" {
			err = errors.New("empty reply")
		}
		if errors.Is(err, errAIBudget) {
			missed[j.t] = append(missed[j.t], j.in.Effort)
			continue
		}
		if err != nil {
			if firstErr[j.t] == nil {
				firstErr[j.t] = err
			}
			continue
		}
		p := targets[j.t].Problem
		tagged := model + "/" + j.in.Effort // the level is read back above
		ref := models.PlagiarismAIReference{ProblemID: p.ID, Language: targets[j.t].Lang, Source: src, Origin: "generated",
			Model: &tagged, CreatedAt: now}
		if err := tx.Create(&ref).Error; err != nil {
			return err
		}
	}
	return nil
}

// aiGenRetryable lists the statuses compare50 retries: rate limits and overload.
func aiGenRetryable(status int) bool {
	switch status {
	case 429, 500, 502, 503, 504:
		return true
	}
	return false
}

// aiGenClip truncates s to at most n runes.
func aiGenClip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// runAIGenLevel runs ins through aiGenWorkers and waits for all of them (or
// the budget). Calls cut off by the budget get errAIBudget.
func runAIGenLevel(bctx context.Context, gen Generator, ins []GenerateInput, sources []string, errs []error) {
	next := make(chan int)
	var wg sync.WaitGroup
	for range aiGenWorkers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				if bctx.Err() != nil {
					errs[i] = errAIBudget
					continue
				}
				type res struct {
					src string
					err error
				}
				done := make(chan res, 1)
				go func() { src, err := gen.Generate(bctx, ins[i]); done <- res{src, err} }()
				select {
				case r := <-done:
					sources[i], errs[i] = r.src, r.err
					if r.err != nil && bctx.Err() != nil {
						errs[i] = errAIBudget
					}
				case <-bctx.Done():
					errs[i] = errAIBudget // abandoned; the goroutine ends when Generate sees ctx
				}
			}
		}()
	}
	for i := range ins {
		next <- i
	}
	close(next)
	wg.Wait()
}
