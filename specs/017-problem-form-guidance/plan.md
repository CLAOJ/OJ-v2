# Implementation Plan: Problem Forms That Explain Themselves

**Branch**: `acsfid/problem-form-guidance` | **Date**: 2027-01-02 | **Spec**: [spec.md](spec.md)

## Summary

The form library already knows every error; a list on top shows them, and refusals of the server arrive with a field and a code, so they take the same way. New codes go through the rule of renamed ones. The problem page reads the existing endpoint of language limits. The test data endpoints tell "empty" from "not sent" and keep dependencies when subtasks move. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js App Router (web)

**Primary Dependencies**: as today; nothing added

**Storage**: MariaDB, nothing new ([data-model.md](data-model.md))

**Testing**: `go test`, Jest, `scripts/dev.sh` with MariaDB and a real judge, a browser at 375 and 1440 px

**Performance Goals**: one small request more on the problem page, which does not hold up the page; reordering 200 tests stays one request

**Constraints**: API clients that send what they send today keep working, except for codes against the rule; the cached answer of the problem page does not change

**Scale/Scope**: about 10 API files, 13 web files

## Constitution Check

| Principle | Result |
|---|---|
| I. Production schema | Complies. No change. |
| II. Two user ids | Not applicable. |
| III. Server decides access | Complies. No new route. Language limits keep `CanViewProblem`; the code rule, the empty statement and the order are checked on the server. |
| IV. One rule, one place | Complies. Codes: `CheckUnusedCode`, used so far by renaming and by organizations; the separate rule of the import goes. Limits: spec 016. The suggestion is only a help; the server decides. |
| V. Tests | Complies. Every requirement has a test; changes to tests are tried with a real judge and MariaDB. |
| VI. API contract | Complies. Refusals gain `code` and `field`; two request fields are added. openapi.yaml follows. |
| VII. Languages, phones | Complies. Both languages, 40 px targets, 16 px inputs, theme tokens, typed values stay. |

No exceptions. Checked again after the design: unchanged.

## Project Structure

```text
claoj/service/problem/{problem_service,limits,errors}.go    code and name checks, one error per limit
claoj/api/v2/problem_refusal.go                             error -> field and code (new)
claoj/api/v2/{admin_problem,organization_create,problem_suggest,admin}.go   admin.go: copying
claoj/api/v2/admin/{problem_draft,polygon_endpoints}.go     the code rule
claoj/api/v2/admin/{problem_data,problem_data_testcase}.go  empty files, order
docs/openapi/openapi.yaml
claoj-web/src/lib/problemCode.ts                            suggestion (new)
claoj-web/src/lib/testOrder.ts                              moving tests and subtasks (new)
claoj-web/src/components/admin/FormErrorList.tsx            the list (new)
claoj-web/src/components/admin/ProblemForm.tsx, problem-form/*.tsx
claoj-web/src/components/admin/CloneProblemModal.tsx        refusal in the dialog
claoj-web/src/components/admin/problem-data/{DropZone,ReorderTests}.tsx (new)
claoj-web/src/components/problems/LanguageLimitNote.tsx      (new)
claoj-web/src/app/[locale]/admin/problems/{create,[code]/edit,[code]/data}/page.tsx
claoj-web/src/app/[locale]/organization/[id]/problem/new/page.tsx
claoj-web/src/app/[locale]/problem/[code]/ProblemPageContent.tsx
claoj-web/src/i18n/{en,vi}.json
```
