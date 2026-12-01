package achievement

import (
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// Recompute sets every rule-backed level to exactly the current value: it may
// lower a level and deletes a badge that falls to level 0. Manual awards are
// left alone, and no notification is sent (this is a correction, not a gain).
func Recompute(db *gorm.DB, profileID uint) error {
	var list []models.Achievement
	if err := db.Where("active = ?", true).Order("id ASC").Find(&list).Error; err != nil {
		return err
	}
	for _, a := range list {
		r := ruleFor(a)
		if r == nil {
			continue
		}
		value, err := r.Value(db, profileID, a)
		if err != nil {
			return err
		}
		level := levelFor(a.Thresholds(), value)

		var existing models.UserAchievement
		if err := db.Where("user_id = ? AND achievement_id = ?", profileID, a.ID).
			Limit(1).Find(&existing).Error; err != nil {
			return err
		}
		if level <= 0 {
			if existing.ID != 0 {
				if err := db.Delete(&models.UserAchievement{}, existing.ID).Error; err != nil {
					return err
				}
			}
			continue
		}
		if existing.ID == 0 || existing.Level == level {
			continue
		}
		// unlocked_at stays: the badge was earned then, only its level moved.
		if err := db.Model(&models.UserAchievement{}).Where("id = ?", existing.ID).
			Update("level", level).Error; err != nil {
			return err
		}
	}
	return nil
}

// firstSolverSQL finds the current first non-staff, non-editor AC solver of a
// problem, ignoring archived submissions - the same filters as pioneerSQL.
const firstSolverSQL = `
SELECT js.user_id FROM judge_submission js
JOIN judge_profile pr ON pr.id = js.user_id
JOIN auth_user au ON au.id = pr.user_id
WHERE js.problem_id = ? AND js.result = 'AC' AND js.is_archived = 0
  AND au.is_staff = 0 AND au.is_superuser = 0
  AND js.user_id NOT IN (SELECT profile_id FROM judge_problem_authors WHERE problem_id = js.problem_id)
  AND js.user_id NOT IN (SELECT profile_id FROM judge_problem_curators WHERE problem_id = js.problem_id)
  AND js.user_id NOT IN (SELECT profile_id FROM judge_problem_testers WHERE problem_id = js.problem_id)
ORDER BY js.date ASC, js.id ASC
LIMIT 1`

// RecheckFirstSolvers re-runs the AC rules for the problems' new first solvers
// after an AC was archived: the pioneer badge moves and its holder is told.
func RecheckFirstSolvers(db *gorm.DB, problemIDs []uint) error {
	for _, problemID := range problemIDs {
		var rows []struct{ UserID uint }
		if err := db.Raw(firstSolverSQL, problemID).Scan(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 || rows[0].UserID == 0 {
			continue
		}
		profileID := rows[0].UserID
		if err := Check(db, profileID, EventAC{ProfileID: profileID, ProblemID: problemID}, true); err != nil {
			return err
		}
	}
	return nil
}

// recomputeOnceKey guards the one-off backfill that removes badges earned from
// submissions archived before the rules learned to ignore them. 24 chars: the
// prod judge_miscconfig.key column is varchar(30).
const recomputeOnceKey = "ach_recompute_archived_v1"

// RecomputeAllOnce runs Recompute for every profile holding a badge, once.
func RecomputeAllOnce(db *gorm.DB) error {
	var cfg models.MiscConfig
	if err := db.Where("`key` = ?", recomputeOnceKey).Limit(1).Find(&cfg).Error; err != nil {
		return err
	}
	if cfg.Key != "" {
		return nil
	}
	var profileIDs []uint
	if err := db.Model(&models.UserAchievement{}).Distinct("user_id").
		Pluck("user_id", &profileIDs).Error; err != nil {
		return err
	}
	for _, id := range profileIDs {
		if err := Recompute(db, id); err != nil {
			return err
		}
	}
	return db.Where(models.MiscConfig{Key: recomputeOnceKey}).
		Assign(models.MiscConfig{Value: "1"}).FirstOrCreate(&models.MiscConfig{}).Error
}