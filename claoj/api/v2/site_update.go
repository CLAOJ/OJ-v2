package v2

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/sanitization"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func siteUpdates(c *gin.Context, query *gorm.DB, order string) {
	page, pageSize := parsePagination(c)
	rows := []models.SiteUpdate{}
	var total int64
	if err := errors.Join(query.Session(&gorm.Session{}).Count(&total).Error,
		query.Session(&gorm.Session{}).Order(order).Offset((page-1)*pageSize).Limit(pageSize).Find(&rows).Error); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, apiListWithTotal(rows, total))
}

// SiteUpdateList - GET /api/updates
// The published "What's new" entries, newest first.
func SiteUpdateList(c *gin.Context) {
	siteUpdates(c, db.DB.Model(&models.SiteUpdate{}).Where("published_at IS NOT NULL"), "published_at DESC, id DESC")
}

// SiteUpdateDetail - GET /api/updates/:id
func SiteUpdateDetail(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	var row models.SiteUpdate
	err := db.DB.Where("published_at IS NOT NULL").First(&row, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, apiUserError("update not found"))
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
	} else {
		c.JSON(http.StatusOK, row)
	}
}

// AdminSiteUpdateList - GET /api/admin/updates
// All entries, drafts first.
func AdminSiteUpdateList(c *gin.Context) {
	siteUpdates(c, db.DB.Model(&models.SiteUpdate{}), "CASE WHEN published_at IS NULL THEN 0 ELSE 1 END, published_at DESC, id DESC")
}

type siteUpdateRequest struct {
	TitleVi   string `json:"title_vi" binding:"max=150"`
	TitleEn   string `json:"title_en" binding:"max=150"`
	TextVi    string `json:"text_vi" binding:"max=20000"`
	TextEn    string `json:"text_en" binding:"max=20000"`
	Published bool   `json:"published"`
}

// AdminSiteUpdateSave - POST /api/admin/updates, PATCH /api/admin/update/:id
// Creates or replaces an entry. The sweep of package announce tells people about a
// published one, once.
func AdminSiteUpdateSave(c *gin.Context) {
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusForbidden, apiUserError("an account with a profile is needed"))
		return
	}
	var req siteUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	row := models.SiteUpdate{AuthorID: profileID}
	if c.Param("id") != "" {
		id, ok := numericParam(c, "id")
		if !ok {
			return
		}
		if err := db.DB.First(&row, id).Error; errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("update not found"))
			return
		} else if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
	}
	row.TitleVi, row.TitleEn = strings.TrimSpace(req.TitleVi), strings.TrimSpace(req.TitleEn)
	row.TextVi, row.TextEn = strings.TrimSpace(sanitization.SanitizeProblemContent(req.TextVi)), strings.TrimSpace(sanitization.SanitizeProblemContent(req.TextEn))
	if row.TitleVi == "" && row.TitleEn == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "a title is needed", "code": "title"})
		return
	}
	if req.Published && (row.TitleVi == "" || row.TitleEn == "" || row.TextVi == "" || row.TextEn == "") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "title and text are needed in both languages", "code": "incomplete"})
		return
	}
	if !req.Published {
		row.PublishedAt = nil
	} else if row.PublishedAt == nil {
		now := time.Now()
		row.PublishedAt = &now
		row.AuthorID = profileID // who publishes it is not told of it
	}
	if err := db.DB.Save(&row).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, row)
}

// AdminSiteUpdateDelete - DELETE /api/admin/update/:id
func AdminSiteUpdateDelete(c *gin.Context) {
	param, ok := numericParam(c, "id")
	if !ok {
		return
	}
	id, _ := strconv.ParseUint(param, 10, 64)
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		res := tx.Delete(&models.SiteUpdate{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return models.DeleteNotificationsAbout(tx, models.SubjectUpdate, uint(id), 0)
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, apiUserError("update not found"))
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
	} else {
		c.JSON(http.StatusOK, gin.H{"message": "update deleted"})
	}
}
