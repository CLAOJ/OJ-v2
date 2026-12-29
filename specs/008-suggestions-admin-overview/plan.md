# Implementation Plan: Suggestions and Admin Overview

**Branch**: `acsfid/suggestions` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/008-suggestions-admin-overview/spec.md`

## Summary

A problem suggestion, an exam suggestion and an organization request are the same thing with different content: one row in `suggestion` with a state, reviewed in one queue. Accepting runs the existing Polygon import, whose create-or-undo steps are opened up so that other material and whole exams can use them. Mail and Discord go through a small outbox table that combines messages. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: Gin, GORM, TanStack Query, next-intl. `pdfcpu`, already in the module graph through `maroto`, becomes a direct dependency to cut pages out of a paper.

**Storage**: MariaDB: five new v2-owned tables. Files in `data/suggestions/`, on the disk that holds the problem data.

**Testing**: `go test` on SQLite and the local MariaDB, Jest, `scripts/dev.sh test`, exploratory test in a browser

**Target Platform**: Linux containers; browsers, phones first

**Project Type**: Web application (`claoj/` and `claoj-web/`)

**Performance Goals**: overview answers in under a second on production data; nothing added to problem, contest, exam or submission pages

**Constraints**: several API replicas; uploads in slices of 8 MB because of the proxy; unpublished material must not leak

**Scale/Scope**: some 20 routes, 5 new pages, changes to the dashboard and three public lists

## Constitution Check

*Checked before research and again after design: passes, no exceptions.*

| Principle | Result |
|---|---|
| I. Production schema | Complies: only new v2-owned tables, in `V2OwnedModels` and `docs/database.md`. |
| II. Two user ids | Complies: every new column holds a `judge_profile.id`, said in the model; tests use different ids. |
| III. Server decides access | Complies: suggestions of others answer 404. The right to edit a draft is one function in `claoj/auth` that `CanEditProblem` calls. |
| IV. One rule, one place | Complies: drafts are made by the Polygon import's steps, `CreateProblem`, `CreateOrganization` and the exam editor's checks. |
| V. Tests | Complies: tests with every story, and a MariaDB run. Grading does not change; tests of a draft are written by the existing code. |
| VI. API contract | Complies: new routes in `openapi.yaml`. `GET /problems/suggest` keeps its shape but lists only the caller's own rows unless they review. |
| VII. Languages, phones | Complies: both languages, 390 px, light and dark. |
| Several replicas | Complies: deciding and sending notices claim their rows in the database. |

## Project Structure

### Documentation (this feature)

```text
specs/008-suggestions-admin-overview/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md, tasks.md
├── contracts/api.md
└── checklists/requirements.md
```

### Source Code (repository root)

```text
claoj/
├── models/suggestion.go, v2_owned.go
├── suggestion/                     # rules: limits, content checks, archive reading, files, clean-up
├── notice/                         # outbox: add, combine, send
├── auth/suggestion.go              # who may suggest, who may edit a draft; perms.go: who holds a permission
├── api/v2/admin/problem_draft.go   # create-or-undo steps, taken out of polygon_import.go
├── api/v2/suggestion*.go           # routes of suggesters and reviewers, accepting
├── api/v2/overview.go              # admin and organization overview
├── email/, notify/                 # one new message each
└── api/router.go, main.go, config/config.go, cmd/dev-seed/
claoj-web/src/
├── lib/suggestions.ts, lib/overview.ts
├── components/suggestions/         # entry button, forms, file field, contacts, logo picker
├── components/admin/overview/      # what waits, trends, shortcuts
├── app/[locale]/suggest/           # shared page, one suggestion, organization request
├── app/[locale]/admin/suggestions/ # queue and review
├── app/[locale]/organization/[id]/overview/
└── i18n/en.json, i18n/vi.json
docs/openapi/openapi.yaml, docs/database.md, docs/deployment.md
```

**Structure Decision**: rules without HTTP go into two new Go packages; everything else follows the existing layout.

## Complexity Tracking

No violations.
