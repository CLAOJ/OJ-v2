# AI cheat review: the model reads everything (contests and burst flags)

Date: 2026-12-03. Status: draft for approval. Backed by a throwaway test on prod data (see Evidence).

## Why

After contest claojbc14 an admin pasted contestants' code into a strong model and got findings the
current AI check never produced: variables translated from English to Vietnamese, 4-space blocks
pasted into tab-indented code, an empty skeleton submitted 11 s before the real one, a mid-contest
switch to a different macro template, a skill jump between two attempts 34 minutes apart, compile
errors only in the hand-edited line, and two contestants sharing one skeleton.

The current checks cannot see that:

- **Contest** (`jobs/ai_detect.go`, `jobs/ai_generate.go`): generates up to 5 solutions per problem x
  language (one per thinking level, up to 75 min per run) and flags a contestant whose best/first
  attempt matches one at >= 50 % in compare50. Renamed or re-indented code drops under the threshold;
  evidence that spans problems or time is never looked at.
- **Burst flag** (`jobs/burst_reference.go`): an admin ticks at most `BURST_REF_MAX_PROBLEMS` (5)
  problems of a flag that may hold 48; only those get references and a compare50 run.

## Goals

- The model reviews **everything in scope**: in a contest every contestant, every submission, every
  problem; in a burst flag every submission in the flag's window, every problem. No pre-filter and
  no 5-problem cap.
- Each review sees a whole timeline (one contestant's contest, or one user's window), because most
  strong evidence spans problems: template switch, solve speed, skill jump.
- It looks for both kinds of cheating: AI-generated code and code copied from another user (pasted
  or retyped).
- Output: a verdict, short evidence bullets in the style above, each citing the submission IDs it
  rests on, so an admin can open them.
- Provider-neutral, like today: any OpenAI-compatible `/chat/completions` endpoint set through the
  existing `COMPARE50_LLM_URL/_KEY/_MODEL` (prod: Alibaba Model Studio, `deepseek-v4.1-flash`). The
  harness does the heavy lifting: facts computed in Go, a cacheable prompt, a strict output contract.

## Non-goals

- No automatic penalty or status change. Admins read and decide.
- The contestant-vs-contestant compare50 report and its `llm.json` pair review stay as they are.
- No provider-specific client (no Anthropic SDK etc.).

## Anti-goals

- A verdict the model cannot back with cited submissions.
- Reviewing only some contestants or problems because a heuristic thought them clean.
- A run that fails entirely because one call failed.

## Approaches

| | What | Trade-off |
|---|---|---|
| A | Replace everything with the model review | Least code; nothing numeric left if the model misses someone |
| B | Keep the 5-reference match, add the review beside it | Two lists to reconcile; still pays for 5 generations |
| **C (picked)** | Drop the reference *matching*; keep the cheap Go signals and feed them to the model as facts | Model cites real numbers instead of guessing them; one list |

The user picked C, with everyone reviewed, on whatever model `COMPARE50_LLM_*` points at, and asked
for the same treatment of burst flags.

## Evidence from the test (2026-12-03, prod endpoint, `reasoning_effort: high`)

Script: scratchpad `spike_code/review.py` and `burst.py` (throwaway).

- **Contest claojbc14** (32 contestants, 190 submissions): one full run ~4 min with 4 workers,
  ~400 K prompt tokens of which 78-99 % came from the prefix cache, ~100 K reasoning tokens, no
  evidence dropped for bad citations. Both contestants from the admin's write-up were flagged with
  matching evidence (tik25_ntnghia: template switch, 34-min jump, CE only on the edited line).
  Stable across runs: tik25_ntnghia, thienan_cpp12, lenhathuyy, Thekin0701; other borderline
  contestants move between suspicious/likely/clean from run to run.
- **What changed the results:**
  - Asking about AI only made the model clear lenhathuyy, whose kp_arch attempts are a retyped copy
    (91-100 % shape match) of thienan_cpp12's earlier AC: it read the typos as "typed by hand".
    Asking about "AI **or** copied" fixed it.
  - Thekin0701 matched the `off` and `low` references (kp_arch 78 % vs typical 43 %), not `max`.
    With only the `max` reference he came out clean in 4 of 4 runs; with `off` + `max` and an
    AI-similarity fact he was flagged in both runs. Students paste from fast non-thinking chat.
  - Without an explicit direction the model blamed the original author for a copy; saying "the
    other submission was EARLIER/LATER" in the fact fixed it.
  - RESTORE `match_2.html` (Thekin0701 vs tik25_TrinhDucMinh, pair review said `likely_copied`
    0.78) is a false positive: both wrote the textbook subtask-1 brute force (|A|,|B|,|C| <= 7), and
    they were the only two contestants who attempted that subtask. Fixes: a contestant match
    also needs the shared part to be >= 50 % of the larger program (true copies 0.83-1.0, this pair
    0.30); the per-problem "typical match" comes from raw scores; the prompt says a shared
    standard approach is not evidence (pair matches only). Then Minh was clean 3/3, ntnghia
    likely_cheat 3/3.
  - A template *hash* change fired on almost every submission; "new macro/alias names >= 3"
    fires only where it matters (ntnghia's RESTORE: `FORD, SZ, maximum, str`).
  - The output is advice; admins decide. The UI calls it a suggestion.
- **Burst flag #3** (TC___CTVG, 54 submissions over 49 problems, 34 min): one call, 85 s, ~102 K
  prompt tokens. Verdict likely_cheat (admins had actioned it), per-problem 31 own / 13 not own /
  4 unclear, evidence: a copy of another user's earlier AC (74 %, names changed), four problems
  following stored AI references, five new templates in 34 min, hard problems (3-8 solvers)
  accepted seconds apart. All cited IDs valid.

## Design

### 1. References: two levels, `off` + `max`

- **Contest:** `EnsureAllReferences` with efforts `["off", "max"]` (the pair burst already names
  `BurstEfforts`; rename it to something shared). Stored references of those levels are reused;
  admin-added references (`origin = admin`) are kept. Not judged on tests: a sample of what AI code
  looks like, not ground truth. Remove `ContestEfforts`, the compare50 "ai" run in `aiCheck`,
  `aiMatchPct`, `aiTrivialShare`, the S1 signal, and `aiRefsPerLang`.
- **Burst:** no generation by default; stored references for the window's problems are used where
  they exist (the test had them for 7 of 49 and still produced good evidence). An admin can still
  ask for references on chosen problems (the existing picker; keep its cap, since it now only
  limits generation, not review).

### 2. Facts computed in Go (no LLM)

Per submission:

- **Timeline:** time (minutes since participation start for contests, clock time for burst),
  seconds since the previous submission, problem, language, verdict, points; for burst also the
  problem's points and solver count.
- **Style fingerprint:** indentation counts (tab / 2-space / 4-space), camelCase and snake_case
  identifier counts, hash of the `#define`/`using`/`typedef`/`#pragma` block. Flags:
  `MIXED_INDENT` (>= 2 tab lines and >= 2 space lines), `MIXED_NAMING` (both styles present),
  `SKELETON` (the next attempt on the same problem comes within 180 s with >= 2x the lines).
- **Shape similarity, identifiers ignored:** tokens with every non-keyword identifier -> `I`, numbers
  -> `N`, strings -> `S`, `#define` lines, comments and `{}();` dropped; 4-token shingles;
  containment = |A∩B| / min(|A|,|B|); pairs where either side has < 40 shingles score 0. (compare50
  missed Thekin/Minh because macros and braces differ; this found it.) Used for:
  - `SIMILAR x% to <user> #id, which was submitted EARLIER|LATER ...`: best match among other users'
    submissions on the same problem; flagged when >= 60 % and >= the problem's median best match
    + 15 points. Contest: all other contestants. Burst: other users' ACs on that problem before the
    submission (latest 30 per problem), flagged at >= 70 %, with "k of n earlier ACs match".
  - `AI_REF_SIMILAR x% (typical contestant y%)`: best match to the problem's references; same
    thresholds.
  The matched other user's code is appended once, under "for comparison, do not cite".
- **Contest only, kept from today:** rewrites (S3), above pre-contest max points / rating (S4),
  speed inversion.
- **Burst only:** the user's last 6 ACs before the window, in full, as their normal style.

### 3. Prompt

One Go constant per mode (contest, burst), answer language from `COMPARE50_LLM_LANGUAGE`. Rules that
the test showed matter (keep their substance):

- Look for code that is not their own: AI-generated **or** copied from another user, pasted or
  retyped.
- Vietnamese identifiers are not proof of own work; renamed names on an AI-shaped structure, or
  leftover English names next to Vietnamese ones, are the classic pattern.
- Typos and many small fixes do not prove own work; retyping produces exactly that.
- Matching someone's LATER submission is evidence about them, not this contestant. Describe a
  match only with what is visible in both codes.
- Weak alone: tabs vs spaces, a common template, trivial problems, fast solves (for burst: speed is
  why it was flagged, not evidence by itself).
- Every evidence item cites this user's submission IDs. "clean" is the expected answer for most.

Layout for prefix caching (contest): system prompt, then all problems in contest order with their
references, identical for every contestant; then the contestant's facts, their submissions in time
order, then matched code of others. Run one contestant first, then the rest with `aiGenWorkers`.
Burst is one user, so no shared prefix to exploit.

### 4. Model call

- One client shared with `llmGenerator` (move request building into one place). Thinking only via
  the standard `reasoning_effort`; effort "off" is sent as `"none"`; drop DeepSeek's `thinking`
  object. Verified on prod's endpoint: no field and `"high"` both think, `"none"` does not. `/models`
  has no thinking info; each reply has `reasoning_content` and
  `usage.completion_tokens_details.reasoning_tokens`, which we log per call. Caveat: DeepSeek's own
  API reportedly ignores `"none"` (BerriAI/litellm#27453), so there "off" would still think.
- Review: `reasoning_effort: "high"` (`max` took 3-5x longer in the test without changing the
  verdict), temperature 0.2. Optional `COMPARE50_LLM_REVIEW_MODEL` overrides the model for reviews.
- Size: if one prompt would exceed a configurable budget (default 400 K chars, ~130 K tokens; the
  49-problem burst was 267 K chars), contest: keep AC + first/last attempt per problem in full and
  reduce the rest to their facts line; burst: split the window's problems into chunks that fit,
  each chunk with the baseline and the full timeline facts, and merge the results.
- Retries as in `llmGenerator.post`; one re-ask with the parse error on bad JSON; then
  `verdict: "error"` for that contestant/flag and the run goes on. Contest budget: contestants not
  reached in time get `not_reviewed`.

### 5. Output contract

```json
{"verdict": "clean | suspicious | likely_cheat",
 "summary": "one sentence",
 "evidence": [{"kind": "ai | copy | other", "text": "...", "submissions": [123, 456]}],
 "problems": [{"submission": 123, "verdict": "own | unclear | not_own"}]}
```

`problems` (one entry per AC) is burst only. Go validates: evidence citing an ID outside the
reviewed set, or citing nothing, is dropped; `likely_cheat` with fewer than 2 remaining evidence
items becomes `suspicious`.

Because borderline verdicts vary between runs, the UI shows the evidence first and the verdict as a
sort key, and a re-run button replaces the result.

### 6. Where results go

- **Contest:** `ai.json` keeps its path; one row per contestant (verdict, summary, evidence with
  submission links, the Go facts, note `error` / `not_reviewed` / `truncated`). `AiTab.tsx` lists
  everyone with a verdict filter (default: hide clean), rows expand to evidence.
- **Burst:** the flag's `ReferenceReport` / `ReferenceStatus` carry the review (verdict, summary,
  evidence, per-problem verdicts). The flag page (`admin/burst-flags/[id]`) shows it with the
  per-problem own / unclear / not_own marks next to each submission.

## Calls made without asking (check these)

- Contest review runs inside the existing plagiarism run (same button, same job).
- **Burst review starts automatically when a flag is created** (one call, ~1.5 min on prod); the
  admin page keeps a re-run button. Flags are rare (3 so far), so the cost is small.
- Burst does not generate references for all window problems; it uses stored ones.
- References are not judged on tests. Verdicts are advisory.

## Left to the builder

- Exact thresholds (the test values above are a starting point) and the size budget.
- Prompt wording beyond the rules above.
- Tests: pure-Go tests for tokenising/similarity, fingerprint flags, timeline, chunking, and output
  validation, with a fake reviewer returning canned JSON. No live LLM in tests.
