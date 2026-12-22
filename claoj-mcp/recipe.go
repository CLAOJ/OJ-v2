package main

// The recipe of generate_tests: gen.json is read strictly and then prepared, so
// every path in it is resolved inside the recipe folder, every program a test
// names is found, every hand file is there, and the tests fit in one call. A
// caller that builds a Recipe in memory (an import) runs prepare itself. See the
// '## generate_tests' section of docs/superpowers/specs/2026-12-22-claoj-mcp-generate-polygon-design.md.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	// recipeName is the file the recipe is read from, inside the recipe folder.
	recipeName = "gen.json"
	// defaultRunLimit is how long one program may run when gen.json says nothing.
	defaultRunLimit = 10 * time.Second
	// minRunLimitSeconds and maxRunLimitSeconds are the limits gen.json may give.
	// Below the small one a Duration would round to 0, which the Runner reads as
	// "no limit at all", so a small number is refused instead.
	minRunLimitSeconds = 0.1
	maxRunLimitSeconds = 60.0

	// maxGeneratedTests is how many tests one call may make in total.
	maxGeneratedTests = 2000
)

// generatorExts are the extensions tried for a command word that carries no
// extension, in the order they are looked for and named in an error.
var generatorExts = []string{".cpp", ".cc", ".cxx", ".py"}

// maxGeneratedBytes is how much one call may store in total. It is a variable so
// a test can shrink it, the way the manifest limits are.
var maxGeneratedBytes = int64(1) << 30

// helperExts are the local files a C++ or Python program can include beside it.
// They are covered by the confirm code but are not programs to run.
var helperExts = []string{".h", ".hpp", ".hh", ".inc", ".py"}

// Recipe is gen.json: the programs to run and the subtasks to make. It is read
// strictly, so an unknown field is an error instead of a silent guess. The fields
// without a json tag are filled in by prepare.
type Recipe struct {
	Validator        string          `json:"validator"`
	Solution         string          `json:"solution"`
	Brute            string          `json:"brute"`
	Checker          string          `json:"checker"`
	TimeLimitSeconds float64         `json:"time_limit_seconds"`
	Subtasks         []RecipeSubtask `json:"subtasks"`

	GeneratorDir   string            `json:"-"` // the folder the cmd programs are looked up in, relative to the recipe folder
	GeneratorPath  string            `json:"-"` // the resolved generator folder
	ValidatorPath  string            `json:"-"`
	SolutionPath   string            `json:"-"`
	BrutePath      string            `json:"-"`
	CheckerPath    string            `json:"-"`
	GeneratorPaths map[string]string `json:"-"` // the program each command word runs, by word
	TimeLimit      time.Duration     `json:"-"`
	NeedGenerator  bool              `json:"-"`
	NeedSolution   bool              `json:"-"`
	NeedBrute      bool              `json:"-"`

	prepared bool // prepare ran, so every path below is resolved
	fromFile bool // the recipe came from gen.json on disk, so gen.json is part of it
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
// file; with one the test needs no solution.
type RecipeTest struct {
	File   string `json:"file"`
	Cmd    string `json:"cmd"`
	From   int    `json:"from"`
	To     int    `json:"to"`
	Answer string `json:"-"`

	// group is the Polygon group, which a testlib validator is told about.
	group string
}

// loadRecipe reads <folder>/gen.json and prepares what it describes.
func loadRecipe(folder string) (Recipe, error) {
	var recipe Recipe
	data, err := os.ReadFile(filepath.Join(folder, recipeName))
	if err != nil {
		return Recipe{}, fmt.Errorf("%s/%s: %w", folder, recipeName, err)
	}
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, utf8BOM)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&recipe); err != nil {
		return Recipe{}, fmt.Errorf("%s: %w", recipeName, err)
	}
	var trailing json.RawMessage
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return Recipe{}, fmt.Errorf("%s: data after the recipe", recipeName)
	}
	recipe.fromFile = true

	// A recipe on disk always answers with a program of its own; only an import
	// may leave tests with ready answer files and no solution.
	if strings.TrimSpace(recipe.Solution) == "" {
		return Recipe{}, fmt.Errorf("%s needs a main solution: every test needs an answer to run against", recipeName)
	}
	if err := recipe.prepare(folder); err != nil {
		return Recipe{}, err
	}
	return recipe, nil
}

// prepare checks a recipe and resolves every path in it inside the recipe folder,
// so nothing below has to guess where a file is. It is the whole of what
// loadRecipe does after decoding, so a recipe an import builds in memory is
// prepared the same way.
func (r *Recipe) prepare(folder string) error {
	if err := r.check(); err != nil {
		return err
	}
	if err := r.resolvePaths(folder); err != nil {
		return err
	}
	if err := r.resolveGenerators(); err != nil {
		return err
	}
	if err := r.checkHandFiles(folder); err != nil {
		return err
	}
	if err := r.countTests(); err != nil {
		return err
	}
	r.prepared = true
	return nil
}

// check refuses a recipe that cannot be made, fills in the time limit and works
// out which programs the tests need.
func (r *Recipe) check() error {
	if len(r.Subtasks) == 0 {
		return fmt.Errorf("%s names no subtasks: at least one is needed", recipeName)
	}
	if r.TimeLimitSeconds == 0 {
		r.TimeLimitSeconds = defaultRunLimit.Seconds()
	}
	if r.TimeLimitSeconds < minRunLimitSeconds || r.TimeLimitSeconds > maxRunLimitSeconds {
		return fmt.Errorf("the time limit is %g seconds: give one between %g and %g, or none",
			r.TimeLimitSeconds, minRunLimitSeconds, maxRunLimitSeconds)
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
			// A subtask marked brute is always compared, a ready answer file
			// included, so the brute program is needed whenever one is marked.
			r.NeedBrute = r.NeedBrute || subtask.Brute
		}
	}
	if r.NeedSolution && strings.TrimSpace(r.Solution) == "" {
		return errors.New("a test has no answer of its own, so the recipe needs a main solution to answer it")
	}
	return nil
}

// countTests refuses a recipe with more tests than one call may make. The count
// is arithmetic, not a list: a range of billions must be refused, not expanded.
func (r *Recipe) countTests() error {
	var total int64
	for i, subtask := range r.Subtasks {
		for j, test := range subtask.Tests {
			total += testCount(test)
			if total > maxGeneratedTests {
				return fmt.Errorf("subtask %d test %d: the recipe asks for %d tests in all, and %s makes at most %d: split it",
					i+1, j+1, total, toolGenerateTests, maxGeneratedTests)
			}
		}
	}
	return nil
}

// testCount is how many tests one recipe entry becomes: every index of a range a
// command uses, and one for everything else. It is counted so that it cannot
// overflow: a range wider than the limit reports the limit plus one, and any
// range crossing the ends of int64 counts as wider than the limit.
func testCount(test RecipeTest) int64 {
	if hasIndex(strings.TrimSpace(test.Cmd), test) {
		steps := uint64(test.To) - uint64(test.From)
		if steps >= uint64(maxGeneratedTests) {
			return int64(maxGeneratedTests) + 1
		}
		return int64(steps) + 1
	}
	return 1
}

// hasIndex reports whether a test's command runs {i} over a range that goes up.
// checkTest has already refused a command with {i} and no such range, so the two
// together decide it here.
func hasIndex(cmd string, test RecipeTest) bool {
	return cmd != "" && strings.Contains(cmd, "{i}") && test.To >= test.From && test.To >= 1
}

// generatedTest is one test a recipe expands to: one input, one answer and one
// pair of files. Index is the {i} value the command runs with, 0 when the
// command has no {i}.
type generatedTest struct {
	Test  RecipeTest
	Index int
}

// expandedTests lists the tests one subtask holds, in the order they are made.
// prepare has already counted them, so this runs only once the count fits.
func expandedTests(subtask RecipeSubtask) []generatedTest {
	var tests []generatedTest
	for _, test := range subtask.Tests {
		if hasIndex(strings.TrimSpace(test.Cmd), test) {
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
		r.GeneratorPath = filepath.Clean(folder)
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

// resolveGenerators finds the program every command word names, in the generator
// folder. A word with an extension is that file; a word without one is looked
// for as .cpp, .cc, .cxx and .py, and neither is there or is there twice is an
// error naming what was looked for.
func (r *Recipe) resolveGenerators() error {
	if !r.NeedGenerator {
		return nil
	}
	folder := r.GeneratorPath
	r.GeneratorPaths = map[string]string{}
	for _, word := range generatorWords(*r) {
		var found []string
		for _, name := range generatorNames(word) {
			path, err := resolveInFolder(folder, name)
			if err != nil {
				return fmt.Errorf("the program %q: %w", word, err)
			}
			if fileExists(path) {
				found = append(found, path)
			}
		}
		switch len(found) {
		case 0:
			return fmt.Errorf("the generator folder %s holds no %s: keep one of them there",
				filepath.ToSlash(folder), strings.Join(generatorNames(word), ", "))
		case 1:
			if languageOf(found[0]) == langOther {
				return fmt.Errorf("the program %q is not a program the runner can use: keep it as .cpp, .cc, .cxx or .py", word)
			}
			r.GeneratorPaths[word] = found[0]
		default:
			return fmt.Errorf("the generator folder holds both %s: keep one of them",
				strings.Join(foundNames(found), " and "))
		}
	}
	return nil
}

// generatorNames are the file names a command word can stand for: itself when it
// carries an extension, and every extension tried otherwise.
func generatorNames(word string) []string {
	if filepath.Ext(word) != "" {
		return []string{word}
	}
	names := make([]string, 0, len(generatorExts))
	for _, ext := range generatorExts {
		names = append(names, word+ext)
	}
	return names
}

// foundNames returns the file names of resolved paths.
func foundNames(paths []string) []string {
	names := make([]string, 0, len(paths))
	for _, path := range paths {
		names = append(names, filepath.Base(path))
	}
	return names
}

// generatorWords lists the programs the tests name, sorted, so they are found and
// built in the same order every time.
func generatorWords(r Recipe) []string {
	seen := map[string]bool{}
	var words []string
	for _, subtask := range r.Subtasks {
		for _, test := range subtask.Tests {
			cmd := strings.TrimSpace(test.Cmd)
			if cmd == "" {
				continue
			}
			parsed, err := splitCmd(cmd)
			if err != nil {
				continue // checkCommand names a command that cannot be split
			}
			if !seen[parsed.Word] {
				seen[parsed.Word] = true
				words = append(words, parsed.Word)
			}
		}
	}
	sort.Strings(words)
	return words
}

// handFile is one file a test names by hand, with the test it belongs to.
type handFile struct {
	Subtask  int
	Position int
	What     string // "input" or "answer"
	Name     string
}

// handFiles lists every file a test names by hand: its input file and its answer
// file. Both are read as they are, so both belong in the code.
func (r Recipe) handFiles() []handFile {
	var files []handFile
	for i, subtask := range r.Subtasks {
		for j, test := range subtask.Tests {
			for _, file := range []struct {
				what string
				name string
			}{{"input", test.File}, {"answer", test.Answer}} {
				if trimmed := strings.TrimSpace(file.name); trimmed != "" {
					files = append(files, handFile{Subtask: i + 1, Position: j + 1, What: file.what, Name: trimmed})
				}
			}
		}
	}
	return files
}

// checkHandFiles checks that every file a test names by hand is there, inside the
// recipe folder, and really a file. The first call runs this, so a code is never
// issued for a file the run would stop on.
func (r Recipe) checkHandFiles(folder string) error {
	for _, file := range r.handFiles() {
		what := fmt.Sprintf("subtask %d test %d: the %s file %q", file.Subtask, file.Position, file.What, file.Name)
		path, err := resolveInFolder(folder, file.Name)
		if err != nil {
			return fmt.Errorf("%s: %w", what, err)
		}
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("%s is not in the recipe folder: keep it there", what)
		}
		if info.IsDir() {
			return fmt.Errorf("%s is a folder, not a file", what)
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

// command is one cmd command taken apart: the program it names and the arguments
// that follow. The runner puts the program itself first, so a call passes Args and
// not the whole command.
type command struct {
	Word string
	Args []string
}

// splitCmd takes one command apart the only way the tool does: through
// splitCommand, so a quoted word is one word and the program name is never
// counted twice. Every reader of a command, the checks and the run included, uses
// this.
func splitCmd(cmd string) (command, error) {
	args, err := splitCommand(cmd)
	if err != nil {
		return command{}, err
	}
	if len(args) == 0 {
		return command{}, errors.New("the command runs no program")
	}
	return command{Word: args[0], Args: args[1:]}, nil
}

// checkCommand checks the command that makes one input: its first word names one
// program in the generator folder, and {i} only with a range that goes up.
func checkCommand(subtask, position int, cmd string, test RecipeTest) error {
	parsed, err := splitCmd(cmd)
	if err != nil {
		return fmt.Errorf("subtask %d test %d: %w", subtask, position, err)
	}
	name := parsed.Word
	if strings.ContainsRune(name, '/') || strings.ContainsRune(name, '\\') {
		return fmt.Errorf("subtask %d test %d: %q names a program in the generator folder, so it holds no path: use the program's file name", subtask, position, name)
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

// programs lists the program files the run really builds and runs, sorted: the
// validator, the main solution when a test needs one, the brute solution and the
// checker when a subtask is marked brute, and every generator a command names.
func (r Recipe) programs() []string {
	var programs []string
	add := func(path string) {
		if path != "" {
			programs = append(programs, path)
		}
	}
	add(r.ValidatorPath)
	if r.NeedSolution {
		add(r.SolutionPath)
	}
	if r.NeedBrute {
		add(r.BrutePath)
		add(r.CheckerPath)
	}
	for _, word := range generatorWords(r) {
		add(r.GeneratorPaths[word])
	}
	return sortedUnique(programs)
}

// sources lists every file the run reads: the programs it runs, and every local
// file a program can include beside them. One code covers the bytes of all of
// them, and the run hashes them again before it moves the folder into place.
func (r Recipe) sources(folder string) ([]string, error) {
	folders := map[string]bool{filepath.Clean(folder): true}
	if r.GeneratorPath != "" {
		folders[r.GeneratorPath] = true
	}
	for _, program := range r.programs() {
		folders[filepath.Dir(program)] = true
	}

	var files []string
	for _, folder := range sortedFolders(folders) {
		helper, err := helperFiles(folder)
		if err != nil {
			return nil, err
		}
		files = append(files, helper...)
	}
	return append(sortedUnique(files), r.programs()...), nil
}

// helperFiles lists the files a program can include, directly in one folder.
func helperFiles(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var found []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if containsString(helperExts, strings.ToLower(filepath.Ext(entry.Name()))) {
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

// digest is the fingerprint of every file the run reads: the recipe itself, its
// gen.json when it came from one, the programs, the local files beside them and
// every hand file, with their bytes. A recipe built in memory has no gen.json, so
// the fingerprint does not ask for one.
func (r Recipe) digest(folder string, sources []string) (string, error) {
	parts := []any{r.recipeParts()}
	if r.fromFile {
		parts = append(parts, fileDigest(recipeName, filepath.Join(folder, recipeName)))
	}
	for _, source := range sources {
		parts = append(parts, fileDigest(source, source))
	}
	for _, hand := range r.handFiles() {
		parts = append(parts, fileDigest(hand.Name, filepath.Join(folder, hand.Name)))
	}
	return fingerprint(parts...), nil
}

// recipeParts is the recipe's own content, so a changed recipe is a new request.
func (r Recipe) recipeParts() any {
	generators := map[string]string{}
	for word, path := range r.GeneratorPaths {
		generators[word] = filepath.Base(path)
	}
	return []any{r.Validator, r.Solution, r.Brute, r.Checker, r.GeneratorDir, r.TimeLimitSeconds, r.Subtasks, generators}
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
