package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func TestHandleBurstScoreTask(t *testing.T) {
	database := setupMossDB(t)
	require.NoError(t, database.AutoMigrate(&models.BurstFlag{}))
	old := db.DB
	db.DB = database
	t.Cleanup(func() { db.DB = old })

	now := time.Now()
	for i := 0; i < 12; i++ {
		p := models.Problem{Code: fmt.Sprintf("burst%d", i), Name: "B"}
		require.NoError(t, database.Omit(clause.Associations).Create(&p).Error)
		ac := "AC"
		require.NoError(t, database.Create(&models.Submission{
			UserID: 7, ProblemID: p.ID, Date: now.Add(-time.Duration(i) * time.Minute),
			LanguageID: 1, Status: "D", Result: &ac,
		}).Error)
	}
	payload, err := json.Marshal(map[string]any{"profile_id": 7})
	require.NoError(t, err)
	require.NoError(t, HandleBurstScoreTask(context.Background(), asynq.NewTask(TypeBurstScore, payload)))

	var flag models.BurstFlag
	require.NoError(t, database.Where("user_id = ?", 7).First(&flag).Error)
	require.Equal(t, "open", flag.Status)
}
