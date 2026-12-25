package problemdata

import (
	"archive/tar"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/CLAOJ/claoj/config"
)

// Bundle is the content of a problem's judge directory (init.yml, archive,
// checkers), for judges that don't have the directory mounted.
type Bundle struct {
	ETag  string // changes when a file is added, removed or written
	dir   string
	files []string // slash-separated, relative to dir
}

// OpenBundle lists the judge directory of problem code; os.ErrNotExist if it
// has no init.yml.
func OpenBundle(code string) (*Bundle, error) {
	root := config.C.App.ProblemDataRoot
	if root == "" || code == "" || code == "." || code == ".." || filepath.Base(code) != code {
		return nil, os.ErrNotExist
	}
	b := &Bundle{dir: filepath.Join(root, code)}
	if info, err := os.Stat(b.dir); err == nil && !info.IsDir() {
		return nil, os.ErrNotExist // judge.yml sits next to the problems
	}
	if _, err := os.Stat(filepath.Join(b.dir, "init.yml")); err != nil {
		return nil, err
	}
	h := sha256.New()
	err := filepath.WalkDir(b.dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() { // symlinks are not followed
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(b.dir, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		b.files = append(b.files, rel)
		fmt.Fprintf(h, "%q %d %d\n", rel, info.Size(), info.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		return nil, err
	}
	b.ETag = `"` + hex.EncodeToString(h.Sum(nil)[:16]) + `"`
	return b, nil
}

// Count is the number of files WriteTar writes.
func (b *Bundle) Count() int { return len(b.files) }

// WriteTar streams the files.
func (b *Bundle) WriteTar(w io.Writer) error {
	tw := tar.NewWriter(w)
	for _, name := range b.files {
		if err := b.add(tw, name); err != nil {
			return err
		}
	}
	return tw.Close()
}

func (b *Bundle) add(tw *tar.Writer, name string) error {
	f, err := os.Open(filepath.Join(b.dir, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: info.Size(), ModTime: info.ModTime()}); err != nil {
		return err
	}
	_, err = io.CopyN(tw, f, info.Size())
	return err
}
