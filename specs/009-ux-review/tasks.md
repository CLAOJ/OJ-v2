# Tasks: Easier for Learners, Teachers and Older Administrators

**Tests**: required by constitution V; each story has them.

## Phase 1: Story 1 - Organizations (P1)

- [ ] T001 [US1] `claoj/api/v2/organization.go`: empty list instead of `null`, administrators may change `is_open` and `is_unlisted`, notification of a request to join; `overview.go`: group `join_request`; with tests and `docs/openapi/openapi.yaml`
- [ ] T002 [US1] `organization/[id]/manage/page.tsx`: empty lists, reason and named buttons, copyable address, locked fields, errors; with tests
- [ ] T003 [US1] Way to one's organizations in `organizations/page.tsx` and `components/navbar/UserMenu.tsx`; `OrganizationPageContent.tsx`: managing first, notice about creating content, words for the state; with tests

## Phase 2: Story 2 - First visit (P1)

- [ ] T004 [P] [US2] First lesson in `components/lessons/LearnCard.tsx`, link in `components/layout/Footer.tsx`; with tests
- [ ] T005 [P] [US2] Sign-in errors in `login/page.tsx`; with tests
- [ ] T006 [US2] One name for support, question mark in `Navbar.tsx` and `MobileMenu.tsx`; names of tests and points on the submission page; loading text of `CodeEditor.tsx`; plain descriptions in `organizations/page.tsx`

## Phase 3: Story 3 - Practising (P1)

- [ ] T007 [US3] Filters in the address and message for no result in `ProblemsPageContent.tsx` and `lib/problemFilters.ts`; with tests
- [ ] T008 [US3] `lib/problemTrail.ts`, written by the problem list and the exam page, read by `SubmissionPageContent.tsx`; comparing folded; with tests
- [ ] T009 [US3] Progress of the attempt in `ExamPageContent.tsx`, name of the button in `AttemptBar.tsx`, contest list on a phone; with tests

## Phase 4: Story 4 - Administration (P2)

- [ ] T010 [US4] New problem: languages, group names, on to its tests, undated first in `problem_service.go`; with tests
- [ ] T011 [US4] Contest form: order, folded parts, name of the button; after creating, to the contest; with tests
- [ ] T012 [US4] `HiddenNotice` on the contest and problem page, fields in the API; with tests
- [ ] T013 [US4] `components/ui/RowMenu.tsx` in the lists of users and problems; with tests
- [ ] T014 [US4] Order of the help request page, dashboard without the second list

## Phase 5: Story 5 and finish

- [ ] T015 [US5] Link to own suggestions in `UserMenu.tsx`; with tests
- [ ] T016 All checks, browser at 375 and 1280 px, light and dark; findings fixed; `docs/follow-ups.md`

**Order**: stories do not depend on each other; T003 and T015 touch the same menu.
