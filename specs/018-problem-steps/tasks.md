# Tasks: Making a Problem Step by Step

**Input**: [spec.md](spec.md), [plan.md](plan.md), [research.md](research.md), [data-model.md](data-model.md), [contracts/api.md](contracts/api.md), [screens.md](screens.md), [quickstart.md](quickstart.md)

**Tests**: asked for by Constitution V; each task includes its tests. Each phase is committed once its tests pass.

## Phase 1: Setup

- [X] T001 Branch `acsfid/problem-steps` from `acsfid/problem-form-guidance`, with `.specify/feature.json` on this feature

## Phase 2: Foundational

- [X] T002 `HasTests` kept in memory and the fingerprint of a folder in `claoj/problemdata/state.go` (R2, R3)
- [X] T003 `Missing` and `NotReadyError` in `claoj/service/problem/ready.go` (FR-001)

## Phase 3: User Story 1 - Nothing unsolvable is published or submitted to (P1)

- [X] T004 [US1] Publishing check in `CreateProblem` and `UpdateProblem` of `claoj/service/problem/problem_service.go`, refusal `not_ready` in `claoj/api/v2/problem_refusal.go`, `admin_problem.go` and `organization_create.go`; restoring an organization stays unchecked (FR-002, FR-003, FR-005)
- [X] T005 [US1] `locked` and `language_limits` in `claoj/api/v2/problem.go`, `missing` and `can_publish` in `claoj/api/v2/admin_problem.go`, `claoj/api/v2/submit.go` on the same rule (FR-001, FR-004)
- [X] T006 [US1] Inactive submit button with the reason and the link for editors, and own limits from the problem, in `claoj-web/src/app/[locale]/problem/[code]/ProblemPageContent.tsx` and `claoj-web/src/components/problems/LanguageLimitNote.tsx` (FR-004)

## Phase 4: User Stories 2, 3 and 4 - The frame (P1)

- [X] T007 [US4] Own limits in `PATCH` and the detail in `claoj/service/problem/problem_service.go` and `claoj/api/v2/admin_problem.go`; remove `claoj/api/v2/language_limit.go` except the public list, its routes and its entry in `claoj/auth/admin_pages.go` (FR-029, FR-030)
- [x] T008 [P] [US3] Parts, their states, the next thing to do and the guidance for points in `claoj-web/src/lib/problemSteps.ts` (FR-007, FR-014)
- [x] T009 [US3] Bar of parts and strip in `claoj-web/src/components/admin/problem-steps/` (FR-007, FR-018)
- [x] T010 [US4] `ProblemForm.tsx` and `problem-form/*`: sections per part, one save bar with Ctrl+S, leave guard, errors that open their part, folded fields that say what is set, short explanations (FR-006, FR-010, FR-011, FR-012)
- [x] T011 [US4] Table of languages with own limits in `claoj-web/src/components/admin/problem-form/LanguageSection.tsx`, sent as changed rows by `claoj-web/src/lib/adminForms.ts` (FR-029, FR-030)
- [x] T012 [US3] Points with guidance, starting at 2 in the form, for organizations, in suggestions and in the import (FR-014)
- [x] T013 [US4] Test data as a part: `claoj-web/src/components/admin/problem-steps/TestsPart.tsx` from `[code]/data/page.tsx`; PDF upload in the Statement part (FR-006)
- [x] T014 [US4] The frame in `claoj-web/src/app/[locale]/admin/problems/[code]/edit/page.tsx`; old addresses in `data`, `import` and `language-limits` lead there; menu entry and dashboard link go (FR-008, FR-009, FR-013)
- [x] T015 [US2] Start with the choice in `claoj-web/src/app/[locale]/admin/problems/create/page.tsx`, import as `claoj-web/src/components/admin/problem-steps/PolygonImport.tsx`, and the page for organizations (FR-008, FR-009, FR-010)

## Phase 5: User Story 5 - A sample code that proves the problem (P1)

- [X] T016 [US5] Tables in `claoj/models/problem_solution.go`, `V2OwnedModels`, `docs/database.md` (FR-015)
- [X] T017 [US5] Codes, state, result and fingerprint in `claoj/service/solution/` (FR-015, FR-016, FR-020)
- [X] T018 [US5] Runs in `claoj/jobs/judge_run.go`, `judge_routing.go`, `judge_lost.go` and `claoj/bridge/run.go` (FR-016, FR-017)
- [X] T019 [US5] Routes in `claoj/api/v2/admin/problem_solution.go`, `sample` in the details, copying and deleting with the problem (FR-015, FR-018, FR-019)
- [X] T020 [US5] `claoj-web/src/components/admin/problem-steps/SamplePart.tsx` and the warning on the problem page (FR-016, FR-018)
- [X] T021 [US5] Main solution of a package in `claoj/polygon/read.go` and `claoj/api/v2/admin/polygon_import.go`, notes kept for the frame (FR-021)

## Phase 6: User Story 6 - Check codes and the check (P2)

- [X] T022 [US6] `POST check` in `claoj/api/v2/admin/problem_check.go` (FR-022)
- [X] T023 [US6] `POST data/examples` in `claoj/api/v2/admin/problem_check.go` (FR-023)
- [X] T024 [US6] Check codes and the table of runs in `SamplePart.tsx`; cards on a phone (FR-015, FR-016)

## Phase 7: User Story 7 - Publishing in one place (P2)

- [X] T025 [US7] `claoj-web/src/components/admin/problem-steps/PublishPart.tsx`: findings with their places, who sees it, publish and hide, who decides (FR-024, FR-025)

## Phase 8: User Story 8 - Finding and keeping old problems in order (P3)

- [X] T026 [US8] `missing` and filters in `claoj/service/problem/problem_service.go`, `claoj/api/v2/admin_problem.go` and `claoj-web/src/app/[locale]/admin/problems/page.tsx` (FR-026, FR-029)
- [X] T027 [US8] Warnings before the last test or language of a public problem goes; locked problems on the edit page of a contest (FR-026)

## Phase 9: Polish

- [X] T028 `docs/openapi/openapi.yaml`, both languages, `scripts/dev.sh test` (FR-027, FR-028)
- [X] T029 [quickstart.md](quickstart.md) with the real judge, MariaDB and a browser; measure the problem page and the list (SC-001 to SC-008)
- [X] T030 Exploratory testing as several kinds of setters and administrators; fix what it finds (SC-002, SC-004, SC-005)

## Dependencies

T002 → T003 → T004, T005 → T006. T007 → T011. T008 → T009, T010 → T013, T014 → T015. T016 → T017 → T018, T019 → T020, T021, T022 → T024, T025. T026 after T017. T005 before T009.

Parallel: T006 and T007; T008 and T016; T021 and T022.

## Strategy

Phase 3 is useful alone. Phase 4 changes how everything looks and brings no new rule. Phases 5 to 8 each add one thing to the frame.
