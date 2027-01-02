package problemdata

import (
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
