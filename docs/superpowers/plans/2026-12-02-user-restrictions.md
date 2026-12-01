# User Restrictions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace all-or-nothing bans with per-capability, timed or permanent restrictions that expire on their own, are visible to the user, and can be appealed.

**Architecture:** A v2-owned `user_restriction` table is the source of truth. One function, `restriction.Sync`, derives the legacy profile flags (`mute`, `is_unlisted`, `is_active`, `ban_reason`, `display_rank`) from the active rows and restores the pre-restriction values from a per-profile baseline when no row needs a flag any more. Route middleware and two handler checks enforce the kinds; a one-minute loop ends expired rows.

**Tech Stack:** Go (gin, gorm, MariaDB; sqlite in unit tests), Next.js 15 + TypeScript (jest, next-intl).

**Spec:** `docs/superpowers/specs/2026-12-02-user-restrictions-design.md`

## Global Constraints

- Kinds (exact strings): `warning`, `submit`, `contest`, `comment`, `post`, `no_rewards`, `full`.
- Active ⇔ `lifted_at IS NULL AND starts_at <= now AND (ends_at IS NULL OR ends_at > now)`.
- Refusal body (HTTP 403): `{"error":"restricted","kind":<kind>,"reason":<reason>,"ends_at":<RFC3339|null>}`.
- Permission codename `restrict_user` (`judge.restrict_user`), name "Can restrict users", seeded like `achievement`'s `manage_achievements` (`claoj/achievement/seed.go:163-176`).
- Name styles: `full` → `display_rank = "banned"`; `submit|contest|comment|post` → `display_rank = "restricted"`; `banned` wins; `warning`, `no_rewards` change nothing. New default style `"restricted": {Color: "#888888", Prefix: "⛔"}` in `claoj/api/v2/name_styles.go`.
- Permanent `full` = exactly today's ban (`is_active=0`, `is_unlisted=1`, `mute=1`, `ban_reason`, API token dropped, sessions revoked). Timed `full` = account stays active, `is_unlisted=1`, `mute=1`, writes blocked except the allowlist in Task 4.
- Virtual participations count as practice: `submit` covers them; `contest` covers live participations only.
- Durations offered by the admin UI: 24h, 3d, 7d, 30d, custom date, permanent. Default 7d for partial kinds, permanent for `full`.
- v2-owned tables go in `models.V2OwnedModels` (`claoj/models/v2_owned.go`), created by `AutoMigrate`; not in `scripts/v2_runtime_tables.sql`.
- All user-visible strings in both `claoj-web/src/i18n/vi.json` and `en.json`; `npm run i18n:check` passes.

## Review Focus

1. A user with two overlapping restrictions that both need `mute` (e.g. `comment` 7d + timed `full` 3d): when the shorter one ends, `mute` must stay on. → Task 2 test `TestSync_OverlapKeepsMuteUntilLastEnds`.
2. A soft-deleted account (`is_active=0` set by `DeleteUser`) that later gets and loses a `comment` restriction must stay inactive. → Task 2 test `TestSync_LeavesUnownedFlagsAlone`.
3. A teacher (`display_rank="teacher"`) restricted then released gets `teacher` back, not `user`. → Task 2 test `TestSync_RestoresDisplayRank`.
4. A `submit`-restricted user starting a virtual participation of an ended contest is refused; joining a live contest is allowed. → Task 5 tests.
5. The API token path is not a bypass: a request authenticated by `Authorization: Bearer <api token>` gets the same 403. → Task 4 test `TestRequireUnrestricted_APIToken`.

---

### Task 1: Model, permission seed, name style

**Files:**
- Create: `claoj/models/restriction.go`
- Modify: `claoj/models/v2_owned.go`, `claoj/api/v2/name_styles.go:29-35`
- Create: `claoj/restriction/seed.go`, `claoj/restriction/seed_test.go`
- Modify: `claoj/main.go` (call the seed next to `achievement.Seed`)

**Interfaces:**
- Produces:
  - `models.UserRestriction{ID uint; UserID uint /*judge_profile.id*/; Kind string; Reason string; StartsAt time.Time; EndsAt *time.Time; IssuedBy *uint; LiftedAt *time.Time; LiftedBy *uint; Source string; AppealTicketID *uint; CreatedAt time.Time}`, table `user_restriction`, index `idx_user_restriction_user_kind (user_id, kind, ends_at)`.
  - `models.UserRestrictionBaseline{UserID uint /*PK, judge_profile.id*/; Fields string /*JSON object: field name -> pre-restriction value*/}`, table `user_restriction_baseline`.
  - `restriction.Kind*` string constants for the seven kinds; `restriction.ValidKind(k string) bool`.
  - `restriction.SeedPermission(db *gorm.DB) error` (idempotent).

- [ ] **Step 1:** Test `TestSeedPermission_Idempotent`: run twice on the test DB; exactly one `auth_permission` row with codename `restrict_user`. Test `TestValidKind`: true for the seven kinds, false for `""`, `"ban"`.
- [ ] **Step 2:** Run `cd claoj && go test ./restriction/ -run 'TestSeed|TestValidKind'` → FAIL (package missing).
- [ ] **Step 3:** Implement the models, add both to `V2OwnedModels`, implement the seed mirroring `achievement/seed.go:163-176` with the `judge|profile` content type, call it from `main.go`, add the `restricted` default style.
- [ ] **Step 4:** `go test ./restriction/ ./models/ ./api/v2/ -run 'TestSeed|TestValidKind|NameStyle|SchemaParity'` → PASS.
- [ ] **Step 5:** Commit `feat(restriction): model, permission seed, restricted name style`.

### Task 2: Issue, lift, sync, expire

**Files:**
- Create: `claoj/restriction/restriction.go`, `claoj/restriction/restriction_test.go`

**Interfaces:**
- Consumes: Task 1 models.
- Produces:
  - `type IssueInput struct{ ProfileID uint; Kind, Reason, Source string; EndsAt *time.Time; IssuedBy *uint }`
  - `Issue(db *gorm.DB, in IssueInput, now time.Time) (models.UserRestriction, error)` — validates kind and non-empty reason (except `warning` may have a reason too, still required), inserts, calls `Sync`, notifies the user (`models.TemplatedNotification(authUserID, "restriction", "restrictionIssued", {"kind","reason","endsAt"}, "/", now)`). For permanent `full` also sets `api_token = NULL`. Returns the row.
  - `Lift(db *gorm.DB, id uint, liftedBy *uint, now time.Time) error` — sets `lifted_at/lifted_by`, `Sync`, notifies `restrictionLifted`. Lifting an already lifted/ended row is a no-op.
  - `Active(db *gorm.DB, profileID uint, kind string, now time.Time) (*models.UserRestriction, error)` — newest active row of that kind or nil.
  - `ActiveAll(db *gorm.DB, profileID uint, now time.Time) ([]models.UserRestriction, error)`
  - `Sync(db *gorm.DB, profileID uint, now time.Time) error`
  - `ExpireDue(db *gorm.DB, now time.Time) (int, error)` — for rows with `lifted_at IS NULL AND ends_at <= now`: set `lifted_at = ends_at`, `lifted_by = NULL`, `Sync`, notify `restrictionEnded`. Returns count.
- `Sync` algorithm (fields: `mute`, `is_unlisted`, `ban_reason`, `display_rank` on `judge_profile`; `is_active` on `auth_user`):
  1. Required values from active rows: any `full` → `is_unlisted=1, mute=1, display_rank="banned"`; a permanent `full` (ends_at NULL) additionally `is_active=0, ban_reason=<its reason>`; any `comment` → `mute=1`; any of `submit|contest|comment|post` and no `full` → `display_rank="restricted"`.
  2. Load baseline. For each required field whose current value differs: if the baseline has no entry for it, store the current value there; write the required value.
  3. For each baseline field that is no longer required: write the baseline value back and drop it from the baseline.
  4. Save the baseline; delete the row when empty. All in one transaction.

- [ ] **Step 1: Tests** (each with fixed `now`):
  - `TestIssue_PermanentFullBansLikeToday`: after Issue(full, EndsAt nil): `auth_user.is_active=0`, `is_unlisted=1`, `mute=1`, `ban_reason=reason`, `display_rank="banned"`, `api_token` NULL, one notification `@restrictionIssued`.
  - `TestIssue_TimedFullKeepsLogin`: EndsAt now+72h → `is_active=1`, `is_unlisted=1`, `mute=1`, `display_rank="banned"`, `ban_reason` unchanged.
  - `TestIssue_RejectsBadKindAndEmptyReason`.
  - `TestSync_OverlapKeepsMuteUntilLastEnds`: `comment` until +7d and timed `full` until +3d; `ExpireDue(now+4d)` → `mute=1`, `is_unlisted` back to 0, `display_rank="restricted"`; `ExpireDue(now+8d)` → `mute=0`, `display_rank` original.
  - `TestSync_LeavesUnownedFlagsAlone`: profile with `is_active=0, is_unlisted=1` before a `comment` row; after lift both unchanged.
  - `TestSync_RestoresDisplayRank`: `display_rank="teacher"`, issue `submit`, lift → `"teacher"`.
  - `TestActive_Window`: not active before `starts_at`, at/after `ends_at`, or once lifted.
  - `TestExpireDue_NotifiesAndCounts`: returns 1, notification `@restrictionEnded`, second call returns 0.
  - `TestLift_Idempotent`.
- [ ] **Step 2:** `go test ./restriction/` → FAIL.
- [ ] **Step 3:** Implement per Interfaces.
- [ ] **Step 4:** `go test ./restriction/` → PASS.
- [ ] **Step 5:** Commit `feat(restriction): issue, lift, sync legacy flags, expire`.

### Task 3: Legacy migration and expiry loop

**Files:**
- Create: `claoj/restriction/migrate.go`, `claoj/restriction/migrate_test.go`, `claoj/jobs/restriction.go`
- Modify: `claoj/main.go`

**Interfaces:**
- Consumes: Task 2.
- Produces: `restriction.MigrateLegacy(db *gorm.DB, now time.Time) (int, error)`; `jobs.RunRestrictionExpiryLoop(ctx context.Context, every time.Duration)`.
- `MigrateLegacy` skips any profile that already has a `user_restriction` row (idempotent). Banned profile (`ban_reason` non-empty and `auth_user.is_active=0`): insert permanent `full`, `source="migrated"`, `issued_by` NULL, reason = `ban_reason`; baseline `{"is_active":1,"is_unlisted":0,"mute":0,"ban_reason":null,"display_rank":<current, or "user" when current is "banned">}`; then `Sync`. Muted, not banned: permanent `comment`, reason `"Migrated mute"`, baseline `{"mute":0,"display_rank":<current>}`, then `Sync`. No notifications.
- Loop: same shape as `jobs.RunStreakSweepLoop` (`claoj/jobs/streak.go`), wrapped in `Safely`, every `time.Minute`, started from `main.go` with the other loops. `MigrateLegacy` runs once at startup after the seed.

- [ ] **Step 1: Tests** `TestMigrateLegacy_Banned` (row + flags unchanged except `display_rank="banned"`; lifting it reactivates, clears `mute`, `is_unlisted`, `ban_reason`), `TestMigrateLegacy_MutedOnly`, `TestMigrateLegacy_Idempotent` (second run returns 0).
- [ ] **Step 2:** `go test ./restriction/ -run Migrate` → FAIL.
- [ ] **Step 3:** Implement, wire into `main.go`.
- [ ] **Step 4:** `go test ./restriction/ ./jobs/` → PASS; `go build ./...` → ok.
- [ ] **Step 5:** Commit `feat(restriction): migrate legacy bans and mutes, expiry loop`.

### Task 4: Enforcement middleware

**Files:**
- Create: `claoj/auth/restriction.go`, `claoj/auth/restriction_test.go`
- Modify: `claoj/api/router.go` (routes below)

**Interfaces:**
- Consumes: `restriction.Active`, `restriction.ActiveAll`.
- Produces: `auth.RequireUnrestricted(kind string) gin.HandlerFunc`; `auth.BlockTimedFull() gin.HandlerFunc`; `auth.RestrictedJSON(c *gin.Context, r *models.UserRestriction)` (writes the 403 body; used by Task 5).
- `RequireUnrestricted` resolves the profile from `user_id` and aborts with `RestrictedJSON` when active. Apply:
  - `post`: `POST /blogs`, `PATCH /blog/:id`, `POST /organization/:id/blog-posts`, `POST /problems/suggest`, `POST /organizations`.
  - `comment`: `POST /contest/:key/clarifications` (comments and votes are already covered by `mute`, which `Sync` sets).
- `BlockTimedFull` on the `protected` group: for non-GET/HEAD requests, abort with `RestrictedJSON` when an active `full` exists, unless the path matches the allowlist: `POST /tickets`, `POST /ticket/:id/message`, `POST /me/restrictions/:id/appeal`, `/auth/password/change`, `/auth/totp/*`, `/auth/webauthn/*`, `/auth/revoke-all-sessions`, `/auth/logout`, `/user/export/request`, `/notifications/*`. Match on `c.FullPath()`.

- [ ] **Step 1: Tests** `TestRequireUnrestricted_Blocks` (403 body has `error=restricted`, `kind`, `reason`, `ends_at`), `TestRequireUnrestricted_OtherKindPasses`, `TestRequireUnrestricted_APIToken` (request via Bearer API token through `OptionalMiddleware` + `RequiredMiddleware` → 403), `TestBlockTimedFull_AllowsTicketAndBlocksComment`, `TestBlockTimedFull_GETPasses`.
- [ ] **Step 2:** `go test ./auth/ -run 'Unrestricted|TimedFull'` → FAIL.
- [ ] **Step 3:** Implement and wire routes.
- [ ] **Step 4:** `go test ./auth/ ./api/...` → PASS.
- [ ] **Step 5:** Commit `feat(restriction): enforcement middleware`.

### Task 5: Submit, contest join, no_rewards at AC time

**Files:**
- Modify: `claoj/api/v2/submit.go` (after `inContestProblem` is known, ~line 255), `claoj/api/v2/contest_join.go` (`ContestJoin`, `ContestRegister`), `claoj/bridge/handler.go` (`afterAccepted`, line ~386)
- Test: `claoj/api/v2/submit_restriction_test.go`, `claoj/api/v2/contest_join_restriction_test.go`, `claoj/bridge/no_rewards_test.go`

**Interfaces:**
- Consumes: `restriction.Active`, `auth.RestrictedJSON`, `scoring.CalculateProfilePoints(db, profileID)`.
- Submit: kind = `contest` when `inContestProblem && livePart.Virtual == 0`, else `submit`; refuse before creating the submission.
- `ContestJoin`: ended contest (virtual start) checks `submit`; running contest checks `contest`. `ContestRegister` checks `contest`.
- `afterAccepted`: first thing, when the submission is practice (no contest participation, or its participation has `virtual <> 0`) and `no_rewards` is active: `UPDATE judge_submission SET is_archived=1`, then `scoring.CalculateProfilePoints`; then the existing streak/achievement hooks run unchanged.

- [ ] **Step 1: Tests** `TestSubmit_SubmitRestrictionBlocksPractice`, `TestSubmit_SubmitRestrictionAllowsLiveContest`, `TestSubmit_ContestRestrictionBlocksLiveContest`, `TestSubmit_SubmitRestrictionBlocksVirtual`, `TestContestJoin_VirtualNeedsSubmit`, `TestContestJoin_LiveNeedsContest`, `TestAfterAccepted_NoRewardsArchivesPracticeAC`, `TestAfterAccepted_NoRewardsLeavesLiveContestAC`.
- [ ] **Step 2:** run them → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./api/v2/ ./bridge/` → PASS.
- [ ] **Step 5:** Commit `feat(restriction): submit/contest checks and no_rewards archiving`.

### Task 6: Achievements ignore archived submissions; Recompute and backfill

**Files:**
- Modify: `claoj/achievement/rules.go`, `claoj/achievement/rules_problem.go`, `claoj/achievement/templates.go` (every query on `judge_submission`)
- Create: `claoj/achievement/recompute.go`, `claoj/achievement/recompute_test.go`
- Modify: `claoj/main.go`

**Interfaces:**
- Produces:
  - `achievement.Recompute(db *gorm.DB, profileID uint) error` — for each active achievement with a rule (`ruleFor` non-nil; manual awards untouched): level from current value; level 0 → delete the `user_achievement` row; else set `level` exactly (keep `unlocked_at`). No notifications.
  - `achievement.RecheckFirstSolvers(db *gorm.DB, problemIDs []uint) error` — for each problem, find its current first non-staff, non-author/curator/tester AC solver (same filters as `pioneerSQL`, with `is_archived = 0`) and run `Check(db, profileID, EventAC{...}, true)` for them. Used by plan 2.
  - `achievement.RecomputeAllOnce(db *gorm.DB) error` — guarded by `judge_miscconfig` key `achievement_recompute_archived_v1`: when absent, `Recompute` every profile that has a `user_achievement` row, then set the key. Called in a goroutine from `main.go` after `Seed`.
- Every `judge_submission` alias in rule SQL gets `is_archived = 0` (in `pioneerSQL` both the outer `js` and inner `x`; in `comebackSQL` the `ac` alias).

- [ ] **Step 1: Tests** `TestRules_IgnoreArchived` (solver, polyglot, pioneer, first_blood each drop an archived AC), `TestRecompute_LowersAndDeletes`, `TestRecompute_KeepsManualAwards`, `TestRecheckFirstSolvers_MovesPioneer` (archive A's earlier AC → B gets `pioneer` and one `@achievementUnlocked` notification), `TestRecomputeAllOnce_RunsOnce`.
- [ ] **Step 2:** `go test ./achievement/` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./achievement/ ./bridge/ ./api/v2/` → PASS.
- [ ] **Step 5:** Commit `feat(achievement): ignore archived ACs, Recompute, one-time backfill`.

### Task 7: Admin API and ban/mute wrappers

**Files:**
- Create: `claoj/api/v2/admin_restriction.go`, `claoj/api/v2/admin_restriction_test.go`
- Modify: `claoj/api/router.go`, `claoj/api/v2/admin_users_roles.go` (`AdminUserBan` line 539, `AdminUserUnban` line 589, mute in `AdminUserUpdate`), `claoj/service/user/user_service.go` (`BanUser`, `UnbanUser`)

**Interfaces:**
- Consumes: Task 2, `authorizeAccountAction`, `revokeUserSessions`.
- Routes (admin group, `auth.RequirePerm("judge.restrict_user")`, audited by the group's `middleware.Audit()`):
  - `GET /admin/user/:id/restrictions` → `{"data":[row...]}` newest first, each with `active bool`, issuer and lifter usernames.
  - `POST /admin/user/:id/restrictions` body `{"kind","reason","ends_at":RFC3339|null,"source"?}`; `source` accepted only as `"manual"` (default) or `burst_flag:<digits>`. Refuse restricting yourself (400). After a permanent `full`, call `revokeUserSessions`. Returns the row.
  - `POST /admin/restriction/:id/lift` → 200.
- Wrappers: `AdminUserBan` issues `full` with `ends_at = now + day*24h` when `day > 0`, else permanent. `AdminUserUnban` lifts every active `full`, then keeps today's reactivation behaviour of `UnbanUser`. Mute toggle true → issue permanent `comment` (reason "Muted by admin") unless one is active; false → lift active `comment` rows. `BanUser`/`UnbanUser` in the service delegate to `restriction.Issue`/`Lift` the same way.

- [ ] **Step 1: Tests** `TestAdminRestriction_CreateListLift`, `TestAdminRestriction_RequiresPerm` (403 without `judge.restrict_user`), `TestAdminRestriction_NotSelf`, `TestAdminRestriction_BadSource`, `TestAdminUserBan_DaySetsEndsAt`, `TestAdminUserUnban_LiftsFull`, `TestAdminUserUpdate_MuteToggleUsesComment`. Existing ban/unban tests keep passing.
- [ ] **Step 2:** run → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./api/v2/ ./service/... ./integration/...` → PASS.
- [ ] **Step 5:** Commit `feat(restriction): admin API; ban and mute become restrictions`.

### Task 8: User API — restrictions on /user/me and appeal

**Files:**
- Modify: the `/user/me` handler (find with `rtk grep -n '"/user/me"' claoj/api/router.go`), `claoj/api/router.go`
- Create: `claoj/api/v2/restriction_appeal.go`, `claoj/api/v2/restriction_appeal_test.go`
- Modify: `claoj/api/v2/auth/login_gates.go` (add `ban_ends_at` when the active `full` has one — only reachable for permanent bans today, so it is `null`; keep the field for forward compatibility)

**Interfaces:**
- `/user/me` gains `"restrictions": [{"id","kind","reason","ends_at"}]` (active only, `warning` excluded).
- `POST /me/restrictions/:id/appeal` body `{"body": string (required)}`: the row must belong to the caller and be active. Creates a ticket like `TicketCreate` (title `Appeal: <kind> restriction #<id>`, linked to the caller's profile object), stores `appeal_ticket_id`; a second call returns the existing ticket id. Response `{"ticket_id": n}`.

- [ ] **Step 1: Tests** `TestMe_IncludesActiveRestrictions`, `TestAppeal_CreatesTicketOnce`, `TestAppeal_OthersRow404`, `TestAppeal_AllowedUnderTimedFull`.
- [ ] **Step 2:** run → FAIL. **Step 3:** implement. **Step 4:** `go test ./api/...` → PASS.
- [ ] **Step 5:** Commit `feat(restriction): expose restrictions to the user, appeal ticket`.

### Task 9: Web — banner, appeal, restricted errors

**Files:**
- Create: `claoj-web/src/lib/restriction.ts`, `claoj-web/src/lib/__tests__/restriction.test.ts`, `claoj-web/src/components/RestrictionBanner.tsx`
- Modify: `claoj-web/src/app/[locale]/layout.tsx` (render the banner), `claoj-web/src/lib/apiError.ts` (map `error === "restricted"` to the localized message), `claoj-web/src/i18n/vi.json`, `en.json` (banner, kinds, appeal form, notifications `restrictionIssued`, `restrictionLifted`, `restrictionEnded` next to `achievementUnlocked`)

**Interfaces:**
- `restriction.ts`: `type Restriction = {id:number; kind:RestrictionKind; reason:string; ends_at:string|null}`; `restrictionMessage(r: Restriction, t): string`; `appeal(id: number, body: string): Promise<number /*ticket id*/>`.
- Banner: one line per active restriction (kind label, reason, "until <date>" or "permanent"), **Appeal** button → modal with a textarea → `appeal` → navigate to `/tickets/<id>`.

- [ ] **Step 1:** Jest test `restrictionMessage` for a timed and a permanent row in both locales.
- [ ] **Step 2:** `npm test -- restriction` → FAIL. **Step 3:** implement. **Step 4:** `npm test -- restriction && npm run lint && npm run i18n:check && npm run build` → pass.
- [ ] **Step 5:** Commit `feat(web): restriction banner and appeal`.

### Task 10: Web — admin restrictions section

**Files:**
- Modify: `claoj-web/src/components/admin/UserEditorModal.tsx`, `claoj-web/src/lib/adminApi.ts`, i18n files
- Create: `claoj-web/src/lib/restrictionDurations.ts`, `claoj-web/src/lib/__tests__/restrictionDurations.test.ts`

**Interfaces:**
- `restrictionDurations.ts`: `type DurationPreset = "24h"|"3d"|"7d"|"30d"|"custom"|"permanent"`; `endsAtFor(preset, now: Date, custom?: Date): string|null`; `defaultPreset(kind): DurationPreset` (`full` → `permanent`, others `7d`).
- `adminApi.ts`: `listRestrictions(userId)`, `createRestriction(userId, {kind, reason, ends_at, source?})`, `liftRestriction(id)`.
- Section "Restrictions" in the user editor: active list with Lift, history (kind, reason, start, end, issuer, lifter), Add form (kind select, duration preset, custom date, reason). Hidden without `judge.restrict_user`.

- [ ] **Step 1:** Jest tests for `endsAtFor` (each preset; permanent → null) and `defaultPreset`.
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** `npm test && npm run lint && npm run i18n:check && npm run build` → pass.
- [ ] **Step 5:** Commit `feat(web): admin restrictions section`.
