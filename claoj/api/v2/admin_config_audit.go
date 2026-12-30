package v2

import (
	"errors"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/namestyle"
	"github.com/CLAOJ/claoj/service/miscconfig"
	"github.com/gin-gonic/gin"
)

// ============================================================
// ADMIN MISC CONFIG API
// ============================================================

// AdminMiscConfigList - GET /api/v2/admin/misc-configs
func AdminMiscConfigList(c *gin.Context) {
	page, pageSize := parsePagination(c)

	resp, err := getMiscConfigService().ListConfig(miscconfig.ListConfigRequest{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		ID    uint   `json:"id"`
		Key   string `json:"key"`
		Value string `json:"value"`
	}

	items := make([]Item, len(resp.Configs))
	for i, mc := range resp.Configs {
		items[i] = Item{
			ID:    mc.ID,
			Key:   mc.Key,
			Value: mc.Value,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  items,
		"total": resp.Total,
	})
}

// AdminMiscConfigDetail - GET /api/v2/admin/misc-config/:id
func AdminMiscConfigDetail(c *gin.Context) {
	idStr := c.Param("id")
	var id uint
	if err := parseUint(idStr, &id); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid config id"))
		return
	}

	mc, err := getMiscConfigService().GetConfig(miscconfig.GetConfigRequest{
		ConfigID: id,
	})
	if err != nil {
		if errors.Is(err, miscconfig.ErrConfigNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("config not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, mc)
}

// isNameStyles refuses to touch the name styles as plain text: their own page
// checks them and keeps groups and people in step.
func isNameStyles(c *gin.Context, id uint, key string) bool {
	if key != namestyle.ConfigKey && id != 0 {
		if err := db.DB.Model(&models.MiscConfig{}).Where("id = ?", id).Limit(1).Pluck("`key`", &key).Error; err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return true
		}
	}
	if key != namestyle.ConfigKey {
		return false
	}
	c.JSON(http.StatusBadRequest, apiUserError("name styles are changed on their own page"))
	return true
}

// AdminMiscConfigCreate - POST /api/v2/admin/misc-configs
func AdminMiscConfigCreate(c *gin.Context) {
	var req struct {
		Key   string `json:"key" binding:"required"`
		Value string `json:"value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if isNameStyles(c, 0, req.Key) {
		return
	}

	mc, err := getMiscConfigService().CreateConfig(miscconfig.CreateConfigRequest{
		Key:   req.Key,
		Value: req.Value,
	})
	if err != nil {
		if errors.Is(err, miscconfig.ErrKeyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "config key already exists"})
			return
		}
		if errors.Is(err, miscconfig.ErrEmptyKey) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "config key cannot be empty"})
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, mc)
}

// AdminMiscConfigUpdate - PATCH /api/v2/admin/misc-config/:id
func AdminMiscConfigUpdate(c *gin.Context) {
	idStr := c.Param("id")
	var id uint
	if err := parseUint(idStr, &id); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid config id"))
		return
	}

	var req struct {
		Key   *string `json:"key" binding:"omitempty,max=30"`
		Value string  `json:"value"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newKey := ""
	if req.Key != nil {
		newKey = *req.Key
	}
	if isNameStyles(c, id, newKey) {
		return
	}

	mc, err := getMiscConfigService().UpdateConfig(miscconfig.UpdateConfigRequest{
		ConfigID: id,
		Key:      req.Key,
		Value:    req.Value,
	})
	if err != nil {
		if errors.Is(err, miscconfig.ErrKeyExists) || errors.Is(err, miscconfig.ErrEmptyKey) {
			c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
			return
		}
		if errors.Is(err, miscconfig.ErrConfigNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("config not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, mc)
}

// AdminMiscConfigDelete - DELETE /api/v2/admin/misc-config/:id
func AdminMiscConfigDelete(c *gin.Context) {
	idStr := c.Param("id")
	var id uint
	if err := parseUint(idStr, &id); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid config id"))
		return
	}

	if isNameStyles(c, id, "") {
		return
	}

	if err := getMiscConfigService().DeleteConfig(miscconfig.DeleteConfigRequest{
		ConfigID: id,
	}); err != nil {
		if errors.Is(err, miscconfig.ErrConfigNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("config not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "config deleted",
	})
}

// ============================================================
// ADMIN AUDIT LOG API
// ============================================================

// AdminAuditLogList - GET /api/v2/admin/audit-logs
func AdminAuditLogList(c *gin.Context) {
	page, pageSize := parsePagination(c)

	// Get filter parameters
	action := c.Query("action")
	excludeAction := c.Query("exclude_action")
	resource := c.Query("resource")
	userIDStr := c.Query("user_id")
	status := c.Query("status")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	// Build filters
	f := auditlog.Filters{
		Action:        action,
		ExcludeAction: excludeAction,
		Resource:      resource,
		Status:        status,
	}

	// Parse optional filters
	if userIDStr != "" {
		var userID uint
		if err := parseUint(userIDStr, &userID); err == nil {
			f.UserID = userID
		}
	}
	if startDate != "" {
		if t, err := time.Parse("2006-01-02", startDate); err == nil {
			f.Start = &t
		}
	}
	if endDate != "" {
		if t, err := time.Parse("2006-01-02", endDate); err == nil {
			f.End = &t
		}
	}

	entries, total, err := auditlog.Default.List(f, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"results":   entries,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AdminAuditLogDetail - GET /api/v2/admin/audit-log/:id
// id is the Redis stream ID (e.g. "1721300000000-0"), not a numeric row ID.
func AdminAuditLogDetail(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, apiUserError("invalid log id"))
		return
	}

	entry, err := auditlog.Default.Get(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if entry == nil {
		c.JSON(http.StatusNotFound, apiUserError("log not found"))
		return
	}

	c.JSON(http.StatusOK, entry)
}
