# Implementation Plan: Strict Contests and Results After the Contest

**Branch**: `acsfid/exam-library` | **Date**: 2026-12-29 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/007-strict-contests/spec.md`

## Summary

Contests reuse what mock exams built: the website's guard keeps participants of strict contests inside, and the held-submission row keeps results out of the database's result columns until they are due. Two small own tables hold the settings and what belongs to one participation. Joining becomes one transaction that refuses instead of replacing. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js (web)

**Primary Dependencies**: Gin, GORM, asynq, TanStack Query, next-intl. Nothing new.

**Storage**: MariaDB: two new v2-owned tables, two new columns on the v2-owned `exam_held_submission`

**Testing**: `go test` on SQLite and MariaDB, Jest, local judge

**Target Platform**: Linux containers; browsers, phones first

**Project Type**: Web application (`claoj/` and `claoj-web/`)

**Performance Goals**: 3,000 held submissions of 300 participants released within one minute; one light request per page load for signed-in people

**Constraints**: several API replicas; judge packets may arrive twice; no result may leak

**Scale/Scope**: 1 new route, no new pages

## Constitution Check

*Checked before research and again after design: passes, no exceptions.*

| Principle | Result |
|---|---|
| I. Production schema | Complies: only v2-owned tables change. |
| II. Two user ids | Complies: new tables hold contest and participation ids, no user ids. |
| III. Server decides access | Complies: one active contest, leaving, held results and closed topics are the server's. The page limits are the website's by decision of the spec, as for exams. |
| IV. One rule, one place | Complies: reuses `CurrentLiveParticipation`, `ParticipationEnd`, the bridge's grading end and `UpdateParticipation`. |
| V. Tests | Complies: tests with every story, formats and release on MariaDB, a run with the real judge. |
| VI. API contract | Complies: `openapi.yaml` updated; answers only gain fields. |
| VII. Languages, phones | Complies: both languages, 390 px, light and dark. |
| Several replicas | Complies: joining locks the profile; releasing claims rows. |

## Project Structure

```text
claoj/
├── models/contest_mode.go, exam_attempt.go, v2_owned.go
├── auth/active_contest.go         # strict, closed problems
├── contest_format/counted.go      # last submission
├── bridge/exam_release.go, contest_release.go
├── jobs/contest_start.go, judge.go, rating.go
├── service/contest/               # settings
└── api/v2/                        # join, leave, me/contest, submit, details, ranking
claoj-web/src/
├── lib/activeContest.ts, examLock.ts, contestJoin.ts, navbar.ts
├── hooks/useJoinContest.tsx
├── components/contests/ (ContestBar, JoinContestDialog), exams/ExamGuard.tsx, layout/Navbar.tsx
├── components/admin/contest-form/ModeSection.tsx
└── app/[locale]/ (contest, contests, problem, submission)
```

**Structure Decision**: the existing layout.
