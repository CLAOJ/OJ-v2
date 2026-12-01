package v2

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestAdminRatingDecay_GetAndUpdate(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, database.AutoMigrate(&models.MiscConfig{}, &models.RatingDecay{}))
	prev := db.DB
	db.DB = database
	t.Cleanup(func() { db.DB = prev })

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/rd", AdminRatingDecayGet)
	r.PUT("/rd", AdminRatingDecayUpdate)
	do := func(method, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/rd", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		return w
	}

	require.JSONEq(t, `{"enabled":false}`, do(http.MethodGet, "").Body.String())
	require.Equal(t, http.StatusBadRequest, do(http.MethodPut, `{}`).Code)
	require.Equal(t, http.StatusOK, do(http.MethodPut, `{"enabled":true}`).Code)
	require.JSONEq(t, `{"enabled":true}`, do(http.MethodGet, "").Body.String())
	require.Equal(t, http.StatusOK, do(http.MethodPut, `{"enabled":false}`).Code)
	require.JSONEq(t, `{"enabled":false}`, do(http.MethodGet, "").Body.String())
}
