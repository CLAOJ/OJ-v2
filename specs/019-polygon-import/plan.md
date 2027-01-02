# Implementation Plan: A Faithful Polygon Import

**Branch**: `acsfid/polygon-import`, from `acsfid/problem-steps` | **Date**: 2027-01-02 | **Spec**: [spec.md](spec.md)

## Summary

The package reader learns that a test can stand alone, that points can be decimals, and which header files a program needs. The importer writes what the reader plans. The judge needs no change: plain tests, decimal points, a checker after an interactor, several source files and file input were all tried on it. The one change outside the import is the type of `judge_problemtestcase.points`, which the API widens once when it starts. Reasons and measurements are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js App Router (web)

**Primary Dependencies**: as today; nothing added

**Storage**: MariaDB, one column type widened ([data-model.md](data-model.md)); pictures where pictures uploaded by hand go

**Testing**: `go test`, Jest, `scripts/dev.sh` with MariaDB and the real judge, a browser at 375 and 1440 px, the real `spiderman` package

**Performance Goals**: an import takes no longer than today, apart from storing pictures (21 MB with 100 tests: 1.8 s)

**Constraints**: the judge image stays as it is; several API servers may start together; problems imported earlier stay as they are

**Scale/Scope**: about 15 API files, 8 web files

## Constitution Check

| Principle | Result |
|---|---|
| I. Production schema | **Exception**, see Complexity Tracking: the API alters one Django-era column. |
| II. Two user ids | Complies. Pictures are recorded under the `judge_profile.id` of who imports, as today. |
| III. Server decides access | Complies. No new route. The import keeps its two permissions; limits from the preview pass the checks of a problem written by hand. |
| IV. One rule, one place | Complies. Reused: `problem.CheckTimeLimit`, `CheckMemoryLimit`, `judgeCases`, `problemdata.Grading`, `fileIO`, the picture upload (moved to a package that both callers use), `ProblemDraft`. Header files have one list, in the saved arguments. The wording of notes moves to one web function for the import and the suggestion page. |
| V. Tests | Complies. Every requirement has a test. The column change is tested on MariaDB, the judging with the real judge. |
| VI. API contract | Complies. Fields are added and whole numbers become numbers; see [contracts/api.md](contracts/api.md). `docs/follow-ups.md` lists the copy in claoj-mcp. |
| VII. Languages, phones | Complies. Both languages, 40 px targets, 16 px inputs, typed values stay after a failure. |

Checked again after the design: unchanged.

## Project Structure

```text
claoj/models/test_points.go                          widens the column once (new); models/problem_data.go: Points *float64
claoj/main.go                                        calls it after MigrateV2Owned
claoj/cmd/dev-seed/                                  points of its tests
claoj/polygon/read.go                                testset by any name, statement folder, resources
claoj/polygon/plan.go                                single tests, groups without points, scoring to choose
claoj/polygon/headers.go                             which headers a program needs (new)
claoj/polygon/markdown.go, message.go                pictures; messages that go and come
claoj/problemdata/{write,grading}.go                 decimal points, headers in files, one file name only
claoj/media/                                         storing a picture, moved from api/v2/admin_markdown_image.go (new)
claoj/api/v2/admin/polygon_{import,endpoints}.go, problem_draft.go, problem_data.go
claoj/api/v2/suggestion_review.go, claoj/suggestion/  notes of a package
docs/openapi/openapi.yaml, docs/{database,deployment,follow-ups}.md
claoj-web/src/components/admin/problem-steps/{PolygonImport,TestsPart}.tsx
claoj-web/src/components/admin/problem-data/ReorderTests.tsx
claoj-web/src/lib/{adminApi,packageNotes}.ts         packageNotes.ts new
claoj-web/src/app/[locale]/admin/suggestions/[id]/page.tsx
claoj-web/src/i18n/{en,vi}.json
```

## Order of work

1. Decimal points: column, model, judge file, subtask points by hand. Everything else stands on this.
2. Single tests (US1). This alone fixes the reported fault.
3. Judging (US2): checker beside interactor, headers, file names.
4. Packages no longer refused (US3), preview and pictures (US4), suggestions (US5).

## Release

Merging deploys. The first API server that starts takes a lock, widens the column and goes on; the others wait and find it done. Writing to the table waits while it is copied. If it fails, the server stops with the reason in its log, as for the other steps at start, and the old version goes on as long as it runs.

Going back to the version before is safe until a decimal is saved. After that the old version cannot read the tests of those problems. `docs/deployment.md` gets the query that finds them.

## Complexity Tracking

| Violation | Why needed | Simpler alternative rejected because |
|---|---|---|
| Principle I: code alters the Django-era table `judge_problemtestcase` | The user decided on 2027-01-02 that the release does this by itself. It changes one column from whole number to double, loses nothing, and does nothing when already done. | SQL in `scripts/`, run by hand before the merge: the user does not want a step by hand, and a forgotten one would cut decimals silently. Points in a table of our own: two places for one number, against principle IV. Multiplying points: rejected by the user, and it breaks checkers that give points themselves. |
