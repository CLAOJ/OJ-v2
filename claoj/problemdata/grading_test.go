package problemdata

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/config"
)

func TestSetGradingFileIO(t *testing.T) {
	root := t.TempDir()
	old := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	dir := filepath.Join(root, "p")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	write := func(s string) {
		if err := os.WriteFile(filepath.Join(dir, "init.yml"), []byte(s), 0644); err != nil {
			t.Fatal(err)
		}
	}
	check := func(args, wantIn string) {
		t.Helper()
		if err := SetGrading("p", Grading{GraderArgs: args}); err != nil {
			t.Fatal(err)
		}
		in, _, ok := FileIO("p")
		if in != wantIn || ok != (wantIn != "") {
			t.Fatalf("grader_args %q: file_io input %q (ok %v), want %q", args, in, ok, wantIn)
		}
	}

	write("archive: a.zip\n")
	check(`{"io_method":"file","io_input_file":"bai1.inp","io_output_file":"bai1.out"}`, "bai1.inp")
	if raw, _ := os.ReadFile(filepath.Join(dir, "init.yml")); !strings.Contains(string(raw), "output: bai1.out") {
		t.Fatalf("%s", raw)
	}
	check(``, "bai1.inp")                 // no io_method: file_io kept
	check(`{"io_method":"standard"}`, "") // explicit standard: removed
	write("archive: a.zip\nfile_io:\n  input: x.inp\n  output: x.out\n")
	check(`{"io_method":"file","io_input_file":"a.inp","io_output_file":""}`, "a.inp")
	if raw, _ := os.ReadFile(filepath.Join(dir, "init.yml")); strings.Contains(string(raw), "output") {
		t.Fatalf("an empty name must stay out: %s", raw)
	}
	check(`{"io_method":"file"}`, "") // no name at all is standard input and output
	write("archive: a.zip\nfile_io:\n  input: x.inp\n  output: x.out\n")
	check(`{}`, "x.inp") // init.yml-only file_io survives a save
}

func TestCheckOptions(t *testing.T) {
	for _, tc := range []struct{ now, saved, bad string }{
		{``, ``, ""},
		{`{"lang":"CPP20","type":"testlib"}`, ``, ""},
		{`{"lang":"PY3"}`, ``, "lang"},
		{`{"type":"themis"}`, ``, ""},
		{`{"lang":"cpp17"}`, ``, "lang"},
		{`{"lang":"VC"}`, `{"lang":"VC"}`, ""}, // an old problem can be saved
		{`{"lang":"VC","type":"x"}`, `{"lang":"VC"}`, "type"},
		{`{"precision":0}`, ``, ""},
		{`{"precision":18}`, ``, ""},
		{`{"precision":19}`, ``, "precision"},
		{`{"precision":2.5}`, ``, "precision"},
		{`{"precision":"6"}`, ``, "precision"},
		{`{"precision":"6"}`, `{"precision":"6"}`, ""},
		{`{"split_on":"words"}`, ``, "split_on"},
		{`{"pe_allowed":"no"}`, ``, "pe_allowed"},
		{`{"filter_new_line":true,"flags":["-O3"]}`, `not json`, ""},
	} {
		err := CheckOptions(tc.now, tc.saved, false)
		var bad *OptionError
		if errors.As(err, &bad); (bad == nil) != (tc.bad == "") || bad != nil && bad.Option != tc.bad || bad == nil && err != nil {
			t.Errorf("%s after %s: %v, want %q", tc.now, tc.saved, err, tc.bad)
		}
	}
	if CheckOptions(`{"lang":`, ``, false) == nil {
		t.Error("half an object was taken")
	}
	if err := CheckOptions(`{"lang":"PY3","type":"testlib"}`, ``, true); err != nil {
		t.Error(err)
	}
	if CheckOptions(`{"type":"themis"}`, ``, true) == nil {
		t.Error("an interactor of a kind that the judge cannot start")
	}
}

func TestInteractorLanguage(t *testing.T) {
	for file, lang := range map[string]string{"i.cpp": "CPP17", "i.py": "PY3"} {
		keys, err := Grading{Grader: "interactive", CustomGrader: file}.keys()
		if err != nil || keys["interactive"].(map[string]any)["lang"] != lang {
			t.Errorf("%s: %v %v", file, keys, err)
		}
	}
}
