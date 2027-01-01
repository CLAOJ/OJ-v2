# Implementation Plan: Making a Problem Step by Step

**Branch**: `acsfid/problem-steps` | **Date**: 2027-01-02 | **Spec**: [spec.md](spec.md)

## Summary

One function says what a problem is missing; publishing, submitting, the problem page and the list use it. The edit page becomes a frame with five parts around the one form that exists. Sample and check codes get tables of their own and are graded by the same judges under ids of their own, so that no query for submissions sees them. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js App Router (web)

**Primary Dependencies**: as today; nothing added

**Storage**: MariaDB, three new v2 tables ([data-model.md](data-model.md)); no change to a table of v1

**Testing**: `go test`, Jest, `scripts/dev.sh` with MariaDB and a real judge, a browser at 375 and 1440 px

**Performance Goals**: the problem page makes one request fewer and is not slower; the admin list within a tenth of today

**Constraints**: the judge image stays as it is; API clients that create hidden problems keep working

**Scale/Scope**: about 20 API files, 25 web files

## Constitution Check

| Principle | Result |
|---|---|
| I. Production schema | Complies. Three new tables in `models.V2OwnedModels`, described in `docs/database.md`. `judge_languagelimit` is used as it is. |
| II. Two user ids | Complies. `saved_by_id` holds a `judge_profile.id`, and the model says so. |
| III. Server decides access | Complies. New routes use `RequireProblemDraftEdit`; codes and findings are in no public answer, `locked` is. Own limits are ignored from limited authors, as their page was closed to them. |
| IV. One rule, one place | Complies. `problem.Missing` for ready, `problemdata.HasTests` for tests, `CheckTimeLimit` and `CheckMemoryLimit` for own limits, the web's statement splitter for examples. The worst-result order of the bridge is shared with runs. |
| V. Tests | Complies. Every requirement has a test; runs are tried with a real judge and MariaDB. |
| VI. API contract | Complies. [contracts/api.md](contracts/api.md) and openapi.yaml. |
| VII. Languages, phones | Complies. Both languages, 40 px targets, 16 px inputs, theme tokens, typed values stay. |

No exceptions. Checked again after the design: unchanged.

## Project Structure

```text
claoj/models/problem_solution.go                     the three tables (new)
claoj/problemdata/state.go                           HasTests kept in memory, fingerprint of the folder
claoj/service/problem/ready.go                       what is missing (new)
claoj/service/problem/problem_service.go             publishing check, own limits, list filters, copy and delete
claoj/service/solution/                              codes, runs, outdated, expected result (new)
claoj/jobs/{judge,judge_routing,judge_lost}.go       queue judge-run, lost runs; judge_run.go (new)
claoj/bridge/{handler,run}.go                        events of runs (run.go new)
claoj/polygon/read.go                                main solution
claoj/api/v2/{admin_problem,problem,submit,problem_refusal}.go
claoj/api/v2/admin/{problem_solution,problem_check}.go   (new)
claoj/api/router.go, docs/openapi/openapi.yaml, docs/database.md
claoj-web/src/app/[locale]/admin/problems/[code]/edit/page.tsx    the frame
claoj-web/src/app/[locale]/admin/problems/{create,import,[code]/data}/page.tsx
claoj-web/src/app/[locale]/admin/language-limits/page.tsx         leads to the part
claoj-web/src/components/admin/problem-steps/*                    bar, strip, parts (new)
claoj-web/src/components/admin/ProblemForm.tsx, problem-form/*
claoj-web/src/lib/problemSteps.ts                                 parts, states, points guidance (new)
claoj-web/src/app/[locale]/problem/[code]/ProblemPageContent.tsx
claoj-web/src/i18n/{en,vi}.json
```
