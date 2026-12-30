package achievement

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// sat stores an attempt that ended at end, with one submission worth points of 10.
func sat(t *testing.T, database *gorm.DB, profileID, examID, problemID uint, mode string, end time.Time, points float64) models.Submission {
	t.Helper()
	a := models.ExamAttempt{UserID: profileID, ExamID: examID, ExamName: "x", Mode: mode, Minutes: 60, StartedAt: end.Add(-time.Hour), EndsAt: end}
	require.NoError(t, database.Create(&a).Error)
	require.NoError(t, database.Create(&models.ExamAttemptProblem{AttemptID: a.ID, ProblemID: problemID, MaxScore: 100}).Error)
	result := "WA"
	s := models.Submission{UserID: profileID, ProblemID: problemID, Date: end.Add(-time.Minute), Status: "D", Result: &result, CasePoints: points, CaseTotal: 10}
	require.NoError(t, database.Omit(clause.Associations).Create(&s).Error)
	return s
}

func TestExamsFinished(t *testing.T) {
	database := setupAchDB(t)
	p := mkUser(t, database, false, false)
	partial, whole := mkProblem(t, database, true, false, 50, 1), mkProblem(t, database, true, false, 50, 1)
	require.NoError(t, database.Model(&partial).UpdateColumn("partial", true).Error)
	require.NoError(t, database.Model(&whole).UpdateColumn("partial", false).Error)
	ago := func(h int) time.Time { return time.Now().Add(-time.Duration(h) * time.Hour) }

	sat(t, database, p.ID, 1, partial.ID, "practice", ago(10), 3)
	sat(t, database, p.ID, 1, partial.ID, "practice", ago(20), 3) // the same exam again
	sat(t, database, p.ID, 2, whole.ID, "exam", ago(30), 10)
	sat(t, database, p.ID, 3, partial.ID, "exam", ago(40), 0)                         // no points
	sat(t, database, p.ID, 4, whole.ID, "exam", ago(50), 9)                           // no partial points there
	sat(t, database, p.ID, 5, partial.ID, "exam", time.Now().Add(30*time.Minute), 10) // still running
	held := sat(t, database, p.ID, 6, partial.ID, "exam", ago(60), 10)
	require.NoError(t, database.Model(&held).Updates(map[string]any{"status": "SB", "result": nil, "case_points": 0}).Error)
	archived := sat(t, database, p.ID, 7, partial.ID, "exam", ago(70), 10)
	require.NoError(t, database.Model(&archived).UpdateColumn("is_archived", true).Error)
	for exam, minutes := range map[uint]int{9: 29, 10: 30} { // too short, and just long enough
		end := ago(int(exam) * 10)
		sat(t, database, p.ID, exam, partial.ID, "practice", end, 10)
		require.NoError(t, database.Model(&models.ExamAttempt{}).Where("exam_id = ?", exam).
			UpdateColumn("started_at", end.Add(-time.Duration(minutes)*time.Minute)).Error)
	}
	empty := models.ExamAttempt{UserID: p.ID, ExamID: 8, ExamName: "x", Mode: "exam", StartedAt: ago(81), EndsAt: ago(80)}
	require.NoError(t, database.Create(&empty).Error)

	require.Equal(t, 3, valueOf(t, database, p.ID, ExamTakerKey))
	require.Equal(t, 1, valueOf(t, database, p.ID, ExamStrictKey))
}

func TestSweepChecksExamsWhoseTimeRanOut(t *testing.T) {
	database := setupAchDB(t)
	require.NoError(t, database.Create(&models.MiscConfig{Key: backfillDoneKey, Value: "1"}).Error)
	problem := mkProblem(t, database, true, false, 50, 1)
	recent, old := mkUser(t, database, false, false), mkUser(t, database, false, false)
	now := time.Now()
	sat(t, database, recent.ID, 1, problem.ID, "practice", now.Add(-10*time.Minute), 10)
	sat(t, database, old.ID, 1, problem.ID, "practice", now.Add(-5*time.Hour), 10)

	for range 2 { // the second run finds the same attempt and says nothing new
		require.NoError(t, Sweep(database, now, now.Add(-time.Hour)))
	}
	taker := achievementByKey(t, database, ExamTakerKey)
	var held []models.UserAchievement
	require.NoError(t, database.Where("achievement_id = ?", taker.ID).Find(&held).Error)
	require.Len(t, held, 1)
	require.Equal(t, recent.ID, held[0].UserID)
	var told int64
	require.NoError(t, database.Model(&models.Notification{}).Where("user_id = ?", recent.UserID).Count(&told).Error)
	require.EqualValues(t, 1, told)
}
