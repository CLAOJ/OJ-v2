package v2

import (
	"fmt"
	"net/http"
	"slices"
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
	answer := func(theme, english string) string {
		return fmt.Sprintf(`{"theme":%q,"english_theme":%q}`, theme, english)
	}
	require.JSONEq(t, answer("default", "default"), get(), "no row")

	cfg := models.MiscConfig{Key: siteThemeKey}
	require.NoError(t, db.DB.Create(&cfg).Error)
	for value, want := range map[string][2]string{"noel": {"noel", "noel"}, " Tet\n": {"tet", "default"}, "": {"default", "default"},
		"halloween": {"halloween", "halloween"}, "martyrs-day": {"martyrs-day", "default"}, "easter": {"default", "default"}} {
		require.NoError(t, db.DB.Model(&cfg).Update("value", value).Error)
		require.JSONEq(t, answer(want[0], want[1]), get(), "value %q", value)
	}

	// Broken or refused JSON reads as an empty schedule, so no theme is on.
	for _, value := range []string{
		`{"mode":"schedule"`,
		`{"mode":"schedule","theme":"default","schedule":[{"theme":"easter","start":"2026-12-20","end":"2026-12-20"}]}`,
	} {
		require.NoError(t, db.DB.Model(&cfg).Update("value", value).Error)
		require.JSONEq(t, answer("default", "default"), get(), "value %q", value)
	}

	// A one-off row holding today is on; the same rows in manual mode are not.
	row := `{"theme":"noel","start":%q,"end":%q}`
	storage := func(mode, theme, schedule string) string {
		return fmt.Sprintf(`{"mode":%q,"theme":%q,"schedule":[%s]}`, mode, theme, schedule)
	}
	live := storage("schedule", "default", fmt.Sprintf(row, siteToday(time.Now().AddDate(0, 0, -1)), siteToday(time.Now().AddDate(0, 0, 1))))
	require.NoError(t, db.DB.Model(&cfg).Update("value", live).Error)
	require.JSONEq(t, answer("noel", "noel"), get(), live)

	off := storage("manual", "default", fmt.Sprintf(row, siteToday(time.Now().AddDate(0, 0, -1)), siteToday(time.Now().AddDate(0, 0, 1))))
	require.NoError(t, db.DB.Model(&cfg).Update("value", off).Error)
	require.JSONEq(t, answer("default", "default"), get(), off)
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

// A yearly Tet keeps its days around the lunar new year, up to the last known one.
func TestYearlyTetFollowsTheLunarYear(t *testing.T) {
	tet := themeSchedule{Theme: "tet", Start: "2027-01-23", End: "2027-02-12", Yearly: true}
	for day, want := range map[string][2]string{
		"2026-12-28": {"2027-01-23", "2027-02-12"}, "2027-02-12": {"2027-01-23", "2027-02-12"},
		"2027-02-13": {"2028-01-12", "2028-02-01"},
		"2030-01-01": {"2030-01-19", "2030-02-08"}, // 2 February in Vietnam, 3 February in China
		"2040-02-18": {"2040-01-29", "2040-02-18"}, "2040-02-19": {"", ""},
	} {
		from, until := tet.occurrence(day)
		require.Equal(t, want, [2]string{from, until}, day)
	}
	// Days before Tet can fall in the year before it.
	early := themeSchedule{Theme: "tet", Start: "2027-01-07", End: "2027-02-06", Yearly: true}
	from, _ := early.occurrence("2027-12-27")
	require.Equal(t, "2027-12-27", from)
	// Not repeated, it is a plain range.
	once := themeSchedule{Theme: "tet", Start: "2027-03-01", End: "2027-03-02"}
	from, until := once.occurrence("2027-01-01")
	require.Equal(t, [2]string{"2027-03-01", "2027-03-02"}, [2]string{from, until})
}

// The suggested days can all be on at once, and Tet takes Valentine's place.
func TestSuggestedThemes(t *testing.T) {
	cfg := siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: seasonalThemes}
	require.Nil(t, cfg.validate())
	for day, want := range map[string]string{
		"2027-01-22": "default", "2027-02-06": "tet", "2027-02-13": "valentine", "2027-02-15": "default",
		"2029-02-14": "tet", "2035-02-14": "tet", "2035-02-15": "default",
		"2027-03-08": "women-day", "2027-05-01": "reunification", "2027-06-22": "birthday", "2027-09-02": "independence",
		"2027-04-13": "default", "2027-04-14": "hung-kings", "2027-04-16": "hung-kings", "2027-04-17": "default",
		"2027-07-24": "default", "2027-07-25": "martyrs-day", "2027-07-27": "martyrs-day", "2027-07-28": "default",
		"2027-09-09": "default", "2027-09-10": "mid-autumn", "2027-09-15": "mid-autumn", "2027-09-16": "default",
		"2028-09-27": "default", "2028-09-28": "mid-autumn", "2028-10-03": "mid-autumn",
		// The one new meeting through 2040.
		"2034-04-26": "hung-kings", "2034-04-28": "hung-kings", "2034-04-29": "reunification", "2034-05-01": "reunification",
		"2027-10-20": "vn-women-day", "2027-10-31": "halloween", "2027-11-20": "teacher-day", "2027-11-21": "default",
		"2027-11-24": "culture-day", "2027-12-25": "noel", "2027-12-27": "default",
	} {
		require.Equal(t, want, cfg.themeOn(day, false), day)
	}
	backwards := siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: slices.Clone(seasonalThemes)}
	slices.Reverse(backwards.Schedule)
	require.Equal(t, "tet", backwards.themeOn("2029-02-14", false), "whatever the order of the rows")
	require.Equal(t, "hung-kings", backwards.themeOn("2034-04-28", false), "whatever the order of the rows")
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
		{"hand-picked theme", siteThemeConfig{Mode: "manual", Theme: "easter"}, "invalid", nil},
		{"schedule with a hand-picked theme", withTheme(siteThemeFixture(), "easter"), "invalid", nil},
		{"row default", firstRow(siteThemeFixture(), themeSchedule{Theme: "default", Start: "2026-12-20", End: "2026-12-20"}), "theme", []int{1}},
		{"row easter", firstRow(siteThemeFixture(), themeSchedule{Theme: "easter", Start: "2026-12-20", End: "2026-12-20"}), "theme", []int{1}},
		{"empty start", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", End: "2026-12-20"}), "date", []int{1}},
		{"no 30 February", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2026-02-30", End: "2026-03-01"}), "date", []int{1}},
		{"year 26", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "0026-12-20", End: "2026-12-20"}), "date", []int{1}},
		{"year 2100", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2100-01-01", End: "2100-01-02"}), "date", []int{1}},
		{"end before start", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2026-12-24", End: "2026-12-20"}), "order", []int{1}},
		{"yearly too long", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2026-12-20", End: "2027-12-20", Yearly: true}), "too_long", []int{1}},
		{"yearly tet without its first day", firstRow(siteThemeFixture(), themeSchedule{Theme: "tet", Start: "2027-01-20", End: "2027-02-05", Yearly: true}), "tet", []int{1}},
		{"yearly tet too early", firstRow(siteThemeFixture(), themeSchedule{Theme: "tet", Start: "2027-01-06", End: "2027-02-06", Yearly: true}), "tet", []int{1}},
		{"yearly tet too late", firstRow(siteThemeFixture(), themeSchedule{Theme: "tet", Start: "2027-02-06", End: "2027-03-09", Yearly: true}), "tet", []int{1}},
		{"yearly hung kings without its day", firstRow(siteThemeFixture(), themeSchedule{Theme: "hung-kings", Start: "2027-04-10", End: "2027-04-15", Yearly: true}), "lunar", []int{1}},
		{"yearly hung kings too early", firstRow(siteThemeFixture(), themeSchedule{Theme: "hung-kings", Start: "2027-03-16", End: "2027-04-16", Yearly: true}), "lunar", []int{1}},
		{"yearly mid-autumn too late", firstRow(siteThemeFixture(), themeSchedule{Theme: "mid-autumn", Start: "2027-09-15", End: "2027-10-16", Yearly: true}), "lunar", []int{1}},
		// Only in 2033, when the festival is as early as 8 September.
		{"mid-autumn from six days before meets 2/9", siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: []themeSchedule{
			{Theme: "independence", Start: "2027-08-31", End: "2027-09-02", Yearly: true},
			{Theme: "mid-autumn", Start: "2027-09-09", End: "2027-09-15", Yearly: true}}}, "overlap", []int{1, 2}},
		{"hung kings gives no other theme its days", siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: []themeSchedule{
			{Theme: "hung-kings", Start: "2027-04-16", End: "2027-04-16"},
			{Theme: "birthday", Start: "2027-04-16", End: "2027-04-16"}}}, "overlap", []int{1, 2}},
		{"unknown theme for English", siteThemeConfig{Mode: "schedule", Theme: "default", English: []string{"noel", "easter"}}, "invalid", nil},
		// Only in 2034, when Tet is as late as 19 February.
		{"overlap with a late tet", siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: []themeSchedule{
			{Theme: "tet", Start: "2027-02-06", End: "2027-02-21", Yearly: true},
			{Theme: "women-day", Start: "2027-03-06", End: "2027-03-08", Yearly: true}}}, "overlap", []int{1, 2}},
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
		require.Equal(t, want, cfg.themeOn(day, false), "day %s", day)
	}

	cfg.Mode, cfg.Theme = "manual", "tet"
	require.Equal(t, "tet", cfg.themeOn("2026-12-31", false))
}

func TestParseSiteTheme(t *testing.T) {
	usualEnglish := []string{"valentine", "women-day", "birthday", "halloween", "noel"}
	legacy := parseSiteTheme(" Tet\n")
	require.Equal(t, siteThemeConfig{Mode: "manual", Theme: "tet", Schedule: []themeSchedule{}, English: usualEnglish}, legacy)

	for _, raw := range []string{"", "easter", `{"mode":"schedule"`, `{"mode":"x"}`, `{"theme":"noel"}`} {
		cfg := parseSiteTheme(raw)
		require.Equal(t, siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: []themeSchedule{}, English: usualEnglish}, cfg, "raw %q", raw)
	}

	cfg := parseSiteTheme(`{"mode":"schedule","theme":"default","schedule":[{"theme":"noel","start":"2026-12-20","end":"2026-12-31","yearly":true}]}`)
	require.Nil(t, cfg.validate())
	require.Equal(t, []themeSchedule{{Theme: "noel", Start: "2026-12-20", End: "2026-12-31", Yearly: true}}, cfg.Schedule)

	// A stored value that never named a theme reads as the normal look, the way
	// the PUT reads an empty one.
	require.Equal(t, siteThemeConfig{Mode: "manual", Theme: siteThemeDefault, Schedule: []themeSchedule{}, English: usualEnglish},
		parseSiteTheme(`{"mode":"manual"}`))
	require.Equal(t, siteThemeConfig{Mode: "schedule", Theme: siteThemeDefault, Schedule: []themeSchedule{}, English: usualEnglish},
		parseSiteTheme(`{"mode":"schedule"}`))
}

// The festivals by the Vietnamese calendar, as in FR-009 of specs/003.
func TestLunarFestivals(t *testing.T) {
	kings := themeSchedule{Theme: "hung-kings", Start: "2027-04-16", End: "2027-04-16", Yearly: true}
	moon := themeSchedule{Theme: "mid-autumn", Start: "2027-09-15", End: "2027-09-15", Yearly: true}
	for _, days := range [][2]string{
		{"2027-04-16", "2027-09-15"}, {"2028-04-04", "2028-10-03"}, {"2029-04-23", "2029-09-22"}, {"2030-04-12", "2030-09-12"},
		{"2031-04-01", "2031-10-01"}, {"2032-04-19", "2032-09-19"}, {"2033-04-09", "2033-09-08"}, {"2034-04-28", "2034-09-26"},
		{"2035-04-17", "2035-09-16"}, {"2036-04-06", "2036-10-04"}, {"2037-04-24", "2037-09-24"}, {"2038-04-13", "2038-09-13"},
		{"2039-04-03", "2039-10-02"}, {"2040-04-20", "2040-09-20"},
	} {
		for i, s := range []themeSchedule{kings, moon} {
			from, until := s.occurrence(days[i][:4] + "-03-01")
			require.Equal(t, [2]string{days[i], days[i]}, [2]string{from, until}, s.Theme)
		}
	}
	from, until := kings.occurrence("2040-04-21")
	require.Equal(t, [2]string{"", ""}, [2]string{from, until}, "no day is known after 2040")

	// Not repeated, any days will do.
	once := siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: []themeSchedule{{Theme: "mid-autumn", Start: "2027-06-01", End: "2027-06-02"}}}
	require.Nil(t, once.validate())
}

// Who uses the site in English, and did not ask for Vietnamese occasions, sees
// only the themes that are on for them.
func TestEnglishThemes(t *testing.T) {
	cfg := siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: seasonalThemes, English: []string{"valentine", "noel"}}
	for day, want := range map[string]string{
		"2027-12-25": "noel", "2027-07-27": "default", "2027-10-31": "default",
		"2029-02-14": "valentine", // Tet is on too, but hidden from them
		"2029-02-10": "default",
	} {
		require.Equal(t, want, cfg.themeOn(day, true), day)
	}
	require.Equal(t, "tet", cfg.themeOn("2029-02-14", false))

	// By hand: hidden means the normal look, not the schedule's theme.
	cfg.Mode, cfg.Theme = "manual", "martyrs-day"
	require.Equal(t, "default", cfg.themeOn("2027-12-25", true))
	require.Equal(t, "martyrs-day", cfg.themeOn("2027-12-25", false))
	cfg.Theme = "noel"
	require.Equal(t, "noel", cfg.themeOn("2027-07-27", true))

	require.Equal(t, []string{}, parseSiteTheme(`{"mode":"schedule","english":[]}`).English, "none is a choice")
	require.Equal(t, []string{"tet", "noel"}, parseSiteTheme(`{"mode":"schedule","english":["noel","tet","noel"]}`).English,
		"once each, in calendar order")
}
