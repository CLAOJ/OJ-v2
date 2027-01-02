package admin

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/media"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/polygon"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/CLAOJ/claoj/service/solution"
	"gorm.io/gorm"
)

// importOptions is what the setter chose for the problem.
type importOptions struct {
	Code, Name     string
	Points         float64
	GroupID        uint
	AllowedLangIDs []uint
	AuthorID       uint
	Partial        *bool    // used when the package leaves the scoring open; nil is partial
	TimeLimit      *float64 // seconds; nil is the package's, as for the memory
	MemoryLimit    *uint    // KB
}

const (
	maxProblemName = 100      // judge_problem.name
	maxExampleFile = 64 << 10 // longer examples are of no use on a page
	maxCustomFile  = 100      // judge_problemdata.custom_checker and custom_grader
	testlibArgs    = `{"type":"testlib","lang":"CPP17"}`
	maxPictures    = 50 // of one statement
)

// maxWholeFile limits a file the import reads whole, a variable so a test can shrink it.
var maxWholeFile = int64(8) << 20

// importPolygon makes one hidden problem out of the package unpacked into dir, or
// nothing. The notes are what the setter still has to look at.
func importPolygon(ctx context.Context, dir string, pkg *polygon.Package, opt importOptions) ([]polygon.Message, error) {
	draft := ProblemDraft{Code: opt.Code, Name: opt.Name, Points: opt.Points, GroupID: opt.GroupID,
		AllowedLangIDs: opt.AllowedLangIDs, AuthorIDs: []uint{opt.AuthorID}}
	closeStatement, err := draft.fromPackage(dir, pkg)
	if err != nil {
		return nil, err
	}
	defer closeStatement()
	if opt.Partial != nil && draft.ChooseScoring {
		draft.Partial = *opt.Partial
	}
	if opt.TimeLimit != nil {
		draft.TimeLimit = *opt.TimeLimit
	}
	if opt.MemoryLimit != nil {
		draft.MemoryLimit = *opt.MemoryLimit
	}
	_, err = draft.Create(ctx)
	return draft.Notes, err
}

// FromPackage fills the draft in from the zipped package, and names it after the
// package when it has no name. A statement that is already there stays. The caller
// cleans up once the draft is created, or given up.
func (d *ProblemDraft) FromPackage(ctx context.Context, zipPath string) (cleanup func(), err error) {
	if err := os.MkdirAll(chunkRoot(), 0o700); err != nil {
		return nil, err
	}
	tmp, err := os.MkdirTemp(chunkRoot(), "polygon-")
	if err != nil {
		return nil, err
	}
	remove := func() { os.RemoveAll(tmp) }
	defer func() {
		if err != nil {
			remove()
		}
	}()
	dir := filepath.Join(tmp, "package")
	if err := polygon.Unpack(ctx, zipPath, dir); err != nil {
		return nil, err
	}
	pkg, err := polygon.Read(dir)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(d.Name) == "" {
		d.Name = polygonName(pkg.Names)
	}
	closeStatement, err := d.fromPackage(dir, pkg)
	if err != nil {
		return nil, err
	}
	return func() { closeStatement(); remove() }, nil
}

// fromPackage fills the draft in from the package unpacked into dir, which has to
// stay until the draft is created. The caller closes the statement after that.
func (d *ProblemDraft) fromPackage(dir string, pkg *polygon.Package) (closeStatement func(), err error) {
	plan, err := pkg.Plan()
	if err != nil {
		return nil, err
	}
	if err := d.check(); err != nil {
		return nil, err
	}
	if d.grading, err = packageGrading(d.Code, pkg); err != nil {
		return nil, err
	}
	st, err := openStatement(dir, pkg)
	if err != nil {
		return nil, err
	}
	closeStatement = func() {
		if st.pdf != nil {
			st.pdf.Close()
		}
	}
	d.Notes = append(append([]polygon.Message{}, pkg.Notes...), plan.Notes...)
	if d.PDF == nil && d.Description == "" {
		d.Description = st.text
		d.pictures, d.describe = st.pictures, st.describe
		if st.pdf != nil {
			d.PDF = st.pdf
		}
		d.Notes = append(d.Notes, st.notes...)
	}
	sample, sampleNote, err := mainSolution(dir, pkg, d.AllowedLangIDs)
	if err != nil {
		closeStatement()
		return nil, err
	}
	d.sample = sample
	if sampleNote != nil {
		d.Notes = append(d.Notes, *sampleNote)
	}
	d.ChooseScoring = plan.Choose
	d.Partial = plan.Choose || len(plan.Entries) > 1
	d.TimeLimit = float64(pkg.TimeLimitMS) / 1000
	d.MemoryLimit = uint((pkg.MemoryLimitBytes + 1023) / 1024)
	d.saveTests = func(p models.Problem) error { return saveImportedTests(p, dir, pkg, plan.Entries, d.grading) }
	d.savePrograms = func() error { return savePrograms(d.Code, dir, pkg) }
	return closeStatement, nil
}

// mainSolution is the author's solution of the package as the sample code, or a note on
// why it cannot be.
func mainSolution(dir string, pkg *polygon.Package, languageIDs []uint) (*solution.Input, *polygon.Message, error) {
	left := func(why string) (*solution.Input, *polygon.Message, error) {
		note := polygon.SolutionLeftOut(why, pkg.Solution)
		return nil, &note, nil
	}
	if pkg.Solution == nil {
		return left(polygon.NoSolution)
	}
	var languages []models.Language
	if err := db.DB.Select("id", "key").Where("id IN ? AND file_only = ?", languageIDs, false).Find(&languages).Error; err != nil {
		return nil, nil, err
	}
	ids, keys := map[string]uint{}, []string{}
	for _, l := range languages {
		ids[l.Key] = l.ID
		keys = append(keys, l.Key)
	}
	key := pkg.Solution.Language(keys)
	if key == "" {
		return left(polygon.SolutionLanguage)
	}
	file := filepath.Join(dir, filepath.FromSlash(pkg.Solution.Path))
	if info, err := os.Stat(file); err != nil {
		return nil, nil, err
	} else if info.Size() > solution.MaxSource {
		return left(polygon.SolutionSource)
	}
	source, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	text := strings.ReplaceAll(strings.TrimPrefix(string(source), "\ufeff"), "\r\n", "\n")
	if !utf8.ValidString(text) || strings.ContainsRune(text, 0) || strings.TrimSpace(text) == "" {
		return left(polygon.SolutionSource)
	}
	return &solution.Input{IsMain: true, LanguageID: ids[key], Source: text}, nil, nil
}

// packageGrading is what the judge runs. A solution that an interactor lets pass is
// still looked at by the checker of the package.
func packageGrading(code string, pkg *polygon.Package) (problemdata.Grading, error) {
	g := problemdata.Grading{Checker: "standard", Grader: "standard"}
	if pkg.Checker != "" {
		g.Checker, g.CheckerArgs, g.CustomChecker = "bridged", testlibArgs, path.Base(pkg.Checker)
	}
	if pkg.Interactor != "" {
		g.Grader, g.GraderArgs, g.CustomGrader = "interactive", testlibArgs, path.Base(pkg.Interactor)
	} else if pkg.InputFile != "" || pkg.OutputFile != "" {
		args, err := json.Marshal(map[string]string{"io_method": "file", "io_input_file": pkg.InputFile, "io_output_file": pkg.OutputFile})
		if err != nil {
			return g, err
		}
		g.GraderArgs = string(args)
	}
	for what, file := range map[string]string{"checker": g.CustomChecker, "interactor": g.CustomGrader} {
		if utf8.RuneCountInString(customFile(code, file)) > maxCustomFile {
			return g, polygon.BadFile(what, file, "the file name is too long")
		}
	}
	return g, nil
}

// checkWholeFile refuses a file too big to be read whole.
func checkWholeFile(dir, what, file string) error {
	info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(file)))
	if err != nil {
		return err
	}
	if info.Size() > maxWholeFile {
		return polygon.BadFile(what, file, fmt.Sprintf("the file is larger than %d bytes", maxWholeFile))
	}
	return nil
}

// customFile is a checker or interactor as the judge_problemdata row names it.
func customFile(code, name string) string {
	if name == "" {
		return ""
	}
	return code + "/" + name
}

// exampleFiles reads the example files of a statement, from its own folder only.
func exampleFiles(folder string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		f, err := os.OpenInRoot(folder, filepath.FromSlash(name))
		if err != nil {
			return "", false
		}
		defer f.Close()
		text, err := io.ReadAll(io.LimitReader(f, maxExampleFile+1))
		return string(text), err == nil && len(text) <= maxExampleFile
	}
}

// statement is what the import takes as the statement: a PDF, or the Markdown its LaTeX
// source becomes, which is the description.
type statement struct {
	pdf      *os.File
	text     string                                        // without the pictures
	pictures []string                                      // the files of those that can be shown, in order
	describe func(address func(file string) string) string // the text with them
	notes    []polygon.Message
}

func openStatement(dir string, pkg *polygon.Package) (statement, error) {
	st, ok := pkg.Statement()
	if !ok {
		return statement{notes: []polygon.Message{polygon.StatementNone()}}, nil
	}
	file := filepath.Join(dir, filepath.FromSlash(st.Path))
	if !st.PDF {
		if err := checkWholeFile(dir, "statement", st.Path); err != nil {
			return statement{}, err
		}
		source, err := os.ReadFile(file)
		if err != nil {
			return statement{}, err
		}
		return latexStatement(string(bytes.TrimPrefix(source, []byte("\ufeff"))), filepath.Dir(file)), nil
	}
	f, err := os.Open(file)
	if err != nil {
		return statement{}, err
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	if http.DetectContentType(head[:n]) != "application/pdf" {
		f.Close()
		return statement{}, polygon.BadFile("statement", st.Path, "the file is not a PDF")
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return statement{}, err
	}
	return statement{pdf: f}, nil
}

// latexStatement turns a LaTeX source into Markdown and looks for its pictures, which lie
// in the same folder.
func latexStatement(source, folder string) statement {
	files := map[string]string{} // by the name in the text; "" for one that cannot be shown
	var shown, left []string
	st := statement{}
	st.text = polygon.Markdown(source, exampleFiles(folder), func(name string) string {
		if _, seen := files[name]; !seen {
			files[name] = ""
			if file := pictureFile(folder, name); file != "" && (slices.Contains(shown, file) || len(shown) < maxPictures) {
				files[name] = file
				if !slices.Contains(shown, file) {
					shown = append(shown, file)
				}
			} else {
				left = append(left, name)
			}
		}
		return ""
	})
	st.pictures = shown
	st.describe = func(address func(string) string) string {
		return polygon.Markdown(source, exampleFiles(folder), func(name string) string {
			if files[name] == "" {
				return ""
			}
			return address(files[name])
		})
	}
	st.notes = append(st.notes, polygon.StatementLatex())
	if len(left) > 0 {
		st.notes = append(st.notes, polygon.PicturesLeftOut(left))
	}
	return st
}

// pictureFile is the file a LaTeX source means by a picture, or "" when the site cannot
// show it. LaTeX finds the ending of a name by itself.
func pictureFile(folder, name string) string {
	tries := []string{name}
	if path.Ext(name) == "" {
		tries = nil
		for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".webp"} {
			tries = append(tries, name+ext)
		}
	}
	for _, try := range tries {
		f, err := os.OpenInRoot(folder, filepath.FromSlash(try))
		if err != nil {
			continue
		}
		_, err = media.Check(f)
		f.Close()
		if err == nil {
			return filepath.Join(folder, filepath.FromSlash(try))
		}
	}
	return ""
}

// saveImportedTests writes the problem data row, a C row per test, and an S row before and
// an E row after the tests of a subtask, with the test files as <n>.in and <n>.out.
func saveImportedTests(p models.Problem, dir string, pkg *polygon.Package, entries []polygon.Entry, g problemdata.Grading) error {
	testCaseDir := filepath.Join("data", "problems", p.Code, "testcase")
	if err := os.MkdirAll(testCaseDir, 0o755); err != nil {
		return err
	}
	return db.DB.Transaction(func(tx *gorm.DB) error {
		// The admin page saves the grading back from this row, so it holds all of it.
		if err := tx.Create(&models.ProblemData{
			ProblemID: p.ID,
			Checker:   g.Checker, CheckerArgs: g.CheckerArgs, CustomChecker: customFile(p.Code, g.CustomChecker),
			Grader: g.Grader, GraderArgs: g.GraderArgs, CustomGrader: customFile(p.Code, g.CustomGrader),
		}).Error; err != nil {
			return err
		}
		order, number := 0, 0
		row := func(r models.ProblemTestCase) error {
			order++
			r.DatasetID, r.Order = p.ID, order
			return tx.Create(&r).Error
		}
		// points is nil inside a subtask, which has them itself.
		test := func(i int, points *float64) error {
			number++
			in, out := fmt.Sprintf("%d.in", number), fmt.Sprintf("%d.out", number)
			if err := copyTestFile(filepath.Join(dir, filepath.FromSlash(pkg.Tests[i].Input)), filepath.Join(testCaseDir, in)); err != nil {
				return err
			}
			if err := copyTestFile(filepath.Join(dir, filepath.FromSlash(pkg.Tests[i].Answer)), filepath.Join(testCaseDir, out)); err != nil {
				return err
			}
			return row(models.ProblemTestCase{Type: "C", InputFile: in, OutputFile: out, Points: points})
		}
		for _, entry := range entries {
			if entry.Single {
				if err := test(entry.Tests[0], &entry.Points); err != nil {
					return err
				}
				continue
			}
			needs := make([]string, len(entry.Needs))
			for i, need := range entry.Needs {
				needs[i] = strconv.Itoa(need)
			}
			if err := row(models.ProblemTestCase{Type: "S", Points: &entry.Points, BatchDependencies: strings.Join(needs, ",")}); err != nil {
				return err
			}
			for _, i := range entry.Tests {
				if err := test(i, nil); err != nil {
					return err
				}
			}
			if err := row(models.ProblemTestCase{Type: "E"}); err != nil {
				return err
			}
		}
		return nil
	})
}

// copyTestFile turns CRLF into LF, which the judges expect. It streams, because
// one test can be hundreds of megabytes.
func copyTestFile(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer out.Close()
	r, w := bufio.NewReader(in), bufio.NewWriter(out)
	for {
		b, err := r.ReadByte()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if b == '\r' {
			if next, _ := r.Peek(1); len(next) == 1 && next[0] == '\n' {
				continue
			}
		}
		if err := w.WriteByte(b); err != nil {
			return err
		}
	}
	if err := w.Flush(); err != nil {
		return err
	}
	return out.Close()
}

// savePrograms saves the checker and the interactor for the judge under their own names,
// with the headers of the package in them.
func savePrograms(code, dir string, pkg *polygon.Package) error {
	for _, file := range []string{pkg.Checker, pkg.Interactor} {
		if file == "" {
			continue
		}
		source, _, err := pkg.Program(dir, file)
		if err != nil {
			return err
		}
		if err := problemdata.SaveFile(code, path.Base(file), []byte(source)); err != nil {
			return err
		}
	}
	return nil
}
