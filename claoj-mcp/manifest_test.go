package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// newSandbox returns a sandbox rooted at a fresh temp folder.
func newSandbox(t *testing.T) *Sandbox {
	t.Helper()
	sb, err := NewSandbox(t.TempDir())
	require.NoError(t, err)
	return sb
}

// writeTestFolder creates <root>/<folder> with the given files and tests.json.
func writeTestFolder(t *testing.T, root, folder, testsJSON string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(root, folder)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for name, content := range files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644))
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tests.json"), []byte(testsJSON), 0o644))
	return dir
}

// zipEntries returns the entry names in zip order and each entry's content.
func zipEntries(t *testing.T, data []byte) ([]string, map[string]string) {
	t.Helper()
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	names := make([]string, 0, len(r.File))
	contents := make(map[string]string, len(r.File))
	for _, f := range r.File {
		names = append(names, f.Name)
		rc, err := f.Open()
		require.NoError(t, err)
		b, err := io.ReadAll(rc)
		require.NoError(t, err)
		require.NoError(t, rc.Close())
		contents[f.Name] = string(b)
	}
	return names, contents
}

const twoSubtasks = `{"subtasks":[
 {"points":30,"pretest":false,"cases":[{"in":"s1-01.in","out":"s1-01.out"}]},
 {"points":70,"pretest":true,"cases":[{"in":"s2-01.in","out":"s2-01.out"},{"in":"s2-02.in","out":"s2-02.out"}]}
]}`

func TestLoadPackageValid(t *testing.T) {
	sb := newSandbox(t)
	writeTestFolder(t, sb.root, "tests", twoSubtasks, map[string]string{
		"s1-01.in": "1\n", "s1-01.out": "one\n",
		"s2-01.in": "2\n", "s2-01.out": "two\n",
		"s2-02.in": "3\n", "s2-02.out": "three\n",
	})

	pkg, err := LoadPackage(sb, "tests")
	require.NoError(t, err)
	require.Len(t, pkg.Subtasks, 2)
	require.Equal(t, Packed{Points: 30, Pretest: false, Cases: 1},
		Packed{Points: pkg.Subtasks[0].Points, Pretest: pkg.Subtasks[0].Pretest, Cases: pkg.Subtasks[0].Cases})
	require.Equal(t, Packed{Points: 70, Pretest: true, Cases: 2},
		Packed{Points: pkg.Subtasks[1].Points, Pretest: pkg.Subtasks[1].Pretest, Cases: pkg.Subtasks[1].Cases})
	require.Zero(t, pkg.FixedCRLF)
	require.NotEmpty(t, pkg.Hash)

	// The second subtask's zip pairs the cases by number, so s2-01 and s2-02
	// are renamed 1.in/1.out and 2.in/2.out in manifest order.
	names, contents := zipEntries(t, pkg.Subtasks[1].Zip)
	require.Equal(t, []string{"1.in", "1.out", "2.in", "2.out"}, names)
	require.Equal(t, "2\n", contents["1.in"])
	require.Equal(t, "two\n", contents["1.out"])
	require.Equal(t, "3\n", contents["2.in"])
	require.Equal(t, "three\n", contents["2.out"])

	names, contents = zipEntries(t, pkg.Subtasks[0].Zip)
	require.Equal(t, []string{"1.in", "1.out"}, names)
	require.Equal(t, "1\n", contents["1.in"])
}

func TestLoadPackageIsDeterministic(t *testing.T) {
	sb := newSandbox(t)
	writeTestFolder(t, sb.root, "tests", twoSubtasks, map[string]string{
		"s1-01.in": "1\n", "s1-01.out": "one\n",
		"s2-01.in": "2\n", "s2-01.out": "two\n",
		"s2-02.in": "3\n", "s2-02.out": "three\n",
	})
	first, err := LoadPackage(sb, "tests")
	require.NoError(t, err)
	second, err := LoadPackage(sb, "tests")
	require.NoError(t, err)

	require.Equal(t, first.Hash, second.Hash)
	for i := range first.Subtasks {
		require.Equal(t, first.Subtasks[i].Zip, second.Subtasks[i].Zip,
			"the same folder must give the same zip bytes")
	}
}

func TestLoadPackageTestsJSONSymlink(t *testing.T) {
	sb := newSandbox(t)
	dir := filepath.Join(sb.root, "tests")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	for name, content := range map[string]string{
		"s1-01.in": "1\n", "s1-01.out": "one\n",
		"s2-01.in": "2\n", "s2-01.out": "two\n",
		"s2-02.in": "3\n", "s2-02.out": "three\n",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644))
	}
	require.NoError(t, os.WriteFile(filepath.Join(sb.root, "real-tests.json"), []byte(twoSubtasks), 0o644))

	link := filepath.Join(dir, "tests.json")
	if err := os.Symlink(filepath.Join(sb.root, "real-tests.json"), link); err != nil {
		t.Skipf("symlinks unavailable here: %v", err)
	}

	_, err := LoadPackage(sb, "tests")
	require.Error(t, err)
	require.Contains(t, err.Error(), "tests.json")
	require.Contains(t, err.Error(), "outside")

	// A symlink that stays inside the test folder is fine.
	t.Run("inside the folder", func(t *testing.T) {
		require.NoError(t, os.Remove(link))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "real.json"), []byte(twoSubtasks), 0o644))
		if err := os.Symlink("real.json", link); err != nil {
			t.Skipf("symlinks unavailable here: %v", err)
		}
		_, err := LoadPackage(sb, "tests")
		require.NoError(t, err)
	})
}

func TestLoadPackageTestsJSONBOM(t *testing.T) {
	sb := newSandbox(t)
	writeTestFolder(t, sb.root, "tests", "\ufeff"+twoSubtasks, map[string]string{
		"s1-01.in": "1\n", "s1-01.out": "one\n",
		"s2-01.in": "2\n", "s2-01.out": "two\n",
		"s2-02.in": "3\n", "s2-02.out": "three\n",
	})

	pkg, err := LoadPackage(sb, "tests")
	require.NoError(t, err)
	require.Len(t, pkg.Subtasks, 2)
}

func TestLoadPackageUnpackedLimitBeforeRead(t *testing.T) {
	old := maxUnpackedPerSubtask
	maxUnpackedPerSubtask = 100
	defer func() { maxUnpackedPerSubtask = old }()

	sb := newSandbox(t)
	dir := writeTestFolder(t, sb.root, "tests", `{"subtasks":[
 {"points":1,"cases":[{"in":"big.in","out":"a.out"}]}
]}`, map[string]string{"a.out": "x"})

	// A 1 GiB sparse file: reading it would be slow and fat, so an error that
	// names the file proves the size was checked before the read.
	big, err := os.Create(filepath.Join(dir, "big.in"))
	require.NoError(t, err)
	err = big.Truncate(1 << 30)
	require.NoError(t, err)
	require.NoError(t, big.Close())

	_, err = LoadPackage(sb, "tests")
	require.Error(t, err)
	require.Contains(t, err.Error(), "big.in")
	require.Contains(t, err.Error(), "split")
}

func TestLoadPackageCRLF(t *testing.T) {
	sb := newSandbox(t)
	writeTestFolder(t, sb.root, "tests", `{"subtasks":[
 {"points":10,"pretest":false,"cases":[{"in":"a.in","out":"a.out"}]}
]}`, map[string]string{
		"a.in":  "x\r\ny\r\n",
		"a.out": "z\r\n",
	})

	pkg, err := LoadPackage(sb, "tests")
	require.NoError(t, err)
	require.Equal(t, 2, pkg.FixedCRLF, "FixedCRLF counts files, not line endings")

	_, contents := zipEntries(t, pkg.Subtasks[0].Zip)
	require.Equal(t, "x\ny\n", contents["1.in"])
	require.Equal(t, "z\n", contents["1.out"])

	// The files on disk keep their CRLF.
	for _, name := range []string{"a.in", "a.out"} {
		data, err := os.ReadFile(filepath.Join(sb.root, "tests", name))
		require.NoError(t, err)
		require.Contains(t, string(data), "\r\n")
	}
}

func TestLoadPackageEmptyOutputAllowed(t *testing.T) {
	sb := newSandbox(t)
	writeTestFolder(t, sb.root, "tests", `{"subtasks":[
 {"points":10,"pretest":false,"cases":[{"in":"a.in","out":"a.out"}]}
]}`, map[string]string{"a.in": "1\n", "a.out": ""})

	pkg, err := LoadPackage(sb, "tests")
	require.NoError(t, err)
	names, contents := zipEntries(t, pkg.Subtasks[0].Zip)
	require.Equal(t, []string{"1.in", "1.out"}, names)
	require.Empty(t, contents["1.out"])
}

func TestLoadPackageSharedFile(t *testing.T) {
	sb := newSandbox(t)
	writeTestFolder(t, sb.root, "tests", `{"subtasks":[
 {"points":10,"pretest":false,"cases":[{"in":"a.in","out":"a.out"},{"in":"a.in","out":"b.out"}]}
]}`, map[string]string{"a.in": "1\n", "a.out": "1\n", "b.out": "2\n"})

	pkg, err := LoadPackage(sb, "tests")
	require.NoError(t, err)
	names, _ := zipEntries(t, pkg.Subtasks[0].Zip)
	require.Equal(t, []string{"1.in", "1.out", "2.in", "2.out"}, names)
}

func TestLoadPackageErrors(t *testing.T) {
	tests := []struct {
		name      string
		testsJSON string
		files     map[string]string
		rootFiles map[string]string // written next to the test folder, not inside it
		wantErr   string
	}{
		{
			name:      "missing file",
			testsJSON: `{"subtasks":[{"points":1,"cases":[{"in":"nope.in","out":"a.out"}]}]}`,
			files:     map[string]string{"a.out": "x"},
			wantErr:   `subtask 1 case 1: in "nope.in"`,
		},
		{
			name:      "empty input",
			testsJSON: `{"subtasks":[{"points":1,"cases":[{"in":"a.in","out":"a.out"}]}]}`,
			files:     map[string]string{"a.in": "  \n\t\r\n ", "a.out": "x"},
			wantErr:   `subtask 1 case 1: input "a.in" is empty`,
		},
		{
			name:      "no subtasks",
			testsJSON: `{"subtasks":[]}`,
			wantErr:   "no subtasks",
		},
		{
			name:      "subtask without cases",
			testsJSON: `{"subtasks":[{"points":1,"cases":[]}]}`,
			wantErr:   "subtask 1 has no cases",
		},
		{
			name:      "points below 1",
			testsJSON: `{"subtasks":[{"points":0,"cases":[{"in":"a.in","out":"a.out"}]}]}`,
			files:     map[string]string{"a.in": "1", "a.out": "1"},
			wantErr:   "subtask 1: points must be at least 1",
		},
		{
			name:      "unknown field in tests.json",
			testsJSON: `{"subtasks":[{"points":1,"extra":true,"cases":[{"in":"a.in","out":"a.out"}]}]}`,
			files:     map[string]string{"a.in": "1", "a.out": "1"},
			wantErr:   "unknown field",
		},
		{
			name:      "trailing data after the manifest",
			testsJSON: `{"subtasks":[{"points":1,"cases":[{"in":"a.in","out":"a.out"}]}]} {}`,
			files:     map[string]string{"a.in": "1", "a.out": "1"},
			wantErr:   "tests.json",
		},
		{
			name:      "missing input file name",
			testsJSON: `{"subtasks":[{"points":1,"cases":[{"in":"","out":"a.out"}]}]}`,
			files:     map[string]string{"a.out": "1"},
			wantErr:   "subtask 1 case 1: missing input file name",
		},
		{
			name:      "missing output file name",
			testsJSON: `{"subtasks":[{"points":1,"cases":[{"in":"a.in","out":""}]}]}`,
			files:     map[string]string{"a.in": "1"},
			wantErr:   "subtask 1 case 1: missing output file name",
		},
		{
			name:      "path above the folder",
			testsJSON: `{"subtasks":[{"points":1,"cases":[{"in":"../outside.in","out":"a.out"}]}]}`,
			files:     map[string]string{"a.out": "1"},
			rootFiles: map[string]string{"outside.in": "x"},
			wantErr:   `subtask 1 case 1: in "../outside.in"`,
		},
		{
			name:      "dot-dot in the middle of a path",
			testsJSON: `{"subtasks":[{"points":1,"cases":[{"in":"sub/../../outside.in","out":"a.out"}]}]}`,
			files:     map[string]string{"a.out": "1"},
			rootFiles: map[string]string{"outside.in": "x"},
			wantErr:   `subtask 1 case 1: in "sub/../../outside.in"`,
		},
		{
			name:      "absolute path",
			testsJSON: `{"subtasks":[{"points":1,"cases":[{"in":"ABS.in","out":"a.out"}]}]}`,
			files:     map[string]string{"a.out": "1"},
			rootFiles: map[string]string{"abs.in": "x"},
			wantErr:   "absolute path is not allowed",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sb := newSandbox(t)
			manifestJSON := tc.testsJSON
			if tc.name == "absolute path" {
				tc.wantErr = "subtask 1 case 1: in " + strconv.Quote(filepath.Join(sb.root, "abs.in"))
				quoted, mErr := json.Marshal(filepath.Join(sb.root, "abs.in"))
				require.NoError(t, mErr)
				manifestJSON = strings.Replace(manifestJSON, `"ABS.in"`, string(quoted), 1)
			}
			writeTestFolder(t, sb.root, "tests", manifestJSON, tc.files)
			for name, content := range tc.rootFiles {
				require.NoError(t, os.WriteFile(filepath.Join(sb.root, name), []byte(content), 0o644))
			}

			_, err := LoadPackage(sb, "tests")
			require.Error(t, err)
			require.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestLoadPackageLimits(t *testing.T) {
	require.Equal(t, 5000, maxFilesPerSubtask)
	require.Equal(t, int64(512)<<20, maxUnpackedPerSubtask)
	require.Equal(t, int64(8)<<20, zipChunkSize)
	require.Equal(t, 128, zipMaxChunks)

	t.Run("too many files", func(t *testing.T) {
		old := maxFilesPerSubtask
		maxFilesPerSubtask = 4
		defer func() { maxFilesPerSubtask = old }()

		sb := newSandbox(t)
		writeTestFolder(t, sb.root, "tests", `{"subtasks":[
 {"points":1,"cases":[{"in":"a.in","out":"a.out"},{"in":"b.in","out":"b.out"},{"in":"c.in","out":"c.out"}]}
]}`, map[string]string{
			"a.in": "1", "a.out": "1", "b.in": "2", "b.out": "2", "c.in": "3", "c.out": "3",
		})
		_, err := LoadPackage(sb, "tests")
		require.Error(t, err)
		require.Contains(t, err.Error(), "subtask 1")
		require.Contains(t, err.Error(), "split")
	})

	t.Run("too much unpacked", func(t *testing.T) {
		old := maxUnpackedPerSubtask
		maxUnpackedPerSubtask = 10
		defer func() { maxUnpackedPerSubtask = old }()

		sb := newSandbox(t)
		writeTestFolder(t, sb.root, "tests", `{"subtasks":[
 {"points":1,"cases":[{"in":"a.in","out":"a.out"},{"in":"b.in","out":"b.out"}]}
]}`, map[string]string{
			"a.in": "0123456789", "a.out": "0123456789", "b.in": "x", "b.out": "y",
		})
		_, err := LoadPackage(sb, "tests")
		require.Error(t, err)
		require.Contains(t, err.Error(), "subtask 1")
		require.Contains(t, err.Error(), "split")
	})

	t.Run("zip over the chunk limit", func(t *testing.T) {
		oldChunk, oldMax := zipChunkSize, zipMaxChunks
		zipChunkSize = 4
		zipMaxChunks = 2
		defer func() { zipChunkSize, zipMaxChunks = oldChunk, oldMax }()

		sb := newSandbox(t)
		writeTestFolder(t, sb.root, "tests", `{"subtasks":[
 {"points":1,"cases":[{"in":"a.in","out":"a.out"}]}
]}`, map[string]string{
			"a.in": "abcdefghijklmnopqrst", "a.out": "uvwxyz012345",
		})
		_, err := LoadPackage(sb, "tests")
		require.Error(t, err)
		require.Contains(t, err.Error(), "subtask 1")
		require.Contains(t, err.Error(), "split")
	})
}

func TestLoadPackageHash(t *testing.T) {
	files := map[string]string{
		"a.in": "1\n", "a.out": "out\n", "b.in": "2\n", "b.out": "more\n",
	}
	manifest := `{"subtasks":[
 {"points":1,"cases":[{"in":"a.in","out":"a.out"},{"in":"b.in","out":"b.out"}]}
]}`

	load := func(t *testing.T, json string, files map[string]string) *Package {
		t.Helper()
		sb := newSandbox(t)
		writeTestFolder(t, sb.root, "tests", json, files)
		pkg, err := LoadPackage(sb, "tests")
		require.NoError(t, err)
		return pkg
	}

	base := load(t, manifest, files)

	t.Run("stable for the same folder", func(t *testing.T) {
		again := load(t, manifest, files)
		require.Equal(t, base.Hash, again.Hash)
	})

	t.Run("one byte of a file changes it", func(t *testing.T) {
		changed := map[string]string{}
		for name, content := range files {
			changed[name] = content
		}
		changed["b.in"] = "3\n"
		require.NotEqual(t, base.Hash, load(t, manifest, changed).Hash)
	})

	t.Run("moving bytes between files changes it", func(t *testing.T) {
		// Same total bytes and same file count, different distribution.
		moved := map[string]string{
			"a.in": "1\n", "a.out": "out", "b.in": "2\n", "b.out": " more\n",
		}
		require.NotEqual(t, base.Hash, load(t, manifest, moved).Hash)
	})

	t.Run("points change it", func(t *testing.T) {
		other := `{"subtasks":[
 {"points":2,"cases":[{"in":"a.in","out":"a.out"},{"in":"b.in","out":"b.out"}]}
]}`
		require.NotEqual(t, base.Hash, load(t, other, files).Hash)
	})

	t.Run("case order changes it", func(t *testing.T) {
		swapped := `{"subtasks":[
 {"points":1,"cases":[{"in":"b.in","out":"b.out"},{"in":"a.in","out":"a.out"}]}
]}`
		require.NotEqual(t, base.Hash, load(t, swapped, files).Hash)
	})

	t.Run("subtask boundary", func(t *testing.T) {
		// Same files in the same order, same points: only the split between the
		// subtasks differs, so the hash must record where each subtask ends.
		left := `{"subtasks":[
 {"points":1,"cases":[{"in":"a.in","out":"a.out"},{"in":"b.in","out":"b.out"}]},
 {"points":1,"cases":[{"in":"c.in","out":"c.out"}]}
]}`
		right := `{"subtasks":[
 {"points":1,"cases":[{"in":"a.in","out":"a.out"}]},
 {"points":1,"cases":[{"in":"b.in","out":"b.out"},{"in":"c.in","out":"c.out"}]}
]}`
		boundary := map[string]string{
			"a.in": "1\n", "a.out": "1\n", "b.in": "2\n", "b.out": "2\n",
			"c.in": "3\n", "c.out": "3\n",
		}
		require.NotEqual(t, load(t, left, boundary).Hash, load(t, right, boundary).Hash)
	})
}
