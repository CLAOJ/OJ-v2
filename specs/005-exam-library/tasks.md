---
description: "Tasks for the exam library"
---

# Tasks: Exam Library

**Input**: `specs/005-exam-library/`: [plan.md](plan.md), [spec.md](spec.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: required by the constitution (principle V).

**Format**: `[P]` = can run beside other `[P]` tasks of the same group. `[US1]` = belongs to user story 1.

**Rules for every task**: problems reach a viewer only through `auth.VisibleProblemFilter`; drafts answer 404; tests give a user different `auth_user` and profile ids; texts go into both `en.json` and `vi.json`.

## Phase 1: Setup

- [X] T001 Start the local stack (`scripts/dev.sh up`) and record the baseline of `scripts/dev.sh test`

## Phase 2: Foundational

**Every story needs this phase.**

- [X] T002 [P] Create the five models of data-model.md in `claoj/models/exam.go` and list them in `claoj/models/v2_owned.go`
- [X] T003 [P] Move the permission seeding from `claoj/lesson/seed.go` to `SeedPermissions(db, model, perms)` in `claoj/models/permission_seed.go`; lessons call it
- [X] T004 [P] Implement `Fold` and `Matches` in `claoj/exam/text.go` with `text_test.go`: the FR-012 table, `đ`, `30/4`, "TP. Hồ Chí Minh"
- [X] T005 [P] Implement the FR-015 provinces in `claoj/exam/places.go` with `places_test.go`: 34 present, 29 former, unique codes, every merger points to a present province, longest name wins
- [X] T006 Implement `claoj/exam/seed.go` with a test (permissions `edit_exam`, `publish_exam`; the eight starting categories, created once) and call it in `claoj/main.go` (needs T002, T003)
- [X] T007 Delete `exam_problem` rows with a problem in `claoj/service/problem/problem_service.go`, with a test (needs T002)

## Phase 3: User Story 1 - Find an exam and work through it (P1) 🎯 MVP

**Goal**: guests browse exams and open their problems.

**Independent Test**: with published exams in the seed, go from `/exams` to a problem without signing in.

- [X] T008 [US1] Write `claoj/api/v2/exam_test.go`: list fields, order (year, date, name), paging, detail in exam order with days, former address, 404 for draft, missing and invisible exams; a hidden and an organization problem as guest, member, tester and editor never change counts for the others; "x of y"
- [X] T009 [US1] Implement `ExamList` and `ExamDetail` in `claoj/api/v2/exam.go` as in contracts/api.md, and their routes in `claoj/api/router.go` (needs T008)
- [X] T010 [P] [US1] Add `SitemapExams`, its index entry and `/exams` to `claoj/api/v2/sitemap.go`, with a test
- [X] T011 [P] [US1] Create `claoj-web/src/lib/exams.ts` (types, calls, address ⇄ filters, grouping by day) with a Jest test
- [X] T012 [US1] Build `/exams` in `claoj-web/src/app/[locale]/exams/`: server render with the filters of the address, categories with count and years, list, paging, loading, empty and error states (needs T011)
- [X] T013 [US1] Build `/exams/[slug]` in `claoj-web/src/app/[locale]/exams/[slug]/`: facts, note, problems by day, "x of y problems available", link back to the last list, permanent redirect from a former address (needs T011)
- [X] T014 [US1] Add exams in several categories, one draft, one with days, one incomplete, a Long An and a Tây Ninh exam, plus the "Đề thi" navigation row, to `claoj/cmd/dev-seed/`; English label in `Navbar.dbLabels`

**Checkpoint**: quickstart part 1.

## Phase 4: User Story 3 - Create and maintain exams (P1)

**Goal**: editors prepare drafts, publishers publish and correct.

**Independent Test**: create, edit, publish, unpublish and delete an exam in the admin area.

- [X] T015 [US3] Write `claoj/api/v2/admin_exam_test.go`: every rule of data-model.md; both permissions on every route; old version 409; taken and former addresses; unknown and hidden problems 400; a hidden problem already in the exam may stay; category in use 409; category order
- [X] T016 [US3] Implement `claoj/api/v2/admin_exam.go` (exams and categories) and its routes (needs T015)
- [X] T017 [P] [US3] Add `EXAM_PERMS` and `canEditExams` to `claoj-web/src/lib/permissions.ts`, and use them in `AdminShell.tsx`, `UserMenu.tsx` and `MobileMenu.tsx`
- [X] T018 [US3] Build `claoj-web/src/components/admin/ExamForm.tsx` and `admin/exams/[id]/page.tsx`: all fields, problem search, order, days, marks for non-public problems, errors that keep the text (needs T016)
- [X] T019 [US3] Build `admin/exams/page.tsx` (filter by status and by missing original number, search, delete with confirmation) and `admin/exams/categories/page.tsx` (needs T016)
- [X] T020 [P] [US3] Jest test of `ExamForm`: sends the right body, keeps the text on 409, hides publishing from an editor

**Checkpoint**: quickstart parts 8 and 9.

## Phase 5: User Story 2 - Build the library from problems already here (P1)

**Goal**: suggestions from problem names, confirmed in the editor.

**Independent Test**: problems "TS10 Đắk Lắk 2023 - Bài 1" to "Bài 5" become one suggestion; saving it gives an exam with five problems in order.

- [X] T021 [US2] Write `claoj/exam/suggest_test.go` with real names from the live site: Vòng, Bảng, Khối split; Ngày, Buổi group; "Bảng điện tử" is a title; dash and case differences join; category and province guesses; empty when unsure; additions; unmatched
- [X] T022 [US2] Implement `claoj/exam/suggest.go` and measure it on the real problem names: at least 85% of the problems in exam groups get a suggestion, SC-002 (needs T004, T005, T021)
- [X] T023 [US2] Implement `claoj/api/v2/exam_suggestion.go` (list, dismiss, restore) with tests for visibility, dismissal and changed problems, and one test that asks every exam endpoint as guest, user, organization member, editor and publisher for a draft and a hidden problem, SC-006 (needs T016, T022)
- [X] T024 [US2] Build `admin/exams/suggestions/page.tsx`; "Review" opens `ExamForm` filled in, for a new exam or an addition (needs T018, T023)

**Checkpoint**: quickstart part 7.

## Phase 6: User Story 4 - Search and filter that find what is there (P2)

**Independent Test**: the FR-012 searches; no offered filter value gives an empty list.

- [X] T025 [US4] Add tests to `claoj/api/v2/exam_test.go`: search words, combined filters, facets with counts, present and former provinces, chosen value kept at 0, every offered value has results
- [X] T026 [US4] Implement search, filters and facets in `ExamList` (needs T004, T005, T025)
- [X] T027 [US4] Add the search field, year and place filters and the "nothing found" state to `ExamsPageContent.tsx`, kept in the address (needs T012, T026)

**Checkpoint**: quickstart parts 2 and 3.

## Phase 7: User Story 5 - See progress and what to expect (P2)

**Independent Test**: marks and counts equal the problem list for a user with solved problems.

- [X] T028 [US5] Add tests to `claoj/api/v2/exam_test.go`: solved and attempted as in the problem list, partial AC, archived submissions, guest; editorial published, unpublished and in a contest; topics only at their own address
- [X] T029 [US5] Implement progress, points range, editorial flags and `ExamTopics` in `claoj/api/v2/exam.go` (needs T028)
- [X] T030 [US5] Show progress, "Show points", "Show topics" with its warning, and editorial links on both pages (needs T013, T029)

**Checkpoint**: quickstart part 4.

## Phase 8: User Story 6 - Go from a problem to its exam (P2)

**Independent Test**: the box on a problem page, also inside and after a contest.

- [X] T031 [US6] Implement `ProblemExams` in `claoj/api/v2/exam.go` with tests: two exams, draft, hidden sibling, hidden problem, in a contest with and without the problem, after leaving
- [X] T032 [US6] Create `claoj-web/src/components/problems/ProblemExams.tsx` and place it in `ProblemPageContent.tsx`, with a Jest test (needs T031)

**Checkpoint**: quickstart part 5.

## Phase 9: Polish

- [X] T033 [P] Describe the routes in `docs/openapi/openapi.yaml` and the tables in `docs/database.md`
- [X] T034 [P] Add the exam pages and endpoints to the shared lists in `scripts/v2-nginx/v2.conf`
- [X] T035 [P] Write the release steps (navigation row, permissions, province check, nginx) in `docs/follow-ups.md`
- [X] T036 Run every endpoint on the local MariaDB with 1,000 exams and measure it (SC-008)
- [X] T037 Walk through quickstart.md in a browser, at 390 px and desktop width, light and dark
- [X] T038 Run all checks of `scripts/dev.sh test` and compare with T001
- [X] T039 Independent code review and efficiency review of the change; fix what they find

## Dependencies

Phase 2 blocks everything. US1 comes first; US3 needs only phase 2; US2 needs US3 (its form); US4 and US5 extend US1; US6 needs only phase 2.

**Parallel**: T002 to T005; T010 and T011; web work of US3 beside US4 or US5 on the server; T033 to T035.

**MVP**: US1 with US3: a library that editors fill by hand. All stories are meant for one release.
