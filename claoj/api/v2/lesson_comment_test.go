package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func TestLessonComments(t *testing.T) {
	fx := setupLessonDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Contest{}, &models.JudgeRole{}, &models.ContestJudge{}, &models.BlogPost{}))
	var a, b, draft models.Lesson
	require.NoError(t, db.DB.First(&a, "slug = ?", "a").Error)
	require.NoError(t, db.DB.First(&b, "slug = ?", "b").Error)
	require.NoError(t, db.DB.First(&draft, "is_public = ?", false).Error)
	ac := "AC" // commenting needs one solved problem
	require.NoError(t, db.DB.Omit(clause.Associations).Create(&models.Submission{UserID: fx.profile.ID, ProblemID: fx.problems["p1"].ID,
		Date: time.Now(), Result: &ac, CasePoints: 100, CaseTotal: 100}).Error)

	post := func(l models.Lesson) int {
		return doRequest(cmsRouter(fx.user.ID, http.MethodPost, "/comments", CommentCreate),
			http.MethodPost, "/comments", fmt.Sprintf(`{"page":%q,"body":"hi"}`, models.LessonCommentPage(l.ID))).Code
	}
	count := func(slug string) int {
		w := doRequest(cmsRouter(0, http.MethodGet, "/lesson/:slug", LessonDetail), http.MethodGet, "/lesson/"+slug, "")
		var body struct {
			ID       uint
			Comments int
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
		require.NotZero(t, body.ID)
		return body.Comments
	}
	require.Equal(t, http.StatusCreated, post(a))
	require.Equal(t, http.StatusCreated, post(a))
	require.Equal(t, http.StatusCreated, post(b))
	require.Equal(t, http.StatusNotFound, post(draft), "a draft takes no comments")
	require.Equal(t, 2, count("a"))
	require.NoError(t, db.DB.Model(&models.Comment{}).Where("id = ?", 1).Update("hidden", true).Error)
	require.Equal(t, 1, count("a"), "a hidden comment does not count")

	// Deleting a lesson takes its comments with it, and no others.
	require.NoError(t, db.DB.Model(&a).Update("is_public", false).Error)
	_, admin := seedAccount(t, "boss", true, true)
	w := doRequest(cmsRouter(admin.UserID, http.MethodDelete, "/lesson/:id", AdminLessonDelete),
		http.MethodDelete, fmt.Sprintf("/lesson/%d", a.ID), "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var pages []string
	require.NoError(t, db.DB.Model(&models.Comment{}).Pluck("page", &pages).Error)
	require.Equal(t, []string{models.LessonCommentPage(b.ID)}, pages)
}
