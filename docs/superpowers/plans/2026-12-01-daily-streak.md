# Daily Solving Streak — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Public daily streaks (new public problem solved per local day) with freezes, a paused/grace state for students who solved everything, backfill, an hourly sweep with a 20:00 reminder, a streak API + leaderboard, and profile/heatmap UI.

**Architecture:** A pure `streak.Replay` replays the rules over one user's per-problem (publish day, first-solve day) pairs and returns the streak state. `streak.Refresh` loads those pairs, replays, and upserts a v2-owned `user_streak` row. It is called from the grading-end hook on AC and by an hourly ticker loop (`jobs.RunStreakSweepLoop`, same pattern as `RunJudgeStatusLoop`) that also backfills on first run and sends reminders.

**Tech Stack:** Go 1.25, Gin, GORM (MySQL / sqlite tests); Next.js 16, React 19, next-intl, jest.

**Spec:** `docs/superpowers/specs/2026-12-01-daily-streak-design.md`

**Prerequisite:** the rating-decay branch is merged (`models.MigrateV2Owned`, `models.V2OwnedModels` exist; DDL guard is gone).

## Global Constraints

- Counted solve = user's first AC on a problem with `is_public = 1 AND is_organization_private = 0` (visibility as of now). Day = AC submission date in `judge_profile.timezone`, UTC if `time.LoadLocation` fails.
- Freezes: +1 when the streak reaches a multiple of 7 (cap 2); auto-used, 1 per fully elapsed missed day in `normal`.
- States `normal` / `paused` / `grace`; `grace_until = publish day of the first new problem + 30 days`, never extended.
- `user_streak.user_id` and all streak keys are **profile ids**; `notification.user_id` is the **auth user id**.
- Reminder: `current ≥ 3`, state `normal`, not solved today, local hour == 20, `reminded_on` ≠ local today, preference `web_on_streak_reminder` true (default true). Web notification only.
- Streak refresh errors are logged and never fail grading.
- Profile API key `streak_days` is renamed `active_days` (API and web type together).
- New UI strings in both `src/i18n/en.json` and `src/i18n/vi.json`.

## Review Focus

1. **Timezone boundary** — an AC at 23:30 local (UTC+7) is that local day, not the next UTC day (Task 2 `TestRefresh_UsesProfileTimezone`).
2. **Rejudge removes the only AC of a day** — next refresh lowers the streak; no stale value (Task 2 `TestRefresh_RejudgeDropsDay`).
3. **Two API replicas run the sweep** — a user still gets one reminder per day (Task 3 `TestSweep_RemindsOncePerDay` runs the sweep twice).
4. **Brand-new user / user with zero ACs** — streak endpoint returns zeros, not 404 or 500 (Task 4 `TestUserStreak_NoRow`).
5. **Invalid or empty timezone string on a profile** — falls back to UTC, no panic (Task 2 `TestRefresh_BadTimezone`).

---

### Task 1: Pure rules — `streak.Replay`

**Files:**
- Create: `claoj/streak/replay.go`, `claoj/streak/replay_test.go`

**Interfaces:**
- Produces:
  - `type Day int32` (days since 1970-01-01); `func DayOf(t time.Time, loc *time.Location) Day`; `func (d Day) Time() time.Time` (UTC midnight).
  - `type ProblemDays struct { Published Day; FirstSolve *Day }`
  - `type Input struct { Problems []ProblemDays; Today Day }`
  - `type State string` with `Normal = "normal"`, `Paused = "paused"`, `Grace = "grace"`
  - `type Result struct { Current, Longest, Freezes int; State State; GraceUntil *Day; FrozenDays []Day; LastSolveDay *Day; SolvedToday bool }`
  - `func Replay(in Input) Result`
  - `const FreezeEvery = 7; const FreezeCap = 2; const GraceDays = 30`

Algorithm (iterate d from the first solve day to `Today`; no solves → zero Result, state normal):
```
solveDays = set of FirstSolve values
for d := first; d <= Today; d++:
  if state == Paused and some problem has Published in (pausedSince, d] and is unsolved at d:
      state = Grace; graceUntil = that problem's Published + GraceDays
  if state == Grace and d > graceUntil: state = Normal
  if d ∈ solveDays:
      current++; longest = max; if current % FreezeEvery == 0 && freezes < FreezeCap: freezes++
      if solvedAll(d): state = Paused; pausedSince = d
  else if d < Today and state == Normal:
      if freezes > 0: freezes--; frozen = append(frozen, d) else current = 0
solvedAll(d) = every problem with Published <= d has FirstSolve != nil && *FirstSolve <= d
```
Keep only `FrozenDays` within the last 365 days of `Today`.

- [ ] **Step 1: Write the failing tests** (table-driven, `Today` fixed, helper `day(n)`):
  - `TestReplay_NoSolves` → zero, `Normal`.
  - `TestReplay_ConsecutiveDays`: solves on days 1–5, Today 5 → Current 5, Longest 5, SolvedToday true.
  - `TestReplay_TodayPendingKeepsStreak`: solves 1–5, Today 6 → Current 5, SolvedToday false.
  - `TestReplay_FreezeEarnedAndUsed`: solves 1–7, miss 8, solve 9, Today 9 → Current 8, Freezes 0, FrozenDays [8].
  - `TestReplay_FreezeCap`: solves 1–21 → Freezes 2 (not 3).
  - `TestReplay_ResetWithoutFreeze`: solves 1–3, miss 4, solve 5, Today 5 → Current 1, Longest 3.
  - `TestReplay_PauseWhenAllSolved`: 2 problems published day 0, solved days 1 and 2, Today 40 → State Paused, Current 2.
  - `TestReplay_GraceThenSolveThenPause`: as above + problem published day 50 solved day 55, Today 60 → Current 3, State Paused, no reset during 50–54.
  - `TestReplay_GraceExpires`: new problem day 50 never solved, Today 85 → State Normal, Current 0 after day 81 (grace_until 80, no freezes).
  - `TestReplay_GraceNotExtended`: problems published day 50 and 70, Today 85 → GraceUntil = 80.
  - `TestReplay_TesterSolvedBeforePublish`: problem published day 10 with FirstSolve day 3 counts as solved for `solvedAll`.
  - `TestDayOf_Timezone`: `2026-12-01T16:30:00Z` in `Asia/Ho_Chi_Minh` → day of 2026-12-01; `17:30Z` → 2026-12-02.
- [ ] **Step 2:** `cd claoj && go test ./streak/` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./streak/ -v` → PASS.
- [ ] **Step 5: Commit** `feat(streak): pure replay of daily streak rules`

---

### Task 2: Storage + `streak.Refresh`

**Files:**
- Create: `claoj/models/user_streak.go`, `claoj/streak/refresh.go`, `claoj/streak/refresh_test.go`
- Modify: `claoj/models/v2_owned.go` (append `&UserStreak{}`, `&NotificationPreference{}`), `claoj/models/notification.go` (add `WebOnStreakReminder bool \`gorm:"column:web_on_streak_reminder;not null;default:1"\``)

**Interfaces:**
- Consumes: `Replay`, `Day`, `DayOf` (Task 1).
- Produces:
  - `type UserStreak struct { UserID uint (pk, profile id); Current int (index); Longest, Freezes int; State string (size 8); GraceUntil, LastSolveDay, RemindedOn *time.Time (date); FrozenDays string (text, JSON array of "YYYY-MM-DD"); UpdatedAt time.Time }`, `TableName() = "user_streak"`.
  - `func Refresh(db *gorm.DB, profileID uint, now time.Time) (streak.Result, error)` — upserts the row; preserves `RemindedOn`.
  - `func loadProblemDays(db *gorm.DB, profileID uint, loc *time.Location) ([]ProblemDays, error)` — one query over public problems LEFT JOIN `MIN(judge_submission.date) WHERE result='AC' AND user_id=?` grouped by problem.

- [ ] **Step 1: Write failing tests** (sqlite, migrate `AuthUser, Profile, Problem, Submission, UserStreak, NotificationPreference`; helpers `mkProblem(public, orgPrivate bool, date)`, `ac(profile, problem, at time.Time)`):
  - `TestRefresh_CountsOnlyPublic`: AC on an org-private problem and a non-public problem → Current 0; AC on a public problem today → Current 1, row persisted.
  - `TestRefresh_FirstACOnly`: ACs on the same problem on day 1 and day 2, now = day 2 → Current 1, SolvedToday false.
  - `TestRefresh_UsesProfileTimezone`: profile `Asia/Ho_Chi_Minh`, ACs at `2026-11-30T16:30Z` (local 23:30 Nov 30) and `2026-11-30T17:30Z` (local Dec 1) on two problems, now = Dec 1 local → Current 2.
  - `TestRefresh_BadTimezone`: timezone `"Mars/Base"` → no error, computed in UTC.
  - `TestRefresh_RejudgeDropsDay`: ACs on two problems on day 1 and day 2, now = day 2 → Current 2; set the day-2 submission to `result='WA'`, Refresh → Current 1, SolvedToday false, row updated.
  - `TestRefresh_PreservesRemindedOn`.
- [ ] **Step 2:** `go test ./streak/ -run Refresh` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./streak/ ./models/` → PASS.
- [ ] **Step 5: Commit** `feat(streak): user_streak table and refresh from submission history`

---

### Task 3: Grading hook, hourly sweep, backfill, reminders

**Files:**
- Create: `claoj/streak/sweep.go`, `claoj/streak/sweep_test.go`, `claoj/jobs/streak.go`
- Modify: `claoj/bridge/handler.go` (`onGradingEnd`, after the submission row is updated), `claoj/main.go` (start the loop next to `RunJudgeStatusLoop`)

**Interfaces:**
- Consumes: `Refresh` (Task 2).
- Produces:
  - `func Sweep(db *gorm.DB, now time.Time) error` — if `user_streak` is empty: backfill = Refresh every profile with ≥ 1 AC; else Refresh rows with `current > 0 OR state IN ('paused','grace')`. Then `remind(db, now)`.
  - `func remind(db *gorm.DB, now time.Time) error` — Global Constraints reminder rule; inserts `models.Notification{UserID: <auth id>, Type: "streak", Title, Message, Link: "/problems"}` and sets `reminded_on` in the same transaction, guarded by `UPDATE ... WHERE reminded_on IS NULL OR reminded_on < ?` affecting 1 row (so two replicas can't both send).
  - `func RunStreakSweepLoop(ctx context.Context, every time.Duration)` in `jobs` — runs `Sweep` once at start, then on a ticker; logs errors. `main.go`: `go jobs.RunStreakSweepLoop(context.Background(), time.Hour)`.
  - Hook: in `onGradingEnd`, when `worstStatus == "AC"` and the problem is public and not org-private: `if _, err := streak.Refresh(db.DB, sub.UserID, time.Now()); err != nil { log.Printf(...) }`.
  - Notification text: if the web renders notifications by `type` through i18n, add keys; otherwise store Vietnamese text — Title "Giữ chuỗi {n} ngày của bạn!", Message "Bạn chưa giải bài mới nào hôm nay. Giải một bài trước nửa đêm để giữ chuỗi." Record which as a Ruling.

- [ ] **Step 1: Write failing tests**:
  - `TestSweep_BackfillsWhenEmpty`: two users with historical ACs, empty `user_streak` → rows for both.
  - `TestSweep_RefreshesBrokenStreak`: row says Current 5 but last AC was 3 days ago, no freezes → after Sweep, Current 0.
  - `TestSweep_RemindsOncePerDay`: user Current 4, not solved today, local time 20:10 → Sweep twice → exactly 1 `notification` row with `user_id` = auth id.
  - `TestSweep_NoReminderWhenOptedOut`, `TestSweep_NoReminderAt19` (local 19:59), `TestSweep_NoReminderWhenSolvedToday`.
  - `TestGradingEnd_RefreshesStreak` in `bridge` tests (follow the existing bridge test setup): grading an AC on a public problem creates/updates the user's `user_streak`.
- [ ] **Step 2:** `go test ./streak/ ./bridge/` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go vet ./... && go test ./...` → PASS.
- [ ] **Step 5: Commit** `feat(streak): refresh on AC, hourly sweep with backfill and reminders`

---

### Task 4: API — streak, leaderboard, active_days, preference

**Files:**
- Create: `claoj/api/v2/streak.go`, `claoj/api/v2/streak_test.go`
- Modify: `claoj/api/router.go` (next to the rating routes, ~line 443), `claoj/api/v2/user.go` (`streak_days` → `active_days`), `claoj/api/v2/notification.go` (GET/PATCH `web_on_streak_reminder`)

**Interfaces:**
- Consumes: `models.UserStreak` (Task 2).
- Produces:
  - `GET /api/user/:user/streak` → `v2.UserStreak` → `{current, longest, freezes, state, grace_until, solved_today, frozen_days}`; `grace_until` `"YYYY-MM-DD"` or null; `solved_today` = `last_solve_day` == today in the profile's timezone; no row → all zero, `state:"normal"`, `frozen_days: []`; unknown user → 404.
  - `GET /api/streaks/leaderboard?page=&limit=` → `v2.StreakLeaderboard`, same envelope as `RatingLeaderboard`; items `{rank, username, current, longest}`; order `current DESC, longest DESC, username ASC`; excludes `is_unlisted` and `current = 0`.

- [ ] **Step 1: Write failing tests**: `TestUserStreak_Returns` (seeded row), `TestUserStreak_NoRow`, `TestStreakLeaderboard_OrderAndFilter` (unlisted and zero excluded, tie broken by longest), `TestUserProfile_ActiveDaysKey` (response has `active_days`, not `streak_days`), `TestNotificationPrefs_StreakToggle` (PATCH false → GET false).
- [ ] **Step 2:** `go test ./api/v2 -run 'Streak|ActiveDays|NotificationPrefs'` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go vet ./... && go test ./...` → PASS.
- [ ] **Step 5: Commit** `feat(api): streak endpoint, streak leaderboard, active_days`

---

### Task 5: Web — profile streak, heatmap frozen days, Streaks tab, settings

**Files:**
- Modify: `claoj-web/src/types/index.ts` (`streak_days` → `active_days`; add `UserStreak`, `StreakLeaderboardEntry`), `claoj-web/src/lib/heatmap.ts` (frozen flag), `claoj-web/src/app/[locale]/user/[username]/UserProfilePageContent.tsx` (header + heatmap ~line 720-760), `claoj-web/src/app/[locale]/ratings/RatingsPageContent.tsx` (tabs), `claoj-web/src/components/settings/NotificationSettingsTab.tsx`, `en.json`, `vi.json`
- Test: `claoj-web/src/lib/__tests__/heatmap.frozen.test.ts`

**Interfaces:**
- Consumes: Task 4 endpoints.
- Produces: `buildHeatmapWeeks(days, levels = 5, frozen: string[] = [])` — cells whose `date` is in `frozen` get `frozen: true` (add `frozen?: boolean` to `HeatmapCell`).
- i18n keys:
  - `profile.streak` "{n}-day streak" / "Chuỗi {n} ngày"; `profile.streakBest` "best {n}" / "dài nhất {n}"; `profile.streakFreezes` "{n} freezes" / "{n} lượt đóng băng"
  - `profile.streakPaused` "Paused — you've solved every problem" / "Tạm dừng — bạn đã giải hết bài"
  - `profile.streakGrace` "New problems! Grace until {date}" / "Có bài mới! Được miễn đến {date}"
  - `profile.streakRule` "Solve one public problem you haven't solved before each day. A 7-day run earns a freeze (max 2) that covers a missed day." / "Mỗi ngày giải một bài công khai chưa từng giải. Mỗi 7 ngày liên tiếp được 1 lượt đóng băng (tối đa 2) để bù một ngày bỏ lỡ."
  - `profile.heatmapFrozen` "Frozen" / "Đóng băng"
  - `ratings.tabRating` "Rating" / "Rating"; `ratings.tabStreak` "Streaks" / "Chuỗi ngày"
  - `settings.notifications.streakReminder` "Remind me at 20:00 if my streak is at risk" / "Nhắc tôi lúc 20:00 nếu chuỗi ngày sắp mất"

- [ ] **Step 1: Failing test** `heatmap.frozen.test.ts`: three days, `frozen: ['<middle date>']` → only the middle cell has `frozen === true`; default call leaves all cells without it.
- [ ] **Step 2:** `npx jest heatmap.frozen` → FAIL.
- [ ] **Step 3:** Implement. Profile header: 🔥 `profile.streak` · `profile.streakBest` · ❄ `profile.streakFreezes`, `title={t('streakRule')}`; paused/grace line in `text-muted-foreground`. Heatmap: frozen cells `bg-sky-300 dark:bg-sky-700` and a legend swatch. Ratings page: two tabs, the Streaks tab fetching `/streaks/leaderboard` with the existing table and pagination (columns rank, user, current, best). Settings: toggle bound to `web_on_streak_reminder`, default true.
- [ ] **Step 4:** `npx tsc --noEmit && npm run lint && npm test` → clean/PASS.
- [ ] **Step 5:** Manual check with the `run` skill if a local API is reachable (profile with a streak and a frozen day, Streaks tab, light/dark, 375px); otherwise record a Ruling.
- [ ] **Step 6: Commit** `feat(web): streak on profile, frozen heatmap days, streak leaderboard`

---

## Deployment note

First API start creates `user_streak` and adds `notification_preference.web_on_streak_reminder`. The first sweep backfills every user with an AC (one replay each; expect a few seconds to a minute). Reminders start at the next 20:00 local hour.
