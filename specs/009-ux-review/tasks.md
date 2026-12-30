# Tasks: Easier for Learners, Teachers and Older Administrators

**Tests**: required by constitution V; each story has them.

## Phase 1: Story 1 - Organizations (P1)

- [X] T001 [US1] `claoj/api/v2/organization.go`: empty list instead of `null`, administrators may change `is_open` and `is_unlisted`, notification of a request to join; `overview.go`: group `join_request`; with tests and `docs/openapi/openapi.yaml`
- [X] T002 [US1] `organization/[id]/manage/page.tsx`: empty lists, reason and named buttons, copyable address, locked fields, errors; with tests
- [X] T003 [US1] Way to one's organizations in `organizations/page.tsx` and `components/navbar/UserMenu.tsx`; `OrganizationPageContent.tsx`: managing first, notice about creating content, words for the state; with tests

## Phase 2: Story 2 - First visit (P1)

- [X] T004 [P] [US2] First lesson in `components/lessons/LearnCard.tsx`, link in `components/layout/Footer.tsx`; with tests
- [X] T005 [P] [US2] Sign-in errors in `login/page.tsx`; with tests
- [X] T006 [US2] One name for support, question mark in `Navbar.tsx` and `MobileMenu.tsx`; names of tests and points on the submission page; loading text of `CodeEditor.tsx`; plain descriptions in `organizations/page.tsx`

## Phase 3: Story 3 - Practising (P1)

- [X] T007 [US3] Filters in the address and message for no result in `ProblemsPageContent.tsx` and `lib/problemFilters.ts`; with tests
- [X] T008 [US3] `lib/problemTrail.ts`, written by the problem list and the exam page, read by `SubmissionPageContent.tsx`; comparing folded; with tests
- [X] T009 [US3] Progress of the attempt in `ExamPageContent.tsx`, name of the button in `AttemptBar.tsx`, contest list on a phone; with tests

## Phase 4: Story 4 - Administration (P2)

- [X] T010 [US4] New problem: languages, group names, on to its tests, undated first in `problem_service.go`; with tests
- [X] T011 [US4] Contest form: order, folded parts, name of the button; after creating, to the contest; with tests
- [X] T012 [US4] `HiddenNotice` on the contest and problem page, fields in the API; with tests
- [X] T013 [US4] `components/ui/RowMenu.tsx` in the lists of users and problems; with tests
- [X] T014 [US4] Order of the help request page, dashboard without the second list

## Phase 5: Story 5 and finish

- [X] T015 [US5] Link to own suggestions in `UserMenu.tsx`; with tests
- [X] T016 All checks, browser at 375 and 1280 px, light and dark; findings fixed; `docs/follow-ups.md`

## Phase 6: Story 6 - What an organization may create (P1)

- [X] T017 [US6] `claoj/models/organization_right.go`, listed in `models/v2_owned.go`: `organization_id` primary key, `granted_by` nullable, `granted_at`
- [X] T018 [US6] `claoj/auth/organization_right.go`: editing contests (FR-018) and problems (FR-021) of an administered organization, in `access.go`, `admin_guards.go`; with tests
- [X] T019 [US6] `organization_create.go`, `admin_contest.go`, `admin_problem.go`: creating without a permission, allowed problems, never rated, limits; with tests, also on MariaDB
- [X] T020 [US6] `claoj/suggestion/`, `suggestion.go`, `suggestion_review.go`, `notice.go`: `problems` in the request, creating at once, kind `org_problems`; with tests
- [X] T021 [US6] `viewer_rights` in `organization.go`, `can_create_problems` in `admin_judge_organization.go`; `docs/openapi/openapi.yaml`
- [X] T022 [US6] Request form, page of a request, review page and lists in `claoj-web/src/components/suggestions/` and `admin/suggestions/`; with tests
- [X] T023 [US6] Organization page, its management, overview, forms for a contest and a problem, `AdminShell.tsx`; with tests
- [X] T024 [US6] All checks, exploratory test of organizations in the browser, `docs/follow-ups.md`

## Phase 7: Story 7 - Navigation tabs (P2)

- [X] T025 [US7] `claoj/models/navigation_label.go`, `claoj/service/navigation/`, `admin_navigation_bar.go`, `navigation.go`: order of all tabs, names by language; with tests; `docs/openapi/openapi.yaml`
- [X] T026 [US7] `claoj-web/src/components/ui/SortableList.tsx`, also used by the problems of a contest; `admin/navigation-bars/page.tsx`; with tests
- [X] T027 [US7] `claoj-web/src/lib/navLabels.ts` and the header show the name of the language; with tests

**Order**: stories do not depend on each other; T003 and T015 touch the same menu.

## Phase 8: Convergence

- [X] T028 CRITICAL Describe `organization_right` and `navigation_label` in `docs/database.md` per Constitution I (missing)
- [X] T029 Bring storage, constitution check and structure in `plan.md` in line with stories 6 and 7 per plan: Storage (contradicts)
- [X] T030 Names of an organization's contests and problems start with its prefix, in `organization_create.go`, `admin_contest.go`, `admin_problem.go`; with tests per FR-026 (missing)
- [X] T031 Checkers and graders of an organization's problems, except what runs without a sandbox, in `problem_data.go` and `ConfigTab.tsx`; with tests per FR-021 (missing)
- [X] T032 Contribution points for a suggested exam, in `claoj/contribution/`, `admin_exam.go`, the values page and the profile; with tests, also on MariaDB per FR-027 (missing)
