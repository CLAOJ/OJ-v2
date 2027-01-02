package problemdata

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/stretchr/testify/require"
)

func TestHasTests(t *testing.T) {
	old := config.C.App.ProblemDataRoot
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	config.C.App.ProblemDataRoot = ""
	require.True(t, HasTests("p"), "cannot be told without a data root")
	root := t.TempDir()
	config.C.App.ProblemDataRoot = root
	require.True(t, HasTests("p"), "an empty data root is not mounted")
	require.NoError(t, os.Mkdir(filepath.Join(root, "other"), 0o755))
	require.False(t, HasTests("p"))
	require.NoError(t, Clear("p"))
	require.NoError(t, os.Mkdir(filepath.Join(root, "p"), 0o755))
	for init, want := range map[string]bool{
		"checker: standard\n":                                    false,
		"archive: a.zip\n":                                       true, // found by file name
		"archive: a.zip\ntest_cases: []\n":                       false,
		"test_cases: []\npretest_test_cases:\n- {in: a, out: b}": true,
		"test_cases:\n- {in: a, out: b}\n":                       true,
		"test_cases: {input_format: x}\n":                        true,
		": not yaml: [":                                          true,
	} {
		require.NoError(t, os.WriteFile(filepath.Join(root, "p", "init.yml"), []byte(init), 0o644))
		require.Equal(t, want, HasTests("p"), init)
	}
}

func TestSyncError(t *testing.T) {
	t.Chdir(t.TempDir())
	require.Empty(t, SyncError("p"))
	require.NoError(t, SetSyncError("p", ""))
	require.NoError(t, SetSyncError("p", "batch 1 is empty"))
	require.Equal(t, "batch 1 is empty", SyncError("p"))
	require.NoError(t, Rename("p", "q"))
	require.Equal(t, "batch 1 is empty", SyncError("q"), "a renamed problem is still out of step")
	require.NoError(t, SetSyncError("q", ""))
	require.Empty(t, SyncError("q"))
	require.Error(t, SetSyncError("../p", "x"))
}

// HasTests keeps its answer until the file changes.
func TestHasTests_FollowsTheFile(t *testing.T) {
	old := config.C.App.ProblemDataRoot
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	config.C.App.ProblemDataRoot = t.TempDir()
	path := filepath.Join(config.C.App.ProblemDataRoot, "p", "init.yml")
	require.NoError(t, os.Mkdir(filepath.Dir(path), 0o755))
	require.False(t, HasTests("p"))
	at := time.Now().Add(-time.Hour)
	for _, step := range []struct {
		init string
		want bool
	}{{"test_cases: []\n", false}, {"test_cases: [1]\n", true}, {"test_cases: []\n", false}} {
		require.NoError(t, os.WriteFile(path, []byte(step.init), 0o644))
		at = at.Add(time.Second)
		require.NoError(t, os.Chtimes(path, at, at))
		for range 2 {
			require.Equal(t, step.want, HasTests("p"))
		}
	}
	require.NoError(t, os.Remove(path))
	require.False(t, HasTests("p"))
}

func TestFingerprint(t *testing.T) {
	old := config.C.App.ProblemDataRoot
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	config.C.App.ProblemDataRoot = t.TempDir()
	dir := filepath.Join(config.C.App.ProblemDataRoot, "p")
	require.Empty(t, Fingerprint("p"))
	require.NoError(t, os.Mkdir(dir, 0o755))
	write := func(name, text string, at time.Time) string {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644))
		require.NoError(t, os.Chtimes(filepath.Join(dir, name), at, at))
		return Fingerprint("p")
	}
	at := time.Now().Add(-time.Hour)
	first := write("init.yml", "a: 1", at)
	require.NotEmpty(t, first)
	require.Equal(t, first, write("init.yml", "a: 1", at.Add(time.Minute)), "the same init.yml, written again")
	require.NotEqual(t, first, write("init.yml", "a: 2", at))
	write("init.yml", "a: 1", at)
	tests := write("a.zip", "x", at)
	require.NotEqual(t, first, tests)
	require.NotEqual(t, tests, write("a.zip", "y", at.Add(time.Second)))
	require.Equal(t, write("a.zip", "x", at), write("statement.pdf", "%PDF", at), "a statement is no test")
}

// Saving the same tests or the same program again makes another file with the same inside.
func TestFingerprintGoesByContent(t *testing.T) {
	old := config.C.App.ProblemDataRoot
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	config.C.App.ProblemDataRoot = t.TempDir()
	dir := filepath.Join(config.C.App.ProblemDataRoot, "p")
	require.NoError(t, os.Mkdir(dir, 0o755))
	at := time.Now().Add(-time.Hour)
	put := func(name string, raw []byte) (now, before string) {
		at = at.Add(time.Second)
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), raw, 0o644))
		require.NoError(t, os.Chtimes(filepath.Join(dir, name), at, at))
		return Fingerprint("p"), OldFingerprint("p")
	}
	archive := func(text string) []byte {
		var raw bytes.Buffer
		w := zip.NewWriter(&raw)
		f, err := w.CreateHeader(&zip.FileHeader{Name: "1.in", Method: zip.Deflate, Modified: at})
		require.NoError(t, err)
		f.Write([]byte(text))
		require.NoError(t, w.Close())
		return raw.Bytes()
	}
	first, before := put("a.zip", archive("1 2"))
	require.NotEmpty(t, first)
	changed, _ := put("a.zip", archive("1 3"))
	require.NotEqual(t, first, changed)
	again, oldAgain := put("a.zip", archive("1 2"))
	require.Equal(t, first, again)
	require.NotEqual(t, before, oldAgain, "the old way goes by time")

	program, _ := put("chk.cpp", []byte("return 0;"))
	other, _ := put("chk.cpp", []byte("return 1;"))
	require.NotEqual(t, program, other, "as long as before")
	back, _ := put("chk.cpp", []byte("return 0;"))
	require.Equal(t, program, back)
}
