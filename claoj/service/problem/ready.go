package problem

import (
	"errors"
	"fmt"
	"strings"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// What a problem needs before it can be public.
const (
	MissingStatement = "statement"
	MissingLanguages = "languages"
	MissingTests     = "tests"
)

// NotReadyError refuses to publish a problem that nobody could solve.
type NotReadyError struct{ Missing []string }

func (e *NotReadyError) Error() string {
	return "the problem cannot be public yet; missing: " + strings.Join(e.Missing, ", ")
}

// Missing lists what the problem still needs, in the order of its form. languages is
// how many it allows. This is the one rule for publishing, submitting and showing it.
func Missing(p *models.Problem, languages int) []string {
	missing := []string{}
	if strings.TrimSpace(p.Description) == "" && p.PdfURL == "" {
		missing = append(missing, MissingStatement)
	}
	if languages == 0 {
		missing = append(missing, MissingLanguages)
	}
	if LacksTests(p) {
		missing = append(missing, MissingTests)
	}
	return missing
}

// LacksTests: the judges have nothing to run. Who manages the tests by hand answers
// for them.
func LacksTests(p *models.Problem) bool {
	return !p.IsManuallyManaged && !problemdata.HasTests(p.Code)
}

// Locked is why nobody can submit to the problem: MissingTests, MissingLanguages or "".
func Locked(p *models.Problem, languages int) string {
	switch {
	case LacksTests(p):
		return MissingTests
	case languages == 0:
		return MissingLanguages
	}
	return ""
}

// Missing lists what the problem of a detail page still needs.
func (p *ProblemProfile) Missing() []string {
	return Missing(&models.Problem{
		Code: p.Code, Description: p.Description, PdfURL: p.PdfURL, IsManuallyManaged: p.IsManuallyManaged,
	}, len(p.AllowedLangIDs))
}

// checkReady looks at problem id as the transaction leaves it. code is where its tests
// are now: a problem that is being renamed still has them under the old one.
func checkReady(tx *gorm.DB, id uint, code string) error {
	var p models.Problem
	if err := tx.Select("id", "code", "description", "pdf_url", "is_manually_managed").First(&p, id).Error; err != nil {
		return err
	}
	p.Code = code
	languages, err := allowedLanguages(tx, []uint{id})
	if err != nil {
		return err
	}
	if missing := Missing(&p, languages[id]); len(missing) > 0 {
		return &NotReadyError{missing}
	}
	return nil
}

// allowedLanguages counts the languages that each of the problems allows.
func allowedLanguages(tx *gorm.DB, ids []uint) (map[uint]int, error) {
	var rows []struct {
		ProblemID uint
		N         int
	}
	err := tx.Table("judge_problem_allowed_languages").Select("problem_id, COUNT(*) AS n").
		Where("problem_id IN ?", ids).Group("problem_id").Scan(&rows).Error
	counts := make(map[uint]int, len(rows))
	for _, r := range rows {
		counts[r.ProblemID] = r.N
	}
	return counts, err
}

// LanguageLimit is the own limit of one language. Both numbers nil: it has none (any more).
type LanguageLimit struct {
	LanguageID  uint     `json:"language_id"`
	TimeLimit   *float64 `json:"time_limit"`
	MemoryLimit *int     `json:"memory_limit"` // KB
}

// LanguageLimitError says for which language an own limit was refused.
type LanguageLimitError struct {
	LanguageID uint
	err        error
}

func (e *LanguageLimitError) Error() string {
	return fmt.Sprintf("own limit of language %d: %v", e.LanguageID, e.err)
}
func (e *LanguageLimitError) Unwrap() error { return e.err }

var errHalfLimit = fmt.Errorf("%w: an own limit needs both the time and the memory", ErrInvalidLimits)

// LanguageLimits are the own limits of a problem.
func LanguageLimits(id uint) ([]LanguageLimit, error) {
	var rows []models.LanguageLimit
	err := db.DB.Where("problem_id = ?", id).Order("language_id").Find(&rows).Error
	limits := make([]LanguageLimit, len(rows))
	for i := range rows {
		limits[i] = LanguageLimit{rows[i].LanguageID, &rows[i].TimeLimit, &rows[i].MemoryLimit}
	}
	return limits, err
}

// CopyLanguageLimits gives problem to the own limits of problem from.
func CopyLanguageLimits(tx *gorm.DB, from, to uint) error {
	var rows []models.LanguageLimit
	if err := tx.Where("problem_id = ?", from).Find(&rows).Error; err != nil || len(rows) == 0 {
		return err
	}
	for i := range rows {
		rows[i].ID, rows[i].ProblemID = 0, to
	}
	return tx.Omit(clause.Associations).Create(&rows).Error
}

// saveLanguageLimits stores the changed own limits of a problem. A stored number from
// before today's limits stays valid until it is changed.
func saveLanguageLimits(tx *gorm.DB, id uint, changes []LanguageLimit) error {
	for _, change := range changes {
		refuse := func(err error) error { return &LanguageLimitError{change.LanguageID, err} }
		of := tx.Where("problem_id = ? AND language_id = ?", id, change.LanguageID).Session(&gorm.Session{})
		if change.TimeLimit == nil && change.MemoryLimit == nil {
			if err := of.Delete(&models.LanguageLimit{}).Error; err != nil {
				return err
			}
			continue
		}
		if change.TimeLimit == nil || change.MemoryLimit == nil {
			return refuse(errHalfLimit)
		}
		limit := models.LanguageLimit{ProblemID: id, LanguageID: change.LanguageID}
		if err := of.First(&limit).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if *change.TimeLimit != limit.TimeLimit {
			if err := CheckTimeLimit(*change.TimeLimit); err != nil {
				return refuse(err)
			}
		}
		if *change.MemoryLimit != limit.MemoryLimit {
			if err := CheckMemoryLimit(int64(*change.MemoryLimit)); err != nil {
				return refuse(err)
			}
		}
		if limit.ID == 0 {
			var known int64
			if err := tx.Model(&models.Language{}).Where("id = ?", change.LanguageID).Count(&known).Error; err != nil {
				return err
			}
			if known == 0 {
				return refuse(fmt.Errorf("%w: unknown language", ErrInvalidLimits))
			}
		}
		limit.TimeLimit, limit.MemoryLimit = *change.TimeLimit, *change.MemoryLimit
		if err := tx.Omit("Problem", "Language").Save(&limit).Error; err != nil {
			return err
		}
	}
	return nil
}
