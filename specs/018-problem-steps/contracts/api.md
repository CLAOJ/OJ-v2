# API Contract

All under `/api`. "Editor" is `RequireProblemDraftEdit`: whoever may edit the problem, and the suggester of a draft.

| Route | Who | Change |
|---|---|---|
| `POST /admin/problems`, `/organization/{id}/problems` | as today | `is_public: true` on an unfinished problem: 409 `not_ready` with `missing` |
| `PATCH /admin/problem/{code}` | as today | making a hidden problem public while unfinished: 409 `{error, code: "not_ready", missing: ["statement","languages","tests"]}`, nothing saved. New field `language_limits: [{language_id, time_limit, memory_limit}]` with the changed languages; both numbers `null` remove. 400 `language_limit` names `language_id`. Ignored from limited authors |
| `GET /admin/problem/{code}` | as today | adds `missing`, `sample` (state of the sample code), `language_limits`, `can_publish` |
| `GET /admin/problems` | as today | items add `missing`; query `lacks=statement\|languages\|tests\|sample` and `own_limits=true` |
| `GET /problem/{code}` | as today | adds `locked` (`""`, `"tests"`, `"languages"`) and `language_limits: [{language, time_limit, memory_limit}]`; for editors `sample` |
| `POST /submit` | as today | unchanged |
| `GET /admin/problem/{code}/solutions` | editor | `{data: [solution], languages: [{id, key, name}]}`, main first; the languages are what a code can be in |
| `POST /admin/problem/{code}/solutions` | editor | `{is_main, name, language_id, source, expected}`; 409 `solution_exists` for a second main one, 409 `solutions_full` over 5 |
| `PATCH /admin/problem/{code}/solution/{id}` | editor | the same fields and `version`; 409 `solution_changed` |
| `DELETE /admin/problem/{code}/solution/{id}` | editor | |
| `POST /admin/problem/{code}/solutions/run` | editor | `{ids}`, empty for all; 409 `no_tests`, 403 when restricted from submitting |
| `POST /admin/problem/{code}/check` | editor | `{examples: [{input, output}]}` or `examples: null` when they cannot be read; answers `{missing, remarks, checked, skipped}` |
| `POST /admin/problem/{code}/data/examples` | editor | `{examples, subtask}`; adds them in front, or at the start of subtask number `subtask`; 409 `subtask_needed` when there are only subtasks and none is named |
| `POST /admin/problems/import-polygon` | as today | answer adds `notes`; the main solution becomes the sample code |
| `/admin/language-limits`, `/admin/language-limit/{id}` | | removed |
| `POST /internal/judge/event` | judges | ids above 2^40 are runs |
| `GET /internal/judge/queues` | judges | judges for normal work also read `judge-run`, last |

A solution: `{id, is_main, name, language: {id, key, name}, source, expected, version, state, time_limit, memory_limit, run}`; `run`: `null` or `{status, result, slowest, slowest_case, memory, first_failed, passed, total, error, finished_at, cases: [{case, batch, status, time, memory, feedback}]}`.
