# Implementation Plan: Select Boxes, Checker Settings, Judging Again, and PDF Statements

**Branch**: `acsfid/select-and-checker`, from `main` with spec 019 | **Date**: 2027-01-02 | **Spec**: [spec.md](spec.md)

## Summary

The browser's own select box is redrawn with CSS in one component, so 95 places keep their behaviour and no library comes in. The checker form gets fields for what the judge takes and keeps the rest of the JSON. Judging again exists; what is added is the button in the warning, and three cases in which an old result still counts are closed. A PDF becomes part of the statement form, sent with the same press, and a file is never written over another. Reasons and trials are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js App Router and React 19 (web)

**Primary Dependencies**: as today; nothing added

**Storage**: no change of a table; files as today ([data-model.md](data-model.md))

**Testing**: `go test`, Jest, the local stack with MariaDB and the real judge, Chromium, WebKit and Firefox at 375 and 1440 px ([quickstart.md](quickstart.md))

**Performance Goals**: no script added for select boxes; the list of problems is not slower than today with results of 1000 problems, measured with cold and warm cache

**Constraints**: several API servers; the judge image stays; results from before the release stay valid

**Scale/Scope**: about 12 API files, 55 web files, of which 40 only swap `<select>`

## Constitution Check

| Principle | Result |
|---|---|
| I. Production schema | Complies. No table changes. |
| II. Two user ids | Not applicable. Nothing new is stored about a user. |
| III. Server decides access | Complies. No new route. `pdf_url: ""` is opened to those who can already delete the PDF. Options are checked by the server, for organizations as today. |
| IV. One rule, one place | Complies. Languages and kinds come from `problemdata`. The state of a code stays in `service/solution`, and the readiness of a problem in `service/problem`. Reused: `Select`, `Fold`, `PdfStatementViewer`, `uploadPdf`, `useLeaveGuard`, `problemRefusal`, `NextStep`, asynq. |
| V. Tests show the behaviour | Complies. Each of the three gaps and both faults in storing a PDF get a test that fails today. Every kind and language is tried on the real judge. |
| VI. API contract | Complies. Fields are added; [contracts/api.md](contracts/api.md) goes into `openapi.yaml`. `DELETE …/pdf` and `pdf_later` stay. |
| VII. Two languages, phones first | Complies. Boxes and entries are 44 px high on phones, 16 px text. |

Checked again after the design: no change.

## Project Structure

```text
claoj/
├── problemdata/grading.go, state.go      languages, kinds, checks; fingerprint by content
├── service/solution/solution.go          sync error, old fingerprints, failed checks
├── service/problem/problem_service.go    taking a PDF away with the fields
├── jobs/old_pdf.go                       deletes a replaced file later
├── api/v2/admin/problem_data.go, problem_data_pdf.go, problem_solution.go
└── api/v2/admin_problem.go, upload.go, problem.go
claoj-web/src/
├── components/ui/Select.tsx, app/[locale]/globals.css     the one select box
├── lib/graderArgs.ts                                      options and JSON
├── components/admin/problem-data/ConfigTab.tsx            split into CheckerFields and the rest
├── components/admin/problem-steps/PartBar.tsx             warnings; new RejudgeButton.tsx
├── components/admin/problem-steps/StatementFields.tsx     choice of the kind; new PdfField.tsx
├── components/admin/ProblemForm.tsx                       the file as part of the form
└── hooks/useCreateProblem.ts                              create, send, send again: admin and organization
```

`PdfTab.tsx` goes.

## Order and release

Four parts that can be reviewed one by one: select boxes, checker, judging again, PDF. One pull request, as for spec 019. There is no SQL and no step by hand. Going back to the version before is safe: it shows results with new fingerprints as outdated, and one press judges them again.

## Complexity Tracking

| Addition | Why | Simpler way rejected because |
|---|---|---|
| Asynq task for replaced PDFs | links handed out live 5 minutes (SC-010) | deleting at once breaks them; never deleting fills the bucket |
| Old fingerprints compared in the old way | the release would mark every sample code as outdated | it is a few lines, and can go when no old run is left |
