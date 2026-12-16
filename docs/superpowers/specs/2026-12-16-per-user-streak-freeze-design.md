# Per-user streak freeze grants — design (short)

## Why
Admins already give streak freezes to everyone (`streak_freeze_grant`, admin page
"Streak Freezes"). They also need to give freezes to one user: to repair a streak
broken by a problem only that user hit (backdated grant) or to hand out spare
freezes (grant dated today). Give-to-everyone stays.

## Goals / non-goals
- Goal: grant N freezes on day D to one user, from the existing admin page; list
  and delete those grants like global ones.
- Goal: the user's streak updates immediately after a grant/removal.
- Non-goal: a button on each user's admin page (add later if search gets tedious).
- Non-goal: editing `user_streak.freezes` directly. It is a cache rebuilt by
  replay; edits would be overwritten.

## Approaches
1. **Nullable `user_id` on `streak_freeze_grant` (chosen).** NULL = everyone.
   One table, one page, delete undoes cleanly.
2. Separate per-user grant table. Same behaviour, double endpoints and lists.
3. Edit the cached freeze count. Broken: replay overwrites it.

## Design
- **Model:** `StreakFreezeGrant.UserID *uint` (`column:user_id`, index), a
  `judge_profile` id like `user_streak.user_id`. AutoMigrate adds the column;
  existing rows stay NULL (global).
- **Replay input:** `streak.loadGrants(db, profileID)` reads rows where
  `user_id IS NULL OR user_id = profileID`. `Replay` is unchanged (it already
  sums grants per day, above the cap).
- **API:**
  - `POST /admin/streak-freezes` takes optional `username`. If present, resolve
    it to a profile (400 "user not found" otherwise), store its id,
    and refresh only that profile's streak (in the background). Without it, behaviour is unchanged
    (global grant, refresh all).
  - `GET` returns `user: {id, username} | null` per grant.
  - `DELETE` refreshes only the grant's user when set, otherwise all.
- **Admin page:** add dialog gets "Give to: Everyone / One user"; "One user"
  shows the existing `EntityPicker` (single, `searchUsers`), and sends the
  picked label (username). Day defaults to today; earlier day = repair.
  Table gains a "User" column ("Everyone" for NULL). Copy in en/vi.
- **Tests:** replay/refresh test that a user grant counts only for that user
  and a global grant for all; handler test for unknown username.

## Left to the builder
Exact copy wording; how the picker resets when switching back to Everyone.
