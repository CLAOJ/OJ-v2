// Package solution keeps the codes that the setters of a problem use to prove its tests:
// one sample code and some check codes, with the last run of each.
package solution

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	// MaxSource is as long as a submission may be, in bytes.
	MaxSource = 65536
	// MaxChecks is how many check codes a problem has room for.
	MaxChecks = 5
	maxName   = 60
)

var (
	ErrNotFound = errors.New("the code does not exist")
	ErrChanged  = errors.New("the code was changed meanwhile")
	ErrExists   = errors.New("the problem has a sample code already")
	ErrFull     = fmt.Errorf("a problem has room for %d check codes", MaxChecks)
	ErrSource   = fmt.Errorf("the code must not be empty or longer than %d bytes", MaxSource)
	ErrLanguage = errors.New("the problem does not allow this language, or it takes files")
	ErrName     = fmt.Errorf("a check code needs a name of at most %d characters", maxName)
	ErrExpected = errors.New("expected must be AC, WA or TLE")
)

// The states of a code; the first that fits.
const (
	StateNone     = "none"     // the problem has no sample code
	StateLanguage = "language" // its language is not allowed any more
	StateNew      = "new"      // never run
	StateRunning  = "running"
	StateOutdated = "outdated" // the code, the tests or the limits changed since
	StateFailed   = "failed"   // not as expected
	StateOK       = "ok"
)

var lock = clause.Locking{Strength: "UPDATE"}

// Input is what a setter writes.
type Input struct {
	IsMain     bool
	Name       string
	LanguageID uint
	Source     string
	Expected   string
}

func (in *Input) check() error {
	in.Name = strings.TrimSpace(in.Name)
	if in.IsMain {
		in.Name, in.Expected = "", models.ExpectAccepted
	} else if in.Name == "" || utf8.RuneCountInString(in.Name) > maxName {
		return ErrName
	}
	if in.Expected != models.ExpectAccepted && in.Expected != models.ExpectWrong && in.Expected != models.ExpectSlow {
		return ErrExpected
	}
	if strings.TrimSpace(in.Source) == "" || len(in.Source) > MaxSource {
		return ErrSource
	}
	return nil
}

// allows tells whether the problem takes text in the language.
func allows(tx *gorm.DB, problemID, languageID uint) error {
	var n int64
	err := tx.Table("judge_problem_allowed_languages a").Joins("JOIN judge_language l ON l.id = a.language_id").
		Where("a.problem_id = ? AND a.language_id = ? AND l.file_only = ?", problemID, languageID, false).Count(&n).Error
	if err == nil && n == 0 {
		return ErrLanguage
	}
	return err
}

// Languages are the allowed ones that take text, which a code can be in.
func Languages(problemID uint) (languages []models.Language, err error) {
	err = db.DB.Table("judge_language l").Joins("JOIN judge_problem_allowed_languages a ON a.language_id = l.id").
		Select("l.id, l.`key`, l.name").Where("a.problem_id = ? AND l.file_only = ?", problemID, false).Order("l.`key`").Scan(&languages).Error
	return languages, err
}

// Create adds a code to a problem. by is a judge_profile.id.
func Create(problemID uint, in Input, by uint) (models.ProblemSolution, error) {
	s := models.ProblemSolution{ProblemID: problemID, IsMain: in.IsMain, Version: 1, SavedByID: by}
	if err := in.check(); err != nil {
		return s, err
	}
	s.Name, s.LanguageID, s.Source, s.Expected = in.Name, in.LanguageID, in.Source, in.Expected
	return s, db.DB.Transaction(func(tx *gorm.DB) error {
		// The lock keeps a second sample code out.
		if err := tx.Clauses(lock).Select("id").First(&models.Problem{}, problemID).Error; err != nil {
			return err
		}
		if err := allows(tx, problemID, in.LanguageID); err != nil {
			return err
		}
		var n int64
		if err := tx.Model(&models.ProblemSolution{}).Where("problem_id = ? AND is_main = ?", problemID, in.IsMain).Count(&n).Error; err != nil {
			return err
		}
		if in.IsMain && n > 0 {
			return ErrExists
		}
		if n >= MaxChecks {
			return ErrFull
		}
		return tx.Create(&s).Error
	})
}

// Update changes a code that the editor saw as version.
func Update(problemID, id uint, version int, in Input, by uint) (s models.ProblemSolution, err error) {
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if s, err = locked(tx, problemID, id); err != nil {
			return err
		}
		if s.Version != version {
			return ErrChanged
		}
		in.IsMain = s.IsMain
		if err := in.check(); err != nil {
			return err
		}
		if in.LanguageID != s.LanguageID {
			if err := allows(tx, problemID, in.LanguageID); err != nil {
				return err
			}
		}
		if in.Source != s.Source {
			if err := tx.Model(&models.ProblemSolutionRun{}).Where("solution_id = ?", id).Update("fingerprint", "").Error; err != nil {
				return err
			}
		}
		s.Name, s.LanguageID, s.Source, s.Expected = in.Name, in.LanguageID, in.Source, in.Expected
		s.Version, s.SavedByID = version+1, by
		return tx.Save(&s).Error
	})
	return s, err
}

func locked(tx *gorm.DB, problemID, id uint) (s models.ProblemSolution, err error) {
	err = tx.Clauses(lock).Where("problem_id = ?", problemID).First(&s, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = ErrNotFound
	}
	return s, err
}

// Delete removes a code and returns its runs, which a judge may still have.
func Delete(problemID, id uint) (runs []uint, err error) {
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if _, err := locked(tx, problemID, id); err != nil {
			return err
		}
		if runs, err = dropRuns(tx, id); err != nil {
			return err
		}
		return tx.Delete(&models.ProblemSolution{}, id).Error
	})
	return runs, err
}

// DeleteAll removes the codes of a problem that is being deleted.
func DeleteAll(tx *gorm.DB, problemID uint) error {
	var ids []uint
	if err := tx.Model(&models.ProblemSolution{}).Where("problem_id = ?", problemID).Pluck("id", &ids).Error; err != nil || len(ids) == 0 {
		return err
	}
	if _, err := dropRuns(tx, ids...); err != nil {
		return err
	}
	return tx.Delete(&models.ProblemSolution{}, ids).Error
}

// Copy gives problem to the codes of problem from, without their runs.
func Copy(tx *gorm.DB, from, to uint) error {
	var codes []models.ProblemSolution
	if err := tx.Where("problem_id = ?", from).Order("id").Find(&codes).Error; err != nil || len(codes) == 0 {
		return err
	}
	for i := range codes {
		codes[i].ID, codes[i].ProblemID, codes[i].Version = 0, to, 1
	}
	return tx.Create(&codes).Error
}

func dropRuns(tx *gorm.DB, solutionIDs ...uint) ([]uint, error) {
	var runs []uint
	// The lock keeps a judge from adding tests in between.
	if err := tx.Clauses(lock).Model(&models.ProblemSolutionRun{}).Where("solution_id IN ?", solutionIDs).Pluck("id", &runs).Error; err != nil || len(runs) == 0 {
		return nil, err
	}
	if err := tx.Where("run_id IN ?", runs).Delete(&models.ProblemSolutionRunCase{}).Error; err != nil {
		return nil, err
	}
	return runs, tx.Delete(&models.ProblemSolutionRun{}, runs).Error
}

// Start makes a new run of each of the codes, or of all with no ids, in place of their
// last ones. Codes in a language that is not allowed are left out. The caller queues
// the started runs and takes the replaced ones from the judges.
func Start(p models.Problem, ids []uint) (started, replaced []uint, err error) {
	// Again after a deadlock: first runs of several problems at once lock the same gap.
	err = db.InTx(db.DB, func(tx *gorm.DB) error {
		started, replaced = nil, nil
		q := tx.Clauses(lock).Omit("source").Where("problem_id = ?", p.ID)
		if len(ids) > 0 {
			q = q.Where("id IN ?", ids)
		}
		var codes []models.ProblemSolution
		if err := q.Order("is_main DESC, id").Find(&codes).Error; err != nil {
			return err
		}
		if len(codes) == 0 {
			return ErrNotFound
		}
		now, err := look(tx, []models.Problem{p})
		if err != nil {
			return err
		}
		for _, s := range codes {
			if !now.allowed[pair{p.ID, s.LanguageID}] {
				continue
			}
			old, err := dropRuns(tx, s.ID)
			if err != nil {
				return err
			}
			replaced = append(replaced, old...)
			run := models.ProblemSolutionRun{SolutionID: s.ID, Status: "QU", Fingerprint: now.fingerprint(&p, s.LanguageID)}
			if err := tx.Create(&run).Error; err != nil {
				return err
			}
			started = append(started, run.ID)
		}
		if len(started) == 0 {
			return ErrLanguage
		}
		return nil
	})
	return started, replaced, err
}

type pair struct{ problem, language uint }

// Limits are what a language is judged with: its own, or those of the problem.
type Limits struct {
	Time   float64
	Memory uint // KB
}

// present is what runs are compared with.
type present struct {
	allowed map[pair]bool // languages that take text
	any     map[uint]bool // the problem allows languages, if only such as take files
	own     map[pair]Limits
	tests   map[string]string // by version and problem code, read when needed
	lost    map[string]bool   // by problem code: the judges do not have the tests as they are saved
}

func look(tx *gorm.DB, problems []models.Problem) (*present, error) {
	now := &present{map[pair]bool{}, map[uint]bool{}, map[pair]Limits{}, map[string]string{}, map[string]bool{}}
	ids := make([]uint, len(problems))
	for i, p := range problems {
		ids[i] = p.ID
	}
	var languages []struct {
		ProblemID, LanguageID uint
		FileOnly              bool
	}
	if err := tx.Table("judge_problem_allowed_languages a").Joins("JOIN judge_language l ON l.id = a.language_id").
		Select("a.problem_id, a.language_id, l.file_only").Where("a.problem_id IN ?", ids).Scan(&languages).Error; err != nil {
		return nil, err
	}
	for _, l := range languages {
		now.any[l.ProblemID] = true
		if !l.FileOnly {
			now.allowed[pair{l.ProblemID, l.LanguageID}] = true
		}
	}
	var own []models.LanguageLimit
	if err := tx.Where("problem_id IN ?", ids).Find(&own).Error; err != nil {
		return nil, err
	}
	for _, l := range own {
		now.own[pair{l.ProblemID, l.LanguageID}] = Limits{l.TimeLimit, uint(l.MemoryLimit)}
	}
	return now, nil
}

func (now *present) limits(p *models.Problem, language uint) Limits {
	if own, ok := now.own[pair{p.ID, language}]; ok {
		return own
	}
	return Limits{p.TimeLimit, p.MemoryLimit}
}

// fingerprint changes with everything a result depends on, except the code itself:
// Update takes the fingerprint away from the run when that changes.
func (now *present) fingerprint(p *models.Problem, language uint) string {
	return fingerprint2 + now.sum(p, language, fingerprint2, problemdata.Fingerprint)[:64-len(fingerprint2)]
}

// fingerprint2 starts the fingerprints that go by what files hold. Those from before
// have no such start and go by the time of writing.
const fingerprint2 = "2:"

func (now *present) sum(p *models.Problem, language uint, version string, read func(string) string) string {
	tests, ok := now.tests[version+p.Code]
	if !ok {
		tests = read(p.Code)
		now.tests[version+p.Code] = tests
	}
	l := now.limits(p, language)
	sum := sha256.Sum256(fmt.Appendf(nil, "%d %v %d %s", language, l.Time, l.Memory, tests))
	return hex.EncodeToString(sum[:])
}

// counts tells whether a run was made with what the problem is now.
func (now *present) counts(p *models.Problem, language uint, run *Run) bool {
	lost, ok := now.lost[p.Code]
	if !ok {
		lost = problemdata.SyncError(p.Code) != ""
		now.lost[p.Code] = lost
	}
	switch {
	case lost:
		return false
	case strings.HasPrefix(run.Fingerprint, fingerprint2):
		return run.Fingerprint == now.fingerprint(p, language)
	}
	return run.Fingerprint == now.sum(p, language, "", problemdata.OldFingerprint)
}

func (now *present) state(p *models.Problem, s *models.ProblemSolution, run *Run) string {
	switch {
	case !now.allowed[pair{p.ID, s.LanguageID}]:
		return StateLanguage
	case run == nil:
		return StateNew
	case run.FinishedAt == nil:
		return StateRunning
	case !now.counts(p, s.LanguageID, run):
		return StateOutdated
	case run.does(s.Expected):
		return StateOK
	}
	return StateFailed
}

// Run is a run with its tests.
type Run struct {
	models.ProblemSolutionRun
	Cases []models.ProblemSolutionRunCase
}

// Result is the worst result of a test; that of the whole run when it came to none.
func (r *Run) Result() string {
	if r.Status != "D" {
		return r.Status
	}
	if len(r.Cases) == 0 {
		return "IE" // a judge that ran nothing proves nothing
	}
	worst := "AC"
	for _, c := range r.Cases {
		if models.ResultOrder[c.Status] > models.ResultOrder[worst] {
			worst = c.Status
		}
	}
	return worst
}

// does tells whether the run did what was expected of the code.
func (r *Run) does(expected string) bool {
	result := r.Result()
	if expected == models.ExpectAccepted {
		return result == "AC"
	}
	return r.Status == "D" && slices.ContainsFunc(r.Cases, func(c models.ProblemSolutionRunCase) bool {
		if expected == models.ExpectSlow {
			return c.Status == "TLE"
		}
		return c.Status != "AC" && c.Status != "SC" && c.Status != "TLE"
	})
}

// Code is a code with its last run and how that stands.
type Code struct {
	models.ProblemSolution
	Language models.Language
	Limits   Limits
	State    string
	Run      *Run
}

// List gives the codes of a problem, the sample code first.
func List(p models.Problem) ([]Code, error) {
	var rows []models.ProblemSolution
	if err := db.DB.Where("problem_id = ?", p.ID).Order("is_main DESC, id").Find(&rows).Error; err != nil || len(rows) == 0 {
		return []Code{}, err
	}
	now, err := look(db.DB, []models.Problem{p})
	if err != nil {
		return nil, err
	}
	runs, err := lastRuns(rows)
	if err != nil {
		return nil, err
	}
	languageIDs := make([]uint, len(rows))
	for i, s := range rows {
		languageIDs[i] = s.LanguageID
	}
	var languages []models.Language
	if err := db.DB.Select("id", "key", "name").Where("id IN ?", languageIDs).Find(&languages).Error; err != nil {
		return nil, err
	}
	codes := make([]Code, len(rows))
	for i, s := range rows {
		codes[i] = Code{ProblemSolution: s, Limits: now.limits(&p, s.LanguageID), State: now.state(&p, &s, runs[s.ID]), Run: runs[s.ID]}
		for _, l := range languages {
			if l.ID == s.LanguageID {
				codes[i].Language = l
			}
		}
	}
	return codes, nil
}

// lastRuns are the runs of the codes, by the id of the code.
func lastRuns(codes []models.ProblemSolution) (map[uint]*Run, error) {
	ids := make([]uint, len(codes))
	for i, s := range codes {
		ids[i] = s.ID
	}
	var rows []models.ProblemSolutionRun
	if err := db.DB.Where("solution_id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	runs, byID, runIDs := map[uint]*Run{}, map[uint]*Run{}, []uint{}
	for _, row := range rows {
		run := &Run{ProblemSolutionRun: row}
		runs[row.SolutionID], byID[row.ID] = run, run
		runIDs = append(runIDs, row.ID)
	}
	if len(runIDs) == 0 {
		return runs, nil
	}
	var cases []models.ProblemSolutionRunCase
	if err := db.DB.Where("run_id IN ?", runIDs).Order("run_id, `case`").Find(&cases).Error; err != nil {
		return nil, err
	}
	for _, c := range cases {
		byID[c.RunID].Cases = append(byID[c.RunID].Cases, c)
	}
	return runs, nil
}

// SampleStates is the state of the sample code of each problem (with at least id, code
// and limits). "" for one that takes only files, which needs none.
func SampleStates(problems []models.Problem) (map[uint]string, error) {
	states := make(map[uint]string, len(problems))
	if len(problems) == 0 {
		return states, nil
	}
	now, err := look(db.DB, problems)
	if err != nil {
		return nil, err
	}
	takesText := map[uint]bool{}
	for of := range now.allowed {
		takesText[of.problem] = true
	}
	byID, ids := map[uint]*models.Problem{}, make([]uint, len(problems))
	for i := range problems {
		p := &problems[i]
		byID[p.ID], ids[i] = p, p.ID
		if takesText[p.ID] || !now.any[p.ID] {
			states[p.ID] = StateNone
		} else {
			states[p.ID] = ""
		}
	}
	var codes []models.ProblemSolution
	if err := db.DB.Omit("source").Where("problem_id IN ? AND is_main = ?", ids, true).Find(&codes).Error; err != nil || len(codes) == 0 {
		return states, err
	}
	runs, err := lastRuns(codes)
	if err != nil {
		return nil, err
	}
	for i := range codes {
		p := byID[codes[i].ProblemID]
		states[p.ID] = now.state(p, &codes[i], runs[codes[i].ID])
	}
	return states, nil
}

// FailedChecks names the check codes of a problem that did not do what is expected of them.
func FailedChecks(p models.Problem) ([]string, error) {
	failed := []string{}
	var codes []models.ProblemSolution
	if err := db.DB.Omit("source").Where("problem_id = ? AND is_main = ?", p.ID, false).Order("id").Find(&codes).Error; err != nil || len(codes) == 0 {
		return failed, err
	}
	now, err := look(db.DB, []models.Problem{p})
	if err != nil {
		return nil, err
	}
	runs, err := lastRuns(codes)
	if err != nil {
		return nil, err
	}
	for _, s := range codes {
		if now.state(&p, &s, runs[s.ID]) == StateFailed {
			failed = append(failed, s.Name)
		}
	}
	return failed, nil
}

// Judged is what a judge needs for a run.
type Judged struct {
	Problem  string // its code
	Language string // its key
	Source   string
	Limits   Limits
	By       uint // judge_profile.id
}

// ForJudge reads what run is judged with. gorm.ErrRecordNotFound: it was replaced.
func ForJudge(run uint) (Judged, error) {
	var r models.ProblemSolutionRun
	var s models.ProblemSolution
	var p models.Problem
	var l models.Language
	if err := db.DB.First(&r, run).Error; err != nil {
		return Judged{}, err
	}
	if err := db.DB.First(&s, r.SolutionID).Error; err != nil {
		return Judged{}, err
	}
	if err := db.DB.Select("id", "code", "time_limit", "memory_limit").First(&p, s.ProblemID).Error; err != nil {
		return Judged{}, err
	}
	if err := db.DB.Select("id", "key").First(&l, s.LanguageID).Error; err != nil {
		return Judged{}, err
	}
	now, err := look(db.DB, []models.Problem{p})
	return Judged{p.Code, l.Key, s.Source, now.limits(&p, l.ID), s.SavedByID}, err
}

// Finish stores how a run ended.
func Finish(tx *gorm.DB, run uint, status, message string) error {
	return tx.Model(&models.ProblemSolutionRun{}).Where("id = ?", run).
		Updates(map[string]any{"status": status, "error": message, "finished_at": time.Now()}).Error
}
