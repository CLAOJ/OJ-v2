package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/lunar"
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
		greetings := map[string]themeGreeting{}
		for _, shown := range []string{theme, english} {
			if shown != "default" {
				greetings[shown] = defaultGreetings[shown]
			}
		}
		raw, err := json.Marshal(greetings)
		require.NoError(t, err)
		return fmt.Sprintf(`{"theme":%q,"english_theme":%q,"greetings":%s}`, theme, english, raw)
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
		// Without a year the row is on in every year, this one included.
		{"12-20", "01-05", true, "2026-01-03", "2025-12-20", "2026-01-05"},
		{"12-20", "01-05", true, "2026-01-06", "2026-12-20", "2027-01-05"},
		{"02-29", "02-29", true, "2029-01-01", "2032-02-29", "2032-02-29"},
	} {
		s := themeSchedule{Theme: "noel", Start: tc.start, End: tc.end, Yearly: tc.yearly}
		from, until := s.occurrence(tc.day)
		require.Equal(t, tc.from, from, "day %s", tc.day)
		require.Equal(t, tc.until, until, "day %s", tc.day)
	}
}

// The runs of lunar rows, in years with and without a leap month.
func TestLunarOccurrence(t *testing.T) {
	for _, tc := range []struct {
		name, start, end string
		yearly           bool
		day, from, until string
	}{
		{"gio to", "03-08", "03-10", true, "2026-12-29", "2027-04-14", "2027-04-16"},
		{"gio to, last day", "03-08", "03-10", true, "2027-04-16", "2027-04-14", "2027-04-16"},
		{"gio to, next year", "03-08", "03-10", true, "2027-04-17", "2028-04-02", "2028-04-04"},
		{"gio to, leap third month", "03-08", "03-10", true, "2031-01-01", "2031-03-30", "2031-04-01"},
		{"not again in the leap month", "03-08", "03-10", true, "2031-04-02", "2032-04-17", "2032-04-19"},
		{"tet runs over the new year", "12-16", "01-07", true, "2026-12-29", "2027-01-23", "2027-02-12"},
		{"tet, seen in January", "12-16", "01-07", true, "2028-01-15", "2028-01-12", "2028-02-01"},
		{"tet, a day before China", "01-01", "01-01", true, "2030-01-01", "2030-02-02", "2030-02-02"},
		{"tet after a leap 11th month", "12-16", "01-07", true, "2033-12-31", "2034-02-04", "2034-02-25"},
		{"tet eve in a short month", "12-30", "12-30", true, "2027-01-01", "2027-02-05", "2027-02-05"},
		{"leap fifth month", "05-05", "05-05", true, "2028-01-01", "2028-05-28", "2028-05-28"},
		{"from the leap month, not a month longer", "06-25", "07-05", true, "2025-01-01", "2025-08-18", "2025-08-27"},
		{"a first run to come", "2028-03-08", "2028-03-10", true, "2026-12-29", "2028-04-02", "2028-04-04"},
		{"one year only", "2028-03-08", "2028-03-10", false, "2026-12-29", "2028-04-02", "2028-04-04"},
		{"one year only, over", "2028-03-08", "2028-03-10", false, "2028-04-05", "", ""},
		{"the last known year", "08-15", "08-15", true, "2099-01-01", "2099-09-28", "2099-09-28"},
		{"after it", "08-15", "08-15", true, "2099-09-29", "", ""},
	} {
		s := themeSchedule{Theme: "noel", Start: tc.start, End: tc.end, Yearly: tc.yearly, Lunar: true}
		from, until := s.occurrence(tc.day)
		require.Equal(t, [2]string{tc.from, tc.until}, [2]string{from, until}, tc.name)
	}
}

// Each lunar occasion runs once around its festival in every year.
func TestLunarRunsOnceAYear(t *testing.T) {
	festivals := map[string]lunar.Date{"tet": {Month: 1, Day: 1}, "hung-kings": {Month: 3, Day: 10}, "mid-autumn": {Month: 8, Day: 15}}
	for _, s := range seasonalThemes {
		festival, ok := festivals[s.Theme]
		require.Equal(t, ok, s.Lunar, s.Theme)
		if !ok {
			continue
		}
		day := "2027-01-01"
		for festival.Year = 2027; festival.Year <= lunar.LastYear; festival.Year++ {
			at, _ := festival.Solar(false)
			from, until := s.occurrence(day)
			require.LessOrEqual(t, from, at.Format(time.DateOnly), s.Theme)
			require.GreaterOrEqual(t, until, at.Format(time.DateOnly), s.Theme)
			require.Less(t, siteDay(until).Sub(siteDay(from)), 23*24*time.Hour, s.Theme)
			day = siteDay(until).AddDate(0, 0, 1).Format(time.DateOnly)
		}
		from, _ := s.occurrence(day)
		require.Empty(t, from, "%s: one run a year, so none is left", s.Theme)
	}
}

// The suggested days can all be saved together. Of two rows on a day, the first shows.
func TestSuggestedThemes(t *testing.T) {
	cfg := siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: seasonalThemes}
	require.Nil(t, cfg.validate())
	for day, want := range map[string]string{
		"2027-01-22": "default", "2027-01-23": "tet", "2027-02-06": "tet", "2027-02-12": "tet", "2027-02-13": "valentine", "2027-02-15": "default",
		"2029-02-14": "tet", "2035-02-14": "tet", "2035-02-15": "default",
		"2027-03-08": "women-day", "2027-05-01": "reunification", "2027-06-22": "birthday", "2027-09-02": "independence",
		"2027-04-13": "default", "2027-04-14": "hung-kings", "2027-04-16": "hung-kings", "2027-04-17": "default",
		"2027-07-24": "default", "2027-07-25": "martyrs-day", "2027-07-27": "martyrs-day", "2027-07-28": "default",
		"2027-09-09": "default", "2027-09-10": "mid-autumn", "2027-09-15": "mid-autumn", "2027-09-16": "default",
		"2028-09-27": "default", "2028-09-28": "mid-autumn", "2028-10-03": "mid-autumn",
		"2034-04-26": "hung-kings", "2034-04-28": "hung-kings", "2034-04-29": "reunification", "2034-05-01": "reunification",
		"2052-09-02": "independence", "2052-09-03": "mid-autumn",
		"2027-10-20": "vn-women-day", "2027-10-31": "halloween", "2027-11-20": "teacher-day", "2027-11-21": "default",
		"2027-11-24": "culture-day", "2027-12-25": "noel", "2027-12-27": "default",
	} {
		require.Equal(t, want, cfg.themeOn(day, false), day)
	}
	backwards := siteThemeConfig{Mode: "schedule", Theme: "default", Schedule: slices.Clone(seasonalThemes)}
	slices.Reverse(backwards.Schedule)
	require.Equal(t, "valentine", backwards.themeOn("2029-02-14", false), "the order of the rows decides")
	require.Equal(t, "reunification", backwards.themeOn("2034-04-28", false), "the order of the rows decides")
	require.Equal(t, "hung-kings", backwards.themeOn("2034-04-27", false))
}

func TestThemeClashes(t *testing.T) {
	require.Empty(t, themeClashes(seasonalThemes, "2027-03-01"), "Tet and Valentine's Day meet in 2029 only")
	require.Equal(t, []themeClash{{Rows: [2]int{1, 2}, From: "2029-02-13", Until: "2029-02-14"}}, themeClashes(seasonalThemes, "2028-03-01"))
	require.Equal(t, "2029-02-14", themeClashes(seasonalThemes, "2029-02-14")[0].From, "days that are over do not count")
	require.Empty(t, themeClashes(seasonalThemes, "2029-02-15"))

	rows := []themeSchedule{
		{Theme: "noel", Start: "12-20", End: "01-05", Yearly: true},
		{Theme: "noel", Start: "nonsense", End: "12-31"},
		{Theme: "tet", Start: "2026-12-31", End: "2027-12-20"},
	}
	require.Equal(t, []themeClash{
		{Rows: [2]int{1, 3}, From: "2026-12-31", Until: "2027-01-05"},
		{Rows: [2]int{1, 3}, From: "2027-12-20", Until: "2027-12-20"},
	}, themeClashes(rows, "2026-12-29"))
}

func TestThemePreview(t *testing.T) {
	const today = "2026-12-29"
	for _, tc := range []struct {
		name string
		row  themeSchedule
		want themePreview
	}{
		{"lunar, yearly", themeSchedule{Theme: "tet", Start: "12-16", End: "01-07", Yearly: true, Lunar: true}, themePreview{
			From: "2027-01-23", Until: "2027-02-12", Dated: themeDays{"2026-12-16", "2027-01-07"}, Switched: themeDays{"01-23", "02-12"}}},
		{"solar, yearly", themeSchedule{Theme: "tet", Start: "01-23", End: "02-12", Yearly: true}, themePreview{
			From: "2027-01-23", Until: "2027-02-12", Dated: themeDays{"2027-01-23", "2027-02-12"}, Switched: themeDays{"12-16", "01-07"}}},
		{"solar, once and over", themeSchedule{Theme: "tet", Start: "2026-02-17", End: "2026-02-17"}, themePreview{
			From: "2026-02-17", Until: "2026-02-17", Dated: themeDays{"2026-02-17", "2026-02-17"}, Switched: themeDays{"2026-01-01", "2026-01-01"}}},
		{"lunar, once", themeSchedule{Theme: "tet", Start: "2027-01-01", End: "2027-01-01", Lunar: true}, themePreview{
			From: "2027-02-06", Until: "2027-02-06", Dated: themeDays{"2027-01-01", "2027-01-01"}, Switched: themeDays{"2027-02-06", "2027-02-06"}}},
		{"in a leap month, taken as the regular one", themeSchedule{Theme: "noel", Start: "2028-06-27", End: "2028-06-27"}, themePreview{
			From: "2028-06-27", Until: "2028-06-27", Dated: themeDays{"2028-06-27", "2028-06-27"}, Switched: themeDays{"2028-05-05", "2028-05-05"}}},
		{"from a month into its leap month", themeSchedule{Theme: "noel", Start: "06-20", End: "06-25", Yearly: true}, themePreview{
			From: "2028-06-20", Until: "2028-06-25", Dated: themeDays{"2028-06-20", "2028-06-25"}, Switched: themeDays{"05-28", "05-30"}}},
		{"before the lunar table", themeSchedule{Theme: "noel", Start: "2000-01-01", End: "2000-01-02"}, themePreview{
			From: "2000-01-01", Until: "2000-01-02", Dated: themeDays{"2000-01-01", "2000-01-02"}}},
		{"refused", themeSchedule{Theme: "tet", Start: "13-01", End: "13-02", Yearly: true, Lunar: true}, themePreview{Code: "date"}},
	} {
		day := today
		if tc.want.From == "2028-06-20" {
			day = "2028-01-01"
		}
		require.Equal(t, tc.want, tc.row.preview(day), tc.name)
	}
}

// A schedule saved before the lunar switch goes on as it did.
func TestOldSchedule(t *testing.T) {
	cfg := parseSiteTheme(`{"mode":"schedule","theme":"default","schedule":[
		{"theme":"valentine","start":"2027-02-13","end":"2027-02-14","yearly":true},
		{"theme":"reunification","start":"2027-04-28","end":"2027-05-01","yearly":true},
		{"theme":"noel","start":"2027-12-15","end":"2027-12-26","yearly":true},
		{"theme":"mid-autumn","start":"2027-09-10","end":"2027-09-15","yearly":true},
		{"theme":"hung-kings","start":"2028-04-02","end":"2028-04-04","yearly":true},
		{"theme":"tet","start":"2027-01-23","end":"2027-02-12","yearly":true},
		{"theme":"tet","start":"2026-02-10","end":"2026-02-20","yearly":false}]}`)
	require.Equal(t, []themeSchedule{
		{Theme: "tet", Start: "2026-12-16", End: "2027-01-07", Yearly: true, Lunar: true},
		{Theme: "tet", Start: "2026-02-10", End: "2026-02-20"},
		{Theme: "valentine", Start: "2027-02-13", End: "2027-02-14", Yearly: true},
		{Theme: "hung-kings", Start: "2028-03-08", End: "2028-03-10", Yearly: true, Lunar: true},
		{Theme: "reunification", Start: "2027-04-28", End: "2027-05-01", Yearly: true},
		{Theme: "noel", Start: "2027-12-15", End: "2027-12-26", Yearly: true},
		{Theme: "mid-autumn", Start: "2027-08-10", End: "2027-08-15", Yearly: true, Lunar: true},
	}, cfg.Schedule)
	for day, want := range map[string]string{
		"2027-01-22": "default", "2027-01-23": "tet", "2027-02-12": "tet", "2029-02-14": "tet",
		"2027-04-15": "default", "2028-04-03": "hung-kings", "2027-09-10": "mid-autumn", "2027-09-16": "default",
	} {
		require.Equal(t, want, cfg.themeOn(day, false), day)
	}

	// Rows that say which calendar they use stay as they are, in their order.
	saved := `{"mode":"schedule","theme":"default","english":[],"schedule":[` +
		`{"theme":"valentine","start":"02-13","end":"02-14","yearly":true,"lunar":false},` +
		`{"theme":"tet","start":"02-01","end":"02-07","yearly":true,"lunar":false}]}`
	raw, err := json.Marshal(parseSiteTheme(saved))
	require.NoError(t, err)
	require.JSONEq(t, saved, string(raw))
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

	require.Nil(t, withRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2026-12-31", End: "2027-01-02"}).validate(), "rows may share days")
	require.Nil(t, withRow(siteThemeFixture(), themeSchedule{Theme: "hung-kings", Start: "04-01", End: "04-05", Yearly: true, Lunar: true}).validate(),
		"a lunar row need not hold the festival")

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
		{"no year", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "12-20", End: "12-24"}), "date", []int{1}},
		{"one year missing", firstRow(siteThemeFixture(), themeSchedule{Theme: "noel", Start: "2026-12-20", End: "12-24", Yearly: true}), "date", []int{1}},
		{"no lunar 31", firstRow(siteThemeFixture(), themeSchedule{Theme: "tet", Start: "03-31", End: "04-01", Yearly: true, Lunar: true}), "date", []int{1}},
		{"no lunar month 13", firstRow(siteThemeFixture(), themeSchedule{Theme: "tet", Start: "12-20", End: "13-01", Yearly: true, Lunar: true}), "date", []int{1}},
		{"lunar year 2100", firstRow(siteThemeFixture(), themeSchedule{Theme: "tet", Start: "2100-01-01", End: "2100-01-02", Lunar: true}), "date", []int{1}},
		{"lunar end before start", firstRow(siteThemeFixture(), themeSchedule{Theme: "tet", Start: "2027-02-01", End: "2027-01-01", Lunar: true}), "order", []int{1}},
		{"a lunar year, once", firstRow(siteThemeFixture(), themeSchedule{Theme: "tet", Start: "2027-01-01", End: "2028-01-01", Lunar: true}), "too_long", []int{1}},
		{"unknown theme for English", siteThemeConfig{Mode: "schedule", Theme: "default", English: []string{"noel", "easter"}}, "invalid", nil},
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
