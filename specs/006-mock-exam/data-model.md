# Data Model: Timed Mock Exams

All tables are v2-owned (`models.V2OwnedModels`) and described in `docs/database.md`.

## exam_attempt

| Column | Type | Notes |
|---|---|---|
| id | uint | |
| user_id | uint | **`judge_profile.id`**; index `(user_id, ends_at)` |
| exam_id | uint, index | the exam may be deleted later |
| exam_name | varchar(150) | as it was at the start |
| day | int | 0 = the exam has no days |
| mode | varchar(8) | `practice` or `exam`; never changes |
| minutes | int | time limit at the start |
| own_minutes | bool | the student chose the limit, because the exam has none |
| started_at | datetime(6) | |
| ends_at | datetime(6) | start + minutes; finishing early moves it to that moment |
| releasing_at | datetime, null | a replica is releasing its held submissions |

**States**: running while `now < ends_at`, then ended. Ended early when `ends_at < started_at + minutes`. Nothing leads back.

**Rules**: at most one running per student. Not while the student is in a contest. 15 to 300 minutes when chosen by the student.

## exam_attempt_problem

| Column | Type | Notes |
|---|---|---|
| attempt_id, problem_id | uint | primary key together; index on problem_id |
| position | int | |
| max_score | double | as it was at the start; 100 if the exam gives none |

The problems of the chosen day that the student could see at the start. Rows stay when a problem is deleted, so totals keep their meaning.

## exam_held_submission

| Column | Type | Notes |
|---|---|---|
| submission_id | uint, primary key | |
| attempt_id | uint, index | |
| judged | bool | the judge has finished; the result waits |

Created with the submission. Deleted on release; after a compile error, an internal error or an abort it stays until the attempt has ended, so that a rejudge is hidden too. Test cases of a submission with a row are never shown. A submission without a row is an ordinary one.

## Additions to phase 1

- `exam_problem.max_score` double, null: more than 0, at most 1000, 2 decimals. All problems of an exam have one, or none.
- `exam.cutoffs` JSON text, null: up to 10 of `{name (1 to 50 characters), score}`, strictly falling, at least 0. Need maximum scores. Not above the total when the exam is complete (`original_count` equals the number of problems).

## Worked out on read

- **Result of a problem**: the submission that counted, its score, minutes from the start, number of submissions, solved before the start.
- **Attempt total**: the sum. Pending while a counting submission is not judged or still held.
- **Best attempt**: highest total, then shortest time, per day.
- **Comparable with cutoffs**: the exam has cutoffs and is complete, and the attempt's problems and maximum scores are still those of its day. For several days, every day has such an attempt; their best totals are added.
