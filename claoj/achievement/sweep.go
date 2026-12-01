package achievement

import (
	"encoding/json"
	"sync/atomic"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// rarityTotal is the sweep's cached count of profiles with at least one AC.
// Not persisted: RarityDenominator computes it lazily after a restart.
var rarityTotal atomic.Int64

// Denominator returns the rarity denominator: profiles with >= 1 AC.
func Denominator(db *gorm.DB) (int, error) {
	if n := rarityTotal.Load(); n > 0 {
		return int(n), nil
	}
	n, err := countActiveProfiles(db)
	if err != nil {
		return 0, err
	}
	rarityTotal.Store(int64(n))
	return n, nil
}

func countActiveProfiles(db *gorm.DB) (int, error) {
	var n int64
	err := db.Model(&models.Submission{}).
		Where("result = ?", "AC").Distinct("user_id").Count(&n).Error
	return int(n), err
}

// backfillDoneKey marks a finished backfill. Not "user_achievement is empty":
// live events write rows before the first sweep, and a restart can cut a
// backfill short; both used to leave it never run.
const backfillDoneKey = "achievement_backfill_done"

// polyglotRegradeKey marks the one-off Polyglot regrade done. judge_miscconfig.key
// is varchar(30): a longer key fails the insert and the sweep with it.
const polyglotRegradeKey = "ach_polyglot_families_done"

func backfillDone(db *gorm.DB) bool {
	var cfg models.MiscConfig
	return db.Where("`key` = ?", backfillDoneKey).First(&cfg).Error == nil && cfg.Value == "1"
}

// Sweep runs from the hourly loop: it backfills until one run finishes, checks the
// contests that ended since lastRun, and refreshes the rarity holders cache.
func Sweep(db *gorm.DB, now, lastRun time.Time) error {
	if !backfillDone(db) {
		if err := Backfill(db); err != nil {
			return err
		}
		if err := db.Where(models.MiscConfig{Key: backfillDoneKey}).
			Assign(models.MiscConfig{Value: "1"}).FirstOrCreate(&models.MiscConfig{}).Error; err != nil {
			return err
		}
	}
	// One-off jobs, each run once (marker in judge_miscconfig) here in the
	// background sweep, never at start-up.
	// ponytail: delete each job (and its code) once it has run in production.
	for _, job := range []struct {
		key string
		run func() error
	}{
		// Polyglot came to count language families instead of versions.
		{polyglotRegradeKey, func() error { return regrade(db, "polyglot") }},
		// On MariaDB no level-up of an existing holder was ever stored (see
		// evalAndStore), and the backfill skipped rated users without an AC:
		// re-run it once. Silent, levels only go up.
		{"ach_relevel_2026_12_02", func() error { return Backfill(db) }},
		{"ach_legacy_granted", func() error { return grantLegacy(db, now) }},
	} {
		if err := once(db, job.key, job.run); err != nil {
			return err
		}
	}

	var contests []models.Contest
	if err := db.Where("end_time > ? AND end_time <= ?", lastRun, now).
		Order("end_time ASC").Find(&contests).Error; err != nil {
		return err
	}
	for _, c := range contests {
		var ids []uint
		if err := db.Model(&models.ContestParticipation{}).
			Where("contest_id = ? AND virtual = 0 AND is_disqualified = 0", c.ID).
			Distinct().Pluck("user_id", &ids).Error; err != nil {
			return err
		}
		for _, id := range ids {
			if err := Check(db, id, EventContestEnded{ContestID: c.ID}, true); err != nil {
				return err
			}
		}
	}

	return recomputeRarity(db)
}

// Backfill evaluates every rule for every profile with an AC, silently.
func Backfill(db *gorm.DB) error {
	ids, err := activeProfileIDs(db)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := Check(db, id, EventBackfill{}, false); err != nil {
			return err
		}
	}
	return nil
}

// BackfillAchievement evaluates one achievement (used after an admin saves a
// template), silently.
func BackfillAchievement(db *gorm.DB, achievementID uint) error {
	var a models.Achievement
	if err := db.First(&a, achievementID).Error; err != nil {
		return err
	}
	ids, err := activeProfileIDs(db)
	if err != nil {
		return err
	}
	r := ruleFor(a)
	if r == nil {
		return nil
	}
	for _, id := range ids {
		if err := evalAndStore(db, id, a, r, false, time.Now()); err != nil {
			return err
		}
	}
	return nil
}

// activeProfileIDs is who a backfill evaluates: users with an AC, plus rated
// users (a v1-era rating can outlive its submissions).
func activeProfileIDs(db *gorm.DB) ([]uint, error) {
	var ids []uint
	if err := db.Model(&models.Submission{}).Where("result = ?", "AC").
		Distinct().Pluck("user_id", &ids).Error; err != nil {
		return nil, err
	}
	var rated []uint
	if err := db.Model(&models.Rating{}).Distinct().Pluck("user_id", &rated).Error; err != nil {
		return nil, err
	}
	seen := make(map[uint]bool, len(ids))
	for _, id := range ids {
		seen[id] = true
	}
	for _, id := range rated {
		if !seen[id] {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func recomputeRarity(db *gorm.DB) error {
	total, err := countActiveProfiles(db)
	if err != nil {
		return err
	}
	rarityTotal.Store(int64(total))

	var list []models.Achievement
	if err := db.Find(&list).Error; err != nil {
		return err
	}
	// Holders are counted among users with an AC, the denominator's set, so a
	// badge held by accounts that never solved anything (Legacy) stays <= 100%.
	var all []struct {
		AchievementID uint
		Level         int
		N             int
	}
	if err := db.Table("user_achievement").
		Select("achievement_id, level, COUNT(*) AS n").
		Where("user_id IN (?)", db.Model(&models.Submission{}).Select("user_id").Where("result = ?", "AC")).
		Group("achievement_id, level").Scan(&all).Error; err != nil {
		return err
	}
	byAchievement := map[uint][]struct {
		Level int
		N     int
	}{}
	for _, r := range all {
		byAchievement[r.AchievementID] = append(byAchievement[r.AchievementID], struct {
			Level int
			N     int
		}{r.Level, r.N})
	}
	for _, a := range list {
		rows := byAchievement[a.ID]
		count := len(a.Thresholds())
		if count == 0 {
			count = 1
		}
		holders := make([]int, count)
		for _, r := range rows {
			for i := 0; i < r.Level && i < count; i++ {
				holders[i] += r.N
			}
		}
		raw, err := json.Marshal(holders)
		if err != nil {
			return err
		}
		if err := db.Model(&models.Achievement{}).Where("id = ?", a.ID).
			Update("holders", string(raw)).Error; err != nil {
			return err
		}
	}
	return nil
}

// grantLegacy gives Legacy to every account made before LegacyCutoff that
// lacks it, with the usual "achievement unlocked" notification. A one-off job
// (see Sweep): remove it once it has run.
func grantLegacy(db *gorm.DB, now time.Time) error {
	var a models.Achievement
	if err := db.Where("`key` = ? AND active = ?", LegacyKey, true).Limit(1).Find(&a).Error; err != nil || a.ID == 0 {
		return err
	}
	var owners []struct {
		ProfileID uint
		UserID    uint
		Username  string
	}
	if err := db.Table("judge_profile AS jp").
		Select("jp.id AS profile_id, au.id AS user_id, au.username").
		Joins("JOIN auth_user AS au ON au.id = jp.user_id").
		Where("au.date_joined < ?", LegacyCutoff.UTC()).
		Where("NOT EXISTS (SELECT 1 FROM user_achievement ua WHERE ua.user_id = jp.id AND ua.achievement_id = ?)", a.ID).
		Scan(&owners).Error; err != nil || len(owners) == 0 {
		return err
	}
	rows := make([]models.UserAchievement, len(owners))
	notes := make([]models.Notification, len(owners))
	for i, o := range owners {
		rows[i] = models.UserAchievement{UserID: o.ProfileID, AchievementID: a.ID, Level: 1, UnlockedAt: now, LevelAt: now}
		notes[i] = models.TemplatedNotification(o.UserID, "achievement", "achievementUnlocked",
			map[string]any{"nameVi": a.NameVi, "nameEn": a.NameEn, "level": 0},
			"/user/"+o.Username+"?tab=achievements", now)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.CreateInBatches(rows, 500).Error; err != nil {
			return err
		}
		return tx.CreateInBatches(notes, 500).Error
	})
}

// once runs fn unless its marker is set, then sets it. judge_miscconfig.key is
// varchar(30): a longer key fails the insert and the sweep with it.
func once(db *gorm.DB, key string, fn func() error) error {
	var done models.MiscConfig
	if err := db.Where("`key` = ?", key).Limit(1).Find(&done).Error; err != nil || done.Value == "1" {
		return err
	}
	if err := fn(); err != nil {
		return err
	}
	return db.Where(models.MiscConfig{Key: key}).Assign(models.MiscConfig{Value: "1"}).
		FirstOrCreate(&models.MiscConfig{}).Error
}
