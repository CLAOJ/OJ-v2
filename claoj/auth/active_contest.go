package auth

import (
	"log"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// StrictParticipation reports whether the participation keeps its user inside
// the contest: a live one of a rated or strict contest, a virtual one that was
// started as strict, never a spectator.
func StrictParticipation(ct *models.Contest, p *models.ContestParticipation, mode models.ContestMode, state models.ContestParticipationState) bool {
	switch {
	case p.Virtual < 0:
		return false
	case p.Virtual > 0:
		return state.Strict
	}
	return ct.IsRated || mode.Strict
}

// ResultsDue is when the results of a participation in a contest with delayed
// results come out: at the end of a virtual run, else at the end of the contest,
// also for someone whose own time is over sooner.
func ResultsDue(ct *models.Contest, p *models.ContestParticipation, state models.ContestParticipationState) time.Time {
	if p.Virtual <= 0 {
		return ct.EndTime
	}
	end := ParticipationEnd(ct, p)
	if state.LeftAt != nil && state.LeftAt.Before(end) {
		return *state.LeftAt
	}
	return end
}

// RunningParticipation is the profile's current participation while its time
// runs, nil without one. Unlike CurrentLiveParticipation it does not ask
// whether the user may still view the contest.
func RunningParticipation(tx *gorm.DB, profileID uint, now time.Time) (*models.Contest, *models.ContestParticipation, error) {
	var parts []models.ContestParticipation
	if err := tx.Where("id = (SELECT current_contest_id FROM judge_profile WHERE id = ?) AND user_id = ?", profileID, profileID).
		Limit(1).Find(&parts).Error; err != nil || len(parts) == 0 {
		return nil, nil, err
	}
	var ct models.Contest
	if err := tx.Take(&ct, parts[0].ContestID).Error; err != nil {
		return nil, nil, err
	}
	if !now.Before(ParticipationEnd(&ct, &parts[0])) {
		return nil, nil, nil
	}
	return &ct, &parts[0], nil
}

// ContestCommentsLocked reports whether a contest that takes questions instead
// of comments ("No comments") keeps the viewer from commenting on its page: for
// everyone while it runs, and in a virtual run (v1 ContestDetail.is_comment_locked).
func ContestCommentsLocked(c *gin.Context, ct *models.Contest) bool {
	if !ct.UseClarifications || HasPerm(c, "judge.override_comment_lock") {
		return false
	}
	if now := time.Now(); !now.Before(ct.StartTime) && now.Before(ct.EndTime) {
		return true
	}
	live, ok := CurrentLiveContest(c)
	return ok && live.ID == ct.ID
}

// ActiveContest is the contest the viewer is in now.
type ActiveContest struct {
	Contest       *models.Contest
	Participation *models.ContestParticipation
	Mode          models.ContestMode
	Strict        bool
	ProblemIDs    []uint // in the contest's order
	Err           error  // the rest could not be read
}

// CurrentContest is the viewer's active contest, nil without one. It is read
// once per request.
func CurrentContest(c *gin.Context) *ActiveContest {
	if v, ok := c.Get("current_active_contest"); ok {
		return v.(*ActiveContest)
	}
	var active *ActiveContest
	if ct, part, ok := CurrentLiveParticipation(c); ok {
		a := ActiveContest{Contest: ct, Participation: part}
		var state models.ContestParticipationState
		var err error
		if a.Mode, err = models.ContestModeOf(db.DB, ct.ID); err == nil {
			state, err = models.ParticipationState(db.DB, part.ID)
		}
		if err == nil {
			err = db.DB.Model(&models.ContestProblem{}).Where("contest_id = ?", ct.ID).Order("`order`, id").
				Pluck("problem_id", &a.ProblemIDs).Error
		}
		if err != nil {
			log.Printf("auth: active contest %s: %v", ct.Key, err)
			a.Err = err
		}
		a.Strict = StrictParticipation(ct, part, a.Mode, state)
		active = &a
	}
	c.Set("current_active_contest", active)
	return active
}
