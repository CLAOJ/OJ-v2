# Tasks: Select Boxes, Checker Settings, Judging Again, and PDF Statements

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: asked for by Constitution V; each task includes its tests, and a fix has one that fails without it. Each phase is committed once its tests pass. Every text is added in Vietnamese and English.

## Phase 1: Setup

- [X] T001 Commit `specs/020-select-and-checker/` and `specs/polygon-import-input.md`, not `specs/organization-access-settings-input.md`

## Phase 2: User Story 2 - One good-looking select box everywhere (P1)

First, because the other parts use it. **Independent test**: quickstart 5.

- [X] T002 [US2] `claoj-web/src/components/ui/Select.tsx` and its block in `claoj-web/src/app/[locale]/globals.css`: box and list from the theme tokens, groups, ✓, highlight, states disabled and in error, 44 px on phones, 150 ms and none with less motion, list no wider than the screen; small size for tables and the editor; `loading` and `empty`, which say so and keep the box shut; a stored value that is not offered shows as "(không còn hỗ trợ)". Without support: the list of the system in the colours of the mode (FR-009 to FR-014, R1, R2)
- [X] T003 [US2] The 41 raw `<select>` outside `Select.tsx` in `claoj-web/src/` use `Select`, with the same values, first choice, label and effect; `TagSelect`, `EditorThemeSelect` and `PartBar` too; classes that only drew the old box go (FR-015)
- [X] T004 [US2] `claoj-web/src/__tests__/selects.test.ts` fails on `<select` outside `ui/Select.tsx` (FR-016, SC-003, R3)
- [X] T005 [US2] All pages with a box looked at in light and dark, at 375 and 1440 px, in Chromium, WebKit and Firefox; one of each shape by keyboard only, in a dialog and in a scrolling table; names and contrast checked; opening of `/problems` before and after (FR-010, FR-013, SC-004 to SC-006)

**Checkpoint**: the whole site has one box. Could be released alone.

## Phase 3: User Story 1 and 3 - The checker without typing code, and no old setting lost (P1, P2)

**Independent test**: quickstart 1 to 4.

- [X] T006 [US1] Languages with their file endings and kinds in `claoj/problemdata/grading.go`; `grading_options` in `claoj/api/v2/admin/problem_data.go`, without Python for an organization; a changed option is checked, `bad_option` (FR-002, FR-003, FR-007, R5, R6)
- [X] T007 [P] [US3] `claoj-web/src/lib/graderArgs.ts`: JSON to fields and rest and back, untouched text byte for byte, options per type. Tests with every setting found in the local data and in `grading_test.go` (FR-004 to FR-006, SC-002, R4, R6)
- [X] T008 [US1] `CheckerFields.tsx` in `claoj-web/src/components/admin/problem-data/`, used by `ConfigTab.tsx` for checker and interactor: types in three groups with name, technical name and a sentence; language, kind and file together; language follows the file and says so; `.py`; a field per option (FR-001 to FR-003, SC-001)
- [X] T009 [US3] "Nâng cao" in `CheckerFields.tsx`: folded, in step both ways, unknown options announced, invalid text marked and saving off (FR-004, FR-005)
- [X] T010 [US1] Save only with a change, and a question before leaving with one, in `ConfigTab.tsx`; removing a file keeps working; a program from a package stays as it is (FR-006, FR-008)
- [X] T011 [US1] Every kind and language once on the real judge, `.py` interactor with PY3 included; what does not work leaves the list in T006 (FR-002)

## Phase 4: User Story 4 - Judging the sample code again (P1)

**Independent test**: quickstart 6 to 8.

- [X] T012 [US4] `claoj/problemdata/state.go`: fingerprint by the content of zips and programs, kept in memory by path, time and size; the old one stays for comparing. In `claoj/service/solution/solution.go` new fingerprints with `2:` in 64 characters, old ones compared in the old way. Tests: a change undone counts again, an old result stays valid, a program of the same size and another content does not (FR-017, R7)
- [X] T013 [US4] A sync error makes a result outdated, in `solution.go`; running hands the tests over first, or 409 `tests_not_synced`, in `claoj/api/v2/admin/problem_solution.go` (FR-017, SC-008, R7)
- [X] T014 [US4] `failed_checks` in `claoj/api/v2/admin_problem.go` from `solution.go`, without reading the sources (FR-021, R8)
- [X] T015 [US4] Every change of the tests and of the checker or interactor refreshes the state of the problem at once: `ConfigTab.tsx`, `TestsPart.tsx`, `Remarks.tsx` (FR-018)
- [X] T016 [US4] `RejudgeButton.tsx` in `claoj-web/src/components/admin/problem-steps/`, used by `NextStep` in `PartBar.tsx` and by `Remarks.tsx`: starts all codes, follows the run, says when it cannot start; the words name tests, limits or code; not offered without tests or without a sample code (FR-018 to FR-020, SC-007)
- [X] T017 [US4] The warning about check codes in `NextStep`, and publishing asks with it in `PublishPart.tsx` (FR-020, FR-021)
- [X] T018 [US4] Every kind of change of the tests on the local stack, with the state in bar, strip, publish check and list of problems after each; the list with 1000 problems measured before and after, cold and warm (FR-017, SC-008)

## Phase 5: User Story 5 - The statement as a PDF in one go (P1)

**Independent test**: quickstart 9 to 13.

- [X] T019 [US5] `storePDF` in `claoj/api/v2/admin/problem_data_pdf.go`: a name of its own for every file, also on disk; a failed update leaves row and old file; size and content checked in both ways in; files of imports stay as they are. Tests: a failed update, 21 MB, a picture called `.pdf` (FR-024, FR-026, R10, R12)
- [X] T020 [US5] `claoj/jobs/old_pdf.go`: deletes a replaced file after 10 minutes unless a problem uses it; called from `problem_data_pdf.go` and `claoj/api/v2/upload.go`. Delete clears the row first (FR-024, SC-010, R10)
- [X] T021 [US5] `pdf_url: ""` in `claoj/api/v2/admin_problem.go` and `claoj/service/problem/problem_service.go`: for organizations and suggesters too, refused without text, the file goes after the row. Tests: each kind of person, another value from them is ignored (FR-025, FR-027, R11)
- [X] T022 [US5] `claoj/api/v2/problem.go` gives out PDFs of 20 MB from disk, streamed (FR-026, R12)
- [X] T023 [P] [US5] `PdfStatementViewer.tsx` shows a chosen file; a password or a broken file gives a sentence instead (FR-022, R13)
- [X] T024 [US5] `PdfField.tsx` and the choice of the kind in `StatementFields.tsx`: drop or choose, checks at once, name, size, pages, "Thay file", "Bỏ file"; text folded below with a note when there is some; address under "Nâng cao" for site staff; the note when a PDF will go; only "Soạn trên web" for who cannot edit. `PdfTab.tsx` and the box to tick go (FR-022, FR-026 to FR-028)
- [X] T025 [US5] The file in `ProblemForm.tsx`: part of unsaved, undo, leaving, Ctrl+S and the list of errors; file first, then fields; what failed stays unsaved and is named. Tests: each half failing, a new code with a new file, changing the kind back and forth (FR-024, FR-025)
- [X] T026 [US5] `claoj-web/src/components/admin/problem-steps/useCreateProblem.ts` for the pages of the administrator and of an organization: create, send, next part; after a failure "Gửi lại" and "Mở bài", never a second problem, a question before leaving (FR-023, SC-009)

## Phase 6: Polish

- [ ] T027 [P] `docs/openapi/openapi.yaml` from [contracts/api.md](contracts/api.md); `docs/database.md` on the fingerprint; `docs/follow-ups.md`: claoj-mcp's copy, the old way of comparing, an iPhone not tried
- [ ] T028 Full checks: `go vet`, all Go tests, `npx tsc`, Jest, `i18n:check`, `ui:check` not above 13, eslint on changed files
- [ ] T029 Quickstart on the local stack with the real judge, every kind of person, at 375 and 1440 px; `init.yml` of all problems compared before and after; test data removed afterwards (SC-001 to SC-010)
- [ ] T030 Both reviewers, fixes, pull request with screenshots

## Order

Phase 2 comes first. Phases 3, 4 and 5 need it only for its box; 4 and 5 do not need each other. T010 and T015 touch `ConfigTab.tsx`, so phase 3 comes before 4. Within phase 5 the server comes before the page. T007 and T023 can run beside others.

**First usable result**: phase 2. **Repairs of faults that exist today**: T012, T013, T015, T019, T020.
