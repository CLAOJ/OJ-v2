# Contribution points: input for Spec Kit

Decided on 2026-12-28. Part 1 is the input for `/speckit-specify`. Part 2 is for `/speckit-plan`.
Delete this file once both have run.

## Part 1: for /speckit-specify

Make contribution points reward the people who make and test content, let admins set the values,
show users where their points come from, and fix the errors in today's totals.

### Why

Today only votes, contributive tickets and accepted problem suggestions earn points. Writing,
curating or testing problems and contests, and writing editorials, earn nothing. Totals are also
wrong in three ways:

- A contributive ticket adds 10 points, but the next vote on that user's content turns it into 5.
- A vote on a blog post reaches its author's total only when a later vote comes in.
- An accepted suggestion adds nothing until someone votes on the suggester's comments or posts.

### Values

| Source | Starting value |
|---|---|
| Problem: author / curator / tester | 20 / 10 / 5 |
| Contest: author / curator / tester | 30 / 15 / 10 |
| Editorial: author | 10 |
| Accepted problem suggestion | 20 |
| Ticket marked contributive | 10 |
| Comment score, per point | 1 |
| Blog post score, per point | 1 |

### Rules

1. The total is the sum of all sources. It can be negative, because scores can be.
2. **One award per person per problem or contest**: the highest-valued of their roles. An accepted
   suggestion counts as a role on that problem, so a suggester who is also its author gets 20.
3. An editorial is an item of its own: the author of a problem and its editorial gets both awards.
4. People who share a role each get the full value.
5. What counts:
   - a problem that is public and not private to an organization;
   - a contest that is visible, has ended, and is not private to an organization or to chosen users;
   - an editorial that is public and past its publish date, on a problem that counts;
   - a blog post that is visible, past its publish date and not in an organization;
   - a comment that is not hidden.
6. An item that stops counting (hidden, made private, deleted) or a removed role takes its points
   away. Points are never kept as history.

### Admin settings

- One admin page shows all eleven values. It needs the permission that guards other site settings.
- Values are whole numbers from 0 to 1000. 0 switches a source off. An invalid value saves nothing.
- Saving recalculates every user. The page says that totals and rankings will change, and asks for
  confirmation. The change appears in the audit log.

### Breakdown

- Every profile publicly shows points per source: problems, contests, editorials, comments, blog
  posts, tickets and suggestions, with item counts. The parts always add up to the total shown.
- It shows counts and points only, and only for items that count. Nothing in it may hint at a
  hidden problem, an unfinished contest or a private ticket.
- A user with no contributions sees a short explanation of how to earn points.

### Freshness

- Votes, ticket changes and new settings show in the total at once.
- Everything else shows within 5 minutes, including changes nobody triggers: a contest ending or
  a publish date passing.
- On release, every existing user is recalculated once without anyone starting it.

### Important cases

- Someone is added to a contest before it ends: their total does not move until it ends.
- Two votes on one author arrive together: both are counted.
- An admin saves new values while people vote: no total is left on the old values.
- Clones and imports give points under the same rules, once the copy itself counts.

### Out of scope

- Points for anything else, such as lessons, clarifications or organization work.
- Changing how performance points or ratings work.
- History or notifications of point changes.
- New limits on who can be given a role.

### Assumptions (confirmed 2026-12-28)

- An access code does not make a contest private: it still counts.
- An editorial past its "valid until" date still counts.
- Restricted or banned users keep their points; who appears in rankings does not change.

### Success

- For every user, the stored total equals the sum of the breakdown.
- Marking a ticket contributive and then voting on that user's comment gives +10 and +1.
- Texts are in Vietnamese and English, and both pages work on a phone.

## Part 2: for /speckit-plan

- `claoj/contribution/service.go` holds the formula. Keep one definition that gives both the total
  and the breakdown. The second ticket constant (`ticketContributionPoints`, `api/v2/ticket.go`)
  and its `+= delta` update go away.
- **Suggested approach**: recalculate one user right after a vote or ticket change, and all users
  in a periodic set-based pass that writes only rows that differ. The pass covers contest ends,
  publish dates, the first run and every place that writes roles or visibility (`api/v2/admin.go`,
  `admin_contest.go`, `solution.go`, `service/problem`, `service/contest`, Polygon import) without
  a hook in each. It must be safe with several API replicas; see the loops started in `main.go`.
- `api/v2/blog.go` recalculates through `db.DB` inside a transaction, so it reads the old score.
  Pass the transaction, or run it after the commit. Callers also ignore the returned error.
- Settings: follow `SetDecayEnabled` (`jobs/rating_decay.go`) and `api/v2/admin_rating_decay.go`:
  `judge_miscconfig`, guarded by `judge.change_miscconfig`. Its key is at most 30 characters. The
  generic misc-config editor can also change the row, so bad values must fall back safely.
- No schema change is expected: roles are in `judge_problem_{authors,curators,testers}`,
  `judge_contest_{authors,curators,testers}` and `judge_solution_authors`, all keyed by profile id.
- Web: the breakdown sits beside the performance points one in `UserProfilePageContent.tsx`; the
  total also appears on `/contributors`, `/users` and the home page. nginx caches some guest
  responses (`scripts/v2-nginx/v2.conf`).
- `docs/openapi/openapi.yaml`: new routes, and the texts that describe ±10. claoj-mcp keeps a copy.
- There are no tests for the formula today. Test on SQLite and on MariaDB, and extend
  `cmd/dev-seed` with curators, testers and a suggested problem.
- Give maintainers a before/after comparison of totals before the release: organization post
  authors lose points and setters gain many.
