package v2

import (
	"crypto/subtle"
	"errors"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ContestJoinRequest handles the request body for joining a contest
type ContestJoinRequest struct {
	Virtual    bool   `json:"virtual"` // If true, start a virtual participation
	AccessCode string `json:"access_code"`
}

// contestJoinDenied mirrors v1 ContestJoin's gates: contest bans apply to every
// join (superusers excepted), and a new participation needs the access code
// unless the caller can edit the contest. limitOrgs adds v1's
// is_live_joinable_by organization check for a new live participation.
// Returns "" when the join may proceed.
func contestJoinDenied(c *gin.Context, ct *models.Contest, profileID uint, code string, isNew, limitOrgs bool) string {
	if !auth.GetAccess(c).IsSuperuser {
		var banned int64
		db.DB.Table("judge_contest_banned_users").Where("contest_id = ? AND profile_id = ?", ct.ID, profileID).Count(&banned)
		if banned > 0 {
			return "you are banned from joining this contest"
		}
	}
	if !isNew || auth.CanEditContest(c, ct) {
		return ""
	}
	if ct.AccessCode != "" && subtle.ConstantTimeCompare([]byte(code), []byte(ct.AccessCode)) != 1 {
		return "access code required"
	}
	if limitOrgs && ct.LimitJoinOrganizations {
		var member int64
		db.DB.Table("judge_contest_join_organizations jo").
			Joins("JOIN judge_profile_organizations po ON po.organization_id = jo.organization_id").
			Where("jo.contest_id = ? AND po.profile_id = ?", ct.ID, profileID).Count(&member)
		if member == 0 {
			return "this contest is limited to members of specific organizations"
		}
	}
	return ""
}

// ContestJoin handles a user joining a contest or starting a virtual participation.
// POST /api/v2/contest/:key/join
func ContestJoin(c *gin.Context) {
	key := c.Param("key")

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "user ID missing"})
		return
	}

	var ct models.Contest
	if err := db.DB.Preload("Authors").Preload("Curators").Where("`key` = ?", key).First(&ct).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "contest not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	// Do not allow joining a contest the user cannot see (organization-private
	// / hidden). 404 to avoid revealing its existence.
	if !auth.CanViewContest(c, &ct) {
		c.JSON(http.StatusNotFound, gin.H{"error": "contest not found"})
		return
	}

	now := time.Now()

	// Parse request body
	var req ContestJoinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		// For backward compatibility, treat missing body as regular join
		req.Virtual = false
	}

	// Virtual participation can only be started after the contest has ended
	if req.Virtual {
		// Check if contest has ended
		if now.Before(ct.EndTime) {
			c.JSON(http.StatusForbidden, gin.H{"error": "virtual participation can only be started after the contest ends"})
			return
		}

		// Fetch user profile
		var profile models.Profile
		if err := db.DB.Where("user_id = ?", userID).First(&profile).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "profile not found"})
			return
		}

		// Check if user already has a virtual participation for this contest
		var existingPart models.ContestParticipation
		err := db.DB.Where("contest_id = ? AND user_id = ? AND virtual > 0", ct.ID, profile.ID).First(&existingPart).Error
		if err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "already have a virtual participation for this contest"})
			return
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		if msg := contestJoinDenied(c, &ct, profile.ID, req.AccessCode, true, false); msg != "" {
			c.JSON(http.StatusForbidden, gin.H{"error": msg})
			return
		}

		// Create virtual participation
		// Virtual participation starts at the current time, but simulates the contest duration
		part := models.ContestParticipation{
			ContestID:      ct.ID,
			UserID:         profile.ID,
			RealStart:      now, // Actual time when virtual participation started
			Score:          0,
			Cumtime:        0,
			Virtual:        1, // 1 = virtual participation (positive number indicates virtual)
			FormatData:     nil,
			IsDisqualified: false,
			Tiebreaker:     0,
		}

		if err := db.DB.Create(&part).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start virtual participation"})
			return
		}
		// v1 ContestJoin sets profile.current_contest to the participation so
		// "leave contest" can detach the session without deleting the scoreboard
		// row (ContestLeave only clears the pointer).
		if err := db.DB.Model(&models.Profile{}).Where("id = ?", profile.ID).
			Update("current_contest_id", part.ID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start virtual participation"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":      "successfully started virtual participation",
			"virtual":      true,
			"start_time":   now,
			"end_time":     now.Add(ct.EndTime.Sub(ct.StartTime)), // Virtual end time based on original duration
			"contest_name": ct.Name,
		})
		return
	}

	// Regular participation - contest must be active
	if now.Before(ct.StartTime) || now.After(ct.EndTime) {
		c.JSON(http.StatusForbidden, gin.H{"error": "contest is not active"})
		return
	}

	// Fetch user profile
	var profile models.Profile
	if err := db.DB.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "profile not found"})
		return
	}

	// Check for existing participation (live or spectate)
	var part models.ContestParticipation
	err := db.DB.Where("contest_id = ? AND user_id = ?", ct.ID, profile.ID).First(&part).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if msg := contestJoinDenied(c, &ct, profile.ID, req.AccessCode, err != nil, true); msg != "" {
		c.JSON(http.StatusForbidden, gin.H{"error": msg})
		return
	}
	if err == nil {
		// v1 re-join resumes the existing participation: it re-points
		// current_contest at it instead of failing.
		if err := db.DB.Model(&models.Profile{}).Where("id = ?", profile.ID).
			Update("current_contest_id", part.ID).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to join contest"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "successfully joined contest"})
		return
	}

	// Create participation
	part = models.ContestParticipation{
		ContestID:      ct.ID,
		UserID:         profile.ID,
		Score:          0,
		Cumtime:        0,
		Virtual:        0,
		FormatData:     nil,
		IsDisqualified: false,
		Tiebreaker:     0,
	}

	if err := db.DB.Create(&part).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to join contest"})
		return
	}
	if err := db.DB.Model(&models.Profile{}).Where("id = ?", profile.ID).
		Update("current_contest_id", part.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to join contest"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "successfully joined contest"})
}

// ContestLeave - POST /api/v2/contest/:key/leave
// v1 ContestLeave (judge/views/contests.py:542) detaches the caller's current
// contest pointer; the participation row (scoreboard entry, contest
// submissions, rating) is left intact so a re-join resumes it. It does not
// refuse mid-contest, so neither do we.
func ContestLeave(c *gin.Context) {
	key := c.Param("key")

	var ct models.Contest
	if err := db.DB.Where("`key` = ?", key).First(&ct).Error; err != nil {
		c.JSON(http.StatusNotFound, apiUserError("contest not found"))
		return
	}
	profileID, ok := auth.CurrentProfileID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, apiUserError("unauthorized"))
		return
	}

	var profile models.Profile
	if err := db.DB.Select("id", "current_contest_id").First(&profile, profileID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	if profile.CurrentContestID == nil {
		c.JSON(http.StatusNotFound, apiUserError("you are not in this contest"))
		return
	}
	var count int64
	db.DB.Model(&models.ContestParticipation{}).
		Where("id = ? AND contest_id = ?", *profile.CurrentContestID, ct.ID).
		Count(&count)
	if count == 0 {
		c.JSON(http.StatusNotFound, apiUserError("you are not in this contest"))
		return
	}

	if err := db.DB.Model(&models.Profile{}).Where("id = ?", profileID).
		Update("current_contest_id", nil).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "successfully left contest"})
}
