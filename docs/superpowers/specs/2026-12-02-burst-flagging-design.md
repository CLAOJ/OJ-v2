# Burst flagging (AI-assisted achievement farming in practice)

Date: 2026-12-02. Status: approach A approved in conversation; doc pending review.
Depends on: `2026-12-02-user-restrictions-design.md` (ships first).

## Why

On 2026-12-01 user TC___CTVG submitted 31 practice solutions in 27 minutes
(#191031–#191061), 7 different problems in one minute, including a national-team
problem. 27 of the ACs carry ChatGPT-style fingerprints. The burst earned `solver` L1
and `pioneer` L1; `pioneer` is zero-sum (first solver of a public problem), so it was
taken from a real student. Contests already have an AI check
(`claoj/jobs/ai_detect.go`); practice has nothing.

Goal: find such bursts automatically and put them in front of an admin, who decides.
The system never punishes on its own.

## Goals

- Flag practice bursts within minutes of the AC that completes them.
- Rank flags so the clearest cases come first, with the evidence on one page.
- Let the admin act from the flag: dismiss, restrict (project 1), archive the burst
  (strip its points and badges), run the LLM reference check.
- Cheap: no LLM call unless an admin asks for it.

## Non-goals

- Judging single submissions as AI or not.
- Blocking or delaying submissions or verdicts.
- Contest submissions (the contest checker covers them).

## Anti-goals

- Automatic punishment. A flag changes nothing for the user until an admin acts.
- Showing the user why they were flagged (fingerprints are easy to dodge once known).
- Slowing grading: a check failure is logged and never fails grading.

## Evidence from prod data (2026-12-02)

63,659 ACs (2021–now), first AC per user × problem, 1,326 users with ≥3 solves:

- New problems solved in a 30-minute window: median 2, p90 5, p99 11, p99.9 27.
- ~12 users have bursts as large as TC___CTVG's; none show AI fingerprints. They are
  personal archives with macro templates (`ntkkdl`, 41/hour), textbook homework sets
  (`NgocTran1TiK26`, `kntt10_*` Python), or contests (`nguyenhoangthang` 38/39 contest
  submissions). Speed alone would flag ~10 humans per cheater, but the volume is tiny
  (~a dozen users in 5 years above the default trigger).
- Problem points do not measure difficulty: `qg26_g11` (national team) is worth 2;
  nearly all problems are worth 1–4.3; 18 ACs are on 100-point problems.
- Fingerprints separate the case cleanly: TC___CTVG 27/27 ACs have an
  `if (!(cin >> ...))` / `if (cin >> ...)` input guard and per-header includes without
  `bits/stdc++`; the 11 other top bursts have 0–1 and 0–5.
- Load: 2026 averages ~51 ACs/day; the busiest hour on record had 147.

## Approaches considered

- **A. Check in the AC hook (chosen).** `afterAccepted` (`claoj/bridge/handler.go`)
  already runs streak and achievements per AC and is idempotent. Inline trigger query,
  background task for the rest.
- B. A job every minute over new ACs since a stored watermark. Decoupled, but adds up
  to a minute of delay (after `pioneer` notifications go out) and a watermark to keep.

## Design

### Trigger (every AC, inline, cheap)

In `afterAccepted`, after the existing hooks, for practice ACs only (no contest
participation, or a **virtual** participation — virtual counts as practice, as in
project 1):

- Count the user's distinct problems whose **first** AC falls in the last
  `BURST_WINDOW` (default 30 min), practice (incl. virtual) only, `is_archived = 0`.
- If the count ≥ `BURST_MIN_PROBLEMS` (default 12), enqueue an asynq task
  `burst:score` for the user (deduplicated per user while one is queued).

Defaults are constants overridable by env vars (`BURST_WINDOW`, `BURST_MIN_PROBLEMS`).
No settings screen.

### Scoring (background task)

`burst:score` builds or extends **one open flag per user**: if the user has an open
flag whose window ends within `BURST_WINDOW` of the new ACs, it is extended; otherwise
a new flag opens. Signals stored on the flag:

| signal | meaning |
|---|---|
| `problems` | distinct new problems in the burst |
| `lifetime_share` | burst problems ÷ the user's lifetime solved problems (TC___CTVG 27/29) |
| `hardness_jump` | the burst's hardest problem (by fewest distinct solvers) vs the hardest the user solved before the burst |
| `fingerprint_share` | share of burst sources matching the AI fingerprints (input guard, per-header includes without `bits/stdc++`) |
| `cascade_indent` | sources where most lines are indented deeper than the line before (paste artifact) |
| `blank_templates` | submissions equal to the language's default template (`claoj-web/src/lib/codeLanguage.ts`) |

`score` is a weighted sum used only to sort the queue; exact weights are the builder's
call, with `fingerprint_share` and `lifetime_share` weighted highest. Fingerprints and
reasons are never exposed to the user.

### Data

New v2-owned table `burst_flag`: `id, user_id, status (open|dismissed|actioned),
window_start, window_end, submission_ids (JSON), signals (JSON), score, created_at,
updated_at, decided_by, decided_at, decision_note, reference_status (none|running|
done|failed), reference_report (JSON)`. Add to `scripts/v2_runtime_tables.sql` and
the schema tests.

### Admin

- Admin page "Burst flags": open flags sorted by score, count in the admin nav.
- Flag detail: the burst's submissions (problem, time, verdict, source with diff-free
  view), the signals, the user's restriction history (project 1), and actions:
  - **Dismiss** (with note).
  - **Restrict**: opens the project 1 form prefilled (`source = burst_flag:<id>`).
  - **Archive burst**: sets `is_archived = 1` on the burst's submissions, recomputes
    the user's points and runs `achievement.Recompute` (project 1), and re-evaluates
    `pioneer` for the burst's problems so the next real first solver gets it.
  - **Run reference check**: below.
- Permission: `judge.restrict_user` (project 1) gates the page and all its actions;
  no separate review permission.

### LLM reference check (only on suspicion, cache first)

The LLM never runs per submission, per AC, or automatically on a flag. It runs only
when an admin, looking at an open flag, clicks **Run reference check**.

- **Cache first.** References in `plagiarism_ai_reference` are permanent per problem ×
  language (`judge_language.common_name`, so all C++ variants share them) and tagged
  `model/effort`. Any existing reference counts, whatever made it: a contest run, an
  earlier flag, or an admin-uploaded solution (`origin = admin`). A problem × language
  that already has references costs no LLM call.
- **Only what is missing.** For a problem × language with no references, generate
  efforts **`off` and `max` only** (2 calls). Problems whose statement is too short
  are skipped as today (`aiStatementMinChars`).
- **Capped.** At most `BURST_REF_MAX_PROBLEMS` (default 5) problems per check, chosen
  hardest first (fewest distinct solvers), since easy problems prove little. The
  admin can tick other problems on the flag page instead. The page shows, before
  running, how many problems already have cached references and how many LLM calls
  the check will make.
- Then compare50 matches the burst's sources against the references (CPU only),
  storing match percentages in `reference_report`.
- Contests keep all 5 levels. Today `EnsureAllReferences`
  (`claoj/jobs/ai_generate.go`) always tops up to `aiRefsPerLang` (5) using
  `aiGenEfforts`; it gains an efforts parameter. The contest job passes all five; the
  burst check passes `off` and `max`. References are stored per problem × language ×
  effort in `plagiarism_ai_reference`, so a later contest only generates the missing
  three levels.
- Needs `COMPARE50_LLM_*` configured; the button is disabled with a note otherwise.

## Load

Per AC: one indexed query on `judge_submission` by `user_id` (well under the
~13 queries the achievement engine already runs per AC). Only on trigger: a few
queries plus regexes over ~30 sources. LLM cost only on admin request for a flag: at
most 2 generations × `BURST_REF_MAX_PROBLEMS` (10 calls), and zero for problems with
cached references.

## Left to the builder

Signal weights, flag page layout, dedupe mechanics for the asynq task, i18n strings.
