# Tasks: A Faithful Polygon Import

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: asked for by Constitution V; each task includes its tests, and a fix has one that fails without it. Each phase is committed once its tests pass.

## Phase 1: Setup

- [X] T001 Branch `acsfid/polygon-import` from `acsfid/problem-steps`; commit `specs/019-polygon-import/`, `specs/020-select-and-checker/` and `specs/polygon-import-input.md`, and not `specs/organization-access-settings-input.md`

## Phase 2: Foundational - Decimal points

- [ ] T002 `WidenTestPoints` in `claoj/models/test_points.go`: MariaDB only, type read before and after, `GET_LOCK` on one connection, `lock_wait_timeout` 30 s, `points DOUBLE NULL`; called in `claoj/main.go` after `MigrateV2Owned`, which stops the server on an error. Test against MariaDB: whole numbers, empty and large values stay, two at once, a second run does nothing, an error is returned when the type is not double afterwards (FR-023, R4)
- [ ] T003 `Points *float64` in `claoj/models/problem_data.go`, its JSON in `claoj/api/v2/admin/problem_data.go`, `Points float64` in `claoj/problemdata/write.go`, `judgeCases`, `claoj/cmd/dev-seed/seed.go`. Tests: 2 is written as `2` and 2.5 as `2.5` in JSON and `init.yml`; files of existing problems do not change (FR-004, FR-005, R3)
- [ ] T004 `subtask_points` takes a decimal above 0 and at most 1,000,000 in `claoj/api/v2/admin/problem_data.go`, and its field in `claoj-web/src/components/admin/problem-steps/TestsPart.tsx` (FR-004)
- [ ] T005 [P] Points shown with at most three decimals in `TestsPart.tsx`, `claoj-web/src/components/admin/problem-data/ReorderTests.tsx`, the submission page and the admin submission pages, with one formatter in `claoj-web/src/lib/` (FR-005)

**Checkpoint**: existing problems look, score and sync as before.

## Phase 3: User Story 1 - Tests keep the form they had on Polygon (P1)

**Independent test**: quickstart 1 to 3.

- [ ] T006 [US1] Single tests in `claoj/polygon/plan.go`: tests without a group, each-test groups that no dependency ties; dependencies number subtasks only; decimal points instead of `not_whole`; note `split_group`. Tests: every kind of group, mixed orders, a dependency on a group worth nothing, numbering with single tests between subtasks (FR-001 to FR-004, R1)
- [ ] T007 [US1] Rows for single tests in `saveImportedTests` of `claoj/api/v2/admin/polygon_import.go`, and "partial" from the plan in `problem_draft.go`. Tests: rows, `init.yml`, scores of a partly right solution through the bridge's `finishGrading` (FR-001 to FR-003)
- [ ] T008 [US1] `single_tests` and `subtasks` in the preview of `claoj/api/v2/admin/polygon_endpoints.go`, shown in one line and one table in `claoj-web/src/components/admin/problem-steps/PolygonImport.tsx`, types in `claoj-web/src/lib/adminApi.ts`, texts (FR-002, FR-015)

**Checkpoint**: the reported fault is gone; `spiderman` gives 50 single tests (SC-001).

## Phase 4: User Story 2 - The verdict is the one Polygon gives (P1)

**Independent test**: quickstart 4.

- [ ] T009 [US2] Checker beside the interactor in `packageGrading` and `savePrograms` of `polygon_import.go`; `checker_not_run` and the end of `interactor_and_checker` in `claoj/polygon/read.go` and `message.go`; two programs with one file name are refused (FR-009, FR-019, R5)
- [ ] T010 [P] [US2] Headers a program needs in `claoj/polygon/headers.go`. Tests: header of a header, a circle of headers, comments, `testlib.h`, standard headers in quotes, missing, in a folder, two with one name, `.cpp`, limits of 20 files and 1 MiB, a missing one under a condition (`header_maybe_missing`), an include guard that is no condition (FR-010, FR-012, R6)
- [ ] T011 [US2] `headers` in the saved arguments: `Grading.keys` of `claoj/problemdata/grading.go` writes `files` as a list and checks the names; the import stores the files; `dropGradingFiles` in `problem_data.go` removes headers with their program; organization administrators may keep them (`organizationArgs`). Tests: saving the same, other and broken arguments, replacing and removing the program (FR-010, FR-011, FR-021)
- [ ] T012 [US2] File names of the package as grader arguments in `polygon_import.go`; `fileIO` leaves out an empty name; `bad_io_name`, `io_with_interactor`; end of `file_io`. Tests: both, one, none, a name with a folder; the problem page shows them (FR-013, FR-019, R7)

**Checkpoint**: the four kinds of packages judged on the real judge, right and wrong (SC-003, SC-004).

## Phase 5: User Story 3 - Packages that can be used are not refused (P2)

**Independent test**: quickstart 5 and 6.

- [ ] T013 [US3] Packages without points: single tests of 1 point and `choose_scoring`, groups with equal points and `points_shared`, `checker_points`; a package with points and one test or one complete group stays as today; in `claoj/polygon/plan.go` (FR-006, FR-007, R8)
- [ ] T014 [P] [US3] The only testset whatever its name, and `testsets_unnamed`, in `claoj/polygon/read.go` (FR-008)
- [ ] T015 [US3] `partial`, `time_limit`, `memory_limit` in the import and `limits_ok` in the preview, in `polygon_endpoints.go` and `polygon_import.go`, checked by `CheckTimeLimit` and `CheckMemoryLimit` (FR-006, FR-014)
- [ ] T016 [US3] Scoring choice and limit fields in `PolygonImport.tsx`, with the value that is not allowed marked and creating held back; typed values stay after a failure; texts (FR-006, FR-014)

## Phase 6: User Story 4 - The setter sees what will be made (P2)

**Independent test**: quickstart 7.

- [ ] T017 [US4] Count and numbers of tests without the rows around subtasks in `TestsPart.tsx` and `ReorderTests.tsx` (FR-016)
- [ ] T018 [US4] Storing and removing a picture in `claoj/media/`, used by `claoj/api/v2/admin_markdown_image.go` without a change for its callers (FR-017, R9)
- [ ] T019 [US4] Pictures in `claoj/polygon/markdown.go` through a function of the caller; the import stores them under who imports and takes them back when creating fails; the preview only checks; `pictures_left_out`. Tests: endings, missing, `.eps`, over 2 MB, more than 50, a name that leaves the folder, creating that fails afterwards (FR-017, FR-020, FR-021, R9)
- [ ] T020 [US4] Notes on the statement from the server, one wording in `claoj-web/src/lib/packageNotes.ts`, names of the present parts in every note, in Vietnamese and English (FR-019)

## Phase 7: User Story 5 - A reviewer knows what to look at (P3)

**Independent test**: quickstart 8.

- [ ] T021 [US5] `FromPackage` gives its notes; `package_note` with `message` in `claoj/suggestion/` and `claoj/api/v2/suggestion_review.go`, no note on a statement that the suggestion has itself, shown by `claoj-web/src/app/[locale]/admin/suggestions/[id]/page.tsx` with `packageNotes.ts` (FR-018, R10)

## Phase 8: Polish

- [ ] T022 [P] `docs/openapi/openapi.yaml`; `docs/database.md`; `docs/deployment.md`: the column changes by itself, how to find decimals before going back, and the guard against such statements, which no longer exists, goes; `docs/follow-ups.md`: claoj-mcp's copy of the contract, and the other remarks left open
- [ ] T023 Full checks: `go vet`, all Go tests, `npx tsc`, Jest, `i18n:check`, `ui:check` not above 13, eslint
- [ ] T024 Quickstart on the local stack with the real judge as administrator and setter, at 375 and 1440 px; at least ten packages for SC-002; test list, points and judge files of the existing problems compared before and after (FR-020, FR-022, SC-001 to SC-007); `testlib.h` in the judge image that production uses; test data removed afterwards
- [ ] T025 Both reviewers, fixes, pull request with screenshots

## Order

Phase 2 comes first; US1 needs it. US2 and US3 stand on US1 only where they touch the same files, so they run one after another. US5 needs T020. T005, T010, T014 and T022 can run beside others.

**First usable result**: phases 1 to 3.
