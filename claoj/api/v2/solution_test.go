package v2

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// The editorial page prints the authors' usernames. Preloading only the
// profiles left every name empty.
func TestProblemSolution_AuthorUsernames(t *testing.T) {
	setupProblemListDB(t)
	solution := solutionByCode(t, "typed")
	var author models.Profile
	require.NoError(t, db.DB.Joins("JOIN auth_user ON auth_user.id = judge_profile.user_id").
		Where("auth_user.username = ?", "sug").First(&author).Error)
	require.NoError(t, db.DB.Model(&solution).Omit("Authors.*").Association("Authors").Append(&author))

	router := gin.New()
	router.GET("/problem/:code/solution", ProblemSolution)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/problem/typed/solution", nil))

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"username":"sug"`)
}

// v1 editorials may be a PDF link with no text. Without the link the page is blank.
func TestProblemSolution_PdfURL(t *testing.T) {
	setupProblemListDB(t)
	solution := solutionByCode(t, "typed")
	const pdf = "https://drive.google.com/file/d/abc/preview"
	require.NoError(t, db.DB.Model(&solution).Omit("Authors").Update("pdf_url", pdf).Error)

	router := gin.New()
	router.GET("/problem/:code/solution", ProblemSolution)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/problem/typed/solution", nil))

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), `"pdf_url":"`+pdf+`"`)
}
