package v2

import (
	"net/http"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/gin-gonic/gin"
)

// AdminRatingDecayGet - GET /api/v2/admin/rating-decay
func AdminRatingDecayGet(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"enabled": jobs.DecayEnabled(db.DB)})
}

// AdminRatingDecayUpdate - PUT /api/v2/admin/rating-decay {"enabled": bool}
func AdminRatingDecayUpdate(c *gin.Context) {
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Enabled == nil {
		c.JSON(http.StatusBadRequest, apiUserError("enabled is required"))
		return
	}
	if err := jobs.SetDecayEnabled(db.DB, *req.Enabled); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": *req.Enabled})
}
