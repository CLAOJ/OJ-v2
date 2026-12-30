package auth

import (
	"net/http"
	"strconv"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RequirePerm aborts with 403 unless the request user holds the Django
// permission (superuser bypass is built into HasPerm).
func RequirePerm(codename string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !HasPerm(c, codename) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
		c.Next()
	}
}

// RequireAnyPerm aborts with 403 unless the user holds at least one of the
// permissions. Admin reads take view_X or change_X: Django admin treats change
// as implying view, and pre-2.1 staff groups only carry change perms.
func RequireAnyPerm(codenames ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, p := range codenames {
			if HasPerm(c, p) {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
	}
}

// RequireProblemEdit loads the problem named by the :code path param with its
// author/curator associations and aborts unless the request user may edit it
// (auth.CanEditProblem). 404 if the problem does not exist. The suggester of an
// unpublished draft is refused; RequireProblemDraftEdit lets them in.
func RequireProblemEdit() gin.HandlerFunc { return requireProblemEdit(false) }

// RequireProblemDraftEdit is RequireProblemEdit for what the suggester of an
// unpublished draft may do too. The handler asks DraftSuggesterOnly for the rest.
func RequireProblemDraftEdit() gin.HandlerFunc { return requireProblemEdit(true) }

func requireProblemEdit(suggester bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var problem models.Problem
		if err := db.DB.Preload("Authors").Preload("Curators").
			Where("code = ?", c.Param("code")).First(&problem).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "problem not found"})
				return
			}
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		if !CanEditProblem(c, &problem) {
			fills := false
			if suggester {
				var err error
				if fills, err = CanFillDraft(c, &problem); err != nil {
					c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "database error"})
					return
				}
			}
			if !fills {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "you do not have permission to edit this problem"})
				return
			}
			c.Set(draftOnlyKey, true)
		} else if !editsProblem(c, &problem) && !reviewsProblem(c, &problem) {
			c.Set(orgOnlyKey, true)
		}
		c.Next()
	}
}

// RequireContestEdit loads the contest named by the :key path param with its
// author/curator associations and aborts unless the request user may edit it
// (auth.CanEditContest). 404 if the contest does not exist. The struct-condition
// Where quotes the reserved "key" column correctly per dialect.
func RequireContestEdit() gin.HandlerFunc {
	return func(c *gin.Context) {
		var contest models.Contest
		if err := db.DB.Preload("Authors").Preload("Curators").
			Where(&models.Contest{Key: c.Param("key")}).First(&contest).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "contest not found"})
				return
			}
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		if !CanEditContest(c, &contest) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "you do not have permission to edit this contest"})
			return
		}
		c.Set(orgOnlyKey, !editsContest(c, &contest))
		c.Next()
	}
}

// RequireOrgEdit aborts unless the request user may edit the organization named
// by the :id path param (auth.CanEditOrganization).
func RequireOrgEdit() gin.HandlerFunc {
	return func(c *gin.Context) {
		orgID, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid organization ID"})
			return
		}
		if !CanEditOrganization(c, uint(orgID)) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "you do not have permission to edit this organization"})
			return
		}
		c.Next()
	}
}

// RequireOrgStaff aborts unless the request user runs the organization named by :id
// as administrator or deputy, or may edit all organizations.
func RequireOrgStaff() gin.HandlerFunc {
	return func(c *gin.Context) {
		orgID, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid organization ID"})
			return
		}
		if !CanEditOrganization(c, uint(orgID)) {
			profileID, _ := CurrentProfileID(c)
			role, err := models.OrganizationRoleOf(db.DB, uint(orgID), profileID)
			if err != nil || !models.RunsOrganization(role) {
				c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "only administrators and deputies of the organization can see this"})
				return
			}
		}
		c.Next()
	}
}

// RequireFullMarkupForTranslations mirrors v1 ProblemTranslationInline: once a
// problem is full-markup, translations are add/change/delete-able only with
// judge.problem_full_markup. Unknown problems fall through to the handler.
func RequireFullMarkupForTranslations() gin.HandlerFunc {
	return func(c *gin.Context) {
		var n int64
		db.DB.Model(&models.Problem{}).Where("code = ? AND is_full_markup = ?", c.Param("code"), true).Count(&n)
		if n > 0 && !HasPerm(c, "judge.problem_full_markup") {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
		c.Next()
	}
}

// CanUploadImage is v1's martor image upload gate (judge/views/widgets.py):
// staff, or holders of judge.upload_image_server.
func CanUploadImage(c *gin.Context) bool {
	a := GetAccess(c)
	return a.IsActive && (a.IsStaff || a.HasPerm("judge.upload_image_server"))
}

// RequireImageUpload aborts unless CanUploadImage.
func RequireImageUpload() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !CanUploadImage(c) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "permission denied"})
			return
		}
		c.Next()
	}
}
