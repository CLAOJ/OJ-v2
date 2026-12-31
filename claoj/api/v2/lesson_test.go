package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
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

type lessonFixture struct {
	user     models.AuthUser
	profile  models.Profile
	admin    models.AuthUser
	problems map[string]models.Problem
}

// setupLessonDB seeds: stage 1 with published "a" (p1, p2 required; p3
// optional) and draft "d"; stage 2 with published "b" (p4); an empty stage 3.
func setupLessonDB(t *testing.T) lessonFixture {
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
		&models.AuthUser{}, &models.Profile{}, &models.Organization{},
		&models.ProblemGroup{}, &models.ProblemType{}, &models.Problem{}, &models.SuggestionDraft{}, &models.OrganizationRight{}, &models.ContestProblem{},
		&models.Solution{}, &models.Submission{},
		&models.LessonCourse{}, &models.LessonStage{}, &models.Lesson{}, &models.LessonProblem{}, &models.LessonCourseEnrollment{},
		&models.LessonRequirement{}, &models.LessonTrack{}, &models.LessonTrackItem{}, &models.LessonRating{},
		&models.Comment{}, &models.CommentVote{}, &models.CommentRevision{}, &models.CommentLock{},
	))
	db.DB = database
	require.NoError(t, db.DB.Create(&models.LessonCourse{ID: models.FirstCourseID, Slug: "main", Title: "Main", Position: 1, IsPublic: true}).Error)

	fx := lessonFixture{problems: map[string]models.Problem{}}
	fx.user, fx.profile = seedAccount(t, "student", false, false)
	_, authorProfile := seedAccount(t, "teacher", true, false)
	fx.admin, _ = seedAccount(t, "root", true, true)

	for _, code := range []string{"p1", "p2", "p3", "p4"} {
		p := models.Problem{Code: code, Name: "Problem " + code, Points: 10, IsPublic: true}
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&p).Error)
		fx.problems[code] = p
	}

	var stages []models.LessonStage
	for i, title := range []string{"One", "Two", "Three"} {
		s := models.LessonStage{Title: title, Position: i + 1}
		require.NoError(t, db.DB.Create(&s).Error)
		stages = append(stages, s)
	}
	lesson := func(slug string, stage models.LessonStage, position int, public bool) models.Lesson {
		l := models.Lesson{StageID: stage.ID, Slug: slug, Title: "Lesson " + slug, Content: "body " + slug,
			Position: position, IsPublic: public, AuthorID: &authorProfile.ID}
		require.NoError(t, db.DB.Create(&l).Error)
		return l
	}
	// b is created first so that ids do not already give the path order.
	b := lesson("b", stages[1], 1, true)
	a := lesson("a", stages[0], 1, true)
	lesson("d", stages[0], 2, false)

	attach := func(l models.Lesson, code string, position int, required bool) {
		require.NoError(t, db.DB.Create(&models.LessonProblem{
			LessonID: l.ID, ProblemID: fx.problems[code].ID, Position: position, IsRequired: required,
		}).Error)
	}
	attach(a, "p3", 3, false)
	attach(a, "p2", 2, true)
	attach(a, "p1", 1, true)
	attach(b, "p4", 1, true)
	return fx
}

func (fx lessonFixture) submit(t *testing.T, code string, casePoints float64, archived bool) {
	t.Helper()
	result := "AC"
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{
		UserID: fx.profile.ID, ProblemID: fx.problems[code].ID, Date: time.Now(), Result: &result,
		CasePoints: casePoints, CaseTotal: 100, IsArchived: archived,
	}).Error)
}

func (fx lessonFixture) solve(t *testing.T, codes ...string) {
	t.Helper()
	for _, code := range codes {
		fx.submit(t, code, 100, false)
	}
}

func (fx lessonFixture) hide(t *testing.T, column string, value bool, codes ...string) {
	t.Helper()
	for _, code := range codes {
		require.NoError(t, db.DB.Model(&models.Problem{}).Where("code = ?", code).Update(column, value).Error)
	}
}

type pathBody struct {
	Stages []struct {
		Title   string `json:"title"`
		Lessons []struct {
			Slug           string `json:"slug"`
			Number         int    `json:"number"`
			RequiredTotal  int    `json:"required_total"`
			RequiredSolved int    `json:"required_solved"`
			IsComplete     bool   `json:"is_complete"`
		} `json:"lessons"`
	} `json:"stages"`
	SignedIn  bool `json:"signed_in"`
	Enrolled  bool `json:"enrolled"`
	Following *struct {
		Slug, Title string
	} `json:"following"`
	Total     int `json:"total"`
	Completed int `json:"completed"`
	Next      *struct {
		Slug   string `json:"slug"`
		Number int    `json:"number"`
	} `json:"next"`
}

func getPath(t *testing.T, userID uint) pathBody {
	t.Helper()
	w := doRequest(cmsRouter(userID, http.MethodGet, "/lessons", LessonPath), http.MethodGet, "/lessons", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body pathBody
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body
}

func TestLessonPath_Guest(t *testing.T) {
	setupLessonDB(t)
	body := getPath(t, 0)

	require.Len(t, body.Stages, 3)
	require.Len(t, body.Stages[0].Lessons, 1, "drafts are absent")
	require.Equal(t, "a", body.Stages[0].Lessons[0].Slug)
	require.Equal(t, "b", body.Stages[1].Lessons[0].Slug)
	require.Equal(t, 2, body.Stages[1].Lessons[0].Number)
	require.NotNil(t, body.Stages[2].Lessons)
	require.Empty(t, body.Stages[2].Lessons)
	require.Equal(t, 2, body.Total)
	require.Zero(t, body.Completed)
	require.False(t, body.Enrolled)
	require.Equal(t, "a", body.Next.Slug)
	require.Equal(t, 1, body.Next.Number)
}

func TestLessonPath_Progress(t *testing.T) {
	fx := setupLessonDB(t)

	fx.solve(t, "p1", "p1")
	body := getPath(t, fx.user.ID)
	require.Equal(t, 1, body.Stages[0].Lessons[0].RequiredSolved)
	require.Equal(t, 2, body.Stages[0].Lessons[0].RequiredTotal)
	require.False(t, body.Stages[0].Lessons[0].IsComplete)

	fx.solve(t, "p2")
	body = getPath(t, fx.user.ID)
	require.True(t, body.Stages[0].Lessons[0].IsComplete, "p3 is optional")
	require.Equal(t, 1, body.Completed)
	require.Equal(t, "b", body.Next.Slug)

	fx.solve(t, "p4")
	body = getPath(t, fx.user.ID)
	require.Equal(t, 2, body.Completed)
	require.Nil(t, body.Next)
}

func TestLessonEnrollment(t *testing.T) {
	fx := setupLessonDB(t)
	call := func(userID uint, method string, h gin.HandlerFunc) int {
		return doRequest(cmsRouter(userID, method, "/me/learn", h), method, "/me/learn", "").Code
	}
	require.Equal(t, http.StatusUnauthorized, call(0, http.MethodPost, LessonEnroll))
	require.Equal(t, http.StatusUnauthorized, call(0, http.MethodDelete, LessonUnenroll))

	fx.solve(t, "p1", "p2")
	require.False(t, getPath(t, fx.user.ID).Enrolled, "solving alone does not enroll")

	require.Equal(t, http.StatusOK, call(fx.user.ID, http.MethodPost, LessonEnroll))
	require.Equal(t, http.StatusOK, call(fx.user.ID, http.MethodPost, LessonEnroll), "joining twice")
	body := getPath(t, fx.user.ID)
	require.True(t, body.Enrolled)
	require.Equal(t, 1, body.Completed, "earlier solves count")
	require.False(t, getPath(t, fx.admin.ID).Enrolled, "only the caller joins")
	require.False(t, getPath(t, 0).Enrolled)

	require.Equal(t, http.StatusOK, call(fx.user.ID, http.MethodDelete, LessonUnenroll))
	require.False(t, getPath(t, fx.user.ID).Enrolled)
}

func TestLessonTrackFollow(t *testing.T) {
	fx := setupLessonDB(t)
	call := func(userID uint, method, body string, h gin.HandlerFunc) int {
		return doRequest(cmsRouter(userID, method, "/t", h), method, "/t", body).Code
	}
	follow := func(slug string) int {
		return call(fx.user.ID, http.MethodPut, fmt.Sprintf(`{"slug":%q}`, slug), LessonTrackFollow)
	}
	one := models.LessonTrack{Slug: "one", Title: "One", Kind: "exam", IsPublic: true}
	two := models.LessonTrack{Slug: "two", Title: "Two", Kind: "topic", IsPublic: true}
	require.NoError(t, db.DB.Create(&one).Error)
	require.NoError(t, db.DB.Create(&two).Error)
	require.NoError(t, db.DB.Create(&models.LessonTrack{Slug: "draft", Title: "Draft", Kind: "exam"}).Error)

	require.Equal(t, http.StatusUnauthorized, call(0, http.MethodPut, `{"slug":"one"}`, LessonTrackFollow))
	require.Equal(t, http.StatusUnauthorized, call(0, http.MethodDelete, "", LessonTrackUnfollow))
	require.Equal(t, http.StatusNotFound, follow("draft"))
	require.Equal(t, http.StatusBadRequest, follow(""))
	require.False(t, getPath(t, fx.user.ID).Enrolled, "a refused call joins nothing")

	require.Equal(t, http.StatusOK, follow("one"), "joins the path too")
	path := getPath(t, fx.user.ID)
	require.True(t, path.Enrolled)
	require.Equal(t, "One", path.Following.Title)
	require.Equal(t, http.StatusOK, follow("two"))
	require.Equal(t, http.StatusOK, call(fx.user.ID, http.MethodPost, "", LessonEnroll), "joining again keeps the track")
	path = getPath(t, fx.user.ID)
	require.Equal(t, "two", path.Following.Slug)
	require.Nil(t, getPath(t, fx.admin.ID).Following)

	require.NoError(t, db.DB.Model(&two).Update("is_public", false).Error)
	path = getPath(t, fx.user.ID)
	require.True(t, path.Enrolled)
	require.Nil(t, path.Following, "unpublished")
	require.Equal(t, http.StatusOK, fx.callAs(t, publisher, http.MethodDelete, "/t/:id", fmt.Sprintf("/t/%d", two.ID), nil, AdminLessonTrackDelete).Code)
	var e models.LessonCourseEnrollment
	require.NoError(t, db.DB.Where("profile_id = ?", fx.profile.ID).Take(&e).Error)
	require.Nil(t, e.TrackID, "deleted")

	require.Equal(t, http.StatusOK, follow("one"))
	require.Equal(t, http.StatusOK, call(fx.user.ID, http.MethodDelete, "", LessonTrackUnfollow))
	path = getPath(t, fx.user.ID)
	require.True(t, path.Enrolled, "still on the path")
	require.Nil(t, path.Following)
}

func TestLessonPath_OnlyFullSolvesCount(t *testing.T) {
	fx := setupLessonDB(t)
	fx.submit(t, "p1", 50, false)
	fx.submit(t, "p2", 100, true)

	body := getPath(t, fx.user.ID)
	require.Zero(t, body.Stages[0].Lessons[0].RequiredSolved)
}

func TestLessonPath_RequiredProblemHidden(t *testing.T) {
	fx := setupLessonDB(t)
	fx.solve(t, "p1")

	fx.hide(t, "is_public", false, "p2")
	require.True(t, getPath(t, fx.user.ID).Stages[0].Lessons[0].IsComplete)

	fx.hide(t, "is_public", false, "p1")
	body := getPath(t, fx.user.ID)
	require.Equal(t, 1, body.Total)
	require.Zero(t, body.Completed)
	require.Equal(t, "b", body.Next.Slug)
	require.Equal(t, "a", body.Stages[0].Lessons[0].Slug)
	require.Zero(t, body.Stages[0].Lessons[0].RequiredTotal)
	require.False(t, body.Stages[0].Lessons[0].IsComplete)
}

type lessonBody struct {
	SignedIn   bool    `json:"signed_in"`
	Slug       string  `json:"slug"`
	Content    string  `json:"content"`
	Number     int     `json:"number"`
	IsComplete bool    `json:"is_complete"`
	UpdatedAt  string  `json:"updated_at"`
	Author     *string `json:"author"`
	Stage      struct {
		Title string `json:"title"`
	} `json:"stage"`
	Problems []struct {
		Code         string  `json:"code"`
		Points       float64 `json:"points"`
		IsRequired   bool    `json:"is_required"`
		IsSolved     bool    `json:"is_solved"`
		HasEditorial bool    `json:"has_editorial"`
	} `json:"problems"`
	Prev *struct {
		Slug string `json:"slug"`
	} `json:"prev"`
	Next *struct {
		Slug string `json:"slug"`
	} `json:"next"`
}

func getLesson(t *testing.T, userID uint, slug string) (int, lessonBody) {
	t.Helper()
	w := doRequest(cmsRouter(userID, http.MethodGet, "/lesson/:slug", LessonDetail), http.MethodGet, "/lesson/"+slug, "")
	var body lessonBody
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body), w.Body.String())
	return w.Code, body
}

func TestLessonDetail(t *testing.T) {
	fx := setupLessonDB(t)
	for _, userID := range []uint{0, fx.admin.ID} {
		for _, slug := range []string{"d", "nope"} {
			code, _ := getLesson(t, userID, slug)
			require.Equal(t, http.StatusNotFound, code, slug)
		}
	}

	yesterday, tomorrow := time.Now().AddDate(0, 0, -1), time.Now().AddDate(0, 0, 1)
	for code, on := range map[string]*time.Time{"p1": &yesterday, "p2": &tomorrow} {
		require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Solution{
			ProblemID: fx.problems[code].ID, Content: "x", IsPublic: true, PublishOn: on,
		}).Error)
	}
	fx.solve(t, "p1")

	code, body := getLesson(t, fx.user.ID, "a")
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "body a", body.Content)
	require.Equal(t, 1, body.Number)
	require.False(t, body.IsComplete)
	require.NotEmpty(t, body.UpdatedAt)
	require.Equal(t, "teacher", *body.Author)
	require.Equal(t, "One", body.Stage.Title)
	require.Nil(t, body.Prev)
	require.Equal(t, "b", body.Next.Slug)
	require.Len(t, body.Problems, 3)
	for i, want := range []string{"p1", "p2", "p3"} {
		require.Equal(t, want, body.Problems[i].Code)
	}
	require.Equal(t, 10.0, body.Problems[0].Points)
	require.True(t, body.Problems[0].IsSolved)
	require.True(t, body.Problems[0].HasEditorial)
	require.False(t, body.Problems[1].IsSolved)
	require.False(t, body.Problems[1].HasEditorial, "not yet published")
	require.False(t, body.Problems[2].IsRequired)

	fx.hide(t, "is_organization_private", true, "p2")
	require.NoError(t, db.DB.Exec("DELETE FROM auth_user WHERE username = ?", "teacher").Error)
	code, body = getLesson(t, fx.admin.ID, "a")
	require.Equal(t, http.StatusOK, code)
	require.Len(t, body.Problems, 2)
	require.Nil(t, body.Author)

	_, body = getLesson(t, 0, "b")
	require.Equal(t, "a", body.Prev.Slug)
	require.Nil(t, body.Next)
}

func TestLesson_SignedIn(t *testing.T) {
	fx := setupLessonDB(t)
	for userID, want := range map[uint]bool{0: false, fx.user.ID: true} {
		require.Equal(t, want, getPath(t, userID).SignedIn)
		_, body := getLesson(t, userID, "a")
		require.Equal(t, want, body.SignedIn)
	}
}

func TestLessonPath_DatabaseError(t *testing.T) {
	setupLessonDB(t)
	require.NoError(t, db.DB.Migrator().DropTable(&models.LessonProblem{}))

	w := doRequest(cmsRouter(0, http.MethodGet, "/lessons", LessonPath), http.MethodGet, "/lessons", "")
	require.Equal(t, http.StatusInternalServerError, w.Code)
}
