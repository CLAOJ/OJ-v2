# Research: Timed Mock Exams

## 1. How results stay hidden

- **Decision**: hold the result back at its source. When a submission belongs to a running exam mode attempt, a row in `exam_held_submission` marks it. The bridge then leaves `judge_submission` at status `SB` ("submitted") with a NULL result, sends no events, and at grading end only notes that judging is done. When the attempt ends, the bridge's normal grading end runs from the stored test cases.
- **Rationale**: about 60 places read `judge_submission.result` or `points`: profiles, statistics, achievements, streaks, lessons, lists, filters, exports. With nothing in the row, all of them are right without being touched, and so is code written later. After release every number comes from the same function as always (FR-015).
- **What still needs a guard**: `judge_submissiontestcase` holds the test results. The submission page, the admin submission page, the submission list (counts) and the admin comparison of a problem read it. All of them leave out submissions with a held row (`models.NotHeldSQL`), whatever the status.
- **Alternatives considered**:
  - Mask results in each query: dozens of edits, and one missed place breaks the mode.
  - Judge only after the end: compile errors could not be shown, and many attempts ending together would flood the judges.
  - Store the raw packets and replay them: also safe, but more code and slower than using the stored test cases.

## 2. Timing must not leak either

- **Decision**: the row goes to `SB` at grading begin, which comes after compiling, and does not change again until release. The live event at that moment is the last one.
- **Rationale**: showing "judging" until the end would tell a time limit from a quick wrong answer.
- **Consequence**: a held submission whose judge dies is not `QU`, `P` or `G`. The lost-submission loop also looks at held rows that are not judged.

## 3. Compile errors, internal errors, aborts

- **Decision**: their status is applied at once, as today, but the held row stays until the attempt has ended: a judge that fails halfway leaves test cases behind, and a rejudge gives a result. Test cases of a submission with a held row are never shown (`models.NotHeldSQL`). None counts for the score (FR-019).

## 4. When results are released

- **Decision**: a loop in every API replica, every 5 seconds, takes ended attempts with held submissions that are judged. It claims an attempt by setting `releasing_at` (again after 2 minutes, if a replica died), finishes its submissions in the order they were made, and deletes each held row. Eight attempts run at a time.
- **Rationale**: ends attempts nobody is watching, and survives restarts. Every packet handler is already safe to repeat.
- **Alternatives considered**: one asynq task per attempt; it needs a second path for submissions still being judged at the end.

## 5. The score is not stored

- **Decision**: an attempt stores its problems, maximum scores, start and end. Scores are computed from the student's submissions to those problems between start and end.
- **Rationale**: rejudges are right by themselves, and derived numbers stay recomputable (constitution IV).
- **Rule**: score = maximum × `case_points / case_total`, all or nothing when the problem has no partial points, rounded to 2 decimals. Last submission in exam mode, best (earliest of equals) in practice mode. `CE`, `IE` and `AB` do not count.

## 6. One running attempt, never together with a contest

- **Decision**: starting an attempt and joining a contest both lock the student's `judge_profile` row, then check the other.
- **Rationale**: two requests at once cannot both pass.

## 7. What is closed during an attempt

- **Decision**: `auth.CurrentAttempt(c)` returns the running attempt with its problem ids, once per request. Editorials and their comments, problem comments, topics, other people's submissions and exam links use it for those problems only. Contests keep their own rule, which closes all editorials.
- **Known limit**: a student who signs out sees what guests see. The spec accepts this: the mode is honest practice.

## 8. The clock

- **Decision**: answers carry the end and the server's present time; the page counts down from the difference, so a wrong device clock does not matter. It asks again when the page becomes visible.

## 9. Streaks

- **Decision**: nothing special. Streaks are computed from the dates of submissions, so an accepted one released after midnight counts for its own day. A test covers it.
