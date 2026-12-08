# Streak calendar on the Problems page

Status: approved 2026-12-08.

## Why

The streak lives on the profile, away from where people practise. A month
calendar in the Problems sidebar (as on neetcode.io/practice) shows at a glance
which days kept the streak, how long today has left, and the current and best
streak.

## What

A card at the top of the Problems page sidebar, for signed-in users only,
showing their own streak:

- Header: month and year, "Ngày 8 · còn 17:51:14" (day of month and a live
  countdown to the end of today).
- A Monday-first month grid (T2 … CN). A day is marked "solved" when it has a
  first AC on a currently public problem (the streak's own rule), "frozen"
  (❄) when a freeze covered it, and today is outlined. Arrows move between
  months; the next month is disabled after the current one.
- Footer: current streak, best streak, and the rule line ("Mỗi ngày giải ít
  nhất một bài mới để giữ chuỗi").

## Decisions

- Data from the existing `GET /api/v2/user/:user/streak`, which gains:
  - `solved_days`: `"YYYY-MM-DD"` days, in the user's timezone setting, of
    every first AC on a currently public, non-org-private, non-archived
    problem. This is the same source as the streak replay
    (`streak.loadProblemDays`), so the calendar and the streak always agree.
  - `today`: today's date (`"YYYY-MM-DD"`) in the user's timezone; the
    calendar opens on its month and outlines it.
  - `day_ends_at`: RFC 3339 time of the next midnight in the user's timezone,
    which the countdown counts to.
- No Streak Repair: freezes stay automatic, as the streak rules do.
- Not shown to signed-out visitors; the filters card stays as it is.

## Non-goals

No change to streak rules, the profile heatmap, reminders or the leaderboard.
