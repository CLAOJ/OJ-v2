package main

// import_polygon: turns a Polygon package into tests for upload_tests, plus the
// exact calls that set the problem up. It contacts nobody. Programs from the
// package run only after a one-time code that covers the bytes of the zip.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	toolImportPolygon = "import_polygon"
	nextStepsName     = "next-steps.md"
	testlibArgs       = `{"type":"testlib","lang":"CPP17"}`
	// maxCheckedSolutions is what one check_solutions call takes.
	maxCheckedSolutions = 20
)

type importInput struct {
	Package string `json:"package" jsonschema:"the package zip downloaded from Polygon, inside CLAOJ_DIR"`
	Out     string `json:"out" jsonschema:"the folder to make inside CLAOJ_DIR; it must not exist yet"`
	Code    string `json:"code" jsonschema:"the code the problem will have on CLAOJ: letters, digits, underscore, dot and dash"`
	Confirm string `json:"confirm,omitempty" jsonschema:"the code the first call returned, when it returned one"`
}

func (app *App) importPolygon(ctx context.Context, req *mcp.CallToolRequest, in importInput) (*mcp.CallToolResult, any, error) {
	app.GenerateMu.Lock()
	defer app.GenerateMu.Unlock()
	text, err := app.runImport(ctx, in)
	if err != nil {
		return nil, nil, err
	}
	return app.text(text), nil, nil
}

func (app *App) runImport(ctx context.Context, in importInput) (string, error) {
	code, err := checkedCode(toolImportPolygon, in.Code)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(in.Package) == "" || strings.TrimSpace(in.Out) == "" {
		return "", fmt.Errorf("%s needs the package zip and the folder to make", toolImportPolygon)
	}
	zipPath, err := app.Files.Resolve(strings.TrimSpace(in.Package))
	if err != nil {
		return "", fmt.Errorf("the package: %w", err)
	}
	out, err := app.Files.Resolve(strings.TrimSpace(in.Out))
	if err != nil {
		return "", fmt.Errorf("the output folder: %w", err)
	}
	if err := checkOutput(out, zipPath); err != nil {
		return "", err
	}
	zipHash, err := hashFile(zipPath)
	if err != nil {
		return "", fmt.Errorf("the package: %w", err)
	}

	// Everything is made in a hidden folder beside the output and moved at the
	// end, so a failure leaves nothing. After the move this removes nothing.
	staging, err := os.MkdirTemp(filepath.Dir(out), ".import-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(staging)
	folder := filepath.Join(staging, "package")
	if err := unpackPackage(zipPath, folder); err != nil {
		return "", err
	}
	if now, err := hashFile(zipPath); err != nil || now != zipHash {
		return "", errors.New("the package changed while it was being read: try again")
	}
	pkg, err := readPolygon(folder)
	if err != nil {
		return "", err
	}
	recipe, notes, err := pkg.recipe()
	if err != nil {
		return "", err
	}
	if err := recipe.prepare(folder); err != nil {
		return "", fmt.Errorf("the package: %w", err)
	}
	notes = append(notes, pkg.Unknown...)

	if programs := recipe.programs(); len(programs) > 0 {
		if missing := NewRunner("", 0).Missing(programs); len(missing) > 0 {
			return "", errors.New(missingText(missing) + " Or " + needFullPackage + ", and nothing has to run.")
		}
		print := fingerprint(toolImportPolygon, zipPath, zipHash, out, code)
		if strings.TrimSpace(in.Confirm) == "" {
			// The code comes first: a very long list is cut at the end.
			return fmt.Sprintf("Nothing has run yet. Some test files are not in the package, so its programs have to run to make them. "+
				"They come from the package and run on this computer with your own access. After the user agrees, run %s again with confirm %q. "+
				"The code works once, for this exact package, and lasts %s.\n\nPrograms:\n%sTests:\n%s%s",
				toolImportPolygon, app.Confirm.Issue(print), confirmationLifetime, programList(recipe), testList(recipe), notesText(notes)), nil
		}
		if err := app.Confirm.Use(strings.TrimSpace(in.Confirm), print); err != nil {
			return "", err
		}
	}

	tests := filepath.Join(staging, "tests")
	if _, err := generate(ctx, app.Files, folder, recipe, tests); err != nil {
		var failure *TestFailure
		if errors.As(err, &failure) {
			failure.outPath = out // the staging folder is about to go
		}
		return "", stopped(ctx, err)
	}
	steps, err := app.nextSteps(code, out, pkg, recipe, notes)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(staging, nextStepsName), []byte(steps), 0o644); err != nil {
		return "", err
	}
	if _, err := os.Lstat(out); err == nil {
		return "", fmt.Errorf("%s appeared while the package was being imported", filepath.ToSlash(out))
	}
	// MkdirTemp makes a folder only its owner can open.
	if err := os.Chmod(staging, 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(staging, out); err != nil {
		return "", fmt.Errorf("the output folder could not be put in place: %w", err)
	}
	os.Remove(failedInputPath(out))
	return steps, nil
}

func hashFile(name string) (string, error) {
	file, err := os.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func notesText(notes []string) string {
	if len(notes) == 0 {
		return ""
	}
	return "Look at these:\n- " + strings.Join(notes, "\n- ") + "\n"
}

// nextSteps is the answer, also kept as next-steps.md: what was made and the
// exact calls that set the problem up.
func (app *App) nextSteps(code, out string, pkg *PolygonPackage, recipe Recipe, notes []string) (string, error) {
	folder, err := filepath.Rel(app.Files.root, out)
	if err != nil {
		return "", err
	}
	folder = filepath.ToSlash(folder)
	inPackage := func(name string) string { return path.Join(folder, "package", name) }

	statement := "The package has no LaTeX statement: write the description by hand."
	if len(pkg.Statements) > 0 {
		var files []string
		for _, st := range pkg.Statements {
			files = append(files, inPackage(st.Path))
		}
		statement = "Replace the description with the statement, converted from LaTeX and reviewed by the user: " + quoted(files) + "."
	}
	create := map[string]any{"action": "adminProblemCreate", "body": map[string]any{
		"code": code, "name": pkg.name(code), "description": "TODO: the statement", "points": 1, "allowed_lang_ids": []int{},
		"partial": len(recipe.Subtasks) > 1, "is_public": false,
		"time_limit": float64(pkg.TimeLimitMS) / 1000, "memory_limit": (pkg.MemoryLimitBytes + 1023) / 1024,
	}}

	form := map[string]any{"type": formTypeConfig, "checker": "standard", "grader": "standard"}
	files := map[string]string{}
	switch {
	case pkg.Interactor != "":
		form["grader"], form["grader_args"], files["custom_grader"] = "interactive", testlibArgs, inPackage(pkg.Interactor)
	case pkg.Checker != "":
		form["checker"], form["checker_args"], files["custom_checker"] = "bridged", testlibArgs, inPackage(pkg.Checker)
	default:
		notes = append(notes, "no testlib checker is set, so CLAOJ's standard checker compares the output")
	}
	config := map[string]any{"action": actionDataUpload, "path_params": map[string]string{"code": code}, "form": form}
	if len(files) > 0 {
		config["files"] = files
	}

	solutions, skipped, newer := pkg.solutionChecks(inPackage)
	if len(newer) > 0 {
		notes = append(notes, "written for a C++ newer than C++17, so they may not compile as CPP17: "+quoted(newer))
	}
	if len(skipped) > 0 {
		notes = append(notes, "solutions to check by hand: "+strings.Join(skipped, "; "))
	}

	var answer strings.Builder
	count, points := 0, 0
	for _, subtask := range recipe.Subtasks {
		count += len(expandedTests(subtask))
		points += subtask.Points
	}
	fmt.Fprintf(&answer, "%s made %s: %d tests in %s, %d points. Nothing was sent to CLAOJ.\n%s\n", toolImportPolygon, folder,
		count, subtasksWord(len(recipe.Subtasks)), points, notesText(notes))
	fmt.Fprintf(&answer, "The next calls, in this order. Show each one to the user first.\n")
	step := 0
	add := func(note, tool string, arguments any) {
		step++
		var data strings.Builder
		encoder := json.NewEncoder(&data)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		encoder.Encode(arguments) // maps, strings and numbers always encode
		fmt.Fprintf(&answer, "\n%d. %s %s\n\n```json\n%s```\n", step, tool, note, data.String())
	}
	add("lists the languages and their ids.", toolRead, map[string]any{"action": "languageList"})
	add("makes the hidden problem. Put the ids of the languages the user wants in allowed_lang_ids: with none, CLAOJ refuses every submission. "+
		statement+" Ask the user for the points: 1 is only a placeholder.", toolChange, create)
	add("sets the checker.", toolChange, config)
	add("uploads the tests, with its own preview.", toolUploadTests, map[string]any{"problem": code, "folder": folder + "/tests", "mode": "replace"})
	for len(solutions) > 0 {
		n := min(len(solutions), maxCheckedSolutions)
		add("submits the package's solutions under the user's name.", toolCheckSolutions, map[string]any{"problem": code, "solutions": solutions[:n]})
		solutions = solutions[n:]
	}
	return answer.String(), nil
}

// name is the English name, else the first one by language, else the code.
func (p *PolygonPackage) name(code string) string {
	if name := p.Names["english"]; name != "" {
		return name
	}
	languages := make([]string, 0, len(p.Names))
	for language := range p.Names {
		languages = append(languages, language)
	}
	sort.Strings(languages)
	for _, language := range languages {
		if p.Names[language] != "" {
			return p.Names[language]
		}
	}
	return code
}

var newerCppRe = regexp.MustCompile(`\+\+2[0-9]`)

var polygonVerdicts = map[string]string{
	"main": "AC", "accepted": "AC", "wrong-answer": "WA",
	"time-limit-exceeded": "TLE", "memory-limit-exceeded": "MLE",
}

// solutionChecks lists the solutions with one certain verdict and one known
// language, and describes the others for the user.
func (p *PolygonPackage) solutionChecks(inPackage func(string) string) (checks []solutionInput, skipped, newer []string) {
	for _, solution := range p.Solutions {
		expect := polygonVerdicts[solution.Tag]
		language := ""
		switch {
		case strings.HasPrefix(solution.Type, "cpp."):
			language = "CPP17"
		case strings.HasPrefix(solution.Type, "python.3"), strings.HasPrefix(solution.Type, "python.pypy3"):
			language = "PY3"
		}
		if expect == "" || language == "" {
			skipped = append(skipped, fmt.Sprintf("%q (tag %q, type %q)", short(inPackage(solution.Path)), short(solution.Tag), short(solution.Type)))
			continue
		}
		if newerCppRe.MatchString(solution.Type) {
			newer = append(newer, inPackage(solution.Path))
		}
		checks = append(checks, solutionInput{Path: inPackage(solution.Path), Language: language, Expect: expect})
	}
	return checks, skipped, newer
}
