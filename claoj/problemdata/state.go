package problemdata

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/CLAOJ/claoj/config"
	"gopkg.in/yaml.v3"
)

// Clear takes the tests away from the judges: init.yml stays, with its checker and
// grader keys but no test, and the archive that Write made is removed. A problem
// without judge files has nothing to clear.
func Clear(code string) error {
	if config.C.App.ProblemDataRoot == "" {
		return nil
	}
	dir, err := problemDir(code)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "init.yml")
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	init := map[string]any{}
	if err := yaml.Unmarshal(raw, &init); err != nil {
		return fmt.Errorf("existing init.yml: %w", err)
	}
	delete(init, "archive")
	delete(init, "pretest_test_cases")
	init["test_cases"] = []any{}
	if raw, err = yaml.Marshal(init); err != nil {
		return err
	}
	if err := writeFileAtomic(path, raw); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(dir, code+"_v2.zip")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// HasTests reports whether the judges have a test to run for problem code. What
// cannot be told (no data root here, an empty one, an unreadable file) counts as having some: the
// judge then decides.
func HasTests(code string) bool {
	root := config.C.App.ProblemDataRoot
	if root == "" {
		return true
	}
	folder, err := os.Open(root)
	if err != nil {
		return true
	}
	_, err = folder.Readdirnames(1) // an empty root is one that is not mounted
	folder.Close()
	if err != nil {
		return true
	}
	dir, err := problemDir(code)
	if err != nil {
		return true
	}
	path := filepath.Join(dir, "init.yml")
	info, err := os.Stat(path)
	if err != nil {
		return !errors.Is(err, os.ErrNotExist)
	}
	// Every view of a problem asks, so the answer is kept until the file changes.
	now := testsSeen{at: info.ModTime(), size: info.Size()}
	if seen, ok := testsKnown.Load(path); ok && seen.(testsSeen).at.Equal(now.at) && seen.(testsSeen).size == now.size {
		return seen.(testsSeen).some
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return !errors.Is(err, os.ErrNotExist)
	}
	now.some = lists(raw)
	testsKnown.Store(path, now)
	return now.some
}

// testsKnown holds a testsSeen for each init.yml that HasTests has read.
var testsKnown sync.Map

type testsSeen struct {
	at   time.Time
	size int64
	some bool
}

// lists reports whether an init.yml names tests.
func lists(raw []byte) bool {
	init := map[string]any{}
	if yaml.Unmarshal(raw, &init) != nil {
		return true
	}
	some := func(key string) bool {
		v, set := init[key]
		list, isList := v.([]any)
		return set && v != nil && (!isList || len(list) > 0)
	}
	if some("test_cases") || some("pretest_test_cases") {
		return true
	}
	// Without a list the judge looks for tests in the archive by their names.
	_, listed := init["test_cases"]
	return !listed && init["archive"] != nil
}

// Fingerprint changes whenever something in the judges' folder of problem code does:
// init.yml, the archive, loose tests, a checker. It goes by what init.yml, zips and
// programs hold, so a change that is undone brings the old one back. "" when there is
// no folder to look at.
func Fingerprint(code string) string { return fingerprint(code, contentOf) }

// OldFingerprint is how Fingerprint was before 2027: only init.yml by what it holds.
// Results from then are compared with it.
func OldFingerprint(code string) string {
	return fingerprint(code, func(path string, _ fs.FileInfo) (string, error) {
		if filepath.Base(path) != "init.yml" {
			return "", nil
		}
		raw, err := os.ReadFile(path)
		return fmt.Sprintf("%x", sha256.Sum256(raw)), err
	})
}

// contentsKnown holds a contentSeen for each file that contentOf has read.
var contentsKnown sync.Map

type contentSeen struct {
	at   time.Time
	size int64
	sum  string
}

// contentOf is a sum over what a file holds, kept until the file changes. "" for one
// that counts by its time: a loose test can be large.
func contentOf(path string, info fs.FileInfo) (string, error) {
	var read func(h io.Writer) error
	switch strings.ToLower(filepath.Ext(path)) {
	case ".zip":
		read = func(h io.Writer) error {
			archive, err := zip.OpenReader(path)
			if err != nil {
				return err
			}
			defer archive.Close()
			for _, f := range archive.File { // the sums are in the directory of the zip
				fmt.Fprintf(h, "%q %d %x\n", f.Name, f.UncompressedSize64, f.CRC32)
			}
			return nil
		}
	case ".yml", ".cpp", ".cc", ".c", ".h", ".hpp", ".pas", ".java", ".py":
		read = func(h io.Writer) error {
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(h, f)
			return err
		}
	default:
		return "", nil
	}
	now := contentSeen{at: info.ModTime(), size: info.Size()}
	if v, ok := contentsKnown.Load(path); ok {
		if seen := v.(contentSeen); seen.at.Equal(now.at) && seen.size == now.size {
			return seen.sum, nil
		}
	}
	h := sha256.New()
	if err := read(h); errors.Is(err, zip.ErrFormat) {
		return "", nil // no zip inside: by its time
	} else if err != nil {
		return "", err
	}
	now.sum = hex.EncodeToString(h.Sum(nil))
	contentsKnown.Store(path, now)
	return now.sum, nil
}

// fingerprint goes by what content says of a file, and by its time where that is "".
func fingerprint(code string, content func(path string, info fs.FileInfo) (string, error)) string {
	dir, err := problemDir(code)
	if err != nil || config.C.App.ProblemDataRoot == "" {
		return ""
	}
	h := sha256.New()
	err = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if errors.Is(err, os.ErrNotExist) || filepath.Ext(path) == ".pdf" {
			return nil // replaced just now, or a statement
		}
		if err != nil {
			return err
		}
		sum, err := content(path, info)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if sum == "" {
			sum = strconv.FormatInt(info.ModTime().UnixNano(), 10)
		}
		size := info.Size()
		if filepath.Ext(path) == ".zip" && len(sum) == 64 {
			size = 0 // times inside a zip can change how it packs
		}
		fmt.Fprintf(h, "%q %d %s\n", path[len(dir):], size, sum)
		return err
	})
	if err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// SyncErrorFile, in a problem's folder under data/problems, holds why the judges could
// not be given its tests. It is there only while they are out of step.
const SyncErrorFile = ".sync-error"

func syncErrorPath(code string) (string, error) {
	if code == "" || strings.HasPrefix(code, ".") || filepath.Base(code) != code {
		return "", fmt.Errorf("bad problem code %q", code)
	}
	return filepath.Join("data", "problems", code, SyncErrorFile), nil
}

// SyncError is why the judges do not have the tests of problem code, or "".
func SyncError(code string) string {
	path, err := syncErrorPath(code)
	if err != nil {
		return ""
	}
	reason, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err.Error()
	}
	return string(reason)
}

// SetSyncError records the reason, or with "" that the judges are in step.
func SetSyncError(code, reason string) error {
	path, err := syncErrorPath(code)
	if err != nil {
		return err
	}
	if reason == "" {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return writeFileAtomic(path, []byte(reason))
}
