package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSandbox(t *testing.T) {
	base := t.TempDir()
	work := filepath.Join(base, "work")
	sibling := filepath.Join(base, "work2")
	require.NoError(t, os.MkdirAll(filepath.Join(work, "sub"), 0o755))
	require.NoError(t, os.MkdirAll(sibling, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(sibling, "secret.txt"), []byte("x"), 0o644))

	root, err := filepath.EvalSymlinks(work)
	require.NoError(t, err)

	sandbox, err := NewSandbox(work)
	require.NoError(t, err)

	t.Run("file inside is fine", func(t *testing.T) {
		got, err := sandbox.Resolve(filepath.Join("sub", "a.txt"))
		require.NoError(t, err)
		require.Equal(t, filepath.Join(root, "sub", "a.txt"), got)
	})

	t.Run("file that does not exist yet is fine", func(t *testing.T) {
		got, err := sandbox.Resolve("new/deep/b.txt")
		require.NoError(t, err)
		require.Equal(t, filepath.Join(root, "new", "deep", "b.txt"), got)
	})

	t.Run("absolute path inside is fine", func(t *testing.T) {
		got, err := sandbox.Resolve(filepath.Join(work, "abs.txt"))
		require.NoError(t, err)
		require.Equal(t, filepath.Join(root, "abs.txt"), got)
	})

	t.Run("parent escape", func(t *testing.T) {
		_, err := sandbox.Resolve(filepath.Join("..", "x"))
		require.Error(t, err)
	})

	t.Run("absolute path outside", func(t *testing.T) {
		_, err := sandbox.Resolve(filepath.Join(base, "elsewhere.txt"))
		require.Error(t, err)
	})

	t.Run("sibling folder sharing the prefix", func(t *testing.T) {
		_, err := sandbox.Resolve(filepath.Join("..", "work2", "secret.txt"))
		require.Error(t, err)
	})

	t.Run("symlink pointing outside", func(t *testing.T) {
		link := filepath.Join(work, "out-link")
		if err := os.Symlink(filepath.Join(sibling, "secret.txt"), link); err != nil {
			t.Skipf("symlinks unavailable here: %v", err)
		}
		_, err := sandbox.Resolve("out-link")
		require.Error(t, err)
	})

	t.Run("dangling symlink", func(t *testing.T) {
		link := filepath.Join(work, "dangle")
		if err := os.Symlink(filepath.Join(sibling, "gone.txt"), link); err != nil {
			t.Skipf("symlinks unavailable here: %v", err)
		}
		_, err := sandbox.Resolve("dangle")
		require.Error(t, err)
	})
}

// A UNC or device path is refused before the file system is touched, because the
// sandbox root is a local folder.
func TestSandboxRefusesRemotePaths(t *testing.T) {
	base := t.TempDir()
	sandbox, err := NewSandbox(base)
	require.NoError(t, err)

	// Any two leading characters out of \ and / are a UNC or device path:
	// filepath.Clean turns a mixed pair into one too. A leading separator followed
	// by ?? is the extended form, where the rest is taken as written.
	for _, path := range []string{`\\server\share\tests`, `\\?\C:\tests`, `//server/share/tests`,
		`/\\server`, `\\/server`, `/\server`, `\??\UNC\host\share`, `/??/UNC/host/share`, `\??\C:\x`} {
		_, err := sandbox.Resolve(path)
		require.Error(t, err, path)
		require.Contains(t, err.Error(), "UNC or device path")
	}

	_, err = NewSandbox(`\\server\share`)
	require.Error(t, err)
	require.Contains(t, err.Error(), "UNC or device path")

	// An absolute path inside the folder still works.
	_, err = sandbox.Resolve(filepath.Join(base, "inside.txt"))
	require.NoError(t, err)
}
