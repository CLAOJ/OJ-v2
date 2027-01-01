package v2

import (
	"cmp"
	"net/http"
	"strconv"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/problem"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// languageLimitItem is the slim row the admin table renders. The list used to
// embed the whole Problem (description included) per row.
type languageLimitItem struct {
	ID           uint    `json:"id"`
	ProblemID    uint    `json:"problem_id"`
	ProblemCode  string  `json:"problem_code"`
	ProblemName  string  `json:"problem_name"`
	LanguageID   uint    `json:"language_id"`
	LanguageKey  string  `json:"language_key"`
	LanguageName string  `json:"language_name"`
	TimeLimit    float64 `json:"time_limit"`
	MemoryLimit  int     `json:"memory_limit"`
}

func newLanguageLimitItem(l models.LanguageLimit) languageLimitItem {
	return languageLimitItem{
		ID:           l.ID,
		ProblemID:    l.ProblemID,
		ProblemCode:  l.Problem.Code,
		ProblemName:  l.Problem.Name,
		LanguageID:   l.LanguageID,
		LanguageKey:  l.Language.Key,
		LanguageName: l.Language.Name,
		TimeLimit:    l.TimeLimit,
		MemoryLimit:  l.MemoryLimit,
	}
}

// AdminLanguageLimitList - GET /api/v2/admin/language-limits
// Lists all language limits with optional problem_id filter
func AdminLanguageLimitList(c *gin.Context) {
	page, pageSize := parsePagination(c)
	problemID := c.Query("problem_id")

	query := scopeEditableProblems(c, "problem_id")(db.DB.Model(&models.LanguageLimit{}).Preload("Language").Preload("Problem"))

	if problemID != "" {
		query = query.Where("problem_id = ?", problemID)
	}

	var total int64
	query.Count(&total)

	var limits []models.LanguageLimit
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Find(&limits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	items := make([]languageLimitItem, len(limits))
	for i, l := range limits {
		items[i] = newLanguageLimitItem(l)
	}

	c.JSON(http.StatusOK, apiListWithTotal(items, total))
}

// AdminLanguageLimitDetail - GET /api/v2/admin/language-limit/:id
// Gets a specific language limit by ID
func AdminLanguageLimitDetail(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ID"})
		return
	}

	var limit models.LanguageLimit
	if err := db.DB.Preload("Language").Preload("Problem").First(&limit, id).Error; err != nil || !canEditProblemID(c, limit.ProblemID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "language limit not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": limit})
}

// AdminLanguageLimitCreate - POST /api/v2/admin/language-limits
// Creates a new language limit for a problem
func AdminLanguageLimitCreate(c *gin.Context) {
	var input struct {
		ProblemID   uint    `json:"problem_id" binding:"required"`
		LanguageID  uint    `json:"language_id" binding:"required"`
		TimeLimit   float64 `json:"time_limit" binding:"required"`
		MemoryLimit int     `json:"memory_limit" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	if !canEditProblemID(c, input.ProblemID) {
		c.JSON(http.StatusForbidden, apiUserError("you do not have permission to edit this problem"))
		return
	}

	if err := cmp.Or(problem.CheckTimeLimit(input.TimeLimit), problem.CheckMemoryLimit(int64(input.MemoryLimit))); err != nil {
		c.JSON(http.StatusBadRequest, apiClientError(err))
		return
	}

	// Check if problem-language pair already exists
	var existing models.LanguageLimit
	if err := db.DB.Where("problem_id = ? AND language_id = ?", input.ProblemID, input.LanguageID).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "language limit already exists for this problem and language"})
		return
	}

	limit := models.LanguageLimit{
		ProblemID:   input.ProblemID,
		LanguageID:  input.LanguageID,
		TimeLimit:   input.TimeLimit,
		MemoryLimit: input.MemoryLimit,
	}

	if err := db.DB.Create(&limit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	// Reload with associations
	db.DB.Preload("Language").Preload("Problem").First(&limit, limit.ID)

	c.JSON(http.StatusCreated, gin.H{"data": limit, "success": true, "message": "Language limit created"})
}

// AdminLanguageLimitUpdate - PATCH /api/v2/admin/language-limit/:id
// Updates an existing language limit
func AdminLanguageLimitUpdate(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ID"})
		return
	}

	var input struct {
		TimeLimit   float64 `json:"time_limit"`
		MemoryLimit int     `json:"memory_limit"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	var limit models.LanguageLimit
	if err := db.DB.First(&limit, id).Error; err != nil || !canEditProblemID(c, limit.ProblemID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "language limit not found"})
		return
	}

	updates := make(map[string]interface{})
	if input.TimeLimit != 0 && input.TimeLimit != limit.TimeLimit {
		if err := problem.CheckTimeLimit(input.TimeLimit); err != nil {
			c.JSON(http.StatusBadRequest, apiClientError(err))
			return
		}
		updates["time_limit"] = input.TimeLimit
	}
	if input.MemoryLimit != 0 && input.MemoryLimit != limit.MemoryLimit {
		if err := problem.CheckMemoryLimit(int64(input.MemoryLimit)); err != nil {
			c.JSON(http.StatusBadRequest, apiClientError(err))
			return
		}
		updates["memory_limit"] = input.MemoryLimit
	}

	if err := db.DB.Model(&limit).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	// Reload with associations
	db.DB.Preload("Language").Preload("Problem").First(&limit, limit.ID)

	c.JSON(http.StatusOK, gin.H{"data": limit, "success": true, "message": "Language limit updated"})
}

// AdminLanguageLimitDelete - DELETE /api/v2/admin/language-limit/:id
// Deletes a language limit
func AdminLanguageLimitDelete(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid ID"})
		return
	}

	var limit models.LanguageLimit
	if err := db.DB.First(&limit, id).Error; err != nil || !canEditProblemID(c, limit.ProblemID) {
		c.JSON(http.StatusNotFound, gin.H{"error": "language limit not found"})
		return
	}

	if err := db.DB.Delete(&limit).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "message": "Language limit deleted"})
}

// ProblemLanguageLimits - GET /api/v2/problem/:code/language-limits
// Gets all language limits for a specific problem (public endpoint)
func ProblemLanguageLimits(c *gin.Context) {
	code := c.Param("code")

	var problem models.Problem
	if err := db.DB.Preload("Authors").Preload("Curators").Preload("Testers").
		Where("code = ?", code).First(&problem).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}
	// Do not expose configuration of a problem the user may not see.
	if !auth.CanViewProblem(c, &problem) {
		c.JSON(http.StatusNotFound, gin.H{"error": "problem not found"})
		return
	}

	var limits []models.LanguageLimit
	if err := db.DB.Where("problem_id = ?", problem.ID).Preload("Language").Find(&limits).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": limits})
}

// canEditProblemID: v1 keeps solutions, language limits and points votes
// inside ProblemAdmin, so problem-edit rights (Problem.is_editable_by) decide.
func canEditProblemID(c *gin.Context, problemID uint) bool {
	var p models.Problem
	if err := db.DB.Preload("Authors").Preload("Curators").First(&p, problemID).Error; err != nil {
		return false
	}
	return auth.CanEditProblem(c, &p)
}

// scopeEditableProblems narrows a query to rows of problems the caller may edit.
func scopeEditableProblems(c *gin.Context, col string) func(*gorm.DB) *gorm.DB {
	return func(q *gorm.DB) *gorm.DB { return auth.ScopeEditableProblems(c, q, col) }
}
