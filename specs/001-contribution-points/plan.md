# Implementation Plan: Contribution Points for Content Makers

**Branch**: `acsfid/contribution-points` | **Date**: 2026-12-28 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-contribution-points/spec.md`

## Summary

One package, `claoj/contribution`, computes every source for a set of users and gives both the
total and the breakdown. Votes, ticket changes, saved problems and saved values recalculate the affected
users at once. A loop finds and corrects every other difference every 12 hours. That covers contests
ending, publish dates, contest and editorial edits, and the first run after release. Profiles
compute the total live, so only rankings can be behind. Values are one
JSON row in `judge_miscconfig`. There is no schema change. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: Gin, GORM, TanStack Query, next-intl. Nothing new.

**Storage**: MariaDB, existing tables only

**Testing**: `go test` on SQLite, the same rules on MariaDB, Jest, `scripts/dev.sh test`

**Target Platform**: Linux containers; browsers, phones first

**Project Type**: Web application (`claoj/` and `claoj-web/`)

**Performance Goals**: a vote adds under 50 ms; the periodic pass takes under 5 s

**Constraints**: several API replicas; totals never left on old data; guest pages are cached

**Scale/Scope**: 11 values, 7 sources, 1 new admin page, 1 new profile section, 3 new routes.
The number of production users was not checked; the pass is measured with 20,000 local users.

## Constitution Check

*Checked before research and again after design: passes, no exceptions.*

| Principle | Result |
|---|---|
| I. Production schema | Complies: no table or column is added. Values use `judge_miscconfig`. |
| II. Two user ids | Complies: every source column holds `judge_profile.id`. Tests use different ids. |
| III. Server decides access | Complies: routes need `judge.change_miscconfig` (read: or `view_miscconfig`). Only items any guest could see are counted. The rule does not depend on the viewer, so the per-viewer helpers in `claoj/auth` do not fit; it matches `publicProblemCondition` in `api/v2/lesson.go`, which moves to a shared place and is reused. |
| IV. One rule, one place | Complies: this removes the second ticket constant and the `+= delta` update. |
| V. Tests | Complies: each of the four bugs gets a test that fails first. Locking is tested on MariaDB, because SQLite has no row locks. |
| VI. API contract | Complies: one field is added to an existing response, and the new routes go into `openapi.yaml`. |
| VII. Languages, phones | Complies: `en.json` and `vi.json`; both screens are checked at 390 px, light and dark. |
| Several replicas | Complies: a recalculation is locked and gives the same result when run twice. |

## Project Structure

### Documentation (this feature)

```text
specs/001-contribution-points/
├── spec.md
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/api.md
├── checklists/requirements.md
└── tasks.md              # made by /speckit-tasks
```

### Source Code (repository root)

```text
claoj/
├── contribution/
│   ├── values.go             # new: the 11 values, defaults, load and save
│   ├── compute.go            # new: Compute(ids) -> breakdown per user; the only formula
│   ├── recalculate.go        # new: Recalculate(ids), RecalculateAll, FixDrift
│   ├── service.go            # removed: replaced by the files above
│   └── *_test.go             # new
├── jobs/contribution.go      # new: RunContributionLoop
├── main.go                   # starts the loop
├── api/router.go             # 3 admin routes
├── api/v2/
│   ├── admin_contribution.go # new: GET and PUT values, POST recalculate
│   ├── user.go               # UserDetail: live total and breakdown
│   ├── comment.go            # recalculate after a vote, log errors
│   ├── blog.go               # atomic score, recalculate after commit
│   └── ticket.go             # recalculate after commit; constant and delta removed
├── service/problem/problem_service.go  # recalculate the people on a problem after a save
└── cmd/
    ├── contribution-report/  # new: read-only CSV of stored and new totals
    └── dev-seed/             # curators, testers, a suggestion; totals from the package
claoj-web/src/
├── app/[locale]/admin/contribution-values/page.tsx   # new
├── app/[locale]/admin/AdminShell.tsx                 # menu entry
├── app/[locale]/user/[username]/UserProfilePageContent.tsx
├── components/profile/ContributionBreakdown.tsx      # new
├── lib/adminApi.ts, types/index.ts
└── i18n/en.json, i18n/vi.json
docs/openapi/openapi.yaml
```

**Structure Decision**: keep the existing `claoj/contribution` package and follow the layout the
repository already uses for jobs, admin handlers and profile components.

## Order of Work

1. **Correct totals (story 1)**: values with defaults, `Compute`, `Recalculate`, the loop, the
   four callers. Can be released alone.
2. **New sources (story 2)**: problem, contest and editorial roles in `Compute`; seed data; report.
3. **Breakdown (story 3)**: the field on `UserDetail`, the profile section.
4. **Admin page (story 4)**: the three routes and the page, with the "Recalculate all" button.

Stories 3 and 4 do not depend on each other. Release 2 and 3 together, so that users can see why
their total moved.

## Risks

| Risk | Answer |
|---|---|
| Rankings move on release | `contribution-report` shows every change first; maintainers approve it |
| The loop is slow on production data | It takes no locks to look for differences; it is measured at 20,000 users |
| The generic misc-config editor stores bad JSON | Each invalid value falls back to its default, and this is logged |
| claoj-mcp has a copy of the API description | Its copy is updated after the merge; the change only adds to it |

## Complexity Tracking

No violations.
