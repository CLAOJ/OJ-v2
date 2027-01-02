package polygon

// read.go reads the problem.xml of a package Unpack has unpacked. The file is
// written by other people, so every path it names is checked before it is used,
// and doubt is a message, never a guess.

import (
	"encoding/xml"
	"errors"
	"fmt"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The limits of one problem.xml, which is held in memory whole; variables so a test
// can shrink them.
var (
	maxProblemXML   = int64(2) << 20
	maxTests        = 10000
	maxGroups       = 1000
	maxDependencies = 1000 // over all groups
	maxStatements   = 100
)

// Package is one problem.xml. Every path is relative to the folder the package
// was unpacked into, with forward slashes, and starts with Root.
type Package struct {
	Root                  string // the single top folder, or "" when problem.xml is at the top
	ShortName             string
	Names                 map[string]string // by language
	TimeLimitMS           int
	MemoryLimitBytes      int64
	InputFile, OutputFile string
	Tests                 []Test
	Groups                []Group
	Checker, Interactor   string      // Program gives what the judge runs
	Statements            []Statement // the statements the package holds
	Solution              *Solution   // the main one, nil without
	Notes                 []Message   // seen in the package and not carried over

	resources     []string // other source files, by the name problem.xml gives
	checkerScores bool     // the checker gives points itself
}

// Test is one test. Input and Answer are empty when the package does not hold
// the file.
type Test struct {
	Index         int // from 1
	Group         string
	Points        float64
	Sample        bool
	Input, Answer string
}

// Group is one group of tests, with the groups its points depend on.
type Group struct {
	Name, Policy string
	Points       float64
	DependsOn    []string
}

// The statement types the import takes: a PDF, and a LaTeX source.
const (
	statementPDF = "application/pdf"
	statementTeX = "application/x-tex"
)

// Statement is one statement problem.xml lists. PDF says whether the file is a
// PDF, which the import prefers over a LaTeX source.
type Statement struct {
	Language, Path string
	PDF            bool
}

// Read reads the problem.xml of an unpacked package.
func Read(dir string) (*Package, error) {
	root, err := packageRoot(dir)
	if err != nil {
		return nil, err
	}
	file := filepath.Join(dir, root, "problem.xml")
	info, err := os.Stat(file)
	if err != nil {
		return nil, err
	}
	if info.Size() > maxProblemXML {
		return nil, badPackage(fmt.Sprintf("problem.xml is larger than %d bytes", maxProblemXML))
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	// encoding/xml expands no entity a document declares and opens no file.
	var doc xmlProblem
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, badPackage("problem.xml: " + short(err.Error()))
	}

	p := &Package{Root: root, ShortName: doc.ShortName, Names: map[string]string{},
		InputFile: strings.TrimSpace(doc.Judging.InputFile), OutputFile: strings.TrimSpace(doc.Judging.OutputFile)}
	for _, file := range doc.Resources {
		p.resources = append(p.resources, file.Path)
	}
	for _, name := range doc.Names {
		p.Names[name.Language] = name.Value
	}
	if len(doc.Statements) > maxStatements {
		return nil, tooMany("statements", len(doc.Statements), maxStatements)
	}
	for _, st := range doc.Statements {
		// Polygon also lists a statement as HTML, which is neither of the two kinds
		// the import knows.
		if st.Type != statementPDF && st.Type != statementTeX {
			continue
		}
		file, there, err := p.at(dir, st.Path)
		if err != nil {
			return nil, badPath("statement", st.Path, err)
		}
		// A statement the package leaves out is dropped: the import chooses among
		// the statements it holds.
		if !there {
			continue
		}
		p.Statements = append(p.Statements, Statement{Language: st.Language, Path: file, PDF: st.Type == statementPDF})
	}
	if err := p.readPrograms(dir, doc); err != nil {
		return nil, err
	}

	sets := doc.Judging.Testsets
	if len(sets) == 0 {
		return nil, badPackage("problem.xml has no testset")
	}
	// The name does not matter when there is only one.
	at := slices.IndexFunc(sets, func(set xmlTestset) bool { return set.Name == "tests" })
	if at < 0 && len(sets) > 1 {
		names := listed(sets, func(set xmlTestset) string { return shownName(set.Name) })
		return nil, refusal(codeTestsetsUnnamed,
			fmt.Sprintf("The package has the testsets %s and none is called tests, so it is not clear which one to use.", names),
			map[string]string{"names": names})
	}
	at = max(at, 0)
	for i, set := range sets {
		if i == at {
			continue
		}
		p.note(message(codeExtraTestset,
			fmt.Sprintf("The testset %s is not imported.", shownName(set.Name)),
			map[string]string{"name": short(set.Name)}))
	}
	if err := p.readTests(dir, &sets[at]); err != nil {
		return nil, err
	}
	if err := p.checkFileNames(); err != nil {
		return nil, err
	}
	for _, file := range doc.Resources {
		for _, asset := range file.Assets {
			if strings.EqualFold(asset.Name, "solution") {
				p.note(message(codeCompiledWith,
					fmt.Sprintf("The solutions are compiled together with %s: set up a signature grader on CLAOJ by hand.", shownName(file.Path)),
					map[string]string{"file": short(file.Path)}))
				break
			}
		}
	}
	return p, nil
}

func (p *Package) note(m Message) {
	if len(p.Notes) < maxNotes {
		p.Notes = append(p.Notes, m)
	}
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
		return "", refusal(codeNotPolygon, "The zip has no problem.xml, so it is not a Polygon problem package.", nil)
	case 1:
		return roots[0], nil
	default:
		return "", refusal(codeManyProblems,
			fmt.Sprintf("The zip holds %d problems: import one problem package at a time.", len(roots)),
			map[string]string{"count": strconv.Itoa(len(roots))})
	}
}

// at is a path problem.xml gives, seen from the unpacked folder, and whether the
// file is there.
func (p *Package) at(dir, name string) (string, bool, error) {
	if len(name) > maxEntryName {
		return "", false, errPathTooLong
	}
	name = strings.ReplaceAll(strings.TrimSpace(name), `\`, "/")
	if strings.Count(name, "/") >= maxEntryDepth {
		return "", false, errPathTooLong
	}
	// Join would clean ".." away, and then many test numbers can name one file.
	if slices.Contains(strings.Split(name, "/"), "..") {
		return "", false, errors.New(`".." is not allowed`)
	}
	name = path.Join(p.Root, name)
	resolved, err := resolveInFolder(dir, name)
	if err != nil {
		return "", false, err
	}
	if p.Root != "" && !strings.HasPrefix(name, p.Root+"/") {
		return "", false, errors.New("the path leaves the package")
	}
	return name, fileExists(resolved), nil
}

// need is at for a file the import uses.
func (p *Package) need(dir, what, name string) (string, error) {
	file, there, err := p.at(dir, name)
	if err != nil {
		return "", badPath(what, name, err)
	}
	if !there {
		return "", missingFile(what, name)
	}
	return file, nil
}

func (p *Package) readPrograms(dir string, doc xmlProblem) error {
	if doc.Checker != nil {
		file, err := p.need(dir, "checker", doc.Checker.Source.Path)
		if err != nil {
			return err
		}
		if doc.Checker.Type == "testlib" && isCppSource(file) {
			p.Checker = file
		} else if doc.Interactor != nil {
			p.note(message(codeCheckerNotRun,
				fmt.Sprintf("The checker %s is not a C++ testlib checker: the interactor alone decides the verdict.", shownName(doc.Checker.Source.Path)),
				map[string]string{"file": short(doc.Checker.Source.Path)}))
		} else {
			p.note(message(codeCheckerByHand,
				fmt.Sprintf("The checker %s is not a C++ testlib checker: set it on CLAOJ by hand.", shownName(doc.Checker.Source.Path)),
				map[string]string{"file": short(doc.Checker.Source.Path)}))
		}
	}
	for _, s := range doc.Solutions {
		if s.Tag != "main" {
			continue
		}
		file, there, err := p.at(dir, s.Source.Path)
		if err != nil {
			return badPath("main solution", s.Source.Path, err)
		}
		if there {
			p.Solution = &Solution{Path: file, Type: s.Source.Type}
		}
		break
	}
	if doc.Interactor != nil {
		file, err := p.need(dir, "interactor", doc.Interactor.Source.Path)
		if err != nil {
			return err
		}
		if !isCppSource(file) {
			return refusal(codeInteractorNotCpp,
				fmt.Sprintf("The interactor %s is not C++, and CLAOJ needs a C++ testlib interactor.", shownName(doc.Interactor.Source.Path)),
				map[string]string{"file": short(doc.Interactor.Source.Path)})
		}
		p.Interactor = file
		// The judge keeps both in one folder.
		if p.Checker != "" && p.Checker != file && strings.EqualFold(path.Base(p.Checker), path.Base(file)) {
			return badPackage(fmt.Sprintf("the checker and the interactor have the same file name %s", shownName(path.Base(file))))
		}
	}
	for _, file := range []string{p.Checker, p.Interactor} {
		if file == "" {
			continue
		}
		source, notes, err := p.Program(dir, file)
		if err != nil {
			return err
		}
		for _, n := range notes {
			p.note(n)
		}
		if file == p.Checker {
			p.checkerScores = givesPoints(source)
		}
	}
	return nil
}

var ioNameRe = regexp.MustCompile(`^[\pL\pN_][\pL\pN_.+-]{0,99}$`)

// checkFileNames refuses names for input and output that the judge cannot give a
// solution in its own folder.
func (p *Package) checkFileNames() error {
	if p.InputFile == "" && p.OutputFile == "" {
		return nil
	}
	if p.Interactor != "" {
		p.InputFile, p.OutputFile = "", ""
		p.note(message(codeIOWithInteractor,
			"The package names files for input and output: with an interactor a solution uses standard input and output.", nil))
		return nil
	}
	for _, name := range []string{p.InputFile, p.OutputFile} {
		if name != "" && !ioNameRe.MatchString(name) || name != "" && p.InputFile == p.OutputFile {
			return refusal(codeBadIOName,
				fmt.Sprintf("%s cannot be the name of an input or output file here: use two plain names without a folder on Polygon and build the package again.", shownName(name)),
				map[string]string{"file": short(name)})
		}
	}
	return nil
}

func tooMany(what string, have, most int) *Refusal {
	return badPackage(fmt.Sprintf("problem.xml lists %d %s, more than the %d %s allowed", have, what, most, what))
}

func (p *Package) readTests(dir string, set *xmlTestset) error {
	dependencies := 0
	for _, group := range set.Groups {
		dependencies += len(group.DependsOn)
	}
	for _, limit := range []struct {
		what      string
		have, max int
	}{
		{"tests", len(set.Tests), maxTests},
		{"groups", len(set.Groups), maxGroups},
		{"dependencies", dependencies, maxDependencies},
	} {
		if limit.have > limit.max {
			return tooMany(limit.what, limit.have, limit.max)
		}
	}

	limit, err := positive("time limit", set.TimeLimit, math.MaxInt32)
	if err != nil {
		return badPackage(err.Error())
	}
	p.TimeLimitMS = int(limit)
	if p.MemoryLimitBytes, err = positive("memory limit", set.MemoryLimit, math.MaxInt64); err != nil {
		return badPackage(err.Error())
	}
	if count, err := strconv.Atoi(strings.TrimSpace(set.TestCount)); err != nil || count != len(set.Tests) {
		return badPackage(fmt.Sprintf("problem.xml says there are %s tests and lists %d", short(set.TestCount), len(set.Tests)))
	}
	if len(set.Tests) == 0 {
		return badPackage("problem.xml lists no tests")
	}

	for i, test := range set.Tests {
		out := Test{Index: i + 1, Group: test.Group, Sample: test.Sample == "true"}
		if out.Points, err = points(test.Points); err != nil {
			return badPackage(fmt.Sprintf("test %d: %s", out.Index, err))
		}
		if out.Input, err = p.testFile(dir, set.InputPattern, out.Index); err != nil {
			return badPackage(fmt.Sprintf("the input path pattern: %s", err))
		}
		if out.Answer, err = p.testFile(dir, set.AnswerPattern, out.Index); err != nil {
			return badPackage(fmt.Sprintf("the answer path pattern: %s", err))
		}
		p.Tests = append(p.Tests, out)
	}

	names := map[string]bool{}
	for _, group := range set.Groups {
		if names[group.Name] {
			return badPackage(fmt.Sprintf("problem.xml lists the group %s twice", shownName(group.Name)))
		}
		names[group.Name] = true
		out := Group{Name: group.Name, Policy: group.Policy}
		if out.Points, err = points(group.Points); err != nil {
			return badPackage(fmt.Sprintf("group %s: %s", shownName(group.Name), err))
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
func (p *Package) testFile(dir, pattern string, index int) (string, error) {
	m := patternRe.FindStringSubmatch(strings.TrimSpace(pattern))
	if m == nil {
		return "", fmt.Errorf("%s needs exactly one %%d or %%0Nd", shownName(pattern))
	}
	width, _ := strconv.Atoi(m[2]) // no width is 0
	file, there, err := p.at(dir, fmt.Sprintf("%s%0*d%s", m[1], width, index, m[3]))
	if err != nil {
		return "", err
	}
	if !there {
		return "", nil
	}
	return file, nil
}

func positive(what, text string, most int64) (int64, error) {
	value, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil || value <= 0 || value > most {
		return 0, fmt.Errorf("the %s is %s, not a positive whole number", what, shownName(text))
	}
	return value, nil
}

func points(text string) (float64, error) {
	if strings.TrimSpace(text) == "" {
		return 0, nil
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || !(value >= 0 && value <= 1e6) {
		return 0, fmt.Errorf("the points are %s, not a number from 0 to 1000000", shownName(text))
	}
	return value, nil
}

// --- the problem.xml ---

type xmlSource struct {
	Path string `xml:"path,attr"`
	Type string `xml:"type,attr"`
}

type xmlProgram struct {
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
		Group  string `xml:"group,attr"`
		Points string `xml:"points,attr"`
		Sample string `xml:"sample,attr"`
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
	Checker    *xmlProgram `xml:"assets>checker"`
	Interactor *xmlProgram `xml:"assets>interactor"`
	Solutions  []struct {
		Tag    string    `xml:"tag,attr"`
		Source xmlSource `xml:"source"`
	} `xml:"assets>solutions>solution"`
}

// --- the files ---

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// isCppSource reports what kind of program a source file is, by its extension,
// which is how CLAOJ takes a checker and an interactor.
func isCppSource(source string) bool {
	switch strings.ToLower(filepath.Ext(source)) {
	case ".cpp", ".cc", ".cxx":
		return true
	default:
		return false
	}
}

// resolveInFolder joins name with the folder and refuses anything that does not
// stay inside it. Names must be relative and hold no "..", so the result cannot
// escape by a symlink or a cleaned path.
func resolveInFolder(folder, name string) (string, error) {
	if filepath.IsAbs(name) {
		return "", errors.New("absolute path is not allowed")
	}
	for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == '/' || r == '\\' }) {
		if part == ".." {
			return "", errors.New(`".." is not allowed`)
		}
	}
	resolved, err := resolveSymlinksDeep(filepath.Join(folder, filepath.FromSlash(name)))
	if err != nil {
		return "", err
	}
	if !inside(folder, resolved) {
		return "", fmt.Errorf("%s is outside the package", shownName(name))
	}
	return resolved, nil
}

// resolveSymlinksDeep resolves a path whose last folders do not exist yet, which
// EvalSymlinks alone refuses.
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

func inside(root, resolved string) bool {
	root = filepath.Clean(root)
	resolved = filepath.Clean(resolved)
	return resolved == root || strings.HasPrefix(resolved, root+string(filepath.Separator))
}
