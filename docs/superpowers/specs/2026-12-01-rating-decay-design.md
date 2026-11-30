# Contest rating in v2 + inactivity decay

Date: 2026-12-01. Status: approved in conversation, awaiting doc review.
First of three engagement projects (decay → daily streak → achievements);
streak and achievements get their own designs later.

## Why

Contests are the only thing that brings students back. On a long-lived judge
the top of the rating table freezes, and ordinary students lose the reason to
practise. Decay keeps the top moving: a high-rated student who skips a rated
contest they could have entered slowly loses their spot, and gets it back
only by competing.

Discovered while designing: **v2 never rates contests.** `jobs.EnqueueRating`
has no callers and there is no admin button; v1's Django admin "Rate" action
did it. With v1 shutting down, no contest would be rated at all. Fixing that
is part of this project.

## Goals

- Admins can rate (and re-rate) a contest from v2.
- Rating is correct: re-rating replaces rows, honours the rate-exclude list,
  and recomputes later contests in order.
- Players rated ≥ 1900 lose 30, 60, 120, … points (doubling) for each
  consecutive eligible rated contest they skip, never below 1900. Competing in a rated contest clears all their decay.
- Students can see tiers and decay: coloured tier bands on the profile chart,
  a 1900 floor line, missed-contest rows in the history table.

## Non-goals

- Daily streak and achievements (next projects).
- Automatic rating when a contest ends. An admin presses the button, so
  plagiarism/AI-detection review and disqualifications happen first.
- Migrating Django-owned tables. AutoMigrate runs only on new v2 tables.
- Per-contest or admin-configurable decay amount/floor. Constants for now.

## Anti-goals (failure even if it "works")

- Decay leaking into the Elo-MMR skill model (the rating math must stay a
  measure of skill; decay is a display/ranking penalty on top).
- A student losing points for a contest they could not enter (private,
  organization-only, out of rating range, or staff on it).
- Re-rating producing duplicate rows or different numbers than a fresh run.

## Constraints (from the codebase)

- `scoring.RecalculateRatings` (Elo-MMR) recomputes the new mean from the
  user's **whole performance history**, not from the last displayed rating.
  Subtracting from `profile.rating` alone would be undone by the next contest.
- `judge_rating.participation_id` is NOT NULL and unique; decay rows cannot
  live in `judge_rating`.
- The next contest's rating reads `judge_rating` (mean, performances), never
  `judge_profile.rating`, so `profile.rating` is free to hold the decayed
  value.
- Leaderboard (`api/v2/rating.go`), tier colours and contest
  `rating_floor`/`rating_ceiling` checks all read `judge_profile.rating`.
- Two id spaces: `judge_*` tables key by profile id. The new table is about
  rating, so it keys by **profile id** to join cleanly with `judge_rating`.
- Contest staff: `judge_contest_authors`, `_curators`, `_testers`.
  Privacy: `is_private` (+ private contestants), `is_organization_private`
  (+ `judge_contest_organizations`).

## Approaches considered (decay)

- **A. Separate penalty, cleared when the player competes again — chosen.**
  New `rating_decay` table; displayed rating = real rating − decay since last
  rated contest, floored at 1900. Rating math untouched. Trade-off: a player
  can sit out and recover everything with one good contest. Accepted, since
  "play to get your spot back" is the behaviour we want.
- B. Permanent penalty. Real and displayed rating drift apart forever, so the
  ranking stops reflecting skill. Rejected.
- C. Inject a missed contest as a bad performance into Elo-MMR. Distorts the
  skill model for many contests and is hard to explain. Rejected.

Trigger: **admin button** (chosen) vs automatic on contest end (rejected:
cheaters' results would count until someone re-rates).

## Design

### 0. Schema ownership

- Delete `db/ddl_guard.go`, its test, and the `RegisterDDLGuard` call in
  `db/db.go`.
- On API start, `AutoMigrate` **only** v2-owned models (starting with
  `RatingDecay`). Never pass Django models to AutoMigrate.
- Update README invariants and `docs/schema-audit.md`: v2 now owns the schema;
  new tables via AutoMigrate; Django tables are changed only by explicit,
  reviewed SQL.
- `scripts/v2_runtime_tables.sql` stays for existing tables (no churn now).

### 1. New table `rating_decay`

| column | type | note |
|---|---|---|
| id | pk | |
| user_id | profile id, indexed | `judge_profile.id` |
| contest_id | indexed | the skipped contest |
| amount | int | points actually applied (≤ 30; less when hitting the floor) |
| created_at | datetime | |

Unique `(user_id, contest_id)`.

### 2. Rating job (`jobs/rating.go`)

Rate contest X = recompute X and every later contest that **already has
`judge_rating` rows**, in `end_time` order (v1 behaviour). Ended rated
contests nobody has rated yet are not pulled in; they wait for their own
button press. For each contest C in that sequence, in one
transaction:

1. Delete `judge_rating` and `rating_decay` rows for C.
2. Select participants as today, plus: drop users in
   `judge_contest_rate_exclude` for C.
3. Run Elo-MMR as today; insert `judge_rating` rows.
4. **Decay.** Candidates = profiles whose real rating before C is ≥ 1900
   (real rating = latest `judge_rating.rating` before C), who are not rated in
   C, and who were eligible for C:
   - within C's `rating_floor`/`rating_ceiling` (by real rating);
   - not banned from C;
   - C is not private / organization-private (such contests never decay
     anyone; v1-style rated private contests are rare);
   - not an author, curator or tester of C.
   For each candidate, with `k` = number of decay rows since their last
   rated contest, plus one for C:
   `amount = min(30 × 2^(k−1), displayed_before − 1900)` (30, 60, 120, 240…);
   if > 0, insert `rating_decay(user, C, amount)`. The doubling restarts at 30
   after they compete, since all decay clears then.
5. Set `judge_profile.rating` for everyone touched =
   `real − sum(rating_decay.amount for contests after their last rated
   contest)`. (By construction this is ≥ 1900 for decayed users.)

Constants in `jobs/rating.go`: `DecayFloor = 1900`, `DecayBase = 30`.

Re-rating a contest also recomputes decay for it and later contests, so a
fresh run and a re-run give identical results.

### 3. Admin trigger

- `POST /api/admin/contests/:key/rate`, permission `judge.contest_rating`,
  CSRF as usual. Rejects non-rated contests and contests not yet ended.
  Enqueues `EnqueueRating`, returns 202.
- Admin contest page (`admin/contests/[key]`): "Rate contest" button
  (label "Re-rate" if already rated), confirm dialog noting later contests are
  recomputed, toast on enqueue.

### 4. Profile UI (`UserProfilePageContent.tsx`)

- Rating chart: tier colour bands behind the line (from `RATING_VALUES` /
  `RATING_TIERS` in `lib/utils.ts`), dashed line at 1900.
- History table: real contest rank (`judge_rating.rank`, needs adding to the
  rating-history API response) instead of the row index; tier title in tier
  colour; decay rows interleaved by date as "Missed: <contest> −<amount>" in muted
  red.
- One-line explainer on the ratings page: "Rated 1900+? Skipping a rated
  contest you could enter costs 30 points, then 60, 120… for each one in a
  row (not below 1900). Compete to get them back."
- vi + en strings.

## Decided by the user

Floor 1900; doubling decay 30/60/120/… per consecutive missed contest
(chosen over a percentage, which never reaches the floor); approach A; staff
(authors/curators/testers) exempt; admin-triggered rating; remove the no-DDL
rule now that v1 is shutting down.

## Calls I made (check these)

- Private/organization-private contests never cause decay (simpler than
  computing who could see them).
- Decay table keys by profile id, not auth id (unlike other v2-only tables),
  because it joins with `judge_rating`.
- Participants who joined but were not rated (e.g. no submissions in a
  non-rate-all contest) count as skipped and can decay.
- Rating a contest that has later rated contests recomputes them all, like v1.

## Left to the builder

- Exact SQL vs GORM shape for the eligibility query.
- Chart band implementation (Recharts `ReferenceArea` is the obvious fit).
- Tests: a self-contained job test on sqlite covering re-rate idempotence,
  rate-exclude, floor clamp, staff exemption, and decay clearing after a
  rated contest.
