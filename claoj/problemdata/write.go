package problemdata

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/CLAOJ/claoj/config"
	"gopkg.in/yaml.v3"
)

// Case is one test case as the judge's init.yml lists it.
type Case struct {
	In, Out string
	Points  int
	Pretest bool
}

// Bytes returns the whole named file.
func (a *Archive) Bytes(name string) ([]byte, error) {
	f := a.Files[name]
	if f == nil {
		return nil, os.ErrNotExist
	}
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// Write publishes cases to the judges the way v1's ProblemDataCompiler does:
// a fresh <code>_v2.zip holding every listed file (fetched with read), then
// init.yml pointing at it. Keys of the existing init.yml other than archive
// and the case lists (checker, grader, ...) are kept. Both files are replaced
// by rename, so a judge mid-read keeps the old ones. Returns the archive name.
func Write(code string, cases []Case, read func(name string) ([]byte, error)) (string, error) {
	root := config.C.App.ProblemDataRoot
	if root == "" || code == "" || filepath.Base(code) != code {
		return "", errors.New("problem data root not configured")
	}
	dir := filepath.Join(root, code)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	archive := code + "_v2.zip"
	tmp, err := os.CreateTemp(dir, ".v2zip-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name()) // no-op once renamed
	zw := zip.NewWriter(tmp)
	added := map[string]bool{}
	for _, c := range cases {
		for _, name := range []string{c.In, c.Out} {
			if added[name] {
				continue
			}
			data, err := read(name)
			if err != nil {
				tmp.Close()
				return "", fmt.Errorf("test file %s: %w", name, err)
			}
			w, err := zw.Create(name)
			if err == nil {
				_, err = w.Write(data)
			}
			if err != nil {
				tmp.Close()
				return "", err
			}
			added[name] = true
		}
	}
	if err := zw.Close(); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Chmod(tmp.Name(), 0644); err != nil {
		return "", err
	}

	init := map[string]any{}
	if raw, err := os.ReadFile(filepath.Join(dir, "init.yml")); err == nil {
		if err := yaml.Unmarshal(raw, &init); err != nil {
			return "", fmt.Errorf("existing init.yml: %w", err)
		}
	}
	list := func(pretest bool) []map[string]any {
		var out []map[string]any
		for _, c := range cases {
			if c.Pretest == pretest {
				out = append(out, map[string]any{"in": c.In, "out": c.Out, "points": c.Points})
			}
		}
		return out
	}
	init["archive"] = archive
	init["test_cases"] = list(false)
	if pre := list(true); len(pre) > 0 {
		init["pretest_test_cases"] = pre
	} else {
		delete(init, "pretest_test_cases")
	}
	raw, err := yaml.Marshal(init)
	if err != nil {
		return "", err
	}

	if err := os.Rename(tmp.Name(), filepath.Join(dir, archive)); err != nil {
		return "", err
	}
	if err := writeFileAtomic(filepath.Join(dir, "init.yml"), raw); err != nil {
		return "", err
	}
	return archive, nil
}

func writeFileAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".init-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
