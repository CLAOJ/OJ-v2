package bridge

import (
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/achievement"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// A graded AC must reach the achievement engine without ever failing grading.
func TestGradingEnd_ChecksAchievements(t *testing.T) {
	setupEventDB(t)
	require.NoError(t, db.DB.AutoMigrate(
		&models.AuthUser{}, &models.ProblemType{}, &models.DjangoContentType{},
		&models.AuthPermission{}, &models.Notification{},
		&models.Achievement{}, &models.UserAchievement{}, &models.FeaturedAchievement{},
	))
	require.NoError(t, db.DB.Create(&models.AuthUser{
		ID: 1, Username: "solver", Email: "solver@example.com", Password: "x",
		IsActive: true, DateJoined: time.Now(),
	}).Error)
	require.NoError(t, achievement.Seed(db.DB))
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = 1").Update("is_public", true).Error)

	r := newEventRouter()
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret",
		Packet{"name": "grading-begin", "submission-id": 7, "pretested": false}))
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", acceptedCases()))
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret",
		Packet{"name": "grading-end", "submission-id": 7}))

	var n int64
	require.NoError(t, db.DB.Model(&models.UserAchievement{}).
		Joins("JOIN achievement ON achievement.id = user_achievement.achievement_id").
		Where("achievement.`key` = ?", "first_blood").Count(&n).Error)
	require.Equal(t, int64(1), n)
}
