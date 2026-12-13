package achievement

import (
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func mkTicket(t *testing.T, database *gorm.DB, profileID uint, open, contributive bool) models.Ticket {
	t.Helper()
	achSeq++
	tk := models.Ticket{
		Title:          fmt.Sprintf("t%d", achSeq),
		UserID:         profileID, // a judge_profile id, as in prod
		Time:           time.Now(),
		ContentTypeID:  1,
		ObjectID:       1,
		IsOpen:         open,
		IsContributive: contributive,
	}
	require.NoError(t, database.Omit(clause.Associations).Create(&tk).Error)
	// GORM omits a zero bool whose column has a default (is_open defaults to
	// 1), so closing a ticket is an UPDATE here too, as in prod.
	require.NoError(t, database.Model(&models.Ticket{}).Where("id = ?", tk.ID).
		Updates(map[string]any{"is_open": open, "is_contributive": contributive}).Error)
	tk.IsOpen, tk.IsContributive = open, contributive
	return tk
}

func bugHunterLevel(t *testing.T, database *gorm.DB, profileID uint) (int, bool) {
	t.Helper()
	a := achievementByKey(t, database, BugHunterKey)
	var ua models.UserAchievement
	if err := database.Where("user_id = ? AND achievement_id = ?", profileID, a.ID).
		Limit(1).Find(&ua).Error; err != nil {
		require.NoError(t, err)
	}
	return ua.Level, ua.ID != 0
}

// Only closed (is_open = 0) and contributive tickets count: an open report is
// not confirmed yet, and a closed one nobody called contributive is not a bug
// the user found.
func TestBugHunter_CountsResolvedOnly(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	mkTicket(t, database, p.ID, false, true)
	mkTicket(t, database, p.ID, false, true)
	mkTicket(t, database, p.ID, true, true)  // still open
	mkTicket(t, database, p.ID, false, false) // closed, not contributive

	require.Equal(t, 2, valueOf(t, database, p.ID, BugHunterKey))

	require.NoError(t, Check(database, p.ID, EventTicket{ProfileID: p.ID}, false))

	level, held := bugHunterLevel(t, database, p.ID)
	require.True(t, held)
	require.Equal(t, 1, level, "2 resolved tickets: 1 <= 2 < 5")
}

func TestBugHunter_LevelTwoAtFive(t *testing.T) {
	database := setupAchDB(t)
	a := achievementByKey(t, database, BugHunterKey)
	require.Equal(t, []int{1, 5, 15, 30}, a.Thresholds())
	require.Equal(t, "Thợ săn lỗi", a.NameVi)
	require.Equal(t, "Bug Hunter", a.NameEn)
	require.Equal(t, "Bug", a.Icon)
	require.Equal(t, "#d10000", a.Colour)
	require.False(t, a.Hidden)

	p := mkUser(t, database, false, false)
	for i := 0; i < 5; i++ {
		mkTicket(t, database, p.ID, false, true)
	}

	require.NoError(t, Check(database, p.ID, EventTicket{ProfileID: p.ID}, false))

	level, held := bugHunterLevel(t, database, p.ID)
	require.True(t, held)
	require.Equal(t, 2, level)
}

// The one-off backfill reaches someone the ordinary backfill never visits: a
// profile with a resolved ticket but no AC and no rating.
func TestBugHunter_BackfillOnceReachesNonSolvers(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	mkTicket(t, database, p.ID, false, true)

	require.NoError(t, BackfillBugHunterOnce(database))

	level, held := bugHunterLevel(t, database, p.ID)
	require.True(t, held, "a reporter who never solved anything still earns it")
	require.Equal(t, 1, level)

	var cfg models.MiscConfig
	require.NoError(t, database.Where("`key` = ?", bugHunterBackfillKey).First(&cfg).Error)
	require.Equal(t, "1", cfg.Value)

	// Deleting the badge and running again must not restore it: the guard row
	// is what makes this a one-off, not the absence of badges.
	a := achievementByKey(t, database, BugHunterKey)
	require.NoError(t, database.Where("user_id = ? AND achievement_id = ?", p.ID, a.ID).
		Delete(&models.UserAchievement{}).Error)
	require.NoError(t, BackfillBugHunterOnce(database))

	_, held = bugHunterLevel(t, database, p.ID)
	require.False(t, held)
}

// A profile whose badge insert fails must not stop the ones after it, and must
// not leave the guard key unwritten (that would rerun the whole list on every
// start). A sqlite trigger aborts only the broken profile's insert.
func TestBugHunter_BackfillOnceSurvivesAFailingProfile(t *testing.T) {
	database := setupAchDB(t)
	broken := mkUser(t, database, false, false)
	var others []uint
	for i := 0; i < 2; i++ {
		p := mkUser(t, database, false, false)
		others = append(others, p.ID)
	}
	for _, id := range append(others, broken.ID) {
		mkTicket(t, database, id, false, true)
	}
	require.NoError(t, database.Exec(fmt.Sprintf(
		`CREATE TRIGGER bug_hunter_fail BEFORE INSERT ON user_achievement FOR EACH ROW
		 WHEN NEW.user_id = %d BEGIN SELECT RAISE(ABORT, 'trigger boom'); END`, broken.ID)).Error)

	require.NoError(t, BackfillBugHunterOnce(database),
		"one failing profile is logged, not returned as an error")

	var cfg models.MiscConfig
	require.NoError(t, database.Where("`key` = ?", bugHunterBackfillKey).First(&cfg).Error)
	require.Equal(t, "1", cfg.Value, "the guard key is written even with failures")

	a := achievementByKey(t, database, BugHunterKey)
	for _, id := range others {
		var n int64
		require.NoError(t, database.Model(&models.UserAchievement{}).
			Where("user_id = ? AND achievement_id = ?", id, a.ID).Count(&n).Error)
		require.Equal(t, int64(1), n, "the profiles after the broken one still ran")
	}
	var n int64
	require.NoError(t, database.Model(&models.UserAchievement{}).
		Where("user_id = ? AND achievement_id = ?", broken.ID, a.ID).Count(&n).Error)
	require.Zero(t, n)
}

// judge_miscconfig.key is varchar(30) in prod; SQLite would not catch a longer one.
func TestBugHunter_KeysFitMiscConfig(t *testing.T) {
	for _, k := range []string{backfillDoneKey, recomputeOnceKey, bugHunterBackfillKey} {
		if len(k) > 30 {
			t.Errorf("%q is %d chars, judge_miscconfig.key holds 30", k, len(k))
		}
	}
}