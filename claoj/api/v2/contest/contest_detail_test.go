package contest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func setupContestDetailDB(t *testing.T) models.Contest {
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
		&models.ExamHeldSubmission{}, &models.ContestMode{}, &models.ContestParticipationState{},
		&models.AuthUser{}, &models.AuthGroup{}, &models.DjangoContentType{},
		&models.AuthPermission{}, &models.AuthUserGroup{}, &models.AuthGroupPermission{},
		&models.AuthUserPermission{}, &models.Profile{}, &models.Organization{}, &models.Language{},
		&models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.ContestTag{},
		&models.Contest{}, &models.JudgeRole{}, &models.ContestJudge{}, &models.ContestProblem{}, &models.ContestAnnouncement{},
		&models.ContestParticipation{},
	))
	db.DB = database

	now := time.Now()
	contest := models.Contest{
		Key: "c1", Name: "C1",
		Description: "<p>Full statement</p>",
		Summary:     "Short summary",
		StartTime:   now.Add(-time.Hour), EndTime: now.Add(time.Hour),
		IsVisible: true,
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&contest).Error)
	return contest
}

// The public contest page renders contest.description (falling back to a
// placeholder), so the detail payload must carry it.
func TestContestDetail_IncludesDescriptionAndSummary(t *testing.T) {
	setupContestDetailDB(t)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Handle(http.MethodGet, "/contest/:key", ContestDetail)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/c1", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var body map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "<p>Full statement</p>", body["description"])
	require.Equal(t, "Short summary", body["summary"])
}

// v1 renders the contest's announcements to participants and after the contest
// ends, newest first; the public detail payload must carry them in that case.
func TestContestDetail_IncludesAnnouncementsNewestFirst(t *testing.T) {
	contest := setupContestDetailDB(t)
	// Ended contests are open to everyone, participant or not.
	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", contest.ID).
		Updates(map[string]any{
			"start_time": time.Now().Add(-3 * time.Hour),
			"end_time":   time.Now().Add(-time.Hour),
		}).Error)

	base := time.Now().Add(-2 * time.Hour)
	for i, title := range []string{"Older", "Newer"} {
		a := models.ContestAnnouncement{
			ContestID:   contest.ID,
			Title:       title,
			Description: "<p>" + title + "</p>",
			Date:        base.Add(time.Duration(i) * time.Hour),
		}
		require.NoError(t, db.DB.Omit("Contest").Create(&a).Error)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Handle(http.MethodGet, "/contest/:key", ContestDetail)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/c1", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var body struct {
		Announcements []struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Date        string `json:"date"`
		} `json:"announcements"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Announcements, 2)
	require.Equal(t, "Newer", body.Announcements[0].Title)
	require.Equal(t, "Older", body.Announcements[1].Title)
	require.NotEmpty(t, body.Announcements[0].Description)
}

// During a running contest the announcements are for the people taking part
// (and the contest's staff), not for anonymous visitors.
func TestContestDetail_AnnouncementsGatedDuringContest(t *testing.T) {
	contest := setupContestDetailDB(t)
	a := models.ContestAnnouncement{
		ContestID:   contest.ID,
		Title:       "Hidden",
		Description: "<p>Hidden</p>",
		Date:        time.Now(),
	}
	require.NoError(t, db.DB.Omit("Contest").Create(&a).Error)

	user := models.AuthUser{Username: "alice", IsActive: true}
	require.NoError(t, db.DB.Create(&user).Error)
	profile := models.Profile{UserID: user.ID, Timezone: "UTC"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&profile).Error)
	part := models.ContestParticipation{ContestID: contest.ID, UserID: profile.ID, RealStart: time.Now()}
	require.NoError(t, db.DB.Omit("Contest", "User").Create(&part).Error)
	// v1 "in contest" is profile.current_contest, not just a participation row.
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", profile.ID).
		Update("current_contest_id", part.ID).Error)

	announcementsFor := func(userID *uint) []map[string]any {
		gin.SetMode(gin.TestMode)
		router := gin.New()
		handler := ContestDetail
		if userID != nil {
			handler = func(c *gin.Context) {
				c.Set("user_id", *userID)
				ContestDetail(c)
			}
		}
		router.Handle(http.MethodGet, "/contest/:key", handler)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/c1", nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body struct {
			Announcements []map[string]any `json:"announcements"`
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body.Announcements
	}

	require.Empty(t, announcementsFor(nil), "anonymous non-participant must not see them")
	require.Len(t, announcementsFor(&user.ID), 1, "a participant must see them")

	// Another signed-in user who neither joined nor staffs the contest: none.
	other := models.AuthUser{Username: "bob", IsActive: true}
	require.NoError(t, db.DB.Create(&other).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Profile{UserID: other.ID, Timezone: "UTC"}).Error)
	require.Empty(t, announcementsFor(&other.ID))
}

// v1 contest.html hides a running contest's problem list from anyone not in
// it (guests, signed-in non-participants); only the count is public.
func TestContestDetail_ProblemsGatedDuringContest(t *testing.T) {
	contest := setupContestDetailDB(t)
	prob := models.Problem{Code: "p1", Name: "Secret Problem"}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&prob).Error)
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestProblem{
		ContestID: contest.ID, ProblemID: prob.ID, Points: 100, Order: 1,
	}).Error)

	get := func() map[string]any {
		gin.SetMode(gin.TestMode)
		router := gin.New()
		router.Handle(http.MethodGet, "/contest/:key", ContestDetail)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/c1", nil))
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		var body map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body
	}

	body := get()
	require.Empty(t, body["problems"], "guest must not see a running contest's problems")
	require.NotContains(t, fmtJSON(t, body), "Secret Problem")
	require.EqualValues(t, 1, body["problem_count"])
	require.Equal(t, false, body["can_see_problems"])

	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", contest.ID).
		Updates(map[string]any{"start_time": time.Now().Add(-3 * time.Hour), "end_time": time.Now().Add(-time.Hour)}).Error)
	require.Len(t, get()["problems"], 1, "everyone sees them once the contest has ended")
}

func fmtJSON(t *testing.T, v any) string {
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

// A contest problem's AC rate counts this contest's submissions only, not the
// problem's global rate.
func TestContestDetail_AcRateFromContestSubmissions(t *testing.T) {
	contest := setupContestDetailDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Submission{}, &models.ContestSubmission{}))
	require.NoError(t, db.DB.Model(&models.Contest{}).Where("id = ?", contest.ID).
		Updates(map[string]any{"start_time": time.Now().Add(-3 * time.Hour), "end_time": time.Now().Add(-time.Hour)}).Error)

	// Offset ids so a contest-problem id never equals its problem id.
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Problem{Code: "pad", Name: "pad"}).Error)
	prob := models.Problem{Code: "p1", Name: "P1", AcRate: 90}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&prob).Error)
	cp := models.ContestProblem{ContestID: contest.ID, ProblemID: prob.ID, Points: 100}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&cp).Error)
	for i, res := range []string{"AC", "WA", "TLE", "WA"} {
		r := res
		sub := models.Submission{ProblemID: prob.ID, Result: &r}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&sub).Error)
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.ContestSubmission{
			SubmissionID: sub.ID, ProblemID: cp.ID, ParticipationID: uint(i + 1)}).Error)
	}

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Handle(http.MethodGet, "/contest/:key", ContestDetail)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/contest/c1", nil))
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body struct {
		Problems []struct {
			Code   string  `json:"code"`
			AcRate float64 `json:"ac_rate"`
		} `json:"problems"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Problems, 1)
	require.Equal(t, 25.0, body.Problems[0].AcRate)
}
