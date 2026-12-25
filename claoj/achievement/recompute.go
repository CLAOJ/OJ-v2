package achievement

import (
	"log"
	"strings"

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
				if err := deleteBadge(db, profileID, a.ID); err != nil {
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

// deleteBadge removes a badge and any featured slot holding it, as Revoke does.
func deleteBadge(db *gorm.DB, profileID, achievementID uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND achievement_id = ?", profileID, achievementID).
			Delete(&models.UserAchievement{}).Error; err != nil {
			return err
		}
		return tx.Where("user_id = ? AND achievement_id = ?", profileID, achievementID).
			Delete(&models.FeaturedAchievement{}).Error
	})
}

// archivedCounter is implemented by every rule that can count the profile's
// own ACs, so the backfill can ask what the value would be if archived ACs
// still counted.
type archivedCounter interface {
	ValueWithArchived(db *gorm.DB, profileID uint, a models.Achievement) (int, error)
}

// countsUserACs reports whether a badge's value is driven by the profile's own
// ACs, hence whether archiving one can have inflated it. Rated-contest and
// streak badges are deliberately excluded: their value comes from elsewhere.
func countsUserACs(a models.Achievement) bool {
	if a.Kind == "template" {
		switch a.Template {
		case "type_count", "problem_group_complete", "org_member_solves":
			return true
		}
		return false
	}
	switch a.Key {
	case "solver", "polyglot", "pioneer", "first_blood", "comeback", "untouched",
		"night_owl", "unyielding", "one_shot", "anniversary":
		return true
	}
	return strings.HasPrefix(a.Key, "specialist:") || strings.HasPrefix(a.Key, "tag_master:")
}

// RecomputeArchivedOnly is the one-time backfill for submissions archived
// before the rules ignored them: it may only lower a level, and only when
// archived ACs are what inflated it. A badge lost for another reason (staff,
// privacy, ac_rate, a new tester) has the same value with and without archived
// ACs and is left alone.
func RecomputeArchivedOnly(db *gorm.DB, profileID uint) error {
	var list []models.Achievement
	if err := db.Where("active = ?", true).Order("id ASC").Find(&list).Error; err != nil {
		return err
	}
	for _, a := range list {
		if !countsUserACs(a) {
			continue
		}
		r := ruleFor(a)
		counter, ok := r.(archivedCounter)
		if r == nil || !ok {
			continue
		}
		excluded, err := r.Value(db, profileID, a)
		if err != nil {
			return err
		}
		included, err := counter.ValueWithArchived(db, profileID, a)
		if err != nil {
			return err
		}
		if excluded >= included {
			continue // no archived AC changed this value
		}
		level := levelFor(a.Thresholds(), excluded)

		var existing models.UserAchievement
		if err := db.Where("user_id = ? AND achievement_id = ?", profileID, a.ID).
			Limit(1).Find(&existing).Error; err != nil {
			return err
		}
		if existing.ID == 0 || level >= existing.Level {
			continue
		}
		if level <= 0 {
			if err := deleteBadge(db, profileID, a.ID); err != nil {
				return err
			}
			continue
		}
		if err := db.Model(&models.UserAchievement{}).Where("id = ?", existing.ID).
			Update("level", level).Error; err != nil {
			return err
		}
	}
	return nil
}

// firstSolverSQL finds the current first listed, non-staff, non-editor AC solver of a
// problem, ignoring archived submissions - the same filters as pioneerSQL.
const firstSolverSQL = `
SELECT js.user_id FROM judge_submission js
JOIN judge_profile pr ON pr.id = js.user_id
JOIN auth_user au ON au.id = pr.user_id
WHERE js.problem_id = ? AND js.result = 'AC' AND js.is_archived = 0
  AND pr.is_unlisted = 0 AND au.is_staff = 0 AND au.is_superuser = 0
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

// RecomputeAllOnce runs the arrow-only archived-AC backfill for every profile
// with an archived AC, once. Profiles alone hold the inflation; a badge lost
// for another reason is untouched. One failing profile is logged and skipped so
// the rest still run, and the misc key is written even then: the backfill must
// not re-run every start.
func RecomputeAllOnce(db *gorm.DB) error {
	var cfg models.MiscConfig
	if err := db.Where("`key` = ?", recomputeOnceKey).Limit(1).Find(&cfg).Error; err != nil {
		return err
	}
	if cfg.Key != "" {
		return nil
	}
	var profileIDs []uint
	if err := db.Model(&models.Submission{}).
		Where("result = ? AND is_archived = ?", "AC", true).
		Distinct().Pluck("user_id", &profileIDs).Error; err != nil {
		return err
	}
	failed := 0
	for _, id := range profileIDs {
		if err := RecomputeArchivedOnly(db, id); err != nil {
			log.Printf("achievement: archived-AC backfill for profile %d: %v", id, err)
			failed++
		}
	}
	if failed > 0 {
		log.Printf("achievement: archived-AC backfill failed for %d of %d profiles", failed, len(profileIDs))
	}
	return db.Where(models.MiscConfig{Key: recomputeOnceKey}).
		Assign(models.MiscConfig{Value: "1"}).FirstOrCreate(&models.MiscConfig{}).Error
}