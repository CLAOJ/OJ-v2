package main

// generate_tests: turns a folder of local programs and a recipe (gen.json) into
// a test folder that upload_tests accepts. The setter's own programs run here,
// with the setter's own rights, so the work happens in two steps: the first call
// runs nothing and gives a one-time code covering the bytes of every file
// involved, and only a valid code lets programs run. Doubt is an error, never a
// guess, and a failure leaves no output folder behind. The recipe itself, its
// checks and its fingerprint are in recipe.go. See the '## generate_tests'
// section of docs/superpowers/specs/2026-12-22-claoj-mcp-generate-polygon-design.md.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	toolGenerateTests = "generate_tests"
	// maxProgramOutputRunes is how much of a program's output an answer names.
	maxProgramOutputRunes = 200
	// failedInputSuffix names the file a stopped run leaves the input in.
	failedInputSuffix = ".failed.in"
)

// generateInput is one call of generate_tests.
type generateInput struct {
	Folder  string `json:"folder" jsonschema:"the recipe folder inside CLAOJ_DIR, holding gen.json and the programs"`
	Out     string `json:"out" jsonschema:"the test folder to make, inside CLAOJ_DIR; it must not exist yet"`
	Confirm string `json:"confirm,omitempty" jsonschema:"the code the first call returned; leave it out to get the preview"`
}

// generatePlan is one prepared call: what was checked, what would run, and the
// fingerprint a confirmation code covers.
type generatePlan struct {
	folder      string
	folderPath  string
	recipe      Recipe
	out         string
	outPath     string
	fingerprint string
	missing     []string
}

// --- the tool ---

// generateTests previews a test folder, or makes it with a confirmation code.
// Nothing is written and no program runs before a valid code, and one confirmed
// call holds a mutex so two of them cannot run into each other.
func (app *App) generateTests(ctx context.Context, req *mcp.CallToolRequest, in generateInput) (*mcp.CallToolResult, any, error) {
	code := strings.TrimSpace(in.Confirm)
	if code == "" {
		plan, err := app.generatePlan(in)
		if err != nil {
			return nil, nil, err
		}
		if len(plan.missing) > 0 {
			// A missing tool is something to fix before any run, so no code is
			// issued and the answer is an error, not a preview.
			return nil, nil, errors.New(missingText(plan.missing))
		}
		// The code comes first: a very long list is cut at the end.
		return app.text(fmt.Sprintf(
			"Nothing has run yet. After the user agrees, run generate_tests again with confirm %q to make the tests. The code works once, for this exact request, and lasts %s. "+
				"It covers the contents of every file in the recipe folder: edit one and ask for a new preview.\n\n",
			app.Confirm.Issue(plan.fingerprint), confirmationLifetime) + previewText(plan)), nil, nil
	}

	app.GenerateMu.Lock()
	defer app.GenerateMu.Unlock()

	plan, err := app.generatePlan(in)
	if err != nil {
		return nil, nil, err
	}
	if len(plan.missing) > 0 {
		return nil, nil, errors.New(missingText(plan.missing))
	}
	if err := app.Confirm.Use(code, plan.fingerprint); err != nil {
		return nil, nil, err
	}

	summary, err := generate(ctx, app.Files, plan.folderPath, plan.recipe, plan.outPath)
	if err != nil {
		return nil, nil, stopped(ctx, err)
	}
	return app.text(summary), nil, nil
}

// stopped turns a stopped test into the answer a setter reads: the test, what
// happened, and where the input of that test was kept, once it exists. The file
// is written here, not inside the run, so the run only reports.
func stopped(ctx context.Context, err error) error {
	// A cancelled call keeps nothing behind, so the stopped test's input is not
	// written either.
	if ctx.Err() != nil {
		return err
	}
	var failure *TestFailure
	if errors.As(err, &failure) {
		if path, writeErr := writeFailedInput(failure.outPath, failure.Input); writeErr == nil {
			return fmt.Errorf("%w; the input is in %s", failure, filepath.ToSlash(path))
		}
	}
	return err
}

// generatePlan resolves the call, loads the recipe, asks what the machine has
// and fixes the fingerprint. Both calls run it, so the second checks the same
// facts again before it uses the code.
func (app *App) generatePlan(in generateInput) (*generatePlan, error) {
	folder := strings.TrimSpace(in.Folder)
	if folder == "" {
		return nil, fmt.Errorf("%s needs the recipe folder that holds %s and the programs", toolGenerateTests, recipeName)
	}
	out := strings.TrimSpace(in.Out)
	if out == "" {
		return nil, fmt.Errorf("%s needs the test folder to make", toolGenerateTests)
	}
	folderPath, err := app.Files.Resolve(folder)
	if err != nil {
		return nil, fmt.Errorf("the recipe folder %q: %w", folder, err)
	}
	outPath, err := app.Files.Resolve(out)
	if err != nil {
		return nil, fmt.Errorf("the output folder %q: %w", out, err)
	}

	recipe, err := loadRecipe(folderPath)
	if err != nil {
		return nil, err
	}
	if err := checkOutput(outPath, folderPath); err != nil {
		return nil, err
	}
	digest, err := recipe.digest(folderPath)
	if err != nil {
		return nil, err
	}
	recipe.approved = digest
	return &generatePlan{
		folder:      folder,
		folderPath:  folderPath,
		recipe:      recipe,
		out:         out,
		outPath:     outPath,
		fingerprint: fingerprint(toolGenerateTests, folderPath, outPath, digest),
		// Only the programs the run really needs are asked about, so a machine
		// missing a compiler a test never uses does not stop the call.
		missing: NewRunner("", 0).Missing(recipe.programs()),
	}, nil
}

// checkOutput refuses an output folder that is there already, sits inside the
// recipe folder, or has a parent folder that is not there. Both calls run it, so
// a code is never issued for a folder that cannot be made.
func checkOutput(outPath, folderPath string) error {
	if info, err := os.Lstat(outPath); err == nil {
		if info.IsDir() {
			return fmt.Errorf("%s is a folder already: the output folder must not exist, and nothing there is overwritten", outPath)
		}
		return fmt.Errorf("%s is there already and is not a folder", outPath)
	}
	if outPath == folderPath || inside(folderPath, outPath) {
		return fmt.Errorf("the output folder %s is inside the recipe folder: put it beside it", outPath)
	}
	parent := filepath.Dir(outPath)
	if info, err := os.Stat(parent); err != nil || !info.IsDir() {
		return fmt.Errorf("the folder %s of the output folder is not there yet: create it first", filepath.ToSlash(parent))
	}
	return nil
}

// previewText is what the first call shows: the programs, the tests and what the
// machine lacks.
func previewText(plan *generatePlan) string {
	var answer strings.Builder
	fmt.Fprintf(&answer, "%s would make %s from the recipe in %s.\n", toolGenerateTests, plan.out, plan.folder)
	fmt.Fprintf(&answer, "Programs:\n%s", programList(plan.recipe))
	fmt.Fprintf(&answer, "Tests:\n%s", testList(plan.recipe))
	fmt.Fprintf(&answer, "These programs run on this computer with your own access.\n")
	return answer.String()
}

// programList lists every program the recipe runs, one per line, by file name.
func programList(r Recipe) string {
	var answer strings.Builder
	line := func(role, path string) {
		if path != "" {
			fmt.Fprintf(&answer, "  %-9s %s\n", role, shownName(filepath.Base(path)))
		}
	}
	line("validator", r.ValidatorPath)
	if r.NeedSolution {
		line("solution", r.SolutionPath)
	}
	if r.NeedBrute {
		line("brute", r.BrutePath)
		line("checker", r.CheckerPath)
	}
	seen := map[string]bool{}
	for _, word := range generatorWords(r) {
		path := r.GeneratorPaths[word]
		if path == "" || seen[path] {
			continue
		}
		seen[path] = true
		line("generator", path)
	}
	return answer.String()
}

var plainNameRe = regexp.MustCompile(`^[\pL\pN_.+-]+$`)

// shownName quotes a file name that could be read as more than one name.
func shownName(name string) string {
	if plainNameRe.MatchString(name) {
		return name
	}
	return strconv.Quote(short(name))
}

// testList lists the tests of every subtask.
func testList(r Recipe) string {
	var answer strings.Builder
	for i, subtask := range r.Subtasks {
		fmt.Fprintf(&answer, "  subtask %d: %d tests, %d points%s\n", i+1, len(expandedTests(subtask)), subtask.Points, subtaskNotes(subtask))
	}
	fmt.Fprintf(&answer, "  every program gets %s to run, and a program that prints more than %s is stopped\n",
		r.TimeLimit, inputSize(maxChildOutput))
	return answer.String()
}

// missingText says what the machine lacks.
func missingText(missing []string) string {
	return fmt.Sprintf("This computer has no %s, so nothing runs until it is installed. "+
		"C++: MSYS2 or WinLibs g++, or set CLAOJ_CXX. Python: python3 or python.", strings.Join(missing, ", "))
}

// --- the run ---

// generate makes the tests of one recipe into the folder out. Every call gets its
// own Runner and its own temporary work folder, both removed at the end. The
// tests are written into a staging folder beside out and renamed only at the very
// end, so a failure leaves no output folder behind. A stopped test comes back as
// a *TestFailure, which the caller turns into the file the input is kept in.
func generate(ctx context.Context, files *Sandbox, folder string, r Recipe, out string) (summary string, err error) {
	if !r.prepared {
		return "", fmt.Errorf("the recipe was not prepared: run prepare on it before the tests are made")
	}
	folderPath, err := files.Resolve(folder)
	if err != nil {
		return "", fmt.Errorf("the recipe folder %q: %w", folder, err)
	}
	outPath, err := files.Resolve(out)
	if err != nil {
		return "", fmt.Errorf("the output folder %q: %w", out, err)
	}
	if err := checkOutput(outPath, folderPath); err != nil {
		return "", err
	}
	staging, err := os.MkdirTemp(filepath.Dir(outPath), ".generate-")
	if err != nil {
		return "", err
	}
	defer func() {
		if summary == "" {
			os.RemoveAll(staging)
		}
	}()

	work, err := os.MkdirTemp("", "claoj-generate-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)

	run := &generator{
		runner:     NewRunner(work, r.TimeLimit),
		staging:    staging,
		outPath:    outPath,
		folderPath: folderPath,
		recipe:     r,
	}
	return run.run(ctx)
}

// generator makes every test of a recipe into its staging folder.
type generator struct {
	runner     *Runner
	staging    string
	outPath    string
	folderPath string
	recipe     Recipe

	firstDigest string  // the digest of every file before the run
	stored      int64   // bytes stored so far, counted as the tests are made
	largest     []int64 // the largest input of every subtask, by position
	bruteSeen   int     // tests the brute solution checked
}

// TestFailure is one test that stopped the run. Label names the test, Cause says
// what happened, and Input is the test's input once it exists, so it can be kept
// for the setter to look at.
type TestFailure struct {
	Label   string
	Cause   error
	Input   []byte
	outPath string
}

func (e *TestFailure) Error() string { return e.Label + ": " + e.Cause.Error() }

func (e *TestFailure) Unwrap() error { return e.Cause }

// run makes every subtask, loads the folder back and moves it into place.
func (g *generator) run(ctx context.Context) (string, error) {
	var err error
	if g.firstDigest, err = g.recipe.digest(g.folderPath); err != nil {
		return "", err
	}
	if g.recipe.approved != "" && g.recipe.approved != g.firstDigest {
		return "", errors.New("a file changed after the preview: ask for a new one")
	}

	programs, generators, err := g.programs(ctx)
	if err != nil {
		return "", err
	}

	var manifest Manifest
	for i, subtask := range g.recipe.Subtasks {
		cases, err := g.subtask(ctx, programs, generators, i, subtask)
		if err != nil {
			return "", err
		}
		manifest.Subtasks = append(manifest.Subtasks, Subtask{Points: subtask.Points, Pretest: subtask.Pretest, Cases: cases})
	}

	if err := writeManifest(g.staging, manifest); err != nil {
		return "", err
	}
	// A folder that does not load is not a test folder, so it is loaded before it
	// becomes the output folder.
	if _, err := LoadPackage(newSandboxAt(g.staging), g.staging); err != nil {
		return "", fmt.Errorf("the tests that were made are not usable: %w", err)
	}
	if err := g.checkUnchanged(); err != nil {
		return "", err
	}
	if _, err := os.Lstat(g.outPath); err == nil {
		return "", fmt.Errorf("%s appeared while the tests were being made", filepath.ToSlash(g.outPath))
	}
	if err := os.Rename(g.staging, g.outPath); err != nil {
		return "", fmt.Errorf("the output folder could not be put in place: %w", err)
	}
	// A test that stopped earlier has nothing left to explain now.
	os.Remove(failedInputPath(g.outPath))
	return g.summary(), nil
}

// programs builds every program the recipe runs: the four roles by name, and one
// program for every command word a test names. A program no test needs is not
// built, so a broken one never stops a run that never uses it.
func (g *generator) programs(ctx context.Context) (map[string]*Program, map[string]*Program, error) {
	programs := map[string]*Program{}
	generators := map[string]*Program{}
	// key is where the program is filed, so a generator can be found by the word
	// a command uses; role is what the error names it as.
	build := func(target map[string]*Program, key, role, path string, needed bool) error {
		if !needed || path == "" {
			return nil
		}
		prog, err := g.runner.Build(ctx, path)
		if err != nil {
			return fmt.Errorf("%s (%s): %w", role, filepath.Base(path), err)
		}
		target[key] = prog
		return nil
	}

	r := g.recipe
	var err error
	err = build(programs, "validator", "the validator", r.ValidatorPath, r.ValidatorPath != "")
	if err == nil {
		err = build(programs, "solution", "the main solution", r.SolutionPath, r.NeedSolution)
	}
	if err == nil {
		err = build(programs, "brute", "the brute solution", r.BrutePath, r.NeedBrute)
	}
	if err == nil {
		err = build(programs, "checker", "the checker", r.CheckerPath, r.NeedBrute)
	}
	for _, word := range generatorWords(r) {
		if err != nil {
			break
		}
		err = build(generators, word, "the program "+word, r.GeneratorPaths[word], true)
	}
	if err != nil {
		return nil, nil, err
	}
	return programs, generators, nil
}

// subtask makes one subtask's tests and returns the cases they became.
func (g *generator) subtask(ctx context.Context, programs, generators map[string]*Program, index int, subtask RecipeSubtask) ([]Case, error) {
	var cases []Case
	for position, generated := range expandedTests(subtask) {
		test := generated.Test
		label := testLabel(index+1, position+1, test, generated.Index)
		input, answer, err := g.test(ctx, programs, generators, label, subtask, test, generated.Index)
		if err != nil {
			return nil, err
		}
		g.noteLargest(index, int64(len(input)))
		inName, outName := caseNames(index+1, len(cases)+1)
		if err := g.store(inName, input, outName, answer); err != nil {
			return nil, err
		}
		cases = append(cases, Case{In: inName, Out: outName})
	}
	return cases, nil
}

// noteLargest keeps the largest input one subtask has, for the summary.
func (g *generator) noteLargest(index int, size int64) {
	for len(g.largest) <= index {
		g.largest = append(g.largest, 0)
	}
	if size > g.largest[index] {
		g.largest[index] = size
	}
}

// test makes one test's input and answer and checks both. Every stop names the
// test it happened in, and keeps the input once it exists.
func (g *generator) test(ctx context.Context, programs, generators map[string]*Program, label string, subtask RecipeSubtask, test RecipeTest, index int) (input, answer []byte, err error) {
	input, err = g.input(ctx, generators, label, test, index)
	if err != nil {
		return nil, nil, g.fail(label, err, nil)
	}
	if len(bytes.TrimSpace(input)) == 0 {
		return nil, nil, g.fail(label, errors.New("the input is empty or holds only white space"), input)
	}
	if err = g.validate(ctx, programs, test.group, input); err != nil {
		return nil, nil, g.fail(label, err, input)
	}
	if answer, err = g.answer(ctx, programs, test, input); err != nil {
		return nil, nil, g.fail(label, err, input)
	}
	if answer, err = g.check(ctx, programs, subtask, input, answer); err != nil {
		return nil, nil, g.fail(label, err, input)
	}
	return input, answer, nil
}

// input makes one test's input: the hand file, or what the generator prints with
// the index this test stands for. It is stored with LF endings from here on, so
// the validator, the solution and the files are all given the same bytes.
func (g *generator) input(ctx context.Context, generators map[string]*Program, label string, test RecipeTest, index int) ([]byte, error) {
	if file := strings.TrimSpace(test.File); file != "" {
		path, err := resolveInFolder(g.folderPath, file)
		if err != nil {
			return nil, fmt.Errorf("the input %q: %w", file, err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("the input %q: %w", file, err)
		}
		lf, _ := fixCRLF(data)
		return lf, nil
	}

	// The program is the first word and the arguments are what follows it: the
	// runner puts the program itself first, so only the rest is passed on.
	parsed, err := splitCmd(strings.TrimSpace(test.Cmd))
	if err != nil {
		return nil, err
	}
	generator := generators[parsed.Word]
	if generator == nil {
		return nil, fmt.Errorf("no program was built for %q", parsed.Word)
	}
	out, err := g.runner.Run(ctx, generator, replaceIndex(parsed.Args, index), nil)
	if err != nil {
		return nil, err
	}
	lf, _ := fixCRLF(out)
	return lf, nil
}

// replaceIndex puts one index into every {i} of a command's arguments.
func replaceIndex(args []string, index int) []string {
	out := make([]string, len(args))
	for n, arg := range args {
		out[n] = strings.ReplaceAll(arg, "{i}", strconv.Itoa(index))
	}
	return out
}

// replaceIndexIn puts one index into every {i} of a command, as written.
func replaceIndexIn(command string, index int) string {
	return strings.ReplaceAll(command, "{i}", strconv.Itoa(index))
}

// validate runs the validator on the input. It gets the test's Polygon group, the
// way Polygon passes it, or no arguments, and reads the
// input from standard input; a non-zero exit is a refusal, and the validator's own
// output is shown as part of the error.
func (g *generator) validate(ctx context.Context, programs map[string]*Program, group string, input []byte) error {
	validator := programs["validator"]
	if validator == nil {
		return nil
	}
	var args []string
	if group != "" {
		args = []string{"--testset", "tests", "--group", group}
	}
	if _, err := g.runner.Run(ctx, validator, args, input); err != nil {
		return fmt.Errorf("the validator refused the input: %w", err)
	}
	return nil
}

// answer is the answer of one test: the ready answer file when the test has one,
// and the main solution's output otherwise.
func (g *generator) answer(ctx context.Context, programs map[string]*Program, test RecipeTest, input []byte) ([]byte, error) {
	if file := strings.TrimSpace(test.Answer); file != "" {
		path, err := resolveInFolder(g.folderPath, file)
		if err != nil {
			return nil, fmt.Errorf("the answer %q: %w", file, err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("the answer %q: %w", file, err)
		}
		return data, nil
	}
	solution := programs["solution"]
	if solution == nil {
		return nil, errors.New("the test has no answer of its own and no main solution was built")
	}
	out, err := g.runner.Run(ctx, solution, nil, input)
	if err != nil {
		return nil, err
	}
	if len(bytes.TrimSpace(out)) == 0 {
		return nil, fmt.Errorf("%s printed nothing: it has to write the answer to standard output, not to a file", filepath.Base(solution.Source))
	}
	return out, nil
}

// check compares the answer with the brute solution: through the checker when one
// is given, and token by token otherwise. A subtask marked brute is always
// compared, so a subtask with no brute program is an error, not a skip.
func (g *generator) check(ctx context.Context, programs map[string]*Program, subtask RecipeSubtask, input, answer []byte) ([]byte, error) {
	if !subtask.Brute {
		return answer, nil
	}
	brute := programs["brute"]
	if brute == nil {
		return nil, errors.New("the subtask is marked brute, so its answers must be compared, but no brute program was built")
	}
	produced, err := g.runner.Run(ctx, brute, nil, input)
	if err != nil {
		return nil, err
	}
	main := "the ready answer file"
	if solution := programs["solution"]; solution != nil {
		main = filepath.Base(solution.Source)
	}
	slow := filepath.Base(brute.Source)
	g.bruteSeen++

	checker := programs["checker"]
	if checker == nil {
		if !sameTokens(answer, produced) {
			return nil, fmt.Errorf("the answers differ: %s gave %q and %s gave %q",
				main, show(answer), slow, show(produced))
		}
		return answer, nil
	}
	return answer, g.runChecker(ctx, checker, input, produced, answer)
}

// runChecker writes the three files a checker reads and runs it on them:
// "checker input output answer", where output is the brute solution's and answer
// the main solution's. Exit 0 is a right answer, 1 and 2 a wrong one, and
// anything else is a checker that failed.
func (g *generator) runChecker(ctx context.Context, checker *Program, input, slow, answer []byte) error {
	var args []string
	for _, file := range []struct {
		name string
		data []byte
	}{{"in", input}, {"brute", slow}, {"answer", answer}} {
		path := filepath.Join(g.runner.workDir, "checker-"+file.name)
		if err := os.WriteFile(path, file.data, 0o644); err != nil {
			return fmt.Errorf("the checker's %s file: %w", file.name, err)
		}
		args = append(args, path)
	}

	_, err := g.runner.Run(ctx, checker, args, nil)
	name := filepath.Base(checker.Source)
	if err == nil {
		return nil
	}
	var runErr *RunError
	if errors.As(err, &runErr) && (runErr.ExitCode == 1 || runErr.ExitCode == 2) {
		return fmt.Errorf("%s: the checker called the answer wrong: %s", name, programOutput(runErr.Stderr))
	}
	return fmt.Errorf("%s: %w", name, err)
}

// fail stops the run on one test, naming it and keeping its input once it exists.
func (g *generator) fail(label string, cause error, input []byte) error {
	return &TestFailure{Label: label, Cause: cause, Input: input, outPath: g.outPath}
}

// failedInputPath is the file a stopped run keeps one input in. outPath is already
// resolved inside CLAOJ_DIR, so the file cannot leave it.
func failedInputPath(outPath string) string { return outPath + failedInputSuffix }

// writeFailedInput keeps the input of one stopped test in <out>.failed.in, beside
// the output folder. An entry that is there already is removed first and the file
// is then created with O_EXCL, so a link left at that path cannot be written
// through: the file written is a new file of its own.
func writeFailedInput(outPath string, input []byte) (string, error) {
	path := failedInputPath(outPath)
	if len(input) == 0 {
		return "", errors.New("the stopped test had no input to keep")
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	defer file.Close()
	if _, err := file.Write(input); err != nil {
		return "", err
	}
	return path, nil
}

// checkUnchanged hashes every file again after the last program ran, so the code
// covers the bytes that were actually used.
func (g *generator) checkUnchanged() error {
	now, err := g.recipe.digest(g.folderPath)
	if err != nil {
		return err
	}
	if now != g.firstDigest {
		return errors.New("changed while the tests were being made: nothing was written, so ask for a new preview")
	}
	return nil
}

// summary is the answer of a finished run.
func (g *generator) summary() string {
	var answer strings.Builder
	fmt.Fprintf(&answer, "%s made %s.\n", toolGenerateTests, filepath.ToSlash(g.outPath))
	for i, subtask := range g.recipe.Subtasks {
		fmt.Fprintf(&answer, "  subtask %d: %d tests, %d points%s, largest input %s\n", i+1,
			len(expandedTests(subtask)), subtask.Points, subtaskNotes(subtask), inputSize(g.largestAt(i)))
	}
	if g.bruteSeen > 0 {
		fmt.Fprintf(&answer, "The brute solution confirmed %d test%s.\n", g.bruteSeen, plural(g.bruteSeen))
	}
	if unchecked := g.uncheckedSubtasks(); len(unchecked) > 0 {
		fmt.Fprintf(&answer, "No slow solution checked the answers of: subtask %s.\n", listNumbers(unchecked))
	}
	fmt.Fprintf(&answer, "The tests are in %s, %d bytes in all.\n", filepath.ToSlash(g.outPath), g.stored)
	fmt.Fprintf(&answer, "The next step is: %s problem <code>, folder %s, mode replace.\n", toolUploadTests, filepath.ToSlash(g.outPath))
	return answer.String()
}

// uncheckedSubtasks lists the subtask numbers no brute check covered, in order.
func (g *generator) uncheckedSubtasks() []int {
	var numbers []int
	for i, subtask := range g.recipe.Subtasks {
		if subtask.Brute {
			continue
		}
		if !containsInts(numbers, i+1) {
			numbers = append(numbers, i+1)
		}
	}
	return numbers
}

func plural(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}

// --- small helpers ---

// containsInts reports whether one of the numbers is the wanted one.
func containsInts(numbers []int, number int) bool {
	for _, seen := range numbers {
		if seen == number {
			return true
		}
	}
	return false
}

// testLabel names one test the way every error does, with the command as it really
// runs: the index of the test filled into {i}.
func testLabel(subtask, position int, test RecipeTest, index int) string {
	if cmd := strings.TrimSpace(test.Cmd); cmd != "" {
		return fmt.Sprintf("subtask %d test %d (%s)", subtask, position, replaceIndexIn(cmd, index))
	}
	if file := strings.TrimSpace(test.File); file != "" {
		return fmt.Sprintf("subtask %d test %d (the file %s)", subtask, position, filepath.ToSlash(file))
	}
	return fmt.Sprintf("subtask %d test %d", subtask, position)
}

// caseNames are the two file names of one case, wide enough for the counts: the
// subtask number and the test number, as 01-03.in and 01-03.out.
func caseNames(subtask, caseNumber int) (in, out string) {
	in = fmt.Sprintf("%02d-%02d.in", subtask, caseNumber)
	return in, strings.TrimSuffix(in, ".in") + ".out"
}

// store writes one input and one answer file with LF line endings, counting the
// bytes against what one call may store.
func (g *generator) store(inName string, input []byte, outName string, answer []byte) error {
	for _, file := range []struct {
		name string
		data []byte
	}{{inName, input}, {outName, answer}} {
		fixed, _ := fixCRLF(file.data)
		if err := os.WriteFile(filepath.Join(g.staging, file.name), fixed, 0o644); err != nil {
			return fmt.Errorf("%s: %w", file.name, err)
		}
		g.stored += int64(len(fixed))
		if g.stored > maxGeneratedBytes {
			return fmt.Errorf("the tests reach %d bytes, more than the %d allowed: split them", g.stored, maxGeneratedBytes)
		}
	}
	return nil
}

// writeManifest writes tests.json into the staging folder.
func writeManifest(folder string, manifest Manifest) error {
	data, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(folder, "tests.json"), data, 0o644)
}

// newSandboxAt roots a sandbox at a folder that is already resolved.
func newSandboxAt(folder string) *Sandbox { return &Sandbox{root: filepath.Clean(folder)} }

// show is program output as text, cut at 200 characters on a rune boundary. It is
// always shown as what a program printed.
func show(out []byte) string {
	return firstRunes(strings.TrimSpace(string(out)), maxProgramOutputRunes)
}

// programOutput is a program's own output, cut the same way and named as such.
func programOutput(text string) string {
	if text = strings.TrimSpace(text); text == "" {
		return "the program printed nothing"
	}
	return "program output: " + show([]byte(text))
}

// sameTokens compares two outputs token by token, on white space.
func sameTokens(a, b []byte) bool {
	return strings.Join(strings.Fields(string(a)), " ") == strings.Join(strings.Fields(string(b)), " ")
}

// inputSize is one size as the answers show it: bytes, KiB or MiB, without a
// fraction when the number is a whole one.
func inputSize(size int64) string {
	const kib, mib = int64(1) << 10, int64(1) << 20
	switch {
	case size < kib:
		return fmt.Sprintf("%d bytes", size)
	case size%mib == 0 && size >= mib:
		return fmt.Sprintf("%d MiB", size/mib)
	case size%kib == 0:
		return fmt.Sprintf("%d KiB", size/kib)
	default:
		return fmt.Sprintf("%.1f MiB", float64(size)/float64(mib))
	}
}

// largestAt is the largest input of one subtask, 0 when it has none.
func (g *generator) largestAt(index int) int64 {
	if index < len(g.largest) {
		return g.largest[index]
	}
	return 0
}

// subtaskNotes are the notes one subtask's line carries.
func subtaskNotes(subtask RecipeSubtask) string {
	notes := ""
	if subtask.Pretest {
		notes += ", pretest"
	}
	if subtask.Brute {
		notes += ", checked against the brute solution"
	}
	return notes
}
