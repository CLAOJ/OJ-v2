package polygon

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// polygonXML is a problem.xml with the given testset body and assets.
func polygonXML(testset, assets string) string {
	return `<?xml version="1.0" encoding="utf-8" standalone="no"?>
<problem revision="7" short-name="sum" url="x">
  <names><name language="russian" value="Сумма"/><name language="english" value="Sum &amp; more"/></names>
  <statements>
    <statement charset="UTF-8" language="english" path="statements/english/problem.tex" type="application/x-tex"/>
    <statement language="english" path="statements/.pdf/english/problem.pdf" type="application/pdf"/>
  </statements>
  <judging cpu-name="x" cpu-speed="1" input-file="" output-file="">` + testset + `</judging>
  <files><resources><file path="files/testlib.h" type="h.g++"/></resources></files>
  <assets>` + assets + `</assets>
</problem>`
}

// testsetXML is a testset named tests with as many tests as it lists.
func testsetXML(tests, groups string) string {
	return `<testset name="tests"><time-limit>1500</time-limit><memory-limit>268435456</memory-limit><test-count>` +
		strconv.Itoa(strings.Count(tests, "<test ")) + `</test-count>
<input-path-pattern>tests/%02d</input-path-pattern><answer-path-pattern>tests/%02d.a</answer-path-pattern>
<tests>` + tests + `</tests><groups>` + groups + `</groups></testset>`
}

const (
	assetsAll = `<checker name="c" type="testlib"><source path="files/check.cpp" type="cpp.g++17"/><binary path="check.exe"/></checker>
<validators><validator><source path="files/val.py" type="python.3"/></validator></validators>
<solutions><solution tag="main"><source path="solutions/ok.py" type="python.3"/></solution>
<solution tag="wrong-answer"><source path="solutions/wa.cpp" type="cpp.gcc14-64-msys2-g++23"/></solution></solutions>`
	testsMixed = `<test method="manual" sample="true" group="0" points="0"/><test method="generated" cmd="gen 5 2" group="1" points="10.0"/>`
	groupsTwo  = `<group name="0" points-policy="complete-group"/><group name="1" points="30.0" points-policy="complete-group"><dependencies><dependency group="0"/></dependencies></group>`

	checkerTestlibCpp = `<checker name="c" type="testlib"><source path="files/check.cpp" type="cpp.g++17"/></checker>`
	checkerOtherCpp   = `<checker name="c" type="x"><source path="files/check.cpp" type="cpp.g++17"/></checker>`
	checkerTestlibPy  = `<checker name="c" type="testlib"><source path="files/check.py" type="python.3"/></checker>`
	interactorCpp     = `<interactor name="i"><source path="files/int.cpp" type="cpp.g++17"/></interactor>`
	interactorPy      = `<interactor name="i"><source path="files/int.py" type="python.3"/></interactor>`
)

func polygonFiles(xml string) map[string]string {
	return map[string]string{
		"problem.xml":                         xml,
		"statements/english/problem.tex":      "tex",
		"statements/.pdf/english/problem.pdf": "pdf",
		"files/check.cpp":                     "int main(){}",
		"files/check.py":                      "print(1)",
		"files/int.cpp":                       "int main(){}",
		"files/int.py":                        "print(1)",
		"other/check.cpp":                     "int main(){}",
		"files/val.py":                        "import sys\nassert len(sys.stdin.read().split()) == 2\n",
		"files/gen.py":                        "import sys\nprint(' '.join(sys.argv[1:]))\n",
		"solutions/ok.py":                     "a, b = map(int, input().split())\nprint(a + b)\n",
		"solutions/wa.cpp":                    "int main(){}",
		"tests/01":                            "1 1\r\n",
		"tests/01.a":                          "2\r\n",
	}
}

func writeTree(t *testing.T, files map[string]string, root string) string {
	t.Helper()
	// The sandbox gives real paths, and a temp folder can be a link or a short name.
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	for name, content := range files {
		file := filepath.Join(dir, root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(file), 0o755))
		require.NoError(t, os.WriteFile(file, []byte(content), 0o644))
	}
	return dir
}

func TestReadPolygon(t *testing.T) {
	for _, root := range []string{"", "sum-7"} {
		in := func(name string) string {
			if root == "" {
				return name
			}
			return root + "/" + name
		}
		got, err := Read(writeTree(t, polygonFiles(polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll)), root))
		require.NoError(t, err)
		require.Equal(t, &Package{
			Root: root, ShortName: "sum", Names: map[string]string{"russian": "Сумма", "english": "Sum & more"},
			TimeLimitMS: 1500, MemoryLimitBytes: 268435456,
			Tests: []Test{
				{Index: 1, Group: "0", Sample: true, Input: in("tests/01"), Answer: in("tests/01.a")},
				{Index: 2, Group: "1", Points: 10},
			},
			Groups: []Group{
				{Name: "0", Policy: "complete-group"},
				{Name: "1", Policy: "complete-group", Points: 30, DependsOn: []string{"0"}},
			},
			Checker:  in("files/check.cpp"),
			Solution: &Solution{Path: in("solutions/ok.py"), Type: "python.3"},
			Statements: []Statement{
				{Language: "english", Path: in("statements/english/problem.tex")},
				{Language: "english", Path: in("statements/.pdf/english/problem.pdf"), PDF: true},
			},
			resources: []string{"files/testlib.h"},
		}, got)
	}
}

func TestReadPolygonErrors(t *testing.T) {
	good := testsetXML(testsMixed, groupsTwo)
	for name, c := range map[string]struct {
		xml, code, want string
		drop            string
		two             bool
	}{
		"no problem.xml":     {drop: "problem.xml", code: "not_polygon", want: "no problem.xml"},
		"two problems":       {code: "many_problems", want: "2 problems", two: true},
		"no tests testset":   {xml: polygonXML(strings.Repeat(strings.Replace(good, `name="tests"`, `name="pretests"`, 1), 2), assetsAll), code: "testsets_unnamed", want: "pretests, pretests"},
		"no testset at all":  {xml: polygonXML("", assetsAll), code: "bad_package", want: "no testset"},
		"no time limit":      {xml: polygonXML(strings.Replace(good, "<time-limit>1500</time-limit>", "", 1), assetsAll), code: "bad_package", want: "time limit"},
		"negative memory":    {xml: polygonXML(strings.Replace(good, "268435456", "-1", 1), assetsAll), code: "bad_package", want: "memory limit"},
		"wrong count":        {xml: polygonXML(strings.Replace(good, "<test-count>2", "<test-count>3", 1), assetsAll), code: "bad_package", want: "3 tests and lists 2"},
		"pattern without %d": {xml: polygonXML(strings.Replace(good, "tests/%02d<", "tests/x<", 1), assetsAll), code: "bad_package", want: "exactly one %d"},
		"pattern with two":   {xml: polygonXML(strings.Replace(good, "tests/%02d<", "%d/%02d<", 1), assetsAll), code: "bad_package", want: "exactly one %d"},
		"pattern with %s":    {xml: polygonXML(strings.Replace(good, "tests/%02d<", "tests/%s<", 1), assetsAll), code: "bad_package", want: "exactly one %d"},
		"NaN points":         {xml: polygonXML(strings.Replace(good, `"10.0"`, `"NaN"`, 1), assetsAll), code: "bad_package", want: "test 2: the points"},
		"checker outside":    {xml: polygonXML(good, strings.Replace(assetsAll, "files/check.cpp", "../../x.cpp", 1)), code: "bad_package", want: "the checker"},
		"checker absent":     {drop: "files/check.cpp", code: "missing_file", want: "not in the package"},
		"entity":             {xml: strings.Replace(polygonXML(good, assetsAll), "<problem ", "<!DOCTYPE p [<!ENTITY e SYSTEM \"file:///etc/passwd\">]>\n<problem x=\"&e;\" ", 1), code: "bad_package", want: "entity"},
	} {
		t.Run(name, func(t *testing.T) {
			if c.xml == "" {
				c.xml = polygonXML(good, assetsAll)
			}
			files := polygonFiles(c.xml)
			delete(files, c.drop)
			if c.two {
				// A zip of two packages: no problem.xml at the top, one in each folder.
				files["first/problem.xml"], files["second/problem.xml"] = c.xml, c.xml
				delete(files, "problem.xml")
			}
			_, err := Read(writeTree(t, files, ""))
			var refusal *Refusal
			require.ErrorAs(t, err, &refusal)
			require.Equal(t, c.code, refusal.Code)
			require.ErrorContains(t, err, c.want)
		})
	}
}

func TestReadKeepsGoingWithoutAPDF(t *testing.T) {
	// A PDF that problem.xml lists and the zip leaves out is dropped, and so are
	// the solutions and validators the import never uses.
	files := polygonFiles(polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll))
	delete(files, "statements/.pdf/english/problem.pdf")
	delete(files, "files/val.py")
	delete(files, "solutions/ok.py")
	delete(files, "solutions/wa.cpp")
	delete(files, "tests/01.a")

	got, err := Read(writeTree(t, files, ""))
	require.NoError(t, err)
	require.Equal(t, []Statement{{Language: "english", Path: "statements/english/problem.tex"}}, got.Statements)
	// The tests without their files are read without them: the subtasks refuse
	// them later, so a standard package is refused there and not here.
	require.Empty(t, got.Tests[0].Answer)
	require.NotEmpty(t, got.Tests[0].Input)
	require.Empty(t, got.Notes)
}

// TestReadMessageCodes checks what every message of the reader is: which code,
// which arguments, and which programs are kept.
func TestReadMessageCodes(t *testing.T) {
	good := testsetXML(testsMixed, groupsTwo)
	withFiles := func(testset, assets string) string { return polygonXML(testset, assets) }
	fileIO := strings.Replace(strings.Replace(withFiles(good, ""), `input-file=""`, `input-file="in"`, 1),
		`output-file=""`, `output-file="out"`, 1)
	twoTestsets := withFiles(good+`<testset name="extra"></testset>`, "")
	withSolutionAsset := strings.Replace(withFiles(good, ""), `<file path="files/testlib.h" type="h.g++"/>`,
		`<file path="files/gen.py"><assets><asset name="solution"/></assets></file>`, 1)

	for name, c := range map[string]struct {
		xml, drop           string
		code                string // the refusal, or "" when the package is read
		args                map[string]string
		checker, interactor string
		notes               []string // the codes of the messages to show
	}{
		"good package": {xml: withFiles(good, checkerTestlibCpp),
			checker: "files/check.cpp"},
		"file names and an interactor": {xml: strings.Replace(fileIO, "<assets>", "<assets>"+interactorCpp, 1),
			interactor: "files/int.cpp", notes: []string{"io_with_interactor"}},
		"a file name with a folder": {xml: strings.Replace(fileIO, `="in"`, `="../in"`, 1),
			code: "bad_io_name", args: map[string]string{"file": "../in"}},
		"one name for both": {xml: strings.Replace(fileIO, `="in"`, `="out"`, 1),
			code: "bad_io_name", args: map[string]string{"file": "out"}},
		"two programs of one name": {xml: withFiles(good, checkerTestlibCpp+strings.Replace(interactorCpp, "files/int.cpp", "other/check.cpp", 1)),
			code: "bad_package", args: map[string]string{"detail": "the checker and the interactor have the same file name check.cpp"}},
		"checker not testlib": {xml: withFiles(good, checkerOtherCpp), notes: []string{"checker_by_hand"}},
		"checker not C++":     {xml: withFiles(good, checkerTestlibPy), notes: []string{"checker_by_hand"}},
		"interactor not C++": {xml: withFiles(good, checkerTestlibCpp+interactorPy),
			code: "interactor_not_cpp", args: map[string]string{"file": "files/int.py"}},
		"interactor and checker": {xml: withFiles(good, checkerTestlibCpp+interactorCpp),
			checker: "files/check.cpp", interactor: "files/int.cpp"},
		"interactor and another checker": {xml: withFiles(good, checkerTestlibPy+interactorCpp),
			interactor: "files/int.cpp", notes: []string{"checker_not_run"}},
		"one testset of another name": {xml: withFiles(strings.Replace(good, `name="tests"`, `name="main"`, 1), "")},
		"file input and output":       {xml: fileIO},
		"extra testset":               {xml: twoTestsets, notes: []string{"extra_testset"}},
		"solutions compiled with":     {xml: withSolutionAsset, notes: []string{"compiled_with"}},
		"checker absent": {xml: withFiles(good, checkerTestlibCpp), drop: "files/check.cpp",
			code: "missing_file", args: map[string]string{"what": "checker", "file": "files/check.cpp"}},
	} {
		t.Run(name, func(t *testing.T) {
			files := polygonFiles(c.xml)
			delete(files, c.drop)
			pkg, err := Read(writeTree(t, files, ""))
			if c.code == "" {
				require.NoError(t, err)
				require.NotNil(t, pkg)
				require.Equal(t, c.checker, pkg.Checker)
				require.Equal(t, c.interactor, pkg.Interactor)
				require.Equal(t, c.notes, messageCodes(pkg.Notes))
				return
			}
			// The file the refusal names is the one left out of the package.
			var refusal *Refusal
			require.ErrorAs(t, err, &refusal)
			require.Equal(t, c.code, refusal.Code)
			require.Equal(t, c.args, refusal.Args)
			require.Nil(t, pkg)
		})
	}
}

func messageCodes(notes []Message) []string {
	var codes []string
	for _, note := range notes {
		codes = append(codes, note.Code)
	}
	return codes
}

func TestReadIgnoresAnotherStatement(t *testing.T) {
	// Polygon also lists a statement as HTML, which is neither a LaTeX source nor a PDF.
	html := strings.Replace(polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll), `type="application/pdf"`, `type="text/html"`, 1)

	got, err := Read(writeTree(t, polygonFiles(html), ""))
	require.NoError(t, err)
	require.Equal(t, []Statement{{Language: "english", Path: "statements/english/problem.tex"}}, got.Statements)
}

// TestShownName checks the name a message shows.
func TestShownName(t *testing.T) {
	require.Equal(t, "gen_1.cpp", shownName("gen_1.cpp"))
	require.Equal(t, `"ok.cpp  checker safe.cpp"`, shownName("ok.cpp  checker safe.cpp"))
	require.Equal(t, `"a\nb"`, shownName("a\nb"))
}

// TestReadRefusesOnePathForEveryTest: cleaning the path would turn each of these
// patterns into one file that is there.
func TestReadRefusesOnePathForEveryTest(t *testing.T) {
	for _, pattern := range []string{`%02d/../../tests/01`, `tests\%02d\..\01`, `tests/%02d/../01`} {
		xml := strings.Replace(polygonXML(testsetXML(testsMixed, groupsTwo), ""), "tests/%02d<", pattern+"<", 1)
		_, err := Read(writeTree(t, polygonFiles(xml), "sum-7"))
		var refusal *Refusal
		require.ErrorAs(t, err, &refusal, pattern)
		require.Equal(t, "bad_package", refusal.Code)
		require.ErrorContains(t, err, `".." is not allowed`)
	}
}

func TestReadLimits(t *testing.T) {
	// The package holds 2 tests, 2 groups and, over both groups, 2 dependencies.
	groups := strings.Replace(groupsTwo, `points-policy="complete-group"/>`,
		`points-policy="complete-group"><dependencies><dependency group="1"/></dependencies></group>`, 1)
	xml := polygonXML(testsetXML(testsMixed, groups), "")
	dir := writeTree(t, polygonFiles(xml), "")
	oldXML, oldTests, oldGroups, oldNeeds := maxProblemXML, maxTests, maxGroups, maxDependencies
	reset := func() { maxProblemXML, maxTests, maxGroups, maxDependencies = oldXML, oldTests, oldGroups, oldNeeds }
	defer reset()

	maxProblemXML, maxTests, maxGroups, maxDependencies = int64(len(xml)), 2, 2, 2
	_, err := Read(dir)
	require.NoError(t, err, "a package at every limit is read")

	for want, shrink := range map[string]func(){
		"problem.xml is larger than":   func() { maxProblemXML = int64(len(xml)) - 1 },
		"more than the 1 tests":        func() { maxTests = 1 },
		"more than the 1 groups":       func() { maxGroups = 1 },
		"more than the 1 dependencies": func() { maxDependencies = 1 },
	} {
		reset()
		shrink()
		_, err := Read(dir)
		var refusal *Refusal
		require.ErrorAs(t, err, &refusal, want)
		require.Equal(t, "bad_package", refusal.Code)
		require.ErrorContains(t, err, want)
	}
}
