# Research: Contribution Points

Findings come from reading the code on 2026-12-28. The bugs were not reproduced yet; the first
tests do that.

## R1. How the total stays correct

**Decision**: recalculate from the sources, never add or subtract. `Recalculate(ids)` opens a
transaction, locks those `judge_profile` rows in id order, and only then reads the values and
sources, and writes the totals that differ. Callers run it **after** their own commit.

**Rationale**: two recalculations of one user queue on the lock. The later one starts reading
after the earlier one has finished, so it sees every vote committed by then. Under MariaDB's
REPEATABLE READ the snapshot is taken at the first plain read, so the lock must come first.

**Alternatives**: `+= delta` (today's ticket code) drifts as soon as a rule changes. Recalculating
inside the voter's transaction holds locks on several users at once and can deadlock.

## R2. Changes that nobody triggers

**Decision**: `RunContributionLoop` runs at start and every 12 hours. `FixDrift` computes all
totals without locks, compares them with the stored ones, and calls `Recalculate` for the users
that differ, 500 at a time.

**Rationale**: contests end and publish dates pass without a request. Roles and visibility are
written in more than ten places (`api/v2/admin.go`, `solution.go`, `admin_contest.go`,
`service/problem`, `service/contest`, imports, clones), and a hook in each would be forgotten in
the next one. The loop never writes a number it computed without the lock, so it cannot overwrite
a newer vote. Several replicas only
repeat the check.

**Alternatives**: hooks everywhere (fragile); an asynq task (needs Redis and a scheduler, and
gains nothing); computing on every read (the ranking has to sort by a stored column).

## R3. Computing

**Decision**: SQL sums comments, posts and tickets per user. The role rows of items that count are
read as (user, item, role), and Go picks the highest value per user and item.

**Rationale**: "highest role, ties by order, then grouped by source" is a short loop in Go and is
easy to test. In SQL it needs window functions that must behave the same on SQLite and MariaDB.
All the role tables have an index on `profile_id`.

## R4. Where the breakdown comes from

**Decision**: `GET /api/user/:user` computes this user's breakdown live and returns it in a new
field, `contribution_breakdown`. Its existing `contribution_points` becomes the sum of the same result.

**Rationale**: the total and its parts are in one response, so they always agree (FR-017), even in
the minutes before the loop runs. No new public route is needed. Only the ranking and the other
lists use the stored total.

**Alternatives**: a separate route like `pp-breakdown` could disagree with the total on the page.

## R5. Storing the values

**Decision**: one `judge_miscconfig` row, key `contribution_values`, holding JSON. Missing or
invalid entries use the default. A save commits the row, then recalculates **all** users in
batches, with locks, before it answers.

**Rationale**: this follows `SetDecayEnabled`, needs no schema change, and one row makes the save
all-or-nothing. The audit middleware on `/admin` already records the change.

**Alternatives**: eleven rows (a save could be half done); a new table (more to maintain for one
record); environment variables (admins cannot change them).

**If recalculating fails after the save**: the values stay, the answer says `pending: true`, and
the loop finishes the work.

## R6. Votes on blog posts

**Finding**: besides reading the old score, `BlogVote` reads the post, changes its score in memory
and writes the number back. Two votes at the same moment can lose one. Comments already use
`score = score + ?`.

**Decision**: use the same atomic update for posts, and recalculate the authors after the commit.

## R7. Caches

**Finding**: nginx keeps guest answers of `/api/users` and `/api/user/<name>` for 10 seconds and
guest pages for 15, and `UserList` keeps its rankings for 10 seconds.

**Decision**: leave the caches alone. Signed-in users see a changed profile at once; guests and
rankings within about 30 seconds. FR-008 and SC-002 now say so. The new field is safe to cache,
because it does not depend on the viewer.

## R8. What the numbers could reveal

- A contest counts only after `end_time`, so work on an upcoming or running one never shows.
- Hidden and organization-only items are filtered in the query, so they are in no count.
- A problem that is public while a contest still uses it counts at once. Its page already shows
  its authors, so this reveals nothing new about them. A curator or tester shows only as a count.

## R9. Manual recalculation

**Decision**: `POST /api/admin/contribution-values/recalculate` runs the same `RecalculateAll` that
a save uses, for all users, and answers when it is done. It is not needed in normal use, because
the loop corrects totals every 12 hours. It lets an admin fix and check totals at once, for
example after editing the database or when the loop has a problem.

**Rationale**: no second code path. Each batch is locked and gives the same result when run twice,
so pressing the button twice only costs time.

**Alternatives**: a background job with progress is more than needed if a run takes seconds; the
speed test with 20,000 users checks that. One user at a time: the button already covers it.

## R10. Saved problems

**Finding**: only `CreateProblem` and `UpdateProblem` in `claoj/service/problem/problem_service.go`
can make a problem public. Suggestions, clones and new drafts always start hidden.

**Decision**: both recalculate, after their commit, everyone on the problem: suggester, authors,
curators, testers and editorial authors, as they were before the save and as they are after it.
So an accepted suggestion pays at once, and hiding a problem or removing a role takes points away
at once. A failure is logged and does not fail the save.

**Why the loop stays**: contest ends and publish dates have no request to hook into, and it
is the safety net for any place without a hook. With profiles computed live, the delay is only
visible in rankings. The project owner chose a check every 12 hours on 2026-12-28.

## R11. Measured speed

Local MariaDB, 20,000 generated users with 200,000 comments, 20,000 tickets, 5,000 problems and
1,000 contests that all have an author, curator and tester. Several runs.

| What | Time | Limit |
|---|---|---|
| Regular check, all totals right | 0.33 to 0.51 s | 5 s |
| Regular check, most totals wrong | 1.7 to 2.2 s | 5 s |
| "Recalculate all", most totals wrong | 1.9 s | 30 s |
| One user, after a vote | 7 to 11 ms | 50 ms |
| One user with 5,000 comments | 13 to 19 ms | 50 ms |

Query plans for one user:

| Source | Plan |
|---|---|
| Comments, tickets | lookup by index on the user column |
| Problem and contest roles | locally a scan of the join table (5,000 and 1,000 rows), then the item by primary key |
| Suggestions | locally a scan of `judge_problem` (5,000 rows) |

The local schema lacks two kinds of index that v1's Django foreign keys normally create: `profile_id`
in the role tables and `judge_problem.suggester_id`. The limits hold without them. Production should
have them, but this was not checked. For all users at once, comments are read in full from the index.
