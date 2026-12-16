package v2

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/streak"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// ADMIN STREAK FREEZE GRANTS (a user, or every user, gets Quantity freezes on Day)
// ============================================================

// AdminStreakFreezeList - GET /api/v2/admin/streak-freezes
func AdminStreakFreezeList(c *gin.Context) {
	var grants []models.StreakFreezeGrant
	if err := db.DB.Order("day DESC, id DESC").Find(&grants).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	ids := []uint{}
	for _, g := range grants {
		if g.UserID != nil {
			ids = append(ids, *g.UserID)
		}
	}
	usernames := loadProfileUsernames(ids)
	items := make([]gin.H, len(grants))
	for i, g := range grants {
		items[i] = streakFreezeJSON(g, usernames)
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

// loadProfileUsernames maps judge_profile ids to auth_user usernames in one
// query. Profiles without a matching auth_user are simply absent from the map
// (the page then shows #id only).
func loadProfileUsernames(ids []uint) map[uint]string {
	out := map[uint]string{}
	if len(ids) == 0 {
		return out
	}
	var rows []struct {
		ID       uint
		Username string
	}
	if err := db.DB.Table("judge_profile p").
		Select("p.id AS id, au.username AS username").
		Joins("JOIN auth_user au ON au.id = p.user_id").
		Where("p.id IN ?", ids).
		Scan(&rows).Error; err != nil {
		log.Printf("streak freeze: load usernames: %v", err)
		return out
	}
	for _, r := range rows {
		out[r.ID] = r.Username
	}
	return out
}

type streakFreezeRequest struct {
	Day      string `json:"day" binding:"required"`
	Quantity int    `json:"quantity" binding:"required"`
	Reason   string `json:"reason" binding:"required"`
	Username string `json:"username"`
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
	var userID *uint
	username := strings.TrimSpace(req.Username)
	if username != "" {
		profile, err := profileByUsername(username)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusBadRequest, apiUserError("user not found"))
			} else {
				c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			}
			return
		}
		// StreakFreezeGrant.UserID is a judge_profile id, not an auth_user id.
		id := profile.ID
		userID = &id
	}
	grant := models.StreakFreezeGrant{Day: day, Quantity: req.Quantity, Reason: reason, UserID: userID, CreatedAt: time.Now()}
	if err := db.DB.Create(&grant).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	go refreshStreaks(grant.UserID)
	c.JSON(http.StatusCreated, gin.H{"message": "freeze grant created", "grant": streakFreezeJSON(grant, loadProfileUsernames(grantUserIDs(grant.UserID)))})
}

// AdminStreakFreezeDelete - DELETE /api/v2/admin/streak-freeze/:id
func AdminStreakFreezeDelete(c *gin.Context) {
	id, ok := numericParam(c, "id")
	if !ok {
		return
	}
	var grant models.StreakFreezeGrant
	if err := db.DB.First(&grant, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("freeze grant not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if err := db.DB.Delete(&models.StreakFreezeGrant{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	go refreshStreaks(grant.UserID)
	c.JSON(http.StatusOK, gin.H{"message": "freeze grant deleted"})
}

func grantUserIDs(userID *uint) []uint {
	if userID == nil {
		return nil
	}
	return []uint{*userID}
}

func streakFreezeJSON(g models.StreakFreezeGrant, usernames map[uint]string) gin.H {
	var user any
	if g.UserID != nil {
		user = gin.H{"id": *g.UserID, "username": usernames[*g.UserID]}
	}
	return gin.H{
		"id":         g.ID,
		"day":        g.Day.Format("2006-01-02"),
		"quantity":   g.Quantity,
		"reason":     g.Reason,
		"created_at": g.CreatedAt,
		"user":       user,
	}
}

// refreshStreaks replays a grant (or its removal) so it shows up now, not only
// for users the next sweep happens to touch: a grant on a past day can revive a
// streak the sweep no longer refreshes. userID nil = every cached streak.
// ponytail: serial replay of every row for a global grant; batch it if
// user_streak grows past ~50k.
func refreshStreaks(userID *uint) {
	now := time.Now()
	if userID != nil {
		if _, err := streak.Refresh(db.DB, *userID, now); err != nil {
			log.Printf("streak freeze: refresh profile %d: %v", *userID, err)
		}
		return
	}
	var ids []uint
	if err := db.DB.Model(&models.UserStreak{}).Pluck("user_id", &ids).Error; err != nil {
		log.Printf("streak freeze: list streaks: %v", err)
		return
	}
	for _, id := range ids {
		if _, err := streak.Refresh(db.DB, id, now); err != nil {
			log.Printf("streak freeze: refresh profile %d: %v", id, err)
		}
	}
}
