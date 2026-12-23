package admin

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/polygon"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/storage"
	"gorm.io/gorm"
)

// importOptions is what the setter chose for the problem.
type importOptions struct {
	Code, Name     string
	Points         float64
	GroupID        uint
	AllowedLangIDs []uint
	AuthorID       uint
}

var (
	errCodeTaken  = errors.New("a problem already has this code")
	errFilesExist = errors.New("this code already has files or comments: a deleted problem left them, or an import of it is still running")
	errBadOptions = errors.New("the problem options cannot be used")
	errBadCode    = fmt.Errorf("%w: the code needs 1 to 32 letters, digits or _, with a letter or digit first", errBadOptions)
	errNoLanguage = fmt.Errorf("%w: choose at least one language, and only ones that exist", errBadOptions)
)

const (
	maxProblemName = 100      // judge_problem.name
	maxNameBytes   = 200      // SanitizeTitle cuts there, even inside a character
	maxExampleFile = 64 << 10 // longer examples are of no use on a page
	maxCustomFile  = 100      // judge_problemdata.custom_checker and custom_grader
	testlibArgs    = `{"type":"testlib","lang":"CPP17"}`
)

// maxWholeFile limits a file the import reads whole, a variable so a test can shrink it.
var maxWholeFile = int64(8) << 20

// importCodeRe also keeps the code one plain folder name.
// No dot: the website's routing skips such an address. No hyphen: the plagiarism check skips such a code.
var importCodeRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_]{0,31}$`)

// importPolygon makes one hidden problem out of the package unpacked into dir, or
// nothing: an error or a panic undoes every step, the last one first. Other
// problems live in the same folders and tables, so only what this import made is
// ever removed.
func importPolygon(ctx context.Context, dir string, pkg *polygon.Package, opt importOptions) error {
	subtasks, _, err := pkg.Subtasks()
	if err != nil {
		return err
	}
	if err := checkImportOptions(opt); err != nil {
		return err
	}
	grading, err := packageGrading(opt.Code, dir, pkg)
	if err != nil {
		return err
	}
	pdf, description, err := openStatement(dir, pkg)
	if err != nil {
		return err
	}
	if pdf != nil {
		defer pdf.Close()
	}
	if err := checkCodeUnused(opt.Code); err != nil {
		return err
	}

	var undo []func() error
	finished := false
	defer func() {
		if finished {
			return
		}
		p := recover()
		for _, step := range slices.Backward(undo) {
			if err := step(); err != nil {
				log.Printf("polygon import %s: cleanup: %v", opt.Code, err)
			}
		}
		if p != nil {
			panic(p)
		}
	}()
	// Another user can create a problem with the code after the check above, and its
	// files then go into this folder: with the code taken only an empty one goes.
	claimed := func(folder string, remove func() error) {
		undo = append(undo, func() error {
			taken, err := codeTaken(opt.Code)
			if err != nil {
				return fmt.Errorf("%s stays: %w", folder, err)
			}
			if taken {
				return os.Remove(folder)
			}
			return remove()
		})
	}

	dataDir := filepath.Join("data", "problems", opt.Code)
	// The source column holds this mark until the import is done, so cleanup knows
	// its own problem even when CreateProblem stored it and then failed.
	random := make([]byte, 16)
	_, _ = rand.Read(random)
	mark := "polygon-import-" + hex.EncodeToString(random)
	var made models.Problem

	for _, step := range []struct {
		name string // what a failure is about; "" leaves the error as it is
		run  func() error
	}{
		{"", func() error {
			if err := os.MkdirAll(filepath.Dir(dataDir), 0o755); err != nil {
				return err
			}
			if err := os.Mkdir(dataDir, 0o755); err != nil {
				return existingFiles(err)
			}
			claimed(dataDir, func() error { return os.RemoveAll(dataDir) })
			return nil
		}},
		{"", func() error {
			if err := problemdata.Claim(opt.Code); err != nil {
				return existingFiles(err)
			}
			claimed(filepath.Join(config.C.App.ProblemDataRoot, opt.Code), func() error { return problemdata.Remove(opt.Code) })
			return nil
		}},
		{"", func() error {
			undo = append(undo, func() error { return deleteMarked(opt.Code, mark) })
			created, err := problem.NewProblemService().CreateProblem(problem.CreateProblemRequest{
				Code:           opt.Code,
				Name:           strings.TrimSpace(opt.Name),
				Description:    description,
				Source:         mark,
				Points:         opt.Points,
				Partial:        len(subtasks) > 1,
				TimeLimit:      float64(pkg.TimeLimitMS) / 1000,
				MemoryLimit:    uint((pkg.MemoryLimitBytes + 1023) / 1024),
				GroupID:        opt.GroupID,
				AllowedLangIDs: opt.AllowedLangIDs,
				AuthorIDs:      []uint{opt.AuthorID},
			})
			if errors.Is(err, problem.ErrProblemCodeExists) {
				return errCodeTaken
			}
			if err != nil {
				return err
			}
			made = models.Problem{ID: created.ID, Code: created.Code}
			return nil
		}},
		{"the tests", func() error {
			return saveImportedTests(made, dir, pkg, subtasks, grading)
		}},
		{"the checker or interactor", func() error { return savePrograms(opt.Code, dir, pkg) }},
		{"the judge data", func() error { return syncJudgeData(made) }},
		{"the checker or interactor", func() error { return problemdata.SetGrading(opt.Code, grading) }},
		{"the statement", func() error {
			if pdf == nil {
				return nil
			}
			if err := storePDF(ctx, &made, pdf); err != nil {
				return err
			}
			// Without the bucket this does nothing: the file goes with the data folder.
			undo = append(undo, func() error {
				return storage.DeletePDF(context.WithoutCancel(ctx), storage.PDFKey(made.PdfURL, made.Code))
			})
			return nil
		}},
		{"the problem", func() error {
			return db.DB.Model(&models.Problem{}).Where("id = ?", made.ID).Update("source", "").Error
		}},
	} {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := step.run(); err != nil {
			if step.name == "" {
				return err
			}
			return fmt.Errorf("%s: %w", step.name, err)
		}
	}
	finished = true
	return nil
}

func existingFiles(err error) error {
	if errors.Is(err, os.ErrExist) {
		return errFilesExist
	}
	return err
}

// codeTaken ignores case like the column does on MariaDB, on every database.
func codeTaken(code string) (bool, error) {
	var n int64
	err := db.DB.Model(&models.Problem{}).Where("LOWER(code) = LOWER(?)", code).Count(&n).Error
	return n > 0, err
}

// checkCodeUnused also refuses a code with comments left by a deleted problem:
// DeleteProblem takes comments by code, so cleanup would delete those too.
func checkCodeUnused(code string) error {
	taken, err := codeTaken(code)
	if err != nil {
		return err
	}
	if taken {
		return errCodeTaken
	}
	for _, model := range []any{&models.Comment{}, &models.CommentLock{}} {
		var n int64
		if err := db.DB.Model(model).Where("page IN ?", []string{"p:" + code, "s:" + code}).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return errFilesExist
		}
	}
	return nil
}

// deleteMarked deletes the problem this import created, if it got that far.
func deleteMarked(code, mark string) error {
	var n int64
	if err := db.DB.Model(&models.Problem{}).Where("code = ? AND source = ?", code, mark).Count(&n).Error; err != nil {
		return fmt.Errorf("the problem may stay: %w", err)
	}
	if n == 0 {
		return nil
	}
	return problem.NewProblemService().DeleteProblem(problem.DeleteProblemRequest{ProblemCode: code})
}

// checkImportOptions leaves the group and the author to CreateProblem.
func checkImportOptions(opt importOptions) error {
	if !importCodeRe.MatchString(opt.Code) {
		return errBadCode
	}
	if len(opt.AllowedLangIDs) == 0 {
		return errNoLanguage
	}
	name := strings.TrimSpace(opt.Name)
	if name == "" || utf8.RuneCountInString(name) > maxProblemName || len(name) > maxNameBytes ||
		!(opt.Points > 0) || math.IsInf(opt.Points, 0) {
		return errBadOptions
	}
	var known []uint
	if err := db.DB.Model(&models.Language{}).Where("id IN ?", opt.AllowedLangIDs).Pluck("id", &known).Error; err != nil {
		return err
	}
	for _, id := range opt.AllowedLangIDs {
		if !slices.Contains(known, id) {
			return errNoLanguage
		}
	}
	return nil
}

// packageGrading is what the judge runs. An interactor decides the verdict alone,
// so the checker beside it stays the standard one.
func packageGrading(code, dir string, pkg *polygon.Package) (problemdata.Grading, error) {
	g := problemdata.Grading{Checker: "standard", Grader: "standard"}
	what, file := "checker", pkg.Checker
	if pkg.Interactor != "" {
		what, file = "interactor", pkg.Interactor
		g.Grader, g.GraderArgs, g.CustomGrader = "interactive", testlibArgs, path.Base(file)
	} else if file != "" {
		g.Checker, g.CheckerArgs, g.CustomChecker = "bridged", testlibArgs, path.Base(file)
	}
	if file == "" {
		return g, nil
	}
	if utf8.RuneCountInString(customFile(code, path.Base(file))) > maxCustomFile {
		return g, polygon.BadFile(what, file, "the file name is too long")
	}
	return g, checkWholeFile(dir, what, file)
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

// openStatement gives the statement as an open PDF, or else as the Markdown its
// LaTeX source becomes, which is the description.
func openStatement(dir string, pkg *polygon.Package) (*os.File, string, error) {
	st, ok := pkg.Statement()
	if !ok {
		return nil, "", nil
	}
	file := filepath.Join(dir, filepath.FromSlash(st.Path))
	if !st.PDF {
		if err := checkWholeFile(dir, "statement", st.Path); err != nil {
			return nil, "", err
		}
		source, err := os.ReadFile(file)
		if err != nil {
			return nil, "", err
		}
		text := polygon.Markdown(string(bytes.TrimPrefix(source, []byte("\ufeff"))), exampleFiles(filepath.Dir(file)))
		return nil, text, nil
	}
	f, err := os.Open(file)
	if err != nil {
		return nil, "", err
	}
	head := make([]byte, 512)
	n, _ := io.ReadFull(f, head)
	if http.DetectContentType(head[:n]) != "application/pdf" {
		f.Close()
		return nil, "", polygon.BadFile("statement", st.Path, "the file is not a PDF")
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return nil, "", err
	}
	return f, "", nil
}

// saveImportedTests writes the problem data row, and per subtask an S row, a C row
// per test and an E row, with the test files as <n>.in and <n>.out.
func saveImportedTests(p models.Problem, dir string, pkg *polygon.Package, subtasks []polygon.Subtask, g problemdata.Grading) error {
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
		for _, sub := range subtasks {
			needs := make([]string, len(sub.Needs))
			for i, need := range sub.Needs {
				needs[i] = strconv.Itoa(need)
			}
			if err := row(models.ProblemTestCase{Type: "S", Points: &sub.Points, BatchDependencies: strings.Join(needs, ",")}); err != nil {
				return err
			}
			for _, i := range sub.Tests {
				number++
				in, out := fmt.Sprintf("%d.in", number), fmt.Sprintf("%d.out", number)
				if err := copyTestFile(filepath.Join(dir, filepath.FromSlash(pkg.Tests[i].Input)), filepath.Join(testCaseDir, in)); err != nil {
					return err
				}
				if err := copyTestFile(filepath.Join(dir, filepath.FromSlash(pkg.Tests[i].Answer)), filepath.Join(testCaseDir, out)); err != nil {
					return err
				}
				if err := row(models.ProblemTestCase{Type: "C", InputFile: in, OutputFile: out}); err != nil {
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

// savePrograms saves the checker or interactor for the judge under its own name.
func savePrograms(code, dir string, pkg *polygon.Package) error {
	file := pkg.Checker
	if pkg.Interactor != "" {
		file = pkg.Interactor
	}
	if file == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(file)))
	if err != nil {
		return err
	}
	return problemdata.SaveFile(code, path.Base(file), data)
}
