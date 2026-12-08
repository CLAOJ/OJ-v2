package v2

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/stretchr/testify/require"
)

// The problem page labels a problem file I/O from the judge's init.yml.
func TestProblemFileIO(t *testing.T) {
	root := t.TempDir()
	old := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = root
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })

	for code, init := range map[string]string{
		"fileio": "archive: a.zip\nfile_io:\n  input: bai1.inp\n  output: bai1.out\n",
		"stdio":  "archive: a.zip\nchecker: standard\n",
	} {
		require.NoError(t, os.MkdirAll(filepath.Join(root, code), 0755))
		require.NoError(t, os.WriteFile(filepath.Join(root, code, "init.yml"), []byte(init), 0644))
	}

	require.Equal(t, "bai1.inp", problemFileIO("fileio")["input"])
	require.Equal(t, "bai1.out", problemFileIO("fileio")["output"])
	require.Nil(t, problemFileIO("stdio"))
	require.Nil(t, problemFileIO("missing"))
	require.Nil(t, problemFileIO("../fileio"))
}
