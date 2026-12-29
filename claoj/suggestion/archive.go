package suggestion

import (
	"archive/zip"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/CLAOJ/claoj/polygon"
	"github.com/CLAOJ/claoj/utils"
)

const maxGroups = 100

// Group is a folder of an archive whose files are tests of one problem.
type Group struct {
	Name   string `json:"name"`
	Folder string `json:"folder"` // its path with a slash at the end
	Tests  int    `json:"tests"`
}

// Report is what the site recognised in an archive, from the names in it only.
type Report struct {
	Package bool    `json:"package"` // a Polygon package
	Name    string  `json:"name"`    // of the problem in the package
	Tests   int     `json:"tests"`   // pairs of input and answer, 0 when unclear
	Groups  []Group `json:"groups"`  // set when the archive looks like tests of several problems
	Problem string  `json:"problem"` // why Tests is 0
}

// openArchive opens a stored zip; the caller closes the file.
func openArchive(file string) (*os.File, *zip.Reader, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, nil, err
	}
	reader, err := polygon.ZipReader(f)
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, reader, nil
}

// readReport describes the archive in file. Only an unreadable zip is an error.
func readReport(file string) (Report, error) {
	f, reader, err := openArchive(file)
	if err != nil {
		return Report{}, err
	}
	defer f.Close()
	report := Report{Groups: []Group{}}
	names := map[string][]byte{}
	for _, entry := range reader.File {
		name, ok := utils.ZipPath(entry)
		if !ok {
			continue
		}
		if path.Base(name) == "problem.xml" && strings.Count(name, "/") <= 1 {
			report.Package = true
			report.Name = packageName(entry)
			return report, nil
		}
		if utils.IsTestInput(name) || utils.IsTestOutput(name) {
			names[name] = nil
		}
	}
	if len(reader.File) > utils.MaxZipEntries {
		// ReadTests refuses it too. Pairing that many names takes seconds.
		report.Problem = fmt.Sprintf("zip has %d entries, limit is %d", len(reader.File), utils.MaxZipEntries)
		return report, nil
	}
	pairs, err := utils.PairTestCases(names)
	if err != nil {
		report.Problem = err.Error()
	}
	report.Tests = len(pairs)
	report.Groups = groups(names)
	if len(report.Groups) > 0 {
		report.Tests, report.Problem = 0, ""
		for _, g := range report.Groups {
			report.Tests += g.Tests
		}
	}
	return report, nil
}

// packageName reads the name in a problem.xml, preferring Vietnamese and English.
func packageName(entry *zip.File) string {
	f, err := entry.Open()
	if err != nil {
		return ""
	}
	defer f.Close()
	var doc struct {
		Names []struct {
			Language string `xml:"language,attr"`
			Value    string `xml:"value,attr"`
		} `xml:"names>name"`
	}
	if xml.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&doc) != nil || len(doc.Names) == 0 {
		return ""
	}
	for _, language := range []string{"vietnamese", "english"} {
		for _, n := range doc.Names {
			if n.Language == language && n.Value != "" {
				return n.Value
			}
		}
	}
	return doc.Names[0].Value
}

// groups splits test files by the first folder in which they differ. It returns
// nothing unless each folder holds tests of its own, and one of them several: a
// folder for every test, as Themis keeps them, belongs to a single problem.
func groups(names map[string][]byte) []Group {
	var prefix []string
	first := true
	for name := range names {
		dirs := strings.Split(path.Dir(name), "/")
		if first {
			prefix, first = dirs, false
			continue
		}
		n := 0
		for n < len(prefix) && n < len(dirs) && prefix[n] == dirs[n] {
			n++
		}
		prefix = prefix[:n]
	}
	common := ""
	if len(prefix) > 0 && prefix[0] != "." {
		common = strings.Join(prefix, "/") + "/"
	}
	byFolder := map[string]map[string][]byte{}
	for name := range names {
		folder, _, nested := strings.Cut(strings.TrimPrefix(name, common), "/")
		if !nested {
			return []Group{}
		}
		if byFolder[folder] == nil {
			byFolder[folder] = map[string][]byte{}
		}
		byFolder[folder][name] = nil
	}
	if len(byFolder) < 2 || len(byFolder) > maxGroups {
		return []Group{}
	}
	out, several := []Group{}, false
	for folder, files := range byFolder {
		pairs, err := utils.PairTestCases(files)
		if err != nil {
			return []Group{}
		}
		several = several || len(pairs) > 1
		out = append(out, Group{Name: folder, Folder: common + folder + "/", Tests: len(pairs)})
	}
	if !several {
		return []Group{}
	}
	slices.SortFunc(out, func(a, b Group) int { return strings.Compare(a.Folder, b.Folder) })
	return out
}

// Tests reads the tests of one folder of a stored archive, "" for all of it.
func Tests(fileID, folder string) ([]utils.TestCaseFile, error) {
	f, reader, err := openArchive(Path(fileID))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return utils.ReadTests(reader, folder)
}
