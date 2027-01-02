package v2

import (
	"net/http"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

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
