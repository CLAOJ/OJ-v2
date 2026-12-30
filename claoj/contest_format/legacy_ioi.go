package contest_format

import (
	"fmt"
	"math"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
)

// IOIContestFormat is v1's "ioi" (legacy_ioi.py): the best submission of each
// problem counts, timed by the first one that reached it. "ioi16" adds up the
// best of each batch instead.
type IOIContestFormat struct {
	BaseFormat
}

func (f *IOIContestFormat) UpdateParticipation(p *models.ContestParticipation) error {
	counted, err := onlyCounted(p.ContestID, p.ID)
	if err != nil {
		return err
	}
	var results []struct {
		ProblemID uint // judge_contestproblem.id
		Points    float64
		DateUnix  float64
	}
	if err := db.DB.Raw(`
		SELECT cs.problem_id, cs.points, MIN(UNIX_TIMESTAMP(sub.date)) AS date_unix
		FROM judge_contestsubmission cs
		INNER JOIN judge_submission sub ON sub.id = cs.submission_id
		INNER JOIN (
			SELECT cs.problem_id, MAX(cs.points) AS points
			FROM judge_contestsubmission cs
			INNER JOIN judge_submission sub ON sub.id = cs.submission_id
			WHERE cs.participation_id = ? AND sub.status <> 'SB'`+counted("cs")+`
			GROUP BY cs.problem_id
		) best ON best.problem_id = cs.problem_id AND best.points = cs.points
		WHERE cs.participation_id = ? AND sub.status <> 'SB'`+counted("cs")+`
		GROUP BY cs.problem_id, cs.points
	`, p.ID, p.ID).Scan(&results).Error; err != nil {
		return err
	}

	cumtime, _ := f.Config["cumtime"].(bool)
	start := float64(ParticipationStart(f.Contest, p).Unix())
	formatData := make(models.JSONField)
	var score, total float64
	for _, r := range results {
		dt := 0.0
		if cumtime {
			dt = max(0, r.DateUnix-start)
			if r.Points > 0 {
				total += dt
			}
		}
		score += r.Points
		formatData[fmt.Sprint(r.ProblemID)] = map[string]interface{}{"points": r.Points, "time": dt}
	}
	scale := math.Pow10(f.Contest.PointsPrecision)
	p.Score = math.Round(score*scale) / scale
	p.Cumtime = uint(total)
	p.Tiebreaker = 0
	p.FormatData = formatData
	return db.DB.Save(p).Error
}

func NewIOIFormat(contest *models.Contest, config models.JSONField) ContestFormat {
	return &IOIContestFormat{BaseFormat: BaseFormat{Contest: contest, Config: config}}
}
