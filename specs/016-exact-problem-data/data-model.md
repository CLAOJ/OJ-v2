# Data Model: Problem Numbers and Tests Are Kept Exactly

No table changes.

| Value | Where | Rule when set or changed |
|---|---|---|
| Time limit | `judge_problem.time_limit`, `judge_languagelimit.time_limit` (seconds) | 0.001 to 60, whole milliseconds |
| Memory limit | `judge_problem.memory_limit`, `judge_languagelimit.memory_limit` (KB) | at least 1024 |
| Points | `judge_problem.points` | at least 0 |
| Needed subtasks | `judge_problemtestcase.batch_dependencies` of an `S` row | numbers of earlier subtasks; renumbered when one is deleted |
| Archive | `judge_problemdata.zipfile` | empty when no test is left |

**Judge files** (`PROBLEM_DATA_ROOT/<code>/init.yml`): without tests, `test_cases: []` and neither `archive` nor `pretest_test_cases`; checker and grader keys stay.

**Out-of-step mark** (`data/problems/<code>/.sync-error`): the reason as plain text. In step: no file. A reason that starts with `after deleting tests: ` also means that a later sync without rows must empty the judges' files.

```text
in step --change passed on--> in step
in step --change not passed on--> out of step (reason)
out of step --sync, or a later change, passed on--> in step
```

**A problem has tests for the judges** when `test_cases` or `pretest_test_cases` is set and not an empty list, or when `test_cases` is missing and an `archive` is named (the judge then finds tests by file name). No data folder, an empty one (not mounted), or a file that cannot be read: counted as yes. No init.yml: no.
