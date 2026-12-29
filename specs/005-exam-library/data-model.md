# Data Model: Exam Library

All tables are v2-owned: models in `claoj/models/exam.go`, listed in `models.V2OwnedModels`. No Django table changes. No table holds a user id.

## exam_category

| Column | Type | Rules |
|---|---|---|
| id | uint | PK |
| slug | varchar(100) | unique, `a-z0-9-` |
| name | varchar(100) | required |
| position | int | order in the library |

## exam

| Column | Type | Rules |
|---|---|---|
| id | uint | PK |
| slug | varchar(100) | unique, `a-z0-9-` |
| name | varchar(150) | required |
| category_id | uint | index, must exist |
| year | int | 1980 to 2100 |
| date | date, null | |
| scope | varchar(15) | empty, `province`, `national` or `international` |
| place | varchar(40) | province code; only with scope `province`, then required |
| duration | int, null | minutes, 1 to 1440 |
| source | varchar(200) | |
| note | text | Markdown |
| original_count | int, null | at least the number of problems, at most 100 |
| is_public | bool | needs a problem |
| published_at | datetime, null | first publication, never cleared |
| version | int | +1 per save |
| created_at, updated_at | datetime | |

States: draft ⇄ published. Every change to a published exam, and every change of state, needs `judge.publish_exam`.

## exam_problem

| Column | Type | Rules |
|---|---|---|
| id | uint | PK |
| exam_id | uint | unique with problem_id |
| problem_id | uint | index; the row goes when the problem is deleted |
| position | int | 1, 2, … in exam order |
| day | int | 0 = no days, else 1 to 9; never decreases with position |

## exam_slug

| Column | Type | Rules |
|---|---|---|
| slug | varchar(100) | PK: a former public address |
| exam_id | uint | index |

A slug is in `exam` or in `exam_slug`, never in both. Taking back an exam's own old address removes its row here.

## exam_suggestion_dismissal

| Column | Type | Rules |
|---|---|---|
| suggestion_key | varchar(64) | PK: SHA-256 of the exam name that the problems share |
| problem_ids | text | its problems when dismissed; any other problem makes it open again |
| created_at | datetime | |

## Not stored

- **Suggestion**: computed (research R8).
- **Place**: a table in the code (research R13).
- **Progress**: from submissions, with the rule of the problem list (`solvedSubmissionSQL`).
