package achievement

import (
	"fmt"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// Vietnam time is UTC+7 with no DST; DB times are UTC. These return SQL for a
// datetime column, in the dialect of db (MariaDB in prod, SQLite in tests).

// vnHour is the column's Vietnam-time hour, 0-23.
func vnHour(db *gorm.DB, col string) string {
	if db.Dialector.Name() == "sqlite" {
		return "CAST(strftime('%H', " + col + ", '+7 hours') AS INTEGER)"
	}
	return "HOUR(DATE_ADD(" + col + ", INTERVAL 7 HOUR))"
}

// vnDate is the column's Vietnam-time date as 'YYYY-MM-DD' text.
func vnDate(db *gorm.DB, col string) string {
	if db.Dialector.Name() == "sqlite" {
		return "strftime('%Y-%m-%d', " + col + ", '+7 hours')"
	}
	return "DATE_FORMAT(DATE_ADD(" + col + ", INTERVAL 7 HOUR), '%Y-%m-%d')"
}

// acQuery is the profile's ACs, without archived ones unless includeArchived.
func acQuery(db *gorm.DB, profileID uint, includeArchived bool) *gorm.DB {
	q := db.Table("judge_submission AS js").Where("js.user_id = ? AND js.result = ?", profileID, "AC")
	if !includeArchived {
		q = q.Where("js.is_archived = 0")
	}
	return q
}

func nightOwlValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	n, err := scanInt(db, acQuery(db, profileID, includeArchived).
		Select("COUNT(*)").Where(vnHour(db, "js.date")+" IN (2, 3)"))
	if err != nil || n == 0 {
		return 0, err
	}
	return 1, nil
}

const unyieldingSQL = `
SELECT COUNT(*) FROM judge_submission ac
WHERE ac.user_id = ? AND ac.result = 'AC' %s
  AND (SELECT COUNT(*) FROM judge_submission bad
       WHERE bad.user_id = ac.user_id AND bad.problem_id = ac.problem_id
         AND bad.result <> 'AC' AND bad.date < ac.date) >= 50`

func unyieldingValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	filter := "AND ac.is_archived = 0"
	if includeArchived {
		filter = ""
	}
	n, err := scanInt(db, db.Raw(fmt.Sprintf(unyieldingSQL, filter), profileID))
	if err != nil || n == 0 {
		return 0, err
	}
	return 1, nil
}

// oneShotSQL: an AC on a hard public problem with no earlier non-CE try.
const oneShotSQL = `
SELECT COUNT(*) FROM judge_submission f
JOIN judge_problem jp ON jp.id = f.problem_id
WHERE f.user_id = ? AND f.result = 'AC' %[1]s
  AND jp.is_public = 1 AND jp.is_organization_private = 0
  AND jp.ac_rate < 10 AND jp.user_count >= 20
  AND NOT EXISTS (SELECT 1 FROM judge_submission e
       WHERE e.user_id = f.user_id AND e.problem_id = f.problem_id
         AND (e.result IS NULL OR e.result <> 'CE') %[2]s
         AND (e.date < f.date OR (e.date = f.date AND e.id < f.id)))`

func oneShotValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	fa, ea := "AND f.is_archived = 0", "AND e.is_archived = 0"
	if includeArchived {
		fa, ea = "", ""
	}
	n, err := scanInt(db, db.Raw(fmt.Sprintf(oneShotSQL, fa, ea), profileID))
	if err != nil || n == 0 {
		return 0, err
	}
	return 1, nil
}

// anniversaryValue counts the later years in which the profile got an AC on
// its join anniversary (same Vietnam-time month and day): one level each.
func anniversaryValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	acDay, joinDay := vnDate(db, "js.date"), vnDate(db, "au.date_joined")
	return scanInt(db, acQuery(db, profileID, includeArchived).
		Select("COUNT(DISTINCT SUBSTR("+acDay+", 1, 4))").
		Joins("JOIN judge_profile AS jpr ON jpr.id = js.user_id").
		Joins("JOIN auth_user AS au ON au.id = jpr.user_id").
		Where("SUBSTR(" + acDay + ", 6, 5) = SUBSTR(" + joinDay + ", 6, 5)").
		Where("SUBSTR(" + acDay + ", 1, 4) > SUBSTR(" + joinDay + ", 1, 4)"))
}
