package v2

import (
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSiteTheme(t *testing.T) {
	setupNavigationDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.MiscConfig{}))
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/site-theme", SiteTheme)

	get := func() string {
		w := doRequest(router, http.MethodGet, "/site-theme", "")
		require.Equal(t, http.StatusOK, w.Code)
		return w.Body.String()
	}
	require.JSONEq(t, `{"theme":"default"}`, get(), "no row")

	cfg := models.MiscConfig{Key: siteThemeKey}
	require.NoError(t, db.DB.Create(&cfg).Error)
	for value, want := range map[string]string{"noel": "noel", " Tet\n": "tet", "": "default", "halloween": "default"} {
		require.NoError(t, db.DB.Model(&cfg).Update("value", value).Error)
		require.JSONEq(t, `{"theme":"`+want+`"}`, get(), "value %q", value)
	}
}
