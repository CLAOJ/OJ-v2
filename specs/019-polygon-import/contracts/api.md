# API changes

No route is added. Permissions stay.

## `POST /api/admin/problems/import-polygon/preview`

Added to the answer:

| Field | Type | Meaning |
|---|---|---|
| `single_tests` | `{count, points, each}` | single tests, their total, and what every one is worth, null when they differ |
| `choose_scoring` | boolean | the package has no points and no groups |
| `limits_ok` | `{time, memory}` booleans | whether the site takes the package's limits |

Changed: `subtasks` lists subtasks only, and no longer one per single test. `subtasks[].points` is a number, not only a whole one. Why tests of an each-test group stay subtasks is said by the note `split_group` only. `checker` can be `interactive_testlib`: interactor and checker.

## `POST /api/admin/problems/import-polygon`

Optional in the request:

| Field | Type | Meaning |
|---|---|---|
| `partial` | boolean | scoring, used only when `choose_scoring`; true when left out |
| `time_limit` | number, seconds | instead of the package's |
| `memory_limit` | integer, KB | instead of the package's |

Limits the site does not take: 400 `bad_limits`, as today. Both may be left out, so older callers keep working.

## Messages

| Code | Change |
|---|---|
| `not_whole`, `interactor_and_checker`, `file_io` | gone |
| `groups_without_points` | stays, for a package in which nothing that has points has a test |
| `points_shared` | note: groups had no points, each got `{points}` |
| `split_group` | note: tests of `{group}` stay subtasks because of its dependencies |
| `checker_not_run` | note: `{file}` is not a C++ testlib checker, the interactor alone decides |
| `header_maybe_missing` | note: `{program}` includes `{file}` under a condition, and the package does not hold it |
| `checker_points` | note: no points in the package and the checker gives points itself, so more than 1 fails |
| `missing_header` | refusal: `{program}` needs `{file}`, which is missing |
| `bad_io_name` | refusal: `{file}` cannot be a file name here |
| `io_with_interactor` | note: the file names are not used |
| `testsets_unnamed` | refusal: several testsets, none called "tests": `{names}` |
| `pictures_left_out` | note: `{files}` |
| `statement_latex`, `statement_none` | notes, now from the server |

## `GET` and `POST /api/admin/problem/{code}/data`

`test_cases[].points` is a number. `subtask_points` takes a decimal above 0 and at most 1,000,000.

## `POST /api/admin/suggestions/{id}/accept`

`notes[]` may have code `package_note` with `message: {code, args, text}`.
