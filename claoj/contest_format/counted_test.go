package contest_format

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The formats use MariaDB functions, so this needs the server in EXAM_TEST_DSN,
// such as root:pw@tcp(127.0.0.1:3306)/. It makes and drops its own database.
func TestCountedSubmission(t *testing.T) {
	server := os.Getenv("EXAM_TEST_DSN")
	if server == "" {
		t.Skip("EXAM_TEST_DSN is not set")
	}
	open := func(name string) *gorm.DB {
		database, err := gorm.Open(mysql.Open(strings.TrimSuffix(server, "/")+"/"+name+"?charset=utf8mb4&parseTime=True&loc=UTC&time_zone=%27%2B00%3A00%27"),
			&gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
		require.NoError(t, err)
		sqlDB, err := database.DB()
		require.NoError(t, err)
		t.Cleanup(func() { sqlDB.Close() })
		return database
	}
	random := make([]byte, 6)
	_, err := rand.Read(random)
	require.NoError(t, err)
	name := "counted_test_" + hex.EncodeToString(random)
	admin := open("")
	require.NoError(t, admin.Exec("CREATE DATABASE "+name).Error)
	t.Cleanup(func() { admin.Exec("DROP DATABASE " + name) })
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	db.DB = open(name)
	require.NoError(t, db.DB.AutoMigrate(&models.Problem{}, &models.Submission{}, &models.SubmissionTestCase{}, &models.ContestSubmission{}, &models.ContestProblem{},
		&models.Contest{}, &models.ContestParticipation{}, &models.ContestMode{}))
	if !db.DB.Migrator().HasColumn(&models.ContestProblem{}, "points") { // made as a bare join table
		require.NoError(t, db.DB.Migrator().DropTable(&models.ContestProblem{}))
		require.NoError(t, db.DB.Migrator().CreateTable(&models.ContestProblem{}))
	}

	start := time.Date(2026, 5, 1, 8, 0, 0, 0, time.UTC)
	contest := models.Contest{ID: 1, Key: "c", Name: "C", StartTime: start, EndTime: start.Add(5 * time.Hour), PointsPrecision: 2}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&contest).Error)
	for id, code := range map[uint]string{1: "p", 2: "q"} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Problem{ID: id, Code: code, Name: code, Points: 1}).Error)
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestProblem{ID: 90, ContestID: 1, ProblemID: 1, Points: 100}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestProblem{ID: 91, ContestID: 1, ProblemID: 2, Points: 100, Order: 1}).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestParticipation{ID: 40, ContestID: 1, UserID: 1, RealStart: start}).Error)
	id := uint(100)
	submit := func(problem uint, minutes int, status, result string, points float64) {
		id++
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{ID: id, UserID: 1, ProblemID: 1, Status: status, Result: &result,
			Date: start.Add(time.Duration(minutes) * time.Minute), CasePoints: points, CaseTotal: 100}).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestSubmission{SubmissionID: id, ProblemID: problem, ParticipationID: 40, Points: points}).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.SubmissionTestCase{SubmissionID: id, Case: 1, Status: result, Points: &points}).Error)
	}
	submit(90, 10, "D", "WA", 0)
	submit(90, 20, "D", "AC", 100)
	submit(90, 30, "D", "WA", 40)
	submit(90, 40, "CE", "CE", 0) // never counts

	score := func(format string) (float64, uint, map[string]any) {
		p := models.ContestParticipation{}
		require.NoError(t, db.DB.Preload("Contest").First(&p, 40).Error)
		require.NoError(t, GetFormat(format, &contest, nil).UpdateParticipation(&p))
		cell, _ := p.FormatData["90"].(map[string]any)
		require.Nil(t, p.FormatData["91"], "nothing sent")
		return p.Score, p.Cumtime, cell
	}
	formats := []string{"default", "icpc", "atcoder", "ecoo", "ioi", "ioi16"}
	before := map[string]string{}
	for _, f := range formats {
		s, c, cell := score(f)
		before[f] = fmt.Sprint(s, c, cell)
		if f != "ecoo" { // the last one counts there anyway
			require.Equal(t, 100.0, s, f)
		}
	}
	mode := models.ContestMode{ContestID: 1, DelayedResults: true, Counted: models.CountedBest}
	require.NoError(t, db.DB.Create(&mode).Error)
	for _, f := range formats {
		s, c, cell := score(f)
		require.Equal(t, before[f], fmt.Sprint(s, c, cell), "%s: best is the format's own rule", f)
	}
	require.NoError(t, db.DB.Model(&mode).Update("counted", models.CountedLast).Error)
	for _, f := range formats {
		s, _, cell := score(f)
		if f == "ecoo" { // 54 for the time left; 40 points are not a full score
			require.Equal(t, 94.0, s)
		} else {
			require.Equal(t, 40.0, s, f)
		}
		if penalty, ok := cell["penalty"]; ok {
			require.EqualValues(t, 0, penalty, "%s: the ones before do not count", f)
		}
	}
	_, cum, _ := score("icpc")
	require.EqualValues(t, 30*60, cum)

	// As in v1: "ioi" takes the best submission on the contest's scale, "ioi16"
	// adds up batches, each worth its worst case, over all submissions.
	require.NoError(t, db.DB.Model(&mode).Update("counted", models.CountedBest).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestParticipation{ID: 41, ContestID: 1, UserID: 2, RealStart: start}).Error)
	batches := func(minutes int, points float64, cases ...[2]float64) { // batch, points
		id++
		result := "WA"
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{ID: id, UserID: 2, ProblemID: 2, Status: "D", Result: &result,
			Date: start.Add(time.Duration(minutes) * time.Minute), CasePoints: points, CaseTotal: 100}).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestSubmission{SubmissionID: id, ProblemID: 91, ParticipationID: 41, Points: points}).Error)
		for i, c := range cases {
			batch := int(c[0])
			require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.SubmissionTestCase{SubmissionID: id, Case: i + 1, Status: result, Points: &c[1], Batch: &batch}).Error)
		}
	}
	other := func(format string) float64 {
		p := models.ContestParticipation{}
		require.NoError(t, db.DB.Preload("Contest").First(&p, 41).Error)
		require.NoError(t, GetFormat(format, &contest, nil).UpdateParticipation(&p))
		return p.Score
	}
	batches(10, 60, [2]float64{1, 60}, [2]float64{1, 60}, [2]float64{2, 40}, [2]float64{2, 0})
	require.Equal(t, 60.0, other("ioi16"), "a failed case fails its batch")
	require.Equal(t, 118.0, other("ecoo"), "58 for the time left, none for a first try that is not full")
	batches(20, 40, [2]float64{1, 0}, [2]float64{1, 60}, [2]float64{2, 40}, [2]float64{2, 40})
	require.Equal(t, 100.0, other("ioi16"))
	require.Equal(t, 60.0, other("ioi"))
	require.NoError(t, db.DB.Model(&models.ContestParticipation{}).Where("id = 41").Updates(map[string]any{"virtual": 1, "start": start.Add(24 * time.Hour)}).Error)
	require.Equal(t, 40+float64(24*60+280)/5, other("ecoo"), "a virtual run has its own window")
}
