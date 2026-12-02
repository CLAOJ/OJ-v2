package achievement

import (
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

var hiddenSetKeys = []string{
	"reverse_sweep", "finishing_blow", "night_owl", "one_shot", "first_to_solve",
	"clean_sweep", "dark_horse", "unyielding", "anniversary",
}

func utc(s string) time.Time {
	at, err := time.Parse("2006-01-02 15:04:05", s)
	if err != nil {
		panic(err)
	}
	return at
}

func TestSeed_HiddenSetRows(t *testing.T) {
	database := setupAchDB(t)
	for _, key := range hiddenSetKeys {
		a := achievementByKey(t, database, key)
		require.True(t, a.Hidden, key)
		require.True(t, a.Active, key)
		if key == "anniversary" {
			require.Equal(t, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, a.Thresholds())
		} else {
			require.Nil(t, a.Thresholds(), key)
		}
	}
}

// 02:00-03:59 Vietnam time is 19:00-20:59 UTC the day before.
func TestRule_NightOwl(t *testing.T) {
	database := setupAchDB(t)
	problem := mkProblem(t, database, true, false, 50, 100)

	owl := mkUser(t, database, false, false)
	addResult(t, database, owl.ID, problem.ID, "AC", utc("2026-12-01 19:00:00"))
	require.Equal(t, 1, valueOf(t, database, owl.ID, "night_owl"))

	edge := mkUser(t, database, false, false)
	addResult(t, database, edge.ID, problem.ID, "AC", utc("2026-12-01 18:59:59"))
	addResult(t, database, edge.ID, problem.ID, "AC", utc("2026-12-01 21:00:00"))
	addResult(t, database, edge.ID, problem.ID, "WA", utc("2026-12-01 19:30:00"))
	require.Equal(t, 0, valueOf(t, database, edge.ID, "night_owl"))

	late := mkUser(t, database, false, false)
	addResult(t, database, late.ID, problem.ID, "AC", utc("2026-12-01 20:59:59"))
	require.Equal(t, 1, valueOf(t, database, late.ID, "night_owl"))

	archived := mkUser(t, database, false, false)
	s := addResult(t, database, archived.ID, problem.ID, "AC", utc("2026-12-01 19:30:00"))
	require.NoError(t, database.Model(&models.Submission{}).Where("id = ?", s.ID).Update("is_archived", true).Error)
	require.Equal(t, 0, valueOf(t, database, archived.ID, "night_owl"))
}

func TestRule_Unyielding(t *testing.T) {
	database := setupAchDB(t)
	start := utc("2026-11-01 00:00:00")
	fight := func(fails int) models.Profile {
		user := mkUser(t, database, false, false)
		problem := mkProblem(t, database, true, false, 50, 100)
		for i := 0; i < fails; i++ {
			addResult(t, database, user.ID, problem.ID, "WA", start.Add(time.Duration(i)*time.Minute))
		}
		addResult(t, database, user.ID, problem.ID, "AC", start.Add(time.Duration(fails)*time.Minute))
		return user
	}
	require.Equal(t, 0, valueOf(t, database, fight(49).ID, "unyielding"))
	require.Equal(t, 1, valueOf(t, database, fight(50).ID, "unyielding"))
}

func TestRule_OneShot(t *testing.T) {
	database := setupAchDB(t)
	at := utc("2026-11-01 00:00:00")
	try := func(problem models.Problem, results ...string) int {
		user := mkUser(t, database, false, false)
		for i, r := range results {
			addResult(t, database, user.ID, problem.ID, r, at.Add(time.Duration(i)*time.Minute))
		}
		return valueOf(t, database, user.ID, "one_shot")
	}
	hard := func() models.Problem { return mkProblem(t, database, true, false, 9.9, 20) }

	require.Equal(t, 1, try(hard(), "AC"))
	require.Equal(t, 0, try(hard(), "WA", "AC"))
	require.Equal(t, 1, try(hard(), "CE", "AC"), "a compile error is not a try")
	require.Equal(t, 0, try(mkProblem(t, database, true, false, 10, 20), "AC"))
	require.Equal(t, 0, try(mkProblem(t, database, true, false, 5, 19), "AC"))
	require.Equal(t, 0, try(mkProblem(t, database, false, false, 5, 50), "AC"))
}
