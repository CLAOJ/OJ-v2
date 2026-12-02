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
