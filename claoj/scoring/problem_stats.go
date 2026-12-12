package scoring

import (
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// UpdateProblemStats recomputes judge_problem.user_count and
// judge_problem.ac_rate for one problem, the way v1 did after every judged
// submission (judge/models/problem.py Problem.update_stats, called from
// judge/bridge/judge_handler.py on_grading_end).
//
// acQ is the set of accepted submissions: non-archived submissions of the
// problem, by listed (non-unlisted) profiles, with result 'AC' and full points
// (points >= problem.points, so a partial score does not count).
//
//   - user_count = distinct users in acQ
//   - ac_rate    = 100.0 * count(acQ) / count(base), 0 when base is empty
//
// base is every non-archived submission of the problem by a listed profile.
// DMOJ filters unlisted profiles and archived submissions out of the whole
// queryset, so both the numerator and the denominator use that filter.
//
// Only the two columns are written; the rest of the row is left alone.
func UpdateProblemStats(db *gorm.DB, problemID uint) error {
	var problem models.Problem
	if err := db.Select("id", "points").First(&problem, problemID).Error; err != nil {
		return err
	}

	var stats struct {
		UserCount int
		AcCount   int
		Base      int
	}
	if err := db.Raw(`
		SELECT COUNT(DISTINCT CASE WHEN s.result = 'AC' AND s.points >= ? THEN s.user_id END) AS user_count,
		       COUNT(CASE WHEN s.result = 'AC' AND s.points >= ? THEN 1 END) AS ac_count,
		       COUNT(*) AS base
		FROM judge_submission s
		JOIN judge_profile pr ON pr.id = s.user_id
		WHERE s.problem_id = ? AND s.is_archived = 0 AND pr.is_unlisted = 0
	`, problem.Points, problem.Points, problemID).Scan(&stats).Error; err != nil {
		return err
	}

	acRate := 0.0
	if stats.Base > 0 {
		acRate = 100.0 * float64(stats.AcCount) / float64(stats.Base)
	}

	return db.Exec("UPDATE judge_problem SET user_count = ?, ac_rate = ? WHERE id = ?",
		stats.UserCount, acRate, problemID).Error
}