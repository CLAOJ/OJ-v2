package solution

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/problemdata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const cpp, py, scratch = 1, 2, 3 // languages; scratch takes files

// setup has problem 5 ("sum") that allows the three languages.
func setup(t *testing.T) models.Problem {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(&models.Problem{}, &models.Language{}, &models.LanguageLimit{},
		&models.ProblemSolution{}, &models.ProblemSolutionRun{}, &models.ProblemSolutionRunCase{}))
	db.DB = database
	old := config.C.App.ProblemDataRoot
	config.C.App.ProblemDataRoot = t.TempDir()
	t.Cleanup(func() { config.C.App.ProblemDataRoot = old })
	for id, l := range map[uint]models.Language{cpp: {Key: "CPP17"}, py: {Key: "PY3"}, scratch: {Key: "SCRATCH", FileOnly: true}} {
		l.ID = id
		require.NoError(t, db.DB.Create(&l).Error)
	}
	p := models.Problem{ID: 5, Code: "sum", TimeLimit: 1, MemoryLimit: 65536}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
	allow(t, 5, cpp, py, scratch)
	return p
}

func allow(t *testing.T, problem uint, languages ...uint) {
	t.Helper()
	require.NoError(t, db.DB.Exec("DELETE FROM judge_problem_allowed_languages WHERE problem_id = ?", problem).Error)
	for _, l := range languages {
		require.NoError(t, db.DB.Exec("INSERT INTO judge_problem_allowed_languages (problem_id, language_id) VALUES (?, ?)", problem, l).Error)
	}
}

func sample(language uint, source string) Input {
	return Input{IsMain: true, LanguageID: language, Source: source}
}

func finish(t *testing.T, run uint, results ...string) {
	t.Helper()
	for i, r := range results {
		require.NoError(t, db.DB.Create(&models.ProblemSolutionRunCase{RunID: run, Case: i + 1, Status: r}).Error)
	}
	require.NoError(t, Finish(db.DB, run, "D", ""))
}

func sampleState(t *testing.T, p models.Problem) string {
	t.Helper()
	states, err := SampleStates([]models.Problem{p})
	require.NoError(t, err)
	return states[p.ID]
}

func TestSampleStates(t *testing.T) {
	p := setup(t)
	assert.Equal(t, StateNone, sampleState(t, p))

	s, err := Create(p.ID, sample(cpp, "int main(){}"), 31)
	require.NoError(t, err)
	assert.Equal(t, StateNew, sampleState(t, p))

	run := func() uint {
		t.Helper()
		started, _, err := Start(p, nil)
		require.NoError(t, err)
		require.Len(t, started, 1)
		return started[0]
	}
	id := run()
	assert.Equal(t, StateRunning, sampleState(t, p))
	finish(t, id, "AC", "AC")
	assert.Equal(t, StateOK, sampleState(t, p))

	// Everything that a result depends on makes it old; going back makes it count again.
	p.TimeLimit = 2
	assert.Equal(t, StateOutdated, sampleState(t, p))
	p.TimeLimit = 1
	assert.Equal(t, StateOK, sampleState(t, p))
	own := models.LanguageLimit{ProblemID: p.ID, LanguageID: cpp, TimeLimit: 3, MemoryLimit: 65536}
	require.NoError(t, db.DB.Create(&own).Error)
	assert.Equal(t, StateOutdated, sampleState(t, p))
	p.TimeLimit = 2
	finish(t, run(), "AC")
	p.TimeLimit = 9
	assert.Equal(t, StateOK, sampleState(t, p), "the general limit does not matter to a language with its own")
	require.NoError(t, db.DB.Delete(&own).Error)

	finish(t, run(), "AC", "WA")
	assert.Equal(t, StateFailed, sampleState(t, p))

	in := sample(cpp, "int main(){return 0;}")
	s, err = Update(p.ID, s.ID, s.Version, in, 32)
	require.NoError(t, err)
	assert.Equal(t, StateOutdated, sampleState(t, p), "a changed code was not judged")

	allow(t, p.ID, py)
	assert.Equal(t, StateLanguage, sampleState(t, p))
	_, _, err = Start(p, nil)
	assert.ErrorIs(t, err, ErrLanguage)

	allow(t, p.ID, scratch)
	require.NoError(t, DeleteAll(db.DB, p.ID))
	assert.Empty(t, sampleState(t, p), "a problem that takes only files needs no sample code")
	allow(t, p.ID)
	assert.Equal(t, StateNone, sampleState(t, p))
}

func TestRunDoesWhatIsExpected(t *testing.T) {
	for _, tc := range []struct {
		expected, status string
		results          []string
		want             bool
	}{
		{"AC", "D", []string{"AC", "AC"}, true},
		{"AC", "D", []string{"AC", "SC"}, false},
		{"AC", "D", nil, false}, // a judge that ran nothing
		{"AC", "CE", nil, false},
		{"TLE", "D", []string{"AC", "TLE", "SC"}, true},
		{"TLE", "D", []string{"AC", "WA"}, false},
		{"TLE", "D", []string{"RTE", "TLE"}, true},
		{"TLE", "IE", []string{"TLE"}, false},
		{"WA", "D", []string{"AC", "WA"}, true},
		{"WA", "D", []string{"AC", "RTE"}, true},
		{"WA", "D", []string{"AC", "TLE"}, false},
		{"WA", "D", []string{"AC", "AC"}, false},
		{"WA", "CE", nil, false},
	} {
		run := Run{ProblemSolutionRun: models.ProblemSolutionRun{Status: tc.status}}
		for _, r := range tc.results {
			run.Cases = append(run.Cases, models.ProblemSolutionRunCase{Status: r})
		}
		assert.Equal(t, tc.want, run.does(tc.expected), "%s with %s %v", tc.expected, tc.status, tc.results)
	}
}

func TestCreateRefuses(t *testing.T) {
	p := setup(t)
	check := Input{Name: " slow ", LanguageID: py, Source: "x", Expected: "TLE"}
	with := func(change func(*Input)) Input {
		in := check
		change(&in)
		return in
	}
	for want, in := range map[error]Input{
		ErrName:     with(func(in *Input) { in.Name = " " }),
		ErrSource:   with(func(in *Input) { in.Source = " \n" }),
		ErrExpected: with(func(in *Input) { in.Expected = "RTE" }),
		ErrLanguage: with(func(in *Input) { in.LanguageID = scratch }),
	} {
		_, err := Create(p.ID, in, 31)
		assert.ErrorIs(t, err, want)
	}
	_, err := Create(p.ID, with(func(in *Input) { in.Source = strings.Repeat("a", MaxSource+1) }), 31)
	assert.ErrorIs(t, err, ErrSource)

	for range MaxChecks {
		s, err := Create(p.ID, check, 31)
		require.NoError(t, err)
		assert.Equal(t, "slow", s.Name)
	}
	_, err = Create(p.ID, check, 31)
	assert.ErrorIs(t, err, ErrFull)
	_, err = Create(p.ID, sample(cpp, "x"), 31)
	require.NoError(t, err, "check codes take no room from the sample code")
	_, err = Create(p.ID, sample(cpp, "y"), 31)
	assert.ErrorIs(t, err, ErrExists)
}

func TestUpdateAndDelete(t *testing.T) {
	p := setup(t)
	s, err := Create(p.ID, sample(cpp, "a"), 31)
	require.NoError(t, err)
	_, err = Update(p.ID, s.ID, 1, sample(py, "b"), 32)
	require.NoError(t, err)
	_, err = Update(p.ID, s.ID, 1, sample(cpp, "c"), 33)
	assert.ErrorIs(t, err, ErrChanged, "the second editor saw the first version")
	codes, err := List(p)
	require.NoError(t, err)
	require.Len(t, codes, 1)
	assert.Equal(t, "b", codes[0].Source)
	assert.Equal(t, "PY3", codes[0].Language.Key)
	assert.EqualValues(t, 32, codes[0].SavedByID)

	_, err = Update(6, s.ID, 2, sample(cpp, "d"), 31)
	assert.ErrorIs(t, err, ErrNotFound, "a code of another problem")
	_, err = Delete(6, s.ID)
	assert.ErrorIs(t, err, ErrNotFound)

	first, _, err := Start(p, []uint{s.ID})
	require.NoError(t, err)
	_, replaced, err := Start(p, []uint{s.ID})
	require.NoError(t, err)
	assert.Equal(t, first, replaced)
	runs, err := Delete(p.ID, s.ID)
	require.NoError(t, err)
	assert.Len(t, runs, 1)
	_, err = ForJudge(runs[0])
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestCopyTakesCodesWithoutRuns(t *testing.T) {
	p := setup(t)
	_, err := Create(p.ID, sample(cpp, "a"), 31)
	require.NoError(t, err)
	_, _, err = Start(p, nil)
	require.NoError(t, err)
	to := models.Problem{ID: 6, Code: "copy", TimeLimit: 1, MemoryLimit: 65536}
	allow(t, 6, cpp)
	require.NoError(t, Copy(db.DB, 5, 6))
	assert.Equal(t, StateNew, sampleState(t, to))
	assert.Equal(t, StateRunning, sampleState(t, p))
}

func TestForJudgeUsesOwnLimits(t *testing.T) {
	p := setup(t)
	_, err := Create(p.ID, sample(py, "print()"), 31)
	require.NoError(t, err)
	require.NoError(t, db.DB.Create(&models.LanguageLimit{ProblemID: p.ID, LanguageID: py, TimeLimit: 0.25, MemoryLimit: 2048}).Error)
	started, _, err := Start(p, nil)
	require.NoError(t, err)
	j, err := ForJudge(started[0])
	require.NoError(t, err)
	assert.Equal(t, Judged{"sum", "PY3", "print()", Limits{0.25, 2048}, 31}, j)
	var run models.ProblemSolutionRun
	require.NoError(t, db.DB.First(&run).Error)
	assert.WithinDuration(t, time.Now(), run.CreatedAt, time.Minute)
}

// A release does not make the results from before it old, and a failed hand-over does.
func TestWhenARunCounts(t *testing.T) {
	p := setup(t)
	t.Chdir(t.TempDir()) // the reason of a failed hand-over lies under it
	s, err := Create(p.ID, sample(cpp, "int main(){}"), 31)
	require.NoError(t, err)
	dir := filepath.Join(config.C.App.ProblemDataRoot, p.Code)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	write := func(source string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "chk.cpp"), []byte(source), 0o644))
	}
	write("return 0;")
	started, _, err := Start(p, []uint{s.ID})
	require.NoError(t, err)
	finish(t, started[0], "AC")
	var run models.ProblemSolutionRun
	require.NoError(t, db.DB.First(&run).Error)
	assert.Len(t, run.Fingerprint, 64)
	assert.Equal(t, fingerprint2, run.Fingerprint[:2])
	assert.Equal(t, StateOK, sampleState(t, p))

	now, err := look(db.DB, []models.Problem{p})
	require.NoError(t, err)
	old := now.sum(&p, cpp, "", problemdata.OldFingerprint)
	require.NoError(t, db.DB.Model(&run).Update("fingerprint", old).Error)
	assert.Equal(t, StateOK, sampleState(t, p))
	write("return 10;")
	assert.Equal(t, StateOutdated, sampleState(t, p))
	require.NoError(t, db.DB.Model(&run).Update("fingerprint", "").Error)
	assert.Equal(t, StateOutdated, sampleState(t, p))

	started, _, err = Start(p, []uint{s.ID})
	require.NoError(t, err)
	finish(t, started[0], "AC")
	require.NoError(t, problemdata.SetSyncError(p.Code, "the disk is full"))
	assert.Equal(t, StateOutdated, sampleState(t, p), "the judges have other tests")
	require.NoError(t, problemdata.SetSyncError(p.Code, ""))
	assert.Equal(t, StateOK, sampleState(t, p))
}

func TestFailedChecks(t *testing.T) {
	p := setup(t)
	failed, err := FailedChecks(p)
	require.NoError(t, err)
	assert.Empty(t, failed)
	for name, result := range map[string]string{"slow": "AC", "wrong": "WA"} {
		s, err := Create(p.ID, Input{Name: name, LanguageID: cpp, Source: "x", Expected: models.ExpectWrong}, 31)
		require.NoError(t, err)
		started, _, err := Start(p, []uint{s.ID})
		require.NoError(t, err)
		finish(t, started[0], result)
	}
	failed, err = FailedChecks(p)
	require.NoError(t, err)
	assert.Equal(t, []string{"slow"}, failed)
}
