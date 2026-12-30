# Implementation Plan: Waiting Invitations and a Page for One's Own Suggestions

**Branch**: `acsfid/organization-roles` (pull request 9) | **Date**: 2026-12-30 | **Spec**: [spec.md](spec.md)

## Summary

One new endpoint answers what is pending between the viewer and organizations; the organizations page shows it above their organizations. The list of suggestions moves to `/suggest/mine`. The badges gain two numbers. The list of requests to join carries the number of each of its lists. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: as today; nothing added

**Storage**: MariaDB, no change of any table ([data-model.md](data-model.md))

**Testing**: `go test` on SQLite, the same rules on MariaDB, Jest, and a browser at 375 and 1280 px

**Performance Goals**: one more request, only on the organizations page and only when signed in; the badges stay under 50 ms on the seeded data; every query starts from an index on the viewer or the organization

**Constraints**: responses keep their fields; an ignored request must not be recognizable by its sender

**Scale/Scope**: 4 API files, about 12 web files

## Constitution Check

*Checked before research and after design: passes.*

| Principle | Result |
|---|---|
| I. Production schema | No table changes. |
| II. Two user ids | Requests, invitations and suggestions are read by `judge_profile.id`, notifications by `auth_user.id`; the tests use different values. |
| III. Server decides access | The endpoint takes no id: it answers for the caller only. Dissolved organizations are left out. |
| IV. One rule, one place | Reuses `suggestionRowOf`, `unseenSuggestions`, `StateBadge`, `InvitationAnswer`, `CountBadge` and the condition for a waiting invitation, which becomes one function for the badge and the list. |
| V. Tests | With every story; raw SQL also on MariaDB. |
| VI. API contract | `openapi.yaml` follows; only fields and one optional parameter are added. |
| VII. Languages, phones | Both languages, 40 px targets, light and dark. |

## Project Structure

```text
claoj/api/v2/organization_pending.go     what is pending for the viewer (new)
claoj/api/v2/badges.go                   invitations, answers to organization requests
claoj/api/v2/suggestion.go, suggestion_review.go   order, filter, unseen answers to a right
claoj/api/v2/organization.go             numbers of the lists of requests
claoj-web/src/components/organization/PendingOrganizations.tsx   (new)
claoj-web/src/app/[locale]/organizations/, suggest/, suggest/mine/ (new), organization/[id]/manage/
claoj-web/src/components/suggestions/, navbar/useOwnLinks.ts, lib/badges.ts, lib/organizations.ts
```
