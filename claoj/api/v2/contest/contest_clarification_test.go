package contest

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/email"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type clarFixture struct {
	root, plain  models.AuthUser
	contest      models.Contest
	otherContest models.Contest
	clar         models.ContestClarification
}

func setupClarificationDB(t *testing.T) clarFixture {
	t.Helper()
	old := db.DB
	t.Cleanup(func() { db.DB = old })
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, database.AutoMigrate(
		&models.AuthUser{}, &models.AuthGroup{}, &models.DjangoContentType{},
		&models.AuthPermission{}, &models.AuthUserGroup{}, &models.AuthGroupPermission{},
		&models.AuthUserPermission{}, &models.Profile{}, &models.Organization{}, &models.Language{},
		&models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.ContestTag{},
		&models.Contest{}, &models.JudgeRole{}, &models.ContestJudge{}, &models.ContestClarification{},
		&models.ContestParticipation{}, &models.Notification{},
	))
	db.DB = database

	var f clarFixture
	f.root = models.AuthUser{Username: "root", IsActive: true, IsStaff: true, IsSuperuser: true}
	require.NoError(t, db.DB.Create(&f.root).Error)
	f.plain = models.AuthUser{Username: "bob", IsActive: true}
	require.NoError(t, db.DB.Create(&f.plain).Error)
	for _, u := range []models.AuthUser{f.root, f.plain} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Profile{UserID: u.ID, Timezone: "UTC"}).Error)
	}

	now := time.Now()
	f.contest = models.Contest{Key: "c1", Name: "C1", StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&f.contest).Error)
	f.otherContest = models.Contest{Key: "c2", Name: "C2", StartTime: now.Add(-time.Hour), EndTime: now.Add(time.Hour)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&f.otherContest).Error)

	f.clar = models.ContestClarification{ContestID: f.contest.ID, Question: "Is n positive?", CreateTime: now, AuthorID: 2}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&f.clar).Error)
	return f
}

func clarRequest(userID uint, method, route, target, body string, handler gin.HandlerFunc) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Handle(method, route, func(c *gin.Context) {
		c.Set("user_id", userID)
		handler(c)
	})
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, target, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

// Regression: the handler used to discard the parsed id and always look up
// clarification 0, so every answer returned 404.
func TestContestClarificationAnswer_FindsTheClarification(t *testing.T) {
	f := setupClarificationDB(t)
	id := strconv.Itoa(int(f.clar.ID))

	w := clarRequest(f.root.ID, http.MethodPost, "/contest/:key/clarification/:id/answer",
		"/contest/c1/clarification/"+id+"/answer", `{"answer":"Yes","is_public":true}`, ContestClarificationAnswer)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var got models.ContestClarification
	require.NoError(t, db.DB.First(&got, f.clar.ID).Error)
	require.True(t, got.IsAnswered)
	require.NotNil(t, got.Answer)
	require.Equal(t, "Yes", *got.Answer)
}

func TestContestClarificationDelete(t *testing.T) {
	const route = "/contest/:key/clarification/:id"

	t.Run("editor deletes", func(t *testing.T) {
		f := setupClarificationDB(t)
		id := strconv.Itoa(int(f.clar.ID))
		w := clarRequest(f.root.ID, http.MethodDelete, route, "/contest/c1/clarification/"+id, "", ContestClarificationDelete)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())

		var n int64
		require.NoError(t, db.DB.Model(&models.ContestClarification{}).Count(&n).Error)
		require.Equal(t, int64(0), n)
	})

	t.Run("non-editor is forbidden", func(t *testing.T) {
		f := setupClarificationDB(t)
		id := strconv.Itoa(int(f.clar.ID))
		w := clarRequest(f.plain.ID, http.MethodDelete, route, "/contest/c1/clarification/"+id, "", ContestClarificationDelete)
		require.Equal(t, http.StatusForbidden, w.Code, w.Body.String())

		var n int64
		require.NoError(t, db.DB.Model(&models.ContestClarification{}).Count(&n).Error)
		require.Equal(t, int64(1), n)
	})

	t.Run("clarification of another contest is not found", func(t *testing.T) {
		f := setupClarificationDB(t)
		id := strconv.Itoa(int(f.clar.ID))
		w := clarRequest(f.root.ID, http.MethodDelete, route, "/contest/c2/clarification/"+id, "", ContestClarificationDelete)
		require.Equal(t, http.StatusNotFound, w.Code, w.Body.String())

		var n int64
		require.NoError(t, db.DB.Model(&models.ContestClarification{}).Count(&n).Error)
		require.Equal(t, int64(1), n)
	})

	t.Run("bad ids", func(t *testing.T) {
		f := setupClarificationDB(t)
		require.Equal(t, http.StatusBadRequest,
			clarRequest(f.root.ID, http.MethodDelete, route, "/contest/c1/clarification/abc", "", ContestClarificationDelete).Code)
		require.Equal(t, http.StatusNotFound,
			clarRequest(f.root.ID, http.MethodDelete, route, "/contest/c1/clarification/999", "", ContestClarificationDelete).Code)
		require.Equal(t, http.StatusNotFound,
			clarRequest(f.root.ID, http.MethodDelete, route, "/contest/nope/clarification/1", "", ContestClarificationDelete).Code)
	})
}

// Questions reach the organizers and answers the contestants: a private one
// only the asker, a public one everyone who takes part.
func TestContestClarifications_AskAndAnswer(t *testing.T) {
	f := setupClarificationDB(t)
	exec := func(sql string, args ...any) { t.Helper(); require.NoError(t, db.DB.Exec(sql, args...).Error) }
	exec("UPDATE judge_contest SET is_visible = 1, use_clarifications = 1")
	// Profile 1 (root) wrote the contest; bob and carol take part.
	carol := models.AuthUser{Username: "carol", IsActive: true}
	require.NoError(t, db.DB.Create(&carol).Error)
	carolP := models.Profile{UserID: carol.ID, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&carolP).Error)
	exec("INSERT INTO judge_contest_authors (contest_id, profile_id) VALUES (?, 1)", f.contest.ID)
	for _, profile := range []uint{2, carolP.ID} {
		part := models.ContestParticipation{ContestID: f.contest.ID, UserID: profile, RealStart: time.Now().Add(-time.Minute)}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&part).Error)
		exec("UPDATE judge_profile SET current_contest_id = ? WHERE id = ?", part.ID, profile)
	}
	ask := func(user uint, contest, question string) int {
		return clarRequest(user, http.MethodPost, "/contest/:key/clarifications", "/contest/"+contest+"/clarifications",
			`{"question":"`+question+`"}`, ContestClarificationCreate).Code
	}
	answer := func(id uint, public bool) {
		t.Helper()
		n := strconv.Itoa(int(id))
		w := clarRequest(f.root.ID, http.MethodPost, "/contest/:key/clarification/:id/answer", "/contest/c1/clarification/"+n+"/answer",
			`{"answer":"Yes","is_public":`+strconv.FormatBool(public)+`}`, ContestClarificationAnswer)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	}
	bell := func(user uint, title string) (n int64) {
		require.NoError(t, db.DB.Model(&models.Notification{}).Where("user_id = ? AND title = ?", user, title).Count(&n).Error)
		return n
	}

	mails := make(chan [5]string, 20)
	sendQuestionMail = func(to, contest, username, question, link string) error {
		mails <- [5]string{to, contest, username, question, link}
		return nil
	}
	oldNotify, oldURL := config.C.Notify, config.C.App.SiteFullURL
	config.C.Notify.ContestQuestionEmail, config.C.App.SiteFullURL = "box@example.com", "https://oj.example/"
	t.Cleanup(func() {
		sendQuestionMail, config.C.Notify, config.C.App.SiteFullURL = email.SendContestQuestion, oldNotify, oldURL
	})

	require.Equal(t, http.StatusForbidden, ask(f.plain.ID, "c2", "Not in it"))
	require.Equal(t, http.StatusForbidden, ask(f.root.ID, "c1", "Not in it"))
	require.Equal(t, http.StatusBadRequest, ask(f.plain.ID, "c1", "   "))
	require.Equal(t, http.StatusBadRequest, ask(f.plain.ID, "c1", strings.Repeat("đ", 2001)))
	require.Zero(t, bell(f.root.ID, "@contestQuestion"))
	require.Equal(t, http.StatusCreated, ask(f.plain.ID, "c1", strings.Repeat("đ", 2000)))
	require.Len(t, (<-mails)[3], 4000)
	require.Equal(t, http.StatusCreated, ask(f.plain.ID, "c1", "Another"))
	require.Equal(t, [5]string{"box@example.com", "C1", "bob", "Another", "https://oj.example/admin/contests/c1/clarifications"}, <-mails)
	config.C.Notify.ContestQuestionEmail = "off"
	require.EqualValues(t, 1, bell(f.root.ID, "@contestQuestion"), "once while it is unread")
	exec("UPDATE notification SET `read` = 1")
	require.Equal(t, http.StatusCreated, ask(f.plain.ID, "c1", "Later"))
	require.EqualValues(t, 2, bell(f.root.ID, "@contestQuestion"))

	answer(f.clar.ID, false)
	require.EqualValues(t, 1, bell(f.plain.ID, "@contestAnswer"))
	require.Zero(t, bell(carol.ID, "@contestAnswer"), "a private answer")
	list := func(user uint) string {
		return clarRequest(user, http.MethodGet, "/contest/:key/clarifications", "/contest/c1/clarifications", "", ContestClarificationList).Body.String()
	}
	require.Contains(t, list(f.plain.ID), "Is n positive?")
	require.NotContains(t, list(carol.ID), "Is n positive?")

	answer(f.clar.ID, true)
	require.EqualValues(t, 2, bell(f.plain.ID, "@contestAnswer"))
	require.EqualValues(t, 1, bell(carol.ID, "@contestAnswer"), "a public answer")
	require.Contains(t, list(carol.ID), "Is n positive?")
	require.NotContains(t, list(carol.ID), "bob", "who asked stays unknown")

	for i := 0; i < 7; i++ { // with the three that wait already
		require.Equal(t, http.StatusCreated, ask(f.plain.ID, "c1", "More"))
	}
	require.Equal(t, http.StatusTooManyRequests, ask(f.plain.ID, "c1", "Too many"))
	require.Equal(t, http.StatusCreated, ask(carol.ID, "c1", "Someone else"))
	require.Empty(t, mails, "turned off")

	exec("UPDATE judge_contest SET use_clarifications = 0")
	require.Equal(t, http.StatusForbidden, ask(f.plain.ID, "c1", "Off"))
	// A virtual run after the end.
	exec("UPDATE judge_contest SET use_clarifications = 1, end_time = ?", time.Now().Add(-time.Second))
	exec("UPDATE judge_contestparticipation SET virtual = 1")
	require.Equal(t, http.StatusForbidden, ask(f.plain.ID, "c1", "Virtual"))
	answer(f.clar.ID, true)
	require.EqualValues(t, 3, bell(f.plain.ID, "@contestAnswer"))
	require.EqualValues(t, 1, bell(carol.ID, "@contestAnswer"), "after the end only the asker")
}
