package bridge

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/scoring"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

const judgeName = "Vịt Toàn Năng" // prod name: non-ASCII on purpose

// setupEventDB: sqlite with judge "Vịt Toàn Năng"/"secret", a blocked judge,
// languages C and PY3, problem aplusb (100 pts, partial) and submission 7;
// Redis via miniredis.
func setupEventDB(t *testing.T) *models.Judge {
	t.Helper()
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	// Each pooled :memory: connection is a separate empty DB; background work
	// on a second connection saw "no such table". Keep one connection.
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.ExamAttempt{}, &models.ExamAttemptProblem{}, &models.ExamHeldSubmission{}, &models.ContestMode{}, &models.ContestParticipationState{},
		&models.Judge{}, &models.Problem{}, &models.Profile{},
		&models.Submission{}, &models.SubmissionTestCase{},
		&models.Language{}, &models.RuntimeVersion{}, &models.UserStreak{}, &models.StreakFreezeGrant{},
		&models.ContestSubmission{},
	))
	db.DB = database

	mr := miniredis.RunT(t)
	cache.Client = redis.NewClient(&redis.Options{Addr: mr.Addr()})

	judge := models.Judge{Name: judgeName, AuthKey: "secret", Created: time.Now()}
	require.NoError(t, db.DB.Create(&judge).Error)
	require.NoError(t, db.DB.Create(&models.Judge{Name: "blocked", AuthKey: "secret", Created: time.Now(), IsBlocked: true}).Error)
	require.NoError(t, db.DB.Create(&models.Problem{ID: 1, Code: "aplusb", Name: "A+B", GroupID: 1, TimeLimit: 1, MemoryLimit: 65536, Points: 100, Partial: true}).Error)
	require.NoError(t, db.DB.Create(&models.Profile{ID: 1, UserID: 1, Timezone: "UTC", LanguageID: 1}).Error)
	require.NoError(t, db.DB.Create(&models.Submission{ID: 7, UserID: 1, ProblemID: 1, LanguageID: 1, Date: time.Now(), Status: "QU"}).Error)
	require.NoError(t, db.DB.Create(&models.Language{Key: "C", Name: "C", CommonName: "C", Ace: "c", Pygments: "c", Extension: "c"}).Error)
	require.NoError(t, db.DB.Create(&models.Language{Key: "PY3", Name: "Python 3", CommonName: "Python", Ace: "python", Pygments: "python", Extension: "py"}).Error)
	return &judge
}

func newEventRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/internal/judge/event", EventHandler)
	return r
}

func post(t *testing.T, r *gin.Engine, user, pass string, pkt Packet) int {
	t.Helper()
	body, err := json.Marshal(pkt)
	require.NoError(t, err)
	req := httptest.NewRequest(http.MethodPost, "/internal/judge/event", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if user != "" {
		req.SetBasicAuth(user, pass)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func loadSub(t *testing.T) models.Submission {
	t.Helper()
	var s models.Submission
	require.NoError(t, db.DB.First(&s, 7).Error)
	return s
}

func TestEvent_Auth(t *testing.T) {
	setupEventDB(t)
	r := newEventRouter()
	ack := Packet{"name": "submission-acknowledged", "submission-id": 7}

	assert.Equal(t, http.StatusUnauthorized, post(t, r, "", "", ack))
	assert.Equal(t, http.StatusUnauthorized, post(t, r, judgeName, "wrong", ack))
	assert.Equal(t, http.StatusUnauthorized, post(t, r, "blocked", "secret", ack))
	assert.Equal(t, http.StatusUnauthorized, post(t, r, "nobody", "secret", ack))
	assert.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", ack))
	assert.Equal(t, "P", loadSub(t).Status)
}

// Disabling a judge must revoke its write authority, not just hide it
// (audit finding bridge/http.go:is-disabled-not-enforced-at-ingest).
func TestEvent_DisabledJudgeRejected(t *testing.T) {
	setupEventDB(t)
	require.NoError(t, db.DB.Create(&models.Judge{Name: "disabled", AuthKey: "secret", Created: time.Now(), IsDisabled: true}).Error)
	r := newEventRouter()
	assert.Equal(t, http.StatusUnauthorized, post(t, r, "disabled", "secret", Packet{"name": "submission-acknowledged", "submission-id": 7}))
	assert.Equal(t, http.StatusUnauthorized, post(t, r, "disabled", "secret", Packet{"name": "judge-status"}))
	assert.Equal(t, "QU", loadSub(t).Status)
}

func TestEvent_MissingSubmissionIDIsBadRequest(t *testing.T) {
	setupEventDB(t)
	r := newEventRouter()
	assert.Equal(t, http.StatusBadRequest, post(t, r, judgeName, "secret", Packet{"name": "grading-begin"}))
}

func TestEvent_FullGradingFlowIsReplaySafe(t *testing.T) {
	judge := setupEventDB(t)
	r := newEventRouter()
	send := func(p Packet) { require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", p)) }

	send(Packet{"name": "grading-begin", "submission-id": 7, "pretested": false})
	s := loadSub(t)
	assert.Equal(t, "G", s.Status)
	require.NotNil(t, s.JudgedOnID)
	assert.Equal(t, judge.ID, *s.JudgedOnID)

	cases := Packet{"name": "test-case-status", "submission-id": 7, "cases": []interface{}{
		map[string]interface{}{"position": 1, "status": 0, "time": 0.1, "memory": 1024, "points": 10, "total-points": 10, "feedback": "", "output": ""},
		map[string]interface{}{"position": 2, "status": 1, "time": 0.2, "memory": 2048, "points": 0, "total-points": 10, "feedback": "wrong", "output": ""},
	}}
	send(cases)
	send(cases) // replayed after a lost response: must not duplicate rows

	var n int64
	require.NoError(t, db.DB.Model(&models.SubmissionTestCase{}).Where("submission_id = ?", 7).Count(&n).Error)
	assert.Equal(t, int64(2), n)

	send(Packet{"name": "grading-end", "submission-id": 7})
	s = loadSub(t)
	assert.Equal(t, "D", s.Status)
	require.NotNil(t, s.Result)
	assert.Equal(t, "WA", *s.Result)
	require.NotNil(t, s.Points)
	assert.InDelta(t, 50.0, *s.Points, 1e-9) // 10/20 of 100, partial
	assert.InDelta(t, 0.3, *s.Time, 1e-9)
}

// acceptedCases is one fully accepted 10/10 test case, so a grading-end on it
// stores full points and counts as a solved problem.
func acceptedCases() Packet {
	return Packet{"name": "test-case-status", "submission-id": 7, "cases": []interface{}{
		map[string]interface{}{"position": 1, "status": 0, "time": 0.1, "memory": 1024, "points": 10, "total-points": 10},
	}}
}

// v1 refreshes the submitter's points on every grading end; the stored columns
// and the user's organization must follow the new submission.
func TestEvent_GradingEndRecalculatesProfileAndOrgPoints(t *testing.T) {
	setupEventDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Organization{}))
	org := models.Organization{Name: "org", Slug: "org", ShortName: "org", CreationDate: time.Now()}
	require.NoError(t, db.DB.Create(&org).Error)
	require.NoError(t, db.DB.Exec(
		"INSERT INTO judge_profile_organizations (profile_id, organization_id) VALUES (?, ?)", 1, org.ID,
	).Error)
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = 1").Update("is_public", true).Error)

	r := newEventRouter()
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "grading-begin", "submission-id": 7}))
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", acceptedCases()))
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "grading-end", "submission-id": 7}))

	wantPP := 100 + scoring.PpBonusFunction(1)
	var p models.Profile
	require.NoError(t, db.DB.First(&p, 1).Error)
	require.InDelta(t, 100.0, p.Points, 1e-9)
	require.Equal(t, 1, p.ProblemCount)
	require.InDelta(t, wantPP, p.PerformancePoints, 1e-9)

	var o models.Organization
	require.NoError(t, db.DB.First(&o, org.ID).Error)
	require.InDelta(t, wantPP, o.PerformancePoints, 1e-9, "the member's new PP feeds the organization")
}

// v1 recalculates on every grading end, even when the submission cannot
// contribute today: hiding a problem (or archiving the submission) after it was
// graded must drop the stored points when it is rejudged.
func TestEvent_GradingEndRecalculatesHiddenSubmissions(t *testing.T) {
	cases := map[string]func(t *testing.T){
		"non-public problem": func(t *testing.T) {},
		"organization-private problem": func(t *testing.T) {
			require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = 1").
				Updates(map[string]interface{}{"is_public": true, "is_organization_private": true}).Error)
		},
		"archived submission": func(t *testing.T) {
			require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = 1").Update("is_public", true).Error)
			require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").Update("is_archived", true).Error)
		},
	}
	for name, prepare := range cases {
		t.Run(name, func(t *testing.T) {
			setupEventDB(t)
			prepare(t)
			require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = 1").Updates(map[string]interface{}{
				"points": 999.0, "performance_points": 888.0, "problem_count": 7,
			}).Error)

			r := newEventRouter()
			require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "grading-begin", "submission-id": 7}))
			require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", acceptedCases()))
			require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "grading-end", "submission-id": 7}))

			var p models.Profile
			require.NoError(t, db.DB.First(&p, 1).Error)
			require.InDelta(t, 0.0, p.Points, 1e-9, "the stale points must be recalculated away")
			require.InDelta(t, 0.0, p.PerformancePoints, 1e-9)
			require.Equal(t, 0, p.ProblemCount)
		})
	}
}

// An AC on a public problem refreshes the submitter's streak row; the same
// graded submission on a hidden problem does not.
func TestEvent_GradingEndRefreshesStreak(t *testing.T) {
	setupEventDB(t)
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = 1").Update("is_public", true).Error)

	r := newEventRouter()
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "grading-begin", "submission-id": 7}))
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", acceptedCases()))
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "grading-end", "submission-id": 7}))

	var row models.UserStreak
	require.NoError(t, db.DB.Where("user_id = ?", 1).First(&row).Error)
	require.Equal(t, 1, row.Current)
}

func TestEvent_CompileMessageKeepsGrading(t *testing.T) {
	setupEventDB(t)
	r := newEventRouter()
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "grading-begin", "submission-id": 7}))
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "compile-message", "submission-id": 7, "log": "warning: unused"}))
	s := loadSub(t)
	assert.Equal(t, "G", s.Status)
	require.NotNil(t, s.Error)
	assert.Equal(t, "warning: unused", *s.Error)
}

func TestEvent_CompileErrorAndInternalError(t *testing.T) {
	setupEventDB(t)
	r := newEventRouter()
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "compile-error", "submission-id": 7, "log": "boom"}))
	s := loadSub(t)
	assert.Equal(t, "CE", s.Status)
	assert.Equal(t, "CE", *s.Result)

	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "internal-error", "submission-id": 7, "message": "judge crashed"}))
	s = loadSub(t)
	assert.Equal(t, "IE", s.Status)
	assert.Equal(t, "IE", *s.Result)
}

func TestEvent_SubmissionTerminatedIsAborted(t *testing.T) {
	setupEventDB(t)
	r := newEventRouter()
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "submission-terminated", "submission-id": 7}))
	s := loadSub(t)
	assert.Equal(t, "AB", s.Status)
	assert.Equal(t, "AB", *s.Result)
}

func TestEvent_LongFeedbackIsTruncated(t *testing.T) {
	setupEventDB(t)
	r := newEventRouter()
	long := strings.Repeat("ố", 80) // multibyte: truncate by runes, not bytes
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "test-case-status", "submission-id": 7, "cases": []interface{}{
		map[string]interface{}{"position": 1, "status": 1, "feedback": long},
	}}))
	var tc models.SubmissionTestCase
	require.NoError(t, db.DB.Where("submission_id = ?", 7).First(&tc).Error)
	assert.Equal(t, 50, len([]rune(tc.Feedback)))
}

func TestEvent_UnknownPacketIsIgnored(t *testing.T) {
	setupEventDB(t)
	r := newEventRouter()
	assert.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "something-new", "submission-id": 7}))
	assert.Equal(t, "QU", loadSub(t).Status)
}

// batchCase is one test of a subtask worth total points.
func batchCase(pos, status int, points, total float64) map[string]interface{} {
	return map[string]interface{}{"position": pos, "status": status, "time": 0.1, "memory": 1024, "points": points, "total-points": total}
}

// v1 on_grading_end: a subtask counts once, with its worst test's points. Each
// test arrives carrying the whole subtask's total.
func TestEvent_SubtasksCountOnceWithTheirWorstTest(t *testing.T) {
	setupEventDB(t)
	r := newEventRouter()
	send := func(p Packet) { require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", p)) }
	cases := func(cs ...interface{}) { send(Packet{"name": "test-case-status", "submission-id": 7, "cases": cs}) }
	mark := func(name string) { send(Packet{"name": name, "submission-id": 7}) }

	grade := func() {
		mark("grading-begin")
		cases(batchCase(1, 0, 10, 10)) // a plain test before the subtasks
		mark("batch-begin")
		mark("batch-begin") // resent after a lost response: still the same subtask
		cases(batchCase(2, 0, 30, 30))
		cases(batchCase(3, 0, 30, 30))
		mark("batch-end")
		mark("batch-begin")
		cases(batchCase(4, 0, 40, 40), batchCase(5, 1, 0, 40))
		mark("batch-end")
		cases(batchCase(6, 0, 20, 20)) // a plain test after them
		mark("grading-end")
	}
	for _, run := range []string{"first grading", "rejudge"} {
		grade()
		s := loadSub(t)
		require.InDelta(t, 60.0, s.CasePoints, 1e-9, run) // 10 + 30 + 0 + 20
		require.InDelta(t, 100.0, s.CaseTotal, 1e-9, run) // 10 + 30 + 40 + 20
		require.InDelta(t, 60.0, *s.Points, 1e-9, run)
		require.Equal(t, "WA", *s.Result, run)
		require.True(t, s.Batch, run)

		var rows []models.SubmissionTestCase
		require.NoError(t, db.DB.Where("submission_id = 7").Order("`case`").Find(&rows).Error)
		got := make([]int, len(rows))
		for i, c := range rows {
			if c.Batch != nil {
				got[i] = *c.Batch
			}
		}
		require.Equal(t, []int{0, 1, 1, 2, 2, 0}, got, run)
	}
}

// Without the subtask number the test would be scored on its own: fail the
// packet so the agent sends it again.
func TestEvent_SubtaskStateUnavailableIsRetried(t *testing.T) {
	setupEventDB(t)
	r := newEventRouter()
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "grading-begin", "submission-id": 7}))
	broken := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1", MaxRetries: -1})
	old := cache.Client
	cache.Client = broken
	defer func() { cache.Client = old }()
	require.GreaterOrEqual(t, post(t, r, judgeName, "secret", Packet{"name": "batch-begin", "submission-id": 7}), 500)
	require.GreaterOrEqual(t, post(t, r, judgeName, "secret", Packet{"name": "test-case-status", "submission-id": 7, "cases": []interface{}{batchCase(1, 0, 1, 1)}}), 500)
}

func TestEvent_JudgeStatusRecordsPingLoadAndIP(t *testing.T) {
	judge := setupEventDB(t)
	r := newEventRouter()
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "judge-status", "ping": 42.5, "load": 0.03}))

	var j models.Judge
	require.NoError(t, db.DB.First(&j, judge.ID).Error)
	require.NotNil(t, j.Ping)
	assert.InDelta(t, 0.0425, *j.Ping, 1e-9, "agent ms stored as seconds, v1's unit")
	require.NotNil(t, j.Load)
	assert.InDelta(t, 0.03, *j.Load, 1e-9)
	require.NotNil(t, j.LastIP)
	assert.Equal(t, "192.0.2.1", *j.LastIP, "the status beat carries last_ip in its single update")
}

func TestEvent_JudgeStatusWithoutPingOrLoadStillRecordsIP(t *testing.T) {
	judge := setupEventDB(t)
	r := newEventRouter()
	assert.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "judge-status"}))

	var j models.Judge
	require.NoError(t, db.DB.First(&j, judge.ID).Error)
	assert.Nil(t, j.Ping, "absent ping stays untouched")
	require.NotNil(t, j.LastIP)
	assert.Equal(t, "192.0.2.1", *j.LastIP)
}

// An empty client address must never blank the stored one.
func TestJudgeStatus_EmptyClientIPKeepsLastIP(t *testing.T) {
	judge := setupEventDB(t)
	require.NoError(t, db.DB.Model(&models.Judge{}).Where("id = ?", judge.ID).Update("last_ip", "203.0.113.9").Error)

	require.NoError(t, HandleEvent(judge, Packet{"name": "judge-status", "ping": 3.0}, ""))

	var j models.Judge
	require.NoError(t, db.DB.First(&j, judge.ID).Error)
	require.NotNil(t, j.LastIP)
	assert.Equal(t, "203.0.113.9", *j.LastIP)
	require.NotNil(t, j.Ping)
}

func TestEvent_HandshakeRecordsLastIP(t *testing.T) {
	judge := setupEventDB(t)
	r := newEventRouter()

	var before models.Judge
	require.NoError(t, db.DB.First(&before, judge.ID).Error)
	require.Nil(t, before.LastIP)

	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret",
		Packet{"name": "judge-runtimes", "executors": map[string]interface{}{}}))

	var j models.Judge
	require.NoError(t, db.DB.First(&j, judge.ID).Error)
	require.NotNil(t, j.LastIP)
	assert.Equal(t, "192.0.2.1", *j.LastIP, "httptest requests come from 192.0.2.1")
}

func TestEvent_GradingPacketsDoNotWriteLastIP(t *testing.T) {
	judge := setupEventDB(t)
	r := newEventRouter()
	require.Equal(t, http.StatusNoContent, post(t, r, judgeName, "secret", Packet{"name": "grading-begin", "submission-id": 7}))

	var j models.Judge
	require.NoError(t, db.DB.First(&j, judge.ID).Error)
	assert.Nil(t, j.LastIP, "only handshake/status record the address")
}

// An agent quits on 401, so a database restart must not look like a bad key.
func TestEvent_DatabaseDownIsNotUnauthorized(t *testing.T) {
	setupEventDB(t)
	sqlDB, err := db.DB.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())
	assert.Equal(t, http.StatusServiceUnavailable, post(t, newEventRouter(), judgeName, "secret", Packet{"name": "judge-status"}))
}

// Dropping the contest part of a grading-end would lose the contest points.
func TestEvent_GradingEndFailsWhenContestRowsCannotBeRead(t *testing.T) {
	setupEventDB(t)
	require.NoError(t, db.DB.Migrator().DropTable(&models.ContestSubmission{}))
	assert.Equal(t, http.StatusInternalServerError, post(t, newEventRouter(), judgeName, "secret", Packet{"name": "grading-end", "submission-id": 7}))
}
