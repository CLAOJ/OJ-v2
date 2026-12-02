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
		// An AC is full marks: v2 can store contest-submission points on the
		// problem's own scale, so points can't be compared with cp.Points.
		var solved []uint
		if err := db.Table("judge_contestsubmission AS cs").
			Joins("JOIN judge_submission AS s ON s.id = cs.submission_id").
			Where("cs.participation_id = ? AND s.result = ?", p.ParticipationID, "AC").
			Distinct().Pluck("cs.problem_id", &solved).Error; err != nil {
			return false, err
		}
		got := map[uint]bool{}
		for _, id := range solved {
			got[id] = true
		}
		for _, cp := range cps {
			if !got[cp.ID] {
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
				Where("cs.problem_id = ? AND s.result = ?", cp.ID, "AC").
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

func darkHorseValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	var ratings []int
	if err := db.Table("judge_rating").Where("user_id = ?", profileID).
		Order("last_rated ASC, id ASC").Pluck("rating", &ratings).Error; err != nil {
		return 0, err
	}
	for i := 1; i < len(ratings); i++ {
		if ratings[i]-ratings[i-1] >= 300 {
			return 1, nil
		}
	}
	return 0, nil
}

type contestSubRow struct {
	ParticipationID uint
	ProblemID       uint
	Points          float64
	Date            time.Time
	Start           time.Time
	ContestStart    time.Time
	TimeLimit       *int64
}

// reverseSweepValue: rank 1 in a rated default-format contest, won by a
// score-raising submission in the final minute while someone was above.
func reverseSweepValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	return anyPart(db, profileID, func(p ratedPart) (bool, error) {
		if p.Rank != 1 || p.FormatName != "default" {
			return false, nil
		}
		var subs []contestSubRow
		if err := db.Table("judge_contestsubmission AS cs").
			Select("cs.problem_id AS problem_id, cs.points AS points, s.date AS date").
			Joins("JOIN judge_submission AS s ON s.id = cs.submission_id").
			Where("cs.participation_id = ?", p.ParticipationID).
			Order("s.date ASC, s.id ASC").Scan(&subs).Error; err != nil {
			return false, err
		}
		best := map[uint]float64{}
		var lastRaise time.Time
		for _, s := range subs {
			if s.Points > best[s.ProblemID] {
				best[s.ProblemID] = s.Points
				lastRaise = s.Date
			}
		}
		if lastRaise.IsZero() || !inFinalMinute(lastRaise, p.windowEnd()) {
			return false, nil
		}
		return replayAbove(db, p.ContestID, p.ParticipationID, lastRaise)
	})
}

// replayAbove rebuilds the default-format standings from the contest
// submissions made before `before` (as contest_format/default.go scores:
// best points per problem; cumtime = sum of the latest submission time per
// scored problem since the participant's start, per ParticipationStart) and
// reports whether another rated live participant was ranked above winnerPart.
func replayAbove(db *gorm.DB, contestID, winnerPart uint, before time.Time) (bool, error) {
	var rows []contestSubRow
	if err := db.Table("judge_contestsubmission AS cs").
		Select("cs.participation_id AS participation_id, cs.problem_id AS problem_id, "+
			"cs.points AS points, s.date AS date, "+
			"pp.start AS start, c.start_time AS contest_start, c.time_limit AS time_limit").
		Joins("JOIN judge_submission AS s ON s.id = cs.submission_id").
		Joins("JOIN judge_contestparticipation AS pp ON pp.id = cs.participation_id").
		Joins("JOIN judge_contest AS c ON c.id = pp.contest_id").
		// Only rated participants: someone left out of the rating is not
		// someone the winner overtook.
		Joins("JOIN judge_rating AS rr ON rr.participation_id = pp.id").
		Where("pp.contest_id = ? AND pp.virtual = 0 AND pp.is_disqualified = 0", contestID).
		Where("s.date < ?", before).
		Scan(&rows).Error; err != nil {
		return false, err
	}
	type cell struct {
		points float64
		latest time.Time
	}
	cells := map[uint]map[uint]*cell{}
	starts := map[uint]time.Time{}
	for _, r := range rows {
		// As contest_format.ParticipationStart: live participants count from
		// the contest start unless the contest has a personal time limit.
		starts[r.ParticipationID] = r.ContestStart
		if r.TimeLimit != nil {
			starts[r.ParticipationID] = r.Start
		}
		if cells[r.ParticipationID] == nil {
			cells[r.ParticipationID] = map[uint]*cell{}
		}
		c := cells[r.ParticipationID][r.ProblemID]
		if c == nil {
			c = &cell{}
			cells[r.ParticipationID][r.ProblemID] = c
		}
		if r.Points > c.points {
			c.points = r.Points
		}
		if r.Date.After(c.latest) {
			c.latest = r.Date
		}
	}
	standing := func(part uint) (score, cumtime float64) {
		for _, c := range cells[part] {
			score += c.points
			if c.points > 0 {
				if dt := c.latest.Sub(starts[part]).Seconds(); dt > 0 {
					cumtime += dt
				}
			}
		}
		return
	}
	const eps = 1e-9
	ws, wc := standing(winnerPart)
	for part := range cells {
		if part == winnerPart {
			continue
		}
		s, c := standing(part)
		if s > ws+eps || (s > ws-eps && c < wc) {
			return true, nil
		}
	}
	return false, nil
}
