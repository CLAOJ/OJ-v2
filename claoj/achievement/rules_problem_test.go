package achievement

import (
	"sort"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func mkType(t *testing.T, database *gorm.DB, name string) models.ProblemType {
	t.Helper()
	pt := models.ProblemType{Name: name, FullName: name}
	require.NoError(t, database.Create(&pt).Error)
	return pt
}

func addProblemType(t *testing.T, database *gorm.DB, problem models.Problem, pt models.ProblemType) {
	t.Helper()
	require.NoError(t, database.Exec(
		"INSERT INTO judge_problem_types (problem_id, problemtype_id) VALUES (?, ?)",
		problem.ID, pt.ID).Error)
}

func addProblemPerson(t *testing.T, database *gorm.DB, table string, problem models.Problem, profile models.Profile) {
	t.Helper()
	require.NoError(t, database.Exec(
		"INSERT INTO "+table+" (problem_id, profile_id) VALUES (?, ?)",
		problem.ID, profile.ID).Error)
}

func TestPioneer_SkipsStaffAndSetters(t *testing.T) {
	database := setupAchDB(t)
	problem := mkProblem(t, database, true, false, 50, 100)

	staff := mkUser(t, database, true, false)
	tester := mkUser(t, database, false, false)
	addProblemPerson(t, database, "judge_problem_testers", problem, tester)
	hidden := mkUser(t, database, false, false)
	require.NoError(t, database.Model(&hidden).Update("is_unlisted", true).Error)
	a := mkUser(t, database, false, false)
	b := mkUser(t, database, false, false)

	base := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	addResult(t, database, hidden.ID, problem.ID, "AC", base.Add(-time.Hour))
	addResult(t, database, staff.ID, problem.ID, "AC", base)
	addResult(t, database, tester.ID, problem.ID, "AC", base.Add(time.Hour))
	addResult(t, database, a.ID, problem.ID, "AC", base.Add(2*time.Hour))
	addResult(t, database, b.ID, problem.ID, "AC", base.Add(3*time.Hour))

	require.Equal(t, 1, valueOf(t, database, a.ID, "pioneer"))
	require.Equal(t, 0, valueOf(t, database, b.ID, "pioneer"))
	require.Equal(t, 0, valueOf(t, database, staff.ID, "pioneer"))
	require.Equal(t, 0, valueOf(t, database, tester.ID, "pioneer"))
	require.Equal(t, 0, valueOf(t, database, hidden.ID, "pioneer"))
}

func TestTagMaster(t *testing.T) {
	database := setupAchDB(t)
	full := mkType(t, database, "full")
	short := mkType(t, database, "short")
	require.NoError(t, Seed(database))

	profile := mkUser(t, database, false, false)
	for i := 0; i < 5; i++ {
		p := mkProblem(t, database, true, false, 50, 100)
		addProblemType(t, database, p, full)
		addResult(t, database, profile.ID, p.ID, "AC", time.Now())
	}
	for i := 0; i < 4; i++ {
		p := mkProblem(t, database, true, false, 50, 100)
		addProblemType(t, database, p, short)
		addResult(t, database, profile.ID, p.ID, "AC", time.Now())
	}

	require.Equal(t, 1, valueOf(t, database, profile.ID, "tag_master:"+itoaID(full.ID)))
	require.Equal(t, 0, valueOf(t, database, profile.ID, "tag_master:"+itoaID(short.ID)))

	require.NoError(t, Check(database, profile.ID, EventBackfill{}, false))
	require.True(t, unlocked(t, database, profile.ID, "tag_master:"+itoaID(full.ID)))
}

func TestCheck_ACTouchesOnlyProblemTypes(t *testing.T) {
	database := setupAchDB(t)
	var types []models.ProblemType
	for i := 0; i < 10; i++ {
		types = append(types, mkType(t, database, "t"+itoaID(uint(i))))
	}
	require.NoError(t, Seed(database))

	problem := mkProblem(t, database, true, false, 50, 100)
	for i := 0; i < 3; i++ {
		addProblemType(t, database, problem, types[i])
	}
	profile := mkUser(t, database, false, false)
	addResult(t, database, profile.ID, problem.ID, "AC", time.Now())

	var evaluated []string
	onValue = func(key string) { evaluated = append(evaluated, key) }
	defer func() { onValue = nil }()

	require.NoError(t, Check(database, profile.ID, EventAC{ProfileID: profile.ID, ProblemID: problem.ID}, false))

	var typed []string
	for _, key := range evaluated {
		if _, ok := typedKeyID(key); ok {
			typed = append(typed, key)
		}
	}
	sort.Strings(typed)
	want := []string{
		"specialist:" + itoaID(types[0].ID), "specialist:" + itoaID(types[1].ID), "specialist:" + itoaID(types[2].ID),
		"tag_master:" + itoaID(types[0].ID), "tag_master:" + itoaID(types[1].ID), "tag_master:" + itoaID(types[2].ID),
	}
	sort.Strings(want)
	require.Equal(t, want, typed, "only the AC problem's types are evaluated")
}
