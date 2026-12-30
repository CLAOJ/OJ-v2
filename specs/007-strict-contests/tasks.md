# Tasks: Strict Contests and Results After the Contest

**Input**: Design documents from `specs/007-strict-contests/`

**Tests**: required by constitution V; each story has them.

## Phase 1: Foundation

- [X] T001 Add `ContestMode` and `ContestParticipationState` in `claoj/models/contest_mode.go`, `ParticipationID` and `ReleasingAt` on `ExamHeldSubmission`, register them in `claoj/models/v2_owned.go`, describe them in `docs/database.md`
- [X] T002 Write `claoj/auth/active_contest.go`: whether the active participation is strict, and its problems; extend `AttemptProblemIDs` with them, keeping lists of submissions as they are
- [X] T003 Read and write the settings in `claoj/service/contest/` and `claoj/api/v2/admin_contest.go` (create, organization create, update, detail, clone; refused after the first submission) with tests

## Phase 2: User Story 2 - Only one thing at a time (P1)

- [X] T004 [US2] Make joining one transaction under the profile lock in `claoj/api/v2/contest_join.go`: refuse a running exam or other contest by name, return into the active contest, no trace when refused; name the contest in `claoj/api/v2/exam_attempt.go`
- [X] T005 [US2] Do not enter registered people who are busy or have left in `claoj/jobs/contest_start.go`
- [X] T006 [US2] Tests for T004 and T005 in `claoj/api/v2/contest_mode_test.go` and `claoj/jobs/contest_start_test.go`, also two requests at once on MariaDB

## Phase 3: User Story 1 - Stay inside a rated or strict contest (P1)

- [X] T007 [US1] Final leaving, the strict choice of a virtual run, and `GET /me/contest` in `claoj/api/v2/contest_join.go` and `claoj/api/router.go`, with tests
- [X] T008 [US1] Return the new fields from contest list and detail in `claoj/api/v2/contest/contest.go`
- [X] T009 [US1] `claoj-web/src/lib/activeContest.ts` and the common lock in `lib/examLock.ts`; guard, navigation and user menu (logging out stays) with tests
- [X] T010 [US1] Warning before joining and registering, with the choice for virtual runs; leave confirmation; badges in list and page, in `claoj-web/src/components/contests/` and `claoj-web/src/hooks/useJoinContest.tsx`, with tests
- [X] T011 [US1] Empty editor at the start of a strict contest in `claoj-web/src/app/[locale]/problem/[code]/ProblemPageContent.tsx`

## Phase 4: User Story 3 - The way back (P2)

- [X] T012 [US3] Mark the contests tab, lead it and the list to the active contest, in `claoj-web/src/lib/navbar.ts` and `claoj-web/src/components/exams/ExamGuard.tsx`
- [X] T013 [US3] Bar with time left, virtual and spectating note, end message, in `claoj-web/src/components/contests/ContestBar.tsx`, on every problem of the active contest, with tests

## Phase 5: User Story 4 - Results only at the end (P2)

- [X] T014 [US4] Hold submissions in `claoj/api/v2/submit.go`, inside and outside the participation; ignore pretests in `claoj/jobs/judge.go`
- [X] T015 [US4] Release in `claoj/bridge/contest_release.go`, sharing the loop of exams
- [X] T016 [US4] Count the last submission in all formats in `claoj/contest_format/`
- [X] T017 [US4] Scoreboard notes and submitted cells, `held_for`, no rating while held, in `claoj/api/v2/contest_ranking.go`, `submission.go`, `admin_contest.go` and `claoj/jobs/rating.go`
- [X] T018 [US4] Tests: nothing leaks, release equals ordinary grading, two replicas, virtual run, moved end, each format with last and best on MariaDB, in `claoj/bridge/contest_release_test.go` and `claoj/contest_format/counted_test.go`
- [X] T019 [US4] Contest form in `claoj-web/src/components/admin/contest-form/`: settings, hidden pretests; scoreboard and submission notes in the web app, with tests

## Phase 6: User Story 5 - Submission in context (P2)

- [X] T020 [US5] Problem name as heading, and the right bar, in `claoj-web/src/app/[locale]/submission/[id]/SubmissionPageContent.tsx`, with tests

- [X] T027 [US5] Submissions link in `claoj-web/src/components/contests/ContestBar.tsx`, and the bar on `claoj-web/src/app/[locale]/submissions/page.tsx`, with tests

## Phase 7: User Story 6 - Make a contest from an exam (P3)

- [X] T023 [US6] `id` of each problem in `GET /api/exam/{slug}` in `claoj/api/v2/exam.go` and `docs/openapi/openapi.yaml`, with a test
- [X] T024 [US6] Exams in the problem search of `claoj-web/src/components/admin/contest-form/ProblemsSection.tsx`: marked, with the number of problems, added at once, undo, with tests

## Phase 8: User Story 7 - Contests that are not for everyone (P3)

- [X] T025 [US7] `contest_mode.unlisted` and `auth.ListedContestFilterFor` in every list of contests in `claoj/`, `restricted=0`, `has_access_code`, `is_private` and `unlisted` in the API, with tests
- [X] T026 [US7] Icons, the switch to hide restricted contests, and the setting in the form, in `claoj-web/src/`, with tests
- [X] T028 [US4] Found by exploratory testing: scoring of `ioi`, `ioi16` and `ecoo` as in v1 in `claoj/contest_format/`, order of ties in `claoj/api/v2/contest_ranking.go`, own submissions after the contest in `claoj/api/v2/submission.go`, and the display of time, ranks and bonuses in `claoj-web/src/app/[locale]/contest/`, with tests
- [X] T029 [US3] Clarifications for contestants: notifications and limits in `claoj/api/v2/contest/contest_clarification.go`, tab in `claoj-web/src/app/[locale]/contest/[key]/ContestPageContent.tsx`, link in `ContestBar.tsx`, `ClarificationList.tsx`, with tests
- [X] T030 [US3] Comments closed during a contest in `claoj/api/v2/admin_comment_lock.go`, `claoj/auth/active_contest.go` and `Comments.tsx`; mail of questions in `claoj/email/email.go`; scoreboard visibility on the contest page, with tests

## Phase 9: Polish

- [X] T021 `docs/openapi/openapi.yaml`, `docs/local-testing.md` as needed
- [X] T022 `scripts/dev.sh test`; quickstart with the real judge and a browser. Not tried: the load of 300 people with 3,000 submissions

## Dependencies

- Phase 1 comes first. US2 before US1 (both change joining), US1 before US3 (same client state). US4 needs only Phase 1; US5 needs the bar of US3.
- In parallel: T005 with T004; T016 with T014 and T015; T012 with T013.
- Smallest useful release: Phases 1 to 3.
