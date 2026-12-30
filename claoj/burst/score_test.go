package burst

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func burstFlagSignals(t *testing.T, f *models.BurstFlag) Signals {
	t.Helper()
	var s Signals
	require.NoError(t, json.Unmarshal([]byte(f.Signals), &s))
	return s
}

func flagIDs(t *testing.T, f *models.BurstFlag) []uint {
	t.Helper()
	var ids []uint
	require.NoError(t, json.Unmarshal([]byte(f.SubmissionIDs), &ids))
	return ids
}

func TestScore_CreatesFlag(t *testing.T) {
	db := setupBurstDB(t)
	base := time.Now().Add(-20 * time.Minute)
	for i := 0; i < 12; i++ {
		p := addBurstProblem(t, db)
		addBurstSubmission(t, db, 7, p.ID, base.Add(time.Duration(i)*time.Minute))
	}

	f, err := Score(db, 7, base.Add(12*time.Minute))
	require.NoError(t, err)
	require.NotNil(t, f)
	require.Equal(t, "open", f.Status)
	require.Len(t, flagIDs(t, f), 12)
	s := burstFlagSignals(t, f)
	require.Equal(t, 12, s.Problems)
	require.Equal(t, 1.0, s.LifetimeShare)
	require.True(t, s.HardnessJump)
	require.InDelta(t, ScoreOf(s), f.Score, 0.0001)
}

func TestScore_ExtendsOpenFlag(t *testing.T) {
	db := setupBurstDB(t)
	base := time.Now().Add(-time.Hour)
	for i := 0; i < 12; i++ {
		p := addBurstProblem(t, db)
		addBurstSubmission(t, db, 7, p.ID, base.Add(time.Duration(i)*time.Minute))
	}
	first, err := Score(db, 7, base.Add(11*time.Minute))
	require.NoError(t, err)
	require.NotNil(t, first)

	for i := 0; i < 10; i++ {
		p := addBurstProblem(t, db)
		addBurstSubmission(t, db, 7, p.ID, base.Add(31*time.Minute+time.Duration(i)*time.Minute))
	}
	second, err := Score(db, 7, base.Add(42*time.Minute))
	require.NoError(t, err)
	require.NotNil(t, second)
	require.Equal(t, first.ID, second.ID, "a burst straddling two windows stays one flag")
	require.Len(t, flagIDs(t, second), 22)
	require.Equal(t, 22, burstFlagSignals(t, second).Problems)

	var n int64
	require.NoError(t, db.Model(&models.BurstFlag{}).Count(&n).Error)
	require.Equal(t, int64(1), n)
	var notices []models.AdminNotice
	require.NoError(t, db.Find(&notices).Error)
	require.Len(t, notices, 1, "only a new flag is announced")
	require.Equal(t, fmt.Sprintf("/admin/burst-flags/%d", first.ID), notices[0].Link)
}

func TestScore_DismissedNotReopened(t *testing.T) {
	db := setupBurstDB(t)
	base := time.Now().Add(-20 * time.Minute)
	for i := 0; i < 12; i++ {
		p := addBurstProblem(t, db)
		addBurstSubmission(t, db, 7, p.ID, base.Add(time.Duration(i)*time.Minute))
	}
	f, err := Score(db, 7, base.Add(12*time.Minute))
	require.NoError(t, err)
	require.NotNil(t, f)
	require.NoError(t, db.Model(&models.BurstFlag{}).Where("id = ?", f.ID).Update("status", "dismissed").Error)

	again, err := Score(db, 7, base.Add(13*time.Minute))
	require.NoError(t, err)
	require.Nil(t, again, "the same ACs must not reopen a dismissed flag")

	p := addBurstProblem(t, db)
	fresh := addBurstSubmission(t, db, 7, p.ID, base.Add(14*time.Minute))
	opened, err := Score(db, 7, base.Add(15*time.Minute))
	require.NoError(t, err)
	require.NotNil(t, opened)
	require.NotEqual(t, f.ID, opened.ID)
	require.Equal(t, []uint{fresh.ID}, flagIDs(t, opened))
}
