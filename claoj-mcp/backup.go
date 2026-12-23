package main

// Backup: a copy of a problem's current tests, saved as a test folder inside
// CLAOJ_DIR, in the format upload_tests reads. Restoring is then another
// upload_tests. Files are named by position, because the names in the archive may
// hold folders, clash on Windows or be reserved there.

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	// backupFolder is where backups live, inside CLAOJ_DIR.
	backupFolder = "claoj-backups"
	// unfinishedMarker is written into a backup folder just before its replace
	// deletes the old rows, so a backup left behind by a run that did not finish
	// says so.
	unfinishedMarker = "UNFINISHED.txt"
	// problemMarker names the problem inside a finished backup folder, so a
	// backup can be matched to exactly one problem code.
	problemMarker = "problem.txt"
	// maxBackupUnpacked caps how much one archive may unpack into a backup. It
	// is the server's own 128 chunks of 8 MiB.
	maxBackupUnpacked = int64(128) << 23
	// backupNameAttempts is how many names of one timestamp are tried, so a
	// folder already there gets a suffix instead of being overwritten.
	backupNameAttempts = 1000
)

// backup writes the problem's current tests to a new folder and loads it back,
// so a failed replace can be undone with it. It returns the folder as a path
// inside CLAOJ_DIR.
func (app *App) backup(ctx context.Context, p ProblemInfo) (folder string, err error) {
	root, err := app.backupRoot()
	if err != nil {
		return "", err
	}
	// Everything is written to a temporary folder and renamed only when it is
	// complete, so a folder in claoj-backups is always a finished backup.
	temp, err := os.MkdirTemp(root, ".backup-")
	if err != nil {
		return "", err
	}

	defer func() {
		if folder == "" {
			os.RemoveAll(temp)
		}
	}()

	archive := filepath.Join(temp, "archive.zip")
	if _, err := app.Client.Download(ctx, problemPath(p.Code)+"/data/download", archive); err != nil {
		return "", fmt.Errorf("the test archive of %s could not be downloaded: %w", p.Code, err)
	}
	defer os.Remove(archive) // covers the failure paths; the rename needs it gone first

	groups, err := groupRows(p.Rows)
	if err != nil {
		return "", fmt.Errorf("the tests of %s: %w", p.Code, err)
	}
	wanted := wantedNames(groups)
	entries, err := archiveEntries(archive, wanted)
	if err != nil {
		return "", err
	}
	if err := writeBackup(temp, p.Code, groups, entries); err != nil {
		return "", err
	}

	// A backup that does not load is not a backup: LoadPackage refuses blank
	// inputs, so a test with a blank input blocks the replace here, before
	// anything on the site changes.
	if _, err := LoadPackage(app.Files, relPath(app.Files.root, temp)); err != nil {
		return "", fmt.Errorf("the backup of %s is not usable: %w", p.Code, rowHint(err, groups))
	}

	// The archive is a temporary file inside the backup folder: it is removed
	// before the folder is renamed, because a removed path no longer names the
	// file once the folder has a new one. Failing to remove it fails the backup.
	if err := os.Remove(archive); err != nil {
		return "", fmt.Errorf("the backup of %s could not be finished: the archive at %s stayed behind: %w", p.Code, filepath.Base(archive), err)
	}

	final, err := backupName(root, p.Code)
	if err != nil {
		return "", err
	}
	if err := os.Rename(temp, final); err != nil {
		return "", fmt.Errorf("the backup of %s could not be finished: %w", p.Code, err)
	}
	return relPath(app.Files.root, final), nil
}

// backupRoot resolves and makes the backup folder inside CLAOJ_DIR.
func (app *App) backupRoot() (string, error) {
	root, err := app.Files.Resolve(backupFolder)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return "", err
	}
	return root, nil
}

// relPath is a path inside the sandbox written as a path relative to it, which is
// what a tool argument takes.
func relPath(root, path string) string {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(relative)
}

// wantedNames collects the archive names the rows need.
func wantedNames(groups grouping) map[string]bool {
	wanted := map[string]bool{}
	for _, cases := range groups.Sources {
		for _, src := range cases {
			if src.Input != "" {
				wanted[src.Input] = true
			}
			if src.Output != "" {
				wanted[src.Output] = true
			}
		}
	}
	return wanted
}

// archiveEntries reads the archive's entries that the rows name, capped to
// maxBackupUnpacked in total. Both the size in the zip header and the bytes
// actually read are limited, so a wrong header cannot spend more memory.
func archiveEntries(path string, wanted map[string]bool) (map[string][]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	reader, err := zip.NewReader(file, info.Size())
	if err != nil {
		return nil, fmt.Errorf("the test archive is not readable: %w", err)
	}

	entries := map[string][]byte{}
	unpacked := int64(0)
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() || !wanted[entry.Name] {
			continue
		}
		if entry.UncompressedSize64 > uint64(maxBackupUnpacked-unpacked) {
			return nil, fmt.Errorf("the test archive unpacks to more than %s, so the backup is too large", humanBytes(maxBackupUnpacked))
		}
		content, err := readEntry(entry, maxBackupUnpacked-unpacked)
		if err != nil {
			return nil, err
		}
		unpacked += int64(len(content))
		entries[entry.Name] = content
	}
	return entries, nil
}

// readEntry reads one archive entry, stopping one byte past the budget so a
// larger entry is reported instead of accepted.
func readEntry(entry *zip.File, remaining int64) ([]byte, error) {
	opened, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer opened.Close()
	content, err := io.ReadAll(io.LimitReader(opened, remaining+1))
	if err != nil {
		return nil, err
	}
	if int64(len(content)) > remaining {
		return nil, fmt.Errorf("the test archive unpacks to more than %s, so the backup is too large", humanBytes(maxBackupUnpacked))
	}
	return content, nil
}

// writeBackup writes the backup folder: one file per case, named by position, the
// manifest that describes them and the marker that names the problem. The
// manifest uses the position names, because the archive's names may hold folders
// or be reserved on Windows.
//
// A missing file from the archive is remembered rather than returned at once, so
// every row is still checked: a later row's own failure may be one the caller may
// not go through, and the two together must not read as only missing files. Any
// other error is returned as soon as it is found.
func writeBackup(dir, code string, groups grouping, entries map[string][]byte) error {
	manifest := Manifest{Subtasks: make([]Subtask, 0, len(groups.Sources))}
	var missing *missingFromArchive
	noteMissing := func(row int, name string) {
		if missing == nil {
			missing = &missingFromArchive{row: row, name: name}
		}
	}
	for i, cases := range groups.Sources {
		number := i + 1
		subtask := Subtask{Points: groups.Manifest.Subtasks[i].Points, Pretest: groups.Manifest.Subtasks[i].Pretest}
		for j, src := range cases {
			caseNumber := j + 1
			if src.Input == "" {
				return fmt.Errorf("row %d has no input file, so the archive cannot be matched to it", src.Row)
			}
			input, haveInput := entries[src.Input]
			if !haveInput {
				noteMissing(src.Row, src.Input)
			}
			output := []byte{}
			if src.Output != "" {
				found, haveOutput := entries[src.Output]
				if !haveOutput {
					noteMissing(src.Row, src.Output)
				} else {
					output = found
				}
			}
			if missing != nil {
				continue // some file of this case is not in the archive, so nothing is written for it
			}
			for name, content := range map[string][]byte{
				positionalName(number, caseNumber, "in"):  input,
				positionalName(number, caseNumber, "out"): output,
			} {
				if err := os.WriteFile(filepath.Join(dir, name), content, 0o600); err != nil {
					return err
				}
			}
			subtask.Cases = append(subtask.Cases, Case{
				In:  positionalName(number, caseNumber, "in"),
				Out: positionalName(number, caseNumber, "out"),
			})
		}
		manifest.Subtasks = append(manifest.Subtasks, subtask)
	}
	if missing != nil {
		return *missing
	}

	written, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "tests.json"), written, 0o600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, problemMarker), []byte(code+"\n"), 0o600)
}

// positionalName is the name a backup gives one case's file, by its position.
func positionalName(subtask, caseNumber int, ext string) string {
	return fmt.Sprintf("s%d-%02d.%s", subtask, caseNumber, ext)
}

// rowHint names the test a failed backup was about, when loading the folder
// failed on one of its files and the message names that file. The error itself is
// wrapped, so a caller can still tell what kind of failure it was.
func rowHint(err error, groups grouping) error {
	for i, cases := range groups.Sources {
		for j, src := range cases {
			name := positionalName(i+1, j+1, "in")
			if strings.Contains(err.Error(), name) {
				return fmt.Errorf("%w (row %d, %q in the archive)", err, src.Row, src.Input)
			}
		}
	}
	return err
}

// missingFromArchive is one row's file that CLAOJ's test archive does not hold. It
// is the failure a half-finished state really produces: the tests on the site were
// changed and the archive behind them no longer holds their files.
type missingFromArchive struct {
	row  int
	name string
}

func (e missingFromArchive) Error() string {
	return fmt.Sprintf("row %d: %q is not in the test archive", e.row, e.name)
}

func (e missingFromArchive) Unwrap() error { return os.ErrNotExist }

// isMissingFromArchive reports a failure that is only a row's file missing from the
// archive, however far it was wrapped on the way.
func isMissingFromArchive(err error) bool {
	var missing missingFromArchive
	return errors.As(err, &missing)
}

// backupName is the folder a backup gets: the problem code and the time, with a
// suffix when that name is already taken. An existing backup is never written
// over.
func backupName(root, code string) (string, error) {
	base := fmt.Sprintf("%s-%s", code, time.Now().Format("20060102-150405"))
	for attempt := 1; attempt <= backupNameAttempts; attempt++ {
		name := base
		if attempt > 1 {
			name = fmt.Sprintf("%s-%d", base, attempt)
		}
		candidate := filepath.Join(root, name)
		if _, err := os.Lstat(candidate); os.IsNotExist(err) {
			return candidate, nil
		} else if err != nil {
			return "", err
		}
	}
	return "", fmt.Errorf("%d folders are already named %s; remove one and try again", backupNameAttempts, base)
}

// backupRef is one backup folder of a problem: the path a tool argument takes,
// and the resolved folder behind it.
type backupRef struct {
	path string // inside CLAOJ_DIR
	dir  string
}

// markedBackups lists the backup folders of exactly one code that carry the
// unfinished marker, oldest first. The oldest one holds the tests the problem had
// before the replace that did not finished, so it is the one every report names.
func markedBackups(files *Sandbox, code string) ([]backupRef, error) {
	folders, err := finishedBackups(files, code)
	if err != nil {
		return nil, err
	}
	var marked []backupRef
	for _, folder := range folders {
		if _, err := os.Lstat(filepath.Join(folder.dir, unfinishedMarker)); err == nil {
			marked = append(marked, folder)
		}
	}
	return marked, nil
}

// finishedBackups lists every finished backup folder of exactly one code, oldest
// first: a folder with a tests.json and the code in problem.txt. The name holds
// the timestamp, so the oldest is the first in sorted order.
func finishedBackups(files *Sandbox, code string) ([]backupRef, error) {
	root, err := files.Resolve(backupFolder)
	if err != nil {
		return nil, nil // no backups folder yet, so none of them
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, nil
	}
	var folders []backupRef
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		folder := filepath.Join(root, entry.Name())
		if _, err := os.Stat(filepath.Join(folder, "tests.json")); err != nil {
			continue // not a finished backup
		}
		marker, err := os.ReadFile(filepath.Join(folder, problemMarker))
		if err != nil || strings.TrimSpace(string(marker)) != code {
			continue
		}
		folders = append(folders, backupRef{path: filepath.ToSlash(filepath.Join(backupFolder, entry.Name())), dir: folder})
	}
	sort.Slice(folders, func(i, j int) bool { return folders[i].path < folders[j].path })
	return folders, nil
}

// markUnfinished writes the unfinished marker into one backup folder, so the
// folder says that the replace which made it did not finish.
func markUnfinished(files *Sandbox, path string) error {
	dir, err := files.Resolve(path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, unfinishedMarker), []byte(unfinishedText), 0o600); err != nil {
		return fmt.Errorf("the unfinished marker of %s could not be written: %w", path, err)
	}
	return nil
}

// unfinishedText is the one sentence the marker holds.
const unfinishedText = "An earlier upload_tests of this problem did not finish: the tests on CLAOJ may be half-updated, " +
	"and the tests in this folder are the ones CLAOJ had before that upload.\n"

// unmark removes the marker of one backup folder, when the delete was certainly
// refused and so nothing is half-finished.
func unmark(files *Sandbox, path string) {
	if dir, err := files.Resolve(path); err == nil {
		os.Remove(filepath.Join(dir, unfinishedMarker))
	}
}

// clearMarkers removes the unfinished marker of every backup folder of one
// problem. It is called only after a replace finished and its final check passed,
// so no marked folder is left behind by a run that did finish.
func clearMarkers(files *Sandbox, code string) error {
	folders, err := finishedBackups(files, code)
	if err != nil {
		return err
	}
	var failed []string
	for _, folder := range folders {
		if err := os.Remove(filepath.Join(folder.dir, unfinishedMarker)); err != nil && !errors.Is(err, os.ErrNotExist) {
			failed = append(failed, folder.path)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("the unfinished marker stayed in %s; remove it once you have checked the tests", strings.Join(failed, ", "))
	}
	return nil
}

// newestBackup finds the newest finished backup of exactly one problem code, and
// returns its path inside CLAOJ_DIR. A backup of another code, however similar
// its name looks, is not one of them.
func newestBackup(files *Sandbox, code string) (string, bool) {
	root, err := files.Resolve(backupFolder)
	if err != nil {
		return "", false
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", false
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		// A name starting with a dot is a temporary folder of a run that did not
		// finish, so it is not a backup even when it holds a tests.json.
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	// The name holds the timestamp, so the newest is the last in sorted order.
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	for _, name := range names {
		folder := filepath.Join(root, name)
		if _, err := os.Stat(filepath.Join(folder, "tests.json")); err != nil {
			continue // not a finished backup
		}
		marker, err := os.ReadFile(filepath.Join(folder, problemMarker))
		if err != nil || strings.TrimSpace(string(marker)) != code {
			continue
		}
		return filepath.ToSlash(filepath.Join(backupFolder, name)), true
	}
	return "", false
}
