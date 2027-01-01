package problemdata

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
	raw, err := os.ReadFile(filepath.Join(dir, "init.yml"))
	if err != nil {
		return !errors.Is(err, os.ErrNotExist)
	}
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
