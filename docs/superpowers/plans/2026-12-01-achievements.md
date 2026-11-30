# Achievements — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Built-in levelled/one-off achievements, hidden achievements, admin custom achievements (manual + 4 rule templates), Steam-style rarity, 3 featured badges, unlock notifications and toast.

**Architecture:** New package `claoj/achievement/`: each rule computes a user's current value straight from the DB; `Check(db, profileID, event)` re-evaluates only rules triggered by the event and raises (never lowers) the stored level, notifying on raise. Hooks at grading end, after `jobs.RateFrom`, after `streak.Refresh`, and in the hourly streak sweep (contest-ended detection, backfill, rarity). Definitions (built-in seeded by key + custom) live in one `achievement` table.

**Tech Stack:** Go 1.25, Gin, GORM (MySQL / sqlite tests); Next.js 16, React 19, next-intl, TanStack Query, lucide-react, jest.

**Spec:** `docs/superpowers/specs/2026-12-01-achievements-design.md`

**Prerequisites:** rating decay merged (`jobs.RateFrom`, `models.V2OwnedModels`) and the daily streak plan merged (`streak.Refresh`, `streak.Sweep`, `jobs.RunStreakSweepLoop`, `user_streak`).

## Global Constraints

- "Public problem" = `is_public = 1 AND is_organization_private = 0`. All achievement tables key by **profile id**; `notification.user_id` is the auth user id.
- Levels: thresholds list; level = count of thresholds ≤ value; one-off: level 1 when value ≥ 1. Stored levels never decrease for `builtin`/`template` kinds; only `manual` awards can be revoked.
- Catalogue keys and thresholds exactly as the spec's tables: `solver` 10/50/200/500/1000; `streak` 7/30/100/200/365; `contestant` 1/5/20/50/100; `polyglot` 2/3/5/7/10; `pioneer` 1/5/10/25/50 (hidden); `specialist:{typeID}` 25/50/100/150/200; one-off `first_blood`, `comeback` (≥ 10 non-AC before the AC), `podium` (rank ≤ 3 rated), `tier:{rating}` — exactly five keys `tier:1400` Specialist, `tier:1600` Expert, `tier:1900` Candidate Master, `tier:2200` Master, `tier:2400` Grandmaster (thresholds/names from `lib/utils.ts`), `untouched` (`ac_rate` < 5 and `user_count` ≥ 20), `tag_master:{typeID}` (hidden; type has ≥ 5 public problems).
- Pioneer excludes `auth_user.is_staff`/`is_superuser` and the problem's `judge_problem_authors/_curators/_testers`.
- Rarity denominator = profiles with ≥ 1 AC. Locked hidden achievements are **never** returned by the API except as a `hidden_remaining` count.
- Backfill inserts no notifications.
- Hook errors are logged, never fail grading/rating/streak.
- New UI strings in both `en.json` and `vi.json`.

## Review Focus

1. **Locked hidden data leak** — no key, name, icon or rarity of a locked hidden achievement in any API response, including the admin-free public endpoint for another user's profile (Task 5 `TestUserAchievements_HiddenNotLeaked`).
2. **Rejudge after unlock** — a level stays when the value later drops (Task 2 `TestCheck_NeverLowers`).
3. **Many problem types** — `EventAC` on a problem with 3 types checks only those 3 `specialist`/`tag_master` keys, and the whole `Check` for one AC stays fast (Task 3 `TestCheck_ACTouchesOnlyProblemTypes` asserts the rule set evaluated).
4. **Featured list with a revoked manual badge** — revoking removes it from featured; PUT with a locked id → 400 (Task 5 tests).
5. **Two replicas / re-running backfill** — unique `(user_id, achievement_id)` keeps rows single; no duplicate notifications (Task 4 `TestBackfill_Idempotent`).

---

### Task 1: Tables, built-in seed, permission

**Files:**
- Create: `claoj/models/achievement.go`, `claoj/achievement/seed.go`, `claoj/achievement/seed_test.go`
- Modify: `claoj/models/v2_owned.go` (append the three models), `claoj/main.go` (call `achievement.Seed(db.DB)` after `MigrateV2Owned`)

**Interfaces:**
- Produces:
  - `models.Achievement{ ID; Key string (unique, size 64); Builtin bool; Kind string ("builtin"|"manual"|"template"); Template string; Params string (JSON); NameVi, NameEn, DescVi, DescEn string; Icon, Colour string; Hidden, Active bool; Levels string (JSON []int or ""); Holders string (JSON []int per level); CreatedAt }`, table `achievement`.
  - `models.UserAchievement{ ID; UserID, AchievementID uint (unique pair); Level int; UnlockedAt, LevelAt time.Time; AwardedBy *uint }`, table `user_achievement`.
  - `models.FeaturedAchievement{ UserID, AchievementID uint; Position int (1–3) }`, table `profile_featured_achievement`, unique `(user_id, position)`.
  - `func Seed(db *gorm.DB) error` — upserts one row per built-in key (per-type keys for every existing `judge_problemtype`), updating names/levels/icons but **not** `hidden`/`active` on existing rows; ensures `auth_permission` codename `manage_achievements` (content type `judge`/`achievement`, create the content type row if missing).
  - `func (a models.Achievement) Thresholds() []int`.

- [ ] **Step 1: Failing tests**: `TestSeed_CreatesCatalogue` (keys `solver`, `pioneer` with Hidden true, `specialist:<id>` and `tag_master:<id>` for a seeded type, `tier:1900`); `TestSeed_Idempotent` (run twice, same row count; admin-set `active=false` survives); `TestSeed_Permission` (codename exists once).
- [ ] **Step 2:** `cd claoj && go test ./achievement/ -run Seed` → FAIL.
- [ ] **Step 3:** Implement. Names/descriptions vi+en in `seed.go` (builder writes the copy; English as in the spec tables).
- [ ] **Step 4:** `go test ./achievement/ ./models/` → PASS.
- [ ] **Step 5: Commit** `feat(achievement): tables, built-in catalogue seed, manage permission`

---

### Task 2: Engine core + simple built-in rules

**Files:**
- Create: `claoj/achievement/engine.go`, `claoj/achievement/rules.go`, `claoj/achievement/engine_test.go`, `claoj/achievement/rules_test.go`

**Interfaces:**
- Consumes: Task 1 models.
- Produces:
  - `type Event interface{ isEvent() }` with `EventAC{ProfileID, ProblemID uint}`, `EventRated{ContestID uint}`, `EventStreak{ProfileID uint}`, `EventContestEnded{ContestID uint}`, `EventBackfill{}`.
  - `type Rule interface { Match(key string) bool; Triggers(ev Event) bool; Value(db *gorm.DB, profileID uint, a models.Achievement) (int, error) }`
  - `func Check(db *gorm.DB, profileID uint, ev Event, notify bool) error` — for each active achievement whose rule triggers: value → level; insert/raise `user_achievement`; if raised and `notify`, insert `notification{Type:"achievement", Title: name in vi, Message: level text, Link: "/user/<username>?tab=achievements"}`.
  - `func levelFor(thresholds []int, value int) int`
  - Rules in this task: `solver`, `streak` (reads `user_streak.longest`), `contestant`, `polyglot`, `first_blood`, `comeback`, `podium`, `tier:*` (max `judge_rating.rating` ever ≥ threshold), `untouched`.

- [ ] **Step 1: Failing tests** (sqlite fixture helper `setupAchDB(t)` migrating profile, auth user, problem, submission, contest, participation, rating, user_streak, notification + Task 1 models, then `Seed`):
  - `TestLevelFor`: `([10,50,200],9)=0`, `(…,10)=1`, `(…,199)=2`, `(…,5000)=3`; nil thresholds `(nil,1)=1`, `(nil,0)=0`.
  - `TestRule_Solver`: 10 distinct public ACs + 1 AC on an org-private problem + duplicate AC → value 10 → level 1.
  - `TestRule_Comeback`: 10 WA then AC → unlocked; 9 WA then AC → not.
  - `TestRule_Tier`: max rating 1950 → `tier:1900` unlocked, `tier:2200` not.
  - `TestRule_Untouched`: `ac_rate 4.0, user_count 25` → yes; `user_count 10` → no.
  - `TestCheck_NotifiesOnRaiseOnly`: first Check → 1 notification; same Check again → still 1; `notify=false` → 0.
  - `TestCheck_NeverLowers`: unlock `solver` level 1, delete an AC, Check → level still 1.
- [ ] **Step 2:** `go test ./achievement/` → FAIL.
- [ ] **Step 3:** Implement. A registry `var rules []Rule` matched by key prefix.
- [ ] **Step 4:** `go test ./achievement/` → PASS.
- [ ] **Step 5: Commit** `feat(achievement): engine and core built-in rules`

---

### Task 3: Pioneer, per-type rules, templates, manual

**Files:**
- Create: `claoj/achievement/rules_problem.go`, `claoj/achievement/templates.go`, tests alongside.

**Interfaces:**
- Consumes: `Rule`, `Check`, events (Task 2).
- Produces:
  - Rules: `pioneer` (count of public problems where this profile has the earliest eligible AC), `specialist:{typeID}`, `tag_master:{typeID}` (value 1 iff type has ≥ 5 public problems and all solved). On `EventAC`, these trigger only for keys matching the AC's problem types (pioneer always on AC).
  - Template rules (`Kind="template"`, `Template` + `Params` JSON):
    - `problem_group_complete {"group_id"}` — all public problems with that `group_id` solved (value 1/0).
    - `contest_top_n {"contest_id","n"}` — rated: `judge_rating.rank ≤ n`; unrated: position in `score DESC, cumtime ASC, tiebreaker ASC` among non-virtual, non-disqualified participations ≤ n. Triggers on `EventRated`/`EventContestEnded` for that contest.
    - `type_count {"type_id","n"}` — public solves of the type ≥ n (value 1/0).
    - `org_member_solves {"org_id","n"}` — member (`judge_profile_organizations`) and public solves ≥ n.
  - `Kind="manual"`: no rule; never evaluated by `Check`.
  - `func Award(db, achievementID, profileID, by uint) error`, `func Revoke(db, achievementID, profileID uint) error` (manual only, else error; Revoke also deletes featured rows for it).

- [ ] **Step 1: Failing tests**:
  - `TestPioneer_SkipsStaffAndSetters`: staff AC at t1, problem tester AC at t2, student A at t3, B at t4 → A has pioneer value 1, B 0, staff/tester 0.
  - `TestTagMaster`: type with 5 public problems all solved → 1; type with 4 → 0.
  - `TestCheck_ACTouchesOnlyProblemTypes`: problem with types {1,2,3} out of 10 seeded types → only `specialist:1..3`/`tag_master:1..3` evaluated (instrument via a test hook counting `Value` calls by key).
  - `TestTemplate_ContestTopN_UnratedScoreboard`, `TestTemplate_ContestTopN_Rated`, `TestTemplate_ProblemGroupComplete`, `TestTemplate_TypeCount`, `TestTemplate_OrgMemberSolves`.
  - `TestManual_AwardRevoke`: award → row; revoke → row and featured gone; revoke on builtin → error.
- [ ] **Step 2:** `go test ./achievement/` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./achievement/` → PASS.
- [ ] **Step 5: Commit** `feat(achievement): pioneer, problem-type rules, custom templates, manual awards`

---

### Task 4: Hooks, backfill, contest-ended detection, rarity

**Files:**
- Create: `claoj/achievement/sweep.go`, `claoj/achievement/sweep_test.go`
- Modify: `claoj/bridge/handler.go` (`onGradingEnd`, after the streak refresh), `claoj/jobs/rating.go` (end of `RateFrom`, after commit), `claoj/streak/refresh.go` (after upsert), `claoj/streak/sweep.go` or `claoj/jobs/streak.go` (call `achievement.Sweep` from the hourly loop)

**Interfaces:**
- Consumes: `Check`, events.
- Produces:
  - `func Sweep(db *gorm.DB, now, lastRun time.Time) error`: (a) if `user_achievement` is empty → `Backfill(db)`; (b) for contests with `end_time` in `(lastRun, now]` → `Check(EventContestEnded)` for each participant, notify true; (c) recompute `Holders` per achievement and cache the denominator (store on each row or a package var refreshed per sweep — builder's call, record as Ruling).
  - `func Backfill(db *gorm.DB) error` — `Check(EventBackfill, notify=false)` for every profile with ≥ 1 AC; `EventBackfill` triggers every rule.
  - `func BackfillAchievement(db *gorm.DB, achievementID uint) error` — same, one achievement (used by admin save in Task 5).
  - Hooks: grading end → `Check(EventAC{sub.UserID, sub.ProblemID}, true)` when AC; `RateFrom` → `Check(EventRated{c})` for each rated profile of each recomputed contest; `streak.Refresh` → `Check(EventStreak{p}, true)` only when `Longest` changed.
  - **Import cycle guard:** `achievement` must not import `jobs`/`bridge`/`streak`; those packages call into `achievement`. `streak` → `achievement` is fine only if `achievement` doesn't import `streak` (read `user_streak` via `models`).

- [ ] **Step 1: Failing tests**: `TestBackfill_NoNotifications`; `TestBackfill_Idempotent` (run twice → same rows, 0 notifications); `TestSweep_ContestEndedTriggersTopN` (template top-3 on an unrated contest that ended inside the window → 3 holders, notified); `TestSweep_Rarity` (4 users with ACs, 1 holds `solver` I → holders `[1,0,0,0,0]`, denominator 4); `TestGradingEnd_ChecksAchievements` in bridge tests (AC → `first_blood` row).
- [ ] **Step 2:** `go test ./achievement/ ./bridge/ ./jobs/ ./streak/` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go vet ./... && go test ./...` → PASS.
- [ ] **Step 5: Commit** `feat(achievement): event hooks, backfill, contest-ended checks, rarity`

---

### Task 5: API

**Files:**
- Create: `claoj/api/v2/achievement.go`, `claoj/api/v2/admin_achievement.go`, tests for both
- Modify: `claoj/api/router.go`

**Interfaces:**
- Produces:
  - `GET /api/user/:user/achievements` → `{ items: [{key, name, description, icon, colour, levels, level, unlocked_at, value, next_threshold, rarity, rarity_by_level, hidden}], hidden_remaining, featured: [key…] }`. Names/descriptions in the request locale (`Accept-Language` / existing locale helper; vi default). `rarity` = % for the next unreached level (or the top level if maxed), one decimal. Locked hidden → omitted, counted in `hidden_remaining`. Inactive → omitted.
  - `PUT /api/me/featured-achievements` `{keys: []string}` (≤ 3, all unlocked by the caller) → 200; violations → 400.
  - Admin (perm `judge.manage_achievements`, superuser passes): `GET /api/admin/achievements`, `POST /api/admin/achievements` (custom only: kind manual|template, template ∈ the 4 names, params validated), `PATCH /api/admin/achievements/:id` (builtin: only `hidden`/`active`), `POST/DELETE /api/admin/achievements/:id/award` `{username}` (manual only). POST/PATCH of a template achievement enqueues `BackfillAchievement` in a goroutine.

- [ ] **Step 1: Failing tests**: `TestUserAchievements_ShapeAndRarity`; `TestUserAchievements_HiddenNotLeaked` (locked pioneer: response body contains neither `pioneer` nor its vi/en name; `hidden_remaining` ≥ 1; after unlock it appears with rarity); `TestFeatured_RejectsLockedAndTooMany`; `TestFeatured_RevokeRemoves`; `TestAdminAchievement_PermRequired` (403 without); `TestAdminAchievement_CreateTemplateValidates` (unknown template → 400; missing `n` → 400); `TestAdminAchievement_BuiltinOnlyHiddenActive`; `TestAdminAchievement_AwardManualOnly`.
- [ ] **Step 2:** `go test ./api/v2 -run 'Achievement|Featured'` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go vet ./... && go test ./...` → PASS.
- [ ] **Step 5: Commit** `feat(api): achievements, featured badges, admin custom achievements`

---

### Task 6: Web

**Files:**
- Create: `claoj-web/src/components/achievements/AchievementGrid.tsx`, `claoj-web/src/components/achievements/FeaturedBadges.tsx`, `claoj-web/src/components/achievements/icons.ts` (fixed lucide set, ~30, keyed by name), `claoj-web/src/app/[locale]/admin/achievements/page.tsx`, `claoj-web/src/lib/__tests__/achievements.test.ts`
- Modify: `UserProfilePageContent.tsx` (new tab id `achievements`, featured row above tabs, honour `?tab=achievements`), `components/notifications/NotificationBell.tsx` (toast), `lib/adminApi.ts`, `types/index.ts`, admin sidebar nav, `en.json`, `vi.json`

**Interfaces:**
- Consumes: Task 5 endpoints.
- Produces:
  - `export function formatRarity(pct: number): string` (`"4.2%"`, `<0.1` → `"<0.1%"`), `export function isRare(pct: number): boolean` (< 5), `export function toRoman(level: number): string` (1–5) in `lib/achievements.ts`.
  - Toast: in `NotificationBell`, when the unread list contains a `type === 'achievement'` notification with id greater than the last seen id (kept in component state, seeded from the first fetch so old ones don't toast) → `toast.success('🏆 ' + title)`.
- i18n keys (namespace `achievements`): `tab` "Achievements"/"Thành tựu"; `rarity` "{pct} of CLAOJ users have this"/"{pct} người dùng CLAOJ đã đạt"; `hiddenRemaining` "{n} hidden achievements remaining — details revealed once unlocked"/"Còn {n} thành tựu ẩn — chi tiết sẽ hiện khi mở khóa"; `progress` "{value} / {next}"; `chooseFeatured` "Choose featured"/"Chọn thành tựu nổi bật"; `featuredLimit` "Pick up to 3"/"Chọn tối đa 3"; admin: `adminTitle`, `kindManual`, `kindTemplate`, `templateGroup`, `templateContestTop`, `templateTypeCount`, `templateOrgSolves`, `award`, `revoke`, `hiddenFlag`, `activeFlag` (builder writes vi/en copy).

- [ ] **Step 1: Failing test** `achievements.test.ts`: `formatRarity(4.21)="4.2%"`, `formatRarity(0.04)="<0.1%"`, `isRare(4.9)` true / `isRare(5)` false, `toRoman(4)="IV"`.
- [ ] **Step 2:** `npx jest achievements` → FAIL.
- [ ] **Step 3:** Implement. Grid: unlocked tiles in colour with roman level; locked greyed with progress bar; rarity line on both, gold text when `isRare`; tooltip lists `rarity_by_level`; one `hiddenRemaining` line under the grid when > 0. Featured row: up to 3 icons above the profile tabs; owner sees a picker dialog (checkbox list of unlocked, max 3). Admin page: table of achievements (built-in: toggles only), create/edit form for custom (kind, template + params fields per template, icon select from `icons.ts`, colour select from tier colours), award/revoke dialog by username.
- [ ] **Step 4:** `npx tsc --noEmit && npm run lint && npm test` → clean/PASS.
- [ ] **Step 5:** Manual check with the `run` skill if a local API is reachable (profile achievements tab light/dark, 375px, a hidden count, featured picker, admin create of a template badge); otherwise record a Ruling.
- [ ] **Step 6: Commit** `feat(web): achievements tab, featured badges, unlock toast, admin achievements`

---

## Deployment note

First start creates the three tables, seeds the catalogue and the `manage_achievements` permission. The first sweep backfills silently (no notifications). Grant `judge.manage_achievements` to the admins who should create custom badges.
