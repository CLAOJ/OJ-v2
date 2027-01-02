// Package problem provides problem management services.
package problem

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/contribution"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/CLAOJ/claoj/sanitization"
	"github.com/CLAOJ/claoj/service/relations"
	"github.com/CLAOJ/claoj/service/solution"
	"github.com/CLAOJ/claoj/storage"
	"gorm.io/gorm"
)

// ProblemProfile is the admin view of a problem. JSON is flat snake_case;
// the admin edit form and PdfTab read it directly.
type ProblemProfile struct {
	ID                             uint                `json:"id"`
	Code                           string              `json:"code"`
	Name                           string              `json:"name"`
	Source                         string              `json:"source"`
	Description                    string              `json:"description"`
	PdfURL                         string              `json:"pdf_url"`
	GroupID                        uint                `json:"group_id"`
	GroupName                      string              `json:"group_name"`
	TimeLimit                      float64             `json:"time_limit"`
	MemoryLimit                    uint                `json:"memory_limit"`
	ShortCircuit                   bool                `json:"short_circuit"`
	Points                         float64             `json:"points"`
	Partial                        bool                `json:"partial"`
	IsPublic                       bool                `json:"is_public"`
	IsManuallyManaged              bool                `json:"is_manually_managed"`
	Date                           *time.Time          `json:"date"`
	LicenseID                      *uint               `json:"license_id"`
	OgImage                        string              `json:"og_image"`
	Summary                        string              `json:"summary"`
	UserCount                      int                 `json:"user_count"`
	AcRate                         float64             `json:"ac_rate"`
	IsFullMarkup                   bool                `json:"is_full_markup"`
	SubmissionSourceVisibilityMode string              `json:"submission_source_visibility_mode"`
	TestcaseVisibilityMode         string              `json:"testcase_visibility_mode"`
	IsOrganizationPrivate          bool                `json:"is_organization_private"`
	SuggesterID                    *uint               `json:"suggester_id"`
	AuthorIDs                      []uint              `json:"author_ids"`
	CuratorIDs                     []uint              `json:"curator_ids"`
	TesterIDs                      []uint              `json:"tester_ids"`
	TypeIDs                        []uint              `json:"type_ids"`
	AllowedLangIDs                 []uint              `json:"allowed_lang_ids"`
	OrganizationIDs                []uint              `json:"organization_ids"`
	BannedUserIDs                  []uint              `json:"banned_user_ids"`
	Authors                        []relations.UserRef `json:"authors"`
	Curators                       []relations.UserRef `json:"curators"`
	Testers                        []relations.UserRef `json:"testers"`
	BannedUsers                    []relations.UserRef `json:"banned_users"`
}

// CreateProblemRequest holds the parameters for creating a problem.
type CreateProblemRequest struct {
	Code                           string
	Name                           string
	Description                    string
	Points                         float64
	Partial                        bool
	IsPublic                       bool
	TimeLimit                      float64
	MemoryLimit                    uint
	GroupID                        uint
	TypeIDs                        []uint
	AuthorIDs                      []uint
	CuratorIDs                     []uint
	TesterIDs                      []uint
	AllowedLangIDs                 []uint
	IsManuallyManaged              bool
	PdfURL                         string
	Source                         string
	Date                           *time.Time
	LicenseID                      *uint
	OgImage                        string
	Summary                        string
	IsFullMarkup                   bool
	SubmissionSourceVisibilityMode string
	TestcaseVisibilityMode         string
	IsOrganizationPrivate          bool
	OrganizationIDs                []uint
	BannedUserIDs                  []uint
	SuggesterID                    *uint
}

// UpdateProblemRequest holds the parameters for updating a problem.
// Pointer-to-slice fields are full replacement lists (nil = unchanged);
// the Add*/Remove* slices are the legacy incremental form.
type UpdateProblemRequest struct {
	LanguageLimits    []LanguageLimit // only the changed ones
	ProblemCode       string
	Code              *string // new code
	Name              *string
	Description       *string
	Points            *float64
	Partial           *bool
	IsPublic          *bool
	TimeLimit         *float64
	MemoryLimit       *uint
	IsManuallyManaged *bool
	PdfURL            *string
	GroupID           *uint
	AuthorIDs         *[]uint
	CuratorIDs        *[]uint
	TesterIDs         *[]uint
	TypeIDs           *[]uint
	AllowedLangIDs    *[]uint
	AddTypeIDs        []uint
	RemoveTypeIDs     []uint
	AddAuthorIDs      []uint
	RemoveAuthorIDs   []uint
	AddLangIDs        []uint
	RemoveLangIDs     []uint

	Source                         *string
	Date                           *time.Time
	LicenseID                      *uint
	OgImage                        *string
	Summary                        *string
	IsFullMarkup                   *bool
	SubmissionSourceVisibilityMode *string
	TestcaseVisibilityMode         *string
	IsOrganizationPrivate          *bool
	OrganizationIDs                *[]uint
	BannedUserIDs                  *[]uint
	SuggesterID                    *uint
	ClearDate                      bool
	ClearLicenseID                 bool
	ClearSuggesterID               bool
}

// DeleteProblemRequest holds the parameters for deleting a problem.
type DeleteProblemRequest struct {
	ProblemCode string
}

// CloneProblemRequest holds the parameters for cloning a problem.
type CloneProblemRequest struct {
	SourceCode string
	NewCode    string
	NewName    string
}

// GetProblemRequest holds the parameters for getting a problem.
type GetProblemRequest struct {
	ProblemCode string
}

// ListProblemsRequest holds the parameters for listing problems.
type ListProblemsRequest struct {
	Page     int
	PageSize int
	Search   string // code or name contains (literal)
	IsPublic *bool
	GroupID  uint
	Sort     string // whitelisted column name; empty = date
	Order    string // "asc" | "desc"; empty = desc
	Creator  string // author username (exact match)
	Year     int    // problem.date calendar year; 0 = any
	// Lacks is something of Missing, or LacksSample: only problems without it.
	Lacks string
	// OwnLimits: only problems where a language has limits of its own.
	OwnLimits bool
	// Scope narrows the rows (admin: only problems the caller may edit).
	Scope func(*gorm.DB) *gorm.DB
}

// ListProblemsResponse holds the response for listing problems.
type ListProblemsResponse struct {
	Problems []ProblemProfile
	Missing  map[uint][]string // what each of them still needs
	Total    int64
	Page     int
	PageSize int
}

// ProblemClarificationRequest holds the parameters for creating a problem clarification.
type ProblemClarificationRequest struct {
	ProblemCode string
	Description string
}

// ProblemDataRequest holds the parameters for problem data operations.
type ProblemDataRequest struct {
	ProblemCode string
}

// ProblemPdfRequest holds the parameters for PDF operations.
type ProblemPdfRequest struct {
	ProblemCode string
	PdfURL      string
}

// ProblemService provides problem management operations.
type ProblemService struct{}

// NewProblemService creates a new ProblemService instance.
func NewProblemService() *ProblemService {
	return &ProblemService{}
}

// ListProblems retrieves a paginated list of problems.
func (s *ProblemService) ListProblems(req ListProblemsRequest) (*ListProblemsResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	var problems []struct {
		models.Problem
		GroupName string `gorm:"column:group_name"`
	}

	filter := func(q *gorm.DB) *gorm.DB {
		if req.Scope != nil {
			q = req.Scope(q)
		}
		if req.Search != "" {
			p := db.ContainsPattern(req.Search)
			q = q.Where("(judge_problem.code LIKE ? ESCAPE '!' OR judge_problem.name LIKE ? ESCAPE '!')", p, p)
		}
		if req.IsPublic != nil {
			q = q.Where("judge_problem.is_public = ?", *req.IsPublic)
		}
		if req.GroupID != 0 {
			q = q.Where("judge_problem.group_id = ?", req.GroupID)
		}
		if req.Creator != "" {
			q = q.Where(`judge_problem.id IN (
				SELECT judge_problem_authors.problem_id FROM judge_problem_authors
				JOIN judge_profile ON judge_profile.id = judge_problem_authors.profile_id
				JOIN auth_user ON auth_user.id = judge_profile.user_id
				WHERE auth_user.username = ?)`, req.Creator)
		}
		if req.Year != 0 {
			start := time.Date(req.Year, 1, 1, 0, 0, 0, 0, time.UTC)
			q = q.Where("judge_problem.date >= ? AND judge_problem.date < ?", start, start.AddDate(1, 0, 0))
		}
		if req.OwnLimits {
			q = q.Where("EXISTS (SELECT 1 FROM judge_languagelimit l WHERE l.problem_id = judge_problem.id)")
		}
		return q
	}
	if req.Lacks != "" {
		ids, err := lacking(filter(db.DB.Table("judge_problem")), req.Lacks)
		if err != nil {
			return nil, err
		}
		filter = func(q *gorm.DB) *gorm.DB { return q.Where("judge_problem.id IN ?", ids) }
	}

	// Whitelisted sort columns: an unknown name or order falls back to the default.
	sortCol := problemSortColumns[req.Sort]
	if sortCol == "" {
		sortCol = problemSortColumns["date"]
	}
	dir := "DESC"
	if strings.EqualFold(req.Order, "asc") {
		dir = "ASC"
	}

	order := fmt.Sprintf("%s %s, judge_problem.id %s", sortCol, dir, dir)
	if sortCol == problemSortColumns["date"] && dir == "DESC" {
		// A new problem has no date yet; its author looks for it at the top.
		order = "judge_problem.date IS NULL DESC, " + order
	}

	var total int64
	if err := filter(db.DB.Table("judge_problem")).Count(&total).Error; err != nil {
		return nil, err
	}

	if err := filter(db.DB.Table("judge_problem").
		Joins("LEFT JOIN judge_problemgroup ON judge_problemgroup.id = judge_problem.group_id").
		Select("judge_problem.*, judge_problemgroup.name as group_name")).
		Order(order).
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Scan(&problems).Error; err != nil {
		return nil, err
	}

	result := make([]ProblemProfile, len(problems))
	shown := make([]models.Problem, len(problems))
	for i, p := range problems {
		result[i], shown[i] = problemToProfile(p.Problem, p.GroupName), p.Problem
	}
	missing, err := MissingOf(shown)
	if err != nil {
		return nil, err
	}
	authors, err := problemAuthorRefs(result)
	if err != nil {
		return nil, err
	}
	for i := range result {
		result[i].Authors = authors[result[i].ID]
	}

	return &ListProblemsResponse{
		Problems: result,
		Missing:  missing,
		Total:    total,
		Page:     req.Page,
		PageSize: req.PageSize,
	}, nil
}

// GetProblem retrieves a problem by code with full details.
func (s *ProblemService) GetProblem(req GetProblemRequest) (*ProblemProfile, error) {
	var problem models.Problem
	if err := db.DB.Preload("Group").
		Preload("Types").
		Preload("Authors.User").
		Preload("Curators.User").
		Preload("Testers.User").
		Preload("AllowedLangs").
		Preload("Organizations").
		Preload("BannedUsers.User").
		Where("code = ?", req.ProblemCode).First(&problem).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrProblemNotFound
		}
		return nil, err
	}

	profile := problemToProfile(problem, problem.Group.Name)
	return &profile, nil
}

// CreateProblem creates a new problem.
func (s *ProblemService) CreateProblem(req CreateProblemRequest) (*ProblemProfile, error) {
	srcMode, tcMode, err := visibilityModes(req.SubmissionSourceVisibilityMode, req.TestcaseVisibilityMode)
	if err != nil {
		return nil, err
	}
	if err := cmp.Or(CheckCode(req.Code), CheckName(req.Name)); err != nil {
		return nil, err
	}
	if err := checkLength(req.Source, maxSource, ErrSourceTooLong); err != nil {
		return nil, err
	}
	if err := checkLength(req.OgImage, maxOgImage, ErrOgImageLong); err != nil {
		return nil, err
	}
	if req.PdfURL != "" && !storage.ValidPDFURL(req.PdfURL) {
		return nil, ErrInvalidPdfURL
	}
	if err := cmp.Or(CheckTimeLimit(req.TimeLimit), CheckMemoryLimit(int64(req.MemoryLimit)), checkPoints(req.Points)); err != nil {
		return nil, err
	}
	// The code column collation is case-insensitive, so "Test" collides with "test".
	var taken int64
	if err := db.DB.Model(&models.Problem{}).Where("code = ?", req.Code).Count(&taken).Error; err != nil {
		return nil, err
	}
	if taken > 0 {
		return nil, ErrProblemCodeExists
	}

	problem := models.Problem{
		Code:                           req.Code,
		Name:                           sanitization.SanitizeTitle(req.Name),
		Description:                    sanitization.SanitizeProblemContent(req.Description),
		Points:                         req.Points,
		Partial:                        req.Partial,
		IsPublic:                       req.IsPublic,
		TimeLimit:                      req.TimeLimit,
		MemoryLimit:                    req.MemoryLimit,
		GroupID:                        req.GroupID,
		IsManuallyManaged:              req.IsManuallyManaged,
		PdfURL:                         req.PdfURL,
		Source:                         req.Source,
		Date:                           req.Date,
		LicenseID:                      req.LicenseID,
		OgImage:                        req.OgImage,
		Summary:                        req.Summary,
		ShortCircuit:                   !req.Partial, // v1 derives it; never client input
		IsFullMarkup:                   req.IsFullMarkup,
		SubmissionSourceVisibilityMode: srcMode,
		TestcaseVisibilityMode:         tcMode,
		IsOrganizationPrivate:          req.IsOrganizationPrivate,
		SuggesterID:                    req.SuggesterID,
	}

	// Insert and relations in one transaction so a rejected relation id
	// cannot leave an orphan problem row.
	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := checkLicenseExists(tx, req.LicenseID); err != nil {
			return err
		}
		if err := checkSuggesterExists(tx, req.SuggesterID); err != nil {
			return err
		}
		// No group chosen: fall back to the general practice group.
		groupQ := tx.Model(&models.ProblemGroup{}).Where("id = ?", req.GroupID)
		if req.GroupID == 0 {
			groupQ = tx.Model(&models.ProblemGroup{}).Where("name = ? OR full_name = ?", DefaultGroupName, DefaultGroupName)
		}
		var group models.ProblemGroup
		if err := groupQ.First(&group).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return ErrInvalidGroup
			}
			return err
		}
		problem.GroupID = group.ID
		if err := tx.Create(&problem).Error; err != nil {
			return err
		}
		if len(req.TypeIDs) > 0 {
			var types []models.ProblemType
			tx.Where("id IN ?", req.TypeIDs).Find(&types)
			tx.Model(&problem).Association("Types").Append(&types)
		}
		if err := ensureProblemType(tx, &problem); err != nil {
			return err
		}
		if len(req.AllowedLangIDs) > 0 {
			var langs []models.Language
			tx.Where("id IN ?", req.AllowedLangIDs).Find(&langs)
			tx.Model(&problem).Association("AllowedLangs").Append(&langs)
		}
		if err := relations.Sync[models.Profile](tx, &problem, "Authors", fullList(req.AuthorIDs), nil, nil); err != nil {
			return err
		}
		if err := relations.Sync[models.Profile](tx, &problem, "Curators", fullList(req.CuratorIDs), nil, nil); err != nil {
			return err
		}
		if err := relations.Sync[models.Profile](tx, &problem, "Testers", fullList(req.TesterIDs), nil, nil); err != nil {
			return err
		}
		if err := relations.Sync[models.Organization](tx, &problem, "Organizations", fullList(req.OrganizationIDs), nil, nil); err != nil {
			return err
		}
		if err := models.KeepVisibility(tx, models.ClosedProblem, problem.ID, models.ItemVisibility{}); err != nil {
			return err
		}
		if err := relations.Sync[models.Profile](tx, &problem, "BannedUsers", fullList(req.BannedUserIDs), nil, nil); err != nil {
			return err
		}
		if req.IsPublic {
			return checkReady(tx, problem.ID, problem.Code)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	refreshContribution(problem.ID, nil)

	return s.GetProblem(GetProblemRequest{ProblemCode: problem.Code})
}

// UpdateProblem updates an existing problem in one transaction.
func (s *ProblemService) UpdateProblem(req UpdateProblemRequest) (*ProblemProfile, error) {
	var problem models.Problem
	if err := db.DB.Where("code = ?", req.ProblemCode).First(&problem).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrProblemNotFound
		}
		return nil, err
	}

	updates := make(map[string]interface{})
	oldCode := problem.Code
	renaming := req.Code != nil && *req.Code != oldCode
	// One that is public already may stay unfinished: its other fields can still be saved.
	publishing := req.IsPublic != nil && *req.IsPublic && !problem.IsPublic
	if renaming {
		if err := checkNewCode(problem.ID, *req.Code); err != nil {
			return nil, err
		}
		updates["code"] = *req.Code
	}
	if req.Name != nil {
		if err := CheckName(*req.Name); err != nil {
			return nil, err
		}
		updates["name"] = sanitization.SanitizeTitle(*req.Name)
	}
	if req.Description != nil {
		updates["description"] = sanitization.SanitizeProblemContent(*req.Description)
	}
	// A stored value from before these limits stays valid until it is changed.
	if req.Points != nil {
		if *req.Points != problem.Points {
			if err := checkPoints(*req.Points); err != nil {
				return nil, err
			}
		}
		updates["points"] = *req.Points
	}
	if req.Partial != nil {
		updates["partial"] = *req.Partial
		updates["short_circuit"] = !*req.Partial // v1 derives it (Problem.save)
	}
	if req.IsPublic != nil {
		updates["is_public"] = *req.IsPublic
	}
	if req.TimeLimit != nil {
		if *req.TimeLimit != problem.TimeLimit {
			if err := CheckTimeLimit(*req.TimeLimit); err != nil {
				return nil, err
			}
		}
		updates["time_limit"] = *req.TimeLimit
	}
	if req.MemoryLimit != nil {
		if *req.MemoryLimit != problem.MemoryLimit {
			if err := CheckMemoryLimit(int64(*req.MemoryLimit)); err != nil {
				return nil, err
			}
		}
		updates["memory_limit"] = *req.MemoryLimit
	}
	if req.IsManuallyManaged != nil {
		updates["is_manually_managed"] = *req.IsManuallyManaged
	}
	if req.PdfURL != nil {
		// The admin form resends the stored value, so only a change is checked.
		if *req.PdfURL != "" && *req.PdfURL != problem.PdfURL && !storage.ValidPDFURL(*req.PdfURL) {
			return nil, ErrInvalidPdfURL
		}
		if *req.PdfURL == "" && problem.PdfURL != "" {
			text := problem.Description
			if req.Description != nil {
				text = *req.Description
			}
			if strings.TrimSpace(text) == "" {
				return nil, ErrStatementMissing
			}
		}
		updates["pdf_url"] = *req.PdfURL
	}
	if req.GroupID != nil {
		var count int64
		if err := db.DB.Model(&models.ProblemGroup{}).Where("id = ?", *req.GroupID).Count(&count).Error; err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, ErrInvalidGroup
		}
		updates["group_id"] = *req.GroupID
	}
	if req.Source != nil {
		if err := checkLength(*req.Source, maxSource, ErrSourceTooLong); err != nil {
			return nil, err
		}
		updates["source"] = *req.Source
	}
	if req.ClearDate {
		updates["date"] = nil
	} else if req.Date != nil {
		updates["date"] = *req.Date
	}
	if req.ClearLicenseID {
		updates["license_id"] = nil
	} else if req.LicenseID != nil {
		if err := checkLicenseExists(db.DB, req.LicenseID); err != nil {
			return nil, err
		}
		updates["license_id"] = *req.LicenseID
	}
	if req.OgImage != nil {
		if err := checkLength(*req.OgImage, maxOgImage, ErrOgImageLong); err != nil {
			return nil, err
		}
		updates["og_image"] = *req.OgImage
	}
	if req.Summary != nil {
		updates["summary"] = *req.Summary
	}
	if req.IsFullMarkup != nil {
		updates["is_full_markup"] = *req.IsFullMarkup
	}
	if req.IsOrganizationPrivate != nil {
		updates["is_organization_private"] = *req.IsOrganizationPrivate
	}
	if req.ClearSuggesterID {
		updates["suggester_id"] = nil
	} else if req.SuggesterID != nil {
		if err := checkSuggesterExists(db.DB, req.SuggesterID); err != nil {
			return nil, err
		}
		updates["suggester_id"] = *req.SuggesterID
	}
	if req.SubmissionSourceVisibilityMode != nil || req.TestcaseVisibilityMode != nil {
		var src, tc string
		if req.SubmissionSourceVisibilityMode != nil {
			src = *req.SubmissionSourceVisibilityMode
		}
		if req.TestcaseVisibilityMode != nil {
			tc = *req.TestcaseVisibilityMode
		}
		src, tc, err := visibilityModes(src, tc)
		if err != nil {
			return nil, err
		}
		if req.SubmissionSourceVisibilityMode != nil {
			updates["submission_source_visibility_mode"] = src
		}
		if req.TestcaseVisibilityMode != nil {
			updates["testcase_visibility_mode"] = tc
		}
	}

	// The bucket names a v2 statement by code: copy it now, drop the old one at
	// the end.
	var oldPDF, newPDF string
	pdfURL := problem.PdfURL
	if req.PdfURL != nil {
		pdfURL = *req.PdfURL
	}
	if renaming && pdfURL != "" && !strings.HasPrefix(pdfURL, "/") {
		oldPDF, newPDF = storage.PDFKey(pdfURL, oldCode), storage.PDFKey(pdfURL, *req.Code)
		if err := storage.CopyPDF(context.Background(), oldPDF, newPDF); err != nil {
			return nil, fmt.Errorf("copy statement: %w", err)
		}
	}

	before := contributors(problem.ID)
	moved := false
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		seenBy, err := models.VisibilityOf(tx, models.ClosedProblem, problem.ID)
		if err != nil {
			return err
		}
		if len(updates) > 0 {
			if err := tx.Model(&problem).Updates(updates).Error; err != nil {
				return err
			}
		}
		// Published once, it is no longer its suggester's draft, even if hidden again.
		if req.IsPublic != nil && *req.IsPublic {
			if err := models.EndDraft(tx, models.SuggestProblem, problem.ID); err != nil {
				return err
			}
		}
		if renaming {
			if err := renameReferences(tx, problem.ID, oldCode, *req.Code); err != nil {
				return err
			}
		}

		if err := relations.Sync[models.ProblemType](tx, &problem, "Types", req.TypeIDs, req.AddTypeIDs, req.RemoveTypeIDs); err != nil {
			return err
		}
		if err := ensureProblemType(tx, &problem); err != nil {
			return err
		}
		if err := relations.Sync[models.Profile](tx, &problem, "Authors", req.AuthorIDs, req.AddAuthorIDs, req.RemoveAuthorIDs); err != nil {
			return err
		}
		if err := relations.Sync[models.Profile](tx, &problem, "Curators", req.CuratorIDs, nil, nil); err != nil {
			return err
		}
		if err := relations.Sync[models.Profile](tx, &problem, "Testers", req.TesterIDs, nil, nil); err != nil {
			return err
		}
		if err := relations.Sync[models.Organization](tx, &problem, "Organizations", req.OrganizationIDs, nil, nil); err != nil {
			return err
		}
		if err := models.KeepVisibility(tx, models.ClosedProblem, problem.ID, seenBy); err != nil {
			return err
		}
		if err := relations.Sync[models.Profile](tx, &problem, "BannedUsers", req.BannedUserIDs, nil, nil); err != nil {
			return err
		}
		if err := relations.Sync[models.Language](tx, &problem, "AllowedLangs", req.AllowedLangIDs, req.AddLangIDs, req.RemoveLangIDs); err != nil {
			return err
		}
		if err := saveLanguageLimits(tx, problem.ID, req.LanguageLimits); err != nil {
			return err
		}
		if publishing {
			if err := checkReady(tx, problem.ID, oldCode); err != nil {
				return err
			}
		}
		if !renaming {
			return nil
		}
		// Last, so that only a failed commit has to move the files back.
		if err := problemdata.Rename(oldCode, *req.Code); err != nil {
			if errors.Is(err, os.ErrExist) {
				return ErrCodeFilesExist
			}
			return err
		}
		moved = true
		return nil
	})
	if err != nil {
		if moved {
			if undoErr := problemdata.Rename(*req.Code, oldCode); undoErr != nil {
				log.Printf("problem %s: files stay under %s: %v", oldCode, *req.Code, undoErr)
			}
		}
		if newPDF != "" {
			_ = storage.DeletePDF(context.Background(), newPDF)
		}
		return nil, err
	}
	if oldPDF != "" {
		_ = storage.DeletePDF(context.Background(), oldPDF)
	}

	refreshContribution(problem.ID, before)

	return s.GetProblem(GetProblemRequest{ProblemCode: problem.Code})
}

// contributors lists who earns contribution points through a problem.
func contributors(id uint) []uint {
	ids, err := contribution.ProblemPeople(db.DB, id)
	if err != nil {
		log.Printf("problem %d: people for contribution points: %v", id, err)
	}
	return ids
}

// refreshContribution recalculates the people on a saved problem, and those who
// were on it before.
func refreshContribution(id uint, before []uint) {
	contribution.Refresh(db.DB, append(before, contributors(id)...)...)
}

// problemM2MTables are the join tables GORM creates for Problem's
// many2many fields (see models.Problem). They hold a problem_id column and
// are cleared before the problem row itself.
var problemM2MTables = []string{
	"judge_problem_allowed_languages",
	"judge_problem_authors",
	"judge_problem_banned_users",
	"judge_problem_curators",
	"judge_problem_organizations",
	"judge_problem_testers",
	"judge_problem_types",
	"judge_judge_problems",
}

// newCodeRe is what a new code may look like: it names a URL, the judges'
// problem directory and the plagiarism report folder.
var newCodeRe = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

// CheckCode refuses a code that a problem may not get (any more).
func CheckCode(code string) error {
	if len(code) > models.MaxPageCode || !newCodeRe.MatchString(code) {
		return ErrInvalidCode
	}
	return nil
}

// CheckUnusedCode refuses a code that is no plain folder name, or under which the
// tests of a deleted problem are still stored: a new problem would show them.
func CheckUnusedCode(code string) error {
	if err := CheckCode(code); err != nil {
		return err
	}
	var taken int64
	if err := db.DB.Model(&models.Problem{}).Where("code = ?", code).Count(&taken).Error; err != nil {
		return err
	}
	if taken > 0 {
		return ErrProblemCodeExists
	}
	exists, err := problemdata.Exists(code)
	if err == nil && exists {
		return ErrCodeFilesExist
	}
	return err
}

// checkNewCode says whether problem id can take the code now. Queued
// submissions carry the old code to the judge, so they have to finish first.
func checkNewCode(id uint, code string) error {
	if err := CheckCode(code); err != nil {
		return err
	}
	var n int64
	if err := db.DB.Model(&models.Problem{}).Where("code = ? AND id <> ?", code, id).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return ErrProblemCodeExists
	}
	if err := db.DB.Model(&models.Submission{}).
		Where("problem_id = ? AND status IN ?", id, []string{"QU", "P", "G"}).Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return ErrProblemJudging
	}
	return nil
}

// renameReferences updates the rows that name a problem by its code.
func renameReferences(tx *gorm.DB, id uint, old, code string) error {
	for _, prefix := range []string{"p:", "s:"} { // statement and editorial comments
		if err := models.MoveCommentPage(tx, prefix+old, prefix+code); err != nil {
			return err
		}
	}
	var pd models.ProblemData
	if err := tx.Where("problem_id = ?", id).Limit(1).Find(&pd).Error; err != nil || pd.ID == 0 {
		return err
	}
	files := map[string]any{}
	for column, path := range map[string]string{
		"zipfile": pd.Zipfile, "generator": pd.Generator, "custom_checker": pd.CustomChecker,
		"custom_grader": pd.CustomGrader, "custom_header": pd.CustomHeader,
	} {
		if name, ok := strings.CutPrefix(path, old+"/"); ok {
			files[column] = code + "/" + name
		}
	}
	if len(files) == 0 {
		return nil
	}
	return tx.Model(&pd).Updates(files).Error
}

// DeleteProblem hard-deletes a problem and everything that only exists for
// it. A problem with submissions or with contest membership is refused with
// *ProblemInUseError: those rows are RESTRICT foreign keys, and hiding the
// problem is what the admin wants in that case anyway.
func (s *ProblemService) DeleteProblem(req DeleteProblemRequest) error {
	var problem models.Problem
	if err := db.DB.Where("code = ?", req.ProblemCode).First(&problem).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrProblemNotFound
		}
		return err
	}

	// Count first, outside the transaction: a refusal must change nothing.
	var submissions, contests int64
	if err := db.DB.Model(&models.Submission{}).Where("problem_id = ?", problem.ID).Count(&submissions).Error; err != nil {
		return err
	}
	if err := db.DB.Model(&models.ContestProblem{}).Where("problem_id = ?", problem.ID).Count(&contests).Error; err != nil {
		return err
	}
	if submissions > 0 || contests > 0 {
		return &ProblemInUseError{Submissions: submissions, Contests: contests}
	}

	return db.DB.Transaction(func(tx *gorm.DB) error {
		id, code := problem.ID, problem.Code

		// Test cases hang off judge_problemdata (dataset_id), so they go
		// before it. ponytail: the test-data zip and case files are left in
		// storage; v2 does not own judge-local paths and orphans are harmless.
		if err := tx.Where("dataset_id = ?", id).Delete(&models.ProblemTestCase{}).Error; err != nil {
			return err
		}

		// judge_solution_authors points at the solutions cleared below.
		// Read first: MariaDB 10 scans the whole table for a DELETE with a subquery.
		var solutions []uint
		err := tx.Model(&models.Solution{}).Where("problem_id = ?", id).Pluck("id", &solutions).Error
		if err == nil && len(solutions) > 0 {
			err = tx.Exec("DELETE FROM judge_solution_authors WHERE solution_id IN ?", solutions).Error
		}
		if err != nil {
			return err
		}
		for _, model := range []any{
			&models.ProblemTranslation{},
			&models.ProblemClarification{},
			&models.LanguageLimit{},
			&models.ContestMoss{},
			&models.PlagiarismResult{},
			&models.PlagiarismAIReference{},
			&models.Solution{},
			&models.ProblemData{},
			&models.LessonProblem{},
			&models.ExamProblem{},
		} {
			if err := tx.Where("problem_id = ?", id).Delete(model).Error; err != nil {
				return err
			}
		}

		if err := solution.DeleteAll(tx, id); err != nil {
			return err
		}

		// judge_problempointsvote is v1's point-vote table; it has no model
		// (v2 never had voting), so it needs raw SQL.
		if err := tx.Exec("DELETE FROM judge_problempointsvote WHERE problem_id = ?", id).Error; err != nil {
			return err
		}
		for _, table := range problemM2MTables {
			if err := tx.Exec("DELETE FROM "+table+" WHERE problem_id = ?", id).Error; err != nil {
				return err
			}
		}

		if err := models.EndDraft(tx, models.SuggestProblem, id); err != nil {
			return err
		}

		// Comments and their locks are keyed by page, not by foreign key:
		// "p:<code>" for the problem page, "s:<code>" for its editorial.
		if err := models.DeleteCommentPages(tx, "p:"+code, "s:"+code); err != nil {
			return err
		}

		return tx.Where("id = ?", id).Delete(&models.Problem{}).Error
	})
}

// CloneProblem creates a copy of an existing problem.
func (s *ProblemService) CloneProblem(req CloneProblemRequest) (*ProblemProfile, error) {
	// Get source problem
	var sourceProblem models.Problem
	if err := db.DB.Where("code = ?", req.SourceCode).First(&sourceProblem).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrProblemNotFound
		}
		return nil, err
	}

	// Check if new code already exists
	var existing models.Problem
	if err := db.DB.Where("code = ?", req.NewCode).First(&existing).Error; err == nil {
		return nil, ErrProblemCodeExists
	}

	// Create new problem
	newProblem := models.Problem{
		Code:                           req.NewCode,
		Name:                           sanitization.SanitizeTitle(req.NewName),
		Description:                    sourceProblem.Description,
		Points:                         sourceProblem.Points,
		Partial:                        sourceProblem.Partial,
		IsPublic:                       false, // Start as hidden
		TimeLimit:                      sourceProblem.TimeLimit,
		MemoryLimit:                    sourceProblem.MemoryLimit,
		GroupID:                        sourceProblem.GroupID,
		ShortCircuit:                   sourceProblem.ShortCircuit,
		IsManuallyManaged:              sourceProblem.IsManuallyManaged,
		LicenseID:                      sourceProblem.LicenseID,
		OgImage:                        sourceProblem.OgImage,
		Summary:                        sourceProblem.Summary,
		IsFullMarkup:                   sourceProblem.IsFullMarkup,
		SubmissionSourceVisibilityMode: sourceProblem.SubmissionSourceVisibilityMode,
		TestcaseVisibilityMode:         sourceProblem.TestcaseVisibilityMode,
		IsOrganizationPrivate:          sourceProblem.IsOrganizationPrivate,
	}

	if err := db.DB.Create(&newProblem).Error; err != nil {
		return nil, err
	}

	// Copy authors, types, allowed langs
	copyProblemAssociations(db.DB, sourceProblem.ID, newProblem.ID)

	// Reload with relations
	db.DB.Preload("Group").Preload("Types").Preload("Authors").First(&newProblem, newProblem.ID)

	groupName := newProblem.Group.Name
	profile := problemToProfile(newProblem, groupName)
	return &profile, nil
}

// CreateClarification creates a new problem clarification.
func (s *ProblemService) CreateClarification(problemCode, description string) error {
	var problem models.Problem
	if err := db.DB.Where("code = ?", problemCode).First(&problem).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrProblemNotFound
		}
		return err
	}

	clarification := models.ProblemClarification{
		ProblemID:   problem.ID,
		Description: sanitization.SanitizeProblemContent(description),
		Date:        time.Now(),
	}

	return db.DB.Create(&clarification).Error
}

// DeleteClarification deletes a problem clarification.
func (s *ProblemService) DeleteClarification(clarificationID uint) error {
	var clarification models.ProblemClarification
	if err := db.DB.First(&clarification, clarificationID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrClarificationNotFound
		}
		return err
	}

	return db.DB.Delete(&clarification).Error
}

// UpdatePdfURL updates the PDF URL for a problem.
func (s *ProblemService) UpdatePdfURL(problemCode, pdfURL string) error {
	var problem models.Problem
	if err := db.DB.Where("code = ?", problemCode).First(&problem).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrProblemNotFound
		}
		return err
	}

	return db.DB.Model(&problem).Update("pdf_url", pdfURL).Error
}

// ClearPdfURL clears the PDF URL for a problem.
func (s *ProblemService) ClearPdfURL(problemCode string) error {
	var problem models.Problem
	if err := db.DB.Where("code = ?", problemCode).First(&problem).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrProblemNotFound
		}
		return err
	}

	return db.DB.Model(&problem).Update("pdf_url", "").Error
}

// Helper functions

// problemSortColumns is the sort= whitelist; user input never reaches SQL.
var problemSortColumns = map[string]string{
	"code":       "judge_problem.code",
	"name":       "judge_problem.name",
	"points":     "judge_problem.points",
	"date":       "judge_problem.date",
	"ac_rate":    "judge_problem.ac_rate",
	"user_count": "judge_problem.user_count",
}

// problemAuthorRefs batches the authors of a page of problems into one query.
func problemAuthorRefs(profiles []ProblemProfile) (map[uint][]relations.UserRef, error) {
	refs := make(map[uint][]relations.UserRef, len(profiles))
	ids := make([]uint, len(profiles))
	for i, p := range profiles {
		ids[i] = p.ID
		refs[p.ID] = []relations.UserRef{}
	}
	if len(ids) == 0 {
		return refs, nil
	}

	var rows []struct {
		ProblemID uint
		ID        uint
		Username  string
	}
	err := db.DB.Table("judge_problem_authors").
		Joins("JOIN judge_profile ON judge_profile.id = judge_problem_authors.profile_id").
		Joins("JOIN auth_user ON auth_user.id = judge_profile.user_id").
		Select("judge_problem_authors.problem_id, judge_profile.id, auth_user.username").
		Where("judge_problem_authors.problem_id IN ?", ids).
		Order("auth_user.username").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		refs[r.ProblemID] = append(refs[r.ProblemID], relations.UserRef{ID: r.ID, Username: r.Username})
	}
	return refs, nil
}

func problemToProfile(p models.Problem, groupName string) ProblemProfile {
	authorIDs := getProfileIDs(p.Authors)
	curatorIDs := getProfileIDs(p.Curators)
	testerIDs := getProfileIDs(p.Testers)
	typeIDs := getTypeIDs(p.Types)
	langIDs := getLangIDs(p.AllowedLangs)
	orgIDs := getOrgIDs(p.Organizations)
	bannedIDs := getProfileIDs(p.BannedUsers)

	return ProblemProfile{
		ID:                             p.ID,
		Code:                           p.Code,
		Name:                           p.Name,
		Source:                         p.Source,
		Description:                    p.Description,
		PdfURL:                         p.PdfURL,
		GroupID:                        p.GroupID,
		GroupName:                      groupName,
		TimeLimit:                      p.TimeLimit,
		MemoryLimit:                    p.MemoryLimit,
		ShortCircuit:                   p.ShortCircuit,
		Points:                         p.Points,
		Partial:                        p.Partial,
		IsPublic:                       p.IsPublic,
		IsManuallyManaged:              p.IsManuallyManaged,
		Date:                           p.Date,
		LicenseID:                      p.LicenseID,
		OgImage:                        p.OgImage,
		Summary:                        p.Summary,
		UserCount:                      p.UserCount,
		AcRate:                         p.AcRate,
		IsFullMarkup:                   p.IsFullMarkup,
		SubmissionSourceVisibilityMode: p.SubmissionSourceVisibilityMode,
		TestcaseVisibilityMode:         p.TestcaseVisibilityMode,
		IsOrganizationPrivate:          p.IsOrganizationPrivate,
		SuggesterID:                    p.SuggesterID,
		AuthorIDs:                      authorIDs,
		CuratorIDs:                     curatorIDs,
		TesterIDs:                      testerIDs,
		Authors:                        relations.UserRefs(p.Authors),
		Curators:                       relations.UserRefs(p.Curators),
		Testers:                        relations.UserRefs(p.Testers),
		TypeIDs:                        typeIDs,
		AllowedLangIDs:                 langIDs,
		OrganizationIDs:                orgIDs,
		BannedUserIDs:                  bannedIDs,
		BannedUsers:                    relations.UserRefs(p.BannedUsers),
	}
}

// visibilityModes maps v1's single-char visibility codes
// (OJ/judge/models/problem.py) and rejects anything v1 would reject.
// An empty string means "model default".
func visibilityModes(src, tc string) (string, string, error) {
	if src == "" {
		src = models.SubmissionSourceAccessFollow
	}
	if tc == "" {
		tc = models.ProblemTestcaseAccessOutContest
	}
	switch src {
	case models.SubmissionSourceAccessAlways, models.SubmissionSourceAccessSolved,
		models.SubmissionSourceAccessOnlyOwn, models.SubmissionSourceAccessFollow:
	default:
		return "", "", fmt.Errorf("%w: submission_source_visibility_mode %q", ErrInvalidVisibilityMode, src)
	}
	switch tc {
	case models.ProblemTestcaseAccessAlways, models.ProblemTestcaseAccessOutContest, models.ProblemTestcaseAccessAuthorOnly:
	default:
		return "", "", fmt.Errorf("%w: testcase_visibility_mode %q", ErrInvalidVisibilityMode, tc)
	}
	return src, tc, nil
}

// checkLicenseExists rejects a license id with no row (nil = no change).
func checkLicenseExists(tx *gorm.DB, id *uint) error {
	if id == nil {
		return nil
	}
	var count int64
	if err := tx.Model(&models.License{}).Where("id = ?", *id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrInvalidLicense
	}
	return nil
}

// checkSuggesterExists rejects a suggester profile id with no row (nil = no change).
func checkSuggesterExists(tx *gorm.DB, id *uint) error {
	if id == nil {
		return nil
	}
	var count int64
	if err := tx.Model(&models.Profile{}).Where("id = ?", *id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrInvalidSuggester
	}
	return nil
}

// fullList maps an empty create-time list to nil so relations.Sync is a no-op.
func fullList(ids []uint) *[]uint {
	if len(ids) == 0 {
		return nil
	}
	return &ids
}

func getProfileIDs(profiles []models.Profile) []uint {
	ids := make([]uint, len(profiles))
	for i, p := range profiles {
		ids[i] = p.ID
	}
	return ids
}

// DefaultGroupName is the name or full name of the group a new problem gets when
// none is chosen.
const DefaultGroupName = "Luyện tập"

// ensureProblemType gives a problem with no types the "uncategorized" type
// (Chưa phân loại), so every problem shows up under some type. It does
// nothing if that type does not exist.
func ensureProblemType(tx *gorm.DB, p *models.Problem) error {
	var n int64
	if err := tx.Table("judge_problem_types").Where("problem_id = ?", p.ID).Count(&n).Error; err != nil || n > 0 {
		return err
	}
	var t models.ProblemType
	if err := tx.Where("name = ?", "uncategorized").First(&t).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil
		}
		return err
	}
	return tx.Model(p).Association("Types").Append(&t)
}

func getTypeIDs(types []models.ProblemType) []uint {
	ids := make([]uint, len(types))
	for i, t := range types {
		ids[i] = t.ID
	}
	return ids
}

func getLangIDs(langs []models.Language) []uint {
	ids := make([]uint, len(langs))
	for i, l := range langs {
		ids[i] = l.ID
	}
	return ids
}

func getOrgIDs(orgs []models.Organization) []uint {
	ids := make([]uint, len(orgs))
	for i, o := range orgs {
		ids[i] = o.ID
	}
	return ids
}

func copyProblemAssociations(tx *gorm.DB, sourceID, targetID uint) {
	var authors, testers, curators []models.Profile
	var types []models.ProblemType
	var langs []models.Language
	var orgs []models.Organization

	tx.Model(&models.Problem{}).Where("id = ?", sourceID).Association("Authors").Find(&authors)
	tx.Model(&models.Problem{}).Where("id = ?", sourceID).Association("Testers").Find(&testers)
	tx.Model(&models.Problem{}).Where("id = ?", sourceID).Association("Curators").Find(&curators)
	tx.Model(&models.Problem{}).Where("id = ?", sourceID).Association("Types").Find(&types)
	tx.Model(&models.Problem{}).Where("id = ?", sourceID).Association("AllowedLangs").Find(&langs)
	tx.Model(&models.Problem{}).Where("id = ?", sourceID).Association("Organizations").Find(&orgs)

	if len(authors) > 0 {
		tx.Model(&models.Problem{}).Where("id = ?", targetID).Association("Authors").Append(&authors)
	}
	if len(testers) > 0 {
		tx.Model(&models.Problem{}).Where("id = ?", targetID).Association("Testers").Append(&testers)
	}
	if len(curators) > 0 {
		tx.Model(&models.Problem{}).Where("id = ?", targetID).Association("Curators").Append(&curators)
	}
	if len(types) > 0 {
		tx.Model(&models.Problem{}).Where("id = ?", targetID).Association("Types").Append(&types)
	}
	if len(langs) > 0 {
		tx.Model(&models.Problem{}).Where("id = ?", targetID).Association("AllowedLangs").Append(&langs)
	}
	if len(orgs) > 0 {
		tx.Model(&models.Problem{}).Where("id = ?", targetID).Association("Organizations").Append(&orgs)
	}
}
