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
	"gorm.io/gorm/clause"
)

// ContestJoinRequest handles the request body for joining a contest
type ContestJoinRequest struct {
	Virtual    bool   `json:"virtual"` // If true, start a virtual participation
	AccessCode string `json:"access_code"`
	Strict     bool   `json:"strict"` // the user's choice for a virtual run of a rated or strict contest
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

// ContestJoin handles a user joining a contest or starting a virtual
// participation. Only one contest or mock exam may be active, so another one
// refuses the join, and a refused join leaves nothing behind. Joining the active
// contest again only leads back into it.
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

	joined := func(part *models.ContestParticipation) {
		if part.Virtual > 0 {
			c.JSON(http.StatusOK, gin.H{
				"message":      "successfully started virtual participation",
				"virtual":      true,
				"start_time":   part.RealStart,
				"end_time":     auth.ParticipationEnd(&ct, part),
				"contest_name": ct.Name,
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "successfully joined contest", "spectate": part.Virtual == models.ParticipationSpectate})
	}
	active, activePart, isActive := auth.CurrentLiveParticipation(c)
	if isActive && active.ID == ct.ID {
		joined(activePart)
		return
	}

	ended := !now.Before(ct.EndTime)
	kind := models.ParticipationLive
	if spectator {
		kind = models.ParticipationSpectate
	}
	isNew := true
	if !ended {
		var n int64
		if err := db.DB.Model(&models.ContestParticipation{}).
			Where("contest_id = ? AND user_id = ? AND virtual = ?", ct.ID, profile.ID, kind).Count(&n).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
			return
		}
		isNew = n == 0
	}
	if msg := contestJoinDenied(c, &ct, profile.ID, req.AccessCode, isNew, !ended && !spectator); msg != "" {
		c.JSON(http.StatusForbidden, gin.H{"error": msg})
		return
	}
	mode, err := models.ContestModeOf(db.DB, ct.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "database error"})
		return
	}

	var part *models.ContestParticipation
	var attempt *models.ExamAttempt
	var other *models.Contest
	err = db.InTx(db.DB, func(tx *gorm.DB) error {
		// Starting a mock exam and entering registered users take the same lock.
		var locked models.Profile
		if err := tx.Clauses(forUpdate).Select("id", "current_contest_id").Take(&locked, profile.ID).Error; err != nil {
			return err
		}
		var err error
		if attempt, err = exam.Running(tx, profile.ID, now); err != nil {
			return err
		} else if attempt != nil {
			return errAttemptConflict
		}
		if sameID(locked.CurrentContestID, profile.CurrentContestID) {
			if isActive {
				other = active
			}
		} else { // entered a contest since the check above
			running, runningPart, err := auth.RunningParticipation(tx, profile.ID, now)
			if err != nil {
				return err
			}
			if running != nil && running.ID == ct.ID {
				part = runningPart
				return nil
			}
			other = running
		}
		if other != nil {
			return errAttemptConflict
		}
		if ended {
			part, err = startVirtual(tx, ct.ID, profile.ID, now, req.Strict && (ct.IsRated || mode.Strict))
		} else {
			part, err = enterRunning(tx, &ct, profile.ID, now, kind)
		}
		if err != nil {
			return err
		}
		return tx.Model(&models.Profile{}).Where("id = ?", profile.ID).Update("current_contest_id", part.ID).Error
	})
	switch {
	case errors.Is(err, errAttemptConflict) && attempt != nil:
		c.JSON(http.StatusConflict, attemptRunningError(attempt))
	case errors.Is(err, errAttemptConflict):
		c.JSON(http.StatusConflict, contestRunningError("contest_running", "leave the contest you are in before you join another one", other))
	case errors.Is(err, errContestLeft):
		body := apiUserError("you left this contest and cannot come back before it ends")
		body["code"] = "contest_left"
		c.JSON(http.StatusForbidden, body)
	case err != nil:
		log.Printf("contest join %s: %v", ct.Key, err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to join contest"})
	default:
		refreshUserCount(ct.ID)
		joined(part)
	}
}

var errContestLeft = errors.New("the user left this strict contest")

// startVirtual numbers a new virtual run after the user's last one.
func startVirtual(tx *gorm.DB, contestID, profileID uint, now time.Time, strict bool) (*models.ContestParticipation, error) {
	var maxVirtual int
	if err := tx.Model(&models.ContestParticipation{}).Where("contest_id = ? AND user_id = ?", contestID, profileID).
		Select("COALESCE(MAX(virtual), 0)").Scan(&maxVirtual).Error; err != nil {
		return nil, err
	}
	part := models.ContestParticipation{ContestID: contestID, UserID: profileID, RealStart: now, Virtual: max(maxVirtual+1, 1)}
	if err := tx.Create(&part).Error; err != nil || !strict {
		return &part, err
	}
	return &part, tx.Create(&models.ContestParticipationState{ParticipationID: part.ID, Strict: true}).Error
}

// enterRunning resumes or creates a live or spectating participation.
func enterRunning(tx *gorm.DB, ct *models.Contest, profileID uint, now time.Time, kind int) (*models.ContestParticipation, error) {
	var found []models.ContestParticipation
	if err := tx.Where("contest_id = ? AND user_id = ? AND virtual = ?", ct.ID, profileID, kind).Limit(1).Find(&found).Error; err != nil {
		return nil, err
	}
	if len(found) == 0 {
		part := models.ContestParticipation{ContestID: ct.ID, UserID: profileID, RealStart: now, Virtual: kind}
		return &part, tx.Create(&part).Error
	}
	part := found[0]
	state, err := models.ParticipationState(tx, part.ID)
	if err != nil {
		return nil, err
	}
	if state.LeftAt != nil {
		return nil, errContestLeft
	}
	if now.Before(auth.ParticipationEnd(ct, &part)) {
		return &part, nil
	}
	// The live window ran out (time-limited contest): v1 re-joins as a
	// spectator instead of resuming the finished participation.
	spec := models.ContestParticipation{ContestID: ct.ID, UserID: profileID, Virtual: models.ParticipationSpectate}
	var spectating models.ContestParticipation
	err = tx.Where(&spec, "ContestID", "UserID", "Virtual").
		Attrs(models.ContestParticipation{RealStart: now}).FirstOrCreate(&spectating).Error
	return &spectating, err
}

func sameID(a, b *uint) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

// refreshUserCount runs v1's update_user_count after a join. The join already
// happened, so a failure is only logged.
func refreshUserCount(contestID uint) {
	if err := models.RefreshContestUserCount(db.DB, contestID); err != nil {
		log.Printf("contest join: user count for contest %d: %v", contestID, err)
	}
}

func attemptRunningError(attempt *models.ExamAttempt) gin.H {
	body := apiUserError("finish your mock exam before you join a contest")
	body["code"] = "attempt_running"
	if exams, err := publicExams([]models.ExamAttempt{*attempt}); err == nil {
		body["exam"] = newAttemptExam(*attempt, exams)
	}
	return body
}

// contestRunningError names the contest that is in the way.
func contestRunningError(code, message string, ct *models.Contest) gin.H {
	body := apiUserError(message)
	body["code"] = code
	if ct != nil {
		body["contest"] = gin.H{"key": ct.Key, "name": ct.Name}
	}
	return body
}

// ContestLeave - POST /api/v2/contest/:key/leave
// v1 ContestLeave (judge/views/contests.py:542) detaches the caller's current
// contest pointer; the participation row (scoreboard entry, contest
// submissions, rating) is left intact so a re-join resumes it. Leaving a strict
// contest is final, and leaving a virtual run ends it.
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

	var part []models.ContestParticipation
	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		var locked models.Profile
		if err := tx.Clauses(forUpdate).Select("id", "current_contest_id").Take(&locked, profileID).Error; err != nil {
			return err
		}
		if locked.CurrentContestID == nil {
			return nil
		}
		if err := tx.Where("id = ? AND contest_id = ?", *locked.CurrentContestID, ct.ID).Find(&part).Error; err != nil || len(part) == 0 {
			return err
		}
		now := time.Now().Truncate(time.Microsecond)
		if now.Before(auth.ParticipationEnd(&ct, &part[0])) {
			mode, err := models.ContestModeOf(tx, ct.ID)
			if err != nil {
				return err
			}
			state, err := models.ParticipationState(tx, part[0].ID)
			if err != nil {
				return err
			}
			if part[0].Virtual > 0 || auth.StrictParticipation(&ct, &part[0], mode, state) {
				state.LeftAt = &now
				if err := tx.Clauses(clause.OnConflict{UpdateAll: true}).Create(&state).Error; err != nil {
					return err
				}
			}
		}
		return tx.Model(&models.Profile{}).Where("id = ?", profileID).Update("current_contest_id", nil).Error
	})
	switch {
	case err != nil:
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
	case len(part) == 0:
		c.JSON(http.StatusNotFound, apiUserError("you are not in this contest"))
	default:
		c.JSON(http.StatusOK, gin.H{"message": "successfully left contest"})
	}
}

// MyContest - GET /api/me/contest, for the clock and the way back: the contest
// the caller is in now.
func MyContest(c *gin.Context) {
	now := time.Now()
	a := auth.CurrentContest(c)
	if a == nil {
		c.JSON(http.StatusOK, gin.H{"now": now, "contest": nil})
		return
	}
	var rows []struct {
		ID   uint
		Code string
	}
	if err := db.DB.Model(&models.Problem{}).Select("id", "code").Where("id IN ?", a.ProblemIDs).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	codes := make(map[uint]string, len(rows))
	for _, r := range rows {
		codes[r.ID] = r.Code
	}
	problems := []string{}
	// Editors and testers may be in before the start, and see the problems anyway.
	for _, id := range a.ProblemIDs {
		if code, ok := codes[id]; ok {
			problems = append(problems, code)
		}
	}
	p := a.Participation
	c.JSON(http.StatusOK, gin.H{"now": now, "contest": gin.H{
		"key": a.Contest.Key, "name": a.Contest.Name, "virtual": p.Virtual > 0, "spectating": p.Virtual < 0,
		"strict": a.Strict, "delayed_results": a.Mode.DelayedResults, "use_clarifications": a.Contest.UseClarifications,
		"started_at": p.RealStart, "ends_at": auth.ParticipationEnd(a.Contest, p), "problems": problems,
	}})
}
