package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

// secondCourse adds course "cpp": stage "C++ one" with the published lesson
// "cpp-a" (p1 required), and the public track "cpp-track" with it at level 1.
func (fx lessonFixture) secondCourse(t *testing.T, public bool) models.LessonCourse {
	t.Helper()
	course := models.LessonCourse{Slug: "cpp", Title: "C++", Position: 2, IsPublic: public}
	require.NoError(t, db.DB.Create(&course).Error)
	stage := models.LessonStage{CourseID: course.ID, Title: "C++ one", Position: 1}
	require.NoError(t, db.DB.Create(&stage).Error)
	lesson := models.Lesson{StageID: stage.ID, Slug: "cpp-a", Title: "Lesson cpp-a", Content: "body", Position: 1, IsPublic: true}
	require.NoError(t, db.DB.Create(&lesson).Error)
	require.NoError(t, db.DB.Create(&models.LessonProblem{LessonID: lesson.ID, ProblemID: fx.problems["p1"].ID, Position: 1, IsRequired: true}).Error)
	track := models.LessonTrack{CourseID: course.ID, Slug: "cpp-track", Title: "C++ track", Kind: "exam", IsPublic: true}
	require.NoError(t, db.DB.Create(&track).Error)
	require.NoError(t, db.DB.Create(&models.LessonTrackItem{TrackID: track.ID, LessonID: lesson.ID, Level: 1}).Error)
	return course
}

// as calls one reader handler; userID 0 is a guest.
func as(userID uint, method, route, target, body string, h gin.HandlerFunc) *httptest.ResponseRecorder {
	return doRequest(cmsRouter(userID, method, route, h), method, target, body)
}

type courseRow struct {
	Slug       string
	Title      string
	Lessons    int
	First      *lessonNext
	EnrolledAt *time.Time `json:"enrolled_at"`
	Following  bool
	Total      int
	Completed  int
	Next       *lessonNext
}

func getCourses(t *testing.T, userID uint) (rows []courseRow) {
	t.Helper()
	w := as(userID, http.MethodGet, "/courses", "/courses", "", Courses)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var body struct {
		SignedIn bool `json:"signed_in"`
		Courses  []courseRow
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, userID > 0, body.SignedIn)
	return body.Courses
}

func enroll(t *testing.T, userID uint, course string) int {
	t.Helper()
	return as(userID, http.MethodPost, "/me/learn", "/me/learn?course="+course, "", LessonEnroll).Code
}

func follow(userID uint, track string) int {
	return as(userID, http.MethodPut, "/me/learn/track", "/me/learn/track", fmt.Sprintf(`{"slug":%q}`, track), LessonTrackFollow).Code
}

func TestCourses(t *testing.T) {
	fx := setupLessonDB(t)
	cpp := fx.secondCourse(t, true)

	rows := getCourses(t, 0)
	require.Len(t, rows, 2)
	require.Equal(t, []any{"main", 2, "cpp", 1}, []any{rows[0].Slug, rows[0].Lessons, rows[1].Slug, rows[1].Lessons})
	require.Equal(t, &lessonNext{lessonLink{"a", "Lesson a"}, 1}, rows[0].First)
	require.Nil(t, rows[0].EnrolledAt)

	fx.solve(t, "p1")
	require.Equal(t, http.StatusOK, enroll(t, fx.user.ID, ""))
	require.Equal(t, http.StatusOK, enroll(t, fx.user.ID, "cpp"))
	require.Equal(t, http.StatusOK, follow(fx.user.ID, "cpp-track"))
	rows = getCourses(t, fx.user.ID)
	require.NotNil(t, rows[0].EnrolledAt)
	require.False(t, rows[0].Following)
	require.Equal(t, []int{0, 2}, []int{rows[0].Completed, rows[0].Total})
	require.Equal(t, "a", rows[0].Next.Slug)
	require.NotNil(t, rows[1].EnrolledAt)
	require.True(t, rows[1].Following)
	require.Equal(t, []int{1, 1}, []int{rows[1].Completed, rows[1].Total}, "one solve counts in both courses")
	require.Nil(t, rows[1].Next)

	require.NoError(t, db.DB.Model(&cpp).Update("is_public", false).Error)
	require.Len(t, getCourses(t, fx.user.ID), 1)
}

func TestCourse_Separate(t *testing.T) {
	fx := setupLessonDB(t)
	fx.secondCourse(t, true)
	path := func(query string) (body struct {
		Course struct{ Slug, Title string }
		pathBody
	}) {
		t.Helper()
		w := as(0, http.MethodGet, "/lessons", "/lessons"+query, "", LessonPath)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body
	}
	cpp := path("?course=cpp")
	require.Equal(t, "C++", cpp.Course.Title)
	require.Len(t, cpp.Stages, 1)
	require.Equal(t, "cpp-a", cpp.Stages[0].Lessons[0].Slug)
	require.Equal(t, 1, cpp.Stages[0].Lessons[0].Number)
	first := path("")
	require.Equal(t, "main", first.Course.Slug)
	require.Len(t, first.Stages, 3)
	require.Equal(t, http.StatusNotFound, as(0, http.MethodGet, "/lessons", "/lessons?course=nope", "", LessonPath).Code)

	detail := func(slug string) (body struct {
		Course     struct{ Slug string }
		Number     int
		Prev, Next *lessonLink
	}) {
		t.Helper()
		w := as(0, http.MethodGet, "/lesson/:slug", "/lesson/"+slug, "", LessonDetail)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body
	}
	a := detail("cpp-a")
	require.Equal(t, "cpp", a.Course.Slug)
	require.Equal(t, 1, a.Number)
	require.Nil(t, a.Prev)
	require.Nil(t, a.Next)
	require.Nil(t, detail("b").Next, "the last lesson of a course does not lead into the next course")
}

func TestCourse_Hidden(t *testing.T) {
	fx := setupLessonDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Contest{}, &models.JudgeRole{}, &models.ContestJudge{}, &models.BlogPost{}))
	fx.secondCourse(t, false)
	id := fx.user.ID
	fx.solve(t, "p1")

	for name, code := range map[string]int{
		"path":   as(id, http.MethodGet, "/lessons", "/lessons?course=cpp", "", LessonPath).Code,
		"lesson": as(id, http.MethodGet, "/lesson/:slug", "/lesson/cpp-a", "", LessonDetail).Code,
		"stats":  as(id, http.MethodGet, "/lesson-stats", "/lesson-stats?course=cpp", "", LessonStats).Code,
		"rate":   as(id, http.MethodPut, "/me/lesson/:slug/rating", "/me/lesson/cpp-a/rating", `{"stars":5}`, LessonRate).Code,
		"join":   enroll(t, id, "cpp"),
		"follow": follow(id, "cpp-track"),
		"comment": as(id, http.MethodPost, "/comments", "/comments",
			fmt.Sprintf(`{"page":%q,"body":"hi"}`, models.LessonCommentPage(fx.lesson(t, "cpp-a").ID)), CommentCreate).Code,
	} {
		require.Equal(t, http.StatusNotFound, code, name)
	}
	w := as(id, http.MethodGet, "/t", "/t", "", LessonTracks)
	require.JSONEq(t, `{"tracks":[],"requires":{}}`, w.Body.String())
}

func TestCourse_EnrolSeparately(t *testing.T) {
	fx := setupLessonDB(t)
	fx.secondCourse(t, true)
	require.Equal(t, http.StatusCreated, fx.saveTrack(t, publisher, 0, map[string]any{"is_public": true, "items": []any{item(fx.lesson(t, "a"), 1)}}).Code)
	id := fx.user.ID
	state := func() string {
		t.Helper()
		out := ""
		for _, r := range getCourses(t, id) {
			out += fmt.Sprintf("%s:%t:%t ", r.Slug, r.EnrolledAt != nil, r.Following)
		}
		return out
	}

	require.Equal(t, http.StatusOK, enroll(t, id, "cpp"))
	require.Equal(t, "main:false:false cpp:true:false ", state())
	require.Equal(t, http.StatusOK, follow(id, "exam"))
	require.Equal(t, http.StatusOK, follow(id, "cpp-track"))
	require.Equal(t, "main:true:true cpp:true:true ", state())
	require.Equal(t, http.StatusOK, as(id, http.MethodDelete, "/me/learn/track", "/me/learn/track?course=cpp", "", LessonTrackUnfollow).Code)
	require.Equal(t, "main:true:true cpp:true:false ", state())
	require.Equal(t, http.StatusOK, as(id, http.MethodDelete, "/me/learn", "/me/learn?course=cpp", "", LessonUnenroll).Code)
	require.Equal(t, "main:true:true cpp:false:false ", state())
}

func TestLessonTracks_AfterStaysInCourse(t *testing.T) {
	fx := setupLessonDB(t)
	cpp := fx.secondCourse(t, true)
	draft := models.Lesson{StageID: fx.lesson(t, "cpp-a").StageID, Slug: "cpp-0", Title: "Draft", Content: "x"}
	require.NoError(t, db.DB.Create(&draft).Error) // position 0: before cpp-a
	require.NoError(t, db.DB.Model(&models.LessonTrack{}).Where("course_id = ?", cpp.ID).Update("after_lesson_id", draft.ID).Error)

	var body struct {
		Tracks []struct {
			Course string
			After  *string
		}
	}
	w := as(0, http.MethodGet, "/t", "/t", "", LessonTracks)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Len(t, body.Tracks, 1)
	require.Equal(t, "cpp", body.Tracks[0].Course)
	require.Nil(t, body.Tracks[0].After, "not the last lesson of the course before it")
}

func TestLessonStats_PerCourse(t *testing.T) {
	fx := setupLessonDB(t)
	fx.secondCourse(t, true)
	srv, err := miniredis.Run()
	require.NoError(t, err)
	defer srv.Close()
	previous := cache.Client
	cache.Client = redis.NewClient(&redis.Options{Addr: srv.Addr()})
	defer func() { cache.Client = previous }()

	require.Equal(t, http.StatusOK, enroll(t, fx.user.ID, "cpp"))
	require.NoError(t, db.DB.Create(&models.LessonRating{LessonID: fx.lesson(t, "cpp-a").ID, ProfileID: fx.profile.ID, Stars: 4}).Error)
	stats := func(query string) string {
		w := as(0, http.MethodGet, "/lesson-stats", "/lesson-stats"+query, "", LessonStats)
		require.Equal(t, http.StatusOK, w.Code, w.Body.String())
		return w.Body.String()
	}
	for range 2 { // built, then from the cache
		require.JSONEq(t, `{"enrolled":0,"histogram":null,"rating":{"average":null,"count":0}}`, stats(""))
		require.JSONEq(t, `{"enrolled":1,"histogram":null,"rating":{"average":null,"count":1}}`, stats("?course=cpp"))
	}
}
