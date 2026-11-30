# Daily solving streak

Date: 2026-12-01. Status: approved in conversation, awaiting doc review.
Second of three engagement projects (rating decay → **daily streak** →
achievements). Builds on rating decay's schema change (`models.MigrateV2Owned`,
DDL guard removed); must start after that branch is merged.

## Why

Contests are the only thing that brings students back, and between contests
nothing asks them to practise. A Duolingo-style streak gives a daily reason:
solve one new problem today to keep the flame going.

## Goals

- A student's streak grows by 1 for each day (in their own timezone) on which
  they solve at least one **public problem they had never solved before**.
- Streak freezes absorb missed days so one bad day does not erase months.
- Students who have solved every public problem are not punished for running
  out of problems.
- Streaks are public: shown on the profile, with a streak leaderboard.
- Existing students start with the streak their history has earned (backfill).
- A daily reminder before the day ends if the streak is at risk.

## Non-goals

- Streak badge next to usernames across the site (comments, rankings).
- Buying/spending freezes, gems, or any currency.
- Problem of the day.
- Achievements (next project; it will read streak values from here).
- Email reminders (web notification only).

## Anti-goals

- A streak kept alive without real practice (re-submitting an old AC,
  solving private/organization problems made trivially easy).
- A streak that disagrees with the submission history (drift after a
  rejudge, a missed job run, a problem changing visibility).
- A top student losing their streak because no unsolved problems exist.

## Rules (decided with the user)

**Counted solve:** the user's first AC ever on a problem that is currently
public (`is_public = 1 AND is_organization_private = 0`). The solve's day is
the AC submission's date in the profile's timezone (`judge_profile.timezone`,
UTC if invalid). Contest submissions count if the problem is public.

**Day outcomes, replayed from the user's first counted solve to today:**

States: `normal`, `paused`, `grace`.

- `normal`
  - solve day → streak +1; when the new streak is a multiple of 7 and
    freezes < 2 → freezes +1.
  - missed day (fully elapsed) → if freezes > 0: freezes −1, day marked
    frozen; else streak = 0.
  - today without a solve yet → nothing (streak still shown alive).
- After any solve day: if the user has solved every public problem whose
  publish date (`judge_problem.date`) ≤ that day → `paused`.
- `paused`: days cost nothing and add nothing. When a public problem with
  publish date after the pause began appears → `grace`, with
  `grace_until = that problem's publish day + 30 days`.
- `grace`: missed days cost nothing; solve days → +1 (freeze earning as in
  normal); solving everything again → `paused`; after `grace_until` with
  problems still unsolved → `normal`. More problems published during grace do
  **not** extend `grace_until` (my call: a steady trickle must not exempt
  someone forever).

```
solved all ──▶ PAUSED ──(new problem)──▶ GRACE (30 days, misses free)
                 ▲                          │ solve new one → +1
                 └──── solved all again ────┘
                                            │ 30 days pass, still unsolved
                                            ▼
                                        NORMAL (daily rule + freezes)
```

Longest streak = max streak value reached during the replay.

## Approaches considered

- **A. Replay from history, cache the result — chosen.** One pure function
  replays the rules over first-solve days and problem publish days; the result
  is stored in `user_streak` and refreshed on AC and hourly. Backfill is the
  same function. Self-corrects after rejudges and visibility changes. Cost: a
  few ms per user per refresh.
- B. Incremental counter + nightly job. Cheaper per event, but drifts,
  needs a separate backfill, and pause/grace states are error-prone
  incrementally. Rejected.
- C. Compute on every request. Correct, but the leaderboard would replay every
  user per page load. Rejected.

## Design

### Pure rules — `claoj/streak/` (new package)

`Replay(in Input) Result`, no DB access.
- `Input{ Problems []ProblemDays; Today Day }` where
  `ProblemDays{ Published Day; FirstSolve *Day }`, one entry per currently
  public problem (`FirstSolve` = the user's first AC day on it, nil if
  unsolved). Problems with NULL `date` count as published at the epoch.
  Solve days = the distinct non-nil `FirstSolve` values.
  "Solved all at day d" = every problem with `Published ≤ d` has
  `FirstSolve ≤ d` (per-problem, not a count: a tester may have solved a
  problem before it was published).
- `Result{ Current, Longest, Freezes int; State string; GraceUntil *date;
  FrozenDays []date; LastSolveDay *date; SolvedToday bool }`.

The builder picks the exact date type (a small `Day` = days since epoch is
fine).

### Storage — new v2-owned table `user_streak`

Added to `models.V2OwnedModels`. Keys by **profile id** (like
`rating_decay`).

| column | type |
|---|---|
| user_id | pk, profile id |
| current | int, indexed |
| longest | int |
| freezes | int |
| state | varchar(8) |
| grace_until | date null |
| last_solve_day | date null |
| frozen_days | text (JSON list of dates in the last 365 days) |
| reminded_on | date null (last day a reminder was sent) |
| updated_at | datetime |

### Refresh

- `streak.Refresh(db, profileID) error`: load the user's first-AC days on
  public problems and the publish days of public problems, `Replay`, upsert.
- On grading end (`bridge.onGradingEnd`): if the submission is AC on a public
  problem, `Refresh` its user. Errors are logged, never fail grading.
- Hourly asynq periodic task `streak:sweep`: refresh every profile whose row
  has `current > 0` or `state IN ('paused','grace')` (others cannot change
  without a solve, which the hook covers). Then reminders (below).
- Backfill: a one-off `streak:backfill` task (also runnable from the sweep
  on first run when `user_streak` is empty) refreshing every profile with at
  least one AC.

### Reminder

In the hourly sweep: for each row with `current ≥ 3`, `state = normal`,
`SolvedToday = false`, local time in the profile's timezone between 20:00 and
20:59, and `reminded_on` ≠ local today → insert a `notification`
(`type = "streak"`, title/message in the user's language, link to `/problems`)
and set `reminded_on`. Respect a new preference column
`notification_preference.web_on_streak_reminder` (default 1); that table is
v2-owned, so it joins `V2OwnedModels`. Notifications key by auth user id
(existing convention): resolve from the profile.

### API

- `GET /api/user/:user/streak` →
  `{current, longest, freezes, state, grace_until, solved_today, frozen_days}`.
- `GET /api/streaks/leaderboard?page=` → paginated
  `{rank, username, current, longest}` ordered by `current DESC, longest DESC`,
  excluding `is_unlisted` profiles and `current = 0`; same pagination shape as
  `/ratings/leaderboard`.
- Profile response: rename `streak_days` → `active_days` (only the web app
  consumes it; rename both sides).
- Notification preferences API/UI gains the streak reminder toggle.

### Web

- Profile header: "🔥 {current} day streak · best {longest} · ❄ {freezes}";
  in `paused` state a muted "Paused — you've solved every problem"; in `grace`
  "New problems! Grace until {date}".
- Heatmap: frozen days in a distinct colour (icy blue), legend entry.
- Streak leaderboard: a "Streaks" tab on the ratings leaderboard page (my
  call; reuses its table and pagination).
- One-line explainer near the profile streak (tooltip): the rules in one
  sentence.
- vi + en strings.

## Decided by the user

Rule A (new public problem per day); streak freeze; pause when every public
problem is solved, with a one-month grace after new problems during which
solves count and misses are free, returning to pause once all are solved
again; public streaks with a leaderboard; approach A (replay + cache).

## Calls I made (check these)

- "Public only" applies to the streak itself, not only to the solved-all
  check.
- Freezes: earn 1 per 7-day multiple, hold max 2, auto-used.
- Grace deadline does not extend when more problems appear during grace.
- A problem's publish day is `judge_problem.date`; a problem made public long
  after its date does not open a grace window. Visibility is taken as it is
  now (a problem later hidden stops counting, retroactively).
- Reminder at 20:00 local, streaks ≥ 3 only, web only, with an opt-out.
- Old profile `streak_days` renamed `active_days`.
- Streak leaderboard lives as a tab on the ratings page.

## Left to the builder

- Date type and JSON shape of `frozen_days`.
- Query shapes for first-AC days (one grouped query per user).
- Leaderboard tab markup.
- Tests: `Replay` table tests covering every transition in the state diagram,
  freeze earn/cap/use, timezone day boundaries, rejudge (an AC removed) and
  idempotent refresh.
