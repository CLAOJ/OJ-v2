package lesson

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestSeedPermissions_Idempotent(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(&models.DjangoContentType{}, &models.AuthPermission{}))

	require.NoError(t, SeedPermissions(database))
	require.NoError(t, SeedPermissions(database))

	var ct models.DjangoContentType
	require.NoError(t, database.Where("app_label = ? AND model = ?", "judge", "lesson").First(&ct).Error)
	for codename, name := range map[string]string{
		"edit_lesson":    "Can write lessons",
		"publish_lesson": "Can publish lessons",
	} {
		var perms []models.AuthPermission
		require.NoError(t, database.Where("codename = ?", codename).Find(&perms).Error)
		require.Len(t, perms, 1, codename)
		require.Equal(t, name, perms[0].Name)
		require.Equal(t, ct.ID, perms[0].ContentTypeID)
	}
}

func courseDB(t *testing.T) *gorm.DB {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.LessonCourse{}, &models.LessonCourseEnrollment{}, &models.LessonStage{}, &models.LessonTrack{}))
	return database
}

func TestSeedCourses(t *testing.T) {
	database := courseDB(t)
	require.NoError(t, database.Exec("CREATE TABLE lesson_enrollment (profile_id INTEGER PRIMARY KEY, created_at DATETIME NOT NULL, track_id INTEGER)").Error)
	joined := time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC)
	require.NoError(t, database.Exec("INSERT INTO lesson_enrollment VALUES (7, ?, NULL), (8, ?, 3)", joined, joined).Error)
	require.NoError(t, database.Exec("INSERT INTO lesson_stage (title, summary, position) VALUES ('One', '', 1)").Error)
	require.NoError(t, database.Exec("INSERT INTO lesson_track (slug, title, note, kind) VALUES ('voi', 'VOI', '', 'exam')").Error)

	require.NoError(t, SeedCourses(database))
	require.NoError(t, SeedCourses(database))

	var courses []models.LessonCourse
	require.NoError(t, database.Find(&courses).Error)
	require.Equal(t, []models.LessonCourse{{ID: models.FirstCourseID, Slug: "lap-trinh-thi-dau", Title: "Lập trình thi đấu",
		Summary: courses[0].Summary, Position: 1, IsPublic: true}}, courses)
	var stage models.LessonStage
	var track models.LessonTrack
	require.NoError(t, database.First(&stage).Error)
	require.NoError(t, database.First(&track).Error)
	require.Equal(t, models.FirstCourseID, stage.CourseID)
	require.Equal(t, models.FirstCourseID, track.CourseID)

	var rows []models.LessonCourseEnrollment
	require.NoError(t, database.Order("profile_id").Find(&rows).Error)
	require.Len(t, rows, 2)
	require.Equal(t, uint(7), rows[0].ProfileID)
	require.Equal(t, models.FirstCourseID, rows[0].CourseID)
	require.True(t, joined.Equal(rows[0].CreatedAt))
	require.Nil(t, rows[0].TrackID)
	require.Equal(t, uint(3), *rows[1].TrackID)

	// Someone who leaves is not brought back by the next start.
	require.NoError(t, database.Delete(&models.LessonCourseEnrollment{}, "profile_id = ?", 7).Error)
	require.NoError(t, SeedCourses(database))
	var n int64
	require.NoError(t, database.Model(&models.LessonCourseEnrollment{}).Count(&n).Error)
	require.Equal(t, int64(1), n)
}

func TestSeedCourses_FreshDatabase(t *testing.T) {
	database := courseDB(t)
	require.NoError(t, SeedCourses(database))
	var course models.LessonCourse
	require.NoError(t, database.First(&course, models.FirstCourseID).Error)
}
