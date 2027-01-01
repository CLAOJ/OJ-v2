# Tasks: Problem Numbers and Tests Are Kept Exactly

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: asked for by FR-016; each test task comes with the task it covers.

**Draft code**: `git stash` "WIP problem authoring phase 1" was written before the spec. Take from it only what these tasks ask for.

## Phase 1: Setup

- [X] T001 Set the draft code aside and point `.specify/feature.json` to this feature

## Phase 2: Foundational

- [X] T002 Add `ErrInvalidLimits`, `CheckTimeLimit` (0.001 to 60 seconds, whole milliseconds), `CheckMemoryLimit` (at least 1024 KB) and the check of points (at least 0) in `claoj/service/problem/limits.go` and `errors.go`, with `limits_test.go`
- [X] T003 [P] Add `Clear`, `HasTests`, `SyncError` and `SetSyncError` in `claoj/problemdata/state.go` following data-model.md, with `state_test.go`

## Phase 3: User Story 1 - Saving changes only what was changed (P1)

**Goal**: renaming a problem changes its name only. **Independent test**: quickstart 1.

- [X] T004 [P] [US1] Show points, time and memory exactly, and build the update from the fields that differ from the saved values, in `claoj-web/src/lib/adminForms.ts`, with `claoj-web/__tests__/lib/adminForms.test.ts`; emptied dates, licences and suggesters are sent as empty (FR-003)
- [X] T005 [US1] Keep the values the form was opened with or last saved, and use them for the update, in `claoj-web/src/components/admin/ProblemForm.tsx` and `claoj-web/src/app/[locale]/admin/problems/[code]/edit/page.tsx`, with `claoj-web/src/__tests__/components/ProblemForm.test.tsx`: two saves in a row, a change taken back, a failed save, a background refetch
- [X] T006 [P] [US1] Show memory unrounded in `claoj-web/src/app/[locale]/admin/language-limits/page.tsx`

## Phase 4: User Story 2 - The judges grade with the tests the page shows (P1)

**Goal**: submissions are graded with the tests shown, refused, or the page says otherwise. **Independent test**: quickstart 4 to 6.

- [X] T007 [US2] In `claoj/api/v2/admin/problem_data.go`, record and clear the out-of-step mark on every sync, empty the judges' files after a deletion that leaves no test (setting the mark if that fails), skip problems managed by hand, and add `judge_error` to the test data answer
- [X] T008 [US2] Add `POST /api/admin/problem/{code}/data/sync` in `claoj/api/v2/admin/problem_data.go` and `claoj/api/router.go`; without rows it empties the judges' files only if the mark comes from a deletion
- [X] T009 [US2] Delete whole subtasks, renumber `batch_dependencies`, remove only unused files and answer `deleted` in `claoj/api/v2/admin/problem_data_testcase.go`
- [X] T010 [US2] Hide the mark from the file list, and refuse reading or deleting it, in `claoj/api/v2/admin/problem_data_files.go`
- [X] T011 [US2] Cover T007 to T010 in `claoj/api/v2/admin/problem_data_upload_test.go`
- [X] T012 [P] [US2] Refuse submissions without tests (409, `no_tests`) after all access checks and before storing, except for problems managed by hand, in `claoj/api/v2/submit.go`, with `submit_no_tests_test.go`
- [X] T013 [US2] Show the notice with its reason and "Đồng bộ lại", and ask before deleting a subtask, in `claoj-web/src/app/[locale]/admin/problems/[code]/data/page.tsx` and `claoj-web/src/lib/adminApi.ts`, with `claoj-web/__tests__/app/adminProblemDataBatchConfirm.test.tsx`
- [X] T014 [P] [US2] Show the refusal in `claoj-web/src/app/[locale]/problem/[code]/ProblemPageContent.tsx`

## Phase 5: User Story 3 - Limits that make sense (P1)

**Goal**: limits to the millisecond; impossible values are explained. **Independent test**: quickstart 2 and 3.

- [X] T015 [US3] Check limits in `CreateProblem`, and in `UpdateProblem` only for values that change, in `claoj/service/problem/problem_service.go`, with `problem_service_test.go`
- [X] T016 [US3] Accept 0 points and answer 400 with the reason in `claoj/api/v2/admin_problem.go` and `problem_suggest.go`, for organizations too, with tests
- [X] T017 [P] [US3] Check time and memory, when changed, in `claoj/api/v2/language_limit.go`, with tests
- [X] T018 [P] [US3] Answer `bad_limits` and leave nothing behind in `claoj/api/v2/admin/polygon_endpoints.go`, with `claoj-web/src/__tests__/app/adminPolygonImport.test.tsx` for its message
- [X] T019 [US3] Milliseconds, quick choices and a message at each field in `claoj-web/src/components/admin/problem-form/BasicInfoSection.tsx`, letting unchanged old values pass, with `ProblemForm.test.tsx`
- [X] T020 [US3] The same checks for language limits in `claoj-web/src/app/[locale]/admin/language-limits/page.tsx`

## Phase 6: Polish

- [X] T021 [P] Add all texts to `claoj-web/src/i18n/vi.json` and `en.json`; `npm run i18n:check` and `ui:check` pass
- [X] T022 [P] Update `docs/openapi/openapi.yaml` after contracts/api.md
- [X] T023 Run `scripts/dev.sh test`, `go vet`, type check and lint
- [X] T024 Go through [quickstart.md](quickstart.md) with MariaDB, a real judge and a browser at 1440 and 375 px; remove the test data afterwards

## Dependencies

- T002 before T015 to T018. T003 before T007, T008, T010 and T012.
- T004 before T005 before T019 (same form). T007 before T008 and T013. T009 before T011.
- US1, US2 and US3 do not depend on each other apart from the shared form (T005, T019) and language limits page (T006, T020).

## Parallel Examples

- T002 with T003; T004 with T007; T012, T014, T017 and T018 together.

## Implementation Strategy

US1 alone already stops silent changes and can be released first. US3 fixes the reported 0.25 seconds. All three are planned for one release.

## Phase 7: Convergence

- [X] T025 Report a checker or grader change that the judges did not get with the notice instead of a success, in `claoj-web/src/components/admin/problem-data/ConfigTab.tsx` and the test data page, per FR-013 (partial)
- [X] T026 Test that a Polygon package with limits out of range is refused with `bad_limits` and leaves nothing, in `claoj/api/v2/admin/polygon_import_test.go`, per FR-016 (partial)

## Phase 8: Review before the pull request

- [X] T027 Undo T025: the server answers a checker or grader change that fails with an error, never with "saved but not synced"
- [X] T028 "Delete all" on a problem whose tests only the judges know leaves them, in `claoj/api/v2/admin/problem_data_testcase.go`
- [X] T029 Refuse submissions without tests after the restrictions of the user, in `claoj/api/v2/submit.go`
- [X] T030 Accept a suggested package with limits out of range with the default limits and a note, in `claoj/api/v2/suggestion_review.go`
