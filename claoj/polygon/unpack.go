package polygon

// unpack.go unpacks a problem package. The zip is written by other people, so
// every entry is checked before one byte is written and every path stays inside
// the folder it is unpacked into.

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// maxEntryName (bytes) and maxEntryDepth (folders) limit one path in the zip.
	maxEntryName  = 1024
	maxEntryDepth = 32
)

var errPathTooLong = errors.New("the path is too long or too deep")

// The limits of one package, variables so a test can shrink them.
var (
	maxPackageEntries = 20000 // files and folders
	// 20,000 entries with the longest names need about 21 MiB.
	maxDirectoryBytes = int64(32) << 20
	maxPackageBytes   = int64(512) << 20
)

var errDirectoryTooBig = errors.New("the list of files in the zip is too big")

// directoryReader stops archive/zip while it reads the list of entries, which it
// holds in memory whole. It counts the bytes really read, because the size and the
// count a zip declares can be a lie.
type directoryReader struct {
	io.ReaderAt
	left int64
}

func (r *directoryReader) ReadAt(p []byte, off int64) (int, error) {
	n, err := r.ReaderAt.ReadAt(p, off)
	if r.left -= int64(n); r.left < 0 {
		return 0, errDirectoryTooBig
	}
	return n, err
}

// ZipReader opens a zip written by other people. Its list of entries, which
// archive/zip holds in memory, has a limit; the names are not checked.
func ZipReader(file *os.File) (*zip.Reader, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	list := &directoryReader{ReaderAt: file, left: maxDirectoryBytes}
	reader, err := zip.NewReader(list, info.Size())
	var fileErr *fs.PathError
	if errors.As(err, &fileErr) {
		return nil, err // the file cannot be read, which says nothing about the package
	}
	if err != nil {
		return nil, badPackage(err.Error())
	}
	list.left = math.MaxInt64 // from here on only what the entries hold is read
	return reader, nil
}

// Unpack unpacks a package into dest, which must not exist yet. A failure leaves
// nothing behind, and so does a context that ends between two entries.
func Unpack(ctx context.Context, zipPath, dest string) error {
	file, err := os.Open(zipPath)
	if err != nil {
		return err
	}
	defer file.Close()
	reader, err := ZipReader(file)
	if err != nil {
		return err
	}
	names, err := checkEntries(reader.File)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dest, 0o755); err != nil {
		return err
	}
	left := maxPackageBytes
	for i, entry := range reader.File {
		if err := ctx.Err(); err != nil {
			os.RemoveAll(dest)
			return err
		}
		if err := unpackEntry(entry, filepath.Join(dest, filepath.FromSlash(names[i])), &left); err != nil {
			os.RemoveAll(dest)
			return fmt.Errorf("the package entry %s: %w", shownName(entry.Name), err)
		}
	}
	return nil
}

// checkEntries checks every entry before anything is written, and returns the
// clean name of each one.
func checkEntries(entries []*zip.File) ([]string, error) {
	if len(entries) > maxPackageEntries {
		return nil, tooManyEntries(len(entries))
	}
	type seenPath struct {
		name string
		file bool
	}
	seen := map[string]seenPath{}
	names := make([]string, len(entries))
	var total uint64
	for i, entry := range entries {
		name, err := entryName(entry.Name)
		if err != nil {
			return nil, badPackage(fmt.Sprintf("the entry %s: %s", shownName(entry.Name), err))
		}
		isDir := entry.Mode().IsDir()
		if !isDir && !entry.Mode().IsRegular() {
			return nil, badPackage(fmt.Sprintf("the entry %s is a link or another special file", shownName(entry.Name)))
		}
		// Every folder above the entry is a path of its own. Windows and macOS
		// ignore case, so two spellings of one path are one file there.
		for at, file := name, !isDir; at != "."; at, file = path.Dir(at), false {
			key := strings.ToLower(at)
			if old, ok := seen[key]; ok && (old.file || file || old.name != at) {
				return nil, badPackage(fmt.Sprintf("the package holds both %s and %s, which are the same file on some systems",
					shownName(old.name), shownName(at)))
			}
			seen[key] = seenPath{name: at, file: file}
			if len(seen) > maxPackageEntries {
				return nil, tooManyEntries(len(seen))
			}
		}
		names[i] = name
		total += entry.UncompressedSize64
		if entry.UncompressedSize64 > uint64(maxPackageBytes) || total > uint64(maxPackageBytes) {
			return nil, tooBig()
		}
	}
	return names, nil
}

func tooManyEntries(count int) *Refusal {
	return refusal(codeTooBig,
		fmt.Sprintf("The package holds %d entries, files and folders, more than the %d allowed.", count, maxPackageEntries),
		map[string]string{"entries": strconv.Itoa(count), "max": strconv.Itoa(maxPackageEntries)})
}

func tooBig() *Refusal {
	return refusal(codeTooBig, fmt.Sprintf("The package unpacks to more than the %d bytes allowed.", maxPackageBytes),
		map[string]string{"max": strconv.FormatInt(maxPackageBytes, 10)})
}

var deviceNameRe = regexp.MustCompile(`(?i)^(con|prn|aux|nul|conin\$|conout\$|(com|lpt)[0-9¹²³])\s*(\.|$)`)

// entryName is the name of one zip entry with forward slashes, refused when it
// could be written outside the folder on any system.
func entryName(raw string) (string, error) {
	name := strings.TrimSuffix(strings.ReplaceAll(raw, `\`, "/"), "/")
	// Names are shown in the preview the user approves, so none may hold a line
	// break or a character that hides or reorders text.
	if strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) || r == utf8.RuneError }) {
		return "", errors.New("the name holds a character that cannot be printed")
	}
	parts := strings.Split(name, "/")
	if len(name) > maxEntryName || len(parts) > maxEntryDepth {
		return "", errPathTooLong
	}
	for _, part := range parts {
		switch {
		case part == "" || part == "." || part == "..":
			return "", errors.New("the path is absolute or leaves the package")
		case strings.Contains(part, ":"):
			return "", errors.New("the path names a drive or a stream")
		case strings.HasSuffix(part, ".") || strings.HasSuffix(part, " "):
			return "", errors.New("a name ends in a dot or a space, which Windows drops")
		case deviceNameRe.MatchString(part):
			return "", errors.New("the path names a Windows device")
		}
	}
	return name, nil
}

// unpackEntry writes one entry. The bytes really read are counted, because the
// size a zip declares can be a lie.
func unpackEntry(entry *zip.File, target string, left *int64) (err error) {
	if entry.Mode().IsDir() {
		return os.MkdirAll(target, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	in, err := entry.Open()
	if err != nil {
		return badPackage(fmt.Sprintf("the entry %s cannot be read: %s", shownName(entry.Name), err))
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
	}()

	// The bytes are read and written one part at a time, so a damaged entry is
	// refused by the package and a full disk is not. A reader may hand over the
	// last bytes and the end together, so the part is written before the end is
	// looked at.
	buf := make([]byte, 32*1024)
	var written int64
	for {
		part, readErr := io.LimitReader(in, *left+1-written).Read(buf)
		written += int64(part)
		if part > 0 {
			if _, writeErr := out.Write(buf[:part]); writeErr != nil {
				return writeErr
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return badPackage(fmt.Sprintf("the entry %s is damaged: %s", shownName(entry.Name), readErr))
		}
	}
	if *left -= written; *left < 0 {
		return tooBig()
	}
	return nil
}
