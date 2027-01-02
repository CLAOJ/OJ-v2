package v2

import (
	"errors"
	"gorm.io/gorm"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/CLAOJ/claoj/service/relations"
	"github.com/CLAOJ/claoj/service/solution"
	"github.com/gin-gonic/gin"
)

// ============================================================
// ADMIN PROBLEM MANAGEMENT API
// ============================================================

// AdminProblemList - GET /api/v2/admin/problems
func AdminProblemList(c *gin.Context) {
	page, pageSize := parsePagination(c)

	var isPublic *bool
	if v := c.Query("is_public"); v != "" {
		b := v == "true" || v == "1"
		isPublic = &b
	}
	groupID, _ := strconv.ParseUint(c.Query("group_id"), 10, 32)
	year, _ := strconv.Atoi(c.Query("year"))

	resp, err := getProblemService().ListProblems(problem.ListProblemsRequest{
		Page:      page,
		PageSize:  pageSize,
		Search:    strings.TrimSpace(c.Query("search")),
		IsPublic:  isPublic,
		GroupID:   uint(groupID),
		Sort:      c.Query("sort"),
		Order:     c.Query("order"),
		Creator:   strings.TrimSpace(c.Query("creator")),
		Year:      year,
		Lacks:     c.Query("lacks"),
		OwnLimits: c.Query("own_limits") == "true",
		// v1 ProblemAdmin.get_queryset: only problems the caller may edit.
		Scope: func(q *gorm.DB) *gorm.DB { return auth.ScopeEditableProblems(c, q, "judge_problem.id") },
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		ID                uint                `json:"id"`
		Code              string              `json:"code"`
		Name              string              `json:"name"`
		Points            float64             `json:"points"`
		Partial           bool                `json:"partial"`
		IsPublic          bool                `json:"is_public"`
		GroupName         string              `json:"group_name"`
		UserCount         int                 `json:"user_count"`
		AcRate            float64             `json:"ac_rate"`
		IsManuallyManaged bool                `json:"is_manually_managed"`
		Date              *time.Time          `json:"date"`
		Authors           []relations.UserRef `json:"authors"`
		Missing           []string            `json:"missing"`
	}
	items := make([]Item, len(resp.Problems))
	for i, p := range resp.Problems {
		items[i] = Item{
			ID:                p.ID,
			Code:              p.Code,
			Name:              p.Name,
			Points:            p.Points,
			Partial:           p.Partial,
			IsPublic:          p.IsPublic,
			GroupName:         p.GroupName,
			UserCount:         p.UserCount,
			AcRate:            p.AcRate,
			IsManuallyManaged: p.IsManuallyManaged,
			Date:              p.Date,
			Authors:           p.Authors,
			Missing:           resp.Missing[p.ID],
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"data":      items,
		"total":     resp.Total,
		"page":      resp.Page,
		"page_size": resp.PageSize,
	})
}

// AdminProblemDetail - GET /api/v2/admin/problem/:code
func AdminProblemDetail(c *gin.Context) {
	code := c.Param("code")

	profile, err := getProblemService().GetProblem(problem.GetProblemRequest{
		ProblemCode: code,
	})
	if err != nil {
		if errors.Is(err, problem.ErrProblemNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("problem not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	limits, err := problem.LanguageLimits(profile.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	judged := models.Problem{ID: profile.ID, Code: profile.Code, TimeLimit: profile.TimeLimit, MemoryLimit: profile.MemoryLimit}
	sample, err := sampleState(judged)
	failed := []string{}
	if err == nil && sample == solution.StateOK {
		failed, err = solution.FailedChecks(judged)
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, struct {
		*problem.ProblemProfile
		// What it needs before it can be public.
		Missing        []string                `json:"missing"`
		CanPublish     bool                    `json:"can_publish"`
		CanHide        bool                    `json:"can_hide"`
		LanguageLimits []problem.LanguageLimit `json:"language_limits"`
		// How its sample code stands; "" for a problem that needs none.
		Sample string `json:"sample"`
		// Names of check codes that did not do what is expected; empty unless sample is "ok".
		FailedChecks []string `json:"failed_checks"`
		// The caller only fills in the draft of an own suggestion: see AdminProblemUpdate.
		DraftOnly bool `json:"draft_only,omitempty"`
		// The caller edits it for its organization.
		OrganizationOnly bool `json:"organization_only,omitempty"`
	}{profile, profile.Missing(), mayPublish(c, profile.IsOrganizationPrivate), mayHide(c), limits, sample, failed, auth.DraftSuggesterOnly(c), auth.OrganizationOnly(c)})
}

// sampleState is the state of the sample code of p, which only its editors may know.
func sampleState(p models.Problem) (string, error) {
	states, err := solution.SampleStates([]models.Problem{p})
	return states[p.ID], err
}

// adminProblemCreateInput is the body of POST /admin/problems and of the
// organization-scoped POST /organization/:id/problems.
type adminProblemCreateInput struct {
	Code                           string     `json:"code" binding:"required"`
	Name                           string     `json:"name" binding:"required"`
	Description                    string     `json:"description"`
	PdfLater                       bool       `json:"pdf_later"`                 // the statement is a PDF that is uploaded next
	Points                         *float64   `json:"points" binding:"required"` // 0 is a value
	Partial                        bool       `json:"partial"`
	IsPublic                       bool       `json:"is_public"`
	TimeLimit                      float64    `json:"time_limit" binding:"required"`
	MemoryLimit                    uint       `json:"memory_limit" binding:"required"`
	GroupID                        uint       `json:"group_id"` // 0 = default group (Luyện tập)
	TypeIDs                        []uint     `json:"type_ids"`
	AuthorIDs                      []uint     `json:"author_ids"`
	CuratorIDs                     []uint     `json:"curator_ids"`
	TesterIDs                      []uint     `json:"tester_ids"`
	AllowedLangIDs                 []uint     `json:"allowed_lang_ids"`
	IsManuallyManaged              bool       `json:"is_manually_managed"`
	PdfURL                         string     `json:"pdf_url"`
	Source                         string     `json:"source"`
	Date                           *time.Time `json:"date"`
	LicenseID                      *uint      `json:"license_id"`
	OgImage                        string     `json:"og_image"`
	Summary                        string     `json:"summary"`
	IsFullMarkup                   bool       `json:"is_full_markup"`
	SubmissionSourceVisibilityMode string     `json:"submission_source_visibility_mode"`
	TestcaseVisibilityMode         string     `json:"testcase_visibility_mode"`
	IsOrganizationPrivate          bool       `json:"is_organization_private"`
	OrganizationIDs                []uint     `json:"organization_ids"`
	BannedUserIDs                  []uint     `json:"banned_user_ids"`
	SuggesterID                    *uint      `json:"suggester_id"`
}

// AdminProblemCreate - POST /api/v2/admin/problems
func AdminProblemCreate(c *gin.Context) {
	var input adminProblemCreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	// v1 ProblemAdmin.get_readonly_fields / save_model: privileged fields are
	// ignored without their perm; a public problem needs change_public_visibility
	// or (org-private and create_private_problem).
	canVis := auth.HasPerm(c, "judge.change_public_visibility")
	canPriv := auth.HasPerm(c, "judge.create_private_problem")
	if !canPriv {
		input.IsOrganizationPrivate, input.OrganizationIDs = false, nil
	}
	if !canPriv && !canVis {
		input.IsPublic = false
	}
	if input.IsPublic && !canVis && !(input.IsOrganizationPrivate && canPriv) {
		c.JSON(http.StatusForbidden, atField(apiUserError(errPublicDenied.Error()), errPublicDenied))
		return
	}
	if !auth.HasPerm(c, "judge.change_manually_managed") {
		input.IsManuallyManaged = false
	}
	if !auth.HasPerm(c, "judge.problem_full_markup") {
		input.IsFullMarkup = false
	}
	callerProfileID, _ := auth.CurrentProfileID(c)
	createProblemFromInput(c, input, nil, callerProfileID)
}

// createProblemFromInput validates and inserts a problem. A non-nil org forces
// the organization onto the object (v1 ProblemCreateOrganization: organization
// private, organizations = [org], caller is an author, date = now).
func createProblemFromInput(c *gin.Context, input adminProblemCreateInput, org *models.Organization, callerProfileID uint) {
	// v1 ProblemCreate / ProblemCreateOrganization: the creator is always an
	// author, so an edit_own_problem holder can edit what they just created.
	authorIDs := input.AuthorIDs
	if callerProfileID != 0 {
		authorIDs = withProfileID(authorIDs, callerProfileID)
	}
	if org != nil {
		input.IsOrganizationPrivate = true
		input.OrganizationIDs = []uint{org.ID}
		if input.Date == nil {
			now := time.Now()
			input.Date = &now
		}
	}
	if !checkStatement(c, input.Description, input.PdfURL, input.PdfLater) {
		return
	}
	// The files of a problem that is managed by hand may be there before it.
	if err := problem.CheckUnusedCode(input.Code); !(input.IsManuallyManaged && errors.Is(err, problem.ErrCodeFilesExist)) && !answerCodeError(c, err) {
		return
	}

	profile, err := getProblemService().CreateProblem(problem.CreateProblemRequest{
		Code:                           input.Code,
		Name:                           input.Name,
		Description:                    input.Description,
		Points:                         *input.Points,
		Partial:                        input.Partial,
		IsPublic:                       input.IsPublic,
		TimeLimit:                      input.TimeLimit,
		MemoryLimit:                    input.MemoryLimit,
		GroupID:                        input.GroupID,
		TypeIDs:                        input.TypeIDs,
		AuthorIDs:                      authorIDs,
		CuratorIDs:                     input.CuratorIDs,
		TesterIDs:                      input.TesterIDs,
		AllowedLangIDs:                 input.AllowedLangIDs,
		IsManuallyManaged:              input.IsManuallyManaged,
		PdfURL:                         input.PdfURL,
		Source:                         input.Source,
		Date:                           input.Date,
		LicenseID:                      input.LicenseID,
		OgImage:                        input.OgImage,
		Summary:                        input.Summary,
		IsFullMarkup:                   input.IsFullMarkup,
		SubmissionSourceVisibilityMode: input.SubmissionSourceVisibilityMode,
		TestcaseVisibilityMode:         input.TestcaseVisibilityMode,
		IsOrganizationPrivate:          input.IsOrganizationPrivate,
		OrganizationIDs:                input.OrganizationIDs,
		BannedUserIDs:                  input.BannedUserIDs,
		SuggesterID:                    input.SuggesterID,
	})
	if err != nil {
		if answerNotReady(c, err) {
			return
		}
		if errors.Is(err, models.ErrOrganizationPrivate) {
			answerStaysPrivate(c)
			return
		}
		if errors.Is(err, problem.ErrProblemCodeExists) || errors.Is(err, problem.ErrInvalidCode) {
			answerCodeError(c, err)
			return
		}
		if errors.Is(err, problem.ErrInvalidVisibilityMode) || errors.Is(err, problem.ErrInvalidLicense) ||
			errors.Is(err, problem.ErrInvalidPdfURL) || errors.Is(err, problem.ErrInvalidGroup) ||
			errors.Is(err, problem.ErrInvalidSuggester) || errors.Is(err, problem.ErrFieldTooLong) || errors.Is(err, problem.ErrInvalidLimits) ||
			errors.Is(err, relations.ErrUnknownID) {
			c.JSON(http.StatusBadRequest, atField(apiClientError(err), err))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"problem": gin.H{
			"id":   profile.ID,
			"code": profile.Code,
			"name": profile.Name,
		},
	})
}

// problemUpdateInput is the body of AdminProblemUpdate; a missing field is unchanged.
type problemUpdateInput struct {
	Code                           *string    `json:"code"`
	Name                           *string    `json:"name"`
	Description                    *string    `json:"description"`
	Points                         *float64   `json:"points"`
	Partial                        *bool      `json:"partial"`
	IsPublic                       *bool      `json:"is_public"`
	TimeLimit                      *float64   `json:"time_limit"`
	MemoryLimit                    *uint      `json:"memory_limit"`
	IsManuallyManaged              *bool      `json:"is_manually_managed"`
	PdfURL                         *string    `json:"pdf_url"`
	GroupID                        *uint      `json:"group_id"`
	AuthorIDs                      *[]uint    `json:"author_ids"`
	CuratorIDs                     *[]uint    `json:"curator_ids"`
	TesterIDs                      *[]uint    `json:"tester_ids"`
	TypeIDs                        *[]uint    `json:"type_ids"`
	AllowedLangIDs                 *[]uint    `json:"allowed_lang_ids"`
	AddTypeIDs                     []uint     `json:"add_type_ids"`
	RemoveTypeIDs                  []uint     `json:"remove_type_ids"`
	AddAuthorIDs                   []uint     `json:"add_author_ids"`
	RemoveAuthorIDs                []uint     `json:"remove_author_ids"`
	AddLangIDs                     []uint     `json:"add_lang_ids"`
	RemoveLangIDs                  []uint     `json:"remove_lang_ids"`
	Source                         *string    `json:"source"`
	Date                           *time.Time `json:"date"`
	LicenseID                      *uint      `json:"license_id"`
	OgImage                        *string    `json:"og_image"`
	Summary                        *string    `json:"summary"`
	IsFullMarkup                   *bool      `json:"is_full_markup"`
	SubmissionSourceVisibilityMode *string    `json:"submission_source_visibility_mode"`
	TestcaseVisibilityMode         *string    `json:"testcase_visibility_mode"`
	IsOrganizationPrivate          *bool      `json:"is_organization_private"`
	OrganizationIDs                *[]uint    `json:"organization_ids"`
	BannedUserIDs                  *[]uint    `json:"banned_user_ids"`
	SuggesterID                    *uint      `json:"suggester_id"`
	ClearDate                      bool       `json:"clear_date"`
	ClearLicenseID                 bool       `json:"clear_license_id"`
	ClearSuggesterID               bool       `json:"clear_suggester_id"`
	// The languages whose own limits change.
	LanguageLimits []problem.LanguageLimit `json:"language_limits"`
}

// mayPublish: v1 ProblemAdmin.save_model. An organization's administrator publishes in
// its organization, and the suggester of a draft nowhere.
func mayPublish(c *gin.Context, orgPrivate bool) bool {
	if auth.DraftSuggesterOnly(c) {
		return false
	}
	return auth.HasPerm(c, "judge.change_public_visibility") ||
		orgPrivate && (auth.OrganizationOnly(c) || auth.HasPerm(c, "judge.create_private_problem"))
}

// mayHide: whether the caller may take a public problem that they edit back. Who may hide
// it does not always may publish it again.
func mayHide(c *gin.Context) bool {
	return !auth.DraftSuggesterOnly(c) &&
		(auth.OrganizationOnly(c) || auth.HasPerm(c, "judge.change_public_visibility") || auth.HasPerm(c, "judge.create_private_problem"))
}

// The highest limits that people without site permissions may set (auth.LimitedAuthor).
const (
	draftMaxTime   = 10.0        // seconds
	draftMaxMemory = 1024 * 1024 // KB
)

// limitsWithin refuses limits that keep a judge busy for long: who sets them may
// submit to the problem. What site staff or a package set (curTime, curMemory) stays
// allowed.
func limitsWithin(c *gin.Context, timeLimit float64, memoryLimit uint, curTime float64, curMemory uint) bool {
	if timeLimit > max(draftMaxTime, curTime) || memoryLimit > max(draftMaxMemory, curMemory) {
		body := apiUserError("the limits of this problem are at most 10 seconds and 1 GB; ask site staff for more")
		body["code"], body["field"] = "limits_capped", "time_limit"
		if timeLimit <= max(draftMaxTime, curTime) {
			body["field"] = "memory_limit"
		}
		c.JSON(http.StatusBadRequest, body)
		return false
	}
	return true
}

// AdminProblemUpdate - PATCH /api/v2/admin/problem/:code
func AdminProblemUpdate(c *gin.Context) {
	code := c.Param("code")

	var input problemUpdateInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// v1 ProblemAdmin.get_readonly_fields / save_model: privileged fields are
	// ignored without their perm; a public problem needs change_public_visibility
	// or (org-private and create_private_problem).
	var cur models.Problem
	if err := db.DB.Select("id", "code", "is_public", "is_organization_private", "is_full_markup", "time_limit", "memory_limit", "pdf_url").
		Where("code = ?", code).First(&cur).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("problem not found"))
		return
	}
	if auth.LimitedAuthor(c) {
		timeLimit, memoryLimit := cur.TimeLimit, cur.MemoryLimit
		if input.TimeLimit != nil {
			timeLimit = *input.TimeLimit
		}
		if input.MemoryLimit != nil {
			memoryLimit = *input.MemoryLimit
		}
		if !limitsWithin(c, timeLimit, memoryLimit, cur.TimeLimit, cur.MemoryLimit) {
			return
		}
	}
	// They may take the PDF away, which they may also delete, but not name a file.
	if auth.LimitedAuthor(c) && input.PdfURL != nil && *input.PdfURL != "" {
		input.PdfURL = nil
	}
	// The suggester of a draft fills it in; the rest of the form is left as it is.
	if auth.DraftSuggesterOnly(c) {
		kept := input
		input = problemUpdateInput{
			Name: kept.Name, Description: kept.Description, Points: kept.Points, Partial: kept.Partial,
			TimeLimit: kept.TimeLimit, MemoryLimit: kept.MemoryLimit, Summary: kept.Summary, PdfURL: kept.PdfURL,
			TypeIDs: kept.TypeIDs, AddTypeIDs: kept.AddTypeIDs, RemoveTypeIDs: kept.RemoveTypeIDs,
		}
	}
	canPriv := auth.HasPerm(c, "judge.create_private_problem")
	if auth.OrganizationOnly(c) {
		if !checkOrganizationRename(c, cur.Code, input.Code, "judge_problem_organizations", "problem_id", cur.ID) {
			return
		}
		// It stays in its organization, where they decide whether the members see it.
		input.IsOrganizationPrivate, input.OrganizationIDs = nil, nil
		input.SuggesterID, input.ClearSuggesterID = nil, false
		canPriv = true
	}
	if !canPriv {
		input.IsOrganizationPrivate, input.OrganizationIDs = nil, nil
	}
	if !mayHide(c) {
		input.IsPublic = nil
	}
	if input.IsPublic != nil && *input.IsPublic && !cur.IsPublic {
		orgPrivate := cur.IsOrganizationPrivate
		if input.IsOrganizationPrivate != nil {
			orgPrivate = *input.IsOrganizationPrivate
		}
		if !mayPublish(c, orgPrivate) {
			c.JSON(http.StatusForbidden, atField(apiUserError(errPublicDenied.Error()), errPublicDenied))
			return
		}
	}
	if auth.LimitedAuthor(c) {
		input.LanguageLimits = nil
	}
	if !auth.HasPerm(c, "judge.change_manually_managed") {
		input.IsManuallyManaged = nil
	}
	if !auth.HasPerm(c, "judge.problem_full_markup") {
		input.IsFullMarkup = nil
		if cur.IsFullMarkup {
			input.Description = nil
		}
	}

	profile, err := getProblemService().UpdateProblem(problem.UpdateProblemRequest{
		ProblemCode:       code,
		Code:              input.Code,
		Name:              input.Name,
		Description:       input.Description,
		Points:            input.Points,
		Partial:           input.Partial,
		IsPublic:          input.IsPublic,
		TimeLimit:         input.TimeLimit,
		MemoryLimit:       input.MemoryLimit,
		IsManuallyManaged: input.IsManuallyManaged,
		PdfURL:            input.PdfURL,
		GroupID:           input.GroupID,
		AuthorIDs:         input.AuthorIDs,
		CuratorIDs:        input.CuratorIDs,
		TesterIDs:         input.TesterIDs,
		TypeIDs:           input.TypeIDs,
		AllowedLangIDs:    input.AllowedLangIDs,
		AddTypeIDs:        input.AddTypeIDs,
		RemoveTypeIDs:     input.RemoveTypeIDs,
		AddAuthorIDs:      input.AddAuthorIDs,
		RemoveAuthorIDs:   input.RemoveAuthorIDs,
		AddLangIDs:        input.AddLangIDs,
		RemoveLangIDs:     input.RemoveLangIDs,

		Source:                         input.Source,
		Date:                           input.Date,
		LicenseID:                      input.LicenseID,
		OgImage:                        input.OgImage,
		Summary:                        input.Summary,
		IsFullMarkup:                   input.IsFullMarkup,
		SubmissionSourceVisibilityMode: input.SubmissionSourceVisibilityMode,
		TestcaseVisibilityMode:         input.TestcaseVisibilityMode,
		IsOrganizationPrivate:          input.IsOrganizationPrivate,
		OrganizationIDs:                input.OrganizationIDs,
		BannedUserIDs:                  input.BannedUserIDs,
		SuggesterID:                    input.SuggesterID,
		ClearDate:                      input.ClearDate,
		ClearLicenseID:                 input.ClearLicenseID,
		ClearSuggesterID:               input.ClearSuggesterID,
		LanguageLimits:                 input.LanguageLimits,
	})
	if err != nil {
		if errors.Is(err, problem.ErrProblemNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("problem not found"))
			return
		}
		switch {
		case answerNotReady(c, err), answerLanguageLimit(c, err):
			return
		case errors.Is(err, problem.ErrInvalidCode), errors.Is(err, problem.ErrCodeFilesExist):
			answerCodeError(c, err)
			return
		case errors.Is(err, problem.ErrProblemCodeExists):
			c.JSON(http.StatusConflict, atField(apiUserError("a problem with this code already exists (codes are case-insensitive)"), err))
			return
		case errors.Is(err, models.ErrOrganizationPrivate):
			answerStaysPrivate(c)
			return
		case errors.Is(err, problem.ErrProblemJudging):
			c.JSON(http.StatusConflict, atField(apiUserError("submissions to this problem are still being judged; change the code when they finish"), err))
			return
		}
		c.JSON(http.StatusBadRequest, atField(apiClientError(err), err))
		return
	}
	// An address that staff typed may be wrong: the file stays for a way back.
	if input.PdfURL != nil && *input.PdfURL == "" {
		jobs.DropOldPDF(cur.ID, cur.Code, cur.PdfURL)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"problem": profile,
	})
}

// answerStaysPrivate refuses to publish what a private organization owns.
func answerStaysPrivate(c *gin.Context) {
	c.JSON(http.StatusConflict, gin.H{"error": models.ErrOrganizationPrivate.Error(), "code": "organization_private"})
}

// answerCodeError answers for a problem code that cannot be used; true without an error.
func answerCodeError(c *gin.Context, err error) bool {
	switch {
	case err == nil:
		return true
	case errors.Is(err, problem.ErrInvalidCode):
		c.JSON(http.StatusBadRequest, atField(apiUserError("the problem code may only have letters, digits and _, and be at most 28 characters"), err))
	case errors.Is(err, problem.ErrProblemCodeExists):
		c.JSON(http.StatusBadRequest, atField(apiUserError("a problem with this code already exists (codes are case-insensitive)"), err))
	case errors.Is(err, problem.ErrCodeFilesExist):
		c.JSON(http.StatusConflict, atField(apiUserError("test data of a deleted problem is still stored under this code; choose another one"), err))
	default:
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
	}
	return false
}

// AdminProblemDelete - DELETE /api/v2/admin/problem/:code
func AdminProblemDelete(c *gin.Context) {
	code := c.Param("code")

	if err := getProblemService().DeleteProblem(problem.DeleteProblemRequest{
		ProblemCode: code,
	}); err != nil {
		if errors.Is(err, problem.ErrProblemNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("problem not found"))
			return
		}
		// Submissions or contests still point at it: 409, nothing changed.
		var inUse *problem.ProblemInUseError
		if errors.As(err, &inUse) {
			c.JSON(http.StatusConflict, apiUserError(inUse.Error()))
			return
		}
		c.JSON(http.StatusBadRequest, apiClientError(err))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "problem deleted",
	})
}
