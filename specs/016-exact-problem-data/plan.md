# Implementation Plan: Problem Numbers and Tests Are Kept Exactly

**Branch**: `main` (no feature branch, as the user prefers) | **Date**: 2027-01-01 | **Spec**: [spec.md](spec.md)

## Summary

The web form sends the difference between what it was opened with and what is saved. Limits get one check in the problem service, called by every path. Deleting tests works on whole subtasks, and with no test left it empties the judges' copy. Whether the judges are in step is kept as a small file beside the problem's tests, so every setter sees it. Submitting asks the judges' files whether there is a test. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js App Router (web)

**Primary Dependencies**: as today; nothing added

**Storage**: MariaDB, schema unchanged; one file per out-of-step problem in the API's data folder ([data-model.md](data-model.md))

**Testing**: `go test`, Jest, `scripts/dev.sh` with MariaDB and a real judge, a browser at 375 and 1440 px

**Performance Goals**: submitting reads one small file more; no query is added to solvers' pages

**Constraints**: API clients that send a whole problem keep working; judge files of problems managed by hand or known only from the old site are never emptied

**Scale/Scope**: about 10 API files, 8 web files

## Constitution Check

| Principle | Result |
|---|---|
| I. Production schema | Complies. No table or column changes. |
| II. Two user ids | Not applicable. No user is stored. |
| III. Server decides access | Complies. The new sync route uses `RequireProblemDraftEdit` like the other test data routes, behind CSRF. The refusal for missing tests comes after all checks of access, so it reveals nothing about hidden problems. |
| IV. One rule, one place | Complies. Limits: `service/problem`. Judge files: `problemdata`. Reuses `judgeCases`, `syncJudgeData` and `problemFormToCreate`. The form repeats the limits for quick messages; the server decides. |
| V. Tests | Complies. Every requirement has a test; grading is tried with a real judge and MariaDB. |
| VI. API contract | Complies. Fields, one route and one refusal are added, nothing is removed; openapi.yaml follows. |
| VII. Languages, phones | Complies. Both languages, 16 px inputs, 40 px targets, theme tokens; typed values stay after a failed save. |

No exceptions. Checked again after the design: unchanged.

## Project Structure

```text
claoj/service/problem/limits.go                 the limits (new)
claoj/service/problem/{errors,problem_service}.go
claoj/problemdata/state.go                      Clear, HasTests, out-of-step mark (new)
claoj/api/v2/admin/problem_data.go              sync, its state in the answers, the sync route
claoj/api/v2/admin/problem_data_testcase.go     deleting subtasks
claoj/api/v2/admin/problem_data_files.go        hides the mark
claoj/api/v2/admin/polygon_endpoints.go         reason for limits out of range
claoj/api/v2/{admin_problem,problem_suggest,language_limit,submit}.go
claoj/api/router.go, docs/openapi/openapi.yaml
claoj-web/src/lib/{adminForms,adminApi}.ts
claoj-web/src/components/admin/ProblemForm.tsx, problem-form/BasicInfoSection.tsx
claoj-web/src/app/[locale]/admin/problems/[code]/{edit,data}/page.tsx
claoj-web/src/app/[locale]/admin/language-limits/page.tsx
claoj-web/src/app/[locale]/problem/[code]/ProblemPageContent.tsx
claoj-web/src/i18n/{en,vi}.json
```
