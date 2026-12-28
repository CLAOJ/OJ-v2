package v2

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// allAuto is the suggested schedule with every theme on.
func allAuto() themeSettings {
	s := themeSettings{Themes: map[string]themeDays{}}
	for _, theme := range seasonThemes {
		s.Themes[theme.key] = themeDays{Auto: true, From: theme.from, To: theme.to}
	}
	return s
}

func siteThemeRouter(t *testing.T) *gin.Engine {
	setupNavigationDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.MiscConfig{}))
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/site-theme", SiteTheme)
	router.GET("/admin", AdminSiteThemesGet)
	router.PUT("/admin", AdminSiteThemesUpdate)
	return router
}

func TestSiteTheme(t *testing.T) {
	router := siteThemeRouter(t)
	get := func() string {
		w := doRequest(router, http.MethodGet, "/site-theme", "")
		require.Equal(t, http.StatusOK, w.Code)
		return w.Body.String()
	}
	require.JSONEq(t, `{"theme":"default"}`, get(), "no row")

	cfg := models.MiscConfig{Key: siteThemeKey}
	require.NoError(t, db.DB.Create(&cfg).Error)
	// A broken schedule must not take the site's theme down.
	require.NoError(t, db.DB.Create(&models.MiscConfig{Key: siteThemeScheduleKey, Value: "{oops"}).Error)
	for value, want := range map[string]string{"noel": "noel", " Tet\n": "tet", "": "default", "halloween": "halloween", "easter": "default"} {
		require.NoError(t, db.DB.Model(&cfg).Update("value", value).Error)
		require.JSONEq(t, `{"theme":"`+want+`"}`, get(), "value %q", value)
	}
}

func TestScheduledThemes(t *testing.T) {
	settings := allAuto()
	require.NoError(t, settings.validate(), "only Tet and Valentine's share suggested days")
	for day, want := range map[string]string{
		"2027-01-22": "default", "2027-01-23": "tet", "2027-02-06": "tet", "2027-02-12": "tet", "2027-02-13": "valentine", "2027-02-14": "valentine", "2027-02-15": "default",
		"2029-02-14": "tet", // Tet is 13 February: it comes before Valentine's
		"2035-02-13": "tet", "2035-02-14": "tet", "2035-02-15": "default",
		"2030-01-19": "tet", // Tet is 2 February in Vietnam, 3 February in China
		"2027-03-05": "default", "2027-03-08": "women-day", "2027-03-09": "default",
		"2027-04-30": "reunification", "2027-05-01": "reunification", "2027-05-02": "default",
		"2027-06-22": "birthday", "2027-09-02": "independence", "2027-10-20": "vn-women-day",
		"2027-10-31": "halloween", "2027-11-20": "teacher-day", "2027-11-21": "default", "2027-11-24": "culture-day",
		"2027-12-25": "noel", "2027-12-27": "default",
	} {
		// The first and last second of the day in Vietnam, whatever the server's zone.
		start, err := time.ParseInLocation(time.DateOnly, day, vietnamTime)
		require.NoError(t, err)
		require.Equal(t, want, settings.showing(start.UTC()), day)
		require.Equal(t, want, settings.showing(start.Add(24*time.Hour-time.Second).UTC()), day)
	}

	newYear := time.Date(2028, 1, 1, 9, 0, 0, 0, vietnamTime)
	settings.Themes["noel"] = themeDays{Auto: true, From: 1215, To: 102}
	require.Equal(t, "noel", settings.showing(newYear), "days running over New Year")
	settings.Themes["noel"] = themeDays{From: 1215, To: 102}
	require.Equal(t, "default", settings.showing(newYear), "auto off")
	settings.Themes["tet"] = themeDays{Auto: true, From: -30, To: 6}
	require.Equal(t, "tet", settings.showing(time.Date(2027, 12, 27, 0, 0, 0, 0, vietnamTime)), "Tet 2028, from the year before")
	settings.Manual = "birthday"
	require.Equal(t, "birthday", settings.showing(newYear), "turned on by hand wins")
}

func TestNextTet(t *testing.T) {
	settings := allAuto() // until 6 days after Tet
	for day, want := range map[string]string{
		"2027-01-01": "2027-02-06", "2027-02-12": "2027-02-06", "2027-02-13": "2028-01-26",
		"2027-12-31": "2028-01-26", "2040-02-18": "2040-02-12", "2040-02-19": "",
	} {
		start, err := time.ParseInLocation(time.DateOnly, day, vietnamTime)
		require.NoError(t, err)
		require.Equal(t, want, settings.nextTet(start.UTC()), day)
	}
}

func TestAdminSiteThemes(t *testing.T) {
	router := siteThemeRouter(t)
	var got struct {
		themeSettings
		Order   []string `json:"order"`
		Showing string   `json:"showing"`
	}
	w := doRequest(router, http.MethodGet, "/admin", "")
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Len(t, got.Order, len(seasonThemes))
	require.Equal(t, "default", got.Showing)
	require.Equal(t, themeDays{From: 306, To: 308}, got.Themes["women-day"], "suggested, off")

	put := func(change func(*themeSettings)) (int, string) {
		s := allAuto()
		change(&s)
		raw, err := json.Marshal(s)
		require.NoError(t, err)
		w := doRequest(router, http.MethodPut, "/admin", string(raw))
		return w.Code, w.Body.String()
	}
	for name, tc := range map[string]struct {
		change func(*themeSettings)
		want   string
	}{
		"unknown manual":   {func(s *themeSettings) { s.Manual = "easter" }, "easter"},
		"unknown theme":    {func(s *themeSettings) { s.Themes["easter"] = themeDays{From: 101, To: 102} }, "easter"},
		"missing theme":    {func(s *themeSettings) { delete(s.Themes, "noel") }, "noel: invalid days"},
		"30 February":      {func(s *themeSettings) { s.Themes["noel"] = themeDays{From: 230, To: 301} }, "noel: invalid days"},
		"negative day":     {func(s *themeSettings) { s.Themes["noel"] = themeDays{From: -101, To: 301} }, "noel: invalid days"},
		"Tet too far":      {func(s *themeSettings) { s.Themes["tet"] = themeDays{From: -31, To: 6} }, "tet: invalid days"},
		"starts after Tet": {func(s *themeSettings) { s.Themes["tet"] = themeDays{From: 5, To: 6} }, "tet: invalid days"},
		"ends before Tet":  {func(s *themeSettings) { s.Themes["tet"] = themeDays{From: -5, To: -3} }, "tet: invalid days"},
		"overlap":          {func(s *themeSettings) { s.Themes["culture-day"] = themeDays{Auto: true, From: 1120, To: 1124} }, "teacher-day and culture-day would both show on 20/11/2027"},
		"overlap with Valentine's": {func(s *themeSettings) {
			s.Themes["women-day"] = themeDays{Auto: true, From: 214, To: 308}
		}, "valentine and women-day would both show on 14/02/2027"},
		// Only in 2034, when Tet is as late as 19 February.
		"overlap with a late Tet": {func(s *themeSettings) {
			s.Themes["tet"] = themeDays{Auto: true, From: 0, To: 15}
		}, "tet and women-day would both show on 06/03/2034"},
	} {
		code, body := put(tc.change)
		require.Equal(t, http.StatusBadRequest, code, name)
		require.Contains(t, body, tc.want, name)
	}
	w = doRequest(router, http.MethodPut, "/admin", "[]")
	require.Equal(t, http.StatusBadRequest, w.Code)
	var rows int64
	require.NoError(t, db.DB.Model(&models.MiscConfig{}).Count(&rows).Error)
	require.Zero(t, rows, "nothing invalid is stored")

	for _, manual := range []string{"halloween", ""} {
		code, body := put(func(s *themeSettings) {
			s.Manual = manual
			// The same days are fine while one of the two is off.
			s.Themes["culture-day"] = themeDays{From: 1120, To: 1124}
		})
		require.Equal(t, http.StatusOK, code, body)
		w = doRequest(router, http.MethodGet, "/admin", "")
		require.JSONEq(t, body, w.Body.String(), "what was saved is what is read")
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
		require.Equal(t, manual, got.Manual)
		require.True(t, got.Themes["noel"].Auto)
		public := doRequest(router, http.MethodGet, "/site-theme", "").Body.String()
		require.True(t, strings.Contains(public, `"`+got.Showing+`"`), public)
	}
	require.NoError(t, db.DB.Model(&models.MiscConfig{}).Count(&rows).Error)
	require.EqualValues(t, 2, rows, "saving again rewrites the same rows")
}
