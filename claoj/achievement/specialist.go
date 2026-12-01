package achievement

import (
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// specialistRelevelKey marks the one-off re-level after Chuyên gia's steps
// became 5, 10, 25, 50, 100 (2026-12-02). Remove it once it has run in prod.
const specialistRelevelKey = "ach_specialist_levels_v2"

// specialistRelevelOnce re-evaluates specialist badges for users with >= 5
// solves in the type: stored levels were set on the old 25-step scale.
func specialistRelevelOnce(db *gorm.DB) error {
	var cfg models.MiscConfig
	if err := db.Where("`key` = ?", specialistRelevelKey).Limit(1).Find(&cfg).Error; err != nil {
		return err
	}
	if cfg.Value == "1" {
		return nil
	}
	var pairs []struct {
		UserID uint
		TypeID uint
	}
	if err := db.Table("judge_submission AS js").
		Select("js.user_id AS user_id, pt.problemtype_id AS type_id").
		Joins("JOIN judge_problem AS jp ON jp.id = js.problem_id").
		Joins("JOIN judge_problem_types AS pt ON pt.problem_id = jp.id").
		Where("js.result = ? AND js.is_archived = 0 AND jp.is_public = 1 AND jp.is_organization_private = 0", "AC").
		Group("js.user_id, pt.problemtype_id").
		Having("COUNT(DISTINCT js.problem_id) >= 5").
		Scan(&pairs).Error; err != nil {
		return err
	}
	var list []models.Achievement
	if err := db.Where("active = ? AND `key` LIKE ?", true, "specialist:%").Find(&list).Error; err != nil {
		return err
	}
	byType := map[uint]models.Achievement{}
	for _, a := range list {
		if id, ok := typedKeyID(a.Key); ok {
			byType[id] = a
		}
	}
	now := time.Now()
	for _, p := range pairs {
		a, ok := byType[p.TypeID]
		if !ok {
			continue
		}
		if err := evalAndStore(db, p.UserID, a, ruleFor(a), false, now); err != nil {
			return err
		}
	}
	return db.Where(models.MiscConfig{Key: specialistRelevelKey}).
		Assign(models.MiscConfig{Value: "1"}).FirstOrCreate(&models.MiscConfig{}).Error
}

// StartedTypeIDs returns the problem types the profile has an AC on a public
// problem in: only those types' badges are shown before one is held.
func StartedTypeIDs(db *gorm.DB, profileID uint) (map[uint]bool, error) {
	var ids []uint
	if err := db.Table("judge_submission AS js").
		Joins("JOIN judge_problem AS jp ON jp.id = js.problem_id").
		Joins("JOIN judge_problem_types AS pt ON pt.problem_id = jp.id").
		Where("js.user_id = ? AND js.result = ?", profileID, "AC").
		Where("js.is_archived = 0").
		Where("jp.is_public = 1 AND jp.is_organization_private = 0").
		Distinct().Pluck("pt.problemtype_id", &ids).Error; err != nil {
		return nil, err
	}
	set := make(map[uint]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set, nil
}

// TypedKeyID parses the problem type out of a specialist:/tag_master: key.
func TypedKeyID(key string) (uint, bool) { return typedKeyID(key) }
