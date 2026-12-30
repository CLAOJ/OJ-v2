// Package utils provides utility functions for the CLAOJ backend.
package utils

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// TestCaseFile represents a single test case file pair.
type TestCaseFile struct {
	Order      int    `json:"order"`
	InputName  string `json:"input_name"`
	OutputName string `json:"output_name"`
	InputData  []byte `json:"-"`
	OutputData []byte `json:"-"`
}

// ProblemDataArchive represents extracted problem data from a ZIP file.
type ProblemDataArchive struct {
	TestCases    []TestCaseFile
	InitYML      []byte
	Checker      []byte
	Grader       []byte
	Header       []byte
	Generator    []byte
	GeneratorYML []byte
	Feedback     string
	OtherFiles   map[string][]byte
}

// Expansion budget for one problem-data archive, enforced from both the
// declared sizes and a capped read (headers can lie). The whole archive is held
// in memory by the shared API process.
// ponytail: fixed constants; make them config if real test sets outgrow them.
var (
	maxZipUncompressed int64 = 512 << 20
	MaxZipEntries            = 5000
)

type zipFile struct {
	path string
	data []byte
}

// ZipPath is the name of an entry with forward slashes, since some Windows tools
// store backslashes, and whether it is a file of the sender: not a folder, nor
// macOS metadata (__MACOSX/._1.in).
func ZipPath(f *zip.File) (string, bool) {
	name := strings.ReplaceAll(f.Name, "\\", "/")
	return name, !f.FileInfo().IsDir() && !strings.HasPrefix(path.Base(name), "._")
}

// readZipFiles reads the wanted files into memory, within the expansion budget.
func readZipFiles(reader *zip.Reader, want func(name string) bool) ([]zipFile, error) {
	if len(reader.File) > MaxZipEntries {
		return nil, fmt.Errorf("zip has %d entries, limit is %d", len(reader.File), MaxZipEntries)
	}
	var files []zipFile
	remaining := maxZipUncompressed
	for _, f := range reader.File {
		name, ok := ZipPath(f)
		if !ok || !want(name) {
			continue
		}
		if f.UncompressedSize64 > uint64(remaining) {
			return nil, fmt.Errorf("zip expands beyond the %d byte limit", maxZipUncompressed)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("cannot read %s in the zip: %w", f.Name, err)
		}

		// Read at most remaining+1 bytes so an understated header is caught too.
		data, err := io.ReadAll(io.LimitReader(rc, remaining+1))
		rc.Close()
		if err != nil {
			return nil, fmt.Errorf("cannot read %s in the zip: %w", f.Name, err)
		}
		if remaining -= int64(len(data)); remaining < 0 {
			return nil, fmt.Errorf("zip expands beyond the %d byte limit", maxZipUncompressed)
		}
		files = append(files, zipFile{path: name, data: data})
	}
	return files, nil
}

// ReadTests reads the test cases in one folder of a zip, or in all of it for "".
func ReadTests(reader *zip.Reader, folder string) ([]TestCaseFile, error) {
	files, err := readZipFiles(reader, func(name string) bool {
		return strings.HasPrefix(name, folder) && (IsTestInput(name) || IsTestOutput(name))
	})
	if err != nil {
		return nil, err
	}
	byName := make(map[string][]byte, len(files))
	for _, f := range files {
		byName[f.path] = f.data
	}
	return PairTestCases(byName)
}

// ExtractZIP extracts test cases and problem data from a ZIP file.
// It supports standard DMOJ format and common variants. An archive without
// complete input/answer pairs is an error: callers replace the current tests.
func ExtractZIP(zipData []byte) (*ProblemDataArchive, error) {
	reader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, fmt.Errorf("failed to open zip: %w", err)
	}

	result := &ProblemDataArchive{
		OtherFiles: make(map[string][]byte),
	}

	// First pass: collect all files
	files, err := readZipFiles(reader, func(string) bool { return true })
	if err != nil {
		return nil, err
	}

	// Second pass: categorize files
	for _, f := range files {
		base := strings.ToLower(filepath.Base(f.path))

		// Special files
		switch {
		case base == "problem.xml":
			return nil, errors.New("this looks like a Codeforces Polygon package: use Import from Polygon to make a new problem from it, or upload a zip with only the tests, named like 01.in and 01.out")
		case base == "init.yml":
			result.InitYML = f.data
		case base == "checker.cpp" || base == "checker.cc":
			result.Checker = f.data
		case base == "grader.cpp" || base == "grader.cc":
			result.Grader = f.data
		case base == "header.h" || base == "grader.h":
			result.Header = f.data
		case base == "generator.cpp" || base == "generator.cc":
			result.Generator = f.data
		case base == "generator.yml" || base == "gen.yml":
			result.GeneratorYML = f.data
		case base == "feedback.txt":
			result.Feedback = string(f.data)
		}

		// Test case files - look for .in and .out pairs
		if IsTestInput(base) || IsTestOutput(base) {
			// Store in OtherFiles for later pairing
			result.OtherFiles[f.path] = f.data
		}
	}

	// Third pass: pair test cases
	result.TestCases, err = PairTestCases(result.OtherFiles)
	if err != nil {
		return nil, err
	}

	return result, nil
}

// IsTestInput reports whether name is a test input file (.in, or Themis-style .inp).
func IsTestInput(name string) bool {
	name = strings.ToLower(name)
	return strings.HasSuffix(name, ".in") || strings.HasSuffix(name, ".inp")
}

// IsTestOutput reports whether name is a test answer file.
func IsTestOutput(name string) bool {
	name = strings.ToLower(name)
	return strings.HasSuffix(name, ".out") || strings.HasSuffix(name, ".ans") || strings.HasSuffix(name, ".expect")
}

var (
	digitsRe = regexp.MustCompile(`\d+`)
	// ioWordRe finds the word that tells an input's name from its answer's.
	ioWordRe = regexp.MustCompile(`(^|[^a-z])(input|inp|in|output|out|answer|ans)([^a-z]|$)`)
)

// numbersIn returns the numbers in s without leading zeros: "s1/in02" is "1 2".
func numbersIn(s string) string {
	nums := digitsRe.FindAllString(s, -1)
	for i, n := range nums {
		nums[i] = strings.TrimLeft(n, "0")
	}
	return strings.Join(nums, " ")
}

// pairKeys are the ways an answer can be named after its input, most exact
// first. Each takes the lower-case path without its extension.
var pairKeys = []func(stem string) string{
	func(stem string) string { return stem }, // a/1.in, a/1.out
	path.Base,                                // input/x.in, output/x.out
	func(stem string) string { // sample_1_input.in, sample_1_output.out
		return path.Dir(stem) + "|" + ioWordRe.ReplaceAllString(path.Base(stem), "$1$3")
	},
	func(stem string) string { // s1/input01.in, s1/output1.out
		return path.Dir(stem) + "|" + numbersIn(path.Base(stem))
	},
	func(stem string) string { return numbersIn(path.Base(stem)) }, // in/input1.in, out/output1.out
}

// PairTestCases matches each input file with its own answer file. One naming
// scheme must match every file one to one; anything else is an error, because
// guessing would judge against the wrong answers.
func PairTestCases(files map[string][]byte) ([]TestCaseFile, error) {
	var names []string
	for name := range files {
		if IsTestInput(name) || IsTestOutput(name) {
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return nil, errors.New("no test files found: tests need names like 1.in and 1.out (.inp and .ans also work)")
	}

	// Test order: the first number in the file name, then the path with its
	// numbers compared as numbers.
	order := func(name string) string {
		pad := func(s string) string {
			return digitsRe.ReplaceAllStringFunc(s, func(n string) string { return fmt.Sprintf("%020s", n) })
		}
		return pad(digitsRe.FindString(path.Base(name))) + "|" + pad(strings.ToLower(name)) + "|" + name
	}
	orders := make(map[string]string, len(names))
	for _, name := range names {
		orders[name] = order(name)
	}
	sort.Slice(names, func(i, j int) bool { return orders[names[i]] < orders[names[j]] })

	var unmatched []string
	for _, key := range pairKeys {
		inputs, outputs := map[string][]string{}, map[string][]string{}
		keyOf := func(name string) string {
			return key(strings.ToLower(strings.TrimSuffix(name, path.Ext(name))))
		}
		for _, name := range names {
			side := outputs
			if IsTestInput(name) {
				side = inputs
			}
			side[keyOf(name)] = append(side[keyOf(name)], name)
		}

		var cases []TestCaseFile
		var left []string
		for _, name := range names {
			k := keyOf(name)
			if len(inputs[k]) != 1 || len(outputs[k]) != 1 {
				left = append(left, name)
				continue
			}
			if IsTestInput(name) {
				out := outputs[k][0]
				cases = append(cases, TestCaseFile{
					Order: len(cases), InputName: path.Base(name), OutputName: path.Base(out),
					InputData: files[name], OutputData: files[out],
				})
			}
		}
		if len(left) == 0 {
			return cases, nil
		}
		if unmatched == nil || len(left) < len(unmatched) {
			unmatched = left
		}
	}

	more := ""
	if n := len(unmatched) - 5; n > 0 {
		unmatched, more = unmatched[:5], fmt.Sprintf(" and %d more", n)
	}
	return nil, fmt.Errorf("every input needs exactly one answer file with the same name, like 1.in and 1.out; no clear match for: %s%s",
		strings.Join(unmatched, ", "), more)
}

// GenerateInitYML generates an init.yml file for the judge.
func GenerateInitYML(checker string, checkerArgs string, grader string, graderArgs string) []byte {
	var buf bytes.Buffer

	buf.WriteString("# Auto-generated init.yml\n")
	buf.WriteString("unicode: false\n")
	buf.WriteString("markdown: problem.md\n")
	buf.WriteString("\n")

	if grader != "" && grader != "standard" {
		buf.WriteString(fmt.Sprintf("grader: %s\n", grader))
		if graderArgs != "" {
			buf.WriteString(fmt.Sprintf("grader_args: %s\n", graderArgs))
		}
	} else {
		buf.WriteString("grader: standard\n")
	}

	if checker != "" && checker != "standard" {
		buf.WriteString(fmt.Sprintf("checker: %s\n", checker))
		if checkerArgs != "" {
			buf.WriteString(fmt.Sprintf("checker_args: %s\n", checkerArgs))
		}
	} else {
		buf.WriteString("checker: standard\n")
	}

	buf.WriteString("\n")
	buf.WriteString("pretest_syntax: true\n")
	buf.WriteString("pretest_only: false\n")

	return buf.Bytes()
}

// SanitizeFilename removes dangerous path components from a filename.
func SanitizeFilename(filename string) string {
	// Remove path separators
	filename = strings.ReplaceAll(filename, "/", "_")
	filename = strings.ReplaceAll(filename, "\\", "_")
	// Remove parent directory references
	filename = strings.ReplaceAll(filename, "..", "_")
	// Remove leading dots
	filename = strings.TrimPrefix(filename, ".")
	return filename
}

// ValidateZIPFile checks if a file in the ZIP is safe to extract.
func ValidateZIPFile(filename string) error {
	// Check for path traversal
	if strings.Contains(filename, "..") {
		return fmt.Errorf("path traversal detected: %s", filename)
	}

	// Check for absolute paths
	if filepath.IsAbs(filename) {
		return fmt.Errorf("absolute path not allowed: %s", filename)
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(filename))
	allowedExts := map[string]bool{
		".in": true, ".out": true, ".ans": true, ".expect": true,
		".yml": true, ".yaml": true,
		".cpp": true, ".cc": true, ".h": true, ".hpp": true,
		".txt": true, ".md": true,
		".py": true, ".java": true,
	}

	if !allowedExts[ext] && ext != "" {
		// Allow files without extension or with unknown extension for test data
		// but warn about it
	}

	return nil
}
