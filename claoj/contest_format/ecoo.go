package contest_format

import (
	"fmt"
	"math"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
)

type ECOOContestFormat struct {
	BaseFormat
}

func (f *ECOOContestFormat) UpdateParticipation(p *models.ContestParticipation) error {
	counted, err := onlyCounted(p.ContestID, p.ID)
	if err != nil {
		return err
	}

	var results []struct {
		ProblemID     uint
		ProblemPoints float64
		Points        float64
		DateUnix      int64
		SubCount      int64
	}

	// ECOO uses the score on the LAST non-CE/IE submission.
	// Plus bonuses for first AC and time.
	// Key by ContestProblem.id (cp.id), matching DMOJ and GetProblemBreakdown.
	// Full points are the contest's (cs.points is on that scale), not the problem's
	// own as in v1, which gave the first AC bonus to partial scores.
	err = db.DB.Raw(`
		SELECT cp.id as problem_id, cp.points as problem_points, cs.points, CEILING(UNIX_TIMESTAMP(sub.date)) as date_unix,
		       (SELECT COUNT(*) FROM judge_contestsubmission cs2 
		        JOIN judge_submission sub2 ON sub2.id = cs2.submission_id 
		        WHERE cs2.problem_id = cp.id AND cs2.participation_id = ? AND sub2.result NOT IN ('IE', 'CE')`+counted("cs2")+`) as sub_count
		FROM judge_contestproblem cp
		JOIN judge_contestsubmission cs ON cs.problem_id = cp.id AND cs.participation_id = ?`+counted("cs")+`
		JOIN judge_submission sub ON sub.id = cs.submission_id
		WHERE sub.date = (
			SELECT MAX(sub3.date)
			FROM judge_contestsubmission cs3
			JOIN judge_submission sub3 ON sub3.id = cs3.submission_id
			WHERE cs3.problem_id = cp.id AND cs3.participation_id = ? AND sub3.result NOT IN ('IE', 'CE')`+counted("cs3")+`
		)
	`, p.ID, p.ID, p.ID).Scan(&results).Error

	if err != nil {
		return err
	}

	firstAcBonus := 10.0
	if val, ok := f.Config["first_ac_bonus"].(float64); ok {
		firstAcBonus = val
	}
	timeBonus := 5.0
	if val, ok := f.Config["time_bonus"].(float64); ok {
		timeBonus = val
	}
	cumtimeEnabled := false
	if val, ok := f.Config["cumtime"].(bool); ok {
		cumtimeEnabled = val
	}

	formatData := make(models.JSONField)
	var totalScore float64
	var totalCumtime float64

	start := float64(ParticipationStart(f.Contest, p).Unix())

	for _, res := range results {
		dt := float64(res.DateUnix) - start
		if dt < 0 {
			dt = 0
		}

		bonus := 0.0
		if res.Points > 0 {
			// First AC bonus: only if exactly 1 submission and it's full points
			if res.SubCount == 1 && res.Points >= res.ProblemPoints {
				bonus += firstAcBonus
			}
			// Time bonus: for every X minutes before the end of their own window
			if timeBonus > 0 {
				rem := ParticipationEnd(f.Contest, p).Unix() - res.DateUnix
				if rem > 0 {
					bonus += math.Floor(float64(rem) / 60.0 / timeBonus)
				}
			}
		}

		formatData[fmt.Sprint(res.ProblemID)] = map[string]interface{}{
			"points": res.Points,
			"time":   dt,
			"bonus":  bonus,
		}

		totalScore += res.Points + bonus
		if cumtimeEnabled {
			totalCumtime += dt
		}
	}

	p.Score = math.Round(totalScore*math.Pow10(f.Contest.PointsPrecision)) / math.Pow10(f.Contest.PointsPrecision)
	p.Cumtime = uint(totalCumtime)
	p.FormatData = formatData

	return db.DB.Save(p).Error
}

func NewECOOFormat(contest *models.Contest, config models.JSONField) ContestFormat {
	return &ECOOContestFormat{
		BaseFormat: BaseFormat{
			Contest: contest,
			Config:  config,
		},
	}
}
