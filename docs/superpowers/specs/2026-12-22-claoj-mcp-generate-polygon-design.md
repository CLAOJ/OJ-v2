# claoj-mcp: generate tests and import Polygon packages

Approved by the user in chat on 2026-12-22. Extends `2026-12-22-claoj-mcp-design.md`.

## Why

Making good tests, and getting them onto CLAOJ, is what costs problem setters most. Today the
assistant must generate tests in its own terminal, which apps without one do not have, and a
Codeforces Polygon package cannot be used at all.

## Goals

- `generate_tests`: from local programs and a recipe to a checked folder that `upload_tests` accepts.
- `import_polygon`: from a downloaded package zip to the same kind of folder, plus everything needed
  to create the problem: limits, checker or interactor, statement, solutions with expected verdicts.
- Both work in every MCP client, on Windows, macOS and Linux.

## Non-goals

- Connecting to Polygon with API keys; importing on the website; running programs on CLAOJ.
- A sandbox for local programs, or installing compilers.
- Converting LaTeX in code. The assistant converts the statement and the user reviews it.

## Constraints

- Local programs run with the setter's own rights. The first call runs nothing: it lists every
  program and gives a one-time confirm code that covers the contents of every file involved.
- `CLAOJ_TOKEN` is never in the environment of a local program.
- Files are read and written only inside `CLAOJ_DIR`, and nothing existing is overwritten.
- Neither tool contacts CLAOJ. Writes keep going through `change` and `upload_tests`, with their
  existing checks and the client's own ask setting.
- Doubt is an error or a listed item, never a guess: a silently wrong test set is the worst outcome.
- Any failure leaves no output folder, and names the test and the program that failed.

## Approaches

- **A. Tools inside the MCP (chosen).** Work in every client, repeatable, testable.
- B. A guide for the assistant's terminal. Almost no code, but useless in apps without a terminal.
- C. Direct Polygon connection, or import on the website. More convenient, but needs Polygon keys or
  a much bigger build. Either can come later.

## generate_tests

The recipe is `gen.json` in a folder of programs:

```json
{
  "validator": "val.cpp", "solution": "ok.cpp", "brute": "brute.py", "checker": "check.cpp",
  "time_limit_seconds": 10,
  "subtasks": [
    {"points": 30, "brute": true, "tests": [
      {"file": "hand/1.in"}, {"cmd": "gen 5 {i}", "from": 1, "to": 10}]},
    {"points": 70, "tests": [{"cmd": "gen 100000 {i}", "from": 1, "to": 15}]}
  ]
}
```

Only `solution` and `subtasks` are required. The first word of `cmd` names any
program in the recipe folder (`gen` is `gen.cpp` or `gen.py`); its standard output is the input. For each test: make the input, validate it, run the solution for the
answer, and in subtasks with `"brute": true` run the slow solution and compare, with the testlib
checker when one is given and token by token otherwise.

C++ is compiled with `CLAOJ_CXX`, else `g++`, else `clang++`; Python runs with `python3`, else
`python`. A missing compiler is reported in the first call, with what to install.

## import_polygon

| Package | Result |
|---|---|
| groups with `complete-group` | one subtask each, with the group's points or the sum of its tests' |
| groups with `each-test`, or points without groups | one subtask per test, with its points |
| no groups and no points | one all-or-nothing subtask of 100 points |
| tests worth 0 points when others have points | left out and listed |
| test files not in the package | made with the package's generators and main solution |
| testlib checker | `bridged`, `{"type":"testlib","lang":"CPP17"}` |
| interactor | grader `interactive`, `{"type":"testlib","lang":"CPP17"}` |
| time and memory limits | seconds and KB |
| statement | the source file, for the assistant to convert |
| solutions | a ready `check_solutions` list; tags that name no single verdict are listed |
| group dependencies, file input/output, non-whole points | listed; non-whole points stop the import |

CLAOJ's API can only read batch dependencies, so they cannot be carried over.

The result ends with the exact next calls: `change` to create the hidden problem, `change` for the
checker, `upload_tests`, `check_solutions`. A package that needs no program run needs no confirm code.

An interactive problem without answer files, or a test made with `from-file`, needs Polygon's full
package; the error says so.

## Also in this work

The two problems the pre-merge review found, which must be fixed before the first release: a missing
test file hides later backup failures and the preview understates what is lost; `\??\` paths pass the
network path check.

## Known risk

Polygon's documentation could not be read (403), so the `problem.xml` format here is from memory.
The import is not released before it has run on a real package from the user.

## Left to the builder

File layout, message wording, and helper names not fixed by the plan.
