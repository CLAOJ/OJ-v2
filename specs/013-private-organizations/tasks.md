# Tasks: Private Organizations and Paused Requests

## Foundation

- [X] T001 Columns of organization_setting ("bool, not null, default 0") and table organization_closed (kind "varchar(8)", primary key kind and item_id) in claoj/models/organization_role.go (FR-014)
- [X] T002 Preview, closing and opening in claoj/service/organization/privacy.go; closed items stay in claoj/service/organization/erase.go (FR-005, FR-017, FR-019)
- [X] T003 GET and PATCH privacy in claoj/api/v2/organization_privacy.go, routes in claoj/api/router.go, audit log (FR-001, FR-007, FR-015)

## US1 A class keeps to itself

- [X] T004 [US1] Who may know, 404 for outsiders in claoj/api/v2/organization_access.go and organization.go; introduction for the invited (FR-002, FR-004, FR-006)
- [X] T005 [US1] Other places: user.go, blog.go, comment.go, submission.go, suggestion.go, organization_pending.go, organization_people.go in claoj/api/v2 (FR-003)
- [X] T006 [US1] Staying private: claoj/models/organization_private.go, called in claoj/service/problem/problem_service.go and claoj/service/contest/contest_service.go; locked v1 settings in organization.go and admin_judge_organization.go (FR-005, FR-018)
- [X] T007 [US1] Points and ratings stay: claoj/scoring/pp.go, claoj/jobs/rating_decay.go, breakdown in claoj/api/v2/user.go
- [X] T008 [US1] Tests in claoj/api/v2/organization_privacy_test.go: every place of FR-003 for guest, outsider, invited, member, site staff; FR-005, FR-006, FR-017 to FR-019; dissolve and restore (FR-016)

## US2 An organization stops taking requests

- [X] T009 [US2] Refusals in claoj/api/v2/organization.go; badges.go, overview.go; notifications marked read (FR-008 to FR-012)
- [X] T010 [US2] Tests in claoj/api/v2/organization_privacy_test.go (FR-016)

## US3 Understood before used

- [X] T011 [US3] claoj-web/src/components/organization/PrivacySettings.tsx with the warning and the refusal; in the manage page and components/admin/OrganizationEditModal.tsx; locked settings (FR-013, FR-017, FR-019)
- [X] T012 [US3] Page of the organization: mark, introduction, paused, lost access in claoj-web/src/app/[locale]/organization/[id]/OrganizationPageContent.tsx; list of requests, invite link; pending list (FR-004, FR-006, FR-010, FR-011)
- [X] T013 [US3] Texts in claoj-web/src/i18n/vi.json and en.json, also the refusal when making a problem or contest public; tests in claoj-web/src/__tests__/app/organizationPrivacy.test.tsx

## Finish

- [X] T014 docs/openapi/openapi.yaml, docs/database.md
- [ ] T015 All tests on both databases, quickstart in a browser at 375 and 1280 px, light and dark
- [ ] T016 Reviews, screenshots, pull request on top of pull request 10

T001 to T003 come first. US1 and US2 do not depend on each other; US3 needs the endpoints of both. First usable step: US1 with T011.
