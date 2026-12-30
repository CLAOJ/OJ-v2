package announce

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Batches of two for five people, and an update of the site to tell them of.
func setupDeliver(t *testing.T) (*gorm.DB, models.NotificationEvent, []models.Profile, time.Time) {
	t.Helper()
	oldBatch, oldPause := batch, pause
	batch, pause = 2, 0
	t.Cleanup(func() { batch, pause = oldBatch, oldPause })
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, db.AutoMigrate(append(models.NotificationTables, &models.AuthUser{}, &models.Profile{}, &models.Notification{}, &models.NotificationPreference{})...))
	now := time.Now().Truncate(time.Second)
	// The ids of accounts and profiles differ.
	require.NoError(t, db.Omit(clause.Associations).Create(&models.AuthUser{Username: "noprofile", DateJoined: now.Add(-time.Hour)}).Error)
	people := make([]models.Profile, 5)
	for i := range people {
		u := models.AuthUser{Username: fmt.Sprint("u", i), Email: fmt.Sprint("u", i, "@example.com"), IsActive: true, DateJoined: now.Add(-time.Hour)}
		require.NoError(t, db.Omit(clause.Associations).Create(&u).Error)
		people[i] = models.Profile{UserID: u.ID, Timezone: "UTC"}
		require.NoError(t, db.Omit(clause.Associations).Create(&people[i]).Error)
	}
	u := models.SiteUpdate{TitleVi: "Mới", TitleEn: "New", AuthorID: 999, PublishedAt: &now}
	require.NoError(t, db.Create(&u).Error)
	e := models.NotificationEvent{Kind: kindUpdate, SubjectID: u.ID, CreatedAt: now}
	require.NoError(t, db.Create(&e).Error)
	return db, e, people, now
}

func toldTo(t *testing.T, db *gorm.DB) []uint {
	t.Helper()
	var ids []uint
	require.NoError(t, db.Model(&models.Notification{}).Order("id").Pluck("user_id", &ids).Error)
	return ids
}

func userIDs(people []models.Profile) []uint {
	ids := []uint{}
	for _, p := range people {
		ids = append(ids, p.UserID)
	}
	return ids
}

func stored(t *testing.T, db *gorm.DB) models.NotificationEvent {
	t.Helper()
	var e models.NotificationEvent
	require.NoError(t, db.First(&e).Error)
	return e
}

func TestDeliver_AllBatches(t *testing.T) {
	for _, n := range []int{5, 4} { // 4: the last batch is full
		db, e, people, now := setupDeliver(t)
		for _, p := range people[n:] {
			require.NoError(t, db.Model(&models.AuthUser{}).Where("id = ?", p.UserID).UpdateColumn("is_active", false).Error)
		}
		require.NoError(t, deliver(db, e, now))
		require.Equal(t, userIDs(people[:n]), toldTo(t, db))
		require.NotNil(t, stored(t, db).DoneAt)
		// Another replica that read the event before.
		require.NoError(t, deliver(db, e, now))
		require.Len(t, toldTo(t, db), n)
	}
}

func TestDeliver_GoesOnAfterAFailure(t *testing.T) {
	db, e, people, now := setupDeliver(t)
	saves, broken := 0, errors.New("connection lost")
	require.NoError(t, db.Callback().Create().Before("gorm:create").Register("test:fail", func(tx *gorm.DB) {
		if tx.Statement.Table == "notification_subject" {
			if saves++; saves == 2 {
				_ = tx.AddError(broken)
			}
		}
	}))
	require.ErrorIs(t, deliver(db, e, now), broken)
	require.Equal(t, userIDs(people[:2]), toldTo(t, db), "nothing of the second batch is left")
	half := stored(t, db)
	require.Equal(t, people[1].ID, half.Reached)
	require.Nil(t, half.DoneAt)

	require.NoError(t, deliver(db, e, now), "a replica that is behind")
	require.Len(t, toldTo(t, db), 2, "tells nobody twice")

	require.NoError(t, deliver(db, half, now))
	require.Equal(t, userIDs(people), toldTo(t, db))
	require.NotNil(t, stored(t, db).DoneAt)
}
