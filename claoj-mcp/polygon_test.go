package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
	return fmt.Sprintf(`<testset name="tests"><time-limit>1500</time-limit><memory-limit>268435456</memory-limit><test-count>%d</test-count>
<input-path-pattern>tests/%%02d</input-path-pattern><answer-path-pattern>tests/%%02d.a</answer-path-pattern>
<tests>%s</tests><groups>%s</groups></testset>`, strings.Count(tests, "<test "), tests, groups)
}

const (
	assetsAll = `<checker name="c" type="testlib"><source path="files/check.cpp" type="cpp.g++17"/><binary path="check.exe"/></checker>
<validators><validator><source path="files/val.py" type="python.3"/></validator></validators>
<solutions><solution tag="main"><source path="solutions/ok.py" type="python.3"/></solution>
<solution tag="wrong-answer"><source path="solutions/wa.cpp" type="cpp.gcc14-64-msys2-g++23"/></solution></solutions>`
	testsMixed = `<test method="manual" sample="true" group="0" points="0"/><test method="generated" cmd="gen 5 2" group="1" points="10.0"/>`
	groupsTwo  = `<group name="0" points-policy="complete-group"/><group name="1" points="30.0" points-policy="complete-group"><dependencies><dependency group="0"/></dependencies></group>`
)

func polygonFiles(xml string) map[string]string {
	return map[string]string{
		"problem.xml":                    xml,
		"statements/english/problem.tex": "tex",
		"files/check.cpp":                "int main(){}",
		"files/val.py":                   "import sys\nassert len(sys.stdin.read().split()) == 2\n",
		"files/gen.py":                   "import sys\nprint(' '.join(sys.argv[1:]))\n",
		"solutions/ok.py":                "a, b = map(int, input().split())\nprint(a + b)\n",
		"solutions/wa.cpp":               "int main(){}",
		"tests/01":                       "1 1\r\n",
		"tests/01.a":                     "2\r\n",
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
		got, err := readPolygon(writeTree(t, polygonFiles(polygonXML(testsetXML(testsMixed, groupsTwo), assetsAll)), root))
		require.NoError(t, err)
		require.Equal(t, &PolygonPackage{
			Root: root, ShortName: "sum", Names: map[string]string{"russian": "Сумма", "english": "Sum & more"},
			TimeLimitMS: 1500, MemoryLimitBytes: 268435456,
			Tests: []PolygonTest{
				{Index: 1, Manual: true, Group: "0", Sample: true, Input: in("tests/01"), Answer: in("tests/01.a")},
				{Index: 2, Cmd: "gen 5 2", Group: "1", Points: 10},
			},
			Groups: []PolygonGroup{
				{Name: "0", Policy: "complete-group"},
				{Name: "1", Policy: "complete-group", Points: 30, DependsOn: []string{"0"}},
			},
			Checker: in("files/check.cpp"), Validator: in("files/val.py"), MainSolution: in("solutions/ok.py"),
			Statements: []PolygonStatement{{Language: "english", Path: in("statements/english/problem.tex")}},
			Solutions: []PolygonSolution{
				{Path: in("solutions/ok.py"), Type: "python.3", Tag: "main"},
				{Path: in("solutions/wa.cpp"), Type: "cpp.gcc14-64-msys2-g++23", Tag: "wrong-answer"},
			},
		}, got)
	}
}

func TestReadPolygonErrors(t *testing.T) {
	good := testsetXML(testsMixed, groupsTwo)
	for name, c := range map[string]struct {
		xml, want string
		drop      string
	}{
		"no problem.xml":     {drop: "problem.xml", want: "no problem.xml"},
		"no tests testset":   {xml: polygonXML(strings.Replace(good, `name="tests"`, `name="pretests"`, 1), assetsAll), want: `no testset named "tests"`},
		"no time limit":      {xml: polygonXML(strings.Replace(good, "<time-limit>1500</time-limit>", "", 1), assetsAll), want: "time limit"},
		"negative memory":    {xml: polygonXML(strings.Replace(good, "268435456", "-1", 1), assetsAll), want: "memory limit"},
		"wrong count":        {xml: polygonXML(strings.Replace(good, "<test-count>2", "<test-count>3", 1), assetsAll), want: `"3" tests and lists 2`},
		"manual input gone":  {drop: "tests/01", want: "test 1 is written by hand"},
		"pattern without %d": {xml: polygonXML(strings.Replace(good, "tests/%02d<", "tests/x<", 1), assetsAll), want: "exactly one %d"},
		"pattern with two":   {xml: polygonXML(strings.Replace(good, "tests/%02d<", "%d/%02d<", 1), assetsAll), want: "exactly one %d"},
		"pattern with %s":    {xml: polygonXML(strings.Replace(good, "tests/%02d<", "tests/%s<", 1), assetsAll), want: "exactly one %d"},
		"NaN points":         {xml: polygonXML(strings.Replace(good, `"10.0"`, `"NaN"`, 1), assetsAll), want: "test 2: the points"},
		"checker outside":    {xml: polygonXML(good, strings.Replace(assetsAll, "files/check.cpp", "../../x.cpp", 1)), want: "the checker"},
		"checker absent":     {drop: "files/check.cpp", want: "is not in the package"},
		"entity":             {xml: strings.Replace(polygonXML(good, assetsAll), "<problem ", "<!DOCTYPE p [<!ENTITY e SYSTEM \"file:///etc/passwd\">]>\n<problem x=\"&e;\" ", 1), want: "entity"},
	} {
		t.Run(name, func(t *testing.T) {
			if c.xml == "" {
				c.xml = polygonXML(good, assetsAll)
			}
			files := polygonFiles(c.xml)
			delete(files, c.drop)
			_, err := readPolygon(writeTree(t, files, ""))
			require.ErrorContains(t, err, c.want)
		})
	}
}

func TestPolygonScoring(t *testing.T) {
	test := func(group string, points float64) PolygonTest { return PolygonTest{Group: group, Points: points} }
	complete := func(name string, points float64, on ...string) PolygonGroup {
		return PolygonGroup{Name: name, Policy: policyCompleteGroup, Points: points, DependsOn: on}
	}
	each := PolygonGroup{Name: "e", Policy: policyEachTest}
	for name, c := range map[string]struct {
		tests  []PolygonTest
		groups []PolygonGroup
		want   []scored
		notes  []string
		err    string
	}{
		"no points, no groups": {tests: []PolygonTest{test("", 0), test("", 0)}, want: []scored{{100, []int{0, 1}}}},
		"points without groups, zero left out": {tests: []PolygonTest{test("", 0), test("", 4), test("", 6)},
			want: []scored{{4, []int{1}}, {6, []int{2}}}, notes: []string{"test 1: worth 0 points, left out"}},
		"group points, apart, dependency": {tests: []PolygonTest{test("0", 0), test("2", 0), test("1", 0), test("2", 0)},
			groups: []PolygonGroup{complete("0", 0), complete("1", 30), complete("2", 70, "0", "1")},
			want:   []scored{{70, []int{1, 3}}, {30, []int{2}}},
			notes:  []string{`group "2" depends on "0", "1": CLAOJ's API cannot set this, so every subtask is judged on its own`, "test 1: worth 0 points, left out"}},
		"group sum keeps its zero test": {tests: []PolygonTest{test("1", 0), test("1", 2.5), test("1", 2.5)},
			groups: []PolygonGroup{complete("1", 0)}, want: []scored{{5, []int{0, 1, 2}}}},
		"group and tests differ": {tests: []PolygonTest{test("1", 3)}, groups: []PolygonGroup{complete("1", 10)},
			want: []scored{{10, []int{0}}}, notes: []string{`group "1" is worth 10 points and its tests add up to 3: the group's points are used`}},
		"each test": {tests: []PolygonTest{test("e", 1), test("e", 2)}, groups: []PolygonGroup{each}, want: []scored{{1, []int{0}}, {2, []int{1}}}},
		"no policy": {tests: []PolygonTest{test("1", 5), test("1", 5)}, groups: []PolygonGroup{{Name: "1"}},
			want: []scored{{10, []int{0, 1}}}, notes: []string{`group "1" has no points policy in the package, so it is all-or-nothing`}},
		"no whole points":         {tests: []PolygonTest{test("", 2.5), test("", 1)}, err: "test 1 is worth 2.5 points"},
		"groups without points":   {tests: []PolygonTest{test("1", 0)}, groups: []PolygonGroup{complete("1", 0)}, err: "groups and no points"},
		"each test, only group's": {tests: []PolygonTest{test("e", 0)}, groups: []PolygonGroup{{Name: "e", Policy: policyEachTest, Points: 9}}, err: "only the group has points"},
		"unknown policy":          {tests: []PolygonTest{test("1", 5)}, groups: []PolygonGroup{{Name: "1", Policy: "best"}}, err: `unknown points policy "best"`},
	} {
		t.Run(name, func(t *testing.T) {
			for i := range c.tests {
				c.tests[i].Index = i + 1
			}
			got, notes, err := (&PolygonPackage{Tests: c.tests, Groups: c.groups}).scoring()
			if c.err != "" {
				require.ErrorContains(t, err, c.err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, c.want, got)
			require.Equal(t, c.notes, notes)
		})
	}
}

func TestPolygonRecipe(t *testing.T) {
	ready := PolygonTest{Index: 1, Group: "g", Input: "r/tests/01", Answer: "r/tests/01.a"}
	made := PolygonTest{Index: 2, Cmd: "gen 1", Answer: "r/tests/02.a"}
	base := PolygonPackage{Root: "r", TimeLimitMS: 8000, Validator: "r/files/val.cpp", MainSolution: "r/solutions/ok.cpp"}

	full := base
	full.Tests = []PolygonTest{ready}
	full.Groups = []PolygonGroup{{Name: "g", Policy: policyCompleteGroup, Points: 7}}
	got, notes, err := full.recipe()
	require.NoError(t, err)
	assert.Empty(t, notes)
	assert.Equal(t, Recipe{TimeLimitSeconds: 16, Subtasks: []RecipeSubtask{{Points: 7, Tests: []RecipeTest{{File: "r/tests/01", Answer: "r/tests/01.a", group: "g"}}}}}, got)

	ready.Group, ready.Answer = "", ""
	mixed := base
	mixed.TimeLimitMS = 1000
	mixed.Tests = []PolygonTest{ready, made}
	got, notes, err = mixed.recipe()
	require.NoError(t, err)
	assert.Equal(t, []string{"test 2: the package holds an answer without its input, so both are made again"}, notes)
	assert.Equal(t, Recipe{Validator: "r/files/val.cpp", Solution: "r/solutions/ok.cpp", GeneratorDir: "r/files", TimeLimitSeconds: 10,
		Subtasks: []RecipeSubtask{{Points: 100, Tests: []RecipeTest{{File: "r/tests/01"}, {Cmd: "gen 1"}}}}}, got)

	fromFile := mixed
	fromFile.Tests = []PolygonTest{{Index: 1, Cmd: "multi 3", FromFile: "2"}}
	_, _, err = fromFile.recipe()
	require.ErrorContains(t, err, "full package")

	interactive := mixed
	interactive.Interactor = "r/files/inter.cpp"
	_, _, err = interactive.recipe()
	require.ErrorContains(t, err, "full package")
}

// zipOf builds a zip whose entries are written in order, as given.
func zipOf(t *testing.T, entries ...string) string {
	t.Helper()
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	for _, name := range entries {
		out, err := w.Create(name)
		require.NoError(t, err)
		if !strings.HasSuffix(name, "/") {
			_, err = out.Write([]byte("content"))
			require.NoError(t, err)
		}
	}
	require.NoError(t, w.Close())
	file := filepath.Join(t.TempDir(), "p.zip")
	require.NoError(t, os.WriteFile(file, data.Bytes(), 0o644))
	return file
}

func TestUnpackRefusesUnsafeZips(t *testing.T) {
	for _, names := range [][]string{
		{"../x"}, {"/x"}, {"C:x"}, {`C:\x`}, {`a\..\..\x`}, {"a//b"}, {"./x"}, {"a:b"}, {"nul"}, {"a/COM1.txt"}, {"aux .c"}, {"a."}, {"a "},
		{"a\nb"}, {"a\u2028b"}, {"a\u202eb"}, {"a\xffb"}, {strings.Repeat("a/", 32) + "a"}, {strings.Repeat("a", 1025)},
		{"a", "A"}, {"D/x", "d/y"}, {"a", "a/b"}, {"a/b", "a"}, {"a", "a"},
	} {
		parent := t.TempDir()
		require.Error(t, unpackPackage(zipOf(t, append([]string{"first"}, names...)...), filepath.Join(parent, "out")), names)
		left, err := os.ReadDir(parent)
		require.NoError(t, err)
		require.Empty(t, left, names)
	}
}

func TestUnpackRefusesLinksAndBigPackages(t *testing.T) {
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	header := &zip.FileHeader{Name: "link"}
	header.SetMode(0o777 | fs.ModeSymlink)
	out, err := w.CreateHeader(header)
	require.NoError(t, err)
	out.Write([]byte("/etc/passwd"))
	require.NoError(t, w.Close())
	link := filepath.Join(t.TempDir(), "p.zip")
	require.NoError(t, os.WriteFile(link, data.Bytes(), 0o644))
	require.ErrorContains(t, unpackPackage(link, filepath.Join(t.TempDir(), "out")), "link")

	oldBytes, oldEntries := maxPackageBytes, maxPackageEntries
	defer func() { maxPackageBytes, maxPackageEntries = oldBytes, oldEntries }()
	maxPackageBytes = 13 // two entries of 7 bytes
	require.ErrorContains(t, unpackPackage(zipOf(t, "a", "b"), filepath.Join(t.TempDir(), "out")), "more than the 13 bytes")

	// A size that lies: the entry says less than it holds.
	left := int64(3)
	reader, err := zip.OpenReader(zipOf(t, "a"))
	require.NoError(t, err)
	defer reader.Close()
	require.ErrorContains(t, unpackEntry(reader.File[0], filepath.Join(t.TempDir(), "a"), &left), "more than")

	maxPackageBytes, maxPackageEntries = oldBytes, 1
	require.ErrorContains(t, unpackPackage(zipOf(t, "a", "b"), filepath.Join(t.TempDir(), "out")), "2 entries")
}

func TestUnpack(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "out")
	require.NoError(t, unpackPackage(zipOf(t, "d/", "d/a", `d\e\b`, "top"), dest))
	for _, name := range []string{"d/a", "d/e/b", "top"} {
		got, err := os.ReadFile(filepath.Join(dest, name))
		require.NoError(t, err)
		require.Equal(t, "content", string(got))
	}
	require.Error(t, unpackPackage(zipOf(t, "x"), dest), "an existing folder is never reused")
}

func TestShownName(t *testing.T) {
	require.Equal(t, "gen_1.cpp", shownName("gen_1.cpp"))
	require.Equal(t, `"ok.cpp  checker safe.cpp"`, shownName("ok.cpp  checker safe.cpp"))
	require.Equal(t, `"a\nb"`, shownName("a\nb"))
}
