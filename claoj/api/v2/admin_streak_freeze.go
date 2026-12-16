package v2

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/streak"
	"github.com/gin-gonic/gin"
)

// ============================================================
// ADMIN STREAK FREEZE GRANTS (every user gets Quantity freezes on Day)
// ============================================================

// AdminStreakFreezeList - GET /api/v2/admin/streak-freezes
func AdminStreakFreezeList(c *gin.Context) {
	var grants []models.StreakFreezeGrant
	if err := db.DB.Order("day DESC, id DESC").Find(&grants).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	items := make([]gin.H, len(grants))
	for i, g := range grants {
		items[i] = streakFreezeJSON(g)
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

type streakFreezeRequest struct {
	Day      string `json:"day" binding:"required"`
	Quantity int    `json:"quantity" binding:"required"`
	Reason   string `json:"reason" binding:"required"`
}

// AdminStreakFreezeCreate - POST /api/v2/admin/streak-freezes
func AdminStreakFreezeCreate(c *gin.Context) {
	var req streakFreezeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}
	day, err := time.Parse("2006-01-02", req.Day)
	if err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("day must be YYYY-MM-DD"))
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if req.Quantity < 1 || req.Quantity > 10 {
		c.JSON(http.StatusBadRequest, apiUserError("quantity must be between 1 and 10"))
		return
	}
	if reason == "" || len(reason) > 255 {
		c.JSON(http.StatusBadRequest, apiUserError("reason is required (max 255 characters)"))
		return
	}
	grant := models.StreakFreezeGrant{Day: day, Quantity: req.Quantity, Reason: reason, CreatedAt: time.Now()}
	if err := db.DB.Create(&grant).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	go refreshAllStreaks()
	c.JSON(http.StatusCreated, gin.H{"message": "freeze grant created", "grant": streakFreezeJSON(grant)})
}

// AdminStreakFreezeDelete - DELETE /api/v2/admin/streak-freeze/:id
func AdminStreakFreezeDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	result := db.DB.Delete(&models.StreakFreezeGrant{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, apiError(result.Error.Error()))
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, apiUserError("freeze grant not found"))
		return
	}
	go refreshAllStreaks()
	c.JSON(http.StatusOK, gin.H{"message": "freeze grant deleted"})
}

func streakFreezeJSON(g models.StreakFreezeGrant) gin.H {
	return gin.H{
		"id":         g.ID,
		"day":        g.Day.Format("2006-01-02"),
		"quantity":   g.Quantity,
		"reason":     g.Reason,
		"created_at": g.CreatedAt,
	}
}

// refreshAllStreaks replays every cached streak so a grant (or its removal)
// shows up now, not only for users the next sweep happens to touch: a grant on
// a past day can revive a streak the sweep no longer refreshes.
// ponytail: serial replay of every row; batch it if user_streak grows past ~50k.
func refreshAllStreaks() {
	var ids []uint
	if err := db.DB.Model(&models.UserStreak{}).Pluck("user_id", &ids).Error; err != nil {
		log.Printf("streak freeze: list streaks: %v", err)
		return
	}
	now := time.Now()
	for _, id := range ids {
		if _, err := streak.Refresh(db.DB, id, now); err != nil {
			log.Printf("streak freeze: refresh profile %d: %v", id, err)
		}
	}
}
