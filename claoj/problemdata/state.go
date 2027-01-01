package problemdata

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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
// init.yml, the archive, loose tests, a checker. "" when there is no folder to look at.
func Fingerprint(code string) string {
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
		fmt.Fprintf(h, "%q %d ", path[len(dir):], info.Size())
		if d.Name() != "init.yml" {
			fmt.Fprintln(h, info.ModTime().UnixNano())
			return nil
		}
		raw, err := os.ReadFile(path)
		fmt.Fprintf(h, "%x\n", sha256.Sum256(raw))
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
