package v2

import (
	"fmt"
	"net/http"
	"testing"
	"time"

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

	// Broken or refused JSON reads as an empty schedule, so no theme is on.
	for _, value := range []string{
		`{"mode":"schedule"`,
		`{"mode":"schedule","theme":"default","schedule":[{"theme":"halloween","start":"2026-12-20","end":"2026-12-20"}]}`,
	} {
		require.NoError(t, db.DB.Model(&cfg).Update("value", value).Error)
		require.JSONEq(t, `{"theme":"default"}`, get(), "value %q", value)
	}

	// A one-off row holding today is on; the same rows in manual mode are not.
	row := `{"theme":"noel","start":%q,"end":%q}`
	storage := func(mode, theme, schedule string) string {
		return fmt.Sprintf(`{"mode":%q,"theme":%q,"schedule":[%s]}`, mode, theme, schedule)
	}
	live := storage("schedule", "default", fmt.Sprintf(row, siteToday(time.Now().AddDate(0, 0, -1)), siteToday(time.Now().AddDate(0, 0, 1))))
	require.NoError(t, db.DB.Model(&cfg).Update("value", live).Error)
	require.JSONEq(t, `{"theme":"noel"}`, get(), live)

	off := storage("manual", "default", fmt.Sprintf(row, siteToday(time.Now().AddDate(0, 0, -1)), siteToday(time.Now().AddDate(0, 0, 1))))
	require.NoError(t, db.DB.Model(&cfg).Update("value", off).Error)
	require.JSONEq(t, `{"theme":"default"}`, get(), off)
}

func TestSiteToday(t *testing.T) {
	for _, tc := range []struct{ now, want string }{
		{"2026-12-31T16:59:00Z", "2026-12-31"},
		{"2026-12-31T17:00:00Z", "2027-01-01"},
	} {
		at, err := time.Parse(time.RFC3339, tc.now)
		require.NoError(t, err)
		require.Equal(t, tc.want, siteToday(at), tc.now)
	}
}

func TestThemeOccurrence(t *testing.T) {
	for _, tc := range []struct {
		start, end  string
		yearly      bool
		day         string
		from, until string
	}{
		{"2026-12-24", "2026-12-24", false, "2026-12-23", "2026-12-24", "2026-12-24"},
		{"2026-12-24", "2026-12-24", false, "2026-12-24", "2026-12-24", "2026-12-24"},
		{"2026-12-24", "2026-12-24", false, "2026-12-25", "", ""},
		{"2026-12-20", "2027-01-05", true, "2026-01-03", "2026-12-20", "2027-01-05"},
		{"2026-12-20", "2027-01-05", true, "2027-01-05", "2026-12-20", "2027-01-05"},
		{"2026-12-20", "2027-01-05", true, "2027-01-06", "2027-12-20", "2028-01-05"},
		{"2026-12-20", "2027-01-05", true, "2030-01-01", "2029-12-20", "2030-01-05"},
		{"2028-02-25", "2028-02-29", true, "2029-02-28", "2029-02-25", "2029-02-28"},
		{"2028-02-29", "2028-02-29", true, "2029-01-01", "2032-02-29", "2032-02-29"},
	} {
		s := themeSchedule{Theme: "noel", Start: tc.start, End: tc.end, Yearly: tc.yearly}
		from, until := s.occurrence(tc.day)
		require.Equal(t, tc.from, from, "day %s", tc.day)
		require.Equal(t, tc.until, until, "day %s", tc.day)
	}
}

func TestSchedulesOverlap(t *testing.T) {
	for _, tc := range []struct {
		a, b    themeSchedule
		overlap bool
	}{
		{themeSchedule{Start: "2026-12-20", End: "2026-12-31"}, themeSchedule{Start: "2026-12-31", End: "2027-01-02"}, true},
		{themeSchedule{Start: "2026-12-20", End: "2026-12-31"}, themeSchedule{Start: "2027-01-01", End: "2027-01-02"}, false},
		{themeSchedule{Start: "2026-12-20", End: "2026-12-31", Yearly: true}, themeSchedule{Start: "2028-12-31", End: "2029-01-02"}, true},
		{themeSchedule{Start: "2026-12-20", End: "2026-12-31", Yearly: true}, themeSchedule{Start: "2025-12-20", End: "2025-12-31"}, false},
		{themeSchedule{Start: "2026-12-20", End: "2027-01-05", Yearly: true}, themeSchedule{Start: "2027-01-05", End: "2027-01-10", Yearly: true}, true},
		{themeSchedule{Start: "2026-12-20", End: "2027-01-05", Yearly: true}, themeSchedule{Start: "2027-01-06", End: "2027-01-10", Yearly: true}, false},
		{themeSchedule{Start: "2028-02-29", End: "2028-02-29", Yearly: true}, themeSchedule{Start: "2029-02-28", End: "2029-03-01", Yearly: true}, true},
	} {
		name := fmt.Sprintf("%s..%s yearly=%v against %s..%s yearly=%v", tc.a.Start, tc.a.End, tc.a.Yearly, tc.b.Start, tc.b.End, tc.b.Yearly)
		require.Equal(t, tc.overlap, schedulesOverlap(tc.a, tc.b), name)
		require.Equal(t, tc.overlap, schedulesOverlap(tc.b, tc.a), name)
	}
}

// siteThemeFixture is a config the admin page would accept: a yearly noel run
// that repeats every December, and one Tet in 2027.
func siteThemeFixture() siteThemeConfig {
	return siteThemeConfig{
		Mode:  "schedule",
		Theme: "default",
		Schedule: []themeSchedule{
			{Theme: "noel", Start: "2026-12-20", End: "2026-12-31", Yearly: true},
			{Theme: "tet", Start: "2027-01-30", End: "2027-02-14"},
		},
	}
}

func TestSiteThemeValidate(t *testing.T) {
	require.Nil(t, siteThemeFixture().validate())

	// A yearly run may last a whole year but not a year and a day; the same range
	// is fine when the run does not repeat.
	for _, end := range []string{"2027-12-19", "2027-12-20"} {
		oneOff := end == "2027-12-20"
		cfg := siteThemeConfig{Mode: "schedule", Theme: "default",
			Schedule: []themeSchedule{{Theme: "noel", Start: "2026-12-20", End: end, Yearly: !oneOff}}}
		require.Nil(t, cfg.validate(), "end %s yearly %v", end, !oneOff)
	}

	for _, tc := range []struct {
		name string
		cfg  siteThemeConfig
		code string
		rows []int
	}{
		{"mode", siteThemeConfig{Mode: "x", Theme: "default"}, "invalid", nil},
		{"hand-picked theme", siteThemeConfig{Mode: "manual", Theme: "halloween"}, "invalid", nil},
		{"schedule with a hand-picked theme", withTheme(siteThemeFixture(), "halloween"), "invalid", nil},
		{"row default", firstRow(siteThemeFixture(), themeSchedule{Theme: "default", Start: "2026-12-20", End: "2026-12-20"}), "theme", []int{1}},
		{"row halloween", firstRow(siteThemeFixture(), themeSchedule{Theme: "halloween", Start: "2026-12-20", End: "2026-12-20"}), "theme", []int{1}},
		{"empty start", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", End: "2026-12-20"}), "date", []int{1}},
		{"no 30 February", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2026-02-30", End: "2026-03-01"}), "date", []int{1}},
		{"year 26", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "0026-12-20", End: "2026-12-20"}), "date", []int{1}},
		{"year 2100", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2100-01-01", End: "2100-01-02"}), "date", []int{1}},
		{"end before start", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2026-12-24", End: "2026-12-20"}), "order", []int{1}},
		{"yearly too long", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2026-12-20", End: "2027-12-20", Yearly: true}), "too_long", []int{1}},
		// Row 3 shares a day with row 1; the Tet row in between is clear.
		{"overlap", withRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2026-12-31", End: "2027-01-02"}), "overlap", []int{1, 3}},
	} {
		err := tc.cfg.validate()
		require.NotNil(t, err, tc.name)
		require.Equal(t, tc.code, err.Code, tc.name)
		require.Equal(t, tc.rows, err.Rows, tc.name)
	}
}

// withRow is cfg with one more row at the end.
func withRow(cfg siteThemeConfig, extra themeSchedule) siteThemeConfig {
	cfg.Schedule = append(append([]themeSchedule{}, cfg.Schedule...), extra)
	return cfg
}

// firstRow is cfg with row in front of its own rows, so that it is row 1.
func firstRow(cfg siteThemeConfig, row themeSchedule) siteThemeConfig {
	cfg.Schedule = append([]themeSchedule{row}, cfg.Schedule...)
	return cfg
}

// withTheme is cfg with the hand-picked theme replaced.
func withTheme(cfg siteThemeConfig, theme string) siteThemeConfig {
	cfg.Theme = theme
	return cfg
}

func TestSiteThemeOn(t *testing.T) {
	cfg := siteThemeFixture()
	for day, want := range map[string]string{
		"2026-12-31": "noel", "2027-12-25": "noel", "2027-01-01": "default", "2027-02-14": "tet", "2028-02-14": "default",
	} {
		require.Equal(t, want, cfg.themeOn(day), "day %s", day)
	}

	cfg.Mode, cfg.Theme = "manual", "tet"
	require.Equal(t, "tet", cfg.themeOn("2026-12-31"))
}

func TestParseSiteTheme(t *testing.T) {
	legacy := parseSiteTheme(" Tet\n")
	require.Equal(t, siteThemeConfig{Mode: "manual", Theme: "tet", Schedule: []themeSchedule{}}, legacy)

	for _, raw := range []string{"", "halloween", `{"mode":"schedule"`, `{"mode":"x"}`, `{"theme":"noel"}`} {
		cfg := parseSiteTheme(raw)
		require.Equal(t, siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: []themeSchedule{}}, cfg, "raw %q", raw)
	}

	cfg := parseSiteTheme(`{"mode":"schedule","theme":"default","schedule":[{"theme":"noel","start":"2026-12-20","end":"2026-12-31","yearly":true}]}`)
	require.Nil(t, cfg.validate())
	require.Equal(t, []themeSchedule{{Theme: "noel", Start: "2026-12-20", End: "2026-12-31", Yearly: true}}, cfg.Schedule)

	// A stored value that never named a theme reads as the normal look, the way
	// the PUT reads an empty one.
	require.Equal(t, siteThemeConfig{Mode: "manual", Theme: siteThemeDefault, Schedule: []themeSchedule{}},
		parseSiteTheme(`{"mode":"manual"}`))
	require.Equal(t, siteThemeConfig{Mode: "schedule", Theme: siteThemeDefault, Schedule: []themeSchedule{}},
		parseSiteTheme(`{"mode":"schedule"}`))
}
