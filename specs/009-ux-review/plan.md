# Implementation Plan: Easier for Learners, Teachers and Older Administrators

**Branch**: `acsfid/ux-review` | **Date**: 2026-12-30 | **Spec**: [spec.md](spec.md)

## Summary

Small changes to existing pages; the only new parts are a menu for table rows, a remembered problem list, and a notification for requests to join. The API gets one rule changed, two fields, one overview group and one sort order. Stories 6 and 7, added later, bring what an organization may create, and the order and names of the navigation tabs. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: as today; nothing added

**Storage**: two small v2-owned tables, `organization_right` and `navigation_label` ([data-model.md](data-model.md)); no change to a table of v1

**Testing**: `go test`, MariaDB run, Jest, and a browser at 375 and 1280 px, light and dark

**Performance Goals**: no request added to problem, submission, contest or exam pages; the home page asks for the lessons once

**Scale/Scope**: about 60 web files, 30 API files

## Constitution Check

*Checked before research and after design: passes.*

| Principle | Result |
|---|---|
| I. Production schema | Two new tables in `models.V2OwnedModels`, described in `docs/database.md`; none of v1 is changed. |
| II. Two user ids | The notification uses `auth_user.id` as its table does; tests use different ids. |
| III. Server decides access | FR-003 and FR-016 to FR-022 are decided in the API; the page only mirrors it. |
| IV. One rule, one place | "Next problem" is one function; row actions are one component; the sortable list of the contest form is shared; requests for the right use the review of suggestions. |
| V. Tests | With every story. |
| VI. API contract | `openapi.yaml` follows. |
| VII. Languages, phones | Both languages, 40 px targets, 16 px inputs, light and dark. |

## Project Structure

```text
claoj/api/v2/organization.go, overview.go, contest/contest.go, problem.go
claoj/service/problem/problem_service.go, service/navigation/
claoj/models/organization_right.go, navigation_label.go, auth/organization_right.go
claoj/api/v2/organization_create.go, suggestion.go, suggestion_review.go, admin_navigation_bar.go
claoj-web/src/lib/problemTrail.ts, problemFilters.ts
claoj-web/src/components/ui/RowMenu.tsx, components/common/HiddenNotice.tsx
claoj-web/src/components/ui/SortableList.tsx, components/suggestions/, lib/navLabels.ts
claoj-web/src/components/lessons/LearnCard.tsx, navbar/, layout/, admin/, exams/AttemptBar.tsx
claoj-web/src/app/[locale]/: login, problems, submission, exams, contests, contest, problem,
  organizations, organization, admin/{page,problems,contests,users,tickets}
```
