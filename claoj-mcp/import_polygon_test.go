package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func (f *generateFixture) zip(t *testing.T, name string, files map[string]string) {
	t.Helper()
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	for file, content := range files {
		out, err := w.Create(file)
		require.NoError(t, err)
		_, err = out.Write([]byte(content))
		require.NoError(t, err)
	}
	require.NoError(t, w.Close())
	f.write(t, name, data.String())
}

// made is every file of one made test folder, by name, without tests.json.
func (f *generateFixture) made(t *testing.T, folder string) map[string]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(f.root, folder, "*.*"))
	require.NoError(t, err)
	got := map[string]string{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		require.NoError(t, err)
		if filepath.Base(file) != "tests.json" {
			got[filepath.Base(file)] = string(data)
		}
	}
	return got
}

// left is what CLAOJ_DIR holds at its top.
func (f *generateFixture) left(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(f.root)
	require.NoError(t, err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names
}

var importArgs = map[string]any{"package": "p.zip", "out": "sum", "code": "SUM"}

// stepCalls reads back every JSON call of an answer.
func stepCalls(t *testing.T, text string) []map[string]any {
	t.Helper()
	var calls []map[string]any
	for _, block := range regexp.MustCompile("(?s)```json\n(.*?)```").FindAllStringSubmatch(text, -1) {
		var one map[string]any
		require.NoError(t, json.Unmarshal([]byte(block[1]), &one))
		calls = append(calls, one)
	}
	return calls
}

func TestImportFullPackage(t *testing.T) {
	f, session := connectGenerate(t)
	files := polygonFiles(polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll))
	files["tests/02"], files["tests/02.a"] = "9 9\n", "18\n"
	for name := range files { // a program that ran would fail
		if strings.HasSuffix(name, ".py") {
			files[name] = "raise SystemExit(1)"
		}
	}
	f.zip(t, "p.zip", files)

	text, isError := call(t, session, toolImportPolygon, importArgs)
	require.False(t, isError, text)
	require.Equal(t, []string{"p.zip", "sum"}, f.left(t))
	require.Equal(t, map[string]string{"01-01.in": "9 9\n", "01-01.out": "18\n"}, f.made(t, "sum/tests"))
	_, err := LoadPackage(f.app.Files, "sum/tests")
	require.NoError(t, err)
	require.FileExists(t, filepath.Join(f.root, "sum", "package", "problem.xml"))
	steps, err := os.ReadFile(filepath.Join(f.root, "sum", nextStepsName))
	require.NoError(t, err)
	require.Equal(t, text, string(steps))
	require.Zero(t, f.requests())

	require.Contains(t, text, "test 1: worth 0 points, left out")
	require.Contains(t, text, `group "1" depends on "0"`)
	require.Contains(t, text, "sum/package/statements/english/problem.tex")
	require.Contains(t, text, "newer than C++17")
	args := `{"type":"testlib","lang":"CPP17"}`
	require.Equal(t, []map[string]any{
		{"action": "languageList"},
		{"action": "adminProblemCreate", "body": map[string]any{"code": "SUM", "name": "Sum & more", "description": "TODO: the statement",
			"points": 1.0, "allowed_lang_ids": []any{}, "partial": false, "is_public": false, "time_limit": 1.5, "memory_limit": 262144.0}},
		{"action": "adminProblemDataUpload", "path_params": map[string]any{"code": "SUM"},
			"form":  map[string]any{"type": "config", "grader": "standard", "checker": "bridged", "checker_args": args},
			"files": map[string]any{"custom_checker": "sum/package/files/check.cpp"}},
		{"problem": "SUM", "folder": "sum/tests", "mode": "replace"},
		{"problem": "SUM", "solutions": []any{
			map[string]any{"path": "sum/package/solutions/ok.py", "language": "PY3", "expect": "AC"},
			map[string]any{"path": "sum/package/solutions/wa.cpp", "language": "CPP17", "expect": "WA"}}},
	}, stepCalls(t, text))

	text, isError = call(t, session, toolImportPolygon, importArgs)
	require.True(t, isError)
	require.Contains(t, text, "folder already")
}

func TestImportGeneratesMissingTests(t *testing.T) {
	f, session := connectGenerate(t)
	tests := `<test method="manual"/><test method="generated" cmd="gen 5 2"/><test method="generated" cmd="gen 30 4"/>`
	files := map[string]string{}
	for name, content := range polygonFiles(polygonXML(testsetXML(tests, ""), assetsAll)) {
		files["sum-7/"+name] = content
	}
	delete(files, "sum-7/tests/01.a")
	f.zip(t, "p.zip", files)

	text, isError := call(t, session, toolImportPolygon, importArgs)
	require.False(t, isError, text)
	for _, program := range []string{"val.py", "ok.py", "gen.py"} {
		require.Contains(t, text, program)
	}
	require.Equal(t, []string{"p.zip"}, f.left(t), "the first call leaves nothing")
	code := confirmCode(t, text)

	text, isError = call(t, session, toolImportPolygon, arguments(importArgs, map[string]any{"confirm": code}))
	require.False(t, isError, text)
	require.Equal(t, map[string]string{
		"01-01.in": "1 1\n", "01-01.out": "2\n",
		"01-02.in": "5 2\n", "01-02.out": "7\n",
		"01-03.in": "30 4\n", "01-03.out": "34\n",
	}, f.made(t, "sum/tests"))
	require.Equal(t, []string{"p.zip", "sum"}, f.left(t))
}

func TestImportRefusesAnEditedPackage(t *testing.T) {
	f, session := connectGenerate(t)
	files := polygonFiles(polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll))
	f.zip(t, "p.zip", files)
	text, isError := call(t, session, toolImportPolygon, importArgs)
	require.False(t, isError, text)
	code := confirmCode(t, text)
	files["files/gen.py"] += "# edited\n"
	f.zip(t, "p.zip", files)
	text, isError = call(t, session, toolImportPolygon, arguments(importArgs, map[string]any{"confirm": code}))
	require.True(t, isError, text)
	require.Equal(t, []string{"p.zip"}, f.left(t))
}

func TestImportTellsTheValidatorItsGroup(t *testing.T) {
	f, session := connectGenerate(t)
	files := polygonFiles(polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll))
	files["files/val.py"] = "import sys\nassert sys.argv[1:] == ['--testset', 'tests', '--group', '1'], sys.argv\n"
	f.zip(t, "p.zip", files)
	text, isError := call(t, session, toolImportPolygon, importArgs)
	require.False(t, isError, text)
	text, isError = call(t, session, toolImportPolygon, arguments(importArgs, map[string]any{"confirm": confirmCode(t, text)}))
	require.False(t, isError, text)
}

func TestImportFailureLeavesNothing(t *testing.T) {
	f, session := connectGenerate(t)
	files := polygonFiles(polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll))
	files["solutions/ok.py"] = "raise SystemExit(3)"
	f.zip(t, "p.zip", files)
	text, isError := call(t, session, toolImportPolygon, importArgs)
	require.False(t, isError, text)
	text, isError = call(t, session, toolImportPolygon, arguments(importArgs, map[string]any{"confirm": confirmCode(t, text)}))
	require.True(t, isError)
	require.Contains(t, text, "gen 5 2")
	require.Equal(t, []string{"p.zip", "sum.failed.in"}, f.left(t))
	kept, err := os.ReadFile(filepath.Join(f.root, "sum.failed.in"))
	require.NoError(t, err)
	require.Equal(t, "5 2\n", string(kept))
}

func TestImportInteractive(t *testing.T) {
	f, session := connectGenerate(t)
	assets := assetsAll + `<interactor><source path="files/inter.cpp" type="cpp.g++17"/></interactor>`
	files := polygonFiles(polygonXML(testsetXML(`<test method="manual"/>`, ""), assets))
	files["files/inter.cpp"] = "int main(){}"
	f.zip(t, "p.zip", files)
	text, isError := call(t, session, toolImportPolygon, importArgs)
	require.False(t, isError, text)
	config := stepCalls(t, text)[2]
	require.Equal(t, map[string]any{"type": "config", "checker": "standard", "grader": "interactive", "grader_args": testlibArgs}, config["form"])
	require.Equal(t, map[string]any{"custom_grader": "sum/package/files/inter.cpp"}, config["files"])
	require.Contains(t, text, "the interactor alone decides")

	delete(files, "tests/01.a")
	f.zip(t, "q.zip", files)
	text, isError = call(t, session, toolImportPolygon, map[string]any{"package": "q.zip", "out": "other", "code": "SUM"})
	require.True(t, isError)
	require.Contains(t, text, "full package")
}

func TestImportSolutionVerdicts(t *testing.T) {
	p := &PolygonPackage{}
	for _, tag := range []string{"main", "accepted", "wrong-answer", "time-limit-exceeded", "memory-limit-exceeded", "rejected", "time-limit-exceeded-or-accepted"} {
		p.Solutions = append(p.Solutions, PolygonSolution{Path: tag, Type: "cpp.g++17", Tag: tag})
	}
	p.Solutions = append(p.Solutions, PolygonSolution{Path: "j", Type: "java11", Tag: "accepted"})
	checks, skipped, newer := p.solutionChecks(func(name string) string { return name })
	require.Equal(t, []solutionInput{
		{Path: "main", Language: "CPP17", Expect: "AC"}, {Path: "accepted", Language: "CPP17", Expect: "AC"},
		{Path: "wrong-answer", Language: "CPP17", Expect: "WA"}, {Path: "time-limit-exceeded", Language: "CPP17", Expect: "TLE"},
		{Path: "memory-limit-exceeded", Language: "CPP17", Expect: "MLE"}}, checks)
	require.Equal(t, []string{`"rejected" (tag "rejected", type "cpp.g++17")`,
		`"time-limit-exceeded-or-accepted" (tag "time-limit-exceeded-or-accepted", type "cpp.g++17")`,
		`"j" (tag "accepted", type "java11")`}, skipped)
	require.Empty(t, newer)
}

func TestImportRefusesFileSolutionsAndOtherLanguages(t *testing.T) {
	f, session := connectGenerate(t)
	xml := polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll)
	f.zip(t, "p.zip", polygonFiles(strings.Replace(xml, `output-file=""`, `output-file="sum.out"`, 1)))
	text, isError := call(t, session, toolImportPolygon, importArgs)
	require.True(t, isError)
	require.Contains(t, text, "full package")

	files := polygonFiles(strings.Replace(xml, "solutions/ok.py", "solutions/Ok.java", 1))
	files["solutions/Ok.java"] = "x"
	f.zip(t, "p.zip", files)
	text, isError = call(t, session, toolImportPolygon, importArgs)
	require.True(t, isError)
	require.Contains(t, text, "Ok.java is not a C++ or Python program")
	require.NotContains(t, text, "confirm")
}

func TestPolygonGraderIsNamed(t *testing.T) {
	xml := strings.Replace(polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll), `<file path="files/testlib.h" type="h.g++"/>`,
		`<file path="files/testlib.h" type="h.g++"/><file for-types="cpp.*" path="files/grader.cpp"><assets><asset name="SOLUTION"/></assets><stages><stage name="COMPILE"/></stages></file>`, 1)
	p, err := readPolygon(writeTree(t, polygonFiles(xml), ""))
	require.NoError(t, err)
	require.Equal(t, []string{`solutions are compiled together with "files/grader.cpp": set up a signature grader on CLAOJ by hand`}, p.Unknown)
}

func TestNewerCpp(t *testing.T) {
	for name, want := range map[string]bool{"cpp.ms2017": false, "cpp.g++17": false, "cpp.g++20": true, "cpp.gcc14-64-msys2-g++23": true, "cpp.msys2-mingw64-9-g++17": false} {
		require.Equal(t, want, newerCppRe.MatchString(name), name)
	}
}
