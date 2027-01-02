package admin

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/media"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/polygon"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/service/solution"
	"github.com/CLAOJ/claoj/storage"
	"github.com/CLAOJ/claoj/utils"
	"gorm.io/gorm"
)

var (
	errCodeTaken  = errors.New("a problem already has this code")
	errFilesExist = errors.New("this code already has files or comments: a deleted problem left them, or an import of it is still running")
	errBadOptions = errors.New("the problem options cannot be used")
	errBadCode    = fmt.Errorf("%w: the code needs 1 to 28 letters, digits or _", errBadOptions)
	errNoLanguage = fmt.Errorf("%w: choose at least one language, and only ones that exist", errBadOptions)
)

// ProblemDraft is what a hidden problem is made of.
type ProblemDraft struct {
	Code, Name     string
	Description    string
	PDF            io.ReadSeeker // the statement, nil without one
	Points         float64
	Partial        bool
	TimeLimit      float64 // seconds
	MemoryLimit    uint    // KB
	GroupID        uint    // 0 for the default group
	TypeIDs        []uint
	AllowedLangIDs []uint
	AuthorIDs      []uint
	SuggesterID    *uint

	// Of a package: what is left to look at, and whether Partial is for the setter to choose.
	Notes         []polygon.Message
	ChooseScoring bool

	sample   *solution.Input // the sample code, nil without one
	pictures []string        // files that describe puts into the description
	describe func(address func(file string) string) string

	grading      problemdata.Grading
	saveTests    func(models.Problem) error // writes the data row and the test files
	savePrograms func() error               // the checker or interactor
}

// SetTests gives the draft plain tests, one point each, with the standard checker.
func (d *ProblemDraft) SetTests(cases []utils.TestCaseFile) {
	d.Partial = true
	d.grading = problemdata.Grading{Checker: "standard", Grader: "standard"}
	d.saveTests = func(p models.Problem) error {
		dataDir := filepath.Join("data", "problems", p.Code)
		testCaseDir := filepath.Join(dataDir, "testcase")
		if err := os.MkdirAll(testCaseDir, 0o755); err != nil {
			return err
		}
		return db.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(&models.ProblemData{ProblemID: p.ID, Checker: d.grading.Checker, Grader: d.grading.Grader}).Error; err != nil {
				return err
			}
			return saveArchive(tx, &utils.ProblemDataArchive{TestCases: cases}, testCaseDir, p.ID,
				d.grading.Checker, "", dataDir, d.grading.Grader, "")
		})
	}
}

// Create makes the hidden problem or nothing: an error or a panic undoes every
// step, the last one first. Other problems live in the same folders and tables, so
// only what this call made is ever removed. The returned undo does the same later,
// for a caller whose own next step fails.
func (d ProblemDraft) Create(ctx context.Context) (created Created, err error) {
	if err := d.check(); err != nil {
		return Created{}, err
	}
	if err := checkCodeUnused(d.Code); err != nil {
		return Created{}, err
	}

	var undo []func() error
	undoAll := func() {
		for _, step := range slices.Backward(undo) {
			if err := step(); err != nil {
				log.Printf("problem draft %s: cleanup: %v", d.Code, err)
			}
		}
	}
	finished := false
	defer func() {
		if finished {
			return
		}
		p := recover()
		undoAll()
		if p != nil {
			panic(p)
		}
	}()
	// Another user can create a problem with the code after the check above, and its
	// files then go into this folder: with the code taken only an empty one goes.
	claimed := func(folder string, remove func() error) {
		undo = append(undo, func() error {
			taken, err := codeTaken(d.Code)
			if err != nil {
				return fmt.Errorf("%s stays: %w", folder, err)
			}
			if taken {
				return os.Remove(folder)
			}
			return remove()
		})
	}

	dataDir := filepath.Join("data", "problems", d.Code)
	// The source column holds this mark until the draft is done, so cleanup knows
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
			if err := problemdata.Claim(d.Code); err != nil {
				return existingFiles(err)
			}
			claimed(filepath.Join(config.C.App.ProblemDataRoot, d.Code), func() error { return problemdata.Remove(d.Code) })
			return nil
		}},
		{"the pictures", func() error {
			addresses := map[string]string{}
			for _, file := range d.pictures {
				url, err := storePicture(ctx, file, d.owner(), &undo)
				if err != nil {
					return err
				}
				addresses[file] = url
			}
			if len(addresses) > 0 {
				d.Description = d.describe(func(file string) string { return addresses[file] })
			}
			return nil
		}},
		{"", func() error {
			undo = append(undo, func() error { return deleteMarked(d.Code, mark) })
			created, err := problem.NewProblemService().CreateProblem(problem.CreateProblemRequest{
				Code:           d.Code,
				Name:           strings.TrimSpace(d.Name),
				Description:    d.Description,
				Source:         mark,
				Points:         d.Points,
				Partial:        d.Partial,
				TimeLimit:      d.TimeLimit,
				MemoryLimit:    d.MemoryLimit,
				GroupID:        d.GroupID,
				TypeIDs:        d.TypeIDs,
				AllowedLangIDs: d.AllowedLangIDs,
				AuthorIDs:      d.AuthorIDs,
				SuggesterID:    d.SuggesterID,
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
			if d.saveTests == nil {
				return nil
			}
			return d.saveTests(made)
		}},
		{"the checker or interactor", func() error {
			if d.savePrograms == nil {
				return nil
			}
			return d.savePrograms()
		}},
		{"the judge data", func() error {
			if d.saveTests == nil {
				return nil
			}
			return syncJudgeData(made)
		}},
		{"the checker or interactor", func() error {
			if d.saveTests == nil {
				return nil
			}
			return problemdata.SetGrading(d.Code, d.grading)
		}},
		{"the sample code", func() error {
			if d.sample == nil {
				return nil
			}
			// Goes with the problem, whose deletion takes its codes along.
			_, err := solution.Create(made.ID, *d.sample, d.owner())
			return err
		}},
		{"the statement", func() error {
			if d.PDF == nil {
				return nil
			}
			if err := storePDF(ctx, &made, d.PDF); err != nil {
				return err
			}
			// Without the bucket this does nothing: the file goes with the data folder.
			undo = append(undo, func() error {
				return storage.DeletePDF(context.WithoutCancel(ctx), storage.PDFKey(made.PdfURL, made.Code))
			})
			return nil
		}},
		{"the problem", func() error {
			undo = append(undo, func() error {
				return db.DB.Model(&models.Problem{}).Where("id = ?", made.ID).Update("source", mark).Error
			})
			return db.DB.Model(&models.Problem{}).Where("id = ?", made.ID).Update("source", "").Error
		}},
	} {
		if err := ctx.Err(); err != nil {
			return Created{}, err
		}
		if err := step.run(); err != nil {
			if step.name == "" {
				return Created{}, err
			}
			return Created{}, fmt.Errorf("%s: %w", step.name, err)
		}
	}
	finished = true
	// Undo holds d for as long as the caller keeps it: an exam does so for all its problems.
	d.saveTests, d.savePrograms, d.describe, d.PDF = nil, nil, nil, nil
	return Created{ID: made.ID, Code: made.Code, Undo: undoAll}, nil
}

// storePicture stores a picture as if owner had uploaded it, and adds how to take it back.
func storePicture(ctx context.Context, file string, owner uint, undo *[]func() error) (string, error) {
	picture, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer picture.Close()
	url, remove, err := media.Store(ctx, picture)
	if err != nil {
		return "", err
	}
	*undo = append(*undo, func() error { return errors.Join(media.Forget(url), remove(context.WithoutCancel(ctx))) })
	if owner != 0 {
		media.Record(owner, url, filepath.Base(file))
	}
	return url, nil
}

// owner is the judge_profile.id of who the problem is from.
func (d *ProblemDraft) owner() uint {
	if len(d.AuthorIDs) > 0 {
		return d.AuthorIDs[0]
	}
	if d.SuggesterID != nil {
		return *d.SuggesterID
	}
	return 0
}

// Created is a new hidden problem, and how to take it back.
type Created struct {
	ID   uint
	Code string
	Undo func()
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

// check leaves the group and the people to CreateProblem.
func (d *ProblemDraft) check() error {
	if problem.CheckCode(d.Code) != nil {
		return errBadCode
	}
	if len(d.AllowedLangIDs) == 0 {
		return errNoLanguage
	}
	name := strings.TrimSpace(d.Name)
	if name == "" || utf8.RuneCountInString(name) > maxProblemName ||
		!(d.Points > 0) || math.IsInf(d.Points, 0) {
		return errBadOptions
	}
	var known []uint
	if err := db.DB.Model(&models.Language{}).Where("id IN ?", d.AllowedLangIDs).Pluck("id", &known).Error; err != nil {
		return err
	}
	for _, id := range d.AllowedLangIDs {
		if !slices.Contains(known, id) {
			return errNoLanguage
		}
	}
	return nil
}
