# Research: A Faithful Polygon Import

Tried on the local stack on 2027-01-02 with the real judge, MariaDB 10.11, packages made for it, and the four real `spiderman` files.

## R1. Single tests

**Decision**: a planned entry is either a subtask or a single test. A single test becomes one `C` row with its points, outside `S` and `E`. Numbers for dependencies count subtasks only.

**Why**: the judge counts batches only, and its dependencies can name nothing else. Tried: 4 plain tests of 25 points, half right, gave 50 of 100; plain tests beside a subtask that needs another scored right.

An each-test group stays as subtasks when its needs, after groups worth nothing are left out, are not empty, or when another group names it.

**Rejected**: one subtask per group with points per test, which the judge does not have.

## R2. All or nothing

**Decision**: the problem's "partial" switch. Tests are single tests of 1 point either way.

**Why**: the bridge gives 0 unless everything is right, and the judge stops at the first wrong test when partial is off. So this costs no more judging than the one subtask of today.

A checker that calls `quitp` or `_points` may give more than 1 for such a test, which the judge ends with an error. The import looks for these words in the checker and notes it (`checker_points`).

## R3. Decimal points

**Decision**: `judge_problemtestcase.points` becomes `DOUBLE NULL`; the model holds `*float64`.

**Why**: everything after it already holds doubles (`judge_submissiontestcase.points`, `total`, `case_points`, `case_total`, the judge). Tried: 2.5, 0.25, 33.33 and 0.001 in one problem. Sums show binary rests (36.080999999999996), so pages show at most three decimals. Full marks stay exact, because points and total add the same numbers in the same order.

Whole doubles are written to JSON and to the judge's file without a decimal point, so nothing changes for existing problems.

## R4. Widening the column by itself

**Decision**: at the start, on MariaDB only: read the type; if it is not double, take a named lock (`GET_LOCK`, 60 s) on one connection, read the type again, `ALTER TABLE judge_problemtestcase MODIFY points DOUBLE NULL`, read it once more. Stop the server on an error.

**Why**: the API already changes its own tables at each start with the same account, so the right exists. Tried on a copy of the table with 202 rows, 100 without points and one of 123456789012: count, sum and empty values were the same after it. Doubles hold whole numbers exactly up to 2^53. `lock_wait_timeout` of 30 s keeps a long reader from blocking the site.

An older version reads whole doubles without trouble and fails on decimals; see Release in the plan.

## R5. Interactor and checker

**Decision**: set both. Codes `interactor_and_checker` and its note go. If the checker is not C++ testlib, the interactor decides and a note says so (`checker_not_run`).

**Why**: the judge runs a checker other than "standard" after an interactor that passes, on what the interactor wrote. Tried with an interactor that always passes: wrong output WA, right output AC; today the wrong one is accepted.

## R6. Header files

**Decision**: read `#include "…"` in the program and its headers, outside comments; look beside the including file, then among the package's resources by name. Store them beside the program. Their names go into the saved arguments as `"headers": ["common.h"]`; `Grading.keys` turns program and headers into the judge's `files` list and keeps `headers` out of the arguments.

- `testlib.h` is skipped: the judge has 0.9.41 in `/usr/include`. All real packages carry their own.
- Quoted names of standard headers (`bits/stdc++.h`, `iostream`, `windows.h` and so on) are skipped.
- The judge puts all files into one folder by their last name. So an include with a folder in it, two headers with one name, and an included `.cpp` are refused with the name.
- A missing header inside `#if`/`#ifdef`/`#ifndef` gives a note, not a refusal. A file's own include guard (an `#ifndef X` followed by `#define X`) does not count as a condition.
- At most 20 headers, 1 MiB together.

**Why**: the arguments are kept when grading is saved again, so the list survives without a new column (FR-011). When the program is replaced or removed, its headers go with it. Tried: with the header in `files` the solution is accepted, today IE.

**Rejected**: pasting headers into the program: line numbers in errors no longer fit, and the setter finds a file they did not write.

## R7. File input and output

**Decision**: the grader arguments that exist, `io_method`, `io_input_file`, `io_output_file`. An empty name is left out of the judge's file; now it would be written empty.

**Why**: the problem page already shows the names from the judge's file. Tried: a solution with both files is accepted, with the input file only too. A solution that uses standard input then fails with IR, as on Polygon. Names with a folder are refused. With an interactor the names are ignored, with a note.

## R8. Groups without points

**Decision**: each group with tests gets `100 / number of groups`, cut to a whole number, at least 1. Tests without a group count as one more group, all or nothing. An each-test group divides its share among its tests.

## R9. Pictures

**Decision**: the converter asks for an address per picture and writes `![](address)`, or the name as today. The importer finds the file beside the statement, adds `.png`, `.jpg`, `.jpeg`, `.gif`, `.webp` when the name has no ending, checks it like an upload by hand (type by content, 2 MB), stores it and remembers how to remove it. At most 50 per statement. The preview checks the same and stores nothing.

**Why**: one rule for pictures. `.eps` and `.pdf` cannot be shown on a page.

## R10. Notes of a suggestion

**Decision**: a note of a suggestion can carry a package message (code, arguments, text). Notes on the statement (from LaTeX, none) come from the server like the others; today the page adds them itself.

## R11. Scoring by hand

Points can be typed for a subtask only, when a zip is added. That field takes decimals. Editing the points of a single test by hand does not exist today and is not part of this.
