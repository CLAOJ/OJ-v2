package jobs

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The fake interpreter is a .bat on Windows and a sh script elsewhere; either
// records its cwd on line 1 and its argv on line 2 into $COMPARE50_REC.
func TestCompare50Check_RelativeLabelsAndAbsoluteOut(t *testing.T) {
	dir := t.TempDir()
	var script, body string
	if runtime.GOOS == "windows" {
		script = filepath.Join(dir, "fakepy.bat")
		body = "@echo off\r\ncd > \"%COMPARE50_REC%\"\r\necho %* >> \"%COMPARE50_REC%\"\r\n"
	} else {
		script = filepath.Join(dir, "fakepy.sh")
		body = "#!/bin/sh\npwd > \"$COMPARE50_REC\"\necho \"$@\" >> \"$COMPARE50_REC\"\n"
	}
	require.NoError(t, os.WriteFile(script, []byte(body), 0o755))
	rec := filepath.Join(dir, "rec.txt")
	t.Setenv("COMPARE50_REC", rec)
	old := Compare50Python
	Compare50Python = script
	t.Cleanup(func() { Compare50Python = old })

	subsDir := filepath.Join(dir, "subs")
	for _, n := range []string{"a", "-b"} {
		require.NoError(t, os.MkdirAll(filepath.Join(subsDir, n), 0o755))
	}
	t.Chdir(dir)

	require.NoError(t, Compare50{MaxPairs: 7}.Check(context.Background(), subsDir, "", filepath.Join("rel", "out")))

	b, err := os.ReadFile(rec)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n")), "\n")
	require.Len(t, lines, 2)
	gotCwd, err := filepath.EvalSymlinks(lines[0])
	require.NoError(t, err)
	wantCwd, err := filepath.EvalSymlinks(subsDir)
	require.NoError(t, err)
	require.Equal(t, wantCwd, gotCwd)

	wantOut, err := filepath.Abs(filepath.Join("rel", "out"))
	require.NoError(t, err)
	require.True(t, filepath.IsAbs(wantOut))
	// os.ReadDir sorts: "-b" before "a".
	require.Equal(t, "-m compare50 ./-b ./a -o "+wantOut+" -n 7", strings.TrimSpace(lines[1]))
}

// The archive run passes each archive folder after one -a, plus the archive-only flags.
func TestCompare50Check_ArchiveRunPassesFlags(t *testing.T) {
	dir := t.TempDir()
	var script, body string
	if runtime.GOOS == "windows" {
		script = filepath.Join(dir, "fakepy.bat")
		body = "@echo off\r\ncd > \"%COMPARE50_REC%\"\r\necho %* >> \"%COMPARE50_REC%\"\r\n"
	} else {
		script = filepath.Join(dir, "fakepy.sh")
		body = "#!/bin/sh\npwd > \"$COMPARE50_REC\"\necho \"$@\" >> \"$COMPARE50_REC\"\n"
	}
	require.NoError(t, os.WriteFile(script, []byte(body), 0o755))
	rec := filepath.Join(dir, "rec.txt")
	t.Setenv("COMPARE50_REC", rec)
	old := Compare50Python
	Compare50Python = script
	t.Cleanup(func() { Compare50Python = old })

	subsDir := filepath.Join(dir, "subs")
	archiveDir := filepath.Join(dir, "archive")
	for _, n := range []string{"a", "b"} {
		require.NoError(t, os.MkdirAll(filepath.Join(subsDir, n), 0o755))
	}
	for _, n := range []string{"ref_1", "ref_2"} {
		require.NoError(t, os.MkdirAll(filepath.Join(archiveDir, n), 0o755))
	}
	outDir := filepath.Join(dir, "out")

	readArgv := func(t *testing.T) []string {
		b, err := os.ReadFile(rec)
		require.NoError(t, err)
		lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(b), "\r\n", "\n")), "\n")
		require.Len(t, lines, 2)
		return strings.Fields(lines[1])
	}

	t.Run("archive", func(t *testing.T) {
		require.NoError(t, Compare50{MaxPairs: 7}.Check(context.Background(), subsDir, archiveDir, outDir))
		argv := readArgv(t)
		require.Contains(t, argv, "-a")
		require.Contains(t, argv, filepath.Join(archiveDir, "ref_1"))
		require.Contains(t, argv, filepath.Join(archiveDir, "ref_2"))
		require.Contains(t, argv, "--archive-only")
		require.Contains(t, argv, "--llm-pairs")
		require.Equal(t, "0", argv[indexOf(argv, "--llm-pairs")+1])
		// every submission folder keeps its best pair: -n is the folder count, not the cap
		require.Equal(t, "2", argv[indexOf(argv, "-n")+1])
	})

	t.Run("code run", func(t *testing.T) {
		require.NoError(t, Compare50{MaxPairs: 7}.Check(context.Background(), subsDir, "", outDir))
		argv := readArgv(t)
		require.NotContains(t, argv, "-a")
		require.NotContains(t, argv, "--archive-only")
		require.NotContains(t, argv, "--llm-pairs")
		require.Equal(t, "7", argv[indexOf(argv, "-n")+1], "code-copy run keeps its cap")
	})
}

func indexOf(s []string, v string) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

// A rerun must not trip compare50's "output exists" prompt (EOF -> exit 1).
func TestCompare50Check_RerunClearsOutDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh fake")
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "fakepy.sh")
	// Like compare50: refuse (stdout, exit 1) when -o already exists.
	body := "#!/bin/sh\nwhile [ \"$1\" != -o ]; do shift; done\n[ -e \"$2\" ] && { echo Quitting...; exit 1; }\nmkdir \"$2\"\n"
	require.NoError(t, os.WriteFile(script, []byte(body), 0o755))
	old := Compare50Python
	Compare50Python = script
	t.Cleanup(func() { Compare50Python = old })

	subsDir, out := filepath.Join(dir, "subs"), filepath.Join(dir, "out")
	require.NoError(t, os.MkdirAll(filepath.Join(subsDir, "a"), 0o755))
	require.NoError(t, Compare50{}.Check(context.Background(), subsDir, "", out))
	require.NoError(t, Compare50{}.Check(context.Background(), subsDir, "", out))
}
