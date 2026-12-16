# Per-user Streak Freeze Grants Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let admins give streak freezes to one user from the existing Streak Freezes admin page, keeping give-to-everyone.

**Architecture:** `streak_freeze_grant` gains a nullable `user_id` (a `judge_profile` id; NULL = everyone). Streak refresh loads global grants plus the profile's own. The admin API accepts an optional `username`; the page gets an Everyone / One user choice using the existing `EntityPicker`.

**Tech Stack:** Go (gin, gorm, sqlite in tests), Next.js + next-intl + react-query.

**Spec:** `docs/superpowers/specs/2026-12-16-per-user-streak-freeze-design.md`

## Global Constraints

- `user_id` is a `judge_profile` id, like `user_streak.user_id`. Never an `auth_user` id.
- Existing rows stay NULL and keep meaning "everyone".
- `streak.Replay` is not changed.
- Every new UI string goes in both `claoj-web/src/i18n/en.json` and `vi.json` under `Admin.streakFreezes`.
- Admin routes keep `judge.change_miscconfig` (writes) / `view_miscconfig|change_miscconfig` (read).

## Review Focus

- Username with surrounding spaces or different case → still resolves (trim in Task 2 Step 3; MySQL collation handles case). The picker sends the exact stored username, so this only matters for API callers.
- A user grant must not leak to another user → Task 1 test.
- Deleting a user grant refreshes only that user, deleting a global grant refreshes all → Task 2 code step (not unit-tested: background goroutine).
- Switching the dialog back to Everyone must not send a stale username → Task 3 step.
- Grant list for a user whose profile was deleted → `user` is `null`-safe: show the stored id as "#<id>". Task 2 step.

---

### Task 1: Model column + per-user grant loading

**Files:**
- Modify: `claoj/models/user_streak.go` (`StreakFreezeGrant`)
- Modify: `claoj/streak/refresh.go` (`loadGrants`, its call in `Refresh`)
- Modify: `docs/database.md` (`streak_freeze_grant` section, ~line 1131)
- Test: `claoj/streak/refresh_test.go`

**Interfaces:**
- Produces: `models.StreakFreezeGrant.UserID *uint` with tag `gorm:"column:user_id;index"`; `loadGrants(db *gorm.DB, profileID uint) (map[Day]int, error)`.

- [ ] **Step 1: Write the failing test** `TestRefresh_UserFreezeGrantOnlyForThatUser` in `refresh_test.go`, modelled on `TestRefresh_FreezeGrantFromDB`: two profiles (`mkProfile` twice), both solve on Dec 10, 11, 12, 15 (separate problems each), one never-solved problem published Dec 1. Insert a grant `{Day: 2026-12-13 UTC, Quantity: 2, Reason: "judge bug", UserID: &a.ID}`.
  ```go
  resA, _ := Refresh(database, a.ID, at(15))
  require.Equal(t, 4, resA.Current)
  resB, _ := Refresh(database, b.ID, at(15))
  require.Equal(t, 1, resB.Current, "another user's grant does not cover b")
  ```
- [ ] **Step 2: Run** `cd claoj && go test ./streak/ -run TestRefresh_UserFreezeGrant` → FAIL (compile error: unknown field `UserID`).
- [ ] **Step 3: Implement.** Add the field (comment: nil = every user). `loadGrants` adds `.Where("user_id IS NULL OR user_id = ?", profileID)`; `Refresh` passes `profileID`. Update the model comment and `docs/database.md` with the new column.
- [ ] **Step 4: Run** `go test ./streak/` → all PASS (incl. existing `TestRefresh_FreezeGrantFromDB`).
- [ ] **Step 5: Commit** `feat(streak): per-user freeze grants (streak_freeze_grant.user_id)`.

### Task 2: Admin API accepts a username

**Files:**
- Modify: `claoj/api/v2/admin_streak_freeze.go`
- Test: `claoj/api/v2/admin_streak_freeze_test.go`

**Interfaces:**
- Consumes: `StreakFreezeGrant.UserID` (Task 1).
- Produces (JSON): request `{day, quantity, reason, username?}`; each grant `{id, day, quantity, reason, created_at, user: {id, username} | null}`.

- [ ] **Step 1: Write failing tests** in `admin_streak_freeze_test.go` (reuse `setupAdminUserCreateDB`, `seedAccount(t, "solver", false, false)`; AutoMigrate `StreakFreezeGrant`):
  - Add body `{"day":"2026-12-14","quantity":1,"reason":"x","username":"ghost"}` to the rejects loop → 400.
  - `TestAdminStreakFreezeList_ShowsUser`: insert a grant with `UserID: &profile.ID`, GET → body contains `"username":"solver"`; a global grant → `"user":null`.
  - Valid per-user create is not tested over HTTP (background refresh outlives the test DB, same reason as the existing comment).
- [ ] **Step 2: Run** `go test ./api/v2/ -run TestAdminStreakFreeze` → FAIL.
- [ ] **Step 3: Implement.**
  - `streakFreezeRequest.Username string json:"username"`; trimmed; non-empty → look up `models.Profile` joined to `auth_user` by username (reuse the lookup other v2 handlers use for `/user/:user`, e.g. the one in `streak.go`); missing → 400 `"user not found"`.
  - Create: store `UserID`; then `go refreshStreaks(grant.UserID)`.
  - Delete: load the grant first (404 if missing), delete, `go refreshStreaks(grant.UserID)`.
  - `refreshStreaks(userID *uint)`: nil → existing all-rows loop (rename of `refreshAllStreaks`); else `streak.Refresh(db.DB, *userID, time.Now())` with a log on error.
  - List: collect non-nil user ids, load usernames in one query, `user` = `{id, username}`, `null` for global; unknown profile → `{id, username: ""}` (page shows `#id`).
- [ ] **Step 4: Run** `go build ./... && go test ./api/v2/ -run 'TestAdminStreakFreeze|TestUserStreak'` → PASS.
- [ ] **Step 5: Commit** `feat(admin): give streak freezes to one user`.

### Task 3: Admin page — Everyone / One user

**Files:**
- Modify: `claoj-web/src/lib/adminApi.ts` (`AdminStreakFreeze`, `adminStreakFreezeApi.create`)
- Modify: `claoj-web/src/app/[locale]/admin/streak-freezes/page.tsx`
- Modify: `claoj-web/src/i18n/en.json`, `vi.json`

**Interfaces:**
- Consumes: Task 2 JSON. `EntityPicker` (`@/components/admin/EntityPicker`, props `id, label, value: number[], onChange, search, queryKey, single`), `searchUsers` (`@/lib/adminSearch`, returns `{id, label: username}`).

- [ ] **Step 1: Types.** `AdminStreakFreeze.user: { id: number; username: string } | null`; `create` body gains `username?: string`.
- [ ] **Step 2: Dialog.** State `target: 'everyone' | 'user'` (default `'everyone'`) and the picked option (`EntityOption | null`; keep the label from `search` results, e.g. wrap `searchUsers` to remember options). Two radio buttons (`Admin.streakFreezes.targetEveryone` / `targetUser`, legend `targetLabel`). `'user'` shows `<EntityPicker single queryKey="users" search={searchUsers} …/>`. Send `username` only when `target === 'user'`; Create disabled when `'user'` and nothing picked. `openCreate` resets target and pick.
- [ ] **Step 3: Table.** New "User" column (`colUser`) after Day: `g.user ? (g.user.username || '#' + g.user.id) : t('streakFreezes.everyone')`. Bump `colSpan` to 6.
- [ ] **Step 4: Copy.** Add `colUser`, `everyone`, `targetLabel`, `targetEveryone`, `targetUser`, `userLabel` to `Admin.streakFreezes` in en ("User", "Everyone", "Give to", "Everyone", "One user", "User") and vi ("Người dùng", "Mọi người", "Tặng cho", "Mọi người", "Một người dùng", "Người dùng"). Update `createTitle` to "Give streak freezes" / "Tặng đóng băng chuỗi". Keep CRLF line endings.
- [ ] **Step 5: Verify** `cd claoj-web && npx tsc --noEmit -p .` → no errors; `npx eslint "src/app/[locale]/admin/streak-freezes/page.tsx"` → 0 errors.
- [ ] **Step 6: Commit** `feat(admin): pick one user on the streak freeze page`.
