# Tasks: Problem Forms That Explain Themselves

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [quickstart.md](quickstart.md)

**Tests**: asked for by FR-018; each task includes its tests.

## Phase 1: Setup

- [X] T001 Branch `acsfid/problem-form-guidance` from `acsfid/exact-problem-data`, with `.specify/feature.json` on this feature

## Phase 2: Foundational

- [X] T002 One error per limit in `claoj/service/problem/limits.go`, and refusals with `code` and `field` after data-model.md in `claoj/api/v2/problem_refusal.go`, used by `admin_problem.go`, `organization_create.go` and `problem_suggest.go` (FR-003)

## Phase 3: User Story 1 - Errors that can be found and fixed (P1)

- [X] T003 [US1] Refuse names over 100 characters in `claoj/service/problem/problem_service.go` (FR-004)
- [X] T004 [P] [US1] List of errors with entries that lead to their fields in `claoj-web/src/components/admin/FormErrorList.tsx` (FR-001, FR-002)
- [X] T005 [US1] Messages at the fields, tied for screen readers, and refusals of the server shown the same way, in `claoj-web/src/components/admin/ProblemForm.tsx`, `problem-form/*.tsx` and the three pages that use the form (FR-001, FR-002, FR-003)

## Phase 4: User Story 2 - A code that works (P1)

- [X] T006 [US2] The code rule for new problems of staff and suggestions, and its shape in `CreateProblem`, in `claoj/service/problem/problem_service.go`, `claoj/api/v2/admin_problem.go`, `problem_suggest.go`, and for copies in `admin.go` with `claoj-web/src/components/admin/CloneProblemModal.tsx` (FR-005)
- [X] T007 [US2] The same rule for imports in `claoj/api/v2/admin/problem_draft.go`, with its messages (FR-005)
- [X] T008 [US2] Suggestion in `claoj-web/src/lib/problemCode.ts` and the code field, with the prefix of an organization; the field checks the shape (FR-006)

## Phase 5: User Story 3 - Solvers see the limit that applies to them (P1)

- [X] T009 [US3] `claoj-web/src/components/problems/LanguageLimitNote.tsx`, used wherever a problem's language is chosen, also in contests and exams (FR-007, FR-008, FR-009)

## Phase 6: User Story 4 - Test data without surprises (P2)

- [X] T010 [US4] Empty input or output for new tests, and emptying files, in `claoj/api/v2/admin/problem_data.go` and `problem_data_testcase.go` (FR-011, FR-012)
- [X] T011 [US4] Order with needed subtasks, `dependency_order` and `tests_changed` in `claoj/api/v2/admin/problem_data_testcase.go` (FR-014)
- [X] T012 [P] [US4] Dropping files in `claoj-web/src/components/admin/problem-data/DropZone.tsx` (FR-010)
- [X] T013 [P] [US4] Moving blocks and tests in `claoj-web/src/lib/testOrder.ts` and `claoj-web/src/components/admin/problem-data/ReorderTests.tsx` (FR-013)
- [X] T014 [US4] Both on the test data page, with the empty test allowed and the refusals explained (FR-010, FR-011, FR-013, FR-014)

## Phase 7: User Story 5 - A problem whose statement is a PDF (P2)

- [X] T015 [US5] `pdf_later`, and no public problem without text and PDF, in `claoj/api/v2/admin_problem.go` (also used for organizations) and `problem_suggest.go`; drafts of imports and suggestions stay possible (FR-016)
- [X] T016 [US5] The choice in the form, and `?tab=pdf` on the test data page (FR-015)

## Phase 8: Polish

- [X] T017 Texts in `claoj-web/src/i18n/vi.json` and `en.json`; `docs/openapi/openapi.yaml` (FR-017)
- [X] T018 `scripts/dev.sh test`, `go vet`, type check, lint, `i18n:check`, `ui:check` (FR-018)
- [X] T019 [quickstart.md](quickstart.md) with MariaDB, a real judge and a browser at 1440 and 375 px; test data removed afterwards (FR-017, FR-018)

## Dependencies

- T002 before T003, T005, T006 and T015. T004 before T005 before T008 and T016 (same form). T010 before T011; T012 and T013 before T014.
- US3 and US4 depend on nothing else. T004, T009, T012 and T013 can be done together.

## Implementation Strategy

US1 to US3 are useful without US4 and US5; all are planned for one release.

## Phase 9: Convergence

- [X] T020 Test in `claoj/api/v2/admin_language_limit_test.go` that own limits of a hidden problem are not told to people who may not see it per FR-009, FR-018 (partial)
- [X] T021 Offer "Đề bài là file PDF" only to people who may upload it afterwards, in `claoj-web/src/components/admin/ProblemForm.tsx` and the problem page of organizations per FR-015 (partial)

## Phase 10: Review

- [X] T022 The code rule in the two other forms that fill in a code, `claoj-web/src/components/suggestions/AcceptForm.tsx` and the import page, and no test into or out of a subtask by reordering, in `claoj/api/v2/admin/problem_data_testcase.go` (FR-005, FR-014, FR-017)
