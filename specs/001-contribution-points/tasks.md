---
description: "Tasks for contribution points"
---

# Tasks: Contribution Points for Content Makers

**Input**: `specs/001-contribution-points/`: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: required by the constitution (principle V). Write a story's tests first and see them fail.

**Format**: `[P]` = can run beside other `[P]` tasks of the same group (different files, nothing unfinished needed). `[US1]` = belongs to user story 1.

**Rules for every task**: user columns hold `judge_profile.id`; tests give a user different `auth_user` and profile ids; only `contribution.Recalculate` writes `contribution_points`.

## Phase 1: Setup

- [X] T001 Run `scripts/dev.sh reset` and `scripts/dev.sh test`, and note the results as the baseline (known: 13 `ui:check` hits)
- [X] T002 Let `scripts/dev.sh test` run the MariaDB tests of `claoj/contribution`: add a step that sets `CONTRIBUTION_TEST_DSN` to the root login of the dev database server and runs `go test -count=1 ./contribution/`. The tests skip when it is unset, as in `claoj/oidcprovider/mariadb_test.go`

## Phase 2: Foundational

**Every story needs this phase.**

- [X] T003 [P] Write tests in `claoj/contribution/values_test.go`: defaults with no row; a missing, non-integer, negative or over-1000 entry falls back to its own default while valid ones are kept; damaged JSON gives all defaults; unknown keys are ignored
- [X] T004 [P] Write shared fixtures in `claoj/contribution/fixture_test.go`: an SQLite database and a MariaDB one (own database, dropped afterwards), with helpers that add users, comments, posts, tickets, problems, contests and editorials
- [X] T005 Implement `claoj/contribution/values.go`: the eleven keys and defaults from data-model.md, `LoadValues(tx)` and `Validate` ("whole numbers from 0 to 1000"), stored as JSON in the `judge_miscconfig` row `contribution_values`. Log each value that falls back (needs T003)

## Phase 3: User Story 1 - Totals that are correct (P1) 🎯 MVP

**Goal**: votes, tickets and suggestions always give the right total.

**Independent Test**: change tickets, votes and suggestions in different orders; the stored total equals a calculation by hand.

### Tests

- [X] T006 [P] [US1] Write `claoj/contribution/compute_test.go`: comments (hidden ones excluded), posts (hidden, unpublished and organization ones excluded, full score for each co-author), tickets × 10, accepted suggestions × 20, negative totals, value 0, users without contributions
- [X] T007 [P] [US1] Write `claoj/contribution/recalculate_test.go`: a wrong stored total is corrected, a second run writes nothing, `FixDrift` touches only users that differ. On MariaDB: 20 parallel votes for one author, each followed by `Recalculate`, all count, with no deadlock
- [X] T008 [P] [US1] In `claoj/api/v2/ticket_status_test.go`, add the failing test for bug 1: mark a ticket contributive (total 10), upvote the creator's comment (total 11), remove the mark (total 1)
- [X] T009 [P] [US1] In `claoj/api/v2/blog_public_test.go`, add the failing test for bug 2: after one upvote, every author's stored total is already 1 higher
- [X] T010 [P] [US1] In `claoj/contribution/blog_vote_test.go`, add the failing MariaDB test for bug 4: parallel votes on one post leave `score` equal to the sum of the votes. Put the score update where both this test and the handler can call it
- [X] T011 [P] [US1] In `claoj/service/problem/problem_service_test.go`, add the failing test for bug 3: `UpdateProblem` making a suggestion public adds 20 to the suggester's stored total at once, hiding it takes them away, and changing the suggester moves them. Also write `claoj/jobs/contribution_test.go`: the first pass corrects old totals; a post whose publish date has passed is counted after a pass; the loop stops with its context

### Implementation

- [X] T012 [US1] Implement `claoj/contribution/compute.go`: `Compute(tx, ids, now)` returns, per user, `count` and `points` for each of the seven sources, and the total. A nil `ids` means everyone. This story fills comments, blogs, tickets and suggestions. Use set-based queries, never one per user (needs T005, T006)
- [X] T013 [US1] Implement `claoj/contribution/recalculate.go` as in research.md R1 and R2: `Recalculate(db, ids)` locks the profile rows in id order **before** any plain read, then computes and writes only differences, 500 users per transaction; `FixDrift(db)` compares without locks, then recalculates those that differ (needs T007, T012)
- [X] T014 [US1] In `claoj/api/v2/comment.go`, call `Recalculate` after the vote is stored and log a failure instead of ignoring it (needs T013)
- [X] T015 [US1] In `claoj/api/v2/blog.go`, change the score with `score = score + ?`, and call `Recalculate` for all authors after the commit (needs T009, T010, T013)
- [X] T016 [US1] In `claoj/api/v2/ticket.go`, remove `ticketContributionPoints` and the delta update from `applyTicketState`, call `Recalculate` after the commit, and update the constant's uses in `admin_ticket_test.go` and `ticket_status_test.go` (needs T008, T013)
- [X] T017 [US1] Implement `RunContributionLoop` in `claoj/jobs/contribution.go` (a pass at start, then every 12 hours, inside `Safely`, logging how many totals changed and how long it took) and start it in `claoj/main.go` (needs T011, T013)
- [X] T018 [US1] In `CreateProblem` and `UpdateProblem` (`claoj/service/problem/problem_service.go`), call `Recalculate` after the commit for everyone on the problem before and after the save, as in research.md R10; log a failure, do not fail the save (needs T011, T013)
- [X] T019 [US1] Delete `claoj/contribution/service.go` once nothing uses it, and make `claoj/cmd/dev-seed/seed.go` get its totals from `contribution.FixDrift` (needs T014–T018)

**Checkpoint**: all four bugs are fixed. Quickstart part 1 passes. This can be released alone.

## Phase 4: User Story 2 - Points for making and testing content (P1)

**Goal**: authors, curators, testers and editorial authors earn points for public work.

**Independent Test**: give users roles on public, hidden and organization-only items; totals match the values table.

### Tests

- [X] T020 [P] [US2] Write `claoj/contribution/roles_test.go` with one case per acceptance scenario of story 2, plus: ties go to author, curator, tester, suggestion in that order; a tester value above the author value wins; an editorial of a hidden problem gives nothing; an expired `valid_until` and an `access_code` change nothing
- [X] T021 [P] [US2] Write `claoj/contribution/visibility_test.go`: contests that are running, upcoming, hidden, private or organization-only count for nobody, neither in points nor in `count`; moving `end_time` into the future takes the points away again

### Implementation

- [X] T022 [US2] Move `publicProblemCondition` from `claoj/api/v2/lesson.go` to `claoj/models/problem.go` and use it in lessons and in `claoj/contribution/compute.go`
- [X] T023 [US2] Extend `claoj/contribution/compute.go` with problem, contest and editorial roles: read (user, item, role) rows of items that count, then pick one award per user and item in Go. An accepted suggestion competes as a role on its problem (needs T020–T022)
- [X] T024 [P] [US2] Extend `claoj/cmd/dev-seed/` with curators, testers, an editorial author, an organization-only problem and one problem suggestion that is not public yet
- [X] T025 [US2] Create `claoj/cmd/contribution-report/main.go`: read-only, prints CSV (`username,stored,new,difference`) for users whose total would change, largest change first; explain its use in `docs/deployment.md` (needs T023)

**Checkpoint**: quickstart part 2 passes. Do not release before story 3: users could not see why totals moved.

## Phase 5: User Story 3 - Seeing where points come from (P2)

**Goal**: every profile shows points per source, adding up to the total.

**Independent Test**: as a guest, compare the parts with the total on profiles with many, some and no contributions.

### Tests

- [X] T026 [P] [US3] In `claoj/api/v2/user_public_test.go`, test `GET /user/:user`: all seven keys are present, the points add up to `contribution_points` even when the stored total is stale, guests get the same as others, and a running contest is in no number
- [X] T027 [P] [US3] Write `claoj-web/src/__tests__/components/ContributionBreakdown.test.tsx`: sources sorted by points, negative points with a minus sign, the explanation when there are no contributions, both languages

### Implementation

- [X] T028 [US3] In `UserDetail` (`claoj/api/v2/user.go`), return `contribution_breakdown` and take `contribution_points` from the same `Compute` result (needs T023, T026)
- [X] T029 [P] [US3] Describe the new field in `docs/openapi/openapi.yaml`, and correct the texts about ±10 points and about votes
- [X] T030 [P] [US3] Add the texts to `claoj-web/src/i18n/en.json` and `claoj-web/src/i18n/vi.json`, and the type to `claoj-web/src/types/index.ts`
- [X] T031 [US3] Create `claoj-web/src/components/profile/ContributionBreakdown.tsx` with theme tokens, and show it beside the performance points section in `claoj-web/src/app/[locale]/user/[username]/UserProfilePageContent.tsx` (needs T027, T028, T030)

**Checkpoint**: quickstart part 3 passes. Stories 1 to 3 can be released together.

## Phase 6: User Story 4 - Admins set the values (P3)

**Goal**: an admin changes any value on one page, and all totals follow. They can also recalculate everyone by hand.

**Independent Test**: change one value; only users with that source move, by the right amount.

### Tests

- [X] T032 [P] [US4] Write `claoj/api/router_contribution_test.go` (through the whole router) from contracts/api.md: reading and saving, 401 and 403, each kind of invalid value (nothing is saved, the message names the key), `updated`, `pending: true` when recalculating fails, an audit log entry. For the recalculate route: a wrong total is corrected, `updated` is right, a second call gives 0, values do not change, 401 and 403, an audit log entry
- [X] T033 [P] [US4] In `claoj/contribution/recalculate_test.go`, add the MariaDB test for saving values during parallel votes: afterwards no total is on the old values
- [X] T034 [P] [US4] Write `claoj-web/src/__tests__/app/adminContributionValues.test.tsx`: cancelling the confirmation sends nothing, a failed save keeps the typed values and shows the message, a failed load shows an error state. "Recalculate all" asks first, is disabled while running, shows the number of changed totals or the error, and keeps unsaved values

### Implementation

- [X] T035 [US4] Add `SaveValues` to `claoj/contribution/values.go` and `RecalculateAll` to `recalculate.go`: commit the row first, then recalculate **all** users with locks (needs T033)
- [X] T036 [US4] Create `claoj/api/v2/admin_contribution.go` and mount the three routes in `claoj/api/router.go`: GET with `judge.view_miscconfig` or `judge.change_miscconfig`, PUT and POST `/recalculate` (which calls `RecalculateAll`) with `judge.change_miscconfig`. Add them to `docs/openapi/openapi.yaml` (needs T032, T035)
- [X] T037 [US4] Add the calls to `claoj-web/src/lib/adminApi.ts` and the texts to `claoj-web/src/i18n/en.json` and `claoj-web/src/i18n/vi.json`
- [X] T038 [US4] Create `claoj-web/src/app/[locale]/admin/contribution-values/page.tsx` (eleven number fields grouped by source, defaults shown, confirmation before saving, a "Recalculate all" button) and its entry under System in `AdminShell.tsx` with `perm: 'judge.change_miscconfig'` (needs T034, T036, T037)

**Checkpoint**: quickstart part 4 passes.

## Phase 7: Polish and release

- [X] T039 [P] Measure on the local MariaDB with 20,000 generated users: one pass under 5 s, a vote under 50 ms more, and "Recalculate all" with every total wrong under 30 s. Record numbers and query plans in `specs/001-contribution-points/research.md`; if a limit is missed, fix it before going on
- [X] T040 [P] Update `docs/database.md` (what `contribution_points` holds and who writes it) and `docs/local-testing.md` (new seed data, `CONTRIBUTION_TEST_DSN`)
- [X] T041 Run `scripts/dev.sh test`; `ui:check` must not show more than the 13 known hits
- [X] T042 Go through `specs/001-contribution-points/quickstart.md` in a browser, at 390 px and on desktop, light and dark, Vietnamese and English
- [X] T043 Before opening a pull request, run the `code-reviewer` subagent on the branch and fix blocking findings
- [ ] T044 Before the release, a maintainer runs `cmd/contribution-report` on a copy of production data and approves the changes. After the merge, update the API description in claoj-mcp

## Dependencies

```text
Setup → Foundational → US1 → US2 → US3 ─┐
                         └──→ US4 ──────┴→ Polish
```

- US2 extends the `Compute` of US1. US3 needs US2 to show every source.
- US4 needs only US1. Its values for roles have an effect once US2 is in.
- US3 and US4 both edit `openapi.yaml`, `en.json` and `vi.json`: do those edits one after the other.

## Parallel Examples

- **Foundational**: T003 and T004
- **US1**: T006 to T011 (six test files); later T014, T015, T016 and T018 (four callers)
- **US2**: T020 and T021; T024 beside T023
- **US3**: T026 and T027; T029 and T030
- **US4**: T032, T033 and T034

## Implementation Strategy

1. **MVP**: phases 1 to 3. It fixes the four bugs and is safe to release alone.
2. **Main release**: phases 4 and 5 together.
3. **Then** phase 6. It can also go out with the main release.

Commit at least once per story, on `acsfid/contribution-points`. The `efficiency-reviewer` subagent
must approve each major change before its commit. Merging to `main` deploys, so nobody merges
without the owner's go-ahead.
