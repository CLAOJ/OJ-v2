# Tasks: Waiting Invitations and a Page for One's Own Suggestions

**Input**: [spec.md](spec.md), [plan.md](plan.md), [contracts/api.md](contracts/api.md)

## Phase 1: Foundation

- [X] T001 `openInvitations` and the new numbers of the badges, answers split by kind, in claoj/api/v2/badges.go (FR-016, FR-017, FR-025)
- [X] T002 `GET /api/me/organizations/pending` in claoj/api/v2/organization_pending.go, route in claoj/api/router.go (FR-001 to FR-007, FR-022)
- [X] T003 Unseen answers about a right, changes first, `organizations=false` in claoj/api/v2/suggestion.go and suggestion_review.go (FR-006, FR-009, FR-011)
- [X] T004 Texts in claoj-web/src/i18n/vi.json and en.json, types in claoj-web/src/lib/badges.ts and organizations.ts (FR-019)

## Phase 2: User Story 1 - invitations (P1)

- [X] T005 [US1] Tests of who sees which invitation, order, counts, dissolved and expired, in claoj/api/v2/organization_pending_test.go
- [X] T006 [US1] claoj-web/src/components/organization/PendingOrganizations.tsx on claoj-web/src/app/[locale]/organizations/page.tsx; InvitationAnswer refreshes it; counts in claoj-web/src/components/navbar/useOwnLinks.ts

## Phase 3: User Story 2 - organization requests (P1)

- [X] T007 [US2] Tests of the states, unseen answers and counts in claoj/api/v2/organization_pending_test.go
- [X] T008 [US2] Open and earlier requests in PendingOrganizations.tsx; way back in claoj-web/src/app/[locale]/suggest/[id]/SuggestionPageContent.tsx (FR-015)

## Phase 4: User Story 4 - my suggestions (P1)

- [X] T009 [US4] claoj-web/src/app/[locale]/suggest/mine/, list in claoj-web/src/components/suggestions/MySuggestions.tsx; links in useOwnLinks.ts, admin/AdminShell.tsx, admin/problems/[code]/edit/page.tsx (FR-008 to FR-013)

## Phase 5: User Story 3 - requests to join (P2)

- [X] T010 [US3] Tests that an ignored request looks like a waiting one, in claoj/api/v2/organization_pending_test.go
- [X] T011 [US3] Requests to join with withdrawal in PendingOrganizations.tsx (FR-022)

## Phase 6: User Story 5 - the forms (P2)

- [X] T012 [US5] Forms without the list, links to the results, in claoj-web/src/app/[locale]/suggest/SuggestPageContent.tsx, suggest/organization/OrganizationRequestContent.tsx, components/suggestions/Eligible.tsx (FR-014)

## Phase 7: User Story 6 - numbers of the lists (P2)

- [X] T013 [US6] `counts` in claoj/api/v2/organization.go with tests (FR-023, FR-024)
- [X] T014 [US6] Numbers in claoj-web/src/app/[locale]/organization/[id]/manage/page.tsx

## Phase 8: Finish

- [X] T015 docs/openapi/openapi.yaml
- [X] T016 Web tests in claoj-web/src/__tests__/app/organizationPages.test.tsx, mySuggestions.test.tsx and components/useOwnLinks.test.tsx (FR-021)
- [X] T017 All tests on SQLite and MariaDB, quickstart in a browser at 375 and 1280 px, light and dark
- [X] T018 Reviews, screenshots, description of pull request 9

## Order

T001 to T004 first. Then the stories in order; T008 and T011 change the file of T006. T013 and T014 depend on nothing else.
