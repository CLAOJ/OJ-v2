package achievement

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrNotManual marks an award/revoke attempt on an automatic achievement.
var ErrNotManual = errors.New("achievement: only manual awards can be granted or revoked")

// templateRule evaluates one admin-defined rule from the achievement's
// Template and Params JSON.
type templateRule struct {
	name   string
	params string
}

func (t templateRule) Match(key string) bool { return true }

func (t templateRule) Triggers(ev Event) bool {
	switch t.name {
	case "problem_group_complete", "type_count", "org_member_solves":
		kind := eventKind(ev)
		return kind == "ac" || kind == "backfill"
	case "contest_top_n":
		kind := eventKind(ev)
		return kind == "rated" || kind == "ended" || kind == "backfill"
	}
	return false
}

func (t templateRule) Value(db *gorm.DB, profileID uint, a models.Achievement) (int, error) {
	return t.value(db, profileID, a, false)
}

// ValueWithArchived mirrors rule.ValueWithArchived for template rules.
func (t templateRule) ValueWithArchived(db *gorm.DB, profileID uint, a models.Achievement) (int, error) {
	return t.value(db, profileID, a, true)
}

func (t templateRule) value(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	p := templateParams(t.params)
	switch t.name {
	case "problem_group_complete":
		return completeGroupValue(db, profileID, p["group_id"], includeArchived)
	case "contest_top_n":
		return contestTopNValue(db, profileID, p["contest_id"], p["n"])
	case "type_count":
		n, err := typeSolveCount(db, profileID, uint(p["type_id"]), includeArchived)
		return boolValue(err == nil && p["n"] > 0 && n >= p["n"]), err
	case "org_member_solves":
		n, err := orgMemberSolveCount(db, profileID, uint(p["org_id"]), includeArchived)
		return boolValue(err == nil && p["n"] > 0 && n >= p["n"]), err
	}
	return 0, nil
}

func boolValue(ok bool) int {
	if ok {
		return 1
	}
	return 0
}

func templateParams(raw string) map[string]int {
	out := map[string]int{}
	if raw == "" {
		return out
	}
	var generic map[string]any
	if err := json.Unmarshal([]byte(raw), &generic); err != nil {
		return out
	}
	for k, v := range generic {
		if f, ok := v.(float64); ok {
			out[k] = int(f)
		}
	}
	return out
}

func completeGroupValue(db *gorm.DB, profileID uint, groupID int, includeArchived bool) (int, error) {
	if groupID == 0 {
		return 0, nil
	}
	var total int64
	if err := db.Table("judge_problem").
		Where("group_id = ? AND is_public = 1 AND is_organization_private = 0", groupID).
		Count(&total).Error; err != nil {
		return 0, err
	}
	if total == 0 {
		return 0, nil
	}
	q := db.Table("judge_submission AS js").
		Select("COUNT(DISTINCT js.problem_id)").
		Joins("JOIN judge_problem AS jp ON jp.id = js.problem_id").
		Where("js.user_id = ? AND js.result = ?", profileID, "AC").
		Where("jp.group_id = ? AND jp.is_public = 1 AND jp.is_organization_private = 0", groupID)
	if !includeArchived {
		q = q.Where("js.is_archived = 0")
	}
	solved, err := scanInt(db, q)
	if err != nil {
		return 0, err
	}
	return boolValue(solved >= int(total)), nil
}

func contestTopNValue(db *gorm.DB, profileID uint, contestID, n int) (int, error) {
	if contestID == 0 || n <= 0 {
		return 0, nil
	}
	var contest models.Contest
	if err := db.First(&contest, contestID).Error; err != nil {
		return 0, err
	}
	if contest.IsRated {
		var rank int
		err := db.Table("judge_rating").Select("COALESCE(MIN(`rank`), 0)").
			Where("user_id = ? AND contest_id = ?", profileID, contestID).Row().Scan(&rank)
		if err != nil {
			return 0, err
		}
		return boolValue(rank >= 1 && rank <= n), nil
	}

	var ids []uint
	if err := db.Model(&models.ContestParticipation{}).
		Where("contest_id = ? AND virtual = 0 AND is_disqualified = 0", contestID).
		Order("score DESC, cumtime ASC, tiebreaker ASC").
		Pluck("user_id", &ids).Error; err != nil {
		return 0, err
	}
	for i, id := range ids {
		if id == profileID {
			return boolValue(i+1 <= n), nil
		}
	}
	return 0, nil
}

func typeSolveCount(db *gorm.DB, profileID uint, typeID uint, includeArchived bool) (int, error) {
	q := db.Table("judge_submission AS js").
		Select("COUNT(DISTINCT js.problem_id)").
		Joins("JOIN judge_problem AS jp ON jp.id = js.problem_id").
		Joins("JOIN judge_problem_types AS pt ON pt.problem_id = jp.id").
		Where("js.user_id = ? AND js.result = ?", profileID, "AC").
		Where("pt.problemtype_id = ?", typeID).
		Where("jp.is_public = 1 AND jp.is_organization_private = 0")
	if !includeArchived {
		q = q.Where("js.is_archived = 0")
	}
	return scanInt(db, q)
}

func orgMemberSolveCount(db *gorm.DB, profileID uint, orgID uint, includeArchived bool) (int, error) {
	var member int64
	if err := db.Table("judge_profile_organizations").
		Where("profile_id = ? AND organization_id = ?", profileID, orgID).
		Count(&member).Error; err != nil {
		return 0, err
	}
	if member == 0 {
		return 0, nil
	}
	return solverValue(db, profileID, models.Achievement{}, includeArchived)
}

// Award grants a manual achievement to a profile. Awarding twice is a no-op.
func Award(db *gorm.DB, achievementID, profileID, by uint) error {
	var a models.Achievement
	if err := db.First(&a, achievementID).Error; err != nil {
		return err
	}
	if a.Kind != "manual" {
		return ErrNotManual
	}
	now := time.Now()
	row := models.UserAchievement{
		UserID: profileID, AchievementID: achievementID,
		Level: 1, UnlockedAt: now, LevelAt: now, AwardedBy: &by,
	}
	return db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "achievement_id"}},
		DoNothing: true,
	}).Create(&row).Error
}

// Revoke removes a manual achievement and any featured slot holding it.
func Revoke(db *gorm.DB, achievementID, profileID uint) error {
	var a models.Achievement
	if err := db.First(&a, achievementID).Error; err != nil {
		return err
	}
	if a.Kind != "manual" {
		return ErrNotManual
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ? AND achievement_id = ?", profileID, achievementID).
			Delete(&models.UserAchievement{}).Error; err != nil {
			return err
		}
		return tx.Where("user_id = ? AND achievement_id = ?", profileID, achievementID).
			Delete(&models.FeaturedAchievement{}).Error
	})
}
