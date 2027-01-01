package bridge

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestQueuesHandler(t *testing.T) {
	setupEventDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Contest{}, &models.ContestJudge{}, &models.JudgeRole{}))
	r := gin.New()
	r.GET("/q", QueuesHandler)
	get := func(user, pass string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/q", nil)
		req.SetBasicAuth(user, pass)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}

	w := get(judgeName, "secret")
	require.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"queues":["judge","judge-run"]}`, w.Body.String())

	assert.Equal(t, http.StatusUnauthorized, get(judgeName, "wrong").Code)
	assert.Equal(t, http.StatusUnauthorized, get("blocked", "secret").Code)
}
