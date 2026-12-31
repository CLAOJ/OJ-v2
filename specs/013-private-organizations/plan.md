# Implementation Plan: Private Organizations and Paused Requests

**Branch**: `acsfid/private-organizations` | **Date**: 2026-12-30 | **Spec**: [spec.md](spec.md)

## Summary

A private organization is also unlisted and closed in v1's columns, so everything that leaves out unlisted ones leaves it out. The two functions through which all endpoints reach an organization answer 404 to outsiders. Its public problems and contests become private to it and are noted, to be opened again. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: as today; nothing added

**Storage**: MariaDB; four columns and one table, all owned by v2 ([data-model.md](data-model.md))

**Testing**: `go test` on SQLite and MariaDB, Jest, a browser at 375 and 1280 px

**Performance Goals**: at most one more indexed query per request about an organization, only for a private one two

**Constraints**: nothing half applied; several API replicas

**Scale/Scope**: about 20 changed API files, 10 web files

## Constitution Check

| Principle | Result |
|---|---|
| I. Production schema | Complies. v1 columns only change their values. New columns and the table are in `V2OwnedModels` and docs/database.md. |
| II. Two user ids | Complies. No new column holds a user; tests use different values. |
| III. Server decides access | Complies. `knowsOrganization` decides in `loadOrganization` and `organizationTx`; 404 for outsiders. |
| IV. One rule, one place | Complies. Reuses `NotDissolved`, `own`, `OrganizationRoleOf`, `CanEditOrganization`, `leaveContest`, `contribution.Refresh`, the visibility of `claoj/auth`; the rule for points stays in `scoring`. |
| V. Tests | Complies. Each place of FR-003 for five kinds of viewers; each rule of FR-007 to FR-012 and FR-017 to FR-019; also on MariaDB. |
| VI. API contract | Complies. openapi.yaml follows; responses only gain fields. |
| VII. Languages, phones | Complies. Both languages, 40 px targets, light and dark. |

No exceptions. Checked again after the design: unchanged.

## Project Structure

```text
claoj/models/organization_role.go            columns and table
claoj/models/organization_private.go         private, paused, staying private (new)
claoj/service/organization/privacy.go        preview, closing, opening, staying private (new)
claoj/service/organization/erase.go          leaves closed items
claoj/service/problem, service/contest       refuse to make public
claoj/scoring/pp.go, jobs/rating_decay.go    points and ratings stay
claoj/api/v2/organization_privacy.go         the two endpoints (new)
claoj/api/v2/organization_access.go          who may know
claoj/api/v2/organization*.go, badges.go, overview.go, user.go, blog.go, submission.go, suggestion.go
claoj-web/src/components/organization/PrivacySettings.tsx (new)
claoj-web/src/app/[locale]/organization/[id]/, components/admin/OrganizationEditModal.tsx
```
