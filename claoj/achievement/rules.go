package achievement

import (
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// rule is one built-in rule matched by key prefix. An empty prefix matches the
// exact key in key.
type rule struct {
	key    string
	prefix string
	events []string
	value  func(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error)
}

func (r *rule) Match(key string) bool {
	if r.prefix != "" {
		return strings.HasPrefix(key, r.prefix)
	}
	return key == r.key
}

func (r *rule) Triggers(ev Event) bool {
	kind := eventKind(ev)
	for _, e := range r.events {
		if e == kind {
			return true
		}
	}
	return false
}

func (r *rule) Value(db *gorm.DB, profileID uint, a models.Achievement) (int, error) {
	return r.value(db, profileID, a, false)
}

// ValueWithArchived is the value the rule would compute if archived ACs still
// counted: the one-time backfill uses the gap to prove an archived AC inflated
// a badge.
func (r *rule) ValueWithArchived(db *gorm.DB, profileID uint, a models.Achievement) (int, error) {
	return r.value(db, profileID, a, true)
}

var builtinRules = []*rule{
	{key: "solver", events: []string{"ac", "backfill"}, value: solverValue},
	{key: "streak", events: []string{"streak", "backfill"}, value: streakValue},
	{key: "contestant", events: []string{"rated", "backfill"}, value: contestantValue},
	{key: "polyglot", events: []string{"ac", "backfill"}, value: polyglotValue},
	{key: "pioneer", events: []string{"ac", "backfill"}, value: pioneerValue},
	{prefix: "specialist:", events: []string{"ac", "backfill"}, value: specialistValue},
	{prefix: "tag_master:", events: []string{"ac", "backfill"}, value: tagMasterValue},
	{key: "first_blood", events: []string{"ac", "backfill"}, value: firstBloodValue},
	{key: "comeback", events: []string{"ac", "backfill"}, value: comebackValue},
	{key: "podium", events: []string{"rated", "backfill"}, value: podiumValue},
	{prefix: "tier:", events: []string{"rated", "backfill"}, value: tierValue},
	{key: "untouched", events: []string{"ac", "backfill"}, value: untouchedValue},
	{key: "night_owl", events: []string{"ac", "backfill"}, value: nightOwlValue},
	{key: "unyielding", events: []string{"ac", "backfill"}, value: unyieldingValue},
	{key: "one_shot", events: []string{"ac", "backfill"}, value: oneShotValue},
	{key: "anniversary", events: []string{"ac", "backfill"}, value: anniversaryValue},
	{key: "finishing_blow", events: []string{"rated", "backfill"}, value: finishingBlowValue},
	{key: "clean_sweep", events: []string{"rated", "backfill"}, value: cleanSweepValue},
	{key: "first_to_solve", events: []string{"rated", "backfill"}, value: firstToSolveValue},
	{key: "dark_horse", events: []string{"rated", "backfill"}, value: darkHorseValue},
	{key: "reverse_sweep", events: []string{"rated", "backfill"}, value: reverseSweepValue},
	{key: BugHunterKey, events: []string{"ticket", "backfill"}, value: bugHunterValue},
	{key: ExamTakerKey, events: []string{"exam", "backfill"}, value: examsFinished(models.ExamModePractice, models.ExamModeExam)},
	{key: ExamStrictKey, events: []string{"exam", "backfill"}, value: examsFinished(models.ExamModeExam)},
	{key: LegacyKey, events: []string{"backfill"}, value: legacyValue},
}

// BugHunterKey is the badge for bug reports staff confirmed: the ticket was
// marked contributive and is closed. A closed ticket nobody called
// contributive was not a real bug, and an open one is not confirmed yet.
const BugHunterKey = "bug_hunter"

func bugHunterValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	// judge_ticket.user_id is a judge_profile id, the same namespace as
	// profileID.
	return scanInt(db, db.Table("judge_ticket").
		Select("COUNT(*)").
		Where("user_id = ? AND is_contributive = 1 AND is_open = 0", profileID))
}

// LegacyKey is the badge for accounts from the CLAOJ v1 days: made before v2
// took over at LegacyCutoff. Every such account got it in a one-off grant on
// 2026-12-02; nobody can earn it later, so non-holders never see it.
const LegacyKey = "legacy"

// LegacyCutoff is 2026-12-02 00:00 Vietnam time.
var LegacyCutoff = time.Date(2026, 12, 2, 0, 0, 0, 0, time.FixedZone("ICT", 7*3600))

func legacyValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	return scanInt(db, db.Table("judge_profile AS jp").
		Select("COUNT(*)").
		Joins("JOIN auth_user AS au ON au.id = jp.user_id").
		Where("jp.id = ? AND au.date_joined < ?", profileID, LegacyCutoff.UTC()))
}

func scanInt(db *gorm.DB, query *gorm.DB) (int, error) {
	var n int
	err := query.Row().Scan(&n)
	return n, err
}

func solverValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	q := db.Table("judge_submission AS js").
		Select("COUNT(DISTINCT js.problem_id)").
		Joins("JOIN judge_problem AS jp ON jp.id = js.problem_id").
		Where("js.user_id = ? AND js.result = ?", profileID, "AC").
		Where("jp.is_public = 1 AND jp.is_organization_private = 0")
	if !includeArchived {
		q = q.Where("js.is_archived = 0")
	}
	return scanInt(db, q)
}

func streakValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	var rows []int
	if err := db.Model(&models.UserStreak{}).
		Where("user_id = ?", profileID).Limit(1).Pluck("longest", &rows).Error; err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	return rows[0], nil
}

func contestantValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	var n int64
	err := db.Model(&models.Rating{}).Where("user_id = ?", profileID).
		Distinct("contest_id").Count(&n).Error
	return int(n), err
}

// polyglotValue counts language families: C++03, C++17 and C++ THEMIS share
// judge_language.common_name "C++" and count once.
func polyglotValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	q := db.Table("judge_submission AS js").
		Select("COUNT(DISTINCT l.common_name)").
		Joins("JOIN judge_language AS l ON l.id = js.language_id").
		Where("js.user_id = ? AND js.result = ?", profileID, "AC")
	if !includeArchived {
		q = q.Where("js.is_archived = 0")
	}
	return scanInt(db, q)
}

func firstBloodValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	q := db.Table("judge_submission").
		Select("COUNT(*)").
		Where("user_id = ? AND result = ?", profileID, "AC")
	if !includeArchived {
		q = q.Where("is_archived = 0")
	}
	n, err := scanInt(db, q)
	if err != nil || n == 0 {
		return 0, err
	}
	return 1, nil
}

const comebackSQL = `
SELECT COUNT(DISTINCT ac.problem_id) FROM judge_submission ac
WHERE ac.user_id = ? AND ac.result = 'AC' AND ac.is_archived = 0
  AND (SELECT COUNT(*) FROM judge_submission bad
       WHERE bad.user_id = ac.user_id AND bad.problem_id = ac.problem_id
         AND bad.result <> 'AC' AND bad.date < ac.date) >= 10`

const comebackAllSQL = `
SELECT COUNT(DISTINCT ac.problem_id) FROM judge_submission ac
WHERE ac.user_id = ? AND ac.result = 'AC'
  AND (SELECT COUNT(*) FROM judge_submission bad
       WHERE bad.user_id = ac.user_id AND bad.problem_id = ac.problem_id
         AND bad.result <> 'AC' AND bad.date < ac.date) >= 10`

func comebackValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	sql := comebackSQL
	if includeArchived {
		sql = comebackAllSQL
	}
	return scanInt(db, db.Raw(sql, profileID))
}

func podiumValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	var best int
	if err := db.Table("judge_rating").Select("COALESCE(MIN(`rank`), 0)").
		Where("user_id = ?", profileID).Row().Scan(&best); err != nil {
		return 0, err
	}
	if best >= 1 && best <= 3 {
		return 1, nil
	}
	return 0, nil
}

func tierValue(db *gorm.DB, profileID uint, a models.Achievement, _ bool) (int, error) {
	threshold, err := strconv.Atoi(strings.TrimPrefix(a.Key, "tier:"))
	if err != nil {
		return 0, nil
	}
	var best int
	if err := db.Table("judge_rating").Select("COALESCE(MAX(rating), 0)").
		Where("user_id = ?", profileID).Row().Scan(&best); err != nil {
		return 0, err
	}
	if best >= threshold {
		return 1, nil
	}
	return 0, nil
}

func untouchedValue(db *gorm.DB, profileID uint, a models.Achievement, includeArchived bool) (int, error) {
	q := db.Table("judge_submission AS js").
		Select("COUNT(*)").
		Joins("JOIN judge_problem AS jp ON jp.id = js.problem_id").
		Where("js.user_id = ? AND js.result = ?", profileID, "AC").
		Where("jp.is_public = 1 AND jp.is_organization_private = 0").
		Where("jp.ac_rate < 5 AND jp.user_count >= 20")
	if !includeArchived {
		q = q.Where("js.is_archived = 0")
	}
	n, err := scanInt(db, q)
	if err != nil || n == 0 {
		return 0, err
	}
	return 1, nil
}
