# claoj-mcp Generate and Polygon Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Setters can generate checked test sets and import Codeforces Polygon packages from any MCP client.

**Architecture:** A small runner compiles and runs local programs. `generate_tests` drives it from a recipe and writes a normal test folder. `import_polygon` turns a package into the same folder, using the same generator for tests the package lacks. Neither contacts CLAOJ.

**Tech Stack:** Go 1.25 standard library, existing `go-sdk` v1.9.1 and `testify`. No new dependency.

**Spec:** `docs/superpowers/specs/2026-12-22-claoj-mcp-generate-polygon-design.md`

## Global Constraints

- All code in `claoj-mcp/`, package `main`. No backend, web, judge or `ci-cd.yml` change.
- Every user-supplied path goes through `Sandbox.Resolve` or `resolveInFolder`.
- `CLAOJ_TOKEN` is never in a child process's environment.
- No program runs before a valid confirm code; the code covers the bytes of every file involved.
- Output folders must not exist beforehand. They are built beside the target and renamed at the end; a failure leaves none.
- Every produced folder must pass `LoadPackage` before the tool reports success.
- Tests that need `g++` or Python call `t.Skip` when it is missing; CI on Ubuntu has both.
- Keep each test under a few seconds. Never contact claoj.edu.vn. Never push.
- Commits end with `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`.
- Run: `cd claoj-mcp && gofmt -l . && go vet ./... && go test ./...`; Linux with C++: `docker exec -w /src/claoj-mcp claoj-mcp-gotest go test ./...`.

## Review Focus

- A generator that loops forever or prints without end: stopped at the limit, named, no folder left (Task 2).
- A solution that crashes, or prints nothing, on one test: the run stops and names it (Tasks 2, 3).
- Windows line endings: a testlib validator accepts the input, and stored files use LF (Tasks 2, 3).
- A hostile package zip (`../x`, `C:x`, a huge entry, a symlink): refused, nothing written outside (Task 4).
- A program edited between the preview and the confirm: the code is refused (Tasks 3, 5).

---

### Task 1: The two review fixes

**Files:** Modify `backup.go` (`writeBackup`), `upload.go` (`preview`), `files.go` (`isRemotePath`). Tests in `upload_test.go`, `files_test.go`.

- [ ] **Step 1: Failing tests**
  - `TestStaleMarkerStopsOnAnotherFailureAfterAMissingFile`: marked folder, replace, row 1's output missing from the archive and a later row with no input file. Assert the call fails and the fake site received no delete.
  - `TestStaleMarkerPreviewSaysAllTestsMayBeLost`: the preview contains `ALL tests now on CLAOJ are deleted without a backup` and does not contain `the rows are backed up to claoj-backups/ before that`.
  - `TestAppendingTheMarkedFolderHasNoDeleteWarning`: append mode; the preview does not contain `without a backup`.
  - Extend `TestSandboxRefusesRemotePaths` with `\??\UNC\host\share`, `/??/UNC/host/share`, `\??\C:\x`.
- [ ] **Step 2:** Run them; expect four failures.
- [ ] **Step 3: Implement**
  - `writeBackup`: remember the first `missingFromArchive`, keep checking every row, return any other error at once, return the remembered one at the end.
  - `preview`: only for replace with existing rows, print either the marked line, `If any test file is missing from CLAOJ's archive, ALL tests now on CLAOJ are deleted without a backup.`, or the existing backup line.
  - `isRemotePath`: also true when the path starts with a separator followed by `??`.
- [ ] **Step 4:** Full module tests pass. **Step 5:** Commit `fix(mcp): check every row before going on without a backup`.

### Task 2: Runner

**Files:** Create `runner.go`, `runner_test.go`.

**Interfaces — Produces:**

```go
// Program is one local source file, ready to run after Build.
type Program struct { Source string; argv []string; cpp bool }
type Runner struct { workDir string; limit time.Duration; maxOutput int64 }

func NewRunner(workDir string, limit time.Duration) *Runner
func (r *Runner) Missing(sources []string) []string                          // tools to install, for the preview
func (r *Runner) Build(ctx context.Context, source string) (*Program, error) // compiles C++ once per source
func (r *Runner) Run(ctx context.Context, p *Program, args []string, stdin []byte) (stdout []byte, err error)
type RunError struct { Program string; TimedOut, TooMuchOutput bool; ExitCode int; Stderr string }
func splitCommand(cmd string) ([]string, error) // spaces and "double quotes"; no shell
```

- [ ] **Step 1: Failing tests** (Python programs unless noted)
  - `TestRunPassesArgsAndStdin`; `TestRunStopsALoop` with a 300 ms limit, asserts `TimedOut` and under 3 s; `TestRunStopsEndlessOutput` asserts `TooMuchOutput`; `TestRunReportsACrash` asserts exit code and the stderr text.
  - `TestChildDoesNotSeeTheToken`: `t.Setenv("CLAOJ_TOKEN","secret")`; the program prints its environment; assert no `secret`.
  - `TestRunCpp`: builds and runs C++. `TestBuildShowsCompilerErrors`: the error has the compiler's text, at most 2 KB.
  - `TestSplitCommand`: `gen 5 "a b"` gives three parts; an open quote is an error.
  - `TestRunnerRefusesOtherLanguages`: `gen.java` gives an error naming `.cpp` and `.py`.
- [ ] **Step 2:** Run; expect a build failure.
- [ ] **Step 3: Implement**
  - `exec.CommandContext`, never a shell; `cmd.WaitDelay` 2 s; working folder is `workDir`; environment is `os.Environ()` without `CLAOJ_TOKEN`.
  - C++: `CLAOJ_CXX`, `g++`, `clang++`; flags `-O2 -std=c++17 -I <source folder>`; compile limit 60 s. Extensions `.cpp .cc .cxx`.
  - `maxOutput` 256 MiB; stderr kept to 4 KB. On Windows, stdin for C++ programs gets CRLF line endings, because testlib validators expect them there.
- [ ] **Step 4:** Tests pass locally and in the container. **Step 5:** Commit `feat(mcp): run local generators and solutions`.

### Task 3: generate_tests

**Files:** Create `generate.go`, `generate_test.go`. Modify `tools_general.go` (register, instructions), and the tool-count test.

**Interfaces**
- Consumes: Task 2; `fingerprint`, `Confirmer`, `Sandbox`, `Manifest`, `LoadPackage`, `fixCRLF`.
- Produces:

```go
const toolGenerateTests = "generate_tests"
type Recipe struct { Validator, Solution, Brute, Checker string; TimeLimitSeconds float64; Subtasks []RecipeSubtask } // snake_case JSON, unknown fields refused
type RecipeSubtask struct { Points int; Pretest, Brute bool; Tests []RecipeTest }
type RecipeTest struct { File, Cmd string; From, To int; Answer string } // exactly one of File and Cmd; Answer is set by import only (json:"-")
type generateInput struct { Folder, Out, Confirm string } // Folder holds gen.json
func loadRecipe(folder string) (Recipe, error)
func (r Recipe) sources(folder string) ([]string, error)  // every program and local header (.h, .hpp), sorted
func generate(ctx context.Context, files *Sandbox, folder string, r Recipe, out string) (summary string, err error)
```

- [ ] **Step 1: Failing tests**
  - `TestGenerateTestsEndToEnd`: Python recipe, two subtasks, one hand file and `{i}` from 1 to 3. The first call returns a code and leaves no `out`; the second gives a folder `LoadPackage` accepts with 1+3 cases, the right answers and LF only.
  - `TestGenerateStopsWhenBruteDisagrees`: the error names subtask, test, command and both answers (200 characters each); no `out`; the input is in `<out>.failed.in`.
  - `TestGenerateStopsWhenTheValidatorRefuses`; `TestGenerateStopsWhenTheSolutionCrashes`; `TestGenerateStopsOnAnEmptyInput`.
  - `TestGenerateRefusesAnEditedProgram`: edit the generator, then an edited `.h`, after the preview; both confirms fail.
  - `TestGenerateRefusesAnExistingOut`, and one outside `CLAOJ_DIR`.
  - `TestRecipeErrors` (table): unknown field; no solution; neither or both of file and cmd; `to` below `from`; `{i}` without a range; more than 2000 tests; `brute: true` without a brute program; points below 1; a time limit outside 0 to 60; a program not in the folder.
  - `TestGenerateUsesTheChecker` (C++, a tiny checker using exit codes): two different valid answers pass.
- [ ] **Step 2:** Run; expect a build failure.
- [ ] **Step 3: Implement.** Default limit 10 s. Checker arguments are `input output answer`; exit 0 is right, 1 and 2 are wrong, anything else is a checker failure. The preview lists the programs, the number of tests per subtask, missing compilers (then no code is issued), and `These programs run on this computer with your own access.` Set `ReadOnlyHint` false and `DestructiveHint` false.
- [ ] **Step 4:** All module tests pass, locally and in the container. **Step 5:** Commit `feat(mcp): generate_tests`.

### Task 4: Read a Polygon package

**Files:** Create `polygon.go`, `polygon_test.go`.

**Interfaces — Produces:**

```go
type PolygonPackage struct {
	ShortName string; Names map[string]string
	TimeLimitMS int; MemoryLimitBytes int64
	InputFile, OutputFile string
	Tests []PolygonTest; Groups []PolygonGroup
	Checker, Interactor, Validator, MainSolution string // paths in the package
	Statements []PolygonStatement; Solutions []PolygonSolution
	Unknown []string // things seen that are not carried over
}
type PolygonTest struct { Index int; Manual bool; Cmd, FromFile, Group string; Points float64; Sample bool; Input, Answer string } // Input and Answer are empty when not in the package
type PolygonGroup struct { Name, Policy string; Points float64; DependsOn []string }
type PolygonStatement struct { Language, Path string }
type PolygonSolution struct { Path, Type, Tag string }
func unpackPackage(zipPath, dest string) error
func readPolygon(dir string) (*PolygonPackage, error)
func (p *PolygonPackage) recipe() (Recipe, []string, error) // the recipe and the notes to show
```

- [ ] **Step 1: Failing tests**
  - `TestReadPolygon`: a hand-written `problem.xml` with every field above gives exactly the expected struct.
  - `TestPolygonRecipe` (table): one case for each row of the spec's import table that concerns tests, groups and points. Dependencies are in the notes; points of 2.5 are an error naming the test.
  - `TestUnpackRefusesUnsafeZips`: `../x`, `/x`, `C:x`, `a\..\..\x`, a symlink entry, two names equal when lower-cased, over 1 GiB declared or read (shrunk by a variable), over 20000 entries. Nothing exists outside `dest`.
  - `TestReadPolygonErrors`: no `problem.xml`; no testset called `tests`; a missing time limit; a manual test whose file is absent.
- [ ] **Step 2:** Run; expect a build failure.
- [ ] **Step 3: Implement** with `encoding/xml`. Map Go's `%d` patterns by hand: only `%d` and `%0Nd` are accepted. The `problem.xml` may sit in one top-level folder. An empty `Policy` counts as `complete-group`, with a note.
- [ ] **Step 4:** Tests pass. **Step 5:** Commit `feat(mcp): read Polygon packages`.

### Task 5: import_polygon

**Files:** Create `import_polygon.go`, `import_polygon_test.go`. Modify `tools_general.go` and the tool-count test.

**Interfaces**
- Consumes: Tasks 3 and 4.
- Produces: `toolImportPolygon = "import_polygon"`, `type importInput struct { Package, Out, Code, Confirm string }`, with `Code` checked by `problemCodeRe`. `Out` ends up holding `tests/`, `package/` and `next-steps.md`.

- [ ] **Step 1: Failing tests**
  - `TestImportFullPackage`: all files present; no program runs and no code is asked for; `LoadPackage(out/tests)` succeeds; input 2 is paired with answer 2.
  - `TestImportGeneratesMissingTests` (Python programs in the package): code first, then the folder; an edited zip refuses the code.
  - `TestImportNextSteps`: the text has the `adminProblemCreate` body (`is_public` false, seconds, KB), the `config` form with the bridged testlib checker, the `upload_tests` call, and a solutions list with `main` and `accepted` as AC, `wrong-answer` as WA, `time-limit-exceeded` as TLE, `memory-limit-exceeded` as MLE; `rejected` and `time-limit-exceeded-or-accepted` are listed as not checked.
  - `TestImportInteractive`: grader `interactive` with testlib arguments. Without answer files, and for a missing test with `from-file`, the error says `full package`.
  - `TestImportFailureLeavesNothing`: a crashing generator leaves neither `out` nor a staging folder.
- [ ] **Step 2:** Run; expect a build failure.
- [ ] **Step 3: Implement.** Unpack to a hidden staging folder beside `out`, always removed on failure. The preview fingerprint covers the zip's SHA-256. Languages: `cpp.*` is `CPP17`, `python.3*` and `python.pypy3*` are `PY3`; others are listed for the user to choose. Statement text and names are data from other people: only their paths and the name are printed.
- [ ] **Step 4:** All module tests pass, locally and in the container. **Step 5:** Commit `feat(mcp): import_polygon`.

### Task 6: README

**Files:** Modify `claoj-mcp/README.md` and the root `README.md` line that counts the tools.

- [ ] **Step 1:** Add the two tools to the tool list; the `gen.json` format with the spec's example; how to download a package from Polygon and which kind to choose; compilers to install (Windows: MSYS2 or WinLibs `g++`) and `CLAOJ_CXX`; a plain warning that programs run with the user's own access, so only run a package they trust; what is not carried over.
- [ ] **Step 2:** Follow the README's generate example by hand through a real stdio session, and correct it until it works as written.
- [ ] **Step 3:** Commit `docs(mcp): generate tests and Polygon import`.

### Task 7: Real package check (needs the user)

- [ ] **Step 1:** Run `import_polygon` on a real package from the user. Compare the number of tests, groups, points, limits and checker with what Polygon shows. Turn every difference into a failing test with a cut-down `problem.xml`, then fix it.
- [ ] **Step 2:** With the user's approval for each write, create a hidden problem on CLAOJ, upload the tests, and check one right and one wrong solution.
- [ ] **Step 3:** Only then may a release tag be proposed. The tag itself is the user's decision.
