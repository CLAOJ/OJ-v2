# Implementation Plan: Timed Mock Exams

**Branch**: `acsfid/exam-library` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/006-mock-exam/spec.md`

## Summary

An attempt is one row with a start and an end; its results are worked out from ordinary submissions made in between. In exam mode the judge's result is **held back instead of hidden**: the submission row keeps no result, so no page, count or statistic can leak it, and the existing grading-end step runs when the attempt ends. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: Gin, GORM, asynq, TanStack Query, next-intl. Nothing new.

**Storage**: MariaDB: three new v2-owned tables, two new columns on phase 1's own tables

**Testing**: `go test` on SQLite and on the local MariaDB, Jest, a local judge run, `scripts/dev.sh test`

**Target Platform**: Linux containers; browsers, phones first

**Project Type**: Web application (`claoj/` and `claoj-web/`)

**Performance Goals**: results of 200 attempts ending together released within one minute; no measurable cost for people outside an attempt

**Constraints**: several API replicas; judge packets may arrive twice; results must not leak anywhere

**Scale/Scope**: 5 new routes, 2 new pages, changes to the exam, problem and submission pages and the exam form

## Constitution Check

*Checked before research and again after design: passes, no exceptions.*

| Principle | Result |
|---|---|
| I. Production schema | Complies: new tables and columns only in v2-owned tables. `judge_submission` gets no column and no new status; `SB` exists. |
| II. Two user ids | Complies: `exam_attempt.user_id` is a `judge_profile.id`, said in the model; tests use different ids. |
| III. Server decides access | Complies: attempts of others answer 404; the clock, the score and what is closed during an attempt are the server's. |
| IV. One rule, one place | Complies: results are finished by the bridge's existing grading end; scores are computed from submissions on read, not stored. |
| V. Tests | Complies: tests with every story, MariaDB run, and a run with a real judge, since grading changes. |
| VI. API contract | Complies: new routes in `openapi.yaml`; existing answers only gain fields. |
| VII. Languages, phones | Complies: both languages, 390 px, light and dark. |
| Several replicas | Complies: releasing claims each attempt in the database, so two replicas do not release it twice. |

## Project Structure

### Documentation (this feature)

```text
specs/006-mock-exam/
├── spec.md, plan.md, research.md, data-model.md, quickstart.md, tasks.md
├── contracts/api.md
└── checklists/requirements.md
```

### Source Code (repository root)

```text
claoj/
├── models/exam_attempt.go, exam.go, v2_owned.go
├── exam/attempt.go              # running attempt, results, cutoffs (+ tests)
├── auth/exam_attempt.go         # CurrentAttempt: what is closed for the viewer
├── bridge/handler.go            # hold back, finish
├── bridge/exam_release.go       # release loop (+ tests)
├── jobs/judge_lost.go           # held submissions can be lost too
├── api/v2/exam_attempt.go       # routes (+ tests)
├── api/v2/exam.go, admin_exam.go, submit.go, submission.go, admin_submission.go,
│   problem.go, solution.go, comment.go, contest_join.go
└── api/router.go, main.go, cmd/dev-seed/
claoj-web/src/
├── lib/exams.ts, lib/examAttempts.ts
├── components/exams/ (StartExam, AttemptBar, AttemptTable)
├── app/[locale]/exam-attempts/ (list), exam-attempts/[id]/ (result)
├── app/[locale]/exams/[slug]/, problem pages, submission page
├── components/admin/ExamForm.tsx
└── i18n/en.json, i18n/vi.json
docs/openapi/openapi.yaml, docs/database.md, docs/follow-ups.md
```

**Structure Decision**: the layout of phase 1.

## Order of Work

1. Foundation: tables, running attempt, results from submissions.
2. Practice mode end to end (story 1).
3. Holding back and releasing (story 2).
4. Result page and past attempts (story 3), then cutoffs (story 4).
