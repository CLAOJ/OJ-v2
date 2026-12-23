package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// buildPython writes one Python program into a fresh folder and builds it.
// It skips the test only when no Python works here; any other Build error
// fails the test.
func buildPython(t *testing.T, r *Runner, name, code string) *Program {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(code), 0o644))
	if _, ok := r.pickPython(); !ok {
		t.Skip("no working Python here")
	}
	prog, err := r.Build(context.Background(), path)
	require.NoError(t, err)
	return prog
}

// requireCpp skips the test when this computer has no C++ compiler.
func requireCpp(t *testing.T) {
	t.Helper()
	if _, err := findCXX(); err != nil {
		t.Skipf("no C++ compiler here: %v", err)
	}
}

func TestRunPassesArgsAndStdin(t *testing.T) {
	work, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	r := NewRunner(work, 10*time.Second)
	prog := buildPython(t, r, "echo.py", `
import os, sys
out = "|".join(sys.argv[1:]) + "\n" + str(len(sys.stdin.buffer.read())) + "\n" + os.getcwd() + "\n"
sys.stdout.buffer.write(out.encode())
`)

	out, err := r.Run(context.Background(), prog, []string{"a", "b c"}, []byte("hello\nworld\n"))
	require.NoError(t, err)

	require.Equal(t, "a|b c\n12\n"+work+"\n", string(out))
}

func TestRunStopsALoop(t *testing.T) {
	// A slow computer can take longer than 300 ms to reach the stderr write, so
	// the limit is a second: the point is that the run stops and is named.
	r := NewRunner(t.TempDir(), time.Second)
	prog := buildPython(t, r, "loop.py", "import sys\nsys.stderr.write('still going\\n')\nwhile True:\n    pass\n")

	start := time.Now()
	_, err := r.Run(context.Background(), prog, nil, nil)
	require.Error(t, err)

	var runErr *RunError
	require.ErrorAs(t, err, &runErr)
	require.True(t, runErr.TimedOut)
	require.Less(t, time.Since(start), 3*time.Second)
	// The start of stderr is part of the report of a time-out too.
	require.Contains(t, err.Error(), "still going")
}

func TestRunStopsEndlessOutput(t *testing.T) {
	r := NewRunner(t.TempDir(), 30*time.Second)
	r.maxOutput = 1 << 20
	prog := buildPython(t, r, "spam.py", "import sys\nsys.stderr.write('flooding\\n')\nwhile True:\n    print('x' * 1000)\n")

	start := time.Now()
	_, err := r.Run(context.Background(), prog, nil, nil)
	require.Error(t, err)

	var runErr *RunError
	require.ErrorAs(t, err, &runErr)
	require.True(t, runErr.TooMuchOutput)
	require.Less(t, time.Since(start), 10*time.Second)
	require.Contains(t, err.Error(), "flooding")
}

func TestRunReportsACrash(t *testing.T) {
	r := NewRunner(t.TempDir(), 10*time.Second)
	prog := buildPython(t, r, "crash.py", "import sys\nsys.stderr.write('boom\\n')\nsys.exit(2)\n")

	_, err := r.Run(context.Background(), prog, nil, nil)
	require.Error(t, err)

	var runErr *RunError
	require.ErrorAs(t, err, &runErr)
	require.Equal(t, 2, runErr.ExitCode)
	require.Contains(t, runErr.Stderr, "boom")
	require.Contains(t, err.Error(), "crash.py")
	require.Contains(t, err.Error(), "boom")
}

func TestChildDoesNotSeeTheToken(t *testing.T) {
	t.Setenv("CLAOJ_TOKEN", "secret")
	r := NewRunner(t.TempDir(), 10*time.Second)
	prog := buildPython(t, r, "env.py", "import os\nprint('\\n'.join(f'{k}={v}' for k, v in os.environ.items()))\n")

	out, err := r.Run(context.Background(), prog, nil, nil)
	require.NoError(t, err)
	require.NotContains(t, string(out), "secret")
}

func TestRunCpp(t *testing.T) {
	requireCpp(t)
	work := t.TempDir()
	r := NewRunner(work, 10*time.Second)
	source := filepath.Join(t.TempDir(), "ok.cpp")
	require.NoError(t, os.WriteFile(source, []byte("#include <iostream>\nint main() { std::cout << \"hi\\n\"; }\n"), 0o644))

	first, err := r.Build(context.Background(), source)
	require.NoError(t, err)
	require.True(t, first.cpp)

	out, err := r.Run(context.Background(), first, nil, nil)
	require.NoError(t, err)
	text, _ := fixCRLF(out) // C++ on Windows writes \r\n; generate_tests cleans it
	require.Equal(t, "hi\n", string(text))

	// The same source is compiled once: the second build gives the same program.
	second, err := r.Build(context.Background(), source)
	require.NoError(t, err)
	require.Same(t, first, second)

	entries, err := os.ReadDir(work)
	require.NoError(t, err)
	require.NotEmpty(t, entries)
}

func TestBuildShowsCompilerErrors(t *testing.T) {
	requireCpp(t)
	r := NewRunner(t.TempDir(), 10*time.Second)
	source := filepath.Join(t.TempDir(), "bad.cpp")
	require.NoError(t, os.WriteFile(source, []byte("int main() {\n  return 0\n}\n"), 0o644))

	_, err := r.Build(context.Background(), source)
	require.Error(t, err)
	require.Contains(t, err.Error(), "error")
	require.LessOrEqual(t, len(err.Error()), maxCompileLogBytes+128)
}

func TestRunnerRefusesOtherLanguages(t *testing.T) {
	r := NewRunner(t.TempDir(), 10*time.Second)
	source := filepath.Join(t.TempDir(), "gen.java")
	require.NoError(t, os.WriteFile(source, []byte("class Gen { public static void main(String[] a) {} }\n"), 0o644))

	_, err := r.Build(context.Background(), source)
	require.Error(t, err)
	require.Contains(t, err.Error(), ".cpp")
	require.Contains(t, err.Error(), ".py")
}

func TestSplitCommand(t *testing.T) {
	got, err := splitCommand(`gen 5 "a b"`)
	require.NoError(t, err)
	require.Equal(t, []string{"gen", "5", "a b"}, got)

	got, err = splitCommand(`  gen   "a  b"  `)
	require.NoError(t, err)
	require.Equal(t, []string{"gen", "a  b"}, got)

	got, err = splitCommand("gen")
	require.NoError(t, err)
	require.Equal(t, []string{"gen"}, got)

	got, err = splitCommand("   ")
	require.NoError(t, err)
	require.Empty(t, got)

	_, err = splitCommand(`gen "a`)
	require.Error(t, err)
	require.Contains(t, err.Error(), "quote")
}

func TestToCRLF(t *testing.T) {
	require.Equal(t, "a\r\nb\r\nc\r\n", string(toCRLF([]byte("a\nb\r\nc\r\n"))))
	require.Equal(t, "\r\n", string(toCRLF([]byte("\n"))))
	require.Equal(t, "x", string(toCRLF([]byte("x"))))
}

func TestRunCreatesTheWorkFolder(t *testing.T) {
	work := filepath.Join(t.TempDir(), "fresh")
	r := NewRunner(work, 10*time.Second)
	prog := buildPython(t, r, "ok.py", "import sys\nsys.stdout.buffer.write(b'ran\\n')\n")

	out, err := r.Run(context.Background(), prog, nil, nil)
	require.NoError(t, err)
	require.Equal(t, "ran\n", string(out))
	require.DirExists(t, work)
}

func TestBuildReportsABadCLAOJCXX(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "no-such-cxx")
	t.Setenv("CLAOJ_CXX", missing)
	r := NewRunner(t.TempDir(), 10*time.Second)
	source := filepath.Join(t.TempDir(), "ok.cpp")
	require.NoError(t, os.WriteFile(source, []byte("int main() { return 0; }\n"), 0o644))

	_, err := r.Build(context.Background(), source)
	require.Error(t, err)
	require.Contains(t, err.Error(), "CLAOJ_CXX")
	require.Contains(t, err.Error(), missing)

	// The preview says the same, with the value.
	require.Contains(t, strings.Join(r.Missing([]string{source}), "\n"), missing)
}

func TestFindCXXResolvesARelativePath(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fake-cxx"), []byte(""), 0o644))
	t.Setenv("CLAOJ_CXX", "./fake-cxx")

	path, err := findCXX()
	require.NoError(t, err)
	require.Equal(t, filepath.Join(dir, "fake-cxx"), path)
}

func TestStopKillsTheChildrenToo(t *testing.T) {
	childCode := "import sys, time\ntime.sleep(1.5)\nopen(sys.argv[1], 'w').write('x')\n"
	parentCode := "import subprocess, sys, time\nsubprocess.Popen([sys.executable, sys.argv[1], sys.argv[2]])\ntime.sleep(30)\n"
	spamCode := "import subprocess, sys, time\nsubprocess.Popen([sys.executable, sys.argv[1], sys.argv[2]])\nwhile True:\n    print('x' * 1000)\n"

	prepare := func(t *testing.T, code string) (*Runner, *Program, []string, string) {
		t.Helper()
		dir := t.TempDir()
		childPath := filepath.Join(dir, "child.py")
		require.NoError(t, os.WriteFile(childPath, []byte(childCode), 0o644))
		parentPath := filepath.Join(dir, "parent.py")
		require.NoError(t, os.WriteFile(parentPath, []byte(code), 0o644))

		r := NewRunner(filepath.Join(dir, "work"), 500*time.Millisecond)
		r.maxOutput = 1 << 20
		prog, err := r.Build(context.Background(), parentPath)
		require.NoError(t, err)

		marker := filepath.Join(dir, "marker")
		return r, prog, []string{childPath, marker}, marker
	}

	t.Run("the time limit", func(t *testing.T) {
		r, prog, args, marker := prepare(t, parentCode)
		_, err := r.Run(context.Background(), prog, args, nil)
		var runErr *RunError
		require.ErrorAs(t, err, &runErr)
		require.True(t, runErr.TimedOut)

		time.Sleep(1600 * time.Millisecond) // past the child's write
		require.NoFileExists(t, marker)
	})

	t.Run("the output limit", func(t *testing.T) {
		r, prog, args, marker := prepare(t, spamCode)
		_, err := r.Run(context.Background(), prog, args, nil)
		var runErr *RunError
		require.ErrorAs(t, err, &runErr)
		require.True(t, runErr.TooMuchOutput)

		time.Sleep(1600 * time.Millisecond) // past the child's write
		require.NoFileExists(t, marker)
	})
}

func TestCancelledContextIsNotATimeout(t *testing.T) {
	r := NewRunner(t.TempDir(), 10*time.Second)
	prog := buildPython(t, r, "loop.py", "while True:\n    pass\n")

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(200 * time.Millisecond)
		cancel()
	}()
	_, err := r.Run(ctx, prog, nil, nil)
	require.ErrorIs(t, err, context.Canceled)

	var runErr *RunError
	require.False(t, errors.As(err, &runErr))
}
