package main

// generate_tests: turns a folder of local programs and a recipe (gen.json) into
// a test folder that upload_tests accepts. The setter's own programs run here,
// with the setter's own rights, so the work happens in two steps: the first call
// runs nothing and gives a one-time code covering the bytes of every file
// involved, and only a valid code lets programs run. Doubt is an error, never a
// guess, and a failure leaves no output folder behind. See the '## generate_tests'
// section of docs/superpowers/specs/2026-12-22-claoj-mcp-generate-polygon-design.md.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	toolGenerateTests = "generate_tests"
	// recipeName is the file the recipe is read from, inside the recipe folder.
	recipeName = "gen.json"
	// defaultRunLimit is how long one program may run when gen.json says nothing.
	defaultRunLimit = 10 * time.Second

	// maxGeneratedTests is how many tests one call may make in total.
	maxGeneratedTests = 2000
	// maxProgramOutputRunes is how much of a program's output an answer names.
	maxProgramOutputRunes = 200
	// failedInputSuffix names the file a stopped run leaves the input in.
	failedInputSuffix = ".failed.in"

	// generatorBase is the file name a cmd command runs, with either extension.
	generatorBase = "gen"
)

// maxGeneratedBytes is how much one call may store in total. It is a variable so
// a test can shrink it, the way the manifest limits are.
var maxGeneratedBytes = int64(1) << 30

// Recipe is gen.json: the programs to run and the subtasks to make. It is read
// strictly, so an unknown field is an error instead of a silent guess. The fields
// without a json tag are filled in by loadRecipe: resolved paths, the time limit
// and what the tests actually need.
type Recipe struct {
	Validator        string          `json:"validator"`
	Solution         string          `json:"solution"`
	Brute            string          `json:"brute"`
	Checker          string          `json:"checker"`
	TimeLimitSeconds float64         `json:"time_limit_seconds"`
	Subtasks         []RecipeSubtask `json:"subtasks"`

	GeneratorDir  string        `json:"-"` // the folder the cmd programs are looked up in, relative to the recipe folder
	GeneratorPath string        `json:"-"` // the resolved generator folder
	ValidatorPath string        `json:"-"`
	SolutionPath  string        `json:"-"`
	BrutePath     string        `json:"-"`
	CheckerPath   string        `json:"-"`
	TimeLimit     time.Duration `json:"-"`
	NeedGenerator bool          `json:"-"`
	NeedSolution  bool          `json:"-"`
	NeedBrute     bool          `json:"-"`
}

// RecipeSubtask is one scored part of the recipe.
type RecipeSubtask struct {
	Points  int          `json:"points"`
	Pretest bool         `json:"pretest"`
	Brute   bool         `json:"brute"`
	Tests   []RecipeTest `json:"tests"`
}

// RecipeTest is one test. File and Cmd are alternatives: an input that is ready,
// or an input a program makes. Answer, set by an import only, is a ready answer
// file; with one the run needs no solution.
type RecipeTest struct {
	File   string `json:"file"`
	Cmd    string `json:"cmd"`
	From   int    `json:"from"`
	To     int    `json:"to"`
	Answer string `json:"-"`
}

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

// --- the recipe ---

// loadRecipe reads and checks <folder>/gen.json, resolving every path it names
// inside the recipe folder and its generator folder.
func loadRecipe(folder string) (Recipe, error) {
	var recipe Recipe
	data, err := os.ReadFile(filepath.Join(folder, recipeName))
	if err != nil {
		return Recipe{}, fmt.Errorf("%s/%s: %w", folder, recipeName, err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&recipe); err != nil {
		return Recipe{}, fmt.Errorf("%s: %w", recipeName, err)
	}
	var trailing json.RawMessage
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return Recipe{}, fmt.Errorf("%s: data after the recipe", recipeName)
	}

	if err := recipe.check(); err != nil {
		return Recipe{}, err
	}
	if err := recipe.resolvePaths(folder); err != nil {
		return Recipe{}, err
	}
	if err := recipe.checkHandFiles(folder); err != nil {
		return Recipe{}, err
	}
	if err := recipe.countTests(); err != nil {
		return Recipe{}, err
	}
	return recipe, nil
}

// check refuses a recipe that cannot be made, fills in the time limit and works
// out which programs the tests need.
func (r *Recipe) check() error {
	if strings.TrimSpace(r.Solution) == "" {
		return fmt.Errorf("%s needs a main solution: every test needs an answer to run against", recipeName)
	}
	if len(r.Subtasks) == 0 {
		return fmt.Errorf("%s names no subtasks: at least one is needed", recipeName)
	}
	if r.TimeLimitSeconds == 0 {
		r.TimeLimitSeconds = defaultRunLimit.Seconds()
	}
	if r.TimeLimitSeconds <= 0 || r.TimeLimitSeconds > 60 {
		return fmt.Errorf("the time limit is %g seconds, outside 0 to 60: give one between them, or none", r.TimeLimitSeconds)
	}
	r.TimeLimit = time.Duration(r.TimeLimitSeconds * float64(time.Second))

	for i, subtask := range r.Subtasks {
		if subtask.Points < 1 {
			return fmt.Errorf("subtask %d: points must be at least 1, and %d was given", i+1, subtask.Points)
		}
		if len(subtask.Tests) == 0 {
			return fmt.Errorf("subtask %d has no tests", i+1)
		}
		if subtask.Brute && strings.TrimSpace(r.Brute) == "" {
			return fmt.Errorf("subtask %d is marked brute but the recipe names no brute program", i+1)
		}
		for j, test := range subtask.Tests {
			if err := checkTest(i+1, j+1, test); err != nil {
				return err
			}
			r.NeedGenerator = r.NeedGenerator || strings.TrimSpace(test.Cmd) != ""
			r.NeedSolution = r.NeedSolution || strings.TrimSpace(test.Answer) == ""
			r.NeedBrute = r.NeedBrute || (subtask.Brute && strings.TrimSpace(test.Answer) == "")
		}
	}
	return nil
}

// countTests refuses a recipe with more tests than one call may make, counting
// every test a range expands to.
func (r *Recipe) countTests() error {
	total := 0
	for _, subtask := range r.Subtasks {
		total += len(expandedTests(subtask))
	}
	if total > maxGeneratedTests {
		return fmt.Errorf("the recipe asks for %d tests, and %s makes at most %d: split it", total, toolGenerateTests, maxGeneratedTests)
	}
	return nil
}

// generatedTest is one test a recipe expands to: one input, one answer and one
// pair of files. Index is the {i} value the command runs with, 0 when the
// command has no {i}.
type generatedTest struct {
	Test  RecipeTest
	Index int
}

// expandedTests lists the tests one subtask holds, in the order they are made.
// A command with {i} and a range is one test per index; everything else is one
// test of its own.
func expandedTests(subtask RecipeSubtask) []generatedTest {
	var tests []generatedTest
	for _, test := range subtask.Tests {
		cmd := strings.TrimSpace(test.Cmd)
		if cmd != "" && strings.Contains(cmd, "{i}") && test.To >= test.From && test.To >= 1 {
			for index := test.From; index <= test.To; index++ {
				tests = append(tests, generatedTest{Test: test, Index: index})
			}
			continue
		}
		tests = append(tests, generatedTest{Test: test})
	}
	return tests
}

// resolvePaths resolves every path the recipe names inside the recipe folder,
// and the generator folder inside the recipe folder as well.
func (r *Recipe) resolvePaths(folder string) error {
	resolve := func(name, what string) (string, error) {
		if strings.TrimSpace(name) == "" {
			return "", nil
		}
		path, err := resolveInFolder(folder, strings.TrimSpace(name))
		if err != nil {
			return "", fmt.Errorf("%s %q: %w", what, name, err)
		}
		if !fileExists(path) {
			return "", fmt.Errorf("%s %q is not a file in the recipe folder", what, name)
		}
		return path, nil
	}

	var err error
	if r.ValidatorPath, err = resolve(r.Validator, "the validator"); err != nil {
		return err
	}
	if r.SolutionPath, err = resolve(r.Solution, "the solution"); err != nil {
		return err
	}
	if r.BrutePath, err = resolve(r.Brute, "the brute solution"); err != nil {
		return err
	}
	if r.CheckerPath, err = resolve(r.Checker, "the checker"); err != nil {
		return err
	}

	dir := strings.TrimSpace(r.GeneratorDir)
	if dir == "" {
		r.GeneratorPath = folder
		return nil
	}
	generatorPath, err := resolveInFolder(folder, dir)
	if err != nil {
		return fmt.Errorf("the generator folder %q: %w", dir, err)
	}
	info, err := os.Stat(generatorPath)
	if err != nil {
		return fmt.Errorf("the generator folder %q: %w", dir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("the generator folder %q is not a folder", dir)
	}
	r.GeneratorPath = generatorPath
	return nil
}

// checkHandFiles checks that every file a test names by hand is inside the
// recipe folder, the way the programs are. The run resolves them again, because
// an import sets Answer after the recipe was loaded.
func (r Recipe) checkHandFiles(folder string) error {
	for _, name := range r.handFiles() {
		if _, err := resolveInFolder(folder, name); err != nil {
			return fmt.Errorf("the test file %q: %w", name, err)
		}
	}
	return nil
}

// checkTest checks one test of one subtask: one source of input, and a range the
// command can use.
func checkTest(subtask, position int, test RecipeTest) error {
	file, cmd := strings.TrimSpace(test.File), strings.TrimSpace(test.Cmd)
	switch {
	case file == "" && cmd == "":
		return fmt.Errorf("subtask %d test %d: give a file to take as the input, or a cmd to make one", subtask, position)
	case file != "" && cmd != "":
		return fmt.Errorf("subtask %d test %d: file and cmd are alternatives, and both were given", subtask, position)
	}
	if cmd == "" {
		return nil
	}
	return checkCommand(subtask, position, cmd, test)
}

// checkCommand checks the command that makes one input: it names one program in
// the recipe folder, and {i} only with a range that goes up.
func checkCommand(subtask, position int, cmd string, test RecipeTest) error {
	args, err := splitCommand(cmd)
	if err != nil {
		return fmt.Errorf("subtask %d test %d: %w", subtask, position, err)
	}
	if len(args) == 0 {
		return fmt.Errorf("subtask %d test %d: the command %q runs no program", subtask, position, cmd)
	}
	name := args[0]
	if strings.ContainsRune(name, '/') || strings.ContainsRune(name, '\\') {
		return fmt.Errorf("subtask %d test %d: %q names a program in the recipe folder, so it holds no path: use the program's file name", subtask, position, name)
	}
	if base := strings.TrimSuffix(name, filepath.Ext(name)); base != generatorBase {
		return fmt.Errorf("subtask %d test %d: the command runs %q, and the recipe runs the generator %s.cpp or %s.py", subtask, position, name, generatorBase, generatorBase)
	}
	if !strings.Contains(cmd, "{i}") {
		if test.From != 0 || test.To != 0 {
			return fmt.Errorf("subtask %d test %d: the command holds no {i}, so from and to are not used: give none, or put {i} in the command", subtask, position)
		}
		return nil
	}
	if test.To < test.From || test.To < 1 {
		return fmt.Errorf("subtask %d test %d: the command runs {i}, so it needs a range that goes up: from and to, with to at least 1, and %d and %d were given",
			subtask, position, test.From, test.To)
	}
	return nil
}

// sources lists every program the run may use and every local header beside
// them, sorted, so one code covers the bytes of all of them. The generator
// folder and the folder of every program are searched for .h and .hpp files.
func (r Recipe) sources(folder string) ([]string, error) {
	programs := []string{}
	add := func(path string) {
		if path != "" {
			programs = append(programs, path)
		}
	}
	add(r.ValidatorPath)
	add(r.SolutionPath)
	add(r.BrutePath)
	add(r.CheckerPath)
	if r.NeedGenerator {
		generator, err := r.generator()
		if err != nil {
			return nil, err
		}
		add(generator)
	}

	folders := map[string]bool{folder: true}
	if r.GeneratorPath != "" {
		folders[r.GeneratorPath] = true
	}
	for _, source := range programs {
		folders[filepath.Dir(source)] = true
	}

	var files []string
	for _, folder := range sortedFolders(folders) {
		headers, err := headerFiles(folder)
		if err != nil {
			return nil, err
		}
		files = append(files, headers...)
	}
	return append(sortedUnique(files), sortedUnique(programs)...), nil
}

// generator returns the program a cmd command runs: gen.cpp or gen.py in the
// generator folder. Both there is an error naming both.
func (r Recipe) generator() (string, error) {
	folder := r.GeneratorPath
	if folder == "" {
		folder = "."
	}
	var found []string
	for _, ext := range []string{".cpp", ".py"} {
		path, err := resolveInFolder(folder, generatorBase+ext)
		if err != nil {
			return "", err
		}
		if fileExists(path) {
			found = append(found, path)
		}
	}
	switch len(found) {
	case 0:
		return "", fmt.Errorf("the generator folder holds neither %s.cpp nor %s.py: keep one of them there", generatorBase, generatorBase)
	case 2:
		return "", fmt.Errorf("the generator folder holds both %s.cpp and %s.py: keep one of them", generatorBase, generatorBase)
	default:
		return found[0], nil
	}
}

// headerFiles lists the .h and .hpp files directly in one folder.
func headerFiles(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(entry.Name())) {
		case ".h", ".hpp":
			found = append(found, filepath.Join(folder, entry.Name()))
		}
	}
	return found, nil
}

// fileDigest is one file's name and SHA-256, so a code covers its bytes. A file
// that cannot be read is named by its error, so losing one also changes the code.
func fileDigest(name, path string) any {
	data, err := os.ReadFile(path)
	if err != nil {
		return map[string]string{"name": name, "error": err.Error()}
	}
	sum := sha256.Sum256(data)
	return map[string]string{"name": name, "sha256": hex.EncodeToString(sum[:])}
}

// digest is the fingerprint of every file the run reads: the recipe itself, the
// programs, the local headers and every hand file, with their bytes.
func (r Recipe) digest(folder string, sources []string) (string, error) {
	parts := []any{r.recipeParts(), fileDigest(recipeName, filepath.Join(folder, recipeName))}
	for _, source := range sources {
		parts = append(parts, fileDigest(source, source))
	}
	for _, hand := range r.handFiles() {
		parts = append(parts, fileDigest(hand, filepath.Join(folder, hand)))
	}
	return fingerprint(parts...), nil
}

// handFiles lists every file a test names by hand: its input file and its answer
// file. Both are read as they are, so both belong in the code.
func (r Recipe) handFiles() []string {
	var names []string
	for _, subtask := range r.Subtasks {
		for _, test := range subtask.Tests {
			for _, name := range []string{test.File, test.Answer} {
				if trimmed := strings.TrimSpace(name); trimmed != "" {
					names = append(names, trimmed)
				}
			}
		}
	}
	return names
}

// recipeParts is the recipe's own content, so a changed recipe is a new request.
func (r Recipe) recipeParts() any {
	return []any{r.Validator, r.Solution, r.Brute, r.Checker, r.GeneratorDir, r.TimeLimitSeconds, r.Subtasks}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func sortedUnique(names []string) []string {
	sort.Strings(names)
	seen := map[string]bool{}
	var unique []string
	for _, name := range names {
		if !seen[name] {
			seen[name] = true
			unique = append(unique, name)
		}
	}
	return unique
}

// sortedFolders returns the folder names in order.
func sortedFolders(folders map[string]bool) []string {
	names := make([]string, 0, len(folders))
	for name := range folders {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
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
		return app.text(previewText(plan) + "\n" + fmt.Sprintf(
			"Run generate_tests again with confirm %q to make the tests. The code works once, for this exact request, and lasts %s. "+
				"It also covers the contents of every file: edit one and ask for a new preview.",
			app.Confirm.Issue(plan.fingerprint), confirmationLifetime)), nil, nil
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
		return nil, nil, err
	}
	return app.text(summary), nil, nil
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
	sources, err := recipe.sources(folderPath)
	if err != nil {
		return nil, err
	}

	digest, err := recipe.digest(folderPath, sources)
	if err != nil {
		return nil, err
	}
	return &generatePlan{
		folder:      folder,
		folderPath:  folderPath,
		recipe:      recipe,
		out:         out,
		outPath:     outPath,
		fingerprint: fingerprint(toolGenerateTests, folderPath, outPath, digest),
		missing:     NewRunner("", 0).Missing(sources),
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
// machine lacks. The code is added after it, so a long preview is the only part
// the cut can reach.
func previewText(plan *generatePlan) string {
	var answer strings.Builder
	fmt.Fprintf(&answer, "%s would make %s from the recipe in %s.\n", toolGenerateTests, plan.out, plan.folder)
	fmt.Fprintf(&answer, "Programs:\n%s", programList(plan.recipe))
	fmt.Fprintf(&answer, "Tests:\n%s", testList(plan.recipe))
	fmt.Fprintf(&answer, "These programs run on this computer with your own access.\n")
	return answer.String()
}

// programList lists every program the recipe runs, one per line.
func programList(r Recipe) string {
	var answer strings.Builder
	line := func(role, path string) {
		if path != "" {
			fmt.Fprintf(&answer, "  %-9s %s\n", role, filepath.Base(path))
		}
	}
	line("validator", r.ValidatorPath)
	line("solution", r.SolutionPath)
	line("brute", r.BrutePath)
	line("checker", r.CheckerPath)
	if r.NeedGenerator {
		if generator, err := r.generator(); err == nil {
			line("generator", generator)
		}
	}
	return answer.String()
}

// testList lists the tests of every subtask.
func testList(r Recipe) string {
	var answer strings.Builder
	for i, subtask := range r.Subtasks {
		notes := ""
		if subtask.Pretest {
			notes += ", pretest"
		}
		if subtask.Brute {
			notes += ", checked against the brute solution"
		}
		fmt.Fprintf(&answer, "  subtask %d: %d tests, %d points%s\n", i+1, len(expandedTests(subtask)), subtask.Points, notes)
	}
	fmt.Fprintf(&answer, "  every program gets %s to run, and the output is cut at 256 MiB\n", r.TimeLimit)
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
// end, so a failure leaves no output folder behind.
func generate(ctx context.Context, files *Sandbox, folder string, r Recipe, out string) (summary string, err error) {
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
	unchecked   []int   // the subtask numbers no brute check covered
}

// run makes every subtask, loads the folder back and moves it into place.
func (g *generator) run(ctx context.Context) (string, error) {
	sources, err := g.recipe.sources(g.folderPath)
	if err != nil {
		return "", err
	}
	g.firstDigest, err = g.recipe.digest(g.folderPath, sources)
	if err != nil {
		return "", err
	}

	programs, err := g.programs(ctx)
	if err != nil {
		return "", err
	}

	var manifest Manifest
	for i, subtask := range g.recipe.Subtasks {
		cases, err := g.subtask(ctx, programs, i, subtask)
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
	if err := g.checkUnchanged(sources); err != nil {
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

// programs builds every program the recipe runs. A program no test needs is not
// built, so a broken one never stops a run that never uses it.
func (g *generator) programs(ctx context.Context) (map[string]*Program, error) {
	programs := map[string]*Program{}
	build := func(role, path string, needed bool) error {
		if !needed || path == "" {
			return nil
		}
		prog, err := g.runner.Build(ctx, path)
		if err != nil {
			return fmt.Errorf("%s (%s): %w", role, filepath.Base(path), err)
		}
		programs[role] = prog
		return nil
	}

	var err error
	if err = build("validator", g.recipe.ValidatorPath, g.recipe.ValidatorPath != ""); err == nil {
		err = build("solution", g.recipe.SolutionPath, g.recipe.NeedSolution)
	}
	if err == nil {
		err = build("brute", g.recipe.BrutePath, g.recipe.NeedBrute)
	}
	if err == nil {
		err = build("checker", g.recipe.CheckerPath, g.recipe.NeedBrute)
	}
	if err == nil && g.recipe.NeedGenerator {
		generatorPath, genErr := g.recipe.generator()
		if genErr != nil {
			return nil, genErr
		}
		err = build("generator", generatorPath, true)
	}
	if err != nil {
		return nil, err
	}
	return programs, nil
}

// subtask makes one subtask's tests and returns the cases they became.
func (g *generator) subtask(ctx context.Context, programs map[string]*Program, index int, subtask RecipeSubtask) ([]Case, error) {
	var cases []Case
	checkedBefore := g.bruteSeen
	for position, generated := range expandedTests(subtask) {
		test := generated.Test
		input, answer, err := g.test(ctx, programs, testLabel(index+1, position+1, test), subtask, test, generated.Index)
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
	if g.bruteSeen == checkedBefore && !alreadyListed(g.unchecked, index+1) {
		// Nothing checked this subtask's answers twice: no brute program, or
		// none of its tests needed one.
		g.unchecked = append(g.unchecked, index+1)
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
func (g *generator) test(ctx context.Context, programs map[string]*Program, label string, subtask RecipeSubtask, test RecipeTest, index int) (input, answer []byte, err error) {
	input, err = g.input(ctx, programs, label, test, index)
	if err != nil {
		return nil, nil, g.fail(label, err, nil)
	}
	if len(bytes.TrimSpace(input)) == 0 {
		return nil, nil, g.fail(label, errors.New("the input is empty or holds only white space"), input)
	}
	if err = g.validate(ctx, programs, label, input); err != nil {
		return nil, nil, g.fail(label, err, input)
	}
	if answer, err = g.answer(ctx, programs, label, test, input); err != nil {
		return nil, nil, g.fail(label, err, input)
	}
	if answer, err = g.check(ctx, programs, label, subtask, test, input, answer); err != nil {
		return nil, nil, g.fail(label, err, input)
	}
	return input, answer, nil
}

// input makes one test's input: the hand file, or what the generator prints with
// the index this test stands for.
func (g *generator) input(ctx context.Context, programs map[string]*Program, label string, test RecipeTest, index int) ([]byte, error) {
	if file := strings.TrimSpace(test.File); file != "" {
		path, err := resolveInFolder(g.folderPath, file)
		if err != nil {
			return nil, fmt.Errorf("the input %q: %w", file, err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("the input %q: %w", file, err)
		}
		return data, nil
	}

	generator := programs["generator"]
	if generator == nil {
		return nil, errors.New("no generator was built for this test")
	}
	args, err := splitCommand(strings.TrimSpace(test.Cmd))
	if err != nil {
		return nil, err
	}
	out, err := g.runner.Run(ctx, generator, replaceIndex(args, index), nil)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// replaceIndex puts one index into every {i} of a command's arguments.
func replaceIndex(args []string, index int) []string {
	out := make([]string, len(args))
	for n, arg := range args {
		out[n] = strings.ReplaceAll(arg, "{i}", strconv.Itoa(index))
	}
	return out
}

// validate runs the validator on the input. It takes no arguments and reads the
// input from standard input; a non-zero exit is a refusal, and the validator's own
// output is shown as part of the error.
func (g *generator) validate(ctx context.Context, programs map[string]*Program, label string, input []byte) error {
	validator := programs["validator"]
	if validator == nil {
		return nil
	}
	if _, err := g.runner.Run(ctx, validator, nil, input); err != nil {
		return fmt.Errorf("the validator refused the input: %w", err)
	}
	return nil
}

// answer is the answer of one test: the ready answer file when the test has one,
// and the main solution's output otherwise.
func (g *generator) answer(ctx context.Context, programs map[string]*Program, label string, test RecipeTest, input []byte) ([]byte, error) {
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
		return nil, errors.New("no main solution was built for this test")
	}
	out, err := g.runner.Run(ctx, solution, nil, input)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// check compares the answer with the brute solution: through the checker when one
// is given, and token by token otherwise.
func (g *generator) check(ctx context.Context, programs map[string]*Program, label string, subtask RecipeSubtask, test RecipeTest, input, answer []byte) ([]byte, error) {
	if !subtask.Brute {
		return answer, nil
	}
	brute := programs["brute"]
	if brute == nil {
		return answer, nil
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
	return answer, g.runChecker(ctx, checker, label, input, produced, answer)
}

// runChecker writes the three files a checker reads and runs it on them:
// "checker input output answer", where output is the brute solution's and answer
// the main solution's. Exit 0 is a right answer, 1 and 2 a wrong one, and
// anything else is a checker that failed.
func (g *generator) runChecker(ctx context.Context, checker *Program, label string, input, slow, answer []byte) error {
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

// fail names a stopped test and keeps its input, once it exists, so it can be
// looked at. A later success takes the file away.
func (g *generator) fail(label string, cause error, input []byte) error {
	if len(input) > 0 {
		if path, err := writeFailedInput(g.outPath, input); err == nil {
			return fmt.Errorf("%s: %w; the input is in %s", label, cause, filepath.ToSlash(path))
		}
	}
	return fmt.Errorf("%s: %w", label, cause)
}

// writeFailedInput stores the input of one stopped test as <out>.failed.in, beside
// the output folder. outPath is already resolved inside CLAOJ_DIR, so the file
// cannot leave it, and an earlier one is simply replaced.
func writeFailedInput(outPath string, input []byte) (string, error) {
	path := failedInputPath(outPath)
	if err := os.WriteFile(path, input, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// failedInputPath is the file a stopped run keeps one input in.
func failedInputPath(outPath string) string { return outPath + failedInputSuffix }

// checkUnchanged hashes every file again after the last program ran, so the code
// covers the bytes that were actually used.
func (g *generator) checkUnchanged(sources []string) error {
	now, err := g.recipe.digest(g.folderPath, sources)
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
		fmt.Fprintf(&answer, "Subtasks %s have no brute solution, so their answers were not compared twice.\n", listNumbers(unchecked))
	}
	fmt.Fprintf(&answer, "The tests are in %s, %d bytes in all.\n", filepath.ToSlash(g.outPath), g.stored)
	fmt.Fprintf(&answer, "The next step is: %s problem <code>, folder %s, mode replace.\n", toolUploadTests, filepath.ToSlash(g.outPath))
	return answer.String()
}

// inputSize is one file's size as the summary shows it: bytes, KiB or MiB.
func inputSize(size int64) string {
	switch {
	case size < 1<<10:
		return fmt.Sprintf("%d bytes", size)
	case size < 1<<20:
		return fmt.Sprintf("%.1f KiB", float64(size)/float64(1<<10))
	default:
		return fmt.Sprintf("%.1f MiB", float64(size)/float64(1<<20))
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

// uncheckedSubtasks lists the subtask numbers no brute check covered, in order.
func (g *generator) uncheckedSubtasks() []int {
	var numbers []int
	for _, number := range g.unchecked {
		if !alreadyListed(numbers, number) {
			numbers = append(numbers, number)
		}
	}
	return numbers
}

func alreadyListed(list []int, number int) bool {
	for _, seen := range list {
		if seen == number {
			return true
		}
	}
	return false
}

func plural(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}

// --- small helpers ---

// testLabel names one test the way every error and the preview do.
func testLabel(subtask, position int, test RecipeTest) string {
	if cmd := strings.TrimSpace(test.Cmd); cmd != "" {
		return fmt.Sprintf("subtask %d test %d (%s)", subtask, position, cmd)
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

// store writes one input and one answer file with LF line endings.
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
