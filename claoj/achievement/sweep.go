package achievement

import (
	"encoding/json"
	"log"
	"sync/atomic"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// rarityTotal is the sweep's cached count of profiles with at least one AC.
// Not persisted: RarityDenominator computes it lazily after a restart.
var rarityTotal atomic.Int64

// Denominator returns the rarity denominator: listed profiles with >= 1 AC.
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

// listedACs are the ACs that count towards rarity: unlisted accounts (admins,
// the test account) are left out, as in scoring.UpdateProblemStats.
func listedACs(db *gorm.DB) *gorm.DB {
	return db.Model(&models.Submission{}).
		Where("result = ? AND user_id NOT IN (SELECT id FROM judge_profile WHERE is_unlisted = 1)", "AC")
}

func countActiveProfiles(db *gorm.DB) (int, error) {
	var n int64
	err := listedACs(db).Distinct("user_id").Count(&n).Error
	return int(n), err
}

// backfillDoneKey marks a finished backfill. Not "user_achievement is empty":
// live events write rows before the first sweep, and a restart can cut a
// backfill short; both used to leave it never run.
const backfillDoneKey = "achievement_backfill_done"

func backfillDone(db *gorm.DB) bool {
	var cfg models.MiscConfig
	return db.Where("`key` = ?", backfillDoneKey).First(&cfg).Error == nil && cfg.Value == "1"
}

// Sweep runs from the hourly loop: it backfills until one run finishes, checks the
// contests and mock exams that ended since lastRun, and refreshes the rarity holders cache.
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

	if err := checkEndedExams(db, now, lastRun); err != nil {
		return err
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

// bugHunterBackfillKey guards the one-off bug_hunter backfill. The brief's
// name, achievement_bug_hunter_backfill, is 31 chars and judge_miscconfig.key
// is varchar(30) in prod (MySQL strict mode would reject the guard row and the
// backfill would rerun on every start), so it keeps the ach_ prefix of
// recomputeOnceKey. 23 chars.
const bugHunterBackfillKey = "ach_bug_hunter_backfill"

// BackfillBugHunterOnce grants bug_hunter to everyone who already has a
// resolved ticket, once. The ordinary backfill only walks profiles with an AC
// or a rating, so a reporter who never solved anything would otherwise wait
// for their next ticket to flip. Silent: this is a correction, not a gain.
//
// One failing profile is logged and skipped so the rest still run, and the
// guard key is written even then: as in RecomputeAllOnce, re-running the whole
// list on every start is the worse failure (Check never lowers a level and
// notifies nothing, so a partial retry costs nothing).
func BackfillBugHunterOnce(db *gorm.DB) error {
	var cfg models.MiscConfig
	if err := db.Where("`key` = ?", bugHunterBackfillKey).Limit(1).Find(&cfg).Error; err != nil {
		return err
	}
	if cfg.Key != "" {
		return nil
	}

	var ids []uint
	if err := db.Table("judge_ticket").
		Where("is_contributive = 1 AND is_open = 0").
		Distinct().Pluck("user_id", &ids).Error; err != nil {
		return err
	}
	failed := 0
	for _, id := range ids {
		if err := Check(db, id, EventTicket{ProfileID: id}, false); err != nil {
			log.Printf("achievement: bug_hunter backfill for profile %d: %v", id, err)
			failed++
		}
	}
	if failed > 0 {
		log.Printf("achievement: bug_hunter backfill failed for %d of %d profiles", failed, len(ids))
	}
	return db.Where(models.MiscConfig{Key: bugHunterBackfillKey}).
		Assign(models.MiscConfig{Value: "1"}).FirstOrCreate(&models.MiscConfig{}).Error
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
	// Holders are counted among listed users with an AC, the denominator's set, so a
	// badge held by accounts that never solved anything (Legacy) stays <= 100%.
	var all []struct {
		AchievementID uint
		Level         int
		N             int
	}
	if err := db.Table("user_achievement").
		Select("achievement_id, level, COUNT(*) AS n").
		Where("user_id IN (?)", listedACs(db).Select("user_id")).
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

