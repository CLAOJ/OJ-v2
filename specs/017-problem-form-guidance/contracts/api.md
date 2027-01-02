# API Contract

| Route | Change |
|---|---|
| `POST /api/admin/problems`, `/api/organization/{id}/problems`, `/api/problems/suggest` | the code rule (400, or 409 for left-over files, which a problem managed by hand may have); `description` may be empty with a `pdf_url` or `pdf_later: true`; with `pdf_later` and `is_public`: 400 |
| `POST /api/admin/problem/{code}/clone` | the code rule for `new_code`, with `code` and `field` |
| these and `PATCH /api/admin/problem/{code}` | refusals of data-model.md carry `code` and `field` beside `error` |
| Polygon import | `bad_code` also for 29 to 32 characters |
| `GET /api/problem/{code}/language-limits` | unchanged; now used by the problem page |
| `POST /api/admin/problem/{code}/data`, `type: single` | `input` or `output` may be empty, not both |
| `PATCH /api/admin/problem/{code}/data/testcase/{id}` | `input_data: ""` and `output_data: ""` empty the file; missing leaves it |
| `PATCH /api/admin/problem/{code}/data/reorder` | takes every row of the problem; keeps needed subtasks; 409 with `code` `dependency_order`, `tests_changed` or `subtask_order`, nothing changed |
