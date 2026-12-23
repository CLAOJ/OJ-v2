package polygon

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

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

// zipOfDamaged builds a zip with one stored entry, then damages one of its own
// bytes, so the entry no longer holds what the zip says it holds.
func zipOfDamaged(t *testing.T) string {
	t.Helper()
	var data bytes.Buffer
	w := zip.NewWriter(&data)
	// Stored, so the content stays in the archive where it can be found and damaged.
	out, err := w.CreateHeader(&zip.FileHeader{Name: "a.txt", Method: zip.Store})
	require.NoError(t, err)
	_, err = out.Write([]byte("content"))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	at := bytes.LastIndex(data.Bytes(), []byte("content"))
	require.Greater(t, at, 0)
	data.Bytes()[at] ^= 0xff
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
		require.Error(t, Unpack(context.Background(), zipOf(t, append([]string{"first"}, names...)...), filepath.Join(parent, "out")), names)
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

	err = Unpack(context.Background(), link, filepath.Join(t.TempDir(), "out"))
	require.ErrorContains(t, err, "link")
	var refusal *Refusal
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, "bad_package", refusal.Code)

	oldBytes, oldEntries := maxPackageBytes, maxPackageEntries
	defer func() { maxPackageBytes, maxPackageEntries = oldBytes, oldEntries }()
	maxPackageBytes = 13 // two entries of 7 bytes
	err = Unpack(context.Background(), zipOf(t, "a", "b"), filepath.Join(t.TempDir(), "out"))
	require.ErrorContains(t, err, "more than the 13 bytes")
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, "too_big", refusal.Code)

	// A size that lies: the entry says less than it holds.
	left := int64(3)
	reader, err := zip.OpenReader(zipOf(t, "a"))
	require.NoError(t, err)
	defer reader.Close()
	require.ErrorContains(t, unpackEntry(reader.File[0], filepath.Join(t.TempDir(), "a"), &left), "more than")

	// A damaged entry: the package caused it, so the import is refused by it.
	err = Unpack(context.Background(), zipOfDamaged(t), filepath.Join(t.TempDir(), "out"))
	var damaged *Refusal
	require.ErrorAs(t, err, &damaged)
	require.Equal(t, "bad_package", damaged.Code)

	maxPackageBytes, maxPackageEntries = oldBytes, 1
	err = Unpack(context.Background(), zipOf(t, "a", "b"), filepath.Join(t.TempDir(), "out"))
	require.ErrorContains(t, err, "2 entries")
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, "too_big", refusal.Code)
}

func TestUnpack(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "out")
	require.NoError(t, Unpack(context.Background(), zipOf(t, "d/", "d/a", `d\e\b`, "top"), dest))
	for _, name := range []string{"d/a", "d/e/b", "top"} {
		got, err := os.ReadFile(filepath.Join(dest, name))
		require.NoError(t, err)
		require.Equal(t, "content", string(got))
	}
	// An existing folder is never reused, and what is in it is left alone.
	require.NoError(t, os.WriteFile(filepath.Join(dest, "keep.txt"), []byte("keep"), 0o644))
	require.Error(t, Unpack(context.Background(), zipOf(t, "x"), dest), "an existing folder is never reused")
	kept, err := os.ReadFile(filepath.Join(dest, "keep.txt"))
	require.NoError(t, err)
	require.Equal(t, "keep", string(kept))
}

func TestUnpackErrorKinds(t *testing.T) {
	var refusal *Refusal
	err := Unpack(context.Background(), filepath.Join(t.TempDir(), "gone.zip"), filepath.Join(t.TempDir(), "out"))
	require.ErrorIs(t, err, fs.ErrNotExist)
	require.False(t, errors.As(err, &refusal), "a file that cannot be opened is no fault of the package")

	text := filepath.Join(t.TempDir(), "p.zip")
	require.NoError(t, os.WriteFile(text, []byte("not a zip"), 0o644))
	require.ErrorAs(t, Unpack(context.Background(), text, filepath.Join(t.TempDir(), "out")), &refusal)
	require.Equal(t, "bad_package", refusal.Code)
}

func TestUnpackCountsFolders(t *testing.T) {
	old := maxPackageEntries
	defer func() { maxPackageEntries = old }()
	maxPackageEntries = 5
	require.NoError(t, Unpack(context.Background(), zipOf(t, "a/b/x", "a/b/y", "a/z"), filepath.Join(t.TempDir(), "out")), "2 folders and 3 files")

	parent := t.TempDir()
	err := Unpack(context.Background(), zipOf(t, "a/b/x", "c/d/y"), filepath.Join(parent, "out"))
	var refusal *Refusal
	require.ErrorAs(t, err, &refusal)
	require.Equal(t, "too_big", refusal.Code)
	require.Equal(t, map[string]string{"entries": "6", "max": "5"}, refusal.Args)
	left, err := os.ReadDir(parent)
	require.NoError(t, err)
	require.Empty(t, left)
}

func TestUnpackLimitsTheEntryList(t *testing.T) {
	old := maxDirectoryBytes
	defer func() { maxDirectoryBytes = old }()
	maxDirectoryBytes = 16 << 10
	// The limit is on the list alone: what the entries hold can be larger.
	var big bytes.Buffer
	w := zip.NewWriter(&big)
	out, err := w.CreateHeader(&zip.FileHeader{Name: "a", Method: zip.Store})
	require.NoError(t, err)
	_, err = out.Write(bytes.Repeat([]byte("x"), 64<<10))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	file := filepath.Join(t.TempDir(), "p.zip")
	require.NoError(t, os.WriteFile(file, big.Bytes(), 0o644))
	require.NoError(t, Unpack(context.Background(), file, filepath.Join(t.TempDir(), "out")))

	many := make([]string, 1000)
	for i := range many {
		many[i] = strconv.Itoa(i)
	}
	big.Reset()
	w = zip.NewWriter(&big)
	_, err = w.CreateHeader(&zip.FileHeader{Name: "a", Comment: strings.Repeat("c", 60000)})
	require.NoError(t, err)
	require.NoError(t, w.Close())
	require.NoError(t, os.WriteFile(file, big.Bytes(), 0o644))
	for name, zipPath := range map[string]string{"many entries": zipOf(t, many...), "a long comment": file} {
		var refusal *Refusal
		require.ErrorAs(t, Unpack(context.Background(), zipPath, filepath.Join(t.TempDir(), "out")), &refusal, name)
		require.Equal(t, "bad_package", refusal.Code)
		require.ErrorContains(t, refusal, "list of files")
	}
}

func TestUnpackStops(t *testing.T) {
	parent := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, Unpack(ctx, zipOf(t, "a", "b"), filepath.Join(parent, "out")), context.Canceled)
	left, err := os.ReadDir(parent)
	require.NoError(t, err)
	require.Empty(t, left)
}
