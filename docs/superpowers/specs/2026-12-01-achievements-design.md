# Achievements

Date: 2026-12-01. Status: approved in conversation, awaiting doc review.
Third of three engagement projects (rating decay → daily streak →
**achievements**). Depends on both: reads `judge_rating`/decay for contest and
tier badges and `user_streak.longest` for streak badges; uses
`models.V2OwnedModels` and the hourly streak sweep loop.

## Why

Between contests nothing gives students a goal. Steam-style achievements give
many small, visible goals at every level, from "first AC" to "first person to
solve a new problem", and CLAOJ-specific badges let admins celebrate their own
events, training sets and schools.

## Goals

- A built-in catalogue of levelled (I→V) and one-off achievements, unlocked
  the moment they are earned and backfilled from history on launch.
- Hidden achievements: counted as "N hidden achievements remaining" until
  unlocked (Steam behaviour).
- Admin-made custom achievements: awarded by hand, or checked automatically
  from rule templates.
- Profile achievements tab with progress and rarity; up to 3 featured badges
  shown at the top of the profile (the web app has no user hover card yet).
- Unlock notification.

## Non-goals

- XP, profile levels, perks, themes, avatar frames.
- Admin-scripted rules (SQL/formulas).
- Badges next to usernames in comments/rankings, and a user hover card.
- Image uploads for badge icons (icon + colour picked from a fixed set).

## Anti-goals

- Badges that reward unhealthy behaviour (no "Night owl").
- An auto-awarded badge disappearing (rejudge, problem hidden, new problems
  in a type): once unlocked, automatic badges stay.
- Staff/admins or a problem's own setters collecting "first solve" badges.
- A rule check slowing down grading noticeably.

## Approaches considered

- **A. Rule functions checked against real data on events — chosen.** Each
  rule is a Go function over the DB; an event re-checks only the rules it can
  affect, for that user. Unlocks stored; progress computed on read.
- B. Progress counters incremented by events. Drifts, needs a counter and a
  backfill per rule. Rejected.
- C. Nightly batch of all rules for all users. No instant unlock; cost grows
  with users. Rejected.

Rewards: display + 3 featured badges (chosen) over XP/levels or perks.

## Catalogue (built-in)

Levelled (thresholds per level I…V):

| key | rule | thresholds | hidden |
|---|---|---|---|
| solver | distinct public problems solved | 10/50/200/500/1000 | no |
| streak | `user_streak.longest` | 7/30/100/200/365 | no |
| contestant | rated contests with a `judge_rating` row | 1/5/20/50/100 | no |
| polyglot | distinct languages with an AC | 2/3/5/7/10 | no |
| pioneer | problems where the user is the first eligible solver | 1/5/10/25/50 | **yes** |
| specialist:{type} | public problems solved of problem type {type}, one per type | 25/50/100/150/200 | no |

One-off:

| key | rule | hidden |
|---|---|---|
| first_blood | any AC | no |
| comeback | AC on a problem after ≥ 10 non-AC submissions on it | no |
| podium | rank ≤ 3 in a rated contest | no |
| tier:{name} | real rating ever reached Specialist / Expert / Candidate Master / Master / Grandmaster (one per tier, from `RATING_VALUES`) | no |
| untouched | AC on a public problem whose `ac_rate` < 5% and `user_count` ≥ 20 | no |
| tag_master:{type} | solved every public problem of type {type} (≥ 5 problems in the type) | **yes** |

"Public problem" = `is_public = 1 AND is_organization_private = 0`.

**Pioneer eligibility:** the first AC (by submission date) on a public
problem among users who are not `auth_user.is_staff`/`is_superuser` and not in
that problem's `judge_problem_authors`/`_curators`/`_testers`.

Thresholds and the 5%/20/5 constants are my calls; adjust before build if
wanted.

## Custom achievements (admin)

Admin page `/admin/achievements` (permission: superuser or a new
`judge.manage_achievements` codename seeded with the table):

- Fields: name (vi + en), description (vi + en), icon (from a fixed lucide
  set), colour (from the tier palette), hidden flag, active flag, kind.
- Kinds:
  - **manual** — admin awards/revokes per user (search by username).
  - **template** with parameters:
    - `problem_group_complete {group_id}` — solved every public problem in a
      problem group;
    - `contest_top_n {contest_id, n}` — final rank ≤ n in a contest
      (`judge_rating.rank` if rated, else scoreboard order: score DESC,
      cumtime ASC, tiebreaker ASC, non-virtual, not disqualified);
    - `type_count {type_id, n}` — ≥ n public problems of a type;
    - `org_member_solves {org_id, n}` — member of the organization and ≥ n
      public solves.
- Saving a template achievement queues a backfill check for all users.
- Manually awarded badges can be revoked; template/built-in ones cannot.

Built-in achievements are rows in the same table with `builtin = true`
(seeded by key on startup, not editable except hidden/active), so profile,
rarity and notifications treat both alike.

## Engine

New package `claoj/achievement/`.

- `type Rule interface { Key() string; Levels() []int /* nil for one-off */;
  Triggers() []Event; Progress(db, profileID) (int, error) }` — returns the
  current value; level = number of thresholds reached (one-off: value ≥ 1).
- Events: `EventAC{ProfileID, ProblemID, SubmissionID}`,
  `EventRated{ContestID}` (all users rated in it), `EventStreak{ProfileID}`,
  `EventContestEnded{ContestID}` (for unrated `contest_top_n`).
- `Check(db, profileID, event)`: for each active rule whose triggers include
  the event, compute progress, insert/raise the `user_achievement` level if
  higher, never lower it; for each new unlock or level-up insert a
  notification (`type = "achievement"`, link to the profile achievements
  tab). Pioneer on `EventAC` checks only that problem; tag_master/specialist
  only that problem's types.
- Hooks: grading end (after streak refresh) → `EventAC`; end of
  `RateFrom` → `EventRated` per touched contest; streak refresh → `EventStreak`;
  the hourly sweep detects contests that ended in the last hour → 
  `EventContestEnded`. All hook errors are logged, never fail the caller.
- Backfill: first sweep after deploy (no `user_achievement` rows) and on
  saving a template achievement: check all relevant rules for every profile
  with ≥ 1 AC (template: only that achievement). Backfill inserts **no**
  notifications (avoid hundreds at once).
- Rarity: hourly sweep stores `holders` per achievement level and the total
  active users (profiles with ≥ 1 AC); rarity = holders / total.

## Storage (v2-owned, profile ids)

`achievement`: id, key (unique; `custom:{id}` for custom), builtin, kind
(`builtin|manual|template`), template (nullable), params (JSON), name_vi,
name_en, desc_vi, desc_en, icon, colour, hidden, active, levels (JSON
thresholds or null), holders (JSON per level), created_at.

`user_achievement`: id, user_id (profile id), achievement_id, level,
unlocked_at (first unlock), level_at (last level-up), awarded_by (nullable
profile id for manual); unique (user_id, achievement_id).

`profile_featured_achievement`: user_id, achievement_id, position (1–3);
unique (user_id, position).

## API

- `GET /api/user/:user/achievements` → every active achievement, each
  except locked hidden ones with `rarity` (% of CLAOJ users holding it; for levelled ones, the % holding
  the next level the viewer hasn't reached, plus per-level %): unlocked ones
  with level and dates; locked non-hidden ones with progress (`value`,
  `next_threshold`); locked hidden ones are not listed at all — only a
  `hidden_remaining` count (no key/name/icon/rarity). Featured list included.
- `PUT /api/me/featured-achievements` `{ids: [≤3]}` — only unlocked ones.
- Admin CRUD: `GET/POST/PATCH /api/admin/achievements`,
  `POST/DELETE /api/admin/achievements/:id/award {username}` (manual only).

## Web

- Profile: "Achievements" tab — grid of badges (icon, colour, level roman
  numeral, name), locked ones greyed with a progress bar. Locked hidden ones
  get no tile: a single line "🔒 {n} hidden achievements remaining — details
  revealed once unlocked" (as Steam does). Unlocked and locked non-hidden
  tiles show
  the rarity hint "4.2% of CLAOJ users have this" (rare ones < 5% highlighted gold).
  Levelled tiles show it for the next level, with all levels in a tooltip. Up to 3 featured badges above the profile
  tabs; owner gets a "Choose featured" picker.
- (No user hover card exists; featured badges show on the profile only.)
- Unlock toast: when the notification stream delivers `type=achievement`,
  show a toast "🏆 Achievement unlocked: {name} {level}".
- Admin: list + form for custom achievements, award dialog for manual ones.
- vi + en strings.

## Decided by the user

Built-in catalogue (levelled + one-off) as drafted, minus Night owl; custom
achievements via manual award + rule templates; display + 3 featured badges,
no XP/perks; rarity and hidden behaviour as Steam does it: "% of CLAOJ
users" on unlocked and locked achievements, locked hidden ones only as a
"N hidden achievements remaining" count; hidden achievements, including first solve of a problem
(excluding staff/admins) and solving all problems of a type; approach A.

## Calls I made (check these)

- Pioneer is levelled (1/5/10/25/50) and excludes the problem's
  authors/curators/testers as well as staff/superusers; the first eligible
  solver gets it even if staff solved earlier.
- Tag master needs ≥ 5 public problems in the type and is kept when new
  problems are added later. All automatic badges are never revoked.
- Thresholds and constants in the catalogue tables.
- Backfill sends no notifications.
- Custom achievement icons from a fixed icon set, no uploads.
- New permission codename `judge.manage_achievements`.
- `untouched` requires `user_count ≥ 20` so new problems with few attempts
  don't qualify trivially.

## Left to the builder

- Exact SQL per rule; indexes if a rule is slow on prod-sized data (target:
  all `EventAC` checks for one submission < 100 ms).
- Icon set contents (≈ 30 lucide icons).
- Grid/tile markup and the picker UI.
- Tests: each rule's `Progress` on sqlite fixtures; `Check` never lowers a
  level and notifies only on raise; Pioneer exclusions; hidden locked items
  leak no name/key over the API; backfill without notifications; manual
  award/revoke; template backfill on save.
