package v2

import (
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/exam"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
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

	if auth.CurrentAttempt(c) != nil {
		c.JSON(http.StatusConflict, attemptRunningError())
		return
	}

	now := time.Now()

	// The body is optional; "virtual" is accepted for compatibility but, as in
	// v1, an ended contest always starts a virtual participation and a running
	// one never does.
	var req ContestJoinRequest
	_ = c.ShouldBindJSON(&req)

	var profile models.Profile
	if err := db.DB.Where("user_id = ?", userID).First(&profile).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "profile not found"})
		return
	}

	// Starting a virtual participation of an ended contest is practice
	// (`submit`); joining a running contest is `contest` (spectators too: the
	// join still registers them for the contest).
	joinKind := restriction.KindContest
	if !now.Before(ct.EndTime) {
		joinKind = restriction.KindSubmit
	}
	row, err := restriction.Active(db.DB, profile.ID, joinKind, now)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	if row != nil {
		auth.RestrictedJSON(c, row)
		return
	}

	// v1 ContestJoin.join_contest: editors and testers may enter before the
	// start, as spectators.
	spectator := auth.CanEditContest(c, &ct) || auth.IsContestTester(c, &ct)
	if now.Before(ct.StartTime) && !spectator {
		c.JSON(http.StatusForbidden, gin.H{"error": "contest is not active"})
		return
	}

	var part models.ContestParticipation
	if !now.Before(ct.EndTime) {
		// Ended: always a new virtual participation numbered after the last.
		if msg := contestJoinDenied(c, &ct, profile.ID, req.AccessCode, true, false); msg != "" {
			c.JSON(http.StatusForbidden, gin.H{"error": msg})
			return
		}
		err := db.DB.Transaction(func(tx *gorm.DB) error {
			var maxVirtual int
			tx.Model(&models.ContestParticipation{}).Where("contest_id = ? AND user_id = ?", ct.ID, profile.ID).
				Select("COALESCE(MAX(virtual), 0)").Scan(&maxVirtual)
			part = models.ContestParticipation{ContestID: ct.ID, UserID: profile.ID, RealStart: now, Virtual: max(maxVirtual+1, 1)}
			return tx.Create(&part).Error
		})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to start virtual participation"})
			return
		}
		if !setCurrentContest(c, profile.ID, part.ID) {
			return
		}
		refreshUserCount(ct.ID)
		c.JSON(http.StatusOK, gin.H{
			"message":      "successfully started virtual participation",
			"virtual":      true,
			"start_time":   now,
			"end_time":     auth.ParticipationEnd(&ct, &part),
			"contest_name": ct.Name,
		})
		return
	}

	virtual := models.ParticipationLive
	if spectator {
		virtual = models.ParticipationSpectate
	}
	err = db.DB.Where("contest_id = ? AND user_id = ? AND virtual = ?", ct.ID, profile.ID, virtual).First(&part).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}
	isNew := err != nil
	if msg := contestJoinDenied(c, &ct, profile.ID, req.AccessCode, isNew, !spectator); msg != "" {
		c.JSON(http.StatusForbidden, gin.H{"error": msg})
		return
	}
	if isNew {
		part = models.ContestParticipation{ContestID: ct.ID, UserID: profile.ID, RealStart: now, Virtual: virtual}
		if err := db.DB.Create(&part).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to join contest"})
			return
		}
	} else if !now.Before(auth.ParticipationEnd(&ct, &part)) {
		// The live window ran out (time-limited contest): v1 re-joins as a
		// spectator instead of resuming the finished participation.
		spec := models.ContestParticipation{ContestID: ct.ID, UserID: profile.ID, Virtual: models.ParticipationSpectate}
		if err := db.DB.Where(&spec, "ContestID", "UserID", "Virtual").
			Attrs(models.ContestParticipation{RealStart: now}).FirstOrCreate(&part).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to join contest"})
			return
		}
	}
	if !setCurrentContest(c, profile.ID, part.ID) {
		return
	}
	refreshUserCount(ct.ID)
	c.JSON(http.StatusOK, gin.H{"message": "successfully joined contest", "spectate": part.Virtual == models.ParticipationSpectate})
}

// refreshUserCount runs v1's update_user_count after a join. The join already
// happened, so a failure is only logged.
func refreshUserCount(contestID uint) {
	if err := models.RefreshContestUserCount(db.DB, contestID); err != nil {
		log.Printf("contest join: user count for contest %d: %v", contestID, err)
	}
}

func attemptRunningError() gin.H {
	body := apiUserError("finish your mock exam before you join a contest")
	body["code"] = "attempt_running"
	return body
}

// setCurrentContest points profile.current_contest at the participation, as
// v1 ContestJoin does; it writes the error response and returns false on failure.
func setCurrentContest(c *gin.Context, profileID, participationID uint) bool {
	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		// Starting a mock exam takes the same lock (ExamAttemptStart).
		if err := lockRow(tx, &models.Profile{}, profileID, http.StatusNotFound, "profile not found"); err != nil {
			return err
		}
		if running, err := exam.Running(tx, profileID, time.Now()); err != nil {
			return err
		} else if running != nil {
			return errAttemptConflict
		}
		return tx.Model(&models.Profile{}).Where("id = ?", profileID).Update("current_contest_id", participationID).Error
	})
	if errors.Is(err, errAttemptConflict) {
		c.JSON(http.StatusConflict, attemptRunningError())
		return false
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to join contest"})
		return false
	}
	return true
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
