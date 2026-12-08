package streak

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func TestSolvedCounts_FirstACInProfileTimezone(t *testing.T) {
	database := setupStreakDB(t)
	profile := mkProfile(t, database, "Asia/Ho_Chi_Minh")
	pub := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	at := func(s string) time.Time {
		v, err := time.Parse("2006-01-02 15:04", s)
		require.NoError(t, err)
		return v
	}
	p1 := mkProblem(t, database, true, false, pub)
	ac(t, database, profile.ID, p1.ID, at("2026-12-01 16:30")) // 23:30 local
	ac(t, database, profile.ID, p1.ID, at("2026-12-03 02:00")) // solved again: not new
	p2 := mkProblem(t, database, true, false, pub)
	ac(t, database, profile.ID, p2.ID, at("2026-12-01 17:30")) // 00:30 on the 2nd local
	p3 := mkProblem(t, database, true, false, pub)
	s := ac(t, database, profile.ID, p3.ID, at("2026-12-04 02:00"))
	require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", s.ID).Update("is_archived", true).Error)
	private := mkProblem(t, database, false, false, pub)
	ac(t, database, profile.ID, private.ID, at("2026-12-05 02:00"))
	p4 := mkProblem(t, database, true, false, pub)
	ac(t, database, profile.ID, p4.ID, at("2026-12-01 10:00")) // 17:00 local

	counts, err := SolvedCounts(database, profile.ID)
	require.NoError(t, err)
	require.Equal(t, map[string]int{"2026-12-01": 2, "2026-12-02": 1}, counts)
}
