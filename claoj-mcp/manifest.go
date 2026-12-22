package main

// Test folder format and packing: reads <folder>/tests.json and builds one zip
// per subtask in memory, ready for the chunked upload (see the '### Test tools'
// section of docs/superpowers/specs/2026-12-22-claoj-mcp-design.md).

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Case is one test case. In and Out are file names relative to the test folder.
type Case struct {
	In  string `json:"in"`
	Out string `json:"out"`
}

// Subtask is one scored part of the problem.
type Subtask struct {
	Points  int    `json:"points"`
	Pretest bool   `json:"pretest"`
	Cases   []Case `json:"cases"`
}

// Manifest is the content of tests.json.
type Manifest struct {
	Subtasks []Subtask `json:"subtasks"`
}

// Packed is one subtask ready to upload.
type Packed struct {
	Points  int
	Pretest bool
	Cases   int
	Zip     []byte
}

// Package is everything upload_tests needs from a test folder.
type Package struct {
	Subtasks  []Packed
	FixedCRLF int
	Hash      string
}

// Limits per subtask. They match what the server accepts in ExtractZIP
// (claoj/utils): 5000 entries and 512 MiB unpacked per zip, and the chunked
// upload accepts 128 chunks of 8 MiB. Package variables so tests can shrink them.
var (
	maxFilesPerSubtask    = 5000
	maxUnpackedPerSubtask = int64(512) << 20
	zipChunkSize          = int64(8) << 20
	zipMaxChunks          = 128
)

// utf8BOM is stripped from tests.json only, never from test files.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// zipModTime is fixed so the same folder always produces the same zip bytes.
var zipModTime = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

// LoadPackage reads <folder>/tests.json inside the sandbox, checks every file
// and returns one zip per subtask. Each file is read once: the hash, the CRLF
// fix and the zip all use the same bytes, so a file edited meanwhile cannot
// give a hash that differs from what is uploaded.
func LoadPackage(files *Sandbox, folder string) (*Package, error) {
	folderPath, err := files.Resolve(folder)
	if err != nil {
		return nil, fmt.Errorf("test folder %q: %w", folder, err)
	}
	info, err := os.Stat(folderPath)
	if err != nil {
		return nil, fmt.Errorf("test folder %q: %w", folder, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("test folder %q is not a folder", folder)
	}

	manifestPath, err := resolveInFolder(folderPath, "tests.json")
	if err != nil {
		return nil, fmt.Errorf("tests.json: %w", err)
	}
	manifest, err := readManifest(manifestPath, folder)
	if err != nil {
		return nil, err
	}
	if len(manifest.Subtasks) == 0 {
		return nil, errors.New("tests.json: no subtasks")
	}

	pkg := &Package{}
	h := sha256.New()
	for i, st := range manifest.Subtasks {
		packed, err := packSubtask(folderPath, i+1, st, h, pkg)
		if err != nil {
			return nil, err
		}
		pkg.Subtasks = append(pkg.Subtasks, *packed)
	}
	pkg.Hash = hex.EncodeToString(h.Sum(nil))
	return pkg, nil
}

// readManifest decodes tests.json strictly: unknown fields and data after the
// manifest are errors.
func readManifest(path, folder string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s/tests.json: %w", folder, err)
	}
	// Windows editors sometimes write a UTF-8 byte order mark.
	data = bytes.TrimPrefix(data, utf8BOM)
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("tests.json: %w", err)
	}
	var trailing json.RawMessage
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, errors.New("tests.json: data after the manifest")
	}
	return &m, nil
}

// packSubtask reads and checks one subtask's files and builds its zip. Files
// are renamed to N.in / N.out because the server pairs cases by the first
// number in the name. The hash of every file is written to h, in manifest
// order, from the original bytes, and the CRLF count is added to pkg.
func packSubtask(folderPath string, num int, st Subtask, h hash.Hash, pkg *Package) (*Packed, error) {
	if st.Points < 1 {
		return nil, fmt.Errorf("subtask %d: points must be at least 1", num)
	}
	if len(st.Cases) == 0 {
		return nil, fmt.Errorf("subtask %d has no cases", num)
	}
	if entries := 2 * len(st.Cases); entries > maxFilesPerSubtask {
		return nil, fmt.Errorf("subtask %d has %d files, at most %d per subtask: split the subtask",
			num, entries, maxFilesPerSubtask)
	}

	hashNumber(h, int64(st.Points))
	hashNumber(h, int64(len(st.Cases)))
	if st.Pretest {
		h.Write([]byte{1})
	} else {
		h.Write([]byte{0})
	}

	var zb bytes.Buffer
	zw := zip.NewWriter(&zb)
	unpacked := int64(0)
	for j, c := range st.Cases {
		caseNum := j + 1
		for _, file := range []struct {
			field, ext, path string
		}{{"input", "in", c.In}, {"output", "out", c.Out}} {
			if file.path == "" {
				return nil, fmt.Errorf("subtask %d case %d: missing %s file name", num, caseNum, file.field)
			}
			orig, size, err := readTestFile(folderPath, file.path, maxUnpackedPerSubtask-unpacked)
			if errors.Is(err, os.ErrNotExist) {
				return nil, fmt.Errorf("subtask %d case %d: %s %q: file does not exist", num, caseNum, file.ext, file.path)
			}
			if err != nil {
				return nil, fmt.Errorf("subtask %d case %d: %s %q: %w", num, caseNum, file.ext, file.path, err)
			}
			unpacked += size
			if unpacked > maxUnpackedPerSubtask {
				return nil, fmt.Errorf("subtask %d: files total %d MiB, at most %d MiB per subtask: split the subtask",
					num, unpacked>>20, maxUnpackedPerSubtask>>20)
			}
			if file.ext == "in" && len(bytes.TrimSpace(orig)) == 0 {
				return nil, fmt.Errorf("subtask %d case %d: input %q is empty", num, caseNum, file.path)
			}

			hashNumber(h, int64(len(orig)))
			h.Write(orig)

			fixed, changed := fixCRLF(orig)
			if changed {
				pkg.FixedCRLF++
			}
			w, err := zw.CreateHeader(&zip.FileHeader{
				Name:     fmt.Sprintf("%d.%s", caseNum, file.ext),
				Method:   zip.Deflate,
				Modified: zipModTime,
			})
			if err != nil {
				return nil, fmt.Errorf("subtask %d case %d: zip: %w", num, caseNum, err)
			}
			if _, err := w.Write(fixed); err != nil {
				return nil, fmt.Errorf("subtask %d case %d: zip: %w", num, caseNum, err)
			}
		}
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("subtask %d: zip: %w", num, err)
	}
	if maxZip := zipChunkSize * int64(zipMaxChunks); int64(zb.Len()) > maxZip {
		return nil, fmt.Errorf("subtask %d: zip is %d MiB, at most %d chunks of %d MiB: split the subtask",
			num, int64(zb.Len())>>20, zipMaxChunks, zipChunkSize>>20)
	}

	return &Packed{Points: st.Points, Pretest: st.Pretest, Cases: len(st.Cases), Zip: zb.Bytes()}, nil
}

// readTestFile resolves name inside the test folder, refuses it when its size
// would pass the remaining budget, and then reads it once. It returns the bytes
// read and how many bytes were actually read.
func readTestFile(folderPath, name string, remaining int64) ([]byte, int64, error) {
	resolved, err := resolveInFolder(folderPath, name)
	if err != nil {
		return nil, 0, err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, 0, err
	}
	if info.IsDir() {
		return nil, 0, errors.New("is a folder, not a file")
	}
	if info.Size() > remaining {
		return nil, info.Size(), fmt.Errorf("file is %d bytes, the subtask has %d bytes left: split the subtask", info.Size(), remaining)
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return nil, 0, err
	}
	return data, int64(len(data)), nil
}

// resolveInFolder joins name with the test folder and refuses anything that
// does not stay inside it. Names must be relative and contain no "..", so the
// result cannot escape by a symlink or a cleaned path.
func resolveInFolder(folder, name string) (string, error) {
	if filepath.IsAbs(name) {
		return "", errors.New("absolute path is not allowed")
	}
	for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == ".." {
			return "", errors.New(`".." is not allowed`)
		}
	}
	resolved, err := resolveSymlinksDeep(filepath.Join(folder, filepath.FromSlash(name)))
	if err != nil {
		return "", err
	}
	if !inside(folder, resolved) {
		return "", fmt.Errorf("%q is outside the test folder", name)
	}
	return resolved, nil
}

// fixCRLF replaces \r\n with \n only; a lone \r stays. It reports whether the
// file changed.
func fixCRLF(b []byte) ([]byte, bool) {
	if !bytes.Contains(b, []byte("\r\n")) {
		return b, false
	}
	return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")), true
}

// hashNumber writes a length or number into the hash, so moving bytes between
// files changes the hash even when the total stays the same.
func hashNumber(h hash.Hash, v int64) {
	var b [8]byte
	binary.LittleEndian.PutUint64(b[:], uint64(v))
	h.Write(b[:])
}
