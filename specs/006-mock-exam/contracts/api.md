# API Contract: Timed Mock Exams

All routes need a signed-in user. Mutations pass the CSRF middleware. Times are RFC 3339.

## POST /api/exam/{slug}/attempts

Body `{"mode": "practice"|"exam", "day": 0, "minutes": 150}`. `minutes` only when the exam has no duration.

- `201 {"id": 7}`
- `400` wrong mode, day or minutes, or minutes given for an exam that has a duration
- `404` the exam is not visible
- `409 {"error": "...", "code": "attempt_running", "id": 5}` or `{"code": "in_contest"}`

## GET /api/me/exam-attempt

The running attempt, for the clock.

`200 {"now": "...", "attempt": null}` or

```json
{"now": "…", "attempt": {"id": 7, "exam": {"slug": "…", "name": "…"}, "day": 0, "mode": "exam",
 "started_at": "…", "ends_at": "…",
 "problems": [{"code": "…", "name": "…", "submissions": 2}]}}
```

## POST /api/me/exam-attempt/{id}/finish

`200 {"id": 7}`; also when it has already ended. `404` if it is not the student's.

## GET /api/me/exam-attempts?exam={slug}&page=1

Ended attempts, newest first: `{"data": [AttemptSummary], "total": 12, "comparison": Comparison|null, "best": [{"day", "score", "max_score"}]}`. `comparison` and `best` (the best attempt of each day) only with `exam`.

`AttemptSummary`: `{"id", "exam": {"slug": "…"|null, "name"}, "day", "mode", "minutes", "own_minutes", "started_at", "seconds", "score": 230|null, "max_score": 300, "pending": false, "best": true}`. `slug` is null when the exam can no longer be seen; `best` only with `exam`.

`Comparison`: `{"cutoffs": [{"name", "score"}], "comparable": true, "score": 14.5|null, "missing_days": [2], "reached": "Giải Nhì"|null}`.

## GET /api/exam-attempt/{id}

`404` unless it is the viewer's own, or the viewer has `judge.view_all_submission`.

`AttemptSummary` plus `running`, `ends_at`, `now`, `comparison`, `standing` (`{"higher_than": 80, "attempts": 12}|null`: percent of the other attempts at the same exam and day with a lower score) and

```json
"problems": [{"code": "…"|null, "name": "…"|null, "max_score": 100, "score": 60|null, "pending": false,
  "submissions": 3, "submission_id": 91|null, "submission_ids": [88, 90, 91], "seconds": 2710|null, "solved_before": false, "has_editorial": true}]
```

`code` and `name` are null for a problem the viewer may not see. While an exam mode attempt runs, `score` is null everywhere and `submission_id` is the last one.

## Changed answers (fields added only)

- `GET /api/exam/{slug}`: `cutoffs`, and `max_score` on each problem.
- `GET /api/submission/{id}`: `held` is true while the result waits for the end of an attempt.
- `POST /api/problem/{code}/submit`: `held` likewise.
- `POST /api/contest/{key}/join`: `409` during an attempt.
- Admin exam routes read and write `max_score` and `cutoffs`.
- During an attempt, for its problems: no topics, editorials, comments, other people's submissions or exam links.
