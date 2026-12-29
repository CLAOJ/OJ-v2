# Implementation Plan: Exam Library

**Branch**: none | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/005-exam-library/spec.md`

## Summary

Five small v2-owned tables hold exams, their problems, categories, old addresses and dismissed suggestions. Public pages filter and count in memory under the site's own visibility rule. A new package, `claoj/exam`, folds text, knows the provinces and works out suggestions from problem names. Admin pages follow the lesson pages, with an edit and a publish permission. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: Gin, GORM, `golang.org/x/text`, TanStack Query, next-intl. Nothing new.

**Storage**: MariaDB, five new v2-owned tables

**Testing**: `go test` on SQLite, the endpoints on the local MariaDB, Jest, `scripts/dev.sh test`

**Target Platform**: Linux containers; browsers, phones first

**Project Type**: Web application (`claoj/` and `claoj-web/`)

**Performance Goals**: list, search and exam page under 200 ms in the API with 1,000 exams

**Constraints**: several API replicas; guest pages are cached and shared; hidden problems must not leak

**Scale/Scope**: about 76 exams at launch, 1,000 planned for; 17 new routes, 2 public and 4 admin pages

## Constitution Check

*Checked before research and again after design: passes, no exceptions.*

| Principle | Result |
|---|---|
| I. Production schema | Complies: only new tables, in `V2OwnedModels` and `docs/database.md`. |
| II. Two user ids | Complies: no user id is stored. Progress uses `auth.CurrentProfileID`. |
| III. Server decides access | Complies: every route checks permissions; problems go through `auth.VisibleProblemFilter`; drafts and invisible exams answer 404. |
| IV. One rule, one place | Complies: reuses `solvedSubmissionSQL`, `publicEditorialCondition`, `problemTypesByID`, `lessonTx`, `lockRow`, `refuse`. Lesson permission seeding becomes a shared function. |
| V. Tests | Complies: tests with every story; SQL is also run on MariaDB. Submitting and grading do not change. |
| VI. API contract | Complies: new routes go into `openapi.yaml`; no existing answer changes. |
| VII. Languages, phones | Complies: `en.json` and `vi.json`; pages checked at 390 px, light and dark. |
| Several replicas | Complies: nothing is kept in process memory; seeding can run twice. |

## Project Structure

### Documentation (this feature)

```text
specs/005-exam-library/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md, tasks.md
├── contracts/api.md
└── checklists/requirements.md
```

### Source Code (repository root)

```text
claoj/
├── models/exam.go, permission_seed.go, v2_owned.go
├── exam/
│   ├── text.go          # Fold, Matches
│   ├── places.go        # provinces, mergers, short forms
│   ├── suggest.go       # problem names -> suggestions
│   ├── seed.go          # permissions and starting categories
│   └── *_test.go
├── api/v2/exam.go, admin_exam.go, exam_suggestion.go (+ tests)
├── api/v2/sitemap.go, api/router.go, main.go, lesson/seed.go
├── service/problem/problem_service.go   # delete exam_problem rows
└── cmd/dev-seed/
claoj-web/src/
├── lib/exams.ts, permissions.ts
├── app/[locale]/exams/ (page, ExamsPageContent), exams/[slug]/ (page, ExamPageContent)
├── app/[locale]/admin/exams/ (list, [id], suggestions, categories)
├── app/[locale]/admin/AdminShell.tsx
├── components/admin/ExamForm.tsx
├── components/problems/ProblemExams.tsx
├── components/navbar/ (link for editors who are not staff)
└── i18n/en.json, i18n/vi.json
docs/openapi/openapi.yaml, docs/database.md, scripts/v2-nginx/v2.conf
```

**Structure Decision**: the layout lessons already use: models, a domain package without HTTP, handlers in `api/v2`, one `lib` file on the web.

## Order of Work

1. Foundation: tables, permissions, text folding, provinces.
2. Library and exam page (story 1), with search, filters and progress in the same endpoint (stories 4 and 5).
3. Admin editor (story 3), then suggestions (story 2), which open in the editor's form.
4. Problem page box (story 6).
5. Documentation, seed data, speed check, browser check.

## Risks

| Risk | Answer |
|---|---|
| A hidden problem leaks through a count or facet | One shared query for all public handlers; a test asks every endpoint as guest, user, member, editor |
| Wrong suggestions | Nothing is saved without an editor; unknown fields stay empty |
| The province table has a mistake | Each code is tested for shape and count (34 present, 29 former); compare with the resolution before release |
| claoj-mcp has a copy of the API description | Update it after the merge; the change only adds |

## Complexity Tracking

No violations.
