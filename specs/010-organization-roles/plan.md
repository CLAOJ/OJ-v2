# Implementation Plan: Organization Roles, Joining and Badges

**Branch**: `acsfid/organization-roles`, on top of `acsfid/ux-review` | **Date**: 2026-12-30 | **Spec**: [spec.md](spec.md)

## Summary

Roles inside an organization get one source of truth (`models/organization_role.go`), used by the API and by `auth`. Joining, invitations, posting rights and dissolving are handlers around it. Badges are one endpoint. The web merges the overview into the management page and shows posts on the home page. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: as today; nothing added

**Storage**: six small v2-owned tables ([data-model.md](data-model.md)); no v1 table changes its shape. `judge_organizationrequest.state` gets the value `W` (withdrawn), which fits its column.

**Testing**: `go test` on SQLite, the same rules on MariaDB, Jest, and a browser at 375 and 1280 px

**Performance Goals**: badges in one request per page load or return to the tab, each count on an index and under 50 ms on the seeded data; the count of exam takers is shared for a minute; no other request added to public pages

**Constraints**: several API replicas run; erasing must be safe to run twice

**Scale/Scope**: about 25 API files, 25 web files

## Constitution Check

*Checked before research and after design: passes.*

| Principle | Result |
|---|---|
| I. Production schema | New tables are in `models.V2OwnedModels` and `docs/database.md`. Adding administrators as members inserts rows only, at start, and can run again. |
| II. Two user ids | All new columns hold `judge_profile.id` and say so. Tests use different ids. |
| III. Server decides access | FR-020 is one function, tested for each role. A dissolved organization answers 404 everywhere. An ignored request looks waiting in every answer to its sender. |
| IV. One rule, one place | `OrganizationRole` replaces the separate checks. Erasing calls the existing deletion of problems and recalculation of points. Badges reuse the open questions of the overview and unread notifications. The record of actions is the existing audit log. |
| V. Tests | With every story; raw SQL also on MariaDB. |
| VI. API contract | `openapi.yaml` follows; existing fields stay, `admin_of` included. |
| VII. Languages, phones | Both languages, 40 px targets, 16 px inputs, light and dark. |

## Project Structure

```text
claoj/models/organization_role.go            tables, roles, members, settings
claoj/service/organization/dissolve.go       hide, restore, erase
claoj/service/organization/erase.go             hourly loop
claoj/auth/organization_right.go, access.go, admin_guards.go
claoj/api/v2/organization.go                 join, leave, requests, kick
claoj/api/v2/organization_people.go          roles, invitations
claoj/api/v2/organization_dissolve.go
claoj/api/v2/organization_posting.go, blog.go, organization_create.go
claoj/api/v2/badges.go, overview.go, me.go, suggestion.go, exam.go, rating.go
claoj/api/v2/contest/contest_clarification.go
claoj-web/src/app/[locale]/organization/[id]/, organizations/, exams/, ratings/
claoj-web/src/components/organization/, navbar/
claoj-web/src/lib/organizations.ts, badges.ts
```
