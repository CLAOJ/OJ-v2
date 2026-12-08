package v2

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/streak"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// UserStreak - GET /api/v2/user/:user/streak
// The streak row for a profile; a user who was never replayed gets zeros.
func UserStreak(c *gin.Context) {
	var profile models.Profile
	if err := db.DB.
		Joins("JOIN auth_user au ON au.id = judge_profile.user_id").
		Where("au.username = ?", c.Param("user")).
		First(&profile).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("user not found"))
		return
	}

	resp := gin.H{
		"current":      0,
		"longest":      0,
		"freezes":      0,
		"state":        "normal",
		"grace_until":  nil,
		"solved_today": false,
		"frozen_days":  []string{},
	}

	var row models.UserStreak
	err := db.DB.Where("user_id = ?", profile.ID).First(&row).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	// Calendar days follow the profile's timezone, as the streak does.
	loc := time.UTC
	if l, lerr := time.LoadLocation(profile.Timezone); lerr == nil {
		loc = l
	}
	today := time.Now().In(loc)
	if err == nil {
		// Stored dates are calendar days: format them as stored, in UTC.
		var graceUntil any
		if row.GraceUntil != nil {
			graceUntil = row.GraceUntil.Format("2006-01-02")
		}
		frozen := []string{}
		if row.FrozenDays != "" {
			if err := json.Unmarshal([]byte(row.FrozenDays), &frozen); err != nil {
				c.JSON(http.StatusInternalServerError, apiError(err.Error()))
				return
			}
		}
		resp = gin.H{
			"current":      row.Current,
			"longest":      row.Longest,
			"freezes":      row.Freezes,
			"state":        row.State,
			"grace_until":  graceUntil,
			"solved_today": row.LastSolveDay != nil && row.LastSolveDay.Format("2006-01-02") == today.Format("2006-01-02"),
			"frozen_days":  frozen,
		}
	}

	counts, err := streak.SolvedCounts(db.DB, profile.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	y, m, d := today.Date()
	resp["solved_counts"] = counts
	resp["today"] = today.Format("2006-01-02")
	resp["day_ends_at"] = time.Date(y, m, d+1, 0, 0, 0, 0, loc).Format(time.RFC3339)
	c.JSON(http.StatusOK, resp)
}

// StreakLeaderboard - GET /api/v2/streaks/leaderboard
// Same envelope as the rating leaderboard; unlisted and zero-current profiles
// are left out.
func StreakLeaderboard(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if limit < 1 || limit > 100 {
		limit = 50
	}

	base := func() *gorm.DB {
		return db.DB.Table("user_streak AS us").
			Joins("JOIN judge_profile AS jp ON jp.id = us.user_id").
			Joins("JOIN auth_user AS au ON au.id = jp.user_id").
			Where("us.current > 0 AND jp.is_unlisted = ?", false)
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	var rows []struct {
		Username string
		Current  int
		Longest  int
	}
	if err := base().
		Select("au.username, us.current, us.longest").
		Order("us.current DESC, us.longest DESC, au.username ASC").
		Offset((page - 1) * limit).
		Limit(limit).
		Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type StreakEntry struct {
		Rank     int    `json:"rank"`
		Username string `json:"username"`
		Current  int    `json:"current"`
		Longest  int    `json:"longest"`
	}
	entries := make([]StreakEntry, len(rows))
	for i, r := range rows {
		var ahead int64
		base().Where(`
			us.current > ? OR (us.current = ? AND us.longest > ?)
			OR (us.current = ? AND us.longest = ? AND au.username < ?)`,
			r.Current, r.Current, r.Longest, r.Current, r.Longest, r.Username,
		).Count(&ahead)
		entries[i] = StreakEntry{
			Rank:     int(ahead) + 1,
			Username: r.Username,
			Current:  r.Current,
			Longest:  r.Longest,
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"total": total,
		"page":  page,
		"limit": limit,
		"data":  entries,
	})
}
