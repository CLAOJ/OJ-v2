# Streak Calendar Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A month streak calendar at the top of the Problems page sidebar for signed-in users.

**Architecture:** The streak endpoint returns `solved_counts` (new problems per day, from the streak package's own first-AC days) and `day_ends_at`; a client component renders the month grid, countdown and streak numbers.

**Tech Stack:** Go + GORM (MariaDB / SQLite tests), Next.js + next-intl + React Query + dayjs, Jest + Testing Library.

**Spec:** `docs/superpowers/specs/2026-12-08-streak-calendar-design.md`

## Global Constraints

- `solved_counts` uses exactly the streak replay's source: first AC (`is_archived = 0`) per currently public, non-org-private problem, as a day in the profile's timezone (`time.LoadLocation(profile.Timezone)`, UTC fallback).
- `today` = today's date in that timezone (`"2006-01-02"`); `day_ends_at` = the next midnight there, RFC 3339.
- Shading: the profile heatmap's 5 levels and colours, `level = count == 0 ? 0 : max(1, ceil(count / max * 4))`, max over the shown month. Frozen days ❄. Tooltip vi "{n} bài mới", en "{n} new problems".
- History: back to the month of the earliest solved day; next disabled on the current month.
- Weeks start on Monday. Signed-out visitors see no card.
- vi copy: "Ngày {day} · còn {time}", "Chuỗi hiện tại", "Kỷ lục", "{n} ngày", "Mỗi ngày giải ít nhất một bài mới để giữ chuỗi". en: "Day {day} · {time} left", "Current streak", "Best streak", "{n} days", "Solve at least one new problem a day to keep your streak".
- Git: commit with `git commit -F - <<'EOF'`; messages end with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`; never stage `.superpowers/`, `graphify-out/`, `claoj-web/.impeccable/`, `claoj-web/package-lock.json`; never push.

## Review Focus

1. A user in UTC+7 who solved at 23:30 local time: the day is that local date, not the UTC date.
2. A problem solved twice on different days counts only on its first-AC day.
3. Around midnight the countdown reaches 0 and the card rolls to the new day (refetch), never showing a negative time.
4. A month with a 31st that starts on Sunday needs six grid rows.
5. Archived ACs and private problems never mark a day.

---

### Task 1: `solved_counts`, `today` and `day_ends_at` on the streak endpoint

**Files:** Modify `claoj/streak/refresh.go` (export a helper), `claoj/api/v2/streak.go`; tests in `claoj/streak/refresh_test.go` and the streak API test file (`git grep -l "UserStreak" claoj/api/v2/*_test.go`; create `claoj/api/v2/streak_calendar_test.go` if none fits).

**Interfaces:** Produces `func SolvedCounts(db *gorm.DB, profileID uint) (map[string]int, error)` in package `streak`: `"2006-01-02"` day (profile timezone) → number of problems whose `loadProblemDays(...).FirstSolve` is that day.

- [ ] **Step 1: Failing tests:**
  - `TestSolvedCounts_FirstACInProfileTimezone`: profile timezone `Asia/Ho_Chi_Minh`.
    - Problem P1 AC at `2026-12-01 16:30 UTC` (23:30 local) and again `2026-12-03` → `"2026-12-01"` only.
    - Problem P2 AC at `2026-12-01 17:30 UTC` (00:30 local) → `"2026-12-02"`.
    - An archived AC on P3 and an AC on a private problem → absent.
    - Problem P4 AC at `2026-12-01 10:00 UTC` (17:00 local) → also `"2026-12-01"`.
    - Result: `{"2026-12-01": 2, "2026-12-02": 1}`.
  - API test: `GET /user/:user/streak` for a user with no streak row still returns `solved_counts: {}`, a `today` of the form `YYYY-MM-DD`, and a `day_ends_at` that parses as RFC 3339, later than now and at most 24 h away.
- [ ] **Step 2: Run** `cd claoj && go test ./streak/ ./api/v2/ -run 'SolvedCounts|Streak' -count=1`. Expected: FAIL.
- [ ] **Step 3: Implement.**
  - `SolvedCounts`: load the timezone as `Refresh` does, call `loadProblemDays`, count the `FirstSolve` days.
  - `UserStreak`: add `solved_counts`, `today` and `day_ends_at` to both response shapes (with and without a streak row). `day_ends_at` = midnight of the next local day in the profile's timezone.
- [ ] **Step 4: Run** the same command, then `go vet ./... ; go test -count=1 ./...`. Expected: all pass.
- [ ] **Step 5: Commit** `feat(streak): solved counts and day end on the streak endpoint`.

### Task 2: `StreakCalendar` on the Problems page

**Files:** Create `claoj-web/src/components/streak/StreakCalendar.tsx` and `claoj-web/src/__tests__/components/StreakCalendar.test.tsx`. Modify `claoj-web/src/types/index.ts` (`UserStreak` gains `solved_counts: Record<string, number>; today: string; day_ends_at: string`), `claoj-web/src/app/[locale]/problems/ProblemsPageContent.tsx` (render it first inside the `<aside>` when `user` is set), `src/i18n/vi.json` and `en.json` (a `StreakCalendar` namespace with the copy from Global Constraints).

**Interfaces:**
- Consumes Task 1's fields.
- Produces:
  - `export function StreakCalendar({ username }: { username: string })`, which fetches with queryKey `['user', username, 'streak']`, the profile's key, so the cache is shared.
  - `export function monthGrid(year: number, month: number): (number | null)[][]`, with Monday-first weeks and `null` padding.

- [ ] **Step 1: Failing tests:**
  - `monthGrid(2026, 11)` (December 2026, which starts on a Tuesday):
    - the first row is `[null, 1, 2, 3, 4, 5, 6]`;
    - the last row ends with `31` padded by `null`s;
    - every row has 7 cells.
  - `monthGrid(2026, 7)` (August 2026, which starts on a Saturday and has 31 days) has 6 rows.
  - Rendered with a mocked api returning `{ current: 6, longest: 10, solved_counts: {"2026-12-01": 1, "2026-12-03": 4, "2025-06-10": 1}, frozen_days: ["2026-12-02"], today: "2026-12-08", day_ends_at: <now+1h>, ... }`:
    - day 1 has `data-level="1"`, day 3 `data-level="4"`, day 2 `data-frozen="true"` and `data-level="0"`;
    - day 1's `title` is "1 bài mới";
    - the text shows `6` and `10`;
    - the countdown matches `/\d{2}:\d{2}:\d{2}/`.
  - The previous-month button changes the heading; the next-month button is disabled on the current month; the previous-month button is disabled on June 2025 (the earliest solve).
- [ ] **Step 2: Run** `cd claoj-web && npx jest src/__tests__/components/StreakCalendar.test.tsx`. Expected: FAIL (module not found).
- [ ] **Step 3: Implement.**
  - A card styled like the sidebar's filter card.
  - Today and the initial month come from `today` (parse the string; never the browser clock).
  - The countdown is a 1 s interval to `day_ends_at`, clamped at `00:00:00`. On reaching it, invalidate the query.
  - Cells reuse the heatmap's level colour classes from the profile page; ❄ on frozen days; today is outlined. Use `aria-label`s on the arrow buttons.
- [ ] **Step 4: Run** the test, then `npx tsc --noEmit`, the full `npx jest`, and `npx eslint` on the touched files. Expected: all exit 0.
- [ ] **Step 5: Commit** `feat(web): streak calendar on the Problems page`.
