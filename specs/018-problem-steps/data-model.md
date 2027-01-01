# Data Model

Three new tables owned by v2. No foreign keys, as in the other v2 tables; deleting a problem deletes its rows.

## problem_solution

| Column | Type | Rule |
|---|---|---|
| id | bigint, key | |
| problem_id | int, index | `judge_problem.id` |
| is_main | bool | at most one per problem, kept by locking the problem's row |
| name | varchar(60) | needed for check codes; empty for the main one |
| language_id | int | `judge_language.id`, not a language that takes files |
| source | longtext | 1 to 65536 characters, as for a submission |
| expected | varchar(3) | `AC`, `WA` or `TLE`; always `AC` for the main one |
| version | int | counts saves; a save names the version it started from |
| saved_by_id | int | `judge_profile.id` |
| updated_at | datetime | |

At most 1 main and 5 check codes per problem.

## problem_solution_run

| Column | Type | Rule |
|---|---|---|
| id | bigint, key | the judge sees 2^40 + id |
| solution_id | bigint, index | a new run deletes the earlier one |
| status | varchar(2) | `QU` → `P` → `G` → `D`, `CE`, `IE` or `AB` |
| fingerprint | char(64) | of source, language, limits and tests when queued |
| error | longtext | compiler output or the judge's error |
| created_at, finished_at | datetime | |

## problem_solution_run_case

Key (run_id, case). `batch`, `status` (as for a submission), `time`, `memory`, `feedback` (50 characters).

## Worked out, not stored

- **Result of a run**: the worst status of its tests in the order of submissions; slowest test, most memory, first test that is not accepted.
- **As expected**: `AC`: every test accepted. `TLE`: at least one test too slow. `WA`: at least one test with a result other than accepted, skipped and too slow. A compile or judge error is never as expected.
- **State of a code**: `none`, `language` (not allowed any more), `new` (never run), `running`, `outdated`, `failed` (not as expected), `ok`. In this order; the first that fits.
- **Missing**: `statement` (neither text nor PDF), `languages`, `tests` (not for tests managed by hand).
- **Locked**: `tests` or `languages` of the above, else empty.

## Findings of the check

Blockers are `missing`. Remarks: `sample` (state, result, case), `unexpected` (name, expected, result), `tight` (slowest, limit, proposed, language when the own limit applies), `examples` (numbers), `same_input` (pairs of test numbers), `empty` (test numbers), `points`. Each test finding names at most 20 tests and the count.
