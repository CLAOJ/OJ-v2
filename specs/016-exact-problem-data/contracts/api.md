# API Contract

Only additions. Errors are `{"error": "…"}` unless a `code` is given.

| Route | Change |
|---|---|
| `POST /api/admin/problems`, `/api/organization/{id}/problems`, `/api/problems/suggest` | `points: 0` is accepted; limits out of range: 400 with the reason |
| `PATCH /api/admin/problem/{code}` | a changed limit out of range: 400 |
| `POST /api/admin/language-limits`, `PATCH /api/admin/language-limit/{id}` | the same for time and memory |
| Polygon import | limits out of range: 400, `code: "bad_limits"` |
| `GET /api/admin/problem/{code}/data` | + `judge_error`: why the judges are out of step, `""` when in step |
| `DELETE /api/admin/problem/{code}/data/testcase/{id}` | deletes the whole subtask for its start, end or only test; + `deleted`: number of rows |
| `POST /api/admin/problem/{code}/data/sync` | **new**, no body; passes the tests on again: 200 `{judge_synced, judge_sync_error?}`; same permission as the other test data routes |
| `POST /api/problem/{code}/submit` | no test: 409, `code: "no_tests"`; nothing is stored |
