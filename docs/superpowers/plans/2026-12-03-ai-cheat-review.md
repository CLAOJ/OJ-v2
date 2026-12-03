# AI Cheat Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the AI-reference *matching* with an LLM review that reads every contestant's whole contest, and every submission of a burst flag's window, and returns cited evidence.

**Architecture:** Go computes facts (timeline, style fingerprint, identifier-blind shape similarity to other users and to `off`/`max` AI references) and builds one prompt per contestant (contest, shared cacheable prefix) or per flag (burst). A provider-neutral OpenAI-compatible client sends it; Go validates the JSON reply and stores it in `ai.json` (contest) or the flag's `reference_report` (burst). The Next.js admin pages render verdicts and evidence.

**Tech Stack:** Go 1.26 (gin, gorm, asynq, testify), Next.js (React Query, next-intl).

**Spec:** `docs/superpowers/specs/2026-12-03-ai-contest-review-design.md`

## Global Constraints

- Provider-neutral: requests go to `COMPARE50_LLM_URL` + `/chat/completions` with `COMPARE50_LLM_KEY`, model `COMPARE50_LLM_MODEL`; reviews use `COMPARE50_LLM_REVIEW_MODEL` when set. No provider SDK.
- Thinking only via `reasoning_effort`; effort `"off"` is sent as `"none"`. Never send DeepSeek's `thinking` object.
- Review calls: `reasoning_effort: "high"`, `temperature: 0.2`.
- Answer language: `COMPARE50_LLM_LANGUAGE` (prod: Vietnamese), default English.
- Contest references: efforts `["off", "max"]` plus admin references. Burst: no generation unless an admin picks problems (cap `BURST_REF_MAX_PROBLEMS`, default 5).
- Prompt size budget: `COMPARE50_LLM_REVIEW_MAX_CHARS`, default `400000`.
- Verdicts: `clean | suspicious | likely_cheat` (+ `error`, `not_reviewed` set by Go). Evidence kinds: `ai | copy | other`.
- Nothing is penalised or hidden automatically.
- No live LLM in tests.
- Go tests: `cd claoj && go test ./jobs ./api/...`; web checks: `cd claoj-web && npx tsc --noEmit -p . && npx eslint <files>`.

## Execution

Subagent-driven (user's choice, 2026-12-03): implementers on **Haiku**, per-task reviewers on **Sonnet**, the final whole-branch review on **Opus**. If a Haiku implementer fails a task's tests twice, rerun that task on Sonnet.

## Review Focus

- A contestant with only CE/WA submissions (no AC) — still reviewed and listed (the old code skipped non-AC users). Test in Task 5.
- The model cites another contestant's submission ID, a string ID, or nothing — that evidence is dropped; `likely_cheat` with < 2 evidence left becomes `suspicious`. Test in Task 3.
- The reply is wrapped in a ``` fence or is not JSON — fence stripped; one re-ask with the parse error; then `verdict: "error"`, run continues. Test in Task 3.
- A contestant whose prompt exceeds the size budget (prod had one with 39 submissions) — non-AC middle attempts reduced to their facts line, `note: "truncated"`. Test in Task 4.
- A burst flag that keeps growing while its review is queued — at most one review queued per flag (asynq unique), and a review already `running` is not re-queued. Test in Task 7.

---

### Task 1: Provider-neutral thinking control

**Files:**
- Modify: `claoj/jobs/ai_generate.go:100-119` (request building)
- Test: `claoj/jobs/ai_generate_test.go:230-245`

**Interfaces:**
- Produces: `type ChatMessage struct{ Role, Content string }`; `type ChatReply struct{ Content string; PromptTokens, CachedTokens, ReasoningTokens int }`; `func (g *llmGenerator) Complete(ctx context.Context, model string, msgs []ChatMessage, effort string, temperature float64) (ChatReply, error)`; `func LLMReviewerFromEnv() Reviewer` (nil unless URL/KEY/MODEL set; model = `COMPARE50_LLM_REVIEW_MODEL` or `COMPARE50_LLM_MODEL`); `type Reviewer interface{ Complete(ctx context.Context, msgs []ChatMessage) (ChatReply, error); Model() string }` (the reviewer fixes effort `"high"` and temperature `0.2`).

- [ ] **Step 1: Change the existing body test** — rename to `TestLLMGenerator_OffSendsReasoningNone`; assert `gotBody["reasoning_effort"] == "none"` and `_, has := gotBody["thinking"]; !has`. Add `TestLLMGenerator_LevelSendsReasoningEffort`: effort `"max"` → `gotBody["reasoning_effort"] == "max"`, no `thinking` key. Add `TestLLMReviewer_ParsesUsage`: fake server replies `{"choices":[{"message":{"content":"{}"}}],"usage":{"prompt_tokens":100,"prompt_tokens_details":{"cached_tokens":60},"completion_tokens_details":{"reasoning_tokens":7}}}` → `ChatReply{Content:"{}", PromptTokens:100, CachedTokens:60, ReasoningTokens:7}`, and request body has `reasoning_effort:"high"`, `temperature:0.2`, model from `COMPARE50_LLM_REVIEW_MODEL` when set.
- [ ] **Step 2: Run** `go test ./jobs -run 'LLMGenerator|LLMReviewer'` — FAIL.
- [ ] **Step 3: Implement** — `Generate` becomes a thin wrapper over `Complete` (temperature 0.8, its effort, `aiGenExtractCode` on the content); `Complete` maps `""`/`"off"` → `"none"`, builds the body, uses the existing `post` retry loop, parses usage; log `model`, `reasoning_tokens` per call with `log.Printf`.
- [ ] **Step 4: Run** `go test ./jobs` — PASS.
- [ ] **Step 5: Commit** `feat(jobs): provider-neutral reasoning_effort and shared LLM client`

### Task 2: Facts — fingerprint and identifier-blind similarity

**Files:**
- Create: `claoj/jobs/review_facts.go`
- Test: `claoj/jobs/review_facts_test.go`

**Interfaces:**
- Produces:
  - `type Fingerprint struct{ Lines, Tab, Sp2, Sp4, Camel, Snake int; Template string }`, `func FingerprintOf(src string) Fingerprint`, `func (f Fingerprint) Flags() []string` returning any of `"MIXED_INDENT"`, `"MIXED_NAMING"`.
  - `type Shape map[string]struct{}`, `func ShapeOf(src string) Shape`, `func Containment(a, b Shape) float64`, `func Overlap(a, b Shape) (small, large float64)` (shared shingles over the smaller / the larger shape).
  - `func TemplateNames(src string) map[string]bool`: names from `#define NAME`, `using NAME =`, `typedef … NAME;`, and `template<…> … NAME(`.
  - Constants: `shapeK = 4`, `shapeMinShingles = 40`, `simMinContest = 0.6`, `simMinBurst = 0.7`, `simMargin = 0.15`, `skeletonWindow = 180 * time.Second`.

Rules (from the test that tuned them):
- `FingerprintOf`: non-blank lines; leading whitespace containing a tab → `Tab`, else width % 4 == 0 → `Sp4`, else `Sp2`; identifiers (strings and `//` comments removed) matching `^[a-z]+[A-Z]\w*$` → `Camel`, `^[a-z]+_[a-z_0-9]+$` → `Snake`; `Template` = first 6 hex of md5 over lines matching `^\s*(#define|using |typedef |#pragma)`, "" if none.
- `Flags`: `MIXED_INDENT` if `Tab >= 2 && Sp2+Sp4 >= 2`; `MIXED_NAMING` if `Camel >= 1 && Snake >= 1`.
- `ShapeOf`: drop `//…`, `/*…*/`, `#define …` lines; strings → `S`; tokens `[A-Za-z_]\w*|\d+|\S`; identifiers not in the keyword set (copy the set below) → `I`, numbers → `N`; drop tokens `{ } ( ) ;`; shingles of 4 joined with `\x00`.
- `Containment`: `|A∩B| / min(|A|,|B|)`, `0` if either has `< shapeMinShingles`. `Overlap` returns that and `|A∩B| / max(|A|,|B|)`.
- Constant `simMinLarge = 0.5`: a contestant-vs-contestant match only counts when the shared part is also >= 50 % of the larger program. Without it, a 41-line subtask-1 brute force inside someone's 132-line multi-subtask file scored 72 % (the RESTORE match_2 false positive, Thekin0701 vs tik25_TrinhDucMinh: small 0.72, large 0.30); real copies scored 0.83-1.0 on both.

Keyword set: `int long double float char bool void string vector map set pair if else for while do return break continue auto const struct class using namespace std include define cin cout endl main sort min max swap push_back size begin end true false unsigned signed static typedef template typename new delete nullptr printf scanf getline memset sizeof queue stack deque priority_queue unordered_map unordered_set lower_bound upper_bound abs sqrt pow ios sync_with_stdio tie`.

- [ ] **Step 1: Write tests** — `TestOverlap_SubtaskInsideBiggerFile` (a 40-line brute force, and a 130-line file containing it renamed plus two unrelated functions → `small >= 0.7`, `large < 0.5`); `TestTemplateNames` (`#define FORD(i,a,b) …`, `#define SZ(a) …`, `using str=string;`, `template <class T> bool maximum(T &a, T b)`, `typedef long long ll;` → `{FORD, SZ, str, maximum, ll}`); `TestFingerprint_IndentAndNaming` (source with 2 tab-indented and 2 four-space lines, `ketQua` and `so_chuoi` → `Tab:2, Sp4:2, Camel:1, Snake:1`, flags `["MIXED_INDENT","MIXED_NAMING"]`); `TestFingerprint_TemplateHashChanges` (two sources differing only in a `#define` line → different `Template`; no define/using → `""`); `TestShape_RenameInvariant` (a 60-token-plus solution and the same with every variable renamed and braces/`#define FOR` macros changed → `Containment >= 0.95`); `TestShape_DifferentCode` (two unrelated 60-line programs → `< 0.4`); `TestShape_TinyIsZero` (7-line `int main(){}` skeleton vs anything → `0`).
- [ ] **Step 2: Run** `go test ./jobs -run 'Fingerprint|Shape'` — FAIL.
- [ ] **Step 3: Implement** in `review_facts.go`.
- [ ] **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** `feat(jobs): style fingerprint and identifier-blind shape similarity`

### Task 3: Review call and reply validation

**Files:**
- Create: `claoj/jobs/review.go`
- Test: `claoj/jobs/review_test.go`

**Interfaces:**
- Consumes: `Reviewer`, `ChatMessage`, `ChatReply` (Task 1).
- Produces:
  - `type ReviewEvidence struct{ Kind string \`json:"kind"\`; Text string \`json:"text"\`; Submissions []uint \`json:"submissions"\` }`
  - `type ReviewProblem struct{ Submission uint \`json:"submission"\`; Verdict string \`json:"verdict"\` }`
  - `type Review struct{ Verdict string \`json:"verdict"\`; Summary string \`json:"summary"\`; Evidence []ReviewEvidence \`json:"evidence"\`; Problems []ReviewProblem \`json:"problems,omitempty"\`; Note string \`json:"note,omitempty"\`; ReasoningTokens int \`json:"reasoning_tokens"\` }`
  - `func ParseReview(raw string, allowed map[uint]bool) (Review, error)`
  - `func RunReview(ctx context.Context, rv Reviewer, system, user string, allowed map[uint]bool) Review`
  - `func reviewLanguage() string` (`COMPARE50_LLM_LANGUAGE` or `"English"`)

- [ ] **Step 1: Write tests** —
  - `TestParseReview_StripsFence`: "```json\n{...}\n```" parses.
  - `TestParseReview_DropsForeignAndUncited`: allowed `{1,2}`; evidence citing `[3]`, `[]`, `[1]` → only the `[1]` item kept; an item citing `[1,3]` is dropped too.
  - `TestParseReview_DowngradesThinLikely`: `likely_cheat` with one valid item → `Verdict == "suspicious"`.
  - `TestParseReview_UnknownVerdictIsError`: verdict `"maybe"` → error.
  - `TestParseReview_ProblemsFilteredToAllowed`: problems entry for `submission: 9` (not allowed) is dropped; verdict values other than `own|unclear|not_own` dropped.
  - `TestRunReview_ReasksOnceThenErrors`: fake reviewer returns `"not json"` twice → `Verdict == "error"`, `Note` starts with `"bad reply:"`, the second call's messages end with an assistant turn and a user turn containing `"Invalid JSON"`.
  - `TestRunReview_CallErrorIsErrorVerdict`: fake returns an error → `Verdict == "error"`, `Note` = error text (clipped to 200 runes).
  - `TestRunReview_RecordsReasoningTokens`.
- [ ] **Step 2: Run** `go test ./jobs -run 'ParseReview|RunReview'` — FAIL.
- [ ] **Step 3: Implement** — fence strip like `aiGenExtractCode` but keep JSON; unmarshal submission IDs as `[]uint` (a string ID makes that item invalid: unmarshal evidence items one by one via `json.RawMessage` and skip failures).
- [ ] **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** `feat(jobs): LLM review call with cited-evidence validation`

### Task 4: Contest prompt and runner

**Files:**
- Create: `claoj/jobs/review_contest.go`, `claoj/jobs/review_prompts.go`
- Test: `claoj/jobs/review_contest_test.go`

**Interfaces:**
- Consumes: Tasks 2-3.
- Produces:
  - `type ReviewSubmission struct{ ID, ProblemID uint; ProblemCode, Language, Result string; Points float64; Date time.Time; Source string }`
  - `type UserFacts struct{ Rewrites int \`json:"rewrites"\`; AboveHistory *bool \`json:"above_history"\`; PrevMaxPoints *float64 \`json:"prev_max_points"\`; RatingBefore *int \`json:"rating_before"\`; SpeedInversion bool \`json:"speed_inversion"\` }`
  - `type ReviewMatch struct{ Submission uint \`json:"submission_id"\`; Other string \`json:"other_user"\`; OtherSubmission uint \`json:"other_submission_id"\`; Pct int \`json:"pct"\`; Earlier bool \`json:"earlier"\`; AIRef bool \`json:"ai_ref"\` }` (`Other` = `"AI ref <id>"` when `AIRef`)
  - `type ContestUser struct{ Username string; Start time.Time; Subs []ReviewSubmission; Facts UserFacts }`
  - `type ContestReviewInput struct{ Problems []models.Problem; Refs map[uint][]models.PlagiarismAIReference; Users []ContestUser }`
  - `type AIReviewRow struct{ Username string \`json:"username"\`; Review; Facts UserFacts \`json:"facts"\`; Matches []ReviewMatch \`json:"matches"\` }`
  - `func ContestPrefix(in ContestReviewInput) string`
  - `func ContestUserPrompt(in ContestReviewInput, idx *shapeIndex, u ContestUser, maxChars int) (prompt string, matches []ReviewMatch, truncated bool)`
  - `func newShapeIndex(in ContestReviewInput) *shapeIndex` (caches `Shape` per submission and per reference; per-problem median of best other-user match and of best AI-ref match)
  - `func ReviewContest(ctx context.Context, rv Reviewer, in ContestReviewInput, budget time.Duration) []AIReviewRow`
  - `const contestReviewSystem`, `const burstReviewSystem` (format strings taking the language) in `review_prompts.go`
  - `func reviewMaxChars() int` (`COMPARE50_LLM_REVIEW_MAX_CHARS`, default 400000)

Prompt layout and facts line (fixed by the test that tuned them):
- System = `contestReviewSystem` with the language. Copy its text from Appendix A.
- User message = `ContestPrefix` (identical for every contestant: `# CONTEST PROBLEMS`, then per problem in contest order `### Problem <code> — <name> (<points> pts, <tl> s, <ml> KB)`, statement, then each reference as `#### AI reference ref<id> (<off|max|admin>)` + fenced source) + `\n\n` + per-user part.
- Per-user part: `# CONTESTANT <username>`, `## FACTS` with history line (`Before this contest: max AC problem points = X, rating = Y.`, or rewrites/speed inversion lines from `UserFacts`), then one line per submission in (date, id) order:
  `- #<id> <code> <lang> @<min since start, 1 decimal>min (<first | Ns after previous>) <result> <points rounded 2>pts | <lines> lines, indent tab/2sp/4sp=a/b/c, camelCase ids=x, snake_case ids=y, template=<hash|none>[ | flag; flag…]`
  Flags: fingerprint flags; `TEMPLATE_CHANGED: macros/aliases never used in their earlier submissions: <names, sorted, comma-separated>` when a submission's `TemplateNames` add >= 3 names not seen in any of this contestant's earlier submissions (a template *hash* change is too noisy: one extra `#define` per problem is normal); `SKELETON? next #<id> <N>s later has <L> lines` (next attempt on the same problem within `skeletonWindow` with `>= 2×` lines); `SIMILAR <p>% to <user> #<id>, which was submitted EARLIER: this contestant may have copied it` or `…LATER: the other contestant may have copied this one, so this match is weak evidence against THIS contestant` + ` (typical best match on this problem <m>%)` when `>= simMinContest`, `>= median + simMargin`, and the pair's `large >= simMinLarge` (the best match is chosen among pairs passing `simMinLarge`; the per-problem median is computed over the **raw** best `small` scores of all submissions, before that filter, or the median collapses to 0 and everything looks unusual); `AI_REF_SIMILAR <p>% to an AI reference (typical contestant on this problem <m>%)` with the same thresholds.
  Then `## SUBMISSIONS` with `#### Submission #<id> — <code>, <lang>, <result>` + fenced source; then, if any SIMILAR fired, `## OTHER CONTESTANTS' MATCHED CODE (for comparison, do not cite)` with each matched submission once.
- Truncation when the whole message exceeds `maxChars`: keep sources of AC submissions and of the first and last attempt per problem; others become `(source omitted; see facts)`; `truncated = true`.
- `ReviewContest`: users sorted by username; first user alone, then the rest through `aiGenWorkers` goroutines; a shared `context.WithTimeout(ctx, budget)`; users not started before the deadline get `Review{Verdict: "not_reviewed"}`; `truncated` → `Note: "truncated"` unless the review set its own note. Result order: `likely_cheat`, `suspicious`, `error`, `not_reviewed`, `clean`, then evidence count desc, then username.

- [ ] **Step 1: Write tests** —
  - `TestContestPrefix_SameForAllUsers`: two users' prompts start with the identical `ContestPrefix` string and differ after it.
  - `TestContestUserPrompt_FactsLine`: a user with submissions at start+12min (7-line skeleton) and +12min11s (26 lines, same problem) → first line contains `@12.0min (first)` and `SKELETON? next #<id> 11s later has 26 lines`; second contains `(11s after previous)`.
  - `TestContestUserPrompt_SimilarDirection`: user B's submission renamed from user A's earlier one, other contestants' code unrelated → B's line has `which was submitted EARLIER`, A's line has `which was submitted LATER`, and B's prompt contains A's source under `OTHER CONTESTANTS' MATCHED CODE`; `matches` holds `{Earlier:true, Pct>=90}` for B.
  - `TestContestUserPrompt_SubtaskBruteForceNotSimilar`: user A's 40-line brute force; user B's later 130-line file contains it renamed plus other subtasks → no `SIMILAR` on either line.
  - `TestContestUserPrompt_MedianUsesRawScores`: on a problem where most pairs fail `simMinLarge`, the printed typical value is the raw median, not 0 %.
  - `TestContestUserPrompt_TemplateChanged`: earlier submissions define `FOR, el, speed, ll`; a later one adds `FORD, SZ, str, maximum` → that line has `TEMPLATE_CHANGED: … FORD, SZ, maximum, str`; adding only one new name → no flag.
  - `TestContestUserPrompt_AIRefSimilar`: user's code = renamed `off` reference, others unrelated → `AI_REF_SIMILAR` present.
  - `TestContestUserPrompt_Truncates`: `maxChars` small → AC source kept, a middle WA source replaced by `(source omitted; see facts)`, `truncated == true`.
  - `TestReviewContest_WarmsThenFansOut`: fake reviewer records call start times; the first call finishes before any other starts; all users present in output.
  - `TestReviewContest_BudgetMarksNotReviewed`: fake reviewer sleeps longer than budget for all but the first → the rest are `not_reviewed`.
  - `TestReviewContest_SortOrder`.
- [ ] **Step 2: Run** `go test ./jobs -run 'ContestPrefix|ContestUserPrompt|ReviewContest'` — FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** — PASS.
- [ ] **Step 5: Commit** `feat(jobs): per-contestant review prompts with cacheable prefix`

### Task 5: Wire the review into the plagiarism run; new `ai.json`

**Files:**
- Modify: `claoj/jobs/moss.go:33-260` (collect all attempts of all participants for every problem/language; references with `["off","max"]`; call `ReviewContest`)
- Modify: `claoj/jobs/ai_detect.go` (delete `aiCheck`, `AIMatch`, `AIRow`, `aiMatchPct`, `aiTrivialShare`, `aiRefsPerLang`, the S1 branch of `buildAIReport`; turn `buildAIReport` into `contestFacts(tx, contest, users, acs, problems) (map[string]UserFacts, error)` keeping S3/S4 computation)
- Modify: `claoj/jobs/ai_generate.go:36-43` (`ContestEfforts` removed; `BurstEfforts` renamed `ReviewRefEfforts = []string{"off","max"}`, update `api/v2/admin_burst.go:150`)
- Modify: `claoj/api/router.go` / `claoj/cmd/...` call sites of `RunContestMoss` to pass `LLMReviewerFromEnv()`
- Test: `claoj/jobs/ai_detect_test.go` (replace S1-based tests), `claoj/jobs/moss_test.go`

**Interfaces:**
- Consumes: Tasks 1-4.
- Produces: `func RunContestMoss(ctx context.Context, tx *gorm.DB, contestID uint, chk Checker, gen Generator, rv Reviewer) (int, error)`; `ai.json` schema:
  `type AIReport struct{ GeneratedAt time.Time \`json:"generated_at"\`; Model string \`json:"model"\`; Rows []AIReviewRow \`json:"rows"\`; Problems []AIProblem \`json:"problems"\` }`, `type AIProblem struct{ ProblemCode, Language string; Generated, Admin int; Note string }` (json tags `problem_code, language, generated, admin, note`).

Behaviour:
- Every LIVE/SPECTATE participant with any contest submission is a `ContestUser` (the old "only AC" filter goes). Participation start = `part.start`.
- Contestant-vs-contestant compare50 per problem × language is unchanged.
- References: `EnsureAllReferences(ctx, tx, gen, targets, aiGenerateBudget, ReviewRefEfforts)` for every problem × language that has any submission; load refs with origin `admin` or model suffix `/off` or `/max`.
- `rv == nil` → every row `Verdict: "not_reviewed"`, `Note: "no_llm"`; the run still succeeds.
- Review budget = `mossJobTimeout` minus time already spent, minus 2 min.

- [ ] **Step 1: Rewrite tests** in `ai_detect_test.go` (delete `TestAIDetect_MatchFlagsRow`, `TrivialProblemNeedsRewrites`, `FirstAttemptFolder`, `WrappedUsername`, `OutlierAddsSignalOnly`, `OnlyACContestants`; keep and adapt `FailedRunKeepsOldAIJSON`, `RewritesSumAcrossLanguages`, `MissingReferenceTableDegrades`, `NoReferencesNote`), add:
  - `TestAIReview_EveryParticipantReviewed`: three participants, one with only CE → three rows; fake reviewer saw three user prompts.
  - `TestAIReview_RowCarriesFacts`: rewrites and above-history land in `Rows[i].Facts`.
  - `TestAIReview_NoReviewerMarksNotReviewed`.
  - `TestAIReview_UsesOffAndMaxReferences`: refs stored with models `m/off`, `m/low`, `m/max`, plus admin → prefix contains the off, max and admin sources, not low.
  - `TestAIReview_GeneratesOffAndMax`: fake generator called with efforts `off` then `max` only.
- [ ] **Step 2: Run** `go test ./jobs` — FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go build ./... && go test ./jobs ./api/...` — PASS.
- [ ] **Step 5: Commit** `feat(plagiarism): LLM review of every contestant replaces reference matching`

### Task 5b: Deep check of compare50 pairs with evidence

Added after review of RESTORE `match_2.html`: the compare50 pair review (`claoj/plagiarism/compare50/_llm.py`, `llm.json`) called a shared subtask-1 brute force `likely_copied` 0.78. It only sees two sources (truncated at 12 000 chars) and no statement.

**Files:**
- Modify: `claoj/plagiarism/compare50/_llm.py` (`SYSTEM_PROMPT`: add the rule below; this is the git submodule `CLAOJ/compare50` branch `claoj`: commit there, then bump the submodule in `OJ-v2`)
- Create: `claoj/jobs/pair_deep.go`
- Modify: `claoj/jobs/moss.go` (after each problem × language compare50 run, when `llm.json` exists)
- Modify: `claoj-web/src/lib/adminApi.ts:1183-1192`, `claoj-web/src/app/[locale]/admin/plagiarism/page.tsx:24-60`
- Test: `claoj/jobs/pair_deep_test.go`

**Interfaces:**
- Consumes: `Reviewer`, `ParseReview`-style fence stripping (Task 3), `Overlap`, `ShapeOf` (Task 2).
- Produces: `type PairDeep struct{ Verdict string \`json:"verdict"\`; Confidence float64 \`json:"confidence"\`; Shared string \`json:"shared"\`; Reasons []string \`json:"reasons"\`; Small, Large float64 \`json:"overlap_small"\`/\`json:"overlap_large"\` }` with verdict `copied | standard_approach | independent | unclear | error`; `func DeepCheckPairs(ctx context.Context, rv Reviewer, reportDir string, p models.Problem, subs map[string]PairSide) error` (rewrites `llm.json` in place, adding `"deep"` to each checked pair); `type PairSide struct{ Username string; Submissions []ReviewSubmission }` (all of that user's attempts on this problem, time order; the compared source is the one in the report = best attempt).

Behaviour:
- Which pairs: every `llm.json` pair whose verdict is `likely_copied` or `unclear`, or whose `results.json` `pct_a`/`pct_b` is >= 50. Others are left without `deep`.
- Prompt (system `pairDeepSystem`, Appendix C; user message): the problem statement **including its subtask table**, `Overlap` small/large of the two sources (identifier-blind), who submitted first and the gap, each side's attempts on this problem (time, verdict, lines) and both full sources (no truncation up to `reviewMaxChars()`).
- `reasoning_effort: "max"` for this call only (few pairs, highest stakes); temperature 0.2.
- A call that fails or does not parse → `deep.verdict = "error"`; the run continues.
- UI: the pair row shows the deep verdict next to the original one; when both exist the deep one decides the colour; "standard approach" gets its own neutral colour.

- [ ] **Step 1: `_llm.py` rule.** Append to `SYSTEM_PROMPT`: "A brute force or textbook method for a small subtask (e.g. enumerating all subsequences of short strings) is written the same way by most people who attempt that subtask; two solutions sharing only that part are not evidence, even if few contestants attempted it." Run the fork's tests (`python -m pytest tests -k llm`), commit in the submodule, bump it.
- [ ] **Step 2: Write tests** — `TestDeepCheck_SelectsEvidencePairs` (pairs likely_copied / independent with pct 60 / independent with pct 10 → first two checked); `TestDeepCheck_PromptHasSubtasksAndOverlap` (statement with a subtask table is in the prompt; `Overlap small=… large=…` line present; full sources untruncated); `TestDeepCheck_WritesDeepField` (fake reviewer replies `{"verdict":"standard_approach","confidence":0.8,"shared":"subtask-1 brute force","reasons":["…"]}` → `llm.json` pair has `deep.verdict == "standard_approach"`, other fields unchanged); `TestDeepCheck_ErrorIsRecorded`; `TestDeepCheck_UsesMaxEffort`.
- [ ] **Step 3: Run** `go test ./jobs -run DeepCheck` — FAIL. **Step 4: Implement.** **Step 5: Run** `go test ./jobs` — PASS.
- [ ] **Step 6: UI** — `LLMReviewPair.deep?: {verdict; confidence; shared; reasons; overlap_small; overlap_large}`; render it; `npx tsc --noEmit -p .` and eslint on the two files.
- [ ] **Step 7: Commit** `feat(plagiarism): deep LLM check of compare50 pairs with evidence`

### Task 6: Burst review job

**Files:**
- Modify: `claoj/jobs/burst_reference.go` (rename file to `burst_review.go`; `runBurstReference` → `runBurstReview`)
- Modify: `claoj/jobs/review_contest.go` only if a helper is shared (facts line builder takes a clock-time mode)
- Test: `claoj/jobs/burst_reference_test.go` → `burst_review_test.go`

**Interfaces:**
- Consumes: Tasks 1-3, `shapeIndex` helpers from Task 4, `burstReviewSystem`.
- Produces:
  - `type BurstReviewReport struct{ Review Review \`json:"review"\`; References []burstRefReport \`json:"references,omitempty"\`; Chunks int \`json:"chunks"\` }`; `burstRefReport` loses `MatchPct` and `ReportPath`.
  - `func runBurstReview(ctx context.Context, tx *gorm.DB, flagID uint, problemIDs []uint, gen Generator, rv Reviewer) (BurstReviewReport, error)`
  - `var BurstReviewer = LLMReviewerFromEnv` (replaces `BurstChecker`).

Behaviour:
- Reviewed set: **every** submission of the flag's user with `date BETWEEN window_start AND window_end` (all verdicts), not only `SubmissionIDs`.
- `problemIDs` non-empty → generate `ReviewRefEfforts` references for those problems first (existing `EnsureAllReferences`), reported in `References`. Empty → no generation.
- Prompt (system `burstReviewSystem`, Appendix B): `# PROBLEMS` (per problem: code, name, points, solver count `user_count`, statement, stored off/max/admin refs), `# USER <name> — OWN CODE BEFORE THE WINDOW` (last 6 ACs before `window_start`, each with its `Fingerprint`), `# FACTS` (window, flag signals JSON, one line per submission as in Task 4 with clock time `@HH:MM:SS` and `(<points>pts, <solvers> solvers)`), `# SUBMISSIONS IN THE WINDOW`, then matched other-user code.
- SIMILAR here: compare with other users' AC on the same problem dated before the submission (latest 30 per problem); flag at `>= simMinBurst` (and `large >= simMinLarge`) as `SIMILAR <p>% to <user> #<id> (earlier AC; <k>/<n> earlier ACs match >=70%)`. `AI_REF_SIMILAR <p>% to ref<id>` at `>= simMinContest`.
- Size: if the message exceeds `reviewMaxChars()`, split the window's problems (in first-submission order) into the fewest chunks that fit; each chunk carries baseline + the full FACTS block + only its problems and submissions; merge: verdict = most severe, evidence and problems concatenated, summary of the most severe chunk; `Chunks` = count.
- Handler stores `BurstReviewReport` JSON in `reference_report`, `reference_status` `done`, or `failed` with `{"error": …}` plus whatever review exists. Handler sets `reference_status = "running"` when it starts.

- [ ] **Step 1: Write tests** —
  - `TestBurstReview_CoversWholeWindow`: flag `SubmissionIDs` lists 2 ACs, the window also holds a WA and a third AC → prompt contains all four IDs; `allowed` has all four.
  - `TestBurstReview_NoProblemsNoGeneration`: fake generator not called; refs already stored appear in the prompt.
  - `TestBurstReview_ChosenProblemsGenerateOffAndMax`.
  - `TestBurstReview_BaselineIncluded`: user's ACs before the window appear under `OWN CODE BEFORE THE WINDOW`, at most 6, newest first.
  - `TestBurstReview_SimilarToEarlierAC`: another user's earlier AC renamed → `SIMILAR` with `earlier AC`.
  - `TestBurstReview_ChunksWhenOverBudget`: `COMPARE50_LLM_REVIEW_MAX_CHARS` small → fake reviewer called twice, each prompt contains every FACTS line, merged verdict is the worse one, `Chunks == 2`.
  - `TestBurstReview_HandlerStoresReport`: `HandleBurstReferenceTask` → flag `reference_status == "done"`, report unmarshals into `BurstReviewReport`.
- [ ] **Step 2: Run** `go test ./jobs -run BurstReview` — FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** `go test ./jobs` — PASS.
- [ ] **Step 5: Commit** `feat(burst): LLM review of every submission in a flag's window`

### Task 7: Start burst reviews automatically; admin endpoint

**Files:**
- Modify: `claoj/jobs/burst_review.go` (`EnqueueBurstReference(flagID uint, problemIDs []uint, delay time.Duration) error` with `asynq.ProcessIn(delay)` and `asynq.Unique(delay + 15*time.Minute)`, duplicates return nil)
- Modify: `claoj/jobs/burst.go` (`HandleBurstScoreTask`: after `burst.Score` returns a non-nil flag with `Status == "open"` and `ReferenceStatus != "running"`, enqueue with `nil` problems and `burstReviewDelay = 10 * time.Minute`, so a still-growing burst is reviewed once it settles)
- Modify: `claoj/api/v2/admin_burst.go:252-324` (empty `problem_ids` now means review only, no generation; the 5-problem cap applies only to chosen problems; LLM check uses `jobs.BurstReviewer()`; delay 0)
- Test: `claoj/jobs/burst_test.go`, `claoj/api/v2/admin_burst_test.go`

- [ ] **Step 1: Write tests** —
  - `TestBurstScore_EnqueuesDelayedReview`: stub `EnqueueBurstReference` records `(flagID, nil, 10m)` after a score creates a flag.
  - `TestBurstScore_SkipsRunningReview`: flag already `running` → no enqueue.
  - `TestBurstScore_SkipsDecidedFlag`.
  - `TestAdminBurstReferenceCheck_EmptyMeansReviewOnly`: POST without body → enqueued with empty problems, delay 0.
  - `TestAdminBurstReferenceCheck_CapsChosenProblems`: 7 chosen → 5 passed.
- [ ] **Step 2: Run** — FAIL. **Step 3: Implement.** **Step 4: Run** `go test ./jobs ./api/...` — PASS.
- [ ] **Step 5: Commit** `feat(burst): review new flags automatically after they settle`

### Task 8: Admin UI

**Files:**
- Modify: `claoj-web/src/lib/adminApi.ts:1140-1171` (types)
- Modify: `claoj-web/src/app/[locale]/admin/plagiarism/AiTab.tsx`
- Modify: `claoj-web/src/lib/burstFlag.ts:60-80`, `claoj-web/src/app/[locale]/admin/burst-flags/[id]/page.tsx`
- Modify: message files under `claoj-web/messages/` for new strings (vi and en)

**Interfaces:**
- Consumes: JSON from Tasks 5-6.
- Produces TS types: `ReviewEvidence {kind:'ai'|'copy'|'other'; text:string; submissions:number[]}`, `Review {verdict:'clean'|'suspicious'|'likely_cheat'|'error'|'not_reviewed'; summary:string; evidence:ReviewEvidence[]|null; problems?:{submission:number; verdict:'own'|'unclear'|'not_own'}[]; note?:string}`, `AIRow = Review & {username; facts:{rewrites; above_history; prev_max_points; rating_before; speed_inversion}; matches:{submission_id; other_user; other_submission_id; pct; earlier; ai_ref}[]|null}`, `AIReport {generated_at; model; rows; problems}`, `BurstReviewReport {review: Review; references?: …; chunks: number}`.

Behaviour:
- Wording: the model's output is advice for admins, who decide. Label the column "Gợi ý" / "Suggestion" (not "verdict"), and show the evidence before the label when a row is expanded.
- AiTab: one row per contestant: suggestion badge, username, summary; filter chips by verdict, default hiding `clean`; a row expands to evidence bullets (kind tag, text; each cited ID links to `/submission/<id>`), facts, and matches (link to the other submission). Keep the reference manager section as is.
- Burst flag page: replace the compare50 result table with the review: verdict, summary, evidence (same component as AiTab — put it in `claoj-web/src/components/admin/ReviewEvidence.tsx`), and next to each submission row in the existing list an own / unclear / not_own mark from `review.problems`. The problem picker stays, labelled as optional reference generation; the button reads "Review again". An old-shape `reference_report` (array or `{rows}`) shows "Run the review again to see results".
- [ ] **Step 1:** Implement the shared `ReviewEvidence` component and types.
- [ ] **Step 2:** Update AiTab and the burst page.
- [ ] **Step 3: Verify** `cd claoj-web && npx tsc --noEmit -p . && npx eslint src/app/[locale]/admin/plagiarism src/app/[locale]/admin/burst-flags src/components/admin/ReviewEvidence.tsx src/lib/adminApi.ts src/lib/burstFlag.ts` — no errors. Run the app (`run` skill) against a local `ai.json` sample copied from the spike output and check both pages render, filter, and expand.
- [ ] **Step 4: Commit** `feat(web): show LLM review verdicts and evidence for contests and burst flags`

### Task 9: Docs and prod check

**Files:**
- Modify: `docs/deployment.md` (env: `COMPARE50_LLM_REVIEW_MODEL`, `COMPARE50_LLM_REVIEW_MAX_CHARS`; `reasoning_effort` note), `docs/follow-ups.md` (old `/admin/burst-flag/:id/report/*path` compare50 files are no longer produced; endpoint kept for old flags)

- [ ] **Step 1:** Write the doc lines.
- [ ] **Step 2: After deploy**, re-run the plagiarism check for `claojbc14` and the review for burst flag #3; expect tik25_ntnghia, thienan_cpp12, lenhathuyy, Thekin0701 non-clean and flag #3 `likely_cheat`; check backend logs show `reasoning_tokens` > 0 per call.
- [ ] **Step 3: Commit** `docs: LLM cheat review settings`

---

## Appendix A: `contestReviewSystem` (from the tuned test; `%s` = language)

```
You are an experienced competitive-programming judge reviewing one contestant's whole contest for signs that code they submitted is not their own work: generated by an AI assistant (ChatGPT, DeepSeek, Copilot...), or copied from another contestant (pasted or retyped).

You get: every problem's statement and AI-generated reference solutions; then FACTS computed by a program (timeline, style fingerprints, rewrite counts, history) and every submission's full source in time order.

How to judge:
- Look for behaviour, not similarity alone. Strong signals: identifiers translated or renamed in bulk; indentation/brace style that changes inside one file (pasted block); a macro/template block that appears, disappears or switches mid-contest; an empty or skeleton submission seconds before a full one; a jump in technique between two attempts minutes apart; code far above the contestant's history; compile errors only in lines that look hand-edited around otherwise clean code; structure (helper names, loop order, edge-case handling) closely following the AI reference.
- Vietnamese identifiers are NOT a sign of human authorship by themselves: a common trick is to take AI code and rename its variables into Vietnamese. Look for renamed names sitting on an AI-shaped structure, leftover English names next to Vietnamese ones, or camelCase and snake_case mixed in one file (flagged MIXED_NAMING).
- AI_REF_SIMILAR compares code shape (identifiers ignored) with the AI references above, against how close a typical contestant gets. Combined with renamed identifiers it is the classic "AI code, names translated" pattern.
- SIMILAR facts compare code shape with all identifiers ignored, so renaming does not hide a match. A high match to another contestant (well above that problem's typical best match) means shared origin: copied from each other or from the same AI answer. Their code is shown for comparison; cite only this contestant's IDs. When you describe a match, name only what you can see in BOTH codes; never attribute parts of this contestant's code to the other one. Mind the direction: matching a LATER submission of someone else is evidence about them, not about this contestant.
- This rule is ONLY about SIMILAR matches between contestants: a match is NOT evidence when the shared part is the standard approach any contestant would write, especially a brute force for a small subtask listed in the statement (e.g. enumerate all subsequences when lengths <= 7). Few contestants attempting the same subtask makes such a pair look rare without making it copied. Count only what goes beyond the obvious approach: the same unusual helper split, the same odd edge-case handling, the same bug, renamed-but-identical non-standard code. It does not weaken the other signals (template change, skill jump, AI_REF_SIMILAR, skeleton, pasted blocks): a correct standard algorithm can still be AI-written.
- TEMPLATE_CHANGED is computed: macro/alias names this contestant never used before. A personal template that suddenly grows or changes on the hardest problem is a strong signal.
- Typos and many small fixes do NOT prove own work: retyping a friend's or an AI's solution by hand produces exactly that. Judge where the structure came from, not how it was typed.
- Weak alone: tabs vs spaces, a common contest template, short or trivial problems where every solution looks alike, fast solves of easy problems.
- Do not invent facts. Every evidence item must cite the submission IDs it is about (only IDs listed in this contestant's submissions).
- You advise; admins decide. Keep the summary factual, and say what would clear the contestant when the evidence is thin.
- If nothing stands out, say "clean". It is fine and expected for most contestants.

Reply with JSON only, no fence:
{"verdict": "clean" | "suspicious" | "likely_cheat", "summary": "one sentence", "evidence": [{"kind": "ai" | "copy" | "other", "text": "short bold label. then detail", "submissions": [id, ...]}]}
Write summary and evidence text in %s.
```

## Appendix C: `pairDeepSystem` (`%s` = language)

```
You are a senior competitive-programming judge double-checking a plagiarism match before anyone is accused. Two contestants' solutions to the same problem were matched by an automatic checker. You get the full problem statement (including its subtask table), how much of each program the shared part covers with identifiers ignored (overlap of the smaller and of the larger program), who submitted first, each contestant's attempts on this problem, and both full sources.

Decide where the shared code came from:
- "copied": one took it from the other, or both from one source (AI answer, friend, website). Evidence: the same unusual structure or helper split, identical odd edge-case handling, the same bug or dead code, consistent renaming of otherwise identical non-standard code, a style that differs from that contestant's other attempts.
- "standard_approach": the shared part is what most people write for this problem or for one of its subtasks (e.g. the brute force a small subtask invites). Few contestants attempting that subtask does not make it rare.
- "independent": little real overlap.
- "unclear": you cannot tell.
A small overlap of the larger program means the shared part is a minor piece of it; say which piece. Name the shared part concretely before deciding. Cite code from both sides.

Reply with JSON only: {"verdict": "copied" | "standard_approach" | "independent" | "unclear", "confidence": 0.0-1.0, "shared": "what the shared part is", "reasons": [at most 4 short sentences]}
Write "shared" and "reasons" in %s.
```

## Appendix B: `burstReviewSystem` (`%s` = language)

```
You are an experienced competitive-programming judge. A practice-site user was flagged for solving many problems in a short window. Review every submission in the window for signs the code is not their own work: generated by an AI assistant, or copied from another user / an online solution (pasted or retyped).

You get: each problem's statement (with points = difficulty and solver count), AI reference solutions where available, the user's own accepted code from BEFORE the window (their normal style), then FACTS computed by a program and every submission in the window in time order.

How to judge:
- Strong signals: the window's code style differs from the user's own earlier code; many full solutions accepted minutes apart on unrelated, hard problems; identifiers renamed in bulk on an AI-shaped structure; mixed styles inside one file; a template appearing/switching; SIMILAR (identifiers ignored) to another user's EARLIER accepted code well above the problem's typical match; AI_REF_SIMILAR to an AI reference.
- Typos or quick WA->AC fixes do not prove own work. Weak alone: a common template, short easy problems where every solution looks alike.
- Solving fast is the reason for the flag, not evidence by itself; say what in the code supports or contradicts cheating.
- Do not invent facts. Every evidence item cites submission IDs from the window.

Reply with JSON only, no fence:
{"verdict": "clean" | "suspicious" | "likely_cheat", "summary": "one sentence", "evidence": [{"kind": "ai" | "copy" | "other", "text": "short bold label. then detail", "submissions": [id, ...]}], "problems": [{"submission": id, "verdict": "own" | "unclear" | "not_own"}]}
"problems" has one entry per accepted submission. Write summary and evidence text in %s.
```
