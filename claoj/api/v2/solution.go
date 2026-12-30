package v2

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/sanitization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// optionalTimestamp distinguishes an absent field (leave the stored value),
// an explicit null or "" (clear it), and an RFC3339 string (set it). A plain
// *string cannot express "clear": encoding/json turns both an absent field and
// null into a nil pointer, and the update used to drop the column from the
// map, so a cleared publication/expiry date never reached the database.
type optionalTimestamp struct {
	Set   bool
	Value string
}

func (o *optionalTimestamp) UnmarshalJSON(data []byte) error {
	o.Set = true
	trimmed := bytes.TrimSpace(data)
	if string(trimmed) == "null" {
		o.Value = ""
		return nil
	}
	return json.Unmarshal(trimmed, &o.Value)
}

// ============================================================
// ADMIN SOLUTION MANAGEMENT
// ============================================================

// AdminSolutionList - GET /api/v2/admin/solutions
func AdminSolutionList(c *gin.Context) {
	page, pageSize := parsePagination(c)

	var solutions []struct {
		models.Solution
		// Tags must match the SELECT aliases, or GORM leaves these empty.
		ProblemCode string `gorm:"column:problem_code"`
		ProblemName string `gorm:"column:problem_name"`
	}

	q := scopeEditableProblems(c, "judge_solution.problem_id")(db.DB.Table("judge_solution").
		Joins("JOIN judge_problem ON judge_problem.id = judge_solution.problem_id"))
	// ?problem=<code> lets the per-problem editorial editor find its row.
	if code := c.Query("problem"); code != "" {
		q = q.Where("judge_problem.code = ?", code)
	}
	var total int64
	if err := q.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	if err := q.Session(&gorm.Session{}).
		Select("judge_solution.*, judge_problem.code as problem_code, judge_problem.name as problem_name").
		Order("judge_solution.id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Scan(&solutions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		ID          uint       `json:"id"`
		ProblemID   uint       `json:"problem_id"`
		ProblemCode string     `json:"problem_code"`
		ProblemName string     `json:"problem_name"`
		Summary     string     `json:"summary"`
		IsPublic    bool       `json:"is_public"`
		IsOfficial  bool       `json:"is_official"`
		PublishOn   *time.Time `json:"publish_on"`
		Language    string     `json:"language"`
	}

	items := make([]Item, len(solutions))
	for i, s := range solutions {
		items[i] = Item{
			ID:          s.ID,
			ProblemID:   s.ProblemID,
			ProblemCode: s.ProblemCode,
			ProblemName: s.ProblemName,
			Summary:     s.Summary,
			IsPublic:    s.IsPublic,
			IsOfficial:  s.IsOfficial,
			PublishOn:   s.PublishOn,
			Language:    s.Language,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AdminSolutionDetail - GET /api/v2/admin/solution/:id
func AdminSolutionDetail(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid solution ID"))
		return
	}

	var solution models.Solution
	if err := db.DB.Preload("Problem").Preload("Authors").First(&solution, id).Error; err != nil ||
		!canEditProblemID(c, solution.ProblemID) {
		c.JSON(http.StatusNotFound, apiUserError("solution not found"))
		return
	}

	type Author struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
	}

	authors := make([]Author, len(solution.Authors))
	for i, a := range solution.Authors {
		authors[i] = Author{
			ID:       a.ID,
			Username: a.User.Username,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"id":           solution.ID,
		"problem_id":   solution.ProblemID,
		"problem_code": solution.Problem.Code,
		"problem_name": solution.Problem.Name,
		"content":      solution.Content,
		"summary":      solution.Summary,
		"authors":      authors,
		"is_public":    solution.IsPublic,
		"is_official":  solution.IsOfficial,
		"publish_on":   solution.PublishOn,
		"valid_until":  solution.ValidUntil,
		"language":     solution.Language,
	})
}

// AdminSolutionCreate - POST /api/v2/admin/solutions
func AdminSolutionCreate(c *gin.Context) {
	var input struct {
		ProblemID  uint    `json:"problem_id" binding:"required"`
		Content    string  `json:"content" binding:"required"`
		Summary    string  `json:"summary"`
		AuthorIDs  []uint  `json:"author_ids"`
		IsPublic   bool    `json:"is_public"`
		IsOfficial bool    `json:"is_official"`
		PublishOn  *string `json:"publish_on"`
		ValidUntil *string `json:"valid_until"`
		Language   string  `json:"language"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Django parity: managing a problem's editorial requires edit authority over the problem.
	var problem models.Problem
	if err := db.DB.Preload("Authors").Preload("Curators").First(&problem, input.ProblemID).Error; err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("problem not found"))
		return
	}
	if !auth.CanEditProblem(c, &problem) {
		c.JSON(http.StatusForbidden, apiUserError("you do not have permission to edit this problem's editorial"))
		return
	}

	// Check if solution already exists for this problem
	var existing models.Solution
	if err := db.DB.Where("problem_id = ?", input.ProblemID).First(&existing).Error; err == nil {
		c.JSON(http.StatusBadRequest, apiUserError("solution already exists for this problem, use update instead"))
		return
	}

	// No publish_on means now: the column is NOT NULL (Django's schema).
	now := time.Now()
	publishOn := &now
	if input.PublishOn != nil {
		t, err := time.Parse(time.RFC3339, *input.PublishOn)
		if err != nil {
			c.JSON(http.StatusBadRequest, apiUserError("invalid publish_on format, use RFC3339"))
			return
		}
		publishOn = &t
	}

	// Parse valid_until if provided
	var validUntil *time.Time
	if input.ValidUntil != nil {
		t, err := time.Parse(time.RFC3339, *input.ValidUntil)
		if err != nil {
			c.JSON(http.StatusBadRequest, apiUserError("invalid valid_until format, use RFC3339"))
			return
		}
		validUntil = &t
	}

	solution := models.Solution{
		ProblemID:  input.ProblemID,
		Content:    sanitization.SanitizeProblemContent(input.Content),
		Summary:    sanitization.SanitizeComment(input.Summary),
		IsPublic:   input.IsPublic,
		IsOfficial: input.IsOfficial,
		PublishOn:  publishOn,
		ValidUntil: validUntil,
		Language:   input.Language,
	}

	if err := db.DB.Create(&solution).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	// Handle authors
	if len(input.AuthorIDs) > 0 {
		var authors []models.Profile
		db.DB.Where("id IN ?", input.AuthorIDs).Find(&authors)
		db.DB.Model(&solution).Association("Authors").Append(&authors)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"solution": gin.H{
			"id": solution.ID,
		},
	})
}

// AdminSolutionUpdate - PATCH /api/v2/admin/solution/:id
func AdminSolutionUpdate(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid solution ID"))
		return
	}

	var solution models.Solution
	if err := db.DB.First(&solution, id).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("solution not found"))
		return
	}

	// Django parity: editing an editorial requires edit authority over its problem.
	var problem models.Problem
	if err := db.DB.Preload("Authors").Preload("Curators").First(&problem, solution.ProblemID).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("problem not found"))
		return
	}
	if !auth.CanEditProblem(c, &problem) {
		c.JSON(http.StatusForbidden, apiUserError("you do not have permission to edit this problem's editorial"))
		return
	}

	var input struct {
		Content    *string           `json:"content"`
		Summary    *string           `json:"summary"`
		AuthorIDs  []uint            `json:"author_ids"`
		IsPublic   *bool             `json:"is_public"`
		IsOfficial *bool             `json:"is_official"`
		PublishOn  optionalTimestamp `json:"publish_on"`
		ValidUntil optionalTimestamp `json:"valid_until"`
		Language   *string           `json:"language"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	// Update fields if provided
	updates := make(map[string]interface{})
	if input.Content != nil {
		updates["content"] = sanitization.SanitizeProblemContent(*input.Content)
	}
	if input.Summary != nil {
		updates["summary"] = sanitization.SanitizeComment(*input.Summary)
	}
	if input.IsPublic != nil {
		updates["is_public"] = *input.IsPublic
	}
	if input.IsOfficial != nil {
		updates["is_official"] = *input.IsOfficial
	}
	if input.Language != nil {
		updates["language"] = *input.Language
	}

	// Parse publish_on if provided: null or "" means now, as on create.
	if input.PublishOn.Set {
		if input.PublishOn.Value == "" {
			updates["publish_on"] = time.Now()
		} else {
			t, err := time.Parse(time.RFC3339, input.PublishOn.Value)
			if err != nil {
				c.JSON(http.StatusBadRequest, apiUserError("invalid publish_on format, use RFC3339"))
				return
			}
			updates["publish_on"] = t
		}
	}

	// Parse valid_until if provided: null or "" clears the timestamp.
	if input.ValidUntil.Set {
		if input.ValidUntil.Value == "" {
			updates["valid_until"] = (*time.Time)(nil)
		} else {
			t, err := time.Parse(time.RFC3339, input.ValidUntil.Value)
			if err != nil {
				c.JSON(http.StatusBadRequest, apiUserError("invalid valid_until format, use RFC3339"))
				return
			}
			updates["valid_until"] = t
		}
	}

	if len(updates) > 0 {
		db.DB.Model(&solution).Updates(updates)
	}

	// Update authors if provided
	if input.AuthorIDs != nil {
		var authors []models.Profile
		db.DB.Where("id IN ?", input.AuthorIDs).Find(&authors)
		db.DB.Model(&solution).Association("Authors").Replace(&authors)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}

// AdminSolutionDelete - DELETE /api/v2/admin/solution/:id
func AdminSolutionDelete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid solution ID"))
		return
	}

	var solution models.Solution
	if err := db.DB.First(&solution, id).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("solution not found"))
		return
	}

	// Django parity: deleting an editorial requires edit authority over its problem.
	var problem models.Problem
	if err := db.DB.Preload("Authors").Preload("Curators").First(&problem, solution.ProblemID).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("problem not found"))
		return
	}
	if !auth.CanEditProblem(c, &problem) {
		c.JSON(http.StatusForbidden, apiUserError("you do not have permission to edit this problem's editorial"))
		return
	}

	db.DB.Delete(&solution)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}

// ============================================================
// PUBLIC SOLUTION API
// ============================================================

// ProblemSolution - GET /api/v2/problem/:code/solution
func ProblemSolution(c *gin.Context) {
	code := c.Param("code")

	// Get problem (Authors/Curators/Testers preloaded for the access helper)
	var problem models.Problem
	if err := db.DB.Preload("Authors").Preload("Curators").Preload("Testers").Where("code = ?", code).First(&problem).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("problem not found"))
		return
	}
	// Must be able to view the problem to view its editorial (blocks
	// organization-private problems for non-members).
	if !auth.CanViewProblem(c, &problem) {
		c.JSON(http.StatusNotFound, apiUserError("problem not found"))
		return
	}

	// Get solution
	var solution models.Solution
	if err := db.DB.Preload("Authors.User").Where("problem_id = ?", problem.ID).First(&solution).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("solution not found"))
		return
	}

	// v1 ProblemSolution: 404 unless Solution.is_accessible_by (public and
	// published, see_private_solution, or a problem editor), and 404 for
	// everyone while they are taking part in a contest.
	if !auth.CanViewSolution(c, &solution, &problem) {
		c.JSON(http.StatusNotFound, apiUserError("solution not found"))
		return
	}
	if _, inContest := auth.CurrentLiveContest(c); inContest || auth.ProblemClosed(c, problem.ID) {
		c.JSON(http.StatusNotFound, apiUserError("solution not found"))
		return
	}
	// valid_until is a v2 addition: an expired editorial stays readable for
	// editors and see_private_solution holders, like an unpublished one.
	if solution.ValidUntil != nil && solution.ValidUntil.Before(time.Now()) &&
		!auth.HasPerm(c, "judge.see_private_solution") && !auth.CanEditProblem(c, &problem) {
		c.JSON(http.StatusNotFound, apiUserError("solution not found"))
		return
	}

	type Author struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
	}

	authors := make([]Author, len(solution.Authors))
	for i, a := range solution.Authors {
		authors[i] = Author{
			ID:       a.ID,
			Username: a.User.Username,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"id":          solution.ID,
		"problem_id":  solution.ProblemID,
		"content":     solution.Content,
		"pdf_url":     solution.PdfURL,
		"summary":     solution.Summary,
		"authors":     authors,
		"is_official": solution.IsOfficial,
		"publish_on":  solution.PublishOn,
		"language":    solution.Language,
	})
}

// ProblemSolutionExists - GET /api/v2/problem/:code/solution/exists
func ProblemSolutionExists(c *gin.Context) {
	code := c.Param("code")

	// Get problem
	var problem models.Problem
	// Missing and hidden problems answer the same, so the endpoint cannot be
	// used to probe which problem codes exist. Editorials are also hidden
	// while the viewer is in a contest (v1 ProblemSolution).
	_, inContest := auth.CurrentLiveContest(c)
	if err := db.DB.Preload("Authors").Preload("Curators").Preload("Testers").Where("code = ?", code).First(&problem).Error; err != nil ||
		!auth.CanViewProblem(c, &problem) || inContest || auth.ProblemClosed(c, problem.ID) {
		c.JSON(http.StatusOK, gin.H{"exists": false, "published": false})
		return
	}

	// Same rule as the has_editorial filter in ProblemList (v1
	// Solution.is_accessible_by): public and already published.
	var count int64
	db.DB.Model(&models.Solution{}).
		Where("problem_id = ? AND "+publicEditorialCondition, problem.ID, time.Now()).
		Count(&count)
	published := count > 0

	// Whoever may read an unpublished editorial (ProblemSolution) also gets
	// its link; "published" lets the page label it.
	exists := published
	if !exists {
		var solution models.Solution
		exists = db.DB.Where("problem_id = ?", problem.ID).First(&solution).Error == nil &&
			auth.CanViewSolution(c, &solution, &problem)
	}

	c.JSON(http.StatusOK, gin.H{
		"exists":    exists,
		"published": published,
	})
}
