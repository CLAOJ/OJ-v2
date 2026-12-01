# Burst Flagging Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Flag practice solve bursts at AC time into an admin review queue, scored by cheap signals, with an admin-triggered, cache-first LLM reference check and actions (dismiss, restrict, archive burst).

**Architecture:** `afterAccepted` runs one indexed count per practice AC; at the threshold it enqueues an asynq task that opens or extends one open `burst_flag` per user and stores signals and a score. Admin endpoints list, decide, archive and request a reference check; the reference check reuses `EnsureAllReferences` (with a new efforts parameter) and the contest `aiCheck`.

**Tech Stack:** Go (gin, gorm, asynq), Next.js + TypeScript.

**Spec:** `docs/superpowers/specs/2026-12-02-burst-flagging-design.md`
**Requires:** `docs/superpowers/plans/2026-12-02-user-restrictions.md` merged first (uses `restriction.*`, `judge.restrict_user`, `achievement.Recompute`, `achievement.RecheckFirstSolvers`).

## Global Constraints

- Practice = submission with no contest participation, or one whose participation has `virtual <> 0`. SQL shape: `LEFT JOIN judge_contestsubmission cs ON cs.submission_id = s.id LEFT JOIN judge_contestparticipation cp ON cp.id = cs.participation_id WHERE (cp.id IS NULL OR cp.virtual <> 0)`.
- Env-overridable defaults: `BURST_WINDOW=30m` (Go duration), `BURST_MIN_PROBLEMS=12`, `BURST_REF_MAX_PROBLEMS=5`.
- A flag changes nothing for the user. Signals and reasons are never returned by any non-admin endpoint.
- Grading never fails because of this feature: every error in the hook is logged and swallowed.
- LLM runs only from the admin **Run reference check** action. Burst efforts are exactly `["off","max"]`; contests keep all five (`aiGenEfforts`). A problem × language with **any** `plagiarism_ai_reference` row (any origin) gets no LLM call.
- Permission for every endpoint and page: `judge.restrict_user`.

## Review Focus

1. A burst that straddles two windows (12 problems in 30 min, then 10 more 20 min later) must stay one flag, not two. → Task 3 test `TestScore_ExtendsOpenFlag`.
2. A flag that was dismissed must not be reopened by the same ACs when the task re-runs; only new ACs after the decision can open a new flag. → Task 3 test `TestScore_DismissedNotReopened`.
3. A user already holding `no_rewards` (their ACs are archived at AC time) must not trigger flags. → Task 2 test `TestTrigger_IgnoresArchived`.
4. Live contest ACs never count; virtual ones do. → Task 2 tests.
5. Reference check with the LLM unconfigured returns a clear 409 and starts nothing. → Task 5 test `TestReferenceCheck_NoLLM`.

---

### Task 1: Efforts parameter for reference generation

**Files:**
- Modify: `claoj/jobs/ai_generate.go:204-250` (`EnsureReferences`, `EnsureAllReferences`), every caller (`rtk grep -rn "EnsureAllReferences\|EnsureReferences(" claoj`)
- Test: `claoj/jobs/ai_generate_test.go`

**Interfaces:**
- Produces: `EnsureAllReferences(ctx, tx, gen, targets []aiGenTarget, budget time.Duration, efforts []string) (map[[2]string]string, error)`; `EnsureReferences(ctx, tx, gen, p models.Problem, lang string, efforts []string) (string, error)`; exported `var BurstEfforts = []string{"off", "max"}`; `ContestEfforts = aiGenEfforts`.
- Top-up target becomes `len(efforts)` instead of `aiRefsPerLang`; iterate `efforts` instead of `aiGenEfforts`; sort by index in `efforts`. Contest callers pass `ContestEfforts`.

- [ ] **Step 1:** Test `TestEnsureAllReferences_BurstEffortsOnly`: fake generator, empty table → exactly 2 calls with efforts `off`, `max`. Test `TestEnsureAllReferences_ContestTopsUpMissing`: table holds `model/off` and `model/max` → contest call generates exactly `minimal`, `low`, `high`.
- [ ] **Step 2:** `go test ./jobs/ -run EnsureAllReferences` → FAIL.
- [ ] **Step 3:** Implement; update callers.
- [ ] **Step 4:** `go test ./jobs/` → PASS.
- [ ] **Step 5:** Commit `feat(ai): efforts parameter for reference generation`.

### Task 2: Model, config, trigger query, hook

**Files:**
- Create: `claoj/models/burst_flag.go`, `claoj/burst/config.go`, `claoj/burst/trigger.go`, `claoj/burst/trigger_test.go`
- Modify: `claoj/models/v2_owned.go`, `claoj/bridge/handler.go` (`afterAccepted`, after the existing hooks)

**Interfaces:**
- Produces:
  - `models.BurstFlag{ID uint; UserID uint /*judge_profile.id*/; Status string /*open|dismissed|actioned*/; WindowStart, WindowEnd time.Time; SubmissionIDs string /*JSON []uint*/; Signals string /*JSON*/; Score float64; DecidedBy *uint; DecidedAt *time.Time; DecisionNote string; ReferenceStatus string /*none|running|done|failed*/; ReferenceReport string /*JSON*/; CreatedAt, UpdatedAt time.Time}`, table `burst_flag`, index `(status, score)`, index `(user_id, status)`.
  - `burst.Window() time.Duration`, `burst.MinProblems() int`, `burst.RefMaxProblems() int` (env with the defaults above; invalid values fall back).
  - `burst.FirstACsInWindow(db *gorm.DB, profileID uint, end time.Time, window time.Duration) ([]FirstAC, error)` where `FirstAC{SubmissionID, ProblemID uint; Date time.Time}`: problems whose earliest practice, non-archived AC by this user lies in `(end-window, end]`.
  - `burst.MaybeEnqueue(db *gorm.DB, sub *models.Submission, now time.Time)`: practice AC only; if `len(FirstACsInWindow) >= MinProblems()`, enqueue `TypeBurstScore` with payload `{"profile_id":N,"at":RFC3339}` and `asynq.Unique(time.Minute)`. Logs errors, returns nothing.
- Hook: call `burst.MaybeEnqueue(db.DB, sub, time.Now())` last in `afterAccepted`.

- [ ] **Step 1: Tests** `TestFirstACsInWindow_CountsFirstACOnly` (a re-AC of an old problem doesn't count), `TestTrigger_IgnoresArchived`, `TestTrigger_IgnoresLiveContest`, `TestTrigger_CountsVirtual`, `TestConfig_EnvOverrideAndFallback`.
- [ ] **Step 2:** `go test ./burst/` → FAIL. **Step 3:** implement. **Step 4:** `go test ./burst/ ./bridge/` → PASS.
- [ ] **Step 5:** Commit `feat(burst): flag model, trigger query, AC hook`.

### Task 3: Signals, scoring task

**Files:**
- Create: `claoj/burst/signals.go`, `claoj/burst/signals_test.go`, `claoj/burst/score.go`, `claoj/burst/score_test.go`, `claoj/jobs/burst.go`
- Modify: `claoj/jobs/server.go` (register handler)

**Interfaces:**
- Produces:
  - `burst.AIFingerprint(src string) bool` — true when the source has an input guard (`if\s*\(\s*!\s*\(\s*cin\s*>>` or `if\s*\(\s*cin\s*>>`) **and** includes `<iostream>` without `bits/stdc++`. Python sources: false.
  - `burst.CascadeIndent(src string) bool` — ≥6 non-blank lines and more than 60% of consecutive non-blank line pairs have strictly deeper leading-space indent than the previous line.
  - `burst.IsBlankTemplate(src, template string) bool` — equal after trimming whitespace at both ends; template from `judge_language.template` of the submission's language.
  - `type Signals struct{ Problems int; LifetimeShare float64; HardnessJump bool; FingerprintShare float64; CascadeIndent int; BlankTemplates int }` (JSON snake_case).
  - `burst.ScoreOf(s Signals) float64 = 3*FingerprintShare + 2*LifetimeShare + 1*min(1, CascadeIndent/5) + 1*bool(HardnessJump) + 0.5*min(1, BlankTemplates/3)` (weights are constants in `score.go`).
  - `burst.Score(db *gorm.DB, profileID uint, at time.Time) (*models.BurstFlag, error)`: take `FirstACsInWindow(at, Window())` plus every non-AC practice submission of the user in that window (for blank templates); if an **open** flag of the user has `WindowEnd >= first.Date - Window()`, extend it (union ids, move `WindowEnd`), else create one — but never include submission ids that already belong to a dismissed or actioned flag. Recompute signals over all ids of the flag:
    - `LifetimeShare` = burst problems ÷ user's distinct solved problems (non-archived).
    - `HardnessJump` = min distinct-solver count over burst problems < min distinct-solver count over problems the user solved before `WindowStart` (true when the user had none before).
    - `FingerprintShare` = share of burst AC sources with `AIFingerprint`.
  - `jobs.TypeBurstScore = "burst:score"`, `jobs.HandleBurstScoreTask(ctx, t *asynq.Task) error`.

- [ ] **Step 1: Tests** `TestAIFingerprint` (true for the `#191058`-style source in the spec's evidence; false for a `bits/stdc++` macro template and for Python), `TestCascadeIndent`, `TestIsBlankTemplate`, `TestScoreOf_Order` (TC-like signals score above a homework-burst profile: `FingerprintShare 0, LifetimeShare 0.9`), `TestScore_CreatesFlag`, `TestScore_ExtendsOpenFlag`, `TestScore_DismissedNotReopened`.
- [ ] **Step 2:** `go test ./burst/` → FAIL. **Step 3:** implement, register handler. **Step 4:** `go test ./burst/ ./jobs/` → PASS.
- [ ] **Step 5:** Commit `feat(burst): signals and scoring task`.

### Task 4: Admin API — list, detail, decision, archive

**Files:**
- Create: `claoj/api/v2/admin_burst.go`, `claoj/api/v2/admin_burst_test.go`
- Modify: `claoj/api/router.go`

**Interfaces:**
- Consumes: `restriction.ActiveAll` / history query from plan 1, `scoring.CalculateProfilePoints`, `achievement.Recompute`, `achievement.RecheckFirstSolvers`.
- Routes (admin group, `auth.RequirePerm("judge.restrict_user")`):
  - `GET /admin/burst-flags?status=open|dismissed|actioned` (default `open`), sorted by `score DESC`, with username, problem count, window, score; plus `open_count`.
  - `GET /admin/burst-flag/:id` → flag, signals, submissions (id, problem code/name, time, verdict, language), the user's restriction history, and `reference_plan`: per candidate problem × language `{problem, language, cached: bool}` for the `RefMaxProblems()` hardest problems, and `llm_calls` = 2 × uncached.
  - `POST /admin/burst-flag/:id/decision` `{"status":"dismissed"|"actioned","note"}` → sets `decided_by/at/note`.
  - `POST /admin/burst-flag/:id/archive` → in one transaction set `is_archived=1` on the flag's submissions; then `CalculateProfilePoints`, `Recompute(profile)`, `RecheckFirstSolvers(problem ids)`; status `actioned` with note `"archived"`.
- Restrict from a flag uses plan 1's `POST /admin/user/:id/restrictions` with `source = "burst_flag:<id>"`; the web then calls `decision` with `actioned`.

- [ ] **Step 1: Tests** `TestAdminBurst_ListSortedByScore`, `TestAdminBurst_RequiresPerm`, `TestAdminBurst_DetailReferencePlan` (one problem with an `origin=admin` reference → `cached:true`, `llm_calls` counts only the rest), `TestAdminBurst_Decision`, `TestAdminBurst_ArchiveStripsPointsAndBadges` (solver level drops, pioneer moves to the next solver).
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** `go test ./api/v2/` → PASS.
- [ ] **Step 5:** Commit `feat(burst): admin flag API`.

### Task 5: Reference check task

**Files:**
- Create: `claoj/jobs/burst_reference.go`, `claoj/jobs/burst_reference_test.go`
- Modify: `claoj/api/v2/admin_burst.go`, `claoj/api/router.go`, `claoj/jobs/server.go`

**Interfaces:**
- Route: `POST /admin/burst-flag/:id/reference-check` `{"problem_ids"?: [uint]}` (default: `RefMaxProblems()` hardest by distinct solvers; at most `RefMaxProblems()` accepted). 409 `{"error":"llm_not_configured"}` when `LLMGeneratorFromEnv()` is nil; 409 when `reference_status == "running"`. Sets `running`, enqueues `TypeBurstReference = "burst:reference"` payload `{"flag_id","problem_ids"}`.
- `HandleBurstReferenceTask`: for each chosen problem × the burst's languages: skip generation when any reference row exists; else `EnsureAllReferences(..., BurstEfforts)`. Then for each problem × language run the contest matcher `aiCheck` with an `aiLang` holding only this user's burst submission (read `aiLang` in `claoj/jobs/ai_detect.go` for its fields), report dir `filepath.Join(PlagiarismDir, "burst", <flag id>)`. Store `reference_report` = `[{problem, language, generated, admin, match_pct, report_path}]`, status `done` (or `failed` with the error).

- [ ] **Step 1: Tests** `TestBurstReference_SkipsCached` (fake generator records zero calls when a reference exists), `TestBurstReference_GeneratesOffAndMax`, `TestBurstReference_StoresMatch` (fake `Checker`), `TestReferenceCheck_NoLLM`, `TestReferenceCheck_CapsProblems`.
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** `go test ./jobs/ ./api/v2/` → PASS.
- [ ] **Step 5:** Commit `feat(burst): admin-triggered reference check`.

### Task 6: Web — burst flags pages

**Files:**
- Create: `claoj-web/src/app/[locale]/admin/burst-flags/page.tsx`, `claoj-web/src/app/[locale]/admin/burst-flags/[id]/page.tsx`, `claoj-web/src/lib/burstFlag.ts`, `claoj-web/src/lib/__tests__/burstFlag.test.ts`
- Modify: `claoj-web/src/app/[locale]/admin/AdminShell.tsx` (nav entry with `open_count` badge, only with `judge.restrict_user`), `claoj-web/src/lib/adminApi.ts`, i18n files

**Interfaces:**
- `burstFlag.ts`: types for list/detail; `signalRows(signals, t)` → labelled rows for the detail page; `formatScore(n)` (one decimal).
- List: table sorted by score (user, problems, window, score, status tabs).
- Detail: signals, submissions (links to `/submission/<id>`), restriction history, actions: Dismiss (note), Restrict (reuse the plan 1 add-restriction form with `source = burst_flag:<id>`, then `decision actioned`), Archive burst (confirm dialog), Run reference check (shows `llm_calls` and cached count before confirming; disabled with a note on 409 `llm_not_configured`; shows the report when `done`).

- [ ] **Step 1:** Jest tests for `signalRows` and `formatScore`.
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** `npm test && npm run lint && npm run i18n:check && npm run build` → pass.
- [ ] **Step 5:** Commit `feat(web): admin burst flag pages`.
