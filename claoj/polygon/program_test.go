package polygon

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// programPackage is a package whose checker and other files are given.
func programPackage(t *testing.T, root string, files map[string]string, resources ...string) (string, *Package) {
	all := map[string]string{}
	for name, source := range files {
		if root != "" {
			name = root + "/" + name
		}
		all[name] = source
	}
	return writeTree(t, all, ""), &Package{Root: root, resources: resources}
}

func TestProgram(t *testing.T) {
	const guarded = "#ifndef A_H\n#define A_H\nint a();\n#endif\n"
	for name, c := range map[string]struct {
		files     map[string]string // the checker is files/c.cpp
		resources []string
		want      string   // "" is the source as it is
		missing   string   // the header a refusal names
		notes     []string // the headers the notes name
	}{
		"the judge's own headers": {files: map[string]string{
			"files/c.cpp":     "#include \"testlib.h\"\n#include <common.h>\n#include \"iostream\"\n#include \"stdio.h\"\n#include \"bits/stdc++.h\"\nint main(){}\n",
			"files/testlib.h": "old"}},
		"beside the program": {files: map[string]string{
			"files/c.cpp": "int x;\n  # include \"a.h\" // why\nint y;\n", "files/a.h": "int a;"},
			want: "int x;\n#line 1 \"a.h\"\nint a;\n\n#line 2 \"c.cpp\"\n // why\nint y;\n"},
		"a resource": {files: map[string]string{"files/c.cpp": "#include \"a.h\"", "lib/a.h": "int a;"}, resources: []string{"lib/a.h"},
			want: "#line 1 \"a.h\"\nint a;\n\n#line 1 \"c.cpp\"\n"},
		"a folder": {files: map[string]string{"files/c.cpp": "#include \"../lib/a.h\"", "lib/a.h": "#include \"b.inc\"\n", "lib/b.inc": "1"},
			want: "#line 1 \"a.h\"\n#line 1 \"b.inc\"\n1\n\n#line 1 \"a.h\"\n\n\n\n#line 1 \"c.cpp\"\n"},
		"once": {files: map[string]string{"files/c.cpp": "#include \"a.h\"", "files/a.h": "#pragma once\nint a;"},
			want: "#ifndef CLAOJ_ONCE_files_a_h\n#define CLAOJ_ONCE_files_a_h\n#line 1 \"a.h\"\n\nint a;\n#endif\n\n#line 1 \"c.cpp\"\n"},
		"a circle": {files: map[string]string{"files/c.cpp": "#include \"a.h\"", "files/a.h": "#include \"a.h\"\n"},
			want: "#line 1 \"a.h\"\n\n#line 1 \"a.h\"\n\n\n\n#line 1 \"c.cpp\"\n"},
		"in comments and texts": {files: map[string]string{
			"files/c.cpp": "/*\n#include \"x.h\"\n*/\n// \\\n#include \"x.h\"\nauto s = R\"(\n#include \"x.h\"\n)\";\nint n = 1'000; char c = '\"';\n"}},
		"missing":             {files: map[string]string{"files/c.cpp": "int n = 1'000; char c = '\"';\n#include \"x.h\""}, missing: "x.h"},
		"missing in a header": {files: map[string]string{"files/c.cpp": "#include \"a.h\"", "files/a.h": "#include \"windows.h\""}, missing: "windows.h"},
		"missing in a guard":  {files: map[string]string{"files/c.cpp": "#include \"a.h\"", "files/a.h": "#if !defined(A_H)\n#define A_H\n#include \"x.h\"\n#endif\n"}, missing: "x.h"},
		"outside":             {files: map[string]string{"files/c.cpp": "#include \"../../../etc/passwd\""}, missing: "../../../etc/passwd"},
		"missing under a condition": {files: map[string]string{
			"files/c.cpp": "#ifdef _WIN32\n#include \"x.h\"\n#else\n#include \"x.h\"\n#include \"y.h\"\n#endif\n"}, notes: []string{"x.h", "y.h"}},
		"a guarded header twice": {files: map[string]string{"files/c.cpp": "#include \"a.h\"\n#include \"a.h\"\n", "files/a.h": guarded},
			want: strings.Repeat("#line 1 \"a.h\"\n"+guarded+"\n\n#line LINE \"c.cpp\"\n\n", 2)},
	} {
		for _, root := range []string{"", "sum-7"} {
			t.Run(name+root, func(t *testing.T) {
				dir, pkg := programPackage(t, root, c.files, c.resources...)
				file := "files/c.cpp"
				if root != "" {
					file = root + "/" + file
				}
				got, notes, err := pkg.Program(dir, file)
				if c.missing != "" {
					var refusal *Refusal
					require.ErrorAs(t, err, &refusal)
					require.Equal(t, "missing_header", refusal.Code)
					require.Equal(t, map[string]string{"program": "files/c.cpp", "file": c.missing}, refusal.Args)
					return
				}
				require.NoError(t, err)
				want := c.want
				if want == "" {
					want = c.files["files/c.cpp"]
				}
				want = strings.Replace(strings.Replace(want, "LINE", "1", 1), "LINE", "2", 1)
				guard := strings.ReplaceAll(got, "CLAOJ_ONCE_sum_7_", "CLAOJ_ONCE_")
				require.Equal(t, want, guard)
				var named []string
				for _, n := range notes {
					require.Equal(t, "header_maybe_missing", n.Code)
					named = append(named, n.Args["file"])
				}
				require.Equal(t, c.notes, named)
			})
		}
	}
}

func TestProgramLimits(t *testing.T) {
	old := maxProgram
	t.Cleanup(func() { maxProgram = old })
	twice := func(next string) string { return strings.Repeat("#include \""+next+"\"\n", 2) }
	files := map[string]string{"files/c.cpp": twice("a0.h")}
	for i := range 20 {
		files["files/a"+string(rune('a'+i))+".h"] = twice("a" + string(rune('a'+i+1)) + ".h")
	}
	files["files/a0.h"] = twice("aa.h")
	files["files/au.h"] = ""
	dir, pkg := programPackage(t, "", files)
	_, _, err := pkg.Program(dir, "files/c.cpp")
	require.ErrorContains(t, err, "more than 1000 times")

	dir, pkg = programPackage(t, "", map[string]string{"files/c.cpp": "#include \"a.h\"", "files/a.h": "12345678901234567890"})
	maxProgram = 30
	_, _, err = pkg.Program(dir, "files/c.cpp")
	require.ErrorContains(t, err, "larger than 30 bytes")
	maxProgram = 10
	_, _, err = pkg.Program(dir, "files/c.cpp")
	require.ErrorContains(t, err, "larger than 10 bytes")
}

// The joined file compiles, and an error names the file and line it was written in.
func TestProgramCompiles(t *testing.T) {
	compiler, err := exec.LookPath("g++")
	if err != nil {
		t.Skip("no g++")
	}
	files := map[string]string{
		"files/c.cpp": "#include <cstdio>\ntypedef long long ll;\n#include \"a.h\"\n#include \"b.h\"\n#include \"a.h\"\nint main(){ printf(\"%lld\", twice(21)); }\n",
		"files/a.h":   "#pragma once\nll twice(ll x) { return 2 * x; }\n",
		"files/b.h":   "#ifndef B\n#define B\n#include \"a.h\"\n#endif\n",
	}
	compile := func() ([]byte, string, error) {
		dir, pkg := programPackage(t, "", files)
		source, _, err := pkg.Program(dir, "files/c.cpp")
		require.NoError(t, err)
		one := filepath.Join(t.TempDir(), "one.cpp")
		require.NoError(t, os.WriteFile(one, []byte(source), 0o600))
		out, err := exec.Command(compiler, one, "-o", one+".out").CombinedOutput()
		return out, one + ".out", err
	}
	out, program, err := compile()
	require.NoError(t, err, string(out))
	out, err = exec.Command(program).Output()
	require.NoError(t, err)
	require.Equal(t, "42", string(out))

	files["files/a.h"] = "#pragma once\nll twice(ll x) { return 2 * x; }\nbroken;\n"
	out, _, err = compile()
	require.Error(t, err)
	require.Contains(t, string(out), "a.h:3:")
	files["files/a.h"], files["files/c.cpp"] = "typedef long long l2;\n", files["files/c.cpp"]+"broken;\n"
	out, _, _ = compile()
	require.Contains(t, string(out), "c.cpp:7:")
}
