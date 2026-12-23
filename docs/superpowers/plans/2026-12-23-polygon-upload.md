# Import a Polygon package on the website: Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A setter uploads a full Polygon package on the admin Problems page, checks a preview, and gets a complete hidden problem.

**Architecture:** `claoj/polygon` reads an unpacked package and decides subtasks; it knows nothing about the database or HTTP. `claoj/api/v2/admin/polygon_import.go` joins the uploaded slices on disk, answers the preview, and creates the problem with full cleanup on failure. One new web page calls three endpoints.

**Tech Stack:** Go, gin, gorm, testify; Next.js, react-query, next-intl, jest. No new dependency.

**Spec:** `docs/superpowers/specs/2026-12-23-polygon-upload-design.md`

## Global Constraints

- Work in `D:\Coding\CLAOJ\OJ-v2-mcp`, branch `feat/polygon-upload`. Never touch the other checkouts. Never push or merge without being asked: a push to `main` deploys.
- No program from a package runs during an import.
- Limits: slice 8 MiB, 128 slices, 512 MiB unpacked, 20,000 entries, code `^[A-Za-z0-9][A-Za-z0-9_.-]{0,31}$`, name at most 100 characters.
- Permission on all three endpoints: `judge.add_problem` **and** one of `judge.edit_own_problem`, `judge.edit_all_problem`.
- The problem is always created with `is_public` false and the caller as an author.
- A failed import leaves no row, file, folder or stored PDF, and never removes something it did not make.
- All page text, every warning and every refusal in the spec exists in `en.json` and `vi.json`.
- Commits end with `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`.

## Review Focus

1. A double click on Create, or two people using one code: one import wins, the other is refused, and the loser's cleanup must not touch the winner's files (Task 3).
2. The browser closes during Create: the import finishes or is fully removed, including the stored PDF (Task 3).
3. A package made on Windows: test files with CRLF are stored with LF (Task 3).
4. A *standard* package, by far the likeliest wrong upload: refused at the preview with "download the full package" (Task 2).
5. A code that differs from an existing one only by upper or lower case: refused, nothing changed (Task 3).

---

### Task 1: The package reader

**Files:**
- Create: `claoj/polygon/unpack.go`, `claoj/polygon/read.go`, `claoj/polygon/message.go`
- Test: `claoj/polygon/unpack_test.go`, `claoj/polygon/read_test.go`

**Source:** `D:\Coding\CLAOJ\claoj-mcp\polygon.go` and `polygon_test.go` (up to `// --- the recipe ---`), with the helpers they use: `resolveInFolder` (`manifest.go`), `fileExists` (`recipe.go`), `languageOf` (`runner.go`), `firstRunes` (`client.go`), `listNumbers` (`upload.go`).

**Interfaces:**
- Produces:
  - `func Unpack(zipPath, dest string) error`
  - `func Read(dir string) (*Package, error)`
  - `Package` with the fields of `PolygonPackage` minus `Validator`, `MainSolution`, `Solutions`; `Unknown` becomes `Notes []Message`; `Statements []Statement{Language, Path string; PDF bool}`
  - `type Message struct { Code string; Args map[string]string; Text string }`, JSON names `code`, `args`, `text`; `Text` is English
  - `type Refusal struct{ Message }` with `Error() string` returning `Text`. Every error caused by the package is a `*Refusal`; disk errors are not.
- Message codes: `bad_package` (unreadable or unsafe zip, broken `problem.xml`; `Args["detail"]`), `not_polygon`, `many_problems`, `too_big`, `missing_file`, `interactor_not_cpp`, `checker_by_hand`, `interactor_and_checker`, `file_io`, `extra_testset`, `compiled_with`.

- [ ] **Step 1: Move the tests.** Port `TestReadPolygon`, `TestReadPolygonErrors`, `TestUnpackRefusesUnsafeZips`, `TestUnpackRefusesLinksAndBigPackages`, `TestUnpack`, `TestShownName`. Change them to: expect both statements, `{"english", …/problem.tex, false}` and `{"english", …/problem.pdf, true}`; and check errors with

```go
var refusal *Refusal
require.ErrorAs(t, err, &refusal)
require.Equal(t, tc.code, refusal.Code)
```

- [ ] **Step 2: Add `TestReadKeepsGoingWithoutAPDF`:** a PDF that `problem.xml` lists and the zip lacks is dropped from `Statements`, with no error. A solution or validator that is missing is no error either: the import does not use them.
- [ ] **Step 3: Run** `go test ./polygon/` in `claoj`. Expected: FAIL, undefined `Unpack`, `Read`.
- [ ] **Step 4: Port the code**, without solutions, validators and everything that runs programs. `maxPackageBytes` is `512 << 20`.
- [ ] **Step 5: Run** `go test ./polygon/ && go vet ./polygon/`. Expected: PASS.
- [ ] **Step 6: Commit** `feat(polygon): read a Polygon problem package`

### Task 2: Subtasks, dependencies and the statement

**Files:**
- Create: `claoj/polygon/plan.go`
- Test: `claoj/polygon/plan_test.go`

**Interfaces:**
- Consumes: `Package`, `Message`, `Refusal` from Task 1.
- Produces:
  - `type Subtask struct { Points int; Tests []int; Needs []int }`, JSON `points`, `tests`, `needs`. `Tests` holds positions in `Package.Tests`; `Needs` holds 1-based numbers of **earlier** subtasks.
  - `func (p *Package) Subtasks() ([]Subtask, []Message, error)`
  - `func (p *Package) Statement() (Statement, bool)`
- Message codes: `zero_points`, `empty_group`, `no_policy`, `points_differ`, `needs_left_out`, `needs_full`, `not_whole`, `groups_without_points`, `each_test_without_points`, `unknown_policy`, `unknown_group`, `circular`.

- [ ] **Step 1: Port `TestPolygonScoring`** as `TestSubtasks`, comparing `[]Subtask` and message codes.
- [ ] **Step 2: Write `TestSubtaskNeeds`:**

| Groups (points, needs) | Expected |
|---|---|
| a(30), b(70, needs a) | `Needs` of the second is `[1]` |
| b(70, needs a) listed before a(30) | order a, b; `Needs` `[1]` |
| a(30, needs b), b(70, needs a) | refusal `circular` |
| a(30, needs a) | refusal `circular` |
| samples(0), a(100, needs samples) | one subtask, no needs, messages `zero_points` and `needs_left_out` |
| s(0, needs a), a(30), b(70, needs s) | b needs a: a left-out group passes its own needs on |
| e with `each-test` and tests of 10 and 20, b(70, needs e) | b is subtask 3, `Needs` `[1, 2]` |
| a(100, needs "x"), no group x | refusal `unknown_group` |

  Groups without needs keep the order they have today.
- [ ] **Step 3: Write `TestMissingFilesAreRefused`:** a test without its input, and one without its answer, both give `needs_full` with the test numbers in `Args["tests"]`. A missing file of a left-out 0-point test is not refused.
- [ ] **Step 4: Write `TestStatement`:** Vietnamese PDF before English PDF before the first PDF; any PDF before any LaTeX; LaTeX in the same language order; none gives false.
- [ ] **Step 5: Run** `go test ./polygon/`. Expected: FAIL, undefined `Subtasks`.
- [ ] **Step 6: Implement.** Start from `scoring()`. Order with a stable topological sort: repeatedly take the first group in list order whose needs are all placed; if none can be taken, `circular`.
- [ ] **Step 7: Run** `go test ./polygon/`. Expected: PASS.
- [ ] **Step 8: Commit** `feat(polygon): subtasks with dependencies, and the statement`

### Task 3: Create the problem, or nothing

**Files:**
- Create: `claoj/api/v2/admin/polygon_import.go`
- Modify: `claoj/api/v2/admin/problem_data_pdf.go` (move the storing part into a shared function), `claoj/problemdata/write.go`
- Test: `claoj/api/v2/admin/polygon_import_test.go`

**Interfaces:**
- Consumes: Tasks 1 and 2; `problem.CreateProblem`, `problem.DeleteProblem`; `problemdata.SaveFile`, `problemdata.SetGrading`; `syncJudgeData`.
- Produces:
  - `type importOptions struct { Code, Name string; Points float64; GroupID uint; AllowedLangIDs []uint; AuthorID uint }`
  - `func importPolygon(ctx context.Context, dir string, pkg *polygon.Package, opt importOptions) error`
  - `func storePDF(ctx context.Context, problem *models.Problem, f io.ReadSeeker) error`, used by `AdminProblemPdfUpload` too, with its behaviour unchanged
  - `func problemdata.Claim(code string) error`: makes the judge folder with `os.Mkdir`, so an existing one is an error matching `os.ErrExist`
  - `func problemdata.Remove(code string) error`: removes that folder
  - errors `errCodeTaken`, `errFilesExist`, `errBadOptions`

Order of work, each step undone in reverse on any error or panic:

1. Check the options and that no problem has the code (the column ignores case).
2. Claim `data/problems/<code>` with `os.Mkdir`, then `problemdata.Claim`. Existing: `errFilesExist`. **Only folders claimed here are ever removed.** This is also what stops a double click.
3. `CreateProblem` with an empty description, or the LaTeX source when there is no PDF. Only after it succeeds may cleanup call `DeleteProblem`.
4. In one transaction: the `ProblemData` row, and per subtask an `S` row (points, `BatchDependencies` like `1,2`), its `C` rows, an `E` row. Files are `<n>.in` and `<n>.out` from 1, with CRLF turned into LF, copied one at a time.
5. Checker or interactor with `SaveFile`; `syncJudgeData`; `SetGrading`. Unlike a normal upload, a failed sync fails the import.
6. The PDF. Cleanup uses `context.WithoutCancel(ctx)`, so a closed browser cannot stop it.

- [ ] **Step 1: Write `TestImportPolygon`** with a two-subtask package, a dependency, CRLF tests and a testlib checker. Assert: hidden, partial, the author, 1.5 s and 262144 KB; row types `S C E S C E` with the second `S` having `BatchDependencies` `"1"`; `init.yml` with `dependencies: [1]` and the checker `{name: bridged, args: {type: testlib, lang: CPP17, files: check.cpp}}`; LF in the archive's files; `pdf_url` set.
- [ ] **Step 2: Write `TestImportPolygonOtherKinds`:** an interactor gives the `interactive` key; no checker gives `standard`; LaTeX only gives a description equal to the source; one subtask gives `partial` false.
- [ ] **Step 3: Write `TestImportPolygonLeavesNothing`:** make each of steps 2 to 6 fail (a file in the way, an unknown group id, a missing test file on disk, an unwritable judge folder, a broken PDF, a cancelled context). After each: no problem, data or test case row, and neither folder.
- [ ] **Step 4: Write `TestImportPolygonNeverTouchesOthers`:** an existing problem `abc` and an import as `ABC` gives `errCodeTaken`; a leftover `data/problems/<code>` or judge folder with a file gives `errFilesExist` and the file is still there; of two imports of one code at the same time exactly one succeeds and its files are complete.
- [ ] **Step 5: Run** `go test ./api/v2/admin/ -run ImportPolygon`. Expected: FAIL, undefined `importPolygon`.
- [ ] **Step 6: Implement.**
- [ ] **Step 7: Run** `go test ./api/v2/admin/ ./problemdata/ ./service/problem/`. Expected: PASS, with the existing PDF tests unchanged.
- [ ] **Step 8: Commit** `feat(problems): create a problem from a Polygon package`

### Task 4: The endpoints

**Files:**
- Modify: `claoj/api/v2/admin/polygon_import.go`, `claoj/api/v2/admin/problem_data_chunk.go`, `claoj/api/router.go` (editor group), `docs/openapi/openapi.yaml`
- Test: `claoj/api/v2/admin/polygon_import_test.go`, `claoj/integration/polygon_import_authz_test.go`

**Interfaces:**
- Consumes: Task 3.
- Produces, under `/api/v2/admin/problems/import-polygon`:
  - `POST /chunk`: form `upload_id`, `index`, `chunk` → `{"received": n}`
  - `POST /preview`: `{"upload_id", "chunks"}` → `{"short_name", "name", "time_limit", "memory_limit", "tests", "subtasks": [{"points", "tests", "needs"}], "checker": "testlib"|"standard"|"interactive", "statement": {"kind": "pdf"|"latex"|"none", "language"}, "notes": [Message]}`; here a subtask's `tests` is a count
  - `POST ""`: `{"upload_id", "chunks", "code", "name", "points", "group_id", "allowed_lang_ids"}` → `{"success": true, "problem": {"code"}}`
  - A refusal: 400 `{"error": <text>, "code", "args"}`. Also codes `upload_missing` (400), `code_taken`, `files_exist` (409), `bad_code`, `no_language` (400).
  - `func saveChunk(c *gin.Context, owner string)` and `func joinChunks(owner, id string, n int) (path string, err error)`, which joins on disk; the existing upload uses `saveChunk` too

An import's slices belong to owner `polygon-<user id>`, so nobody can name another user's upload. The zip is unpacked into `os.MkdirTemp(chunkRoot(), "polygon-")` and removed when the request ends; the existing sweep catches what a crash leaves. Slices are removed only after a successful create.

- [ ] **Step 1: Write `TestPolygonEndpoints`:** three slices, a preview with the exact JSON, no rows or problem folders after it; then a create, and the slices are gone. A standard package gives 400 with `needs_full`. A missing slice, and a preview by another user, give `upload_missing`. No languages, or only unknown ids, give `no_language`.
- [ ] **Step 2: Write `TestPolygonImportAuthz`** through the real guards: 403 on all three with only `add_problem`, with only `edit_own_problem`, and with neither; 200 for `/chunk` with both and for a superuser.
- [ ] **Step 3: Run** both. Expected: FAIL, 404.
- [ ] **Step 4: Implement,** with routes using `auth.RequirePerm("judge.add_problem"), auth.RequireAnyPerm("judge.edit_own_problem", "judge.edit_all_problem")`.
- [ ] **Step 5: Describe the three actions in `openapi.yaml`** (`adminPolygonChunk`, `adminPolygonPreview`, `adminPolygonImport`), tag `Editor-Problems`.
- [ ] **Step 6: Run** `go vet ./... && go test ./...`. Expected: PASS, including `TestOpenAPIMatchesRoutes`.
- [ ] **Step 7: Commit** `feat(api): preview and import a Polygon package`

### Task 5: The page

**Files:**
- Create: `claoj-web/src/app/[locale]/admin/problems/import/page.tsx`
- Modify: `claoj-web/src/lib/adminApi.ts`, `claoj-web/src/app/[locale]/admin/problems/page.tsx`, `claoj-web/src/app/[locale]/admin/AdminShell.tsx`, `claoj-web/src/i18n/en.json`, `claoj-web/src/i18n/vi.json`
- Test: `claoj-web/src/__tests__/app/adminPolygonImport.test.tsx`

**Interfaces:**
- Consumes: Task 4's endpoints.
- Produces: `adminPolygonApi.upload(file, onProgress) => Promise<{upload_id, chunks}>`, `.preview(upload)`, `.create(upload, options)`. The slice loop in `adminProblemDataApi.upload` moves into `uploadSlices(url, file, onProgress)`, used by both.

- [ ] **Step 1: Write the test:**
  - choosing a zip uploads it and shows the name, limits, subtasks with needs, checker, statement and notes
  - the code starts as `short_name` with characters the code cannot hold replaced by `_`; points start empty
  - Create is disabled without points or a language, and while it runs
  - it sends exactly the chosen values and then goes to `/admin/problems/<code>/edit`
  - a refusal shows the translated text for its `code`; an unknown `code` shows the server's `error`
  - `code_taken` keeps the preview and the typed values
- [ ] **Step 2: Test the button:** shown with `add_problem` and an edit right, hidden with only one. In `AdminShell`, someone who can only suggest problems cannot open `/admin/problems/import`, like `/admin/problems/create`.
- [ ] **Step 3: Run** `npx jest adminPolygonImport`. Expected: FAIL, page not found.
- [ ] **Step 4: Implement** with the form controls the create page uses: `TagSelect` for languages, the group select, `Link`, `toast`. Progress and errors are announced to screen readers. Texts go under `Admin.polygonImport`, with `notes.<code>` for every message code of Tasks 1, 2 and 4.
- [ ] **Step 5: Run** `npx jest && npx tsc --noEmit && npm run i18n:check && npm run i18n:usage && npm run ui:check && npm run build`. Expected: all pass.
- [ ] **Step 6: Commit** `feat(web): import a Polygon package on the admin Problems page`

### Task 6: Prove it with a real judge and a real package

**Files:**
- Modify: `docs/deployment.md` (limits, and where unfinished uploads live)

- [ ] **Step 1: Run the site locally** with MariaDB and one judge, on test data and test accounts only. Never against claoj.edu.vn.
- [ ] **Step 2: Import a made-up full package** in the browser: two subtasks with a dependency, a testlib checker, a PDF. A correct solution gets full points. One that fails subtask 1 gets 0, with subtask 2 skipped. Check the page on a phone width and in Vietnamese.
- [ ] **Step 3: Import a package of about 300 MB.** Record the time of preview and create, and the backend's memory. Each must stay under 60 s, because the proxy cuts a request at 100 s.
- [ ] **Step 4: Import the user's real full package** and submit its main solution. Expected: accepted. Compare limits, subtasks and checker with Polygon. **Without this package the work is not merged:** report it as waiting for the user.
- [ ] **Step 5: If the real `problem.xml` differs** from what the reader expects, fix it test-first, and list the same fix for the MCP's copy.
- [ ] **Step 6: Commit** `docs: Polygon import limits`
