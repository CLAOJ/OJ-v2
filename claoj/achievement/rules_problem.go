package achievement

import (
	"strconv"
	"strings"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// pioneerSQL counts public problems where this profile holds the earliest AC
// among listed users who are neither staff/superuser nor one of the problem's own
// authors/curators/testers. The outer scan is the profile's own ACs (indexed),
// so one AC event costs one user's history, not everyone's.
const pioneerSQL = `
SELECT COUNT(*) FROM (
  SELECT js.problem_id
  FROM judge_submission js
  JOIN judge_problem jp ON jp.id = js.problem_id
  JOIN judge_profile pr ON pr.id = js.user_id
  JOIN auth_user au ON au.id = pr.user_id
  WHERE js.user_id = ? AND js.result = 'AC'
    AND js.is_archived = 0
    AND jp.is_public = 1 AND jp.is_organization_private = 0
    AND pr.is_unlisted = 0 AND au.is_staff = 0 AND au.is_superuser = 0
    AND js.user_id NOT IN (SELECT profile_id FROM judge_problem_authors WHERE problem_id = js.problem_id)
    AND js.user_id NOT IN (SELECT profile_id FROM judge_problem_curators WHERE problem_id = js.problem_id)
    AND js.user_id NOT IN (SELECT profile_id FROM judge_problem_testers WHERE problem_id = js.problem_id)
    AND js.date = (
      SELECT MIN(x.date) FROM judge_submission x
      JOIN judge_profile xp ON xp.id = x.user_id
      JOIN auth_user xa ON xa.id = xp.user_id
      WHERE x.problem_id = js.problem_id AND x.result = 'AC'
        AND x.is_archived = 0
        AND xp.is_unlisted = 0 AND xa.is_staff = 0 AND xa.is_superuser = 0
        AND x.user_id NOT IN (SELECT profile_id FROM judge_problem_authors WHERE problem_id = x.problem_id)
        AND x.user_id NOT IN (SELECT profile_id FROM judge_problem_curators WHERE problem_id = x.problem_id)
        AND x.user_id NOT IN (SELECT profile_id FROM judge_problem_testers WHERE problem_id = x.problem_id)
    )
  GROUP BY js.problem_id
) t`

// pioneerAllSQL is pioneerSQL with archived ACs still counted, for the one-time
// backfill's "was this badge inflated by an archived AC?" check.
const pioneerAllSQL = `
SELECT COUNT(*) FROM (
  SELECT js.problem_id
  FROM judge_submission js
  JOIN judge_problem jp ON jp.id = js.problem_id
  JOIN judge_profile pr ON pr.id = js.user_id
  JOIN auth_user au ON au.id = pr.user_id
  WHERE js.user_id = ? AND js.result = 'AC'
    AND jp.is_public = 1 AND jp.is_organization_private = 0
    AND pr.is_unlisted = 0 AND au.is_staff = 0 AND au.is_superuser = 0
    AND js.user_id NOT IN (SELECT profile_id FROM judge_problem_authors WHERE problem_id = js.problem_id)
    AND js.user_id NOT IN (SELECT profile_id FROM judge_problem_curators WHERE problem_id = js.problem_id)
    AND js.user_id NOT IN (SELECT profile_id FROM judge_problem_testers WHERE problem_id = js.problem_id)
    AND js.date = (
      SELECT MIN(x.date) FROM judge_submission x
      JOIN judge_profile xp ON xp.id = x.user_id
      JOIN auth_user xa ON xa.id = xp.user_id
      WHERE x.problem_id = js.problem_id AND x.result = 'AC'
        AND xp.is_unlisted = 0 AND xa.is_staff = 0 AND xa.is_superuser = 0
        AND x.user_id NOT IN (SELECT profile_id FROM judge_problem_authors WHERE problem_id = x.problem_id)
        AND x.user_id NOT IN (SELECT profile_id FROM judge_problem_curators WHERE problem_id = x.problem_id)
        AND x.user_id NOT IN (SELECT profile_id FROM judge_problem_testers WHERE problem_id = x.problem_id)
    )
  GROUP BY js.problem_id
) t`

func pioneerValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	sql := pioneerSQL
	if includeArchived {
		sql = pioneerAllSQL
	}
	return scanInt(db, db.Raw(sql, profileID))
}

func specialistValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	typeID, err := strconv.ParseUint(strings.TrimPrefix(a.Key, "specialist:"), 10, 64)
	if err != nil {
		return 0, nil
	}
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

func tagMasterValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	typeID, err := strconv.ParseUint(strings.TrimPrefix(a.Key, "tag_master:"), 10, 64)
	if err != nil {
		return 0, nil
	}
	var total int64
	if err := db.Table("judge_problem AS jp").
		Joins("JOIN judge_problem_types AS pt ON pt.problem_id = jp.id").
		Where("pt.problemtype_id = ? AND jp.is_public = 1 AND jp.is_organization_private = 0", typeID).
		Count(&total).Error; err != nil {
		return 0, err
	}
	if total < 5 {
		return 0, nil
	}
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
	solved, err := scanInt(db, q)
	if err != nil {
		return 0, err
	}
	if solved >= int(total) {
		return 1, nil
	}
	return 0, nil
}
