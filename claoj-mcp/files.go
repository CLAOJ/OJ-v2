package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Sandbox limits every file read and write to one folder (CLAOJ_DIR). The closed
// folders stay shut even when they are inside it.
type Sandbox struct {
	root   string
	closed []string
}

// NewSandbox resolves dir to a real, absolute folder and roots the sandbox there.
func NewSandbox(dir string, closed ...string) (*Sandbox, error) {
	if isRemotePath(dir) {
		return nil, fmt.Errorf("CLAOJ_DIR %q is a UNC or device path: point it at a local folder", dir)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("CLAOJ_DIR %q: %w", dir, err)
	}
	root, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("CLAOJ_DIR %q is not a readable folder: %w", dir, err)
	}
	return &Sandbox{root: root, closed: closed}, nil
}

// Resolve joins a relative path with the sandbox root, resolves symlinks and
// refuses anything outside the root. Files that do not exist yet are allowed. A
// UNC or device path is refused before the file system is touched, because the
// root is a local folder and a network path would leave it.
func (s *Sandbox) Resolve(path string) (string, error) {
	if isRemotePath(path) {
		return "", fmt.Errorf("%s is a UNC or device path: give a path inside CLAOJ_DIR", path)
	}
	candidate := filepath.Clean(path)
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(s.root, candidate)
	}
	resolved, err := resolveSymlinksDeep(candidate)
	if err != nil {
		return "", err
	}
	if !inside(s.root, resolved) {
		return "", fmt.Errorf("%s is outside CLAOJ_DIR (%s)", path, s.root)
	}
	// A folder that holds a closed one is refused too: a manifest in it could name it.
	for _, folder := range s.closed {
		if closed, err := resolveSymlinksDeep(folder); err != nil || holds(closed, resolved) || holds(resolved, closed) {
			return "", fmt.Errorf("%s is or holds the folder of the saved sign-in, which the tools never open", path)
		}
	}
	return resolved, nil
}

// isRemotePath reports a path whose first two characters are separators: a Windows
// UNC path (\\server\share) or a device path (\\.\C:). A mixed pair counts too,
// because filepath.Clean turns one into a UNC path as well. A separator followed
// by ?? is the extended form (\\?\C:, \\??\UNC\host\share), where the rest is
// taken as written, so it counts as remote too.
func isRemotePath(path string) bool {
	if len(path) < 2 {
		return false
	}
	first, second := path[0], path[1]
	isSeparator := func(c byte) bool { return c == '\\' || c == '/' }
	if !isSeparator(first) {
		return false
	}
	return isSeparator(second) || strings.HasPrefix(path[1:], "??")
}

// inside compares whole path elements, so a sibling folder that shares the
// prefix (work and work2) does not count as being inside work.
func inside(root, resolved string) bool {
	root = filepath.Clean(root)
	resolved = filepath.Clean(resolved)
	return resolved == root || strings.HasPrefix(resolved, root+string(filepath.Separator))
}

// holds reports that path is folder or inside it, however the two are spelled:
// Windows and macOS ignore the case of a name.
func holds(folder, path string) bool {
	if inside(strings.ToLower(folder), strings.ToLower(path)) {
		return true
	}
	target, err := os.Stat(folder)
	if err != nil {
		return false
	}
	for {
		if info, err := os.Stat(path); err == nil && os.SameFile(target, info) {
			return true
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false
		}
		path = parent
	}
}

// resolveSymlinksDeep resolves the deepest existing part of path, so a file
// that does not exist yet still gets checked against the resolved root. An
// element that exists but does not resolve (a dangling symlink) is an error:
// a later write through it would create the file outside the folder.
func resolveSymlinksDeep(path string) (string, error) {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return filepath.Clean(resolved), nil
	}
	var missing []string
	current := filepath.Clean(path)
	for {
		if _, err := os.Lstat(current); err == nil {
			resolved, err := filepath.EvalSymlinks(current)
			if err != nil {
				return "", fmt.Errorf("%s cannot be resolved (a symlink points at a file that does not exist): %w", current, err)
			}
			return filepath.Clean(filepath.Join(append([]string{resolved}, missing...)...)), nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("%s cannot be resolved: %w", path, os.ErrNotExist)
		}
		missing = append([]string{filepath.Base(current)}, missing...)
		current = parent
	}
}
