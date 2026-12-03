package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// burstScoreDB seeds user 7 with 12 accepted submissions inside the window, so
// burst.Score opens a flag for them.
func burstScoreDB(t *testing.T) *gorm.DB {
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
	return database
}

type burstEnqueueRec struct {
	calls   int
	flagID  uint
	problem []uint
	delay   time.Duration
}

// stubEnqueueBurstReference records every auto-enqueue call instead of queueing it.
func stubEnqueueBurstReference(t *testing.T) *burstEnqueueRec {
	rec := &burstEnqueueRec{}
	old := EnqueueBurstReference
	EnqueueBurstReference = func(flagID uint, problemIDs []uint, delay time.Duration) error {
		rec.calls++
		rec.flagID, rec.problem, rec.delay = flagID, problemIDs, delay
		return nil
	}
	t.Cleanup(func() { EnqueueBurstReference = old })
	return rec
}

func runBurstScoreHandler(t *testing.T) error {
	t.Helper()
	payload, err := json.Marshal(map[string]any{"profile_id": 7})
	require.NoError(t, err)
	return HandleBurstScoreTask(context.Background(), asynq.NewTask(TypeBurstScore, payload))
}

func TestHandleBurstScoreTask(t *testing.T) {
	database := burstScoreDB(t)
	require.NoError(t, runBurstScoreHandler(t))

	var flag models.BurstFlag
	require.NoError(t, database.Where("user_id = ?", 7).First(&flag).Error)
	require.Equal(t, "open", flag.Status)
}

func TestBurstScore_EnqueuesDelayedReview(t *testing.T) {
	database := burstScoreDB(t)
	rec := stubEnqueueBurstReference(t)
	require.NoError(t, runBurstScoreHandler(t))

	var flag models.BurstFlag
	require.NoError(t, database.Where("user_id = ?", 7).First(&flag).Error)
	require.Equal(t, 1, rec.calls)
	require.Equal(t, flag.ID, rec.flagID)
	require.Nil(t, rec.problem, "auto review generates no references")
	require.Equal(t, burstReviewDelay, rec.delay)
	require.Equal(t, 10*time.Minute, rec.delay)
}

func TestBurstScore_EnqueueFailureKeepsScoring(t *testing.T) {
	database := burstScoreDB(t)
	old := EnqueueBurstReference
	EnqueueBurstReference = func(uint, []uint, time.Duration) error { return errors.New("redis down") }
	t.Cleanup(func() { EnqueueBurstReference = old })

	require.NoError(t, runBurstScoreHandler(t), "a queue failure must not fail scoring")
	var flag models.BurstFlag
	require.NoError(t, database.Where("user_id = ?", 7).First(&flag).Error)
	require.Equal(t, "open", flag.Status)
}

func TestBurstScore_SkipsRunningReview(t *testing.T) {
	database := burstScoreDB(t)
	require.NoError(t, runBurstScoreHandler(t))
	require.NoError(t, database.Model(&models.BurstFlag{}).Where("user_id = ?", 7).
		Update("reference_status", "running").Error)

	rec := stubEnqueueBurstReference(t)
	// The second run finds the same open flag with nothing new, so Score returns it unchanged.
	require.NoError(t, runBurstScoreHandler(t))
	require.Zero(t, rec.calls, "a running review is not enqueued again")
}

func TestBurstScore_SkipsDecidedFlag(t *testing.T) {
	database := burstScoreDB(t)
	require.NoError(t, runBurstScoreHandler(t))
	require.NoError(t, database.Model(&models.BurstFlag{}).Where("user_id = ?", 7).
		Update("status", "dismissed").Error)

	rec := stubEnqueueBurstReference(t)
	// Score never returns a decided flag (its submissions are used up), so the handler
	// gets nil and enqueues nothing.
	require.NoError(t, runBurstScoreHandler(t))
	require.Zero(t, rec.calls, "a decided flag is not reviewed")
}

func TestBurstScore_ReviewedFlagNotRequeued(t *testing.T) {
	for _, status := range []string{"done", "failed"} {
		t.Run(status, func(t *testing.T) {
			database := burstScoreDB(t)
			require.NoError(t, runBurstScoreHandler(t))
			require.NoError(t, database.Model(&models.BurstFlag{}).Where("user_id = ?", 7).
				Update("reference_status", status).Error)

			rec := stubEnqueueBurstReference(t)
			require.NoError(t, runBurstScoreHandler(t))
			require.Zero(t, rec.calls, "a reviewed flag is not auto-reviewed again")
		})
	}
}
