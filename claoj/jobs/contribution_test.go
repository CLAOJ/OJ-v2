package jobs

import (
	"context"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestRunContributionLoop(t *testing.T) {
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	db.DB = database
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{}, &models.MiscConfig{},
		&models.Comment{}, &models.BlogPost{}, &models.Ticket{}, &models.Problem{}, &models.Contest{}, &models.Solution{}, &models.Suggestion{}, &models.Exam{}))
	profile := models.Profile{UserID: 7, Timezone: "UTC", ContributionPoints: 5}
	require.NoError(t, database.Create(&profile).Error)
	points := func() int {
		var p models.Profile
		require.NoError(t, database.First(&p, profile.ID).Error)
		return p.ContributionPoints
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { RunContributionLoop(ctx, 20*time.Millisecond); close(done) }()
	require.Eventually(t, func() bool { return points() == 0 }, 5*time.Second, 5*time.Millisecond, "the first pass corrects old totals")

	// Nobody triggers this one: the publish date passes.
	post := models.BlogPost{Title: "x", Slug: "x", Score: 3, Visible: true, PublishOn: time.Now().UTC().Add(200 * time.Millisecond)}
	require.NoError(t, database.Create(&post).Error)
	require.NoError(t, database.Exec("INSERT INTO judge_blogpost_authors (blogpost_id, profile_id) VALUES (?, ?)", post.ID, profile.ID).Error)
	require.Equal(t, 0, points())
	require.Eventually(t, func() bool { return points() == 3 }, 5*time.Second, 10*time.Millisecond)

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the loop did not stop")
	}
}
