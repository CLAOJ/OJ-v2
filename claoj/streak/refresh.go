package streak

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Refresh replays profileID's history and upserts its user_streak row. It is
// idempotent: the row always mirrors the submission history as it is now.
func Refresh(db *gorm.DB, profileID uint, now time.Time) (Result, error) {
	return RefreshAfter(db, profileID, now, now)
}

// RefreshAfter is Refresh for a solve made at solved, which dates the
// achievements that it unlocks.
func RefreshAfter(db *gorm.DB, profileID uint, now, solved time.Time) (Result, error) {
	var profile models.Profile
	if err := db.Select("id", "timezone").First(&profile, profileID).Error; err != nil {
		return Result{}, err
	}
	loc := time.UTC
	if l, err := time.LoadLocation(profile.Timezone); err == nil {
		loc = l
	}

	problems, err := loadProblemDays(db, profileID, loc)
	if err != nil {
		return Result{}, err
	}
	grants, err := loadGrants(db, profileID)
	if err != nil {
		return Result{}, err
	}
	res := Replay(Input{Problems: problems, Today: DayOf(now, loc), Grants: grants})

	frozen := make([]string, len(res.FrozenDays))
	for i, day := range res.FrozenDays {
		frozen[i] = day.Time().Format("2006-01-02")
	}
	raw, err := json.Marshal(frozen)
	if err != nil {
		return Result{}, err
	}

	row := models.UserStreak{
		UserID:       profileID,
		Current:      res.Current,
		Longest:      res.Longest,
		Freezes:      res.Freezes,
		State:        string(res.State),
		GraceUntil:   dayTime(res.GraceUntil),
		LastSolveDay: dayTime(res.LastSolveDay),
		FrozenDays:   string(raw),
	}
	var prevLongest int
	if e := db.Model(&models.UserStreak{}).Select("COALESCE(longest, 0)").
		Where("user_id = ?", profileID).Limit(1).Row().Scan(&prevLongest); e != nil {
		prevLongest = 0
	}
	err = db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"current", "longest", "freezes", "state",
			"grace_until", "last_solve_day", "frozen_days", "updated_at",
		}),
	}).Create(&row).Error
	// Only a new record can unlock streak achievements; a best-effort hook, so
	// a broken rule never fails the streak cache.
	if err == nil && res.Longest > prevLongest {
		if aerr := achievement.CheckAt(db, profileID, achievement.EventStreak{ProfileID: profileID}, true, solved); aerr != nil {
			log.Printf("streak: achievement check for profile %d: %v", profileID, aerr)
		}
	}
	return res, err
}

// dayTime turns a replay day into the DATE value the row stores.
func dayTime(d *Day) *time.Time {
	if d == nil {
		return nil
	}
	t := d.Time()
	return &t
}

// dateValue scans a DATE/DATETIME column. MySQL with parseTime hands back a
// time.Time; sqlite hands back text, and MIN() defeats the driver's own date
// parsing, so both arrive here.
type dateValue struct {
	Time  time.Time
	Valid bool
}

// GormDataType keeps gorm from reading dateValue as a relation: it is a date.
func (dateValue) GormDataType() string { return "date" }

func (v *dateValue) Scan(src any) error {
	switch t := src.(type) {
	case nil:
		v.Valid = false
		return nil
	case time.Time:
		v.Time, v.Valid = t, true
		return nil
	case []byte:
		return v.parse(string(t))
	case string:
		return v.parse(t)
	}
	return fmt.Errorf("streak: cannot scan %T as a date", src)
}

func (v *dateValue) parse(s string) error {
	for _, layout := range []string{
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			v.Time, v.Valid = t, true
			return nil
		}
	}
	return fmt.Errorf("streak: cannot parse date %q", s)
}

// loadGrants sums streak_freeze_grant quantities per calendar day for
// profileID: site-wide grants (user_id NULL) plus grants targeting that user.
// The DATE is a plain calendar day, so it is read in its own location, not the
// user's.
func loadGrants(db *gorm.DB, profileID uint) (map[Day]int, error) {
	var rows []struct {
		Day      dateValue
		Quantity int
	}
	if err := db.Model(&models.StreakFreezeGrant{}).Select("day, quantity").
		Where("user_id IS NULL OR user_id = ?", profileID).Scan(&rows).Error; err != nil {
		return nil, err
	}
	grants := map[Day]int{}
	for _, r := range rows {
		if r.Day.Valid {
			grants[DayOf(r.Day.Time, r.Day.Time.Location())] += r.Quantity
		}
	}
	return grants, nil
}

// loadProblemDays returns every currently public problem with the user's first
// AC day on it.
func loadProblemDays(db *gorm.DB, profileID uint, loc *time.Location) ([]ProblemDays, error) {
	var rows []struct {
		Published  dateValue
		FirstSolve dateValue
	}
	err := db.Table("judge_problem AS jp").
		Select("jp.date AS published, MIN(js.date) AS first_solve").
		Joins("LEFT JOIN judge_submission AS js ON js.problem_id = jp.id AND js.user_id = ? AND js.result = 'AC' AND js.is_archived = 0", profileID).
		Where("jp.is_public = ? AND jp.is_organization_private = ?", true, false).
		Group("jp.id, jp.date").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	problems := make([]ProblemDays, len(rows))
	for i, r := range rows {
		p := ProblemDays{}
		// A problem with no publish date counts as published at the epoch.
		if r.Published.Valid {
			p.Published = DayOf(r.Published.Time, loc)
		}
		if r.FirstSolve.Valid {
			d := DayOf(r.FirstSolve.Time, loc)
			p.FirstSolve = &d
		}
		problems[i] = p
	}
	return problems, nil
}
