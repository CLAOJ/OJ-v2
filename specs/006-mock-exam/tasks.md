# Tasks: Timed Mock Exams

**Input**: Design documents from `specs/006-mock-exam/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/api.md, quickstart.md

**Tests**: required by constitution V; each story has them.

## Phase 1: Setup

- [X] T001 Add `ExamAttempt`, `ExamAttemptProblem` and `ExamHeldSubmission` in `claoj/models/exam_attempt.go` as in data-model.md (`user_id` "holds judge_profile.id", index `(user_id, ends_at)`, datetime(6)), register them in `claoj/models/v2_owned.go`, and add `ExamProblem.MaxScore` (double, null) and `Exam.Cutoffs` (JSON text, null) in `claoj/models/exam.go`
- [X] T002 [P] Describe the tables and columns in `docs/database.md`

## Phase 2: Foundational

- [X] T003 Write `claoj/exam/attempt.go`: `Running(db, profileID, now)` with problem ids, `Results(db, attempts)` (last submission in exam mode, best in practice mode, `CE`/`IE`/`AB` left out, partial points, 2 decimals, pending, solved before), best attempt per day, and `Compare` with cutoffs (complete exam, unchanged problems and scores, sum of days)
- [X] T004 Test T003 in `claoj/exam/attempt_test.go`, including submissions exactly at the start and the end, equal scores, all-or-nothing problems, rejudged submissions, and the edges of a cutoff
- [X] T005 Write `auth.CurrentAttempt(c)` in `claoj/auth/exam_attempt.go`: the viewer's running attempt with its problem ids, read once per request

## Phase 3: User Story 1 - Sit an exam against the clock (P1)

**Goal**: practice mode from start to score. **Independent test**: quickstart 2.

- [X] T006 [US1] Add `ExamAttemptStart` (days, minutes 15 to 300 only without a duration, 409 `attempt_running` or `in_contest`, profile row locked), `MyExamAttempt`, `ExamAttemptFinish` and `ExamAttemptDetail` in `claoj/api/v2/exam_attempt.go`; mount them in `claoj/api/router.go`
- [X] T007 [US1] Refuse joining a contest during an attempt in `claoj/api/v2/contest_join.go`, under the same profile lock
- [X] T008 [US1] Close topics, editorials, comments, other people's submissions and exam links for the attempt's problems (FR-010) in `claoj/api/v2/problem.go`, `solution.go`, `comment.go`, `submission.go`, `exam.go` and `claoj/auth/submission_access.go`
- [X] T009 [US1] Test T006 to T008 in `claoj/api/v2/exam_attempt_test.go`: two starts at once, two devices, another student's attempt, guest, days, own minutes, contest both ways, every closed place before, during and after
- [X] T010 [P] [US1] Add the attempt client, the clock (server time, asks again when the page is shown) and types in `claoj-web/src/lib/examAttempts.ts` with tests in `claoj-web/__tests__/lib/examAttempts.test.ts`
- [X] T011 [US1] Build `StartExam` (rules, mode, day, minutes, confirm) and `AttemptBar` (time left, announced at 15, 5 and 1 minutes, finish with confirmation) in `claoj-web/src/components/exams/`, and place them on the exam page, problem pages and submission page
- [X] T012 [US1] Build the result page `claoj-web/src/app/[locale]/exam-attempts/[id]/` with score and time per problem, asking again while something is pending
- [X] T013 [P] [US1] Component tests for T011 and T012 in `claoj-web/__tests__/components/ExamAttempt.test.tsx`

## Phase 4: User Story 2 - Sit an exam with results hidden (P1)

**Goal**: nothing tells how a submission did before the end. **Independent test**: quickstart 3 and 4.

- [X] T014 [US2] Create the held row with the submission in `claoj/api/v2/submit.go`
- [X] T015 [US2] Hold back in `claoj/bridge/handler.go`: status `SB`, NULL result, no progress and no further events from grading begin; note `judged` at grading end; keep the row until the attempt has ended
- [X] T016 [US2] Release in `claoj/bridge/exam_release.go`: every 5 seconds, claimed in the database, eight at a time, through the normal grading end; start the loop in `claoj/main.go`
- [X] T017 [US2] Requeue lost held submissions in `claoj/jobs/judge_lost.go`
- [X] T018 [US2] Leave out test cases of status `SB`, and add `held`, in `claoj/api/v2/submission.go` and `claoj/api/v2/admin_submission.go`; keep a held submission held through abort, rejudge, rescore and delete in `claoj/service/submission/`
- [X] T019 [US2] Test T014 to T018 in `claoj/bridge/exam_release_test.go` and `claoj/api/v2/exam_attempt_test.go`: a right and a wrong submission look the same in every place of FR-012; after release everything equals the same submissions made without an attempt; repeated packets, two replicas, a rejudge while held, judging that finishes after the end, a streak across midnight
- [X] T020 [US2] Show "received, result after the exam" on the submission page, the submission list and the problem page in `claoj-web/src/`, with tests

## Phase 5: User Story 3 - Look back at results and past attempts (P2)

**Goal**: review and compare own attempts. **Independent test**: two attempts at one exam.

- [X] T021 [US3] Add `MyExamAttempts` (paged, `exam` filter, best per day) in `claoj/api/v2/exam_attempt.go` with tests, including a deleted exam and a problem that became private
- [X] T022 [US3] Show past attempts on the exam page and all of them at `claoj-web/src/app/[locale]/exam-attempts/`, linked from the user menu, with tests

## Phase 6: User Story 4 - Compare with the real cutoffs (P3)

**Goal**: which prize a score would have reached. **Independent test**: quickstart 6.

- [X] T023 [US4] Read, check and save `max_score` (more than 0, at most 1000, for all problems or none) and `cutoffs` (up to 10, name of 1 to 50 characters, strictly falling, at least 0, not above the total of a complete exam) in `claoj/api/v2/admin_exam.go`, and return them from `claoj/api/v2/exam.go`, with tests
- [X] T024 [US4] Edit both in `claoj-web/src/components/admin/ExamForm.tsx`, and say that the duration is for one day; tests in `claoj-web/__tests__/components/ExamForm.test.tsx`
- [X] T025 [US4] Show cutoffs on request on the exam page, and the comparison on the result page and with past attempts, with tests

## Phase 7: Polish

- [X] T026 [P] Document the routes and new fields in `docs/openapi/openapi.yaml`, and the release steps in `docs/follow-ups.md`
- [X] T027 [P] Add durations, scores, cutoffs, a two-day exam and ended attempts to `claoj/cmd/dev-seed/`
- [X] T028 Run the new Go tests on MariaDB, and measure the release of 200 attempts ending together (SC-006)
- [X] T029 Walk through quickstart.md in a browser at 390 px and 1280 px, light and dark, both languages, and with a real judge
- [X] T030 Run `scripts/dev.sh test`; have the change reviewed by someone who did not write it; fix the findings

## Dependencies

- T001 before everything; T003 and T005 before the stories.
- US2 needs US1's start and end. US3 needs T003. US4 needs T003 and the result page.
- [P] tasks touch other files than their neighbours.

## Implementation Strategy

US1 with US2 is the smallest release worth having: practice mode alone is close to the virtual contests CLAOJ already has.
