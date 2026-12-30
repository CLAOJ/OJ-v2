package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/jobs"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/scoring"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

// ============================================================
// Public profile: solved rows, analytics heatmap, blogs by author,
// and the PP header/breakdown agreement (Phase 5 ruling 4).
// Reuses setupAdminUserCreateDB / seedAccount / doRequest.
// ============================================================

type profileFixture struct {
	user    models.AuthUser
	profile models.Profile

	visibleA, visibleB models.Problem
	orgPrivate         models.Problem
	archivedProblem    models.Problem
}

func setupProfileDB(t *testing.T) profileFixture {
	t.Helper()
	setupAdminUserCreateDB(t)
	require.NoError(t, db.DB.AutoMigrate(
		&models.ContestMode{}, &models.ContestRegistration{}, &models.ProblemGroup{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.Submission{},
		&models.Contest{}, &models.JudgeRole{}, &models.ContestJudge{}, &models.ContestParticipation{}, &models.BlogPost{},
		&models.Comment{}, &models.Ticket{}, &models.Solution{}, &models.Suggestion{}, &models.Exam{}, &models.MiscConfig{},
	))

	user, profile := seedAccount(t, "solver", false, false)
	group := models.ProblemGroup{Name: "g", FullName: "Group"}
	require.NoError(t, db.DB.Create(&group).Error)

	date := time.Now().Add(-48 * time.Hour)
	newProblem := func(code string, public, orgPrivate bool) models.Problem {
		date = date.Add(time.Minute)
		p := models.Problem{
			Code: code, Name: code + " name", GroupID: group.ID, TimeLimit: 1, MemoryLimit: 256,
			Points: 100, IsPublic: public, IsOrganizationPrivate: orgPrivate, Date: &date,
		}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		return p
	}
	return profileFixture{
		user: user, profile: profile,
		visibleA:        newProblem("visa", true, false),
		visibleB:        newProblem("visb", true, false),
		orgPrivate:      newProblem("orgpriv", true, true),
		archivedProblem: newProblem("arch", true, false),
	}
}

func addSubmission(t *testing.T, p models.Problem, profile models.Profile, points float64, result string, archived bool, when time.Time) models.Submission {
	t.Helper()
	s := models.Submission{
		UserID: profile.ID, ProblemID: p.ID, LanguageID: 1, Date: when,
		Status: "D", Result: &result, Points: &points,
		CasePoints: 100, CaseTotal: 100, IsArchived: archived,
	}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&s).Error)
	return s
}

func profileGet(t *testing.T, userID uint, path, route string, handler gin.HandlerFunc) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	router := gin.New()
	if userID == 0 {
		router.GET(route, handler)
	} else {
		router = authedRouter(userID, http.MethodGet, route, handler)
	}
	w := doRequest(router, http.MethodGet, path, "")
	body := map[string]any{}
	if w.Code == http.StatusOK {
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	}
	return w, body
}

// The stored header columns and the breakdown endpoint run one calculation
// (scoring.CalculatePP): org-private problems and archived submissions are
// excluded from both, so the two numbers agree exactly.
func TestProfilePP_HeaderAgreesWithBreakdown(t *testing.T) {
	fx := setupProfileDB(t)
	now := time.Now()
	addSubmission(t, fx.visibleA, fx.profile, 100, "AC", false, now.Add(-3*time.Hour))
	addSubmission(t, fx.visibleB, fx.profile, 50, "AC", false, now.Add(-2*time.Hour))
	addSubmission(t, fx.orgPrivate, fx.profile, 200, "AC", false, now.Add(-time.Hour))
	addSubmission(t, fx.archivedProblem, fx.profile, 300, "AC", true, now)

	// The existing recalc path fills the stored columns.
	require.NoError(t, scoring.CalculateProfilePoints(db.DB, fx.profile.ID))

	w, detail := profileGet(t, 0, "/user/solver", "/user/:user", UserDetail)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	headerPP := detail["performance_points"].(float64)

	w, breakdown := profileGet(t, 0, "/user/solver/pp-breakdown", "/user/:user/pp-breakdown", UserPPBreakdown)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	expected := 100 + 0.95*50 + scoring.PpBonusFunction(2)
	require.InDelta(t, expected, headerPP, 1e-9, "header excludes org-private and archived solves")
	require.InDelta(t, headerPP, breakdown["total"].(float64), 1e-9, "breakdown must equal the header")
	require.InDelta(t, headerPP, breakdown["performance_points"].(float64), 1e-9)
	require.InDelta(t, 150.0, detail["points"].(float64), 1e-9)
	require.InDelta(t, float64(2), detail["problem_count"].(float64), 1e-9)

	problems := breakdown["problems"].([]any)
	require.Len(t, problems, 2)
	codes := []string{problems[0].(map[string]any)["code"].(string), problems[1].(map[string]any)["code"].(string)}
	require.Equal(t, []string{"visa", "visb"}, codes)
}

func TestProfileSolved_ReturnsNameDateLanguageAndTests(t *testing.T) {
	fx := setupProfileDB(t)
	now := time.Now()
	addSubmission(t, fx.visibleA, fx.profile, 60, "AC", false, now.Add(-5*time.Hour))
	addSubmission(t, fx.visibleA, fx.profile, 100, "AC", false, now.Add(-4*time.Hour)) // best
	addSubmission(t, fx.visibleB, fx.profile, 50, "AC", false, now.Add(-3*time.Hour))
	addSubmission(t, fx.orgPrivate, fx.profile, 200, "AC", false, now.Add(-2*time.Hour))
	addSubmission(t, fx.archivedProblem, fx.profile, 300, "AC", true, now)

	w, body := profileGet(t, 0, "/user/solver/solved", "/user/:user/solved", UserSolvedProblems)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	rows := body["data"].([]any)
	require.Len(t, rows, 2, "org-private and archived solves are hidden")
	row := rows[0].(map[string]any)
	require.Equal(t, "visb", row["code"])
	require.Equal(t, "visb name", row["name"])
	require.Contains(t, row, "date")
	require.NotEmpty(t, row["language"])
	require.InDelta(t, 100.0, row["case_points"].(float64), 1e-9)
	require.InDelta(t, 100.0, row["case_total"].(float64), 1e-9)
	require.InDelta(t, 50.0, row["points"].(float64), 1e-9)

	// The best accepted submission is the one reported for a problem.
	require.InDelta(t, 100.0, rows[1].(map[string]any)["points"].(float64), 1e-9)
}

// The rating table links each row to its contest, so contest_key must be
// populated (it used to arrive empty because the scan field did not match the
// SQL alias, sending the profile link to /contest/).
func TestProfileRating_ReturnsContestKey(t *testing.T) {
	fx := setupProfileDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Rating{}))

	contest := models.Contest{Key: "rc1", Name: "Rating Contest", IsVisible: true}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&contest).Error)
	require.NoError(t, db.DB.Create(&models.Rating{
		UserID: fx.profile.ID, ContestID: contest.ID, ParticipationID: 1,
		Rank: 1, RatingVal: 1600, LastRated: time.Now(),
	}).Error)

	w, body := profileGet(t, 0, "/user/solver/rating", "/user/:user/rating", UserRatingHistory)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	rows := body["data"].([]any)
	require.Len(t, rows, 1)
	row := rows[0].(map[string]any)
	require.Equal(t, "rc1", row["contest_key"])
	require.Equal(t, "Rating Contest", row["contest"])
}

// The history interleaves contest ratings and inactivity-decay rows: rating
// rows carry the real contest rank, decay rows carry the points removed and the
// displayed rating after the hit.
func TestUserRatingHistory_IncludesRankAndDecay(t *testing.T) {
	fx := setupProfileDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Rating{}, &models.RatingDecay{}, &models.MiscConfig{}))
	require.NoError(t, db.DB.Create(&models.MiscConfig{Key: jobs.DecayEnabledKey, Value: "1"}).Error)

	rated := models.Contest{Key: "r1", Name: "Rating One", IsVisible: true,
		EndTime: time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&rated).Error)
	require.NoError(t, db.DB.Create(&models.Rating{
		UserID: fx.profile.ID, ContestID: rated.ID, ParticipationID: 1,
		Rank: 4, RatingVal: 2400, Mean: 2400, LastRated: rated.EndTime,
	}).Error)

	skip := func(key, name string, days int, amount int) {
		c := models.Contest{Key: key, Name: name, IsVisible: true, EndTime: rated.EndTime.AddDate(0, 0, days)}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&c).Error)
		require.NoError(t, db.DB.Create(&models.RatingDecay{
			UserID: fx.profile.ID, ContestID: c.ID, Amount: amount,
		}).Error)
	}
	skip("r2", "Skipped One", 1, 30)
	skip("r3", "Skipped Two", 2, 60)

	w, body := profileGet(t, 0, "/user/solver/rating", "/user/:user/rating", UserRatingHistory)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	rows := body["data"].([]any)
	require.Len(t, rows, 3)

	first := rows[0].(map[string]any)
	require.Equal(t, "rating", first["kind"])
	require.EqualValues(t, 4, first["rank"])
	require.EqualValues(t, 2400, first["rating"])
	require.EqualValues(t, 0, first["amount"])

	second := rows[1].(map[string]any)
	require.Equal(t, "decay", second["kind"])
	require.Equal(t, "Skipped One", second["contest"])
	require.EqualValues(t, 30, second["amount"])
	require.EqualValues(t, 2370, second["rating"])
	require.EqualValues(t, 0, second["rank"])

	third := rows[2].(map[string]any)
	require.Equal(t, "decay", third["kind"])
	require.EqualValues(t, 60, third["amount"])
	require.EqualValues(t, 2310, third["rating"])

	// Decay switched off: the missed-contest rows are hidden.
	require.NoError(t, db.DB.Model(&models.MiscConfig{}).Where("`key` = ?", jobs.DecayEnabledKey).Update("value", "0").Error)
	_, body = profileGet(t, 0, "/user/solver/rating", "/user/:user/rating", UserRatingHistory)
	require.Len(t, body["data"].([]any), 1)
}

// A decay row on an organization-private contest must not leak its name to a
// viewer who cannot see the contest.
func TestUserRatingHistory_HidesPrivateDecay(t *testing.T) {
	fx := setupProfileDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Rating{}, &models.RatingDecay{}, &models.MiscConfig{}))
	require.NoError(t, db.DB.Create(&models.MiscConfig{Key: jobs.DecayEnabledKey, Value: "1"}).Error)

	rated := models.Contest{Key: "r1", Name: "Rating One", IsVisible: true,
		EndTime: time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&rated).Error)
	require.NoError(t, db.DB.Create(&models.Rating{
		UserID: fx.profile.ID, ContestID: rated.ID, ParticipationID: 1,
		Rank: 1, RatingVal: 2400, Mean: 2400, LastRated: rated.EndTime,
	}).Error)
	orgPrivate := models.Contest{Key: "secret", Name: "Secret Contest", IsVisible: true,
		IsOrganizationPrivate: true, EndTime: rated.EndTime.AddDate(0, 0, 1)}
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&orgPrivate).Error)
	require.NoError(t, db.DB.Create(&models.RatingDecay{
		UserID: fx.profile.ID, ContestID: orgPrivate.ID, Amount: 30,
	}).Error)

	w, body := profileGet(t, 0, "/user/solver/rating", "/user/:user/rating", UserRatingHistory)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	rows := body["data"].([]any)
	require.Len(t, rows, 1)
	require.Equal(t, "rating", rows[0].(map[string]any)["kind"])
}

func TestProfileAnalytics_YearHeatmap(t *testing.T) {
	fx := setupProfileDB(t)
	// The endpoint keys days in UTC, so the fixture does too. Noon keeps the
	// database DATE() on the same calendar day in sqlite, which stores
	// timezone-aware timestamps (MySQL DATETIME has no offset).
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	addSubmission(t, fx.visibleA, fx.profile, 100, "AC", false, today)
	addSubmission(t, fx.visibleB, fx.profile, 100, "AC", false, today.AddDate(0, 0, -10))
	addSubmission(t, fx.visibleB, fx.profile, 100, "AC", false, today.AddDate(0, 0, -400)) // outside the year

	w, body := profileGet(t, 0, "/user/solver/analytics", "/user/:user/analytics", UserAnalytics)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	year := body["activity_year"].([]any)
	require.Len(t, year, 365, "one dense row per day")
	firstDay := year[0].(map[string]any)
	lastDay := year[364].(map[string]any)
	require.Equal(t, today.Format("2006-01-02"), lastDay["date"])
	require.Equal(t, today.AddDate(0, 0, -364).Format("2006-01-02"), firstDay["date"])
	require.InDelta(t, float64(1), lastDay["count"].(float64), 1e-9)
	require.InDelta(t, float64(1), year[354].(map[string]any)["count"].(float64), 1e-9)

	// The original 30-day sparse field keeps its shape for existing consumers.
	thirty := body["activity"].([]any)
	require.Len(t, thirty, 2)
	require.Equal(t, today.AddDate(0, 0, -10).Format("2006-01-02"), thirty[0].(map[string]any)["date"])
}

// statistics counts every submission (all results), per v1 semantics; the
// per-day buckets count all submissions on the day too.
func TestProfileAnalytics_StatisticsAndDayBuckets(t *testing.T) {
	fx := setupProfileDB(t)
	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.UTC)
	addSubmission(t, fx.visibleA, fx.profile, 100, "AC", false, today)
	addSubmission(t, fx.visibleA, fx.profile, 0, "WA", false, today)
	addSubmission(t, fx.visibleB, fx.profile, 100, "AC", false, today.AddDate(0, 0, -10))

	w, body := profileGet(t, 0, "/user/solver/analytics", "/user/:user/analytics", UserAnalytics)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	stats := body["statistics"].(map[string]any)
	require.InDelta(t, float64(3), stats["total_submissions"].(float64), 1e-9)
	require.InDelta(t, float64(2), stats["accepted_submissions"].(float64), 1e-9)
	require.InDelta(t, 200.0, stats["total_points"].(float64), 1e-9)
	require.InDelta(t, 100.0, stats["best_submission"].(float64), 1e-9)

	year := body["activity_year"].([]any)
	require.Len(t, year, 365)
	require.InDelta(t, float64(2), year[364].(map[string]any)["count"].(float64), 1e-9, "today counts AC and WA")
	require.InDelta(t, float64(1), year[354].(map[string]any)["count"].(float64), 1e-9)

	thirty := body["activity"].([]any)
	require.Len(t, thirty, 2)
	require.Equal(t, today.AddDate(0, 0, -10).Format("2006-01-02"), thirty[0].(map[string]any)["date"])
	require.Equal(t, today.Format("2006-01-02"), thirty[1].(map[string]any)["date"])
	require.InDelta(t, float64(2), thirty[1].(map[string]any)["count"].(float64), 1e-9)
}

func TestBlogList_AuthorFilter(t *testing.T) {
	fx := setupProfileDB(t)
	otherUser, other := seedAccount(t, "otherblogger", false, false)
	_ = otherUser

	newPost := func(title string, visible bool, author models.Profile) models.BlogPost {
		p := models.BlogPost{
			Title: title, Slug: title, PublishOn: time.Now().Add(-time.Hour),
			Content: "body", Summary: "summary", Visible: visible, Sticky: false,
		}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		require.NoError(t, db.DB.Model(&p).Association("Authors").Append(&author))
		return p
	}
	newPost("mine", true, fx.profile)
	newPost("draft", false, fx.profile)
	newPost("theirs", true, other)

	_, body := profileGet(t, 0, "/blogs?author=solver", "/blogs", BlogList)
	require.Len(t, body["data"].([]any), 1)
	require.Equal(t, "mine", body["data"].([]any)[0].(map[string]any)["title"])
	require.InDelta(t, float64(1), body["total"].(float64), 1e-9)

	// The post pages render this as the author avatar (uploaded or Gravatar).
	author := body["data"].([]any)[0].(map[string]any)["authors"].([]any)[0].(map[string]any)
	require.NotEmpty(t, author["avatar_url"])

	_, byID := profileGet(t, 0, "/blogs?author="+strconv.Itoa(int(fx.profile.ID)), "/blogs", BlogList)
	require.Len(t, byID["data"].([]any), 1)

	w, _ := profileGet(t, 0, "/blogs?author=nobody", "/blogs", BlogList)
	require.Equal(t, http.StatusNotFound, w.Code)
}

// The profile Blogs tab and /user/<username>/blog page paginate one author's
// posts; the total must count every post, not just the fetched page.
func TestBlogList_AuthorPagination(t *testing.T) {
	fx := setupProfileDB(t)
	base := time.Now().Add(-24 * time.Hour)
	for i, title := range []string{"one", "two", "three"} {
		seedBlogPost(t, title, title, true, base.Add(time.Duration(i)*time.Minute), &fx.profile, nil)
	}

	_, first := profileGet(t, 0, "/blogs?author=solver&page=1&page_size=2", "/blogs", BlogList)
	require.Len(t, first["data"].([]any), 2)
	require.InDelta(t, float64(3), first["total"].(float64), 1e-9)
	require.Equal(t, "three", first["data"].([]any)[0].(map[string]any)["title"],
		"newest first")

	_, second := profileGet(t, 0, "/blogs?author=solver&page=2&page_size=2", "/blogs", BlogList)
	require.Len(t, second["data"].([]any), 1)
	require.Equal(t, "one", second["data"].([]any)[0].(map[string]any)["title"])
}
// The breakdown is public, adds up to the total next to it even when the stored
// total is old, and says nothing about a contest that is still running.
func TestProfileContribution_BreakdownAddsUp(t *testing.T) {
	fx := setupProfileDB(t)
	require.NoError(t, db.DB.Model(&models.Profile{}).Where("id = ?", fx.profile.ID).Update("contribution_points", 999).Error)
	require.NoError(t, db.DB.Model(&fx.visibleA).Association("Authors").Append(&fx.profile))
	require.NoError(t, db.DB.Model(&fx.orgPrivate).Association("Authors").Append(&fx.profile))
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Comment{AuthorID: fx.profile.ID, Page: "p:x", Body: "x", Score: -3, Time: time.Now()}).Error)
	for key, end := range map[string]time.Time{"over": time.Now().Add(-time.Hour), "running": time.Now().Add(time.Hour)} {
		contest := models.Contest{Key: key, Name: key, IsVisible: true, StartTime: time.Now().Add(-2 * time.Hour), EndTime: end}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&contest).Error)
		require.NoError(t, db.DB.Model(&contest).Association("Testers").Append(&fx.profile))
	}

	part := func(count, points float64) map[string]any { return map[string]any{"count": count, "points": points} }
	want := map[string]any{
		"problems": part(1, 20), "contests": part(1, 10), "editorials": part(0, 0), "suggestions": part(0, 0), "exams": part(0, 0),
		"tickets": part(0, 0), "comments": part(1, -3), "blogs": part(0, 0),
	}
	for _, viewer := range []uint{0, fx.profile.UserID} {
		w, body := profileGet(t, viewer, "/user/solver", "/user/:user", UserDetail)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.Equal(t, want, body["contribution_breakdown"])
		require.Equal(t, float64(27), body["contribution_points"])
	}
}
