package v2

import (
	"errors"
	"net/http"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/storage"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// LegacyPDFRedirect - GET /legacy-pdf/:file
// v1 served problem statements at /pdf/<uuid>.pdf; those links are still in
// search results and must land on the problem page. Private problems 404 so
// the redirect never reveals their code.
func LegacyPDFRedirect(c *gin.Context) {
	pdfURL := "/pdf/" + c.Param("file")
	if !storage.ValidPDFURL(pdfURL) {
		c.JSON(http.StatusNotFound, apiError("not found"))
		return
	}

	var problem models.Problem
	err := db.DB.Where("pdf_url = ? AND is_public = ? AND is_organization_private = ?", pdfURL, true, false).
		Select("code").
		First(&problem).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiError("not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.Header("Cache-Control", "public, max-age=86400")
	c.Redirect(http.StatusMovedPermanently, "/problem/"+problem.Code)
}
