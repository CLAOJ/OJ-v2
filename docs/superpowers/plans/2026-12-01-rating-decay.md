# Contest Rating in v2 + Inactivity Decay — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Admins can rate/re-rate contests from v2, rating is correct on re-runs, and players rated ≥ 1900 lose 30/60/120/… points per consecutive eligible rated contest they skip (floor 1900), shown on the profile.

**Architecture:** The asynq `rate_contest` job becomes a thin wrapper over `jobs.RateFrom(db, contestID)`, which deletes and recomputes the contest and every later already-rated contest in `end_time` order, writing `judge_rating` (Elo-MMR, unchanged math) and a new v2-owned `rating_decay` table. `judge_profile.rating` stores the displayed (decayed) rating. A new admin endpoint enqueues the job; the profile reads decay rows through the existing rating-history endpoint.

**Tech Stack:** Go 1.25, Gin, GORM (MySQL prod / sqlite tests), asynq; Next.js 16, React 19, Recharts, next-intl, jest.

**Spec:** `docs/superpowers/specs/2026-12-01-rating-decay-design.md`

## Global Constraints

- `DecayFloor = 1900`, `DecayBase = 30`; amount for the k-th consecutive skip = `min(30 × 2^(k−1), displayed_before − 1900)`, inserted only if > 0.
- Decay clears entirely when the player is rated in a rated contest; k restarts at 1.
- Never decay for: private or organization-private contests, authors/curators/testers of the contest, users banned from it, users outside `rating_floor`/`rating_ceiling` (by real rating), users rated in it.
- AutoMigrate runs **only** on v2-owned models (`models.V2OwnedModels`). Never pass a Django model to AutoMigrate in production code.
- `rating_decay.user_id` is a **profile id** (`judge_profile.id`).
- `judge_rating.last_rated` = contest `end_time` (v1 behaviour), not `now()`.
- Rating is admin-triggered only (perm `judge.contest_rating`); no auto-rate on contest end.
- All new UI strings in both `src/i18n/en.json` and `src/i18n/vi.json`.

## Review Focus

1. **Re-rating an old contest when later ones are rated** — results must equal a clean run in order (Task 2 test `TestRateFrom_RerateIsIdempotent`).
2. **A decayed player rejoins** — their displayed rating returns to their real Elo-MMR rating and the doubling restarts at 30 (Task 3 `TestDecay_ClearsAfterCompeting`).
3. **Player near the floor** (e.g. 1915) — loses 15, not 30, and never goes below 1900 (Task 3 `TestDecay_ClampsAtFloor`).
4. **Contest with no eligible participants** — job still succeeds and still applies decay to eligible non-participants (Task 3 `TestDecay_EmptyContest`).
5. **Organization-private contest's decay row on a public profile** — must not leak the contest name to viewers who can't see it (Task 5 `TestUserRatingHistory_HidesPrivateDecay`).

---

### Task 1: Remove the DDL guard and add v2-owned auto-migration

**Files:**
- Delete: `claoj/db/ddl_guard.go`, `claoj/db/ddl_guard_test.go`
- Modify: `claoj/db/db.go` (drop `RegisterDDLGuard(DB)` and rewrite the "must NEVER execute DDL" comment)
- Create: `claoj/models/rating_decay.go`, `claoj/models/v2_owned.go`, `claoj/models/v2_owned_test.go`
- Modify: `claoj/main.go` (after `db.Connect()`), `README.md` (Invariants: "No DDL from v2" bullet), `docs/schema-audit.md` (add a dated section at top)

**Interfaces:**
- Produces:
  - `type RatingDecay struct { ID uint; UserID uint; ContestID uint; Amount int; CreatedAt time.Time }`, `TableName() = "rating_decay"`, unique index `idx_rating_decay_user_contest` on `(user_id, contest_id)`, plain index on `contest_id`.
  - `var V2OwnedModels = []any{&RatingDecay{}}`
  - `func MigrateV2Owned(db *gorm.DB) error` → `db.AutoMigrate(V2OwnedModels...)`

- [ ] **Step 1: Write the failing test** `TestMigrateV2Owned_CreatesRatingDecay` in `models/v2_owned_test.go`: sqlite `:memory:`, call `MigrateV2Owned`, assert `db.Migrator().HasTable("rating_decay")`, `HasIndex(&RatingDecay{}, "idx_rating_decay_user_contest")`, and that inserting two rows with the same `(user_id, contest_id)` errors.
- [ ] **Step 2:** `cd claoj && go test ./models -run TestMigrateV2Owned` → FAIL (undefined).
- [ ] **Step 3:** Implement the two model files. Delete the guard files and its call. In `main.go`: `if db.DB != nil { if err := models.MigrateV2Owned(db.DB); err != nil { log.Fatalf("db: migrate v2 tables: %v", err) } }`.
- [ ] **Step 4:** `go test ./models ./db && go build ./...` → PASS / builds.
- [ ] **Step 5:** Docs: README bullet becomes "**v2 owns the schema.** New v2 tables are created by `models.MigrateV2Owned` (AutoMigrate on v2 models only). Django-era tables change only through reviewed SQL in `scripts/`." Add the same decision with date to `docs/schema-audit.md`.
- [ ] **Step 6: Commit** `feat(db): drop DDL guard, auto-migrate v2-owned tables (rating_decay)`

---

### Task 2: Correct, re-runnable rating (`RateFrom`)

**Files:**
- Modify: `claoj/jobs/rating.go`
- Create: `claoj/jobs/rating_test.go`

**Interfaces:**
- Consumes: `models.RatingDecay` (Task 1).
- Produces:
  - `func RateFrom(db *gorm.DB, contestID uint) error` — whole cascade in one transaction.
  - `func rateContest(tx *gorm.DB, c models.Contest) (touched []uint, err error)` — rates one contest; returns profile ids whose rating changed.
  - `func refreshDisplayedRating(tx *gorm.DB, profileID uint) error` — sets `judge_profile.rating` = latest real rating − decay since last rated contest (NULL if never rated). Task 3 relies on it already subtracting decay.
  - `HandleRateContestTask` becomes: unmarshal payload → `RateFrom(db.DB, payload.ContestID)`.

Algorithm for `RateFrom`:
```
X := contest(contestID); reject if !X.IsRated
seq := [X] + contests with end_time > X.end_time that have ≥1 judge_rating row, ordered by end_time, id
delete judge_rating and rating_decay where contest_id IN seq
for c in seq: touched ∪= rateContest(tx, c)
for p in touched: refreshDisplayedRating(tx, p)
```
`rateContest` = today's participant query + `AND user_id NOT IN (SELECT profile_id FROM judge_contest_rate_exclude WHERE contest_id = ?)`; history queries (`lastRating`, count, performances) restricted to `judge_rating` rows whose contest `end_time < c.EndTime`; `LastRated: c.EndTime`. Elo-MMR call unchanged.

Test helper `setupRatingDB(t)`: sqlite like `setupMossDB` in `moss_test.go`, migrate `AuthUser, Profile, Contest, ContestParticipation, Rating, RatingDecay` + `db.Exec` create `judge_contest_rate_exclude(contest_id, profile_id)`, plus helpers `mkContest(t, db, key, end time.Time) models.Contest` (IsRated, RateAll true) and `join(t, db, contest, profile, score float64)`.

- [ ] **Step 1: Write failing tests**
  - `TestRateFrom_WritesRatingsAtEndTime`: 3 users, scores 300/200/100 → 3 `judge_rating` rows, ranks 1,2,3 in score order, `last_rated == contest.EndTime`, `profile.rating` equals each row's rating.
  - `TestRateFrom_RerateIsIdempotent`: contests A (day 1) and B (day 2), rate A then B, snapshot all `judge_rating` rows (user, contest, rating, mean); `RateFrom(A)` again → no error, identical snapshot, row count unchanged.
  - `TestRateFrom_RespectsRateExclude`: insert exclude row for user u2 → u2 has no rating row; others do.
  - `TestRateFrom_RejectsUnrated`: `IsRated=false` → error, no rows.
- [ ] **Step 2:** `go test ./jobs -run TestRateFrom` → FAIL.
- [ ] **Step 3:** Implement as above.
- [ ] **Step 4:** `go test ./jobs ./scoring` → PASS.
- [ ] **Step 5: Commit** `fix(rating): re-runnable cascade, rate-exclude, last_rated=end_time`

---

### Task 3: Decay inside `rateContest`

**Files:**
- Create: `claoj/jobs/rating_decay.go`, `claoj/jobs/rating_decay_test.go`
- Modify: `claoj/jobs/rating.go` (call `applyDecay` at the end of `rateContest`, append its ids to `touched`)

**Interfaces:**
- Consumes: `rateContest`, `refreshDisplayedRating`, `setupRatingDB` helpers (Task 2).
- Produces:
  - `const DecayFloor = 1900; const DecayBase = 30`
  - `func decayAmount(displayed, k int) int` — `min(DecayBase<<(k-1), displayed-DecayFloor)`, `0` if ≤ 0.
  - `func applyDecay(tx *gorm.DB, c models.Contest, rated map[uint]bool) (decayed []uint, err error)`

`applyDecay`: return nil if `c.IsPrivate || c.IsOrganizationPrivate`. Candidates = profiles whose latest `judge_rating` (contest `end_time < c.EndTime`) has `rating ≥ DecayFloor`, minus `rated`, minus rows in `judge_contest_authors/_curators/_testers/_banned_users` for c, filtered by `c.RatingFloor`/`c.RatingCeiling` against that real rating. For each: `prior` = their `rating_decay` rows for contests with `end_time` after their last rated contest and before c; `displayed = real − Σprior.amount`; `k = len(prior)+1`; insert if `decayAmount(displayed,k) > 0`.

- [ ] **Step 1: Write failing tests** (seed a 2400 player "top" by rating them in an early contest via fixture rows directly in `judge_rating`, `last_rated` = that contest's end).
  - `TestDecayAmount`: `(2400,1)=30, (2370,2)=60, (2310,3)=120, (2190,4)=240, (1950,5)=50, (1915,1)=15, (1900,1)=0, (1850,1)=0`.
  - `TestDecay_DoublesPerConsecutiveSkip`: five rated contests "top" skips → amounts 30,60,120,240,50; `profile.rating` = 1900.
  - `TestDecay_ClearsAfterCompeting`: skip two (−30,−60), then "top" joins contest 3 → `profile.rating` = their new `judge_rating.rating` (no subtraction); skip contest 4 → amount 30.
  - `TestDecay_ClampsAtFloor`: real 1915 → one row amount 15, rating 1900; next skip → no row.
  - `TestDecay_Exemptions`: table-driven, one row each, expect no decay row: contest `IsPrivate`; `IsOrganizationPrivate`; "top" in `judge_contest_testers`; in `_authors`; in `_banned_users`; `RatingCeiling=1899`; real rating 1899.
  - `TestDecay_EmptyContest`: rated contest with zero participations → `RateFrom` nil error and "top" gets amount 30.
- [ ] **Step 2:** `go test ./jobs -run 'Decay'` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./jobs` → PASS (Task 2 tests still green).
- [ ] **Step 5: Commit** `feat(rating): doubling inactivity decay above 1900`

---

### Task 4: Admin "Rate contest" endpoint + button

**Files:**
- Modify: `claoj/api/v2/admin_contest.go` (new handler), `claoj/api/router.go` (next to line 238), `claoj/api/v2/admin_contest_test.go`
- Modify: `claoj-web/src/lib/adminApi.ts` (next to `lock`), `claoj-web/src/app/[locale]/admin/contests/[key]/edit/page.tsx` (header actions, line ~135), `en.json`, `vi.json`
- Modify: admin contest detail response to include `rated: bool` (= any `judge_rating` row for the contest) so the button can say Rate vs Re-rate.

**Interfaces:**
- Produces:
  - `POST /admin/contest/:key/rate` → `v2.AdminContestRate`; middleware `auth.RequireContestEdit(), auth.RequirePerm("judge.contest_rating")`.
  - `var enqueueRating = jobs.EnqueueRating` in `api/v2` (test seam).
  - Responses: 202 `{"queued": true}`; 400 `apiError("contest is not rated")`; 400 `apiError("contest has not ended")`; 404 unknown key.
  - `adminContestApi.rate(key: string) => api.post<{ queued: boolean }>(`/admin/contest/${key}/rate`)`
  - i18n keys under `admin.contests`: `rateButton` ("Rate contest" / "Tính rating"), `rerateButton` ("Re-rate" / "Tính lại rating"), `rateConfirm` ("Ratings for this contest and every later rated contest will be recalculated, including inactivity decay. Continue?" / "Rating của kỳ thi này và mọi kỳ thi có rating sau nó sẽ được tính lại, kể cả phần trừ điểm vắng mặt. Tiếp tục?"), `rateQueued` ("Rating queued" / "Đã xếp hàng tính rating").

- [ ] **Step 1: Write failing tests** in `admin_contest_test.go`, stubbing `enqueueRating` to record ids:
  - `TestAdminContestRate_Queues`: ended rated contest, user with `contest_rating` → 202, stub called with contest id.
  - `TestAdminContestRate_RejectsUnratedAndRunning`: `IsRated=false` → 400; `EndTime` in future → 400; stub not called.
  - `TestAdminContestRate_RequiresPerm`: no perm → 403.
- [ ] **Step 2:** `go test ./api/v2 -run AdminContestRate` → FAIL.
- [ ] **Step 3:** Implement handler + route + `rated` field.
- [ ] **Step 4:** `go test ./api/...` → PASS.
- [ ] **Step 5:** Web: button (`variant="outline"`, `TrendingUp` icon) shown only when `contestData.is_rated`; `window.confirm(t('contests.rateConfirm'))`, `useMutation` → `toast.success(t('contests.rateQueued'))`, errors via `apiErrorMessage`. `npm run lint && npx tsc --noEmit` → clean.
- [ ] **Step 6: Commit** `feat(admin): rate/re-rate contest from v2`

---

### Task 5: Rating history API with rank and decay rows

**Files:**
- Modify: `claoj/api/v2/user.go:259-289` (`UserRatingHistory`), add test in `claoj/api/v2/user_public_test.go` (it already migrates `models.Rating`)
- Modify: `claoj-web/src/types/index.ts` (rating history entry type)

**Interfaces:**
- Produces: each entry `{ kind: "rating"|"decay", date, rating, contest, contest_key, rank, amount }`. `rating` rows: `rank` = `judge_rating.rank`, `amount` = 0. `decay` rows: `date` = contest `end_time`, `rating` = displayed rating after that decay (computed by walking entries in date order: last real rating minus running decay sum since it), `rank` = 0, `amount` = decay amount. Sorted by date ASC; both kinds filtered by the same `auth.VisibleContestFilterFor(c, "jc")`.

- [ ] **Step 1: Write failing tests**
  - `TestUserRatingHistory_IncludesRankAndDecay`: one rating row (rank 4, rating 2400) then decay rows 30 and 60 → 3 entries; `[0].kind="rating", rank=4`; `[1].kind="decay", amount=30, rating=2370`; `[2].rating=2310`.
  - `TestUserRatingHistory_HidesPrivateDecay`: decay row on an organization-private contest, anonymous viewer → that entry absent.
- [ ] **Step 2:** `go test ./api/v2 -run UserRatingHistory` → FAIL.
- [ ] **Step 3:** Implement (two queries, merge in Go).
- [ ] **Step 4:** `go test ./api/...` → PASS.
- [ ] **Step 5: Commit** `feat(api): rating history with contest rank and decay entries`

---

### Task 6: Profile chart tiers, decay rows, ratings-page explainer

**Files:**
- Modify: `claoj-web/src/lib/utils.ts` (export tier bands), `claoj-web/src/app/[locale]/user/[username]/UserProfilePageContent.tsx:553-660`, `claoj-web/src/app/[locale]/ratings/RatingsPageContent.tsx`, `en.json`, `vi.json`
- Test: `claoj-web/src/lib/__tests__/ratingBands.test.ts` (follow existing jest location if `__tests__` differs — check `jest.config`)

**Interfaces:**
- Consumes: history entry type from Task 5.
- Produces: `export function ratingBands(): { from: number; to: number | null; fill: string; title: string }[]` — one per tier from `RATING_VALUES`/`RATING_TIERS` (first `from` 0, last `to` null), `fill` a hex colour (add a `hex` field to each tier object, same hue as its `bg` class).
- i18n: `profile.missedContest` ("Missed: {contest}" / "Vắng: {contest}"); `ratings.decayExplainer` ("Rated 1900+? Skipping a rated contest you could enter costs 30 points, then 60, 120… for each one in a row (never below 1900). Compete to get them back." / "Rating từ 1900 trở lên? Mỗi kỳ thi có rating bạn được tham gia mà bỏ lỡ sẽ bị trừ 30 điểm, rồi 60, 120… cho mỗi kỳ liên tiếp (không thấp hơn 1900). Tham gia thi để lấy lại.").

- [ ] **Step 1: Failing test** `ratingBands`: length = `RATING_VALUES.length + 1`; `[0].from=0`, `[3].from=1600, [3].to=1900`, `[4].from=1900, [4].title='Candidate Master'`; last `to === null`; bands contiguous (`b[i].to === b[i+1].from`).
- [ ] **Step 2:** `npx jest ratingBands` → FAIL.
- [ ] **Step 3:** Implement `ratingBands`. Chart: a Recharts `ReferenceArea` per band (`y1=from`, `y2=to ?? 4000`, `fillOpacity 0.12`, `ifOverflow="hidden"`) behind the `Area`, plus `ReferenceLine y={1900} strokeDasharray="4 4"`; chart data uses all entries so decay steps show. Table: `rank` column shows `entry.rank` for rating rows, `—` for decay rows; contest cell shows `t('missedContest', …)` and `−{amount}` in `text-rose-500` for decay rows; tier title uses `getRankColor(entry.rating)`. Ratings page: explainer line under the title, `text-sm text-muted-foreground`.
- [ ] **Step 4:** `npx jest && npm run lint && npx tsc --noEmit` → PASS/clean.
- [ ] **Step 5:** Manual check with the `run` skill: profile of a user with decay rows in light and dark mode at 375px and desktop; bands visible, 1900 line visible, no horizontal scroll.
- [ ] **Step 6: Commit** `feat(profile): rating tier bands, decay rows, decay explainer`

---

## Deployment note (for whoever ships it)

First API start after deploy creates `rating_decay`. No existing data changes until an admin presses Rate. Re-rating an old contest recomputes every later rated contest and applies decay retroactively for that span; announce before doing that on prod.
