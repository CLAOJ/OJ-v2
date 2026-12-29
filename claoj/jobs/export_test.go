package jobs

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The export job must not overwrite the admin-only notes column, and must not
// leave expired archives on disk (audit finding HandleUserExportTask.notes-column-overwrite).
func TestHandleUserExportTask_KeepsNotesAndPrunesStaleArchives(t *testing.T) {
	t.Chdir(t.TempDir())
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.Profile{}, &models.Organization{}, &models.Language{}, &models.Problem{},
		&models.Submission{}, &models.SubmissionSource{}, &models.Comment{}, &models.BlogPost{},
		&models.Ticket{}, &models.TicketMessage{}, &models.Contest{}, &models.ContestParticipation{},
		&models.UserPreference{}, &models.ExamAttempt{}, &models.ExamAttemptProblem{},
	))
	db.DB = database
	u := models.AuthUser{Username: "exp", IsActive: true, DateJoined: time.Now()}
	require.NoError(t, db.DB.Create(&u).Error)
	var created models.Profile
	note := "staff note: watch this account"
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Profile{UserID: u.ID, Timezone: "UTC", Notes: &note}).Error)

	require.NoError(t, db.DB.Where("user_id = ?", u.ID).First(&created).Error)
	require.NoError(t, db.DB.Create(&models.UserPreference{ProfileID: created.ID, VietnameseOccasions: true}).Error)

	stale := filepath.Join("exports", "export_9_1.zip")
	require.NoError(t, os.MkdirAll("exports", 0o755))
	require.NoError(t, os.WriteFile(stale, []byte("old"), 0o644))
	old := time.Now().Add(-48 * time.Hour)
	require.NoError(t, os.Chtimes(stale, old, old))

	payload, _ := json.Marshal(ExportPayload{UserID: u.ID})
	require.NoError(t, HandleUserExportTask(t.Context(), asynq.NewTask(TypeUserExport, payload)))

	var p models.Profile
	require.NoError(t, db.DB.Where("user_id = ?", u.ID).First(&p).Error)
	require.NotNil(t, p.Notes)
	require.Equal(t, note, *p.Notes)
	_, statErr := os.Stat(stale)
	require.True(t, os.IsNotExist(statErr), "expired export archive was not removed")

	made, _ := filepath.Glob(filepath.Join("exports", "export_*.zip"))
	require.Len(t, made, 1)
	archive, err := zip.OpenReader(made[0])
	require.NoError(t, err)
	defer archive.Close()
	file, err := archive.Open("profile.json")
	require.NoError(t, err)
	var exported map[string]any
	require.NoError(t, json.NewDecoder(file).Decode(&exported))
	require.Equal(t, true, exported["vietnamese_occasions"])
}
