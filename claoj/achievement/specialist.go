package achievement

import (
	"gorm.io/gorm"
)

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
