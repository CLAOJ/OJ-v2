# Tasks: Permission Groups and Name Styles

Tests come with each task (FR-034).

## Foundation

- [X] T001 Table `permission_group_setting` in claoj/models/permission_group.go and claoj/models/v2_owned.go
- [X] T002 Catalogue and its test against the source in claoj/auth/catalogue.go, claoj/auth/catalogue_test.go (FR-003 to FR-005, FR-009)
- [X] T003 What shows, who may have it, settling in claoj/namestyle/namestyle.go (FR-023, FR-025 to FR-028, FR-031)
- [X] T004 At least one active superuser in claoj/restriction/superuser.go, used in Issue and in claoj/service/user/user_service.go (FR-016)

## US1 Groups and permissions always show

- [X] T005 [US1] Hooks in claoj-web/src/hooks/useAdminGroups.ts, used by the groups page, the members page and claoj-web/src/components/admin/UserEditorModal.tsx; test that opens them in both orders (FR-001, FR-002)

## US2 A group is set up in a minute

- [X] T006 [US2] Group list, detail, version, order and catalogue in claoj/service/group and claoj/api/v2/admin_groups.go, routes in claoj/api/router.go (FR-008, FR-010, FR-012, FR-029)
- [X] T007 [P] [US2] Levels, summary and search in claoj-web/src/lib/permissionLevels.ts with tests (FR-004, FR-006)
- [X] T008 [US2] claoj-web/src/components/admin/PermissionPicker.tsx; names of all permissions in claoj-web/src/i18n/vi.json and en.json (FR-003, FR-005, FR-007, FR-009, FR-033)
- [X] T009 [US2] claoj-web/src/components/admin/GroupEditor.tsx and the groups page: copy, summary, unsaved changes, order, deletion (FR-007, FR-008, FR-010, FR-029)

## US3 A person's access is in one place

- [X] T010 [US3] `PUT /admin/user/:id/access` in claoj/api/v2/admin_access.go (FR-015, FR-016, FR-018)
- [X] T011 [US3] claoj-web/src/components/admin/UserAccessTab.tsx; the other tabs lose these settings (FR-014, FR-015, FR-017, FR-019)

## US4 Admin area access is not forgotten

- [X] T012 [US4] Fit of access: filter and mark in claoj/service/user, numbers and changes for members in claoj/service/group (FR-020 to FR-022)
- [X] T013 [US4] Proposals and warnings in UserAccessTab.tsx, GroupEditor.tsx and the members page (FR-020 to FR-022)

## US5 A name style stands for a group

- [X] T014 [US5] Tying in claoj/service/group and claoj/api/v2/name_styles.go; rules in admin_users_roles.go and admin_user_access.go (FR-024 to FR-027, FR-030)
- [X] T015 [US5] Page of name styles, style in the group editor and in the tab (FR-023, FR-024, FR-026)

## US6 Banned and restricted people are always recognizable

- [X] T016 [US6] Tests of every way to ban and to end a ban in claoj/api/v2/name_styles_show_test.go; locked style in the tab (FR-027, FR-028)

## US7 Every permission offered works

- [X] T017 [US7] Permissions in claoj/api/v2/admin_license.go, admin_language.go, admin_problem_group.go, admin_problem_type.go; button on the languages page; scripts/permission_groups_preflight.sql (FR-011 to FR-013)

## US7 New permissions (added 2026-12-31)

- [X] T021 [US7] Tables `known_permission` (`codename` varchar(150), primary key) and `permission_mark` (primary key of `group_id`, `user_id`, `permission_id`, each not null) in claoj/models/permission_group.go and claoj/models/v2_owned.go
- [X] T022 [US7] Notice, mark, grant and dismiss in claoj/service/group/new_permissions.go, called in claoj/main.go; answers in claoj/api/v2/admin_groups.go, admin_access.go, admin_users_roles.go; tests, also on MariaDB (FR-039, FR-040)
- [X] T023 [P] [US7] Keep the test in claoj-web/__tests__/lib/permissionLevels.test.ts that every permission, object and level has a name in both message files; `flatpages.view_flatpage` joins (FR-039)
- [X] T024 [US7] Mark, "Grant" and "Dismiss" in claoj-web/src/lib/permissionLevels.ts, PermissionPicker.tsx, GroupEditor.tsx, UserAccessTab.tsx and the groups page, with tests (FR-040)

## US8 The admin menu shows only what one may see (added 2026-12-31)

- [X] T025 [US8] Pages and their permissions in claoj/auth/admin_pages.go, `admin_pages` in claoj/api/v2/me.go, flat pages in claoj/api/router.go; tests against the routes and against claoj-web/src/app/[locale]/admin/AdminShell.tsx (FR-035, FR-036)
- [X] T026 [US8] Menu from `admin_pages` in AdminShell.tsx, no empty headings, no count for others; test (FR-035, FR-037, FR-038)
- [X] T027 [US8] claoj-web/src/hooks/useFreshAccess.ts, AuthProvider.tsx and claoj-web/src/lib/api.ts: the menu follows a change, input stays; test (FR-041)

## Finish

- [X] T018 docs/openapi/openapi.yaml, docs/database.md, docs/development.md, dev-seed; check that all changes are audited (FR-032)
- [X] T019 All tests on both databases; quickstart in a browser at 375 and 1280 px, light and dark; time SC-002 and SC-005
- [X] T020 Exploratory test, reviews, screenshots, pull request on top of pull request 11

T001 to T004 come first, but T005 stands alone and ships first. US3 needs T008; US4 needs US2 and US3; US5 and US6 need T003; US7 needs only T002.

## Finish of the addition

- [X] T028 docs/openapi/openapi.yaml, docs/database.md, docs/development.md
- [ ] T029 All tests on both databases; quickstart 10 to 12 in a browser at 375 and 1280 px; reviews, screenshots, pull request 12

T021 comes before T022, T022 before T024, T025 before T026. The two stories do not depend on each other.
