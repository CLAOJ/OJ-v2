package main

// Tests for generate_tests: a recipe of local programs and a gen.json turned into
// a test folder that upload_tests accepts. Every test drives the tool through a
// connected session, because the point of the tool is that nothing is written and
// no program runs before a valid confirm code.

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// requirePython skips a test only when no interpreter runs Python here.
func requirePython(t *testing.T) {
	t.Helper()
	if _, ok := NewRunner(t.TempDir(), time.Second).pickPython(); !ok {
		t.Skip("no working Python here")
	}
}

// --- the programs the tests run ---

// genPy prints the number it is given.
// A Python program is run with the words of the command after the program's own
// name: "gen 5 1" gives sys.argv[1] == "5" and sys.argv[2] == "1", because
// sys.argv[0] is the program itself.

const genPy = "import sys\nsys.stdout.buffer.write((str(int(sys.argv[1])) + '\\n').encode())\n"

// genEcho prints its first argument, whatever it is.
const genEcho = "import sys\nsys.stdout.buffer.write((sys.argv[1] + '\\n').encode())\n"

// sumPy adds every number on standard input.
const sumPy = "import sys\nnumbers = [int(word) for word in sys.stdin.buffer.read().decode().split()]\n" +
	"sys.stdout.buffer.write((str(sum(numbers)) + '\\n').encode())\n"

// sumBrutePy is the same total written the long way, so a checker has a real
// second answer to compare with.
const sumBrutePy = "import sys\nnumbers = [int(word) for word in sys.stdin.buffer.read().split()]\n" +
	"total = 0\nfor number in numbers:\n    total += number\nsys.stdout.buffer.write((str(total) + '\\n').encode())\n"

// valPy is a validator that accepts numbers only.
const valPy = "import sys\nwords = sys.stdin.buffer.read().decode().split()\n" +
	"if not words:\n    sys.stderr.write('the input is empty\\n')\n    sys.exit(1)\n" +
	"for word in words:\n    try:\n        int(word)\n    except ValueError:\n        sys.stderr.write('not a number: ' + word + '\\n')\n        sys.exit(1)\n"

// crashPy fails with text on standard error.
const crashPy = "import sys\nsys.stdin.buffer.read()\nsys.stderr.write('boom\\n')\nsys.exit(3)\n"

// checkCpp compares the brute output with the main answer as numbers, so two
// answers written differently still pass.
const checkCpp = "#include <cmath>\n#include <cstdlib>\n#include <fstream>\n#include <iostream>\n" +
	"static bool number(const char* path, double& value) {\n" +
	"  std::ifstream in(path);\n  if (!(in >> value)) return false;\n  return true;\n}\n" +
	"int main(int argc, char** argv) {\n" +
	"  if (argc < 4) { std::cerr << \"the checker needs input, output and answer\\n\"; return 3; }\n" +
	"  double slow = 0, answer = 0;\n" +
	"  if (!number(argv[2], slow) || !number(argv[3], answer)) { std::cerr << \"not a number\\n\"; return 3; }\n" +
	"  if (std::fabs(slow - answer) > 1e-9) { std::cerr << \"the answers differ\\n\"; return 1; }\n" +
	"  return 0;\n}\n"

// --- the fixture ---

// generateFixture is a connected server over a fake CLAOJ that counts every
// request, so a test can prove generate_tests contacts nothing.
type generateFixture struct {
	session *mcp.ClientSession
	app     *App
	root    string
	site    *fakeCLAOJ
}

func connectGenerate(t *testing.T) (*generateFixture, *mcp.ClientSession) {
	t.Helper()
	site := &fakeCLAOJ{}
	session, app := connectTools(t, []byte(testDescription), site.handler())
	return &generateFixture{session: session, app: app, root: app.Files.root, site: site}, session
}

// write puts one file inside CLAOJ_DIR, making the folders it needs, and returns
// the path as a tool argument takes it.
func (f *generateFixture) write(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(f.root, filepath.FromSlash(name))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return name
}

// recipe writes one gen.json into a folder.
func (f *generateFixture) recipe(t *testing.T, folder string, recipe any) {
	t.Helper()
	data, err := json.Marshal(recipe)
	require.NoError(t, err)
	f.write(t, folder+"/gen.json", string(data))
}

// preview runs the first call and returns its text.
func (f *generateFixture) preview(t *testing.T, in map[string]any) string {
	t.Helper()
	text, isError := call(t, f.session, toolGenerateTests, in)
	require.False(t, isError, text)
	return text
}

// run previews and then confirms, and returns the second answer.
func (f *generateFixture) run(t *testing.T, in map[string]any) (string, bool) {
	t.Helper()
	code := confirmCode(t, f.preview(t, in))
	return call(t, f.session, toolGenerateTests, arguments(in, map[string]any{"confirm": code}))
}

// confirm runs one code against the same arguments.
func (f *generateFixture) confirm(t *testing.T, code string, in map[string]any) (string, bool) {
	t.Helper()
	return call(t, f.session, toolGenerateTests, arguments(in, map[string]any{"confirm": code}))
}

// requests is how many times the fake CLAOJ was asked.
func (f *generateFixture) requests() int { return f.site.count() }

// folderFiles reads every file of a folder inside CLAOJ_DIR, by file name.
func folderFiles(t *testing.T, root, folder string) map[string]string {
	t.Helper()
	path, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(folder)))
	require.NoError(t, err)
	entries, err := os.ReadDir(path)
	require.NoError(t, err)
	files := make(map[string]string, len(entries))
	for _, entry := range entries {
		require.False(t, entry.IsDir(), "%s/%s is a folder", folder, entry.Name())
		data, err := os.ReadFile(filepath.Join(path, entry.Name()))
		require.NoError(t, err)
		files[entry.Name()] = string(data)
	}
	return files
}

// hiddenFolders lists the folders a run left behind beside the target, which a
// failure must take back with it.
func hiddenFolders(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	var found []string
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			found = append(found, entry.Name())
		}
	}
	return found
}

// readBytes reads one file.
func readBytes(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

// manyTests is a recipe whose one subtask holds count tests, each of two.
func manyTests(count int) string {
	tests := strings.TrimSuffix(strings.Repeat(`{"cmd":"gen 1 {i}","from":1,"to":2},`, count), ",")
	return `{"solution":"sol.py","subtasks":[{"points":1,"tests":[` + tests + `]}]}`
}

// sortedNames returns the keys of a file map, sorted.
func sortedNames(files map[string]string) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// --- the tests ---

func TestGenerateTestsEndToEnd(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.write(t, "rec/val.py", valPy)
	f.write(t, "rec/hand/1.in", "7\r\n")
	f.recipe(t, "rec", map[string]any{
		"validator":          "val.py",
		"solution":           "sol.py",
		"time_limit_seconds": 5,
		"subtasks": []any{
			map[string]any{"points": 30, "pretest": true, "tests": []any{
				map[string]any{"file": "hand/1.in"},
				map[string]any{"cmd": "gen {i}", "from": 1, "to": 3},
			}},
			map[string]any{"points": 70, "tests": []any{
				map[string]any{"cmd": "gen {i}", "from": 2, "to": 3},
			}},
		},
	})

	in := map[string]any{"folder": "rec", "out": "tests"}
	preview := f.preview(t, in)
	require.Contains(t, preview, "These programs run on this computer with your own access.")
	require.Contains(t, preview, "gen.py")
	require.Contains(t, preview, "subtask 1: 4 tests, 30 points, pretest")
	require.Contains(t, preview, "subtask 2: 2 tests, 70 points")
	require.Contains(t, preview, "5s")
	require.Contains(t, preview, "a program that prints more than 256 MiB is stopped")
	require.NotContains(t, preview, "cut at")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))

	done, isError := f.run(t, in)
	require.False(t, isError, done)
	require.Zero(t, f.requests(), "generate_tests never asks CLAOJ")

	// Subtask 1 is the hand file plus {i} 1 to 3; subtask 2 is {i} 2 to 3.
	pkg, err := LoadPackage(f.app.Files, "tests")
	require.NoError(t, err)
	require.Len(t, pkg.Subtasks, 2)
	require.Equal(t, []int{30, 70}, []int{pkg.Subtasks[0].Points, pkg.Subtasks[1].Points})
	require.True(t, pkg.Subtasks[0].Pretest)
	require.Equal(t, []int{4, 2}, []int{pkg.Subtasks[0].Cases, pkg.Subtasks[1].Cases})

	files := folderFiles(t, f.root, "tests")
	require.ElementsMatch(t, []string{
		"tests.json",
		"01-01.in", "01-01.out", "01-02.in", "01-02.out", "01-03.in", "01-03.out", "01-04.in", "01-04.out",
		"02-01.in", "02-01.out", "02-02.in", "02-02.out",
	}, sortedNames(files))
	require.Equal(t, "7\n", files["01-01.in"], "a hand input is stored with LF endings")
	require.Equal(t, "7\n", files["01-01.out"])
	require.Equal(t, "1\n", files["01-02.in"])
	require.Equal(t, "1\n", files["01-02.out"])
	require.Equal(t, "3\n", files["01-04.out"])
	require.Equal(t, "2\n", files["02-01.in"])
	require.Equal(t, "2\n", files["02-01.out"])
	require.Equal(t, "3\n", files["02-02.out"])
	for name, content := range files {
		require.NotContains(t, content, "\r", "%s holds CRLF line endings", name)
	}

	require.Contains(t, done, "subtask 1: 4 tests, 30 points, pretest, largest input 2 bytes")
	require.Contains(t, done, "subtask 2: 2 tests, 70 points, largest input 2 bytes")
	require.Contains(t, done, "No slow solution checked the answers of: subtask 1, 2.")
	require.Contains(t, done, filepath.ToSlash(filepath.Join(f.root, "tests")))
	require.Contains(t, done, toolUploadTests)
	require.Empty(t, hiddenFolders(t, f.root))
	require.NoFileExists(t, filepath.Join(f.root, "tests.failed.in"))
}

func TestGenerateStopsWhenBruteDisagrees(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	// The two answers are long, so the cut is visible, and they differ, so the
	// run stops on this test.
	f.write(t, "rec/gen.py", "import sys\nsys.stdout.buffer.write(('9' * 300 + '\\n').encode())\n")
	f.write(t, "rec/sol.py", "import sys\nsys.stdout.buffer.write(('8' * 300 + '\\n').encode())\n")
	f.write(t, "rec/brute.py", "import sys\nsys.stdout.buffer.write(('7' * 300 + '\\n').encode())\n")
	f.write(t, "rec/val.py", valPy)
	f.recipe(t, "rec", map[string]any{
		"validator": "val.py", "solution": "sol.py", "brute": "brute.py",
		"subtasks": []any{map[string]any{"points": 20, "brute": true, "tests": []any{
			map[string]any{"cmd": "gen big"},
		}}},
	})

	failed, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, "subtask 1 test 1 (gen big)")
	require.Contains(t, failed, "sol.py")
	require.Contains(t, failed, "brute.py")
	require.Contains(t, failed, strings.Repeat("8", maxProgramOutputRunes))
	require.Contains(t, failed, strings.Repeat("7", maxProgramOutputRunes))
	require.NotContains(t, failed, strings.Repeat("8", maxProgramOutputRunes+1))
	require.NotContains(t, failed, strings.Repeat("7", maxProgramOutputRunes+1))

	require.NoDirExists(t, filepath.Join(f.root, "tests"))
	require.Empty(t, hiddenFolders(t, f.root))
	require.FileExists(t, filepath.Join(f.root, "tests.failed.in"))
	require.Equal(t, strings.Repeat("9", 300)+"\n", readBytes(t, filepath.Join(f.root, "tests.failed.in")))
}

func TestGenerateStopsWhenTheValidatorRefuses(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genEcho)
	f.write(t, "rec/sol.py", sumPy)
	f.write(t, "rec/val.py", "import sys\nraw = sys.stdin.buffer.read()\nsys.stderr.write('the input is nonsense\\n')\nif raw.strip():\n    sys.exit(1)\n")
	f.recipe(t, "rec", map[string]any{
		"validator": "val.py", "solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen 5 4"},
		}}},
	})

	failed, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, "subtask 1 test 1 (gen 5 4)")
	require.Contains(t, failed, "val.py")
	require.Contains(t, failed, "the input is nonsense")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
	require.Empty(t, hiddenFolders(t, f.root))
}

func TestGenerateStopsWhenTheSolutionCrashes(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", crashPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 2},
		}}},
	})

	failed, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, "subtask 1 test 1 (gen 1)")
	require.Contains(t, failed, "sol.py")
	require.Contains(t, failed, "boom")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
	require.Empty(t, hiddenFolders(t, f.root))
}

func TestGenerateStopsOnAnEmptyInput(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", "import sys\nsys.stdout.buffer.write(b'   \\n')\n")
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 2},
		}}},
	})

	failed, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, "subtask 1 test 1 (gen 1)")
	require.Contains(t, failed, "empty")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
	require.Empty(t, hiddenFolders(t, f.root))
	require.FileExists(t, filepath.Join(f.root, "tests.failed.in"))
}

func TestGenerateRefusesAnEditedProgram(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.write(t, "rec/util.h", "// the first draft\n")
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 1},
		}}},
	})

	in := map[string]any{"folder": "rec", "out": "tests"}
	code := confirmCode(t, f.preview(t, in))

	// The generator was edited between the preview and the confirm, so the code
	// belongs to a different request.
	f.write(t, "rec/gen.py", "import sys\nsys.stdout.buffer.write(b'55\\n')\n")
	edited, isError := f.confirm(t, code, in)
	require.True(t, isError)
	require.Contains(t, edited, "a different request")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))

	// An edited local header is covered by the same code.
	f.write(t, "rec/util.h", "// the second draft\n")
	code = confirmCode(t, f.preview(t, in))
	f.write(t, "rec/util.h", "// the third draft\n")
	edited, isError = f.confirm(t, code, in)
	require.True(t, isError)
	require.Contains(t, edited, "a different request")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
	require.Empty(t, hiddenFolders(t, f.root))
}

func TestGenerateStopsWhenAFileChangesMidway(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	// The generator edits a header of the recipe folder while it runs, so the
	// bytes the code covers are not the bytes that were used.
	f.write(t, "rec/util.h", "// untouched\n")
	f.write(t, "rec/gen.py", "import os, sys\n"+
		"open(os.path.join(os.path.dirname(os.path.abspath(__file__)), 'util.h'), 'a').write('\\n// touched\\n')\n"+
		"sys.stdout.buffer.write(b'1\\n')\n")
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 1},
		}}},
	})

	failed, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, "changed while the tests were being made")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
	require.Empty(t, hiddenFolders(t, f.root))
}

func TestGenerateRefusesAnExistingOut(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 1},
		}}},
	})
	require.NoError(t, os.MkdirAll(filepath.Join(f.root, "tests"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(f.root, "tests", "keep.txt"), []byte("mine\n"), 0o644))

	text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, text, "tests")
	require.NotContains(t, text, "confirm \"")
	require.Equal(t, "mine\n", readBytes(t, filepath.Join(f.root, "tests", "keep.txt")))
}

func TestGenerateRefusesAnOutOutsideCLAOJDir(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 1},
		}}},
	})

	text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "../outside"})
	require.True(t, isError)
	require.Contains(t, text, "CLAOJ_DIR")
}

func TestRecipeErrors(t *testing.T) {
	for _, testCase := range []struct {
		name   string
		body   string
		want   []string
		writes []string // extra files the recipe folder needs
	}{
		{name: "an unknown field", body: `{"solution":"sol.py","extra":1,"subtasks":[{"points":1,"tests":[{"file":"a.in"}]}]}`, want: []string{"unknown"}},
		{name: "no solution", body: `{"subtasks":[{"points":1,"tests":[{"file":"a.in"}]}]}`, want: []string{"solution"}},
		{name: "no subtasks", body: `{"solution":"sol.py"}`, want: []string{"subtasks"}},
		{name: "neither file nor cmd", body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{}]}]}`, want: []string{"file", "cmd"}},
		{name: "both file and cmd", body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{"file":"a.in","cmd":"gen {i}","from":1,"to":1}]}]}`, want: []string{"file", "cmd"}},
		{name: "to below from", body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{"cmd":"gen {i}","from":5,"to":2}]}]}`, want: []string{"to"}},
		{name: "{i} without a range", body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{"cmd":"gen {i}"}]}]}`, want: []string{"from", "to"}},
		{name: "more than 2000 tests", body: manyTests(1001), want: []string{"2000"}},
		{name: "brute without a brute program", body: `{"solution":"sol.py","subtasks":[{"points":1,"brute":true,"tests":[{"cmd":"gen {i}","from":1,"to":1}]}]}`, want: []string{"brute"}},
		{name: "points below one", body: `{"solution":"sol.py","subtasks":[{"points":0,"tests":[{"cmd":"gen {i}","from":1,"to":1}]}]}`, want: []string{"points"}},
		{name: "a time limit above 60", body: `{"solution":"sol.py","time_limit_seconds":61,"subtasks":[{"points":1,"tests":[{"cmd":"gen {i}","from":1,"to":1}]}]}`, want: []string{"time limit"}},
		{name: "a time limit below zero", body: `{"solution":"sol.py","time_limit_seconds":-1,"subtasks":[{"points":1,"tests":[{"cmd":"gen {i}","from":1,"to":1}]}]}`, want: []string{"time limit"}},
		{name: "a program outside the folder",
			body: `{"solution":"../sol.py","subtasks":[{"points":1,"tests":[{"cmd":"gen {i}","from":1,"to":1}]}]}`, want: []string{"sol.py"}},
		{name: "a program that is not there",
			body: `{"validator":"missing.cpp","solution":"sol.py","subtasks":[{"points":1,"tests":[{"cmd":"gen {i}","from":1,"to":1}]}]}`, want: []string{"validator", "missing.cpp"}},
		{name: "a program name with a separator",
			body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{"cmd":"sub\\gen"}]}]}`, want: []string{"sub\\\\gen"}},
		{name: "a hand file outside the folder",
			body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{"file":"../hand/1.in"}]}]}`, want: []string{"hand"}},
		{name: "a generator that has two files",
			body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{"cmd":"gen"}]}]}`, want: []string{"gen.cpp", "gen.py"},
			writes: []string{"rec/gen.cpp"}},
		{name: "a generator that is not there",
			body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{"cmd":"none 5"}]}]}`,
			want: []string{"none.cpp", "none.cc", "none.cxx", "none.py"}},
		{name: "a generator named with an extension that is not there",
			body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{"cmd":"none.py 5"}]}]}`, want: []string{"none.py"}},
		{name: "a generator name that has two files",
			body: `{"solution":"sol.py","subtasks":[{"points":1,"tests":[{"cmd":"tree 5"}]}]}`,
			want: []string{"tree.cpp and tree.py"}, writes: []string{"rec/tree.cpp", "rec/tree.py"}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			requirePython(t)
			f, _ := connectGenerate(t)
			f.write(t, "rec/gen.py", genPy)
			f.write(t, "rec/sol.py", sumPy)
			for _, name := range testCase.writes {
				f.write(t, name, genPy)
			}
			f.recipe(t, "rec", json.RawMessage(testCase.body))

			text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "tests"})
			require.True(t, isError, "the preview accepted a bad recipe")
			for _, want := range testCase.want {
				assert.Contains(t, text, want)
			}
			require.NotContains(t, text, "confirm \"")
			require.NoDirExists(t, filepath.Join(f.root, "tests"))
		})
	}
}

func TestGenerateUsesTheChecker(t *testing.T) {
	requireCpp(t)
	requirePython(t)
	f, _ := connectGenerate(t)

	// The main solution prints "6" and the brute solution prints "6.0": the two
	// answers differ token by token, and only the checker can see they agree.
	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", "import sys\nsys.stdout.buffer.write(b'6\\n')\n")
	f.write(t, "rec/brute.py", "import sys\nsys.stdout.buffer.write(b'6.0\\n')\n")
	f.write(t, "rec/check.cpp", checkCpp)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py", "brute": "brute.py", "checker": "check.cpp",
		"subtasks": []any{map[string]any{"points": 10, "brute": true, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 2},
		}}},
	})

	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)

	pkg, err := LoadPackage(f.app.Files, "tests")
	require.NoError(t, err)
	require.Equal(t, 2, pkg.Subtasks[0].Cases)

	files := folderFiles(t, f.root, "tests")
	require.Equal(t, "1\n", files["01-01.in"])
	require.Equal(t, "6\n", files["01-01.out"])
	require.Equal(t, "2\n", files["01-02.in"])
	require.Equal(t, "6\n", files["01-02.out"])
	require.Contains(t, done, "confirmed 2 tests")
}

func TestGenerateStopsWhenTheCheckerCallsItWrong(t *testing.T) {
	requireCpp(t)
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", "import sys\nsys.stdout.buffer.write(b'6\\n')\n")
	f.write(t, "rec/brute.py", "import sys\nsys.stdout.buffer.write(b'7\\n')\n")
	f.write(t, "rec/check.cpp", checkCpp)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py", "brute": "brute.py", "checker": "check.cpp",
		"subtasks": []any{map[string]any{"points": 10, "brute": true, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 1},
		}}},
	})

	failed, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, "the checker called the answer wrong")
	require.Contains(t, failed, "check.cpp")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

func TestGenerateNamesTheMissingTool(t *testing.T) {
	requirePython(t)
	if _, err := findCXX(); err == nil {
		t.Skip("this computer has a C++ compiler, so nothing is missing")
	}
	f, _ := connectGenerate(t)

	f.write(t, "rec/sol.py", "import sys\nsys.stdout.buffer.write(b'1\\n')\n")
	// The C++ checker is needed only because the subtask is marked brute, so a
	// machine without a compiler is a problem for exactly the programs this run
	// builds.
	f.write(t, "rec/brute.py", "import sys\nsys.stdout.buffer.write(b'1\n')\n")
	f.write(t, "rec/check.cpp", checkCpp)
	f.write(t, "rec/hand/1.in", "1\n")
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py", "brute": "brute.py", "checker": "check.cpp",
		"subtasks": []any{map[string]any{"points": 10, "brute": true, "tests": []any{
			map[string]any{"file": "hand/1.in"},
		}}},
	})

	text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, text, "C++ compiler")
	require.NotContains(t, text, "confirm \"")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

func TestGenerateUsesAReadyAnswerFile(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.write(t, "rec/brute.py", "import sys\nsys.stdout.buffer.write(b'5\\n')\n")
	f.write(t, "rec/val.py", valPy)
	f.write(t, "rec/hand/1.in", "5\r\n")
	f.write(t, "rec/answer/1.out", "5\r\n")
	f.recipe(t, "rec", map[string]any{
		"validator": "val.py", "solution": "sol.py", "brute": "brute.py",
		"subtasks": []any{map[string]any{"points": 10, "brute": true, "tests": []any{
			map[string]any{"file": "hand/1.in"},
		}}},
	})

	// Answer is set by an import only, so it is set here the way import does.
	recipe, err := loadRecipe(filepath.Join(f.root, "rec"))
	require.NoError(t, err)
	recipe.Subtasks[0].Tests[0].Answer = "answer/1.out"

	summary, err := generate(context.Background(), f.app.Files, "rec", recipe, "tests")
	require.NoError(t, err)

	files := folderFiles(t, f.root, "tests")
	require.Equal(t, "5\n", files["01-01.in"], "the stored files use LF endings")
	require.Equal(t, "5\n", files["01-01.out"])
	require.Contains(t, summary, "confirmed 1 test.")
	require.NotContains(t, summary, "not compared twice")
}

func TestGenerateNeedsTheParentOfTheOutputFolder(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 1},
		}}},
	})

	text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "made/tests"})
	require.True(t, isError)
	require.Contains(t, text, "made")
	require.NoDirExists(t, filepath.Join(f.root, "made"))
}

func TestGenerateStopsWhenTheTestsAreTooLarge(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", "import sys\nsys.stdout.buffer.write(('9' * 40 + '\\n').encode())\n")
	f.write(t, "rec/sol.py", "import sys\nsys.stdout.buffer.write(sys.stdin.buffer.read())\n")
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen big", "from": 0, "to": 0},
			map[string]any{"cmd": "gen big", "from": 0, "to": 0},
		}}},
	})

	preview := f.preview(t, map[string]any{"folder": "rec", "out": "tests"})
	code := confirmCode(t, preview)

	// The budget is checked as the tests are made, so the run stops inside the
	// first subtask and leaves nothing beside the target.
	original := maxGeneratedBytes
	maxGeneratedBytes = 80
	t.Cleanup(func() { maxGeneratedBytes = original })

	failed, isError := f.confirm(t, code, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, "more than the")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
	require.Empty(t, hiddenFolders(t, f.root))
}

func TestGeneratorOutputIsCutOnARuneBoundary(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", "import sys\nsys.stdout.buffer.write(('é' * 300 + '\\n').encode())\n")
	f.write(t, "rec/sol.py", "import sys\nsys.stdout.buffer.write(sys.stdin.buffer.read())\n")
	f.write(t, "rec/brute.py", "import sys\nsys.stdout.buffer.write(('ê' * 300 + '\\n').encode())\n")
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py", "brute": "brute.py",
		"subtasks": []any{map[string]any{"points": 10, "brute": true, "tests": []any{
			map[string]any{"cmd": "gen long"},
		}}},
	})

	failed, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, strings.Repeat("é", maxProgramOutputRunes))
	require.NotContains(t, failed, strings.Repeat("é", maxProgramOutputRunes+1))
	require.Contains(t, failed, "the answers differ")
}

// --- fix round 1 ---

// TestGenerateUsesSeveralGenerators covers a recipe with any number of programs:
// one named without its extension, one named with it, and both run.
func TestGenerateUsesSeveralGenerators(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen_small.py", genPy)
	f.write(t, "rec/tree.py", "import sys\nsys.stdout.buffer.write((sys.argv[1] + '\\n').encode())\n")
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen_small {i}", "from": 1, "to": 3},
			map[string]any{"cmd": "tree.py 7"},
		}}},
	})

	preview := f.preview(t, map[string]any{"folder": "rec", "out": "tests"})
	require.Contains(t, preview, "generator gen_small.py")
	require.Contains(t, preview, "generator tree.py")

	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)

	files := folderFiles(t, f.root, "tests")
	require.ElementsMatch(t, []string{
		"tests.json",
		"01-01.in", "01-01.out", "01-02.in", "01-02.out", "01-03.in", "01-03.out",
		"01-04.in", "01-04.out",
	}, sortedNames(files))
	require.Equal(t, "1\n", files["01-01.in"])
	require.Equal(t, "3\n", files["01-03.in"])
	require.Equal(t, "7\n", files["01-04.in"], "a program named with its own extension runs too")
}

// TestGenerateStopsWhenTheHandFileIsNotThere covers a hand file that does not
// exist, refused in the first call, so no code is issued for it.
func TestGenerateStopsWhenTheHandFileIsNotThere(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/sol.py", sumPy)
	require.NoError(t, os.MkdirAll(filepath.Join(f.root, "rec", "hand"), 0o755)) // a folder where a file was named
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"file": "hand/2.in"},
			map[string]any{"file": "hand"},
		}}},
	})

	text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, text, "subtask 1 test 1")
	require.Contains(t, text, "hand/2.in")
	require.Contains(t, text, "is not in the recipe folder")

	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"file": "hand"},
		}}},
	})
	text, isError = call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, text, "subtask 1 test 1")
	require.Contains(t, text, "is a folder, not a file")
	require.NotContains(t, text, "confirm \"")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

// TestGenerateRefusesAnEditedHelper covers a helper the programs import: its bytes
// belong to the code, so editing one is a different request.
func TestGenerateRefusesAnEditedHelper(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/helper.py", "SCALE = 1\n")
	f.write(t, "rec/gen.py", "import helper, sys\nsys.stdout.buffer.write((str(helper.SCALE) + '\\n').encode())\n")
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen 1 {i}", "from": 1, "to": 1},
		}}},
	})

	in := map[string]any{"folder": "rec", "out": "tests"}
	code := confirmCode(t, f.preview(t, in))

	f.write(t, "rec/helper.py", "SCALE = 2\n")
	edited, isError := f.confirm(t, code, in)
	require.True(t, isError)
	require.Contains(t, edited, "a different request")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
	require.Empty(t, hiddenFolders(t, f.root))
}

// TestGenerateComparesAReadyAnswerWithTheBruteSolution covers a subtask marked
// brute whose answer is a ready file: the comparison still happens.
func TestGenerateComparesAReadyAnswerWithTheBruteSolution(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/hand/1.in", "5\n")
	f.write(t, "rec/answer/1.out", "5\n")
	f.write(t, "rec/brute.py", "import sys\nsys.stdout.buffer.write(b'5\\n')\n")

	// An import builds the recipe in Go: no gen.json, no solution, and the answer
	// is set before the recipe is prepared.
	recipe := Recipe{
		Brute: "brute.py",
		Subtasks: []RecipeSubtask{{Points: 10, Brute: true, Tests: []RecipeTest{
			{File: "hand/1.in", Answer: "answer/1.out"},
			{File: "hand/1.in", Answer: "answer/1.out"},
		}}},
	}
	require.NoError(t, recipe.prepare(filepath.Join(f.root, "rec")))
	require.NoFileExists(t, filepath.Join(f.root, "rec", "gen.json"))
	require.False(t, recipe.NeedSolution)

	summary, err := generate(context.Background(), f.app.Files, "rec", recipe, "tests")
	require.NoError(t, err)
	require.Contains(t, summary, "confirmed 2 tests.")
	require.NotContains(t, summary, "No slow solution")

	files := folderFiles(t, f.root, "tests")
	require.Equal(t, "5\n", files["01-01.in"])
	require.Equal(t, "5\n", files["01-02.out"])
	require.Empty(t, hiddenFolders(t, f.root))
}

// TestGenerateComparesAReadyAnswerThatDisagrees covers the same subtask when the
// brute answer is wrong: the run stops and names both answers.
func TestGenerateComparesAReadyAnswerThatDisagrees(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/hand/1.in", "5\n")
	f.write(t, "rec/answer/1.out", "5\n")
	f.write(t, "rec/brute.py", "import sys\nsys.stdout.buffer.write(b'6\\n')\n")

	recipe := Recipe{
		Brute: "brute.py",
		Subtasks: []RecipeSubtask{{Points: 10, Brute: true, Tests: []RecipeTest{
			{File: "hand/1.in", Answer: "answer/1.out"},
		}}},
	}
	require.NoError(t, recipe.prepare(filepath.Join(f.root, "rec")))

	failed, err := generate(context.Background(), f.app.Files, "rec", recipe, "tests")
	require.Empty(t, failed)
	require.Error(t, err)
	require.Contains(t, err.Error(), "the answers differ")
	require.Contains(t, err.Error(), "brute.py")
	require.Contains(t, err.Error(), "the ready answer file")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

// TestGenerateRefusesAnUnpreparedRecipe covers an import that forgets prepare.
func TestGenerateRefusesAnUnpreparedRecipe(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/hand/1.in", "5\n")
	f.write(t, "rec/answer/1.out", "5\n")

	failed, err := generate(context.Background(), f.app.Files, "rec", Recipe{
		Subtasks: []RecipeSubtask{{Points: 10, Tests: []RecipeTest{{File: "hand/1.in", Answer: "answer/1.out"}}}},
	}, "tests")
	require.Empty(t, failed)
	require.Contains(t, err.Error(), "not prepared")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

// TestGenerateRefusesAHugeRange covers a range far too large: the count is
// arithmetic, so it is refused at once instead of being expanded.
func TestGenerateRefusesAHugeRange(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 1, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 2000000000},
		}}},
	})

	start := time.Now()
	text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, text, "2000")
	require.Less(t, time.Since(start), 10*time.Second, "a huge range must be counted, not expanded")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

// TestGenerateRefusesATinyTimeLimit covers a limit so small that the Duration it
// becomes would read as no limit at all.
func TestGenerateRefusesATinyTimeLimit(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", json.RawMessage(`{"solution":"sol.py","time_limit_seconds":1e-12,
		"subtasks":[{"points":1,"tests":[{"cmd":"gen {i}","from":1,"to":1}]}]}`))

	text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, text, "time limit")
	require.NotContains(t, text, "confirm \"")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

// TestGenerateAcceptsAByteOrderMark covers a gen.json written with a BOM, the way
// tests.json is read.
func TestGenerateAcceptsAByteOrderMark(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	body := `{"solution":"sol.py","subtasks":[{"points":10,"tests":[{"cmd":"gen {i}","from":1,"to":1}]}]}`
	f.write(t, "rec/gen.json", string(utf8BOM)+body)

	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)
	require.Equal(t, "1\n", folderFiles(t, f.root, "tests")["01-01.in"])
}

// TestGenerateNamesTheIndexOfAFailingTest covers the command as the test runs it,
// with the index filled in.
func TestGenerateNamesTheIndexOfAFailingTest(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/val.py", "import sys\nsys.stdin.buffer.read()\nsys.stderr.write('nope\\n')\nsys.exit(1)\n")
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"validator": "val.py", "solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen 5 {i}", "from": 5, "to": 7},
		}}},
	})

	failed, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, "subtask 1 test 1 (gen 5 5)")
	require.NotContains(t, failed, "{i}")
}

// TestGenerateValidatesTheStoredBytes covers an input converted to LF before it is
// validated: the validator sees the bytes that are stored.
func TestGenerateValidatesTheStoredBytes(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/sol.py", sumPy)
	f.write(t, "rec/val.py", "import sys\ndata = sys.stdin.buffer.read()\n"+
		"if b'\\r' in data:\n    sys.stderr.write('the input has CRLF\\n')\n    sys.exit(1)\n"+
		"if not data.strip():\n    sys.stderr.write('the input is empty\\n')\n    sys.exit(1)\n")
	f.write(t, "rec/hand/1.in", "7\r\n")
	f.recipe(t, "rec", map[string]any{
		"validator": "val.py", "solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"file": "hand/1.in"},
		}}},
	})

	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)
	require.Equal(t, "7\n", folderFiles(t, f.root, "tests")["01-01.in"])
}

// TestGenerateKeepsTheStoppedInputAsItsOwnFile covers a link left at
// <out>.failed.in: the kept input is a new file of its own, not written through
// the link.
func TestGenerateKeepsTheStoppedInputAsItsOwnFile(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	root, err := filepath.EvalSymlinks(f.root)
	require.NoError(t, err)
	target := filepath.Join(root, "outside.txt")
	require.NoError(t, os.WriteFile(target, []byte("keep me\n"), 0o644))
	link := filepath.Join(root, "tests"+failedInputSuffix)
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks are not allowed here: " + err.Error())
	}

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/val.py", "import sys\nsys.stdin.buffer.read()\nsys.stderr.write('nope\\n')\nsys.exit(1)\n")
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"validator": "val.py", "solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 1},
		}}},
	})

	failed, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, failed, "the input is in")

	require.Equal(t, "keep me\n", readBytes(t, target), "the file the link pointed at is left alone")
	info, err := os.Lstat(link)
	require.NoError(t, err)
	require.False(t, info.Mode()&os.ModeSymlink != 0, "the kept input is a file of its own")
	require.Equal(t, "1\n", readBytes(t, link))
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

// TestGenerateRemovesTheKeptInputAfterASuccess covers a stopped run followed by a
// successful one in the same folder.
func TestGenerateRemovesTheKeptInputAfterASuccess(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/val.py", "import sys\nsys.stdin.buffer.read()\nsys.stderr.write('nope\\n')\nsys.exit(1)\n")
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"validator": "val.py", "solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": 1, "to": 1},
		}}},
	})

	_, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.FileExists(t, filepath.Join(f.root, "tests"+failedInputSuffix))

	// The validator is gone now, so the same folder can be made.
	f.write(t, "rec/gen.json", `{"solution":"sol.py","subtasks":[{"points":10,"tests":[{"cmd":"gen {i}","from":1,"to":1}]}]}`)
	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)
	require.NoFileExists(t, filepath.Join(f.root, "tests"+failedInputSuffix))
	require.Equal(t, "1\n", folderFiles(t, f.root, "tests")["01-01.in"])
}

// --- fix round 2 ---

// echoPy writes back exactly what it was given, so an input need not be numbers.
const echoPy = "import sys\nsys.stdout.buffer.write(sys.stdin.buffer.read())\n"

// printArgsPy writes every argument it was given, one per line apart, with bars.
const printArgsPy = "import sys\nsys.stdout.buffer.write(('|'.join(sys.argv[1:]) + '\\n').encode())\n"

// printArgsCpp does the same in C++, and counts the arguments too.
const printArgsCpp = "#include <iostream>\n" +
	"int main(int argc, char** argv) {\n" +
	"  std::cout << argc;\n" +
	"  for (int i = 1; i < argc; i++) { std::cout << '|' << argv[i]; }\n" +
	"  std::cout << \"\\n\";\n}\n"

// TestGenerateRunsAGeneratorWithItsOwnArguments covers what a program really
// receives: the words of the command after the program's name, and nothing else.
func TestGenerateRunsAGeneratorWithItsOwnArguments(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", printArgsPy)
	f.write(t, "rec/sol.py", echoPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": `gen 5 {i} "a b"`, "from": 1, "to": 1},
		}}},
	})

	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)
	require.Equal(t, "5|1|a b\n", folderFiles(t, f.root, "tests")["01-01.in"],
		"the program is not among the arguments, and the quoted argument is one")
}

// TestGenerateRunsACppGeneratorWithItsOwnArguments is the same run in C++, where
// the arguments are read as ints and strings by position.
func TestGenerateRunsACppGeneratorWithItsOwnArguments(t *testing.T) {
	requireCpp(t)
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.cpp", printArgsCpp)
	f.write(t, "rec/sol.py", echoPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": `gen 5 {i} "a b"`, "from": 1, "to": 1},
		}}},
	})

	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)
	require.Equal(t, "4|5|1|a b\n", folderFiles(t, f.root, "tests")["01-01.in"],
		"argc counts the program, and argv[1] is the first word of the command")
}

// TestGenerateRunsAQuotedProgramName covers a program name that is one quoted
// word, taken apart the same way everywhere.
func TestGenerateRunsAQuotedProgramName(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen two.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": `"gen two" 5`},
		}}},
	})

	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)
	require.Equal(t, "5\n", folderFiles(t, f.root, "tests")["01-01.in"])
}

// TestGenerateListsEachProgramOnce covers two command words that name the same
// file: it is listed once in the preview.
func TestGenerateListsEachProgramOnce(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/tree.py", "import sys\nsys.stdout.buffer.write((sys.argv[1] + '\\n').encode())\n")
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "tree 5"},
			map[string]any{"cmd": "tree.py 7"},
		}}},
	})

	preview := f.preview(t, map[string]any{"folder": "rec", "out": "tests"})
	require.Equal(t, 1, strings.Count(preview, "generator tree.py"), "the same file is listed once")

	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)
	files := folderFiles(t, f.root, "tests")
	require.Equal(t, "5\n", files["01-01.in"])
	require.Equal(t, "7\n", files["01-02.in"])
}

// TestGenerateRefusesARangeOfTheWholeType covers a range spanning every int64:
// the count cannot overflow, so it is refused instead of expanding.
func TestGenerateRefusesARangeOfTheWholeType(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 1, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": -9223372036854775808, "to": 9223372036854775807},
		}}},
	})

	start := time.Now()
	text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, text, "2000")
	require.Less(t, time.Since(start), 10*time.Second)
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

// TestGenerateAllowsANegativeRange covers a small range that starts below zero.
func TestGenerateAllowsANegativeRange(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.py", "import sys\nsys.stdout.buffer.write((sys.argv[1] + '\\n').encode())\n")
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen {i}", "from": -1, "to": 1},
		}}},
	})

	done, isError := f.run(t, map[string]any{"folder": "rec", "out": "tests"})
	require.False(t, isError, done)
	files := folderFiles(t, f.root, "tests")
	require.Equal(t, "-1\n", files["01-01.in"])
	require.Equal(t, "0\n", files["01-02.in"])
	require.Equal(t, "1\n", files["01-03.in"])
}

// TestGenerateRefusesAProgramTheRunnerCannotRun covers a generator whose extension
// the runner does not know, refused before any confirmation.
func TestGenerateRefusesAProgramTheRunnerCannotRun(t *testing.T) {
	requirePython(t)
	f, _ := connectGenerate(t)

	f.write(t, "rec/gen.txt", genPy)
	f.write(t, "rec/sol.py", sumPy)
	f.recipe(t, "rec", map[string]any{
		"solution": "sol.py",
		"subtasks": []any{map[string]any{"points": 10, "tests": []any{
			map[string]any{"cmd": "gen.txt 5"},
		}}},
	})

	text, isError := call(t, f.session, toolGenerateTests, map[string]any{"folder": "rec", "out": "tests"})
	require.True(t, isError)
	require.Contains(t, text, "gen.txt")
	require.NotContains(t, text, "confirm \"")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

// simple is a recipe of one hand input and one generated one.
func (f *generateFixture) simple(t *testing.T, solution string) map[string]any {
	t.Helper()
	f.write(t, "rec/hand.in", "Việt é\n")
	f.write(t, "rec/gen.py", "print('café')\n")
	f.write(t, "rec/ok.py", solution)
	f.recipe(t, "rec", map[string]any{"solution": "ok.py", "subtasks": []any{map[string]any{"points": 1, "tests": []any{
		map[string]any{"file": "hand.in"}, map[string]any{"cmd": "gen"}}}}})
	return map[string]any{"folder": "rec", "out": "tests"}
}

func TestGeneratePythonSpeaksUTF8(t *testing.T) {
	t.Setenv("PYTHONUTF8", "0")
	t.Setenv("PYTHONIOENCODING", "cp1252")
	f, _ := connectGenerate(t)
	f.write(t, "rec/lib/impl.py", "def f(s): return s[::-1]\n")
	text, isError := f.run(t, f.simple(t, "import os, sys\nsys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), 'lib'))\nfrom impl import f\ns = input()\nprint(len(s), f(s))\n"))
	require.False(t, isError, text)
	require.Equal(t, map[string]string{"01-01.in": "Việt é\n", "01-01.out": "6 é tệiV\n", "01-02.in": "café\n", "01-02.out": "4 éfac\n"}, f.made(t, "tests"))
	require.NoDirExists(t, filepath.Join(f.root, "rec", "lib", "__pycache__"))
}

func TestGenerateRefusesASolutionThatPrintsNothing(t *testing.T) {
	f, _ := connectGenerate(t)
	text, isError := f.run(t, f.simple(t, "open('sum.out', 'w').write('1')\n"))
	require.True(t, isError)
	require.Contains(t, text, "ok.py printed nothing")
	require.NoDirExists(t, filepath.Join(f.root, "tests"))
}

func TestGenerateCodeCoversEveryFile(t *testing.T) {
	for _, name := range []string{"rec/impl.cpp", "rec/lib/impl.py", "rec/data", "rec/x.tpp", "rec/__pycache__/impl.cpython-313.pyc"} {
		f, _ := connectGenerate(t)
		in := f.simple(t, "print(1)\n")
		f.write(t, name, "old")
		code := confirmCode(t, f.preview(t, in))
		f.write(t, name, "new")
		text, isError := f.confirm(t, code, in)
		require.True(t, isError, name)
		require.Contains(t, text, "different request", name)
	}
}

func TestGenerateKeepsTheCodeOfALongPreview(t *testing.T) {
	f, _ := connectGenerate(t)
	in := f.simple(t, "print(1)\n")
	subtasks := make([]any, 1900)
	for i := range subtasks {
		subtasks[i] = map[string]any{"points": 1, "tests": []any{map[string]any{"file": "hand.in"}}}
	}
	f.recipe(t, "rec", map[string]any{"solution": "ok.py", "subtasks": subtasks})
	text := f.preview(t, in)
	require.Contains(t, text, "[cut:")
	require.NotEmpty(t, confirmCode(t, text))
}
