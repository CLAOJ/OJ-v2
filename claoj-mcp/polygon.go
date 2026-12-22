package main

// polygon.go reads a problem package downloaded from Codeforces Polygon. The zip
// is written by other people, so every entry is checked before one byte is
// written and every path stays inside the package. A silently wrong test set is
// the worst outcome: doubt is an error or a note, never a guess. See
// '## import_polygon' in docs/superpowers/specs/2026-12-22-claoj-mcp-generate-polygon-design.md.

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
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
	policyCompleteGroup = "complete-group"
	policyEachTest      = "each-test"
	// noPointsTotal is what a problem without any points is worth.
	noPointsTotal = 100
	// maxEntryName (bytes) and maxEntryDepth (folders) limit one path in the zip.
	maxEntryName  = 1024
	maxEntryDepth = 32
	// needFullPackage ends every error about a file the package leaves out.
	needFullPackage = "download the full package from Polygon, which holds every test file"
)

// The limits of one package, variables so a test can shrink them.
var (
	maxPackageEntries = 20000
	maxPackageBytes   = int64(1) << 30
)

// PolygonPackage is one problem.xml. Every path is relative to the folder the
// package was unpacked into, with forward slashes, and starts with Root.
type PolygonPackage struct {
	Root                                         string // the single top folder, or "" when problem.xml is at the top
	ShortName                                    string
	Names                                        map[string]string // by language
	TimeLimitMS                                  int
	MemoryLimitBytes                             int64
	InputFile, OutputFile                        string
	Tests                                        []PolygonTest
	Groups                                       []PolygonGroup
	Checker, Interactor, Validator, MainSolution string
	Statements                                   []PolygonStatement // LaTeX only
	Solutions                                    []PolygonSolution
	Unknown                                      []string // seen in the package and not carried over
}

// PolygonTest is one test. Input and Answer are empty when the package does not
// hold the file.
type PolygonTest struct {
	Index                int // from 1
	Manual               bool
	Cmd, FromFile, Group string
	Points               float64
	Sample               bool
	Input, Answer        string
}

type PolygonGroup struct {
	Name, Policy string
	Points       float64
	DependsOn    []string
}

type PolygonStatement struct{ Language, Path string }

// PolygonSolution is one solution; Type is Polygon's name for its language.
type PolygonSolution struct{ Path, Type, Tag string }

// --- the zip ---

// unpackPackage unpacks a package into dest, which must not exist yet. A failure
// leaves nothing behind.
func unpackPackage(zipPath, dest string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("the package is not a readable zip: %w", err)
	}
	defer reader.Close()
	names, err := checkEntries(reader.File)
	if err != nil {
		return err
	}
	if err := os.Mkdir(dest, 0o755); err != nil {
		return err
	}
	left := maxPackageBytes
	for i, entry := range reader.File {
		if err := unpackEntry(entry, filepath.Join(dest, filepath.FromSlash(names[i])), &left); err != nil {
			os.RemoveAll(dest)
			return fmt.Errorf("the package entry %q: %w", short(entry.Name), err)
		}
	}
	return nil
}

// checkEntries checks every entry before anything is written, and returns the
// clean name of each one.
func checkEntries(entries []*zip.File) ([]string, error) {
	if len(entries) > maxPackageEntries {
		return nil, fmt.Errorf("the package holds %d entries, more than the %d allowed", len(entries), maxPackageEntries)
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
			return nil, fmt.Errorf("the package entry %q: %w", short(entry.Name), err)
		}
		isDir := entry.Mode().IsDir()
		if !isDir && !entry.Mode().IsRegular() {
			return nil, fmt.Errorf("the package entry %q is a link or another special file", short(entry.Name))
		}
		// Every folder above the entry is a path of its own. Windows and macOS
		// ignore case, so two spellings of one path are one file there.
		for at, file := name, !isDir; at != "."; at, file = path.Dir(at), false {
			key := strings.ToLower(at)
			if old, ok := seen[key]; ok && (old.file || file || old.name != at) {
				return nil, fmt.Errorf("the package holds both %q and %q, which are the same file on some systems", short(old.name), short(at))
			}
			seen[key] = seenPath{name: at, file: file}
		}
		names[i] = name
		total += entry.UncompressedSize64
		if entry.UncompressedSize64 > uint64(maxPackageBytes) || total > uint64(maxPackageBytes) {
			return nil, fmt.Errorf("the package unpacks to more than the %d bytes allowed", maxPackageBytes)
		}
	}
	return names, nil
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
		return "", errors.New("the path is too long or too deep")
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
func unpackEntry(entry *zip.File, target string, left *int64) error {
	if entry.Mode().IsDir() {
		return os.MkdirAll(target, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	in, err := entry.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(in, *left+1))
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if *left -= n; *left < 0 {
		return fmt.Errorf("the package unpacks to more than the %d bytes allowed", maxPackageBytes)
	}
	return nil
}

// --- problem.xml ---

type xmlSource struct {
	Path string `xml:"path,attr"`
	Type string `xml:"type,attr"`
}

type xmlProgram struct {
	Tag    string    `xml:"tag,attr"`
	Type   string    `xml:"type,attr"`
	Source xmlSource `xml:"source"`
}

type xmlTestset struct {
	Name          string `xml:"name,attr"`
	TimeLimit     string `xml:"time-limit"`
	MemoryLimit   string `xml:"memory-limit"`
	TestCount     string `xml:"test-count"`
	InputPattern  string `xml:"input-path-pattern"`
	AnswerPattern string `xml:"answer-path-pattern"`
	Tests         []struct {
		Method   string `xml:"method,attr"`
		Cmd      string `xml:"cmd,attr"`
		FromFile string `xml:"from-file,attr"`
		Group    string `xml:"group,attr"`
		Points   string `xml:"points,attr"`
		Sample   string `xml:"sample,attr"`
	} `xml:"tests>test"`
	Groups []struct {
		Name      string `xml:"name,attr"`
		Points    string `xml:"points,attr"`
		Policy    string `xml:"points-policy,attr"`
		DependsOn []struct {
			Group string `xml:"group,attr"`
		} `xml:"dependencies>dependency"`
	} `xml:"groups>group"`
}

type xmlProblem struct {
	XMLName   xml.Name `xml:"problem"`
	ShortName string   `xml:"short-name,attr"`
	Names     []struct {
		Language string `xml:"language,attr"`
		Value    string `xml:"value,attr"`
	} `xml:"names>name"`
	Statements []struct {
		Language string `xml:"language,attr"`
		Path     string `xml:"path,attr"`
		Type     string `xml:"type,attr"`
	} `xml:"statements>statement"`
	Judging struct {
		InputFile  string       `xml:"input-file,attr"`
		OutputFile string       `xml:"output-file,attr"`
		Testsets   []xmlTestset `xml:"testset"`
	} `xml:"judging"`
	Resources []struct {
		Path   string `xml:"path,attr"`
		Assets []struct {
			Name string `xml:"name,attr"`
		} `xml:"assets>asset"`
	} `xml:"files>resources>file"`
	Checker    *xmlProgram  `xml:"assets>checker"`
	Interactor *xmlProgram  `xml:"assets>interactor"`
	Validators []xmlProgram `xml:"assets>validators>validator"`
	Solutions  []xmlProgram `xml:"assets>solutions>solution"`
}

// readPolygon reads the problem.xml of an unpacked package.
func readPolygon(dir string) (*PolygonPackage, error) {
	root, err := packageRoot(dir)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, root, "problem.xml"))
	if err != nil {
		return nil, err
	}
	// encoding/xml expands no entity a document declares and opens no file.
	var doc xmlProblem
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("problem.xml: %w", err)
	}

	p := &PolygonPackage{Root: root, ShortName: doc.ShortName, Names: map[string]string{},
		InputFile: doc.Judging.InputFile, OutputFile: doc.Judging.OutputFile}
	for _, name := range doc.Names {
		p.Names[name.Language] = name.Value
	}
	for _, st := range doc.Statements {
		if st.Type != "application/x-tex" {
			continue
		}
		file, err := p.need(dir, "the statement", st.Path)
		if err != nil {
			return nil, err
		}
		p.Statements = append(p.Statements, PolygonStatement{Language: st.Language, Path: file})
	}
	if err := p.readPrograms(dir, doc); err != nil {
		return nil, err
	}

	var tests *xmlTestset
	for i, set := range doc.Judging.Testsets {
		if set.Name == "tests" && tests == nil {
			tests = &doc.Judging.Testsets[i]
			continue
		}
		p.Unknown = append(p.Unknown, fmt.Sprintf("the testset %q is not imported", short(set.Name)))
	}
	if tests == nil {
		return nil, errors.New(`problem.xml has no testset named "tests"`)
	}
	if err := p.readTests(dir, tests); err != nil {
		return nil, err
	}
	if p.InputFile != "" || p.OutputFile != "" {
		p.Unknown = append(p.Unknown, fmt.Sprintf("the problem reads %q and writes %q: on CLAOJ solutions use standard input and output",
			short(p.InputFile), short(p.OutputFile)))
	}
	for _, file := range doc.Resources {
		for _, asset := range file.Assets {
			if strings.EqualFold(asset.Name, "solution") {
				p.Unknown = append(p.Unknown, fmt.Sprintf("solutions are compiled together with %q: set up a signature grader on CLAOJ by hand", short(file.Path)))
			}
		}
	}
	return p, nil
}

// packageRoot finds problem.xml at the top or in one top folder.
func packageRoot(dir string) (string, error) {
	if fileExists(filepath.Join(dir, "problem.xml")) {
		return "", nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var roots []string
	for _, entry := range entries {
		if entry.IsDir() && fileExists(filepath.Join(dir, entry.Name(), "problem.xml")) {
			roots = append(roots, entry.Name())
		}
	}
	switch len(roots) {
	case 0:
		return "", errors.New("the zip has no problem.xml, so it is not a Polygon problem package")
	case 1:
		return roots[0], nil
	default:
		return "", fmt.Errorf("the zip holds %d problems: import one problem package at a time", len(roots))
	}
}

// at is a path problem.xml gives, seen from the unpacked folder, and whether the
// file is there.
func (p *PolygonPackage) at(dir, name string) (string, bool, error) {
	name = path.Join(p.Root, strings.ReplaceAll(strings.TrimSpace(name), `\`, "/"))
	resolved, err := resolveInFolder(dir, name)
	if err != nil {
		return "", false, err
	}
	if p.Root != "" && !strings.HasPrefix(name, p.Root+"/") {
		return "", false, errors.New("the path leaves the package")
	}
	return name, fileExists(resolved), nil
}

// need is at for a file that has to be there.
func (p *PolygonPackage) need(dir, what, name string) (string, error) {
	file, there, err := p.at(dir, name)
	if err != nil {
		return "", fmt.Errorf("%s %q: %w", what, short(name), err)
	}
	if !there {
		return "", fmt.Errorf("%s %q is not in the package", what, short(name))
	}
	return file, nil
}

func (p *PolygonPackage) readPrograms(dir string, doc xmlProblem) (err error) {
	if doc.Checker != nil {
		if p.Checker, err = p.need(dir, "the checker", doc.Checker.Source.Path); err != nil {
			return err
		}
		if doc.Checker.Type != "testlib" || languageOf(p.Checker) != langCpp {
			p.Unknown = append(p.Unknown, fmt.Sprintf("the checker %q is not a C++ testlib checker: set it on CLAOJ by hand", short(p.Checker)))
			p.Checker = ""
		}
	}
	if doc.Interactor != nil {
		if p.Interactor, err = p.need(dir, "the interactor", doc.Interactor.Source.Path); err != nil {
			return err
		}
		if languageOf(p.Interactor) != langCpp {
			return fmt.Errorf("the interactor %q is not C++, and CLAOJ needs a C++ testlib interactor", short(p.Interactor))
		}
		if doc.Checker != nil {
			p.Unknown = append(p.Unknown, "the package has an interactor and a checker: on CLAOJ the interactor alone decides the verdict")
		}
	}
	for i, validator := range doc.Validators {
		file, err := p.need(dir, "the validator", validator.Source.Path)
		if err != nil {
			return err
		}
		if i == 0 {
			p.Validator = file
		} else {
			p.Unknown = append(p.Unknown, fmt.Sprintf("the validator %q is not used, only the first one is", short(validator.Source.Path)))
		}
	}
	for _, solution := range doc.Solutions {
		file, err := p.need(dir, "the solution", solution.Source.Path)
		if err != nil {
			return err
		}
		p.Solutions = append(p.Solutions, PolygonSolution{Path: file, Type: solution.Source.Type, Tag: solution.Tag})
		if solution.Tag == "main" {
			if p.MainSolution != "" {
				return errors.New("problem.xml names two main solutions")
			}
			p.MainSolution = file
		}
	}
	return nil
}

func (p *PolygonPackage) readTests(dir string, set *xmlTestset) error {
	limit, err := positive("time limit", set.TimeLimit, math.MaxInt32)
	if err != nil {
		return err
	}
	p.TimeLimitMS = int(limit)
	if p.MemoryLimitBytes, err = positive("memory limit", set.MemoryLimit, math.MaxInt64); err != nil {
		return err
	}
	if count, err := strconv.Atoi(strings.TrimSpace(set.TestCount)); err != nil || count != len(set.Tests) {
		return fmt.Errorf("problem.xml says there are %q tests and lists %d", short(set.TestCount), len(set.Tests))
	}
	if len(set.Tests) == 0 {
		return errors.New("the package has no tests")
	}

	for i, test := range set.Tests {
		out := PolygonTest{Index: i + 1, Manual: test.Method == "manual", Cmd: strings.TrimSpace(test.Cmd),
			FromFile: strings.TrimSpace(test.FromFile), Group: test.Group, Sample: test.Sample == "true"}
		if out.Points, err = points(test.Points); err != nil {
			return fmt.Errorf("test %d: %w", out.Index, err)
		}
		if out.Input, err = p.testFile(dir, set.InputPattern, out.Index); err != nil {
			return fmt.Errorf("the input path pattern: %w", err)
		}
		if out.Answer, err = p.testFile(dir, set.AnswerPattern, out.Index); err != nil {
			return fmt.Errorf("the answer path pattern: %w", err)
		}
		if out.Manual && out.Input == "" {
			return fmt.Errorf("test %d is written by hand and its input is not in the package: %s", out.Index, needFullPackage)
		}
		p.Tests = append(p.Tests, out)
	}

	names := map[string]bool{}
	for _, group := range set.Groups {
		if names[group.Name] {
			return fmt.Errorf("problem.xml lists the group %q twice", short(group.Name))
		}
		names[group.Name] = true
		out := PolygonGroup{Name: group.Name, Policy: group.Policy}
		if out.Points, err = points(group.Points); err != nil {
			return fmt.Errorf("group %q: %w", short(group.Name), err)
		}
		for _, on := range group.DependsOn {
			out.DependsOn = append(out.DependsOn, on.Group)
		}
		p.Groups = append(p.Groups, out)
	}
	return nil
}

var patternRe = regexp.MustCompile(`^([^%]*)%(?:0([1-9][0-9]?))?d([^%]*)$`)

// testFile is the file a pattern such as tests/%02d names for one test, or ""
// when the package does not hold it.
func (p *PolygonPackage) testFile(dir, pattern string, index int) (string, error) {
	m := patternRe.FindStringSubmatch(strings.TrimSpace(pattern))
	if m == nil {
		return "", fmt.Errorf("%q needs exactly one %%d or %%0Nd", short(pattern))
	}
	width, _ := strconv.Atoi(m[2]) // no width is 0
	file, there, err := p.at(dir, fmt.Sprintf("%s%0*d%s", m[1], width, index, m[3]))
	if err != nil || !there {
		return "", err
	}
	return file, nil
}

func positive(what, text string, most int64) (int64, error) {
	value, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || value <= 0 || value > most {
		return 0, fmt.Errorf("the %s in problem.xml is %q, not a positive whole number", what, short(text))
	}
	return value, nil
}

func points(text string) (float64, error) {
	if strings.TrimSpace(text) == "" {
		return 0, nil
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || !(value >= 0 && value <= 1e6) {
		return 0, fmt.Errorf("the points are %q, not a number from 0 to 1000000", short(text))
	}
	return value, nil
}

// --- the recipe ---

// recipe turns the package into a recipe for generate, with the notes to show the
// user. Paths are relative to the unpacked folder. A test whose files are both in
// the package runs no program.
func (p *PolygonPackage) recipe() (Recipe, []string, error) {
	parts, notes, err := p.scoring()
	if err != nil {
		return Recipe{}, nil, err
	}
	// Twice the problem's limit, because this computer is not the judge.
	r := Recipe{TimeLimitSeconds: min(max(float64(p.TimeLimitMS)/500, 10), maxRunLimitSeconds)}
	var staleAnswers []int
	run := false
	for _, part := range parts {
		subtask := RecipeSubtask{Points: part.points}
		for _, i := range part.tests {
			test, err := p.recipeTest(p.Tests[i])
			if err != nil {
				return Recipe{}, nil, err
			}
			if test.Cmd != "" {
				r.GeneratorDir = path.Join(p.Root, "files")
				if p.Tests[i].Answer != "" {
					staleAnswers = append(staleAnswers, p.Tests[i].Index)
				}
			}
			run = run || test.Answer == ""
			subtask.Tests = append(subtask.Tests, test)
		}
		r.Subtasks = append(r.Subtasks, subtask)
	}
	if run {
		if p.MainSolution == "" {
			return Recipe{}, nil, errors.New("some tests have no answer in the package and problem.xml names no main solution: " + needFullPackage)
		}
		if p.InputFile != "" || p.OutputFile != "" {
			return Recipe{}, nil, errors.New("the problem's solutions read or write files instead of standard input and output, so the missing answers cannot be made here: " + needFullPackage)
		}
		r.Validator, r.Solution = p.Validator, p.MainSolution
	}
	if len(staleAnswers) > 0 {
		notes = append(notes, fmt.Sprintf("%s: the package holds an answer without its input, so both are made again", testsText(staleAnswers)))
	}
	return r, notes, nil
}

func (p *PolygonPackage) recipeTest(test PolygonTest) (RecipeTest, error) {
	out := RecipeTest{File: test.Input, Answer: test.Answer, group: test.Group}
	if test.Input == "" {
		if test.FromFile != "" || test.Cmd == "" {
			return out, fmt.Errorf("test %d is not in the package and cannot be made from one command: %s", test.Index, needFullPackage)
		}
		out.Cmd, out.Answer = test.Cmd, ""
	}
	if p.Interactor != "" && out.Answer == "" {
		return out, fmt.Errorf("the problem is interactive and test %d has no answer file, which cannot be made here: %s", test.Index, needFullPackage)
	}
	return out, nil
}

// scored is one subtask to be: its points and the positions of its tests.
type scored struct {
	points int
	tests  []int
}

// scoring decides the subtasks. It never rounds, and says what it left out.
func (p *PolygonPackage) scoring() (parts []scored, notes []string, err error) {
	all := make([]int, len(p.Tests))
	anyPoints, anyGroup := false, len(p.Groups) > 0
	groups := map[string]PolygonGroup{}
	for _, group := range p.Groups {
		groups[group.Name] = group
		anyPoints = anyPoints || group.Points > 0
		if len(group.DependsOn) > 0 {
			notes = append(notes, fmt.Sprintf("group %q depends on %s: CLAOJ's API cannot set this, so every subtask is judged on its own",
				short(group.Name), quoted(group.DependsOn)))
		}
	}
	for i, test := range p.Tests {
		all[i] = i
		anyPoints = anyPoints || test.Points > 0
		anyGroup = anyGroup || test.Group != ""
	}
	switch {
	case !anyPoints && !anyGroup:
		return []scored{{points: noPointsTotal, tests: all}}, notes, nil
	case !anyPoints:
		return nil, nil, errors.New("the package has groups and no points, so the score of each group is unknown: set the points on Polygon and build the package again")
	}

	// The tests of one group can be apart in the list; the order is the one in
	// which the groups first appear. A test without a group stands alone.
	var order []string
	members := map[string][]int{}
	for i, test := range p.Tests {
		if members[test.Group] == nil {
			order = append(order, test.Group)
		}
		members[test.Group] = append(members[test.Group], i)
	}
	for _, group := range p.Groups {
		if members[group.Name] == nil {
			notes = append(notes, fmt.Sprintf("group %q has no tests and is left out", short(group.Name)))
		}
	}

	var worthless []int
	for _, name := range order {
		tests := members[name]
		group, listed := groups[name]
		label := fmt.Sprintf("group %q", short(name))
		policy := group.Policy
		if policy == "" {
			policy = policyCompleteGroup
			if name == "" && !listed {
				policy = policyEachTest
			} else {
				notes = append(notes, label+" has no points policy in the package, so it is all-or-nothing")
			}
		}
		sum := 0.0
		for _, i := range tests {
			sum += p.Tests[i].Points
		}

		switch policy {
		case policyEachTest:
			if group.Points > 0 && sum == 0 {
				return nil, nil, fmt.Errorf("%s gives points for each test, but only the group has points", label)
			}
			if group.Points > 0 && math.Abs(group.Points-sum) > 1e-9 {
				notes = append(notes, fmt.Sprintf("%s is worth %g points and its tests add up to %g: the tests' points are used", label, group.Points, sum))
			}
			for _, i := range tests {
				worth, err := whole(fmt.Sprintf("test %d", p.Tests[i].Index), p.Tests[i].Points)
				if err != nil {
					return nil, nil, err
				}
				if worth == 0 {
					worthless = append(worthless, p.Tests[i].Index)
					continue
				}
				parts = append(parts, scored{points: worth, tests: []int{i}})
			}
		case policyCompleteGroup:
			total := sum
			if group.Points > 0 {
				total = group.Points
				if sum > 0 && math.Abs(total-sum) > 1e-9 {
					notes = append(notes, fmt.Sprintf("%s is worth %g points and its tests add up to %g: the group's points are used", label, total, sum))
				}
			}
			worth, err := whole(label, total)
			if err != nil {
				return nil, nil, err
			}
			if worth == 0 {
				for _, i := range tests {
					worthless = append(worthless, p.Tests[i].Index)
				}
				continue
			}
			parts = append(parts, scored{points: worth, tests: tests})
		default:
			return nil, nil, fmt.Errorf("%s has the unknown points policy %q", label, short(policy))
		}
	}
	if len(worthless) > 0 {
		notes = append(notes, fmt.Sprintf("%s: worth 0 points, left out", testsText(worthless)))
	}
	return parts, notes, nil
}

func whole(what string, value float64) (int, error) {
	rounded := math.Round(value)
	if math.Abs(value-rounded) > 1e-9 {
		return 0, fmt.Errorf("%s is worth %g points, and CLAOJ needs whole points: change it on Polygon and build the package again", what, value)
	}
	return int(rounded), nil
}

func testsText(numbers []int) string {
	if len(numbers) == 1 {
		return fmt.Sprintf("test %d", numbers[0])
	}
	return "tests " + listNumbers(numbers)
}

func quoted(names []string) string {
	out := make([]string, len(names))
	for i, name := range names {
		out[i] = strconv.Quote(short(name))
	}
	return strings.Join(out, ", ")
}

// short cuts text from a package, which other people wrote, for a message.
func short(text string) string { return firstRunes(text, maxProgramOutputRunes) }
