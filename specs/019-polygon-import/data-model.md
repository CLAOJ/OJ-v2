# Data Model: A Faithful Polygon Import

## `judge_problemtestcase` (v1 table)

| Column | Before | After |
|---|---|---|
| `points` | `BIGINT NULL` | `DOUBLE NULL`; above 0 and at most 1,000,000 for new rows |

Rows of an import:

| Entry | Rows |
|---|---|
| Single test | `C` with files and points |
| Subtask | `S` with points and `batch_dependencies`, one `C` without points per test, `E` |

`batch_dependencies` numbers subtasks from 1 and does not count single tests.

## `judge_problemdata` (v1 table, unchanged)

| Column | New content |
|---|---|
| `checker_args` | may hold `"headers": ["a.h"]`, plain names of files in the judge's folder |
| `grader_args` | the same for an interactor; `io_method`, `io_input_file`, `io_output_file` from a package |

## In memory

- **Entry** of a plan: points (decimal), positions of tests, needed subtasks, and whether it is a single test.
- **Plan**: entries, notes, and `choose`: the package says nothing about scoring.
- **Import choice**: `partial` (only used when `choose`), `time_limit` in seconds, `memory_limit` in KB; empty means the package's.

## Files of the judge

`<code>/check.cpp`, headers beside it, `init.yml`:

```yaml
checker: {name: bridged, args: {files: [check.cpp, common.h], lang: CPP17, type: testlib}}
interactive: {files: inter.cpp, lang: CPP17, type: testlib}
file_io: {input: sum.inp, output: sum.out}
test_cases:
  - {in: 1.in, out: 1.out, points: 2.5}
```

`files` stays a single name when there is no header, so files of existing problems do not change.
