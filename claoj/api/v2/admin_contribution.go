package v2

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/CLAOJ/claoj/contribution"
	"github.com/CLAOJ/claoj/db"
	"github.com/gin-gonic/gin"
)

// AdminContributionValuesGet - GET /api/admin/contribution-values
func AdminContributionValuesGet(c *gin.Context) {
	values, err := contribution.LoadValues(db.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"values": values, "defaults": contribution.DefaultValues()})
}

// AdminContributionValuesUpdate - PUT /api/admin/contribution-values {"values": {all keys}}
func AdminContributionValuesUpdate(c *gin.Context) {
	var req struct {
		Values map[string]json.RawMessage `json:"values"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Values == nil {
		c.JSON(http.StatusBadRequest, apiUserError("values is required"))
		return
	}
	values, err := contribution.ParseValues(req.Values)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}
	if err := contribution.SaveValues(db.DB, values); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	// The values are saved whatever happens here: the 12-hour check finishes it.
	updated, err := contribution.RecalculateAll(db.DB)
	if err != nil {
		log.Printf("contribution: recalculating after new values: %v", err)
	}
	c.JSON(http.StatusOK, gin.H{"values": values, "updated": updated, "pending": err != nil})
}

// AdminContributionRecalculate - POST /api/admin/contribution-values/recalculate
func AdminContributionRecalculate(c *gin.Context) {
	updated, err := contribution.RecalculateAll(db.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, gin.H{"updated": updated})
}
