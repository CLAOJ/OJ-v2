# Tasks: Organization Roles, Joining and Badges

**Tests**: required by constitution V and FR-035; each task has them. Every route added or changed goes into `docs/openapi/openapi.yaml` in the same task, every text into `claoj-web/src/i18n/en.json` and `vi.json`.

## Phase 1: Setup

- [X] T001 Tables of [data-model.md](data-model.md) in `claoj/models/organization_role.go`, listed in `claoj/models/v2_owned.go`, described in `docs/database.md`

## Phase 2: Foundation (blocks all stories)

- [X] T002 `OrganizationRole`, active administrators, setting a role, removing a member, scope for organizations that are not dissolved in `claoj/models/organization_role.go` (FR-011, FR-013, FR-014)
- [X] T003 Administrators as members, at start, safe to run twice: `claoj/models/organization_role.go`, `claoj/main.go`; also when staff set administrators in `claoj/service/organization/organization_service.go` and remove members in `claoj/service/user/user_service.go`, where the last administrator is refused (FR-011, FR-012)

## Phase 3: Story 1 - Asking to join (P1)

**Test**: ask, be rejected, ask again, be ignored; the sender sees "waiting", the badge is gone, a deputy accepts from the list.

- [X] T004 [US1] Withdraw, ignore, move back, `state=ignored`, `rejected_before`, notifications of decisions in `claoj/api/v2/organization.go`; the sender's answers do not differ (FR-001 to FR-006)
- [X] T005 [US1] Requests in `claoj-web/src/app/[locale]/organization/[id]/manage/page.tsx`: ignore, list of ignored; state and withdrawing in `OrganizationPageContent.tsx`

## Phase 4: Story 2 - Running and handing over (P1)

**Test**: the last administrator presses "leave", appoints a member and leaves; another dissolves; staff restore.

- [X] T006 [US2] `PUT /organization/:id/role`, leaving, removing, audit log in `claoj/api/v2/organization_people.go` and `organization.go` (FR-013 to FR-015, FR-019)
- [X] T007 [US2] Hide, restore, erase in `claoj/service/organization/dissolve.go`, loop in `claoj/service/organization/erase.go`, routes in `claoj/api/v2/organization_dissolve.go`; also on MariaDB (FR-016 to FR-019)
- [X] T008 [US2] Refuse to close the account of a last administrator in `claoj/api/v2/auth/account_delete.go` (FR-014)
- [X] T009 [US2] Roles in the member list, dialog for leaving, dissolving with the name, restoring in the admin area: `claoj-web/src/components/organization/`, `manage/page.tsx`, `admin/organizations/page.tsx`

## Phase 5: Story 3 - Deputies (P1)

**Test**: each row of FR-020 with four roles, by direct requests.

- [X] T010 [US3] Rights of deputies in `claoj/api/v2/organization_create.go`, `overview.go`, `claoj/auth/organization_right.go`, `admin_guards.go`, `claoj/api/v2/admin_contest.go`; table test `claoj/api/v2/organization_roles_test.go` (FR-020)
- [X] T011 [US3] Posting rights in `claoj/api/v2/organization_posting.go`, `blog.go`, `organization_create.go`; deleting a post (FR-020 to FR-022)
- [X] T012 [US3] Never rated, copies included, in `organization_create.go` and `claoj/service/contest/contest_service.go`; the form in `claoj-web/src/app/[locale]/organization/[id]/contest/new/page.tsx` (FR-039, FR-040)
- [X] T013 [US3] Posting settings and what a deputy sees in `manage/page.tsx`

## Phase 6: Story 4 - A new teacher (P1)

**Test**: a new account requests an organization with a proof; none exists until staff accept it.

- [X] T014 [US4] A proof always waits, in `claoj/api/v2/suggestion.go`; the form says which applies in `claoj-web/src/components/suggestions/OrganizationForm.tsx` (FR-037, FR-038)
- [X] T015 [US4] Next steps for a new organization in `manage/page.tsx`

## Phase 7: Story 9 - An outsider does damage (P1)

- [X] T016 [US9] Every management route as an outsider and a member, repeated requests, foreign invitations: `claoj/api/v2/organization_roles_test.go` (FR-020)

## Phase 8: Story 5 - Invitations (P2)

**Test**: one accepts, one declines, one expires.

- [X] T017 [US5] Routes in `claoj/api/v2/organization_people.go` (FR-007 to FR-010); a request and an invitation at once make a member
- [X] T018 [US5] Inviting in `claoj-web/src/components/organization/Invitations.tsx`, answering on the organization's page and in `claoj-web/src/app/[locale]/notifications/page.tsx`

## Phase 9: Story 6 - Badges (P2)

**Test**: badges of administrator, deputy, author, suggester, member and outsider match the lists.

- [X] T019 [US6] `GET /me/badges` in `claoj/api/v2/badges.go`, seen suggestions in `suggestion.go`, decisions on the right to every administrator in `suggestion_review.go` (FR-023 to FR-025); time of the request measured on the seeded data
- [X] T020 [US6] Administrators answer clarifications in `claoj/api/v2/contest/contest_clarification.go` and `claoj/auth/contest_visibility.go` (FR-026)
- [X] T021 [US6] Badges in `claoj-web/src/lib/badges.ts`, `components/navbar/`, `organizations/page.tsx`, `manage/page.tsx`

## Phase 10: Stories 7 and 8 - Finding and taking part (P2)

- [X] T022 [US7] `organizations` in `claoj/api/v2/me.go`; menu entries always there, all organizations with roles, empty states in `useOwnLinks.ts`, `organizations/page.tsx`, `components/suggestions/MySuggestions.tsx` (FR-027, FR-028)
- [X] T023 [US8] Overview inside `manage/page.tsx`, old address leads there; posts on `OrganizationPageContent.tsx` (FR-029, FR-030)
- [X] T024 [US8] Disabled button with explanation in `claoj-web/src/components/organization/LockedProblemButton.tsx` (FR-031)

## Phase 11: Stories 10 and 11 (P3)

- [X] T025 [P] [US10] `taker_count` and `sort=takers` in `claoj/api/v2/exam.go`, also on MariaDB; `claoj-web/src/app/[locale]/exams/` (FR-033, FR-034)
- [X] T026 [P] [US11] `decay_enabled` in `claoj/api/v2/rating.go`; `claoj-web/src/app/[locale]/ratings/RatingsPageContent.tsx` (FR-041)

## Phase 12: Finish

- [X] T027 `scripts/dev.sh test`, `npm run ui:check`, seed of a deputy and an invitation in `claoj/cmd/dev-seed/seed.go`
- [X] T028 Walk through the stories in a browser at 1280 and 375 px, findings in `review.md`, fixes; `docs/follow-ups.md` (FR-032, FR-035)
- [x] T029 Reviews, screenshots, pull request that goes through sections 1 to 6 (FR-036)

## Order

T001 to T003 first. Then stories in order; T019 needs T004 and T017, T021 needs T022. T025 and T026 depend on nothing. Commit after each phase.

**First useful part**: phases 1 to 5.
