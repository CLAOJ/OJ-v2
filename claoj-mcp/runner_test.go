package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// buildPython writes one Python program into a fresh folder and builds it.
// It skips the test when this computer has no working Python.
func buildPython(t *testing.T, r *Runner, name, code string) *Program {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, []byte(code), 0o644))
	prog, err := r.Build(context.Background(), path)
	if err != nil {
		t.Skipf("no Python here: %v", err)
	}
	return prog
}

// requireCpp skips the test when this computer has no C++ compiler.
func requireCpp(t *testing.T) {
	t.Helper()
	if _, ok := findCXX(); !ok {
		t.Skip("no C++ compiler here")
	}
}

func TestRunPassesArgsAndStdin(t *testing.T) {
	work := t.TempDir()
	r := NewRunner(work, 10*time.Second)
	prog := buildPython(t, r, "echo.py", `
import os, sys
out = "|".join(sys.argv[1:]) + "\n" + str(len(sys.stdin.buffer.read())) + "\n" + os.getcwd() + "\n"
sys.stdout.buffer.write(out.encode())
`)

	out, err := r.Run(context.Background(), prog, []string{"a", "b c"}, []byte("hello\nworld\n"))
	require.NoError(t, err)

	want, err := filepath.EvalSymlinks(work)
	require.NoError(t, err)
	require.Equal(t, "a|b c\n12\n"+want+"\n", string(out))
}

func TestRunStopsALoop(t *testing.T) {
	r := NewRunner(t.TempDir(), 300*time.Millisecond)
	prog := buildPython(t, r, "loop.py", "while True:\n    pass\n")

	start := time.Now()
	_, err := r.Run(context.Background(), prog, nil, nil)
	require.Error(t, err)

	var runErr *RunError
	require.ErrorAs(t, err, &runErr)
	require.True(t, runErr.TimedOut)
	require.Less(t, time.Since(start), 3*time.Second)
}

func TestRunStopsEndlessOutput(t *testing.T) {
	r := NewRunner(t.TempDir(), 30*time.Second)
	r.maxOutput = 1 << 20
	prog := buildPython(t, r, "spam.py", "while True:\n    print('x' * 1000)\n")

	start := time.Now()
	_, err := r.Run(context.Background(), prog, nil, nil)
	require.Error(t, err)

	var runErr *RunError
	require.ErrorAs(t, err, &runErr)
	require.True(t, runErr.TooMuchOutput)
	require.Less(t, time.Since(start), 10*time.Second)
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
	require.Equal(t, "hi\n", string(out))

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
