# Import a Polygon package on the website

Status: approved by the user in chat on 2026-12-23. "Upload a package" was
chosen over "connect to Polygon" the same day. The MCP's `import_polygon` stays as it is.

## Why

A setter with a problem on Codeforces Polygon must today copy limits, tests, checker and subtasks by
hand, or install the MCP. The admin dashboard has nothing for Polygon.

## Goal

A setter uploads one full package zip, checks a preview, and gets a **hidden** problem with its
tests, subtasks, checker or interactor, limits and statement.

## Non-goals

- A Polygon account, API key or settings page.
- Running any program from the package during the import. Packages without their test files are refused.
- Updating a problem that already exists, contest packages, and submitting the package's solutions.
- Copying the pictures of a LaTeX statement. Setting up file input/output or signature graders.

## What the setter sees

**Import from Polygon** sits beside **Create** on the admin Problems page and opens
`/admin/problems/import`:

```
1  Package   [ choose the full package .zip ]          uploading 62%

2  Check     Domino tiling   from "domino-tiling"
             1 s, 256 MB    42 tests    checker: testlib (check.cpp)    statement: PDF, english
             Subtask   Points   Tests   Needs
             1         30       12      -
             2         70       28      1
             Look at these:
             - tests 1, 2: worth 0 points, left out

             Code [domino_tiling]  Name [Domino tiling]  Points [    ]
             Group [v]             Languages [v]

3            [ Create hidden problem ]
```

- Code and name start with the package's values. Points start empty. At least one language is
  required, because CLAOJ refuses every submission to a problem without any.
- After creating, the setter lands on the problem's edit page. Publishing stays a separate step there.
- A package that cannot be imported shows the reason and what to do on Polygon. Nothing is created.
- All text is in English and Vietnamese.

## Approaches

- **A. Read the package on the server (chosen).** One Go reader, already written and tested for the
  MCP, and one request that either makes the whole problem or nothing.
- B. Read it in the browser and call today's endpoints. No new endpoints, but a second reader in
  TypeScript, and a lost connection leaves a half-made problem.
- C. Connect to Polygon with an API key. No download step, but a secret to store. Can be added on top
  of A later.

## Server

| Request (under `/api/v2/admin/problems/import-polygon`) | Does |
|---|---|
| `POST /chunk` | stores one slice, with the same limits as today's test data upload |
| `POST /preview` | reads the package and answers with the preview; changes nothing |
| `POST` | reads the package again and creates the problem from `code`, `name`, `points`, `group_id`, `allowed_lang_ids` |

- All three need `judge.add_problem` **and** `judge.edit_own_problem` or `judge.edit_all_problem`: an
  import uploads a checker, which today needs the right to edit the problem. The button is hidden
  without them.
- An upload belongs to the user who sent it. It is removed after a successful create; the existing
  sweep, which runs on later uploads, drops ones older than a day.
- The package reader is copied from the MCP's `polygon.go` into a new package, `claoj/polygon`, with
  its tests and without the parts that run programs. The MCP is a separate module in another
  repository, so the two copies are kept apart on purpose.
- The upload is joined into a file on disk and test files are copied one at a time, so a big package
  is never held in memory. Limits: 512 MiB unpacked (today's limit for test data), 20,000 entries.
- Every entry name is checked before anything is written: no absolute paths, `..`, links or special files.
- The new endpoints go into `docs/openapi/openapi.yaml`.

## What becomes what

| Package | CLAOJ |
|---|---|
| time and memory limits | seconds and KB |
| group with `complete-group` | one subtask, with the group's points or the sum of its tests' |
| group with `each-test`, or points without groups | one subtask per test |
| no groups and no points | one all-or-nothing subtask of 100 points |
| group dependencies | subtask dependencies; needed groups are placed first |
| tests worth 0 points when others have points | left out and listed, also as a dependency |
| testlib checker | custom checker, `{"type":"testlib","lang":"CPP17"}` |
| no checker, or one that is not C++ testlib | the standard checker, with a warning to set it by hand |
| C++ testlib interactor | interactive grader, same arguments |
| PDF statement | the problem's PDF: Vietnamese, else English, else the first |
| no PDF, LaTeX only | the LaTeX converted to Markdown as a draft description, with its example files and a warning; a picture or unknown command stays visible in the text (added on 2026-12-23 after a real package had no PDF) |
| more than one subtask | partial scoring on |
| test files with Windows line endings | stored with LF, as the MCP does |

Refused with a reason: a missing input or answer file (the message says to download the **full**
package), points that are not whole numbers, groups without any points, an unknown points policy, a
circular dependency, an interactor that is not C++, more than one problem in the zip.

Shown as warnings: file input/output, extra files that must be compiled with solutions, extra testsets.

Carrying dependencies over is new: the MCP cannot, because the public API only reads them. The judge
already honours them.

## Nothing half-made

- The code uses letters, digits, `_`, `-` and `.`, is at most 32 characters, and starts with a letter
  or digit. A code already in use is refused.
- Deleting a problem leaves its files on disk today. An import is refused when files for that code
  already exist, so it never mixes with or overwrites old data.
- If any step fails, including publishing to the judges, the import removes the problem, its rows, its
  stored PDF and the folders it made, and says what failed. A failed cleanup is logged.

## Tests

- The reader's existing tests move with it. New ones cover dependencies (order, a circular one, one on
  a left-out group, one on an `each-test` group) and choosing the statement.
- The endpoints: a preview changes nothing; a create gives the expected rows, `init.yml` and archive;
  a failure at each step leaves nothing; another user's upload and a user without the rights are
  refused; existing files for the code are refused.
- The page: upload, preview, warnings, a refused package, and create.

## Known risk

Polygon's documentation could not be read, so the `problem.xml` format is from memory, and so is the
place where a package keeps its PDF statement. **Before this goes live, one real full package must be
imported on a local copy and a correct solution must be accepted there.** The user has to supply the
package.

## Left to the builder

File layout, message wording, and helper names.
