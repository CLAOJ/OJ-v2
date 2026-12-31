package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

type ratingBody struct {
	Average *float64
	Count   int
	Mine    *int
}

func getLessonStats(t *testing.T) (body struct {
	Enrolled  int
	Histogram []int
	Rating    ratingBody
}) {
	t.Helper()
	w := doRequest(cmsRouter(0, http.MethodGet, "/lesson-stats", LessonStats), http.MethodGet, "/lesson-stats", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body
}

func TestLessonStatsHistogram(t *testing.T) {
	fx := setupLessonDB(t)
	join := func(id uint) {
		require.NoError(t, db.DB.Create(&models.LessonCourseEnrollment{CourseID: models.FirstCourseID, ProfileID: id}).Error)
	}
	solve := func(id uint, codes ...string) {
		for _, code := range codes {
			ac := "AC"
			require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{UserID: id, ProblemID: fx.problems[code].ID,
				Date: time.Now(), Result: &ac, CasePoints: 100, CaseTotal: 100}).Error)
		}
	}
	var ids []uint
	for i := range 20 {
		_, p := seedAccount(t, fmt.Sprintf("s%d", i), false, false)
		ids = append(ids, p.ID)
	}
	for _, id := range ids[:19] {
		join(id)
	}
	_, hidden := seedAccount(t, "hidden", false, false)
	require.NoError(t, db.DB.Model(&hidden).Update("is_unlisted", true).Error)
	join(hidden.ID)
	solve(hidden.ID, "p1", "p2", "p4")

	body := getLessonStats(t)
	require.Equal(t, 19, body.Enrolled, "an unlisted account does not count")
	require.Nil(t, body.Histogram, "too few people")

	join(ids[19])
	solve(ids[0], "p1", "p2", "p4") // both lessons
	solve(ids[1], "p1", "p2")       // one of two
	solve(ids[2], "p1")             // none whole
	solve(fx.profile.ID, "p1", "p2", "p4")
	require.Equal(t, []int{18, 0, 0, 1, 0, 1}, getLessonStats(t).Histogram)
}

// Counting reads every submission of everyone enrolled, so visitors share one result.
func TestLessonStats_Shared(t *testing.T) {
	setupLessonDB(t)
	srv, err := miniredis.Run()
	require.NoError(t, err)
	defer srv.Close()
	previous := cache.Client
	cache.Client = redis.NewClient(&redis.Options{Addr: srv.Addr()})
	defer func() { cache.Client = previous }()

	_, p := seedAccount(t, "joins", false, false)
	require.Zero(t, getLessonStats(t).Enrolled)
	require.NoError(t, db.DB.Create(&models.LessonCourseEnrollment{CourseID: models.FirstCourseID, ProfileID: p.ID}).Error)
	require.Zero(t, getLessonStats(t).Enrolled, "from the cache")
	srv.FastForward(lessonStatsTTL)
	require.Equal(t, 1, getLessonStats(t).Enrolled)
}

func TestLessonRating(t *testing.T) {
	fx := setupLessonDB(t)
	rate := func(userID uint, slug, body string) int {
		return doRequest(cmsRouter(userID, http.MethodPut, "/me/lesson/:slug/rating", LessonRate),
			http.MethodPut, "/me/lesson/"+slug+"/rating", body).Code
	}
	detail := func(userID uint, slug string) ratingBody {
		w := doRequest(cmsRouter(userID, http.MethodGet, "/lesson/:slug", LessonDetail), http.MethodGet, "/lesson/"+slug, "")
		require.Equal(t, http.StatusOK, w.Code)
		var body struct{ Rating ratingBody }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		return body.Rating
	}
	require.Equal(t, http.StatusUnauthorized, rate(0, "a", `{"stars":5}`))
	require.Equal(t, http.StatusNotFound, rate(fx.user.ID, "d", `{"stars":5}`), "a draft")
	for _, bad := range []string{`{}`, `{"stars":0}`, `{"stars":6}`, `{"stars":4.5}`, `nope`} {
		require.Equal(t, http.StatusBadRequest, rate(fx.user.ID, "a", bad), bad)
	}
	require.Equal(t, ratingBody{}, detail(fx.user.ID, "a"))

	require.Equal(t, http.StatusOK, rate(fx.user.ID, "a", `{"stars":1}`))
	require.Equal(t, http.StatusOK, rate(fx.user.ID, "a", `{"stars":3}`), "again")
	got := detail(fx.user.ID, "a")
	require.Equal(t, 1, got.Count, "one vote per reader")
	require.Equal(t, 3, *got.Mine)
	require.Nil(t, got.Average, "too few votes")
	require.Nil(t, detail(0, "a").Mine)

	for i := range 4 {
		u, _ := seedAccount(t, fmt.Sprintf("r%d", i), false, false)
		require.Equal(t, http.StatusOK, rate(u.ID, "a", `{"stars":5}`))
	}
	h, hidden := seedAccount(t, "hidden", false, false)
	require.NoError(t, db.DB.Model(&hidden).Update("is_unlisted", true).Error)
	require.Equal(t, http.StatusOK, rate(h.ID, "a", `{"stars":1}`))
	got = detail(h.ID, "a")
	require.Equal(t, 5, got.Count)
	require.InDelta(t, 4.6, *got.Average, 1e-9, "an unlisted vote is kept but not counted")
	require.Equal(t, 1, *got.Mine)
	require.Zero(t, detail(0, "b").Count, "per lesson")
	require.InDelta(t, 4.6, *getLessonStats(t).Rating.Average, 1e-9)

	var l models.Lesson
	require.NoError(t, db.DB.Where("slug = ?", "a").Take(&l).Error)
	require.NoError(t, db.DB.Model(&l).Update("is_public", false).Error)
	require.Zero(t, getLessonStats(t).Rating.Count, "an unpublished lesson")
	require.Equal(t, http.StatusOK, fx.callAs(t, publisher, http.MethodDelete, "/t/:id", fmt.Sprintf("/t/%d", l.ID), nil, AdminLessonDelete).Code)
	var n int64
	require.NoError(t, db.DB.Model(&models.LessonRating{}).Count(&n).Error)
	require.Zero(t, n, "deleted with the lesson")
}
