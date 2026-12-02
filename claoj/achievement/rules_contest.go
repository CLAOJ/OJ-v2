package achievement

import (
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// ratedPart is one of the profile's live participations in a rated contest
// (one with a judge_rating row).
type ratedPart struct {
	ParticipationID uint
	ContestID       uint
	Start           time.Time
	ContestEnd      time.Time
	TimeLimit       *int64 // microseconds
	FormatName      string
	Rank            int
}

func ratedParticipations(db *gorm.DB, profileID uint) ([]ratedPart, error) {
	var parts []ratedPart
	err := db.Table("judge_rating AS r").
		Select("cp.id AS participation_id, c.id AS contest_id, cp.start AS start, "+
			"c.end_time AS contest_end, c.time_limit AS time_limit, c.format_name AS format_name, r.`rank` AS `rank`").
		Joins("JOIN judge_contestparticipation AS cp ON cp.id = r.participation_id").
		Joins("JOIN judge_contest AS c ON c.id = r.contest_id").
		Where("r.user_id = ? AND cp.virtual = 0 AND cp.is_disqualified = 0", profileID).
		Scan(&parts).Error
	return parts, err
}

// windowEnd is when the participant's contest ends: the contest's end, or
// their personal window's end if that comes first.
func (p ratedPart) windowEnd() time.Time {
	end := p.ContestEnd
	if p.TimeLimit != nil && *p.TimeLimit > 0 {
		if own := p.Start.Add(time.Duration(*p.TimeLimit) * time.Microsecond); own.Before(end) {
			end = own
		}
	}
	return end
}

// inFinalMinute: end-60s <= at < end. A submission at end is already late.
func inFinalMinute(at, end time.Time) bool {
	return !at.Before(end.Add(-time.Minute)) && at.Before(end)
}

func anyPart(db *gorm.DB, profileID uint, ok func(ratedPart) (bool, error)) (int, error) {
	parts, err := ratedParticipations(db, profileID)
	if err != nil {
		return 0, err
	}
	for _, p := range parts {
		hit, err := ok(p)
		if err != nil {
			return 0, err
		}
		if hit {
			return 1, nil
		}
	}
	return 0, nil
}

func finishingBlowValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	return anyPart(db, profileID, func(p ratedPart) (bool, error) {
		var dates []time.Time
		if err := db.Table("judge_contestsubmission AS cs").
			Joins("JOIN judge_submission AS s ON s.id = cs.submission_id").
			Where("cs.participation_id = ? AND s.result = ?", p.ParticipationID, "AC").
			Pluck("s.date", &dates).Error; err != nil {
			return false, err
		}
		end := p.windowEnd()
		for _, d := range dates {
			if inFinalMinute(d, end) {
				return true, nil
			}
		}
		return false, nil
	})
}

func contestProblems(db *gorm.DB, contestID uint) ([]models.ContestProblem, error) {
	var cps []models.ContestProblem
	err := db.Where("contest_id = ?", contestID).Find(&cps).Error
	return cps, err
}

func cleanSweepValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	return anyPart(db, profileID, func(p ratedPart) (bool, error) {
		cps, err := contestProblems(db, p.ContestID)
		if err != nil || len(cps) == 0 {
			return false, err
		}
		var best []struct {
			ProblemID uint
			Points    float64
		}
		if err := db.Table("judge_contestsubmission").
			Select("problem_id, MAX(points) AS points").
			Where("participation_id = ?", p.ParticipationID).
			Group("problem_id").Scan(&best).Error; err != nil {
			return false, err
		}
		got := map[uint]float64{}
		for _, b := range best {
			got[b.ProblemID] = b.Points
		}
		for _, cp := range cps {
			if got[cp.ID] < float64(cp.Points) {
				return false, nil
			}
		}
		return true, nil
	})
}

func firstToSolveValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	return anyPart(db, profileID, func(p ratedPart) (bool, error) {
		cps, err := contestProblems(db, p.ContestID)
		if err != nil {
			return false, err
		}
		for _, cp := range cps {
			var first []uint
			if err := db.Table("judge_contestsubmission AS cs").
				Joins("JOIN judge_submission AS s ON s.id = cs.submission_id").
				Joins("JOIN judge_contestparticipation AS pp ON pp.id = cs.participation_id").
				Where("cs.problem_id = ? AND cs.points >= ?", cp.ID, cp.Points).
				Where("pp.virtual = 0 AND pp.is_disqualified = 0").
				Order("s.date ASC, s.id ASC").Limit(1).
				Pluck("cs.participation_id", &first).Error; err != nil {
				return false, err
			}
			if len(first) == 1 && first[0] == p.ParticipationID {
				return true, nil
			}
		}
		return false, nil
	})
}
