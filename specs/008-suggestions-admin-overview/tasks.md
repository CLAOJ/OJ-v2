# Tasks: Suggestions and Admin Overview

**Input**: Design documents from `specs/008-suggestions-admin-overview/`

**Tests**: required by constitution V; each story has them.

## Phase 1: Foundation

- [X] T001 Models `Suggestion`, `SuggestionFile`, `SuggestionEvent`, `SuggestionDraft`, `AdminNotice` in `claoj/models/suggestion.go`, registered in `claoj/models/v2_owned.go`, described in `docs/database.md`; permission `judge.manage_suggestions` seeded from `claoj/main.go` and `claoj/cmd/dev-seed/seed.go`
- [X] T002 `claoj/auth/suggestion.go`: eligibility (rated contest and current rating ≥ 1400, or today's permission; ≥ 1600 or proof for organizations), reviewer of a kind, editor of a draft; holders of a permission in `claoj/auth/perms.go`; with tests
- [X] T003 `claoj/suggestion/`: content of each kind with its checks, limits (5/20/100 waiting, 30 in 24 hours, 1 GB, spam), with tests
- [X] T004 `claoj/suggestion/files.go`: accept a joined upload (kind by content, sizes 20/256/5/1 MB, same file twice), report on archives; clean-up after 1 day (unused), 30 days (proof) and 90 days (declined, withdrawn), with tests

## Phase 2: User Story 1 - Suggest a problem in a few minutes (P1)

- [X] T005 [US1] Routes of suggesters in `claoj/api/v2/suggestion.go`, `suggestion_review.go` and `claoj/api/router.go`: eligibility, files, create, list, detail, change, withdraw; `GET /problems/suggest` lists only own rows; with tests
- [X] T006 [US1] `claoj-web/src/lib/suggestions.ts`, and `claoj-web/src/components/suggestions/`: file field with progress and link, contacts, problem parts, guide with template and example archive
- [X] T007 [US1] `/suggest` with own suggestions and typed text kept, `/suggest/[id]`, redirect of `/problems/suggest`, in `claoj-web/src/app/[locale]/`, with tests

## Phase 3: User Story 2 - Review a suggestion and turn it into a problem (P1)

- [X] T008 [US2] Take the create-or-undo steps out of `claoj/api/v2/admin/polygon_import.go` into `problem_draft.go`; its tests stay green
- [X] T009 [US2] Queue, decisions and accepting a problem in `claoj/api/v2/suggestion_review.go`: once, whole or not at all, hidden editorial with solution and code, notes, notifications to reviewers and suggester, hidden problems suggested the old way listed in the same queue, with tests
- [X] T010 [US2] Rights on a draft in `claoj/auth/access.go`, `claoj/api/v2/admin_problem.go` and `claoj/api/v2/admin/problem_data.go`: no publishing, renaming, people, checker or grader; ended by publishing in `claoj/service/problem/problem_service.go`, with tests
- [X] T011 [US2] Queue and review page in `claoj-web/src/app/[locale]/admin/suggestions/`, access and menu in `AdminShell.tsx`, with tests

## Phase 4: User Story 3 - See everything that waits, in one place (P1)

- [X] T012 [US3] `GET /admin/overview` in `claoj/api/v2/overview.go`: what waits by permission, clarifications of rated contests that are not private to an organization, contests without a plagiarism check, trends, failed notices, with tests
- [X] T013 [US3] Dashboard in `claoj-web/src/app/[locale]/admin/page.tsx` and `components/overview/`: what waits, trends, shortcuts by permission; the rest below, with tests

## Phase 5: User Story 4 and 5 - Whole exams, one page (P2)

- [X] T014 [US4] Groups of tests in one archive in `claoj/suggestion/archive.go` (Themis, folders, one wrapper), with tests
- [X] T015 [US4] Accept an exam: pages of the paper with pdfcpu in `claoj/suggestion/pages.go`, all problems or none, draft exam and category, in `claoj/api/v2/suggestion_review.go`; exam routes for its suggester in `claoj/api/v2/admin_exam.go`, with tests
- [X] T016 [US4] Exam form and its review in `claoj-web/src/components/suggestions/ExamParts.tsx` and `admin/suggestions/`, with tests
- [X] T017 [US5] Switch between the forms by address, both texts kept, in `claoj-web/src/app/[locale]/suggest/`, with tests

## Phase 6: User Story 6 - Request an organization (P2)

- [X] T018 [US6] Accept a request, proof only for its owner and reviewers and deleted after 30 days, limit of administered organizations, free address, in `claoj/api/v2/suggestion_review.go`, with tests
- [X] T019 [US6] `/suggest/organization` with logo picker and icons in `claoj-web/public/org-icons/`; review; "create" only in the admin area, `/organizations/create` leads on, with tests

## Phase 7: User Story 7 - Entry points (P2)

- [X] T020 [US7] `SuggestEntry` on the lists of problems, exams and organizations: dimmed with reason on hover, focus and tap, in `claoj-web/src/components/common/SuggestEntry.tsx`, with tests

## Phase 8: User Story 8 - Notices outside the site (P2)

- [X] T021 [US8] Outbox and its loop in `claoj/notice/`, mail in `claoj/email/email.go`, Discord in `claoj/notify/discord.go`, setting in `claoj/config/config.go` and `docs/deployment.md`, with tests of combining, two replicas and failures
- [X] T022 [US8] Add notices for tickets (mail only) in `claoj/api/v2/ticket.go`, cheating reports in `claoj/burst/score.go`, suggestions and requests, with tests

## Phase 9: User Story 9 - Overview for organization admins (P3)

- [X] T023 [US9] `GET /organization/:id/overview` in `claoj/api/v2/overview.go` and its page in `claoj-web/src/app/[locale]/organization/[id]/overview/`, with tests

## Phase 10: Polish

- [X] T024 `docs/openapi/openapi.yaml`, `docs/local-testing.md`, sample data in `claoj/cmd/dev-seed/`
- [ ] T025 `scripts/dev.sh test`, then the quickstart in a browser

## Dependencies

- Phase 1 comes first. US2 needs US1; US4 needs US2; US6 needs T003 to T005; US7 needs T005. US3, US8 and US9 need only Phase 1, but show more once the others exist.
- In parallel: T006 with T008; T012 with T009; T014 with T011; T021 with anything after T001.
- Smallest useful release: Phases 1 to 4.
