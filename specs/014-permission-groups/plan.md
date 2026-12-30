# Implementation Plan: Permission Groups and Name Styles

**Branch**: `acsfid/permission-groups` | **Date**: 2026-12-30 | **Spec**: [spec.md](spec.md)

## Summary

One catalogue on the server says which object and level each permission belongs to, whether it is special, and whether it needs the admin area. The picker, the proposals on admin area access and the filter on the members page all read it. Groups get a place and a style in a small v2 table. What a name shows is worked out when it is read, by one function, so no stored value can show a style that a person may not have. The server also says which pages of the admin menu a person sees, and remembers which permissions it knows, so that a new one is noticed when the API starts. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: as today; nothing added

**Storage**: MariaDB; three tables owned by v2 ([data-model.md](data-model.md))

**Testing**: `go test` on SQLite and MariaDB, Jest, a browser at 375 and 1280 px

**Performance Goals**: the group list in a fixed number of queries; name styles still built at most once per 30 s

**Constraints**: a person's access is saved in one transaction; several API replicas; response shapes only gain fields

**Scale/Scope**: about 20 API files, 15 web files

## Constitution Check

| Principle | Result |
|---|---|
| I. Production schema | Complies. `auth_*` and `judge_*` only change rows. The new tables are in `V2OwnedModels` and docs/database.md. |
| II. Two user ids | Complies. `permission_mark` holds `auth_user.id`, as `auth_user_user_permissions` does; the other tables hold no user. Endpoints take `judge_profile.id`, memberships store `auth_user.id`; tests use different values. |
| III. Server decides access | Complies. Tied styles, built-in styles, the last superuser and superuser-only work are refused by the API. |
| IV. One rule, one place | Complies. Reuses `restriction.Sync`, `HasPerm`, `authorizeAccountAction`, `db.InTx`, `SortableList`. One catalogue (`auth/catalogue.go`), one rule for styles (`namestyle`), one list of pages (`auth/admin_pages.go`); the web has no second copy of it. |
| V. Tests | Complies. Rules listed in FR-034, also on MariaDB; the bug with a test that fails without the fix. |
| VI. API contract | Complies. openapi.yaml follows; responses only gain fields. |
| VII. Languages, phones | Complies. Names of permissions are in both message files; 40 px targets, light and dark. |

No exceptions. Checked again after the design, and after story 8 was added on 2026-12-31: unchanged.

## Project Structure

```text
claoj/auth/catalogue.go                 objects, levels, permissions (new)
claoj/models/permission_group.go        table of place and style (new)
claoj/namestyle/                        stored looks, what shows, who may have it (new)
claoj/restriction/superuser.go          at least one active superuser (new)
claoj/service/group/                    place, style, access of members
claoj/api/v2/admin_access.go            a person's access as a whole (new)
claoj/api/v2/admin_groups.go, name_styles.go, admin_users_roles.go, admin_license.go,
  admin_language.go, admin_problem_group.go, admin_problem_type.go
claoj/service/user/user_service.go      filter, last superuser
claoj/auth/admin_pages.go               which permissions open which page (new)
claoj/models/permission_group.go        also known permissions and marks
claoj/service/group/new_permissions.go  notices, grants, dismisses (new)
claoj-web/src/hooks/useFreshAccess.ts   when the menu asks again (new)
claoj-web/src/app/[locale]/admin/AdminShell.tsx
scripts/permission_groups_preflight.sql who gains abilities, read only (new)
claoj-web/src/hooks/useAdminGroups.ts   the one place that reads groups and permissions (new)
claoj-web/src/lib/permissionLevels.ts   levels, summary, proposals (new)
claoj-web/src/components/admin/PermissionPicker.tsx, GroupEditor.tsx, UserAccessTab.tsx (new)
claoj-web/src/app/[locale]/admin/groups, users, name-styles, languages
```
