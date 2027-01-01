package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/lunar"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/miscconfig"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// The seasonal look of the whole site, set by admins on the Site Theme page.
const siteThemeKey = "site_theme"

const (
	siteModeSchedule = "schedule"
	siteModeManual   = "manual"
	siteThemeDefault = "default"
)

// seasonalThemes are the themed looks (SEASONS in claoj-web/src/lib/season.ts) in
// calendar order, each with the yearly days suggested to admins. "default" is the
// normal look: it may be picked by hand but never appears in a schedule row.
var seasonalThemes = []themeSchedule{
	{Theme: "tet", Start: "12-16", End: "01-07", Yearly: true, Lunar: true},
	{Theme: "valentine", Start: "02-13", End: "02-14", Yearly: true},               // 14/2
	{Theme: "women-day", Start: "03-06", End: "03-08", Yearly: true},               // 8/3 International Women's Day
	{Theme: "hung-kings", Start: "03-08", End: "03-10", Yearly: true, Lunar: true}, // 10/3 of the lunar year
	{Theme: "reunification", Start: "04-28", End: "05-01", Yearly: true},           // 30/4 Reunification Day, and 1/5
	{Theme: "birthday", Start: "06-20", End: "06-22", Yearly: true},                // 22/6 the site's birthday
	{Theme: "martyrs-day", Start: "07-25", End: "07-27", Yearly: true},             // 27/7 War Invalids and Martyrs Day
	{Theme: "independence", Start: "08-31", End: "09-02", Yearly: true},            // 2/9 Independence Day
	{Theme: "mid-autumn", Start: "08-10", End: "08-15", Yearly: true, Lunar: true}, // 15/8 of the lunar year
	{Theme: "vn-women-day", Start: "10-18", End: "10-20", Yearly: true},            // 20/10 Vietnamese Women's Day
	{Theme: "halloween", Start: "10-25", End: "10-31", Yearly: true},               // 31/10
	{Theme: "teacher-day", Start: "11-18", End: "11-20", Yearly: true},             // 20/11 Vietnamese Teachers' Day
	{Theme: "culture-day", Start: "11-22", End: "11-24", Yearly: true},             // 24/11 Vietnam Culture Day
	{Theme: "noel", Start: "12-15", End: "12-26", Yearly: true},
}

// usualEnglishThemes are shown to people who use the site in English until an admin
// says otherwise; the rest are Vietnamese occasions.
var usualEnglishThemes = []string{"valentine", "women-day", "birthday", "halloween", "noel"}

// siteYearLow and siteYearHigh are the years a date may name, those of the lunar table. Browser date inputs do accept a
// mistyped year such as 0026, so the bounds refuse it instead of reading it.
const siteYearLow, siteYearHigh = lunar.FirstYear, lunar.LastYear

// maxScheduleRows is how many rows a request may carry; the preview compares every two.
const maxScheduleRows = 100

// themeSchedule is one booked run of a theme. Start and End are its first and last day,
// in Vietnam time, as YYYY-MM-DD of the solar or, with Lunar, the Vietnamese lunar
// calendar. Yearly repeats them every year of that calendar, from that run on; written
// MM-DD, without a year, they are on in every year.
type themeSchedule struct {
	Theme  string `json:"theme"`
	Start  string `json:"start"`
	End    string `json:"end"`
	Yearly bool   `json:"yearly"`
	Lunar  bool   `json:"lunar"`
}

// siteThemeConfig is the value of the site_theme row.
type siteThemeConfig struct {
	Mode     string          `json:"mode"`     // "schedule" or "manual"
	Theme    string          `json:"theme"`    // used in manual mode
	Schedule []themeSchedule `json:"schedule"` // used in schedule mode; of the rows on one day, the first shows
	// English names the themes shown to people who use the site in English and did
	// not ask for Vietnamese occasions. nil = never chosen.
	English []string `json:"english"`
	// Greetings are the texts that differ from defaultGreetings.
	Greetings customGreetings `json:"greetings,omitempty"`

	greetingsGiven bool            // whether the JSON had any, changed or not
	greetingsError *siteThemeError // what of them may not be saved
}

// UnmarshalJSON also reads the rows of before the lunar switch, which have no "lunar".
// Yearly Tet, Gio To and Trung Thu rows followed the lunar calendar by themselves then,
// and Tet and Gio To took the place of Valentine's Day and 30/4 whatever the order was.
func (c *siteThemeConfig) UnmarshalJSON(raw []byte) error {
	type plain siteThemeConfig
	var in struct {
		plain
		Schedule []struct {
			themeSchedule
			Lunar *bool `json:"lunar"`
		} `json:"schedule"`
		// Read apart, so that a damaged one does not cost the schedule.
		Greetings json.RawMessage `json:"greetings"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		return err
	}
	*c = siteThemeConfig(in.plain)
	if len(in.Greetings) > 0 && string(in.Greetings) != "null" {
		c.greetingsGiven = true
		c.Greetings, c.greetingsError = readGreetings(in.Greetings)
	}
	if in.Schedule == nil {
		return nil
	}
	c.Schedule = make([]themeSchedule, 0, len(in.Schedule))
	old := false
	for _, row := range in.Schedule {
		s := row.themeSchedule
		if row.Lunar != nil {
			s.Lunar = *row.Lunar
		} else {
			old = true
			if s.Yearly && siteThemeLunar(s.Theme) {
				if days, ok := lunarDays(s.Start, s.End); ok {
					s.Start, s.End, s.Lunar = days.Start, days.End, true
				}
			}
		}
		c.Schedule = append(c.Schedule, s)
	}
	if old {
		c.moveAbove("tet", "valentine")
		c.moveAbove("hung-kings", "reunification")
	}
	return nil
}

// moveAbove puts every row of theme that comes after a row of other right before it.
func (c *siteThemeConfig) moveAbove(theme, other string) {
	first := slices.IndexFunc(c.Schedule, func(s themeSchedule) bool { return s.Theme == other })
	if first < 0 {
		return
	}
	var moved, rest []themeSchedule
	for _, s := range c.Schedule[first:] {
		if s.Theme == theme {
			moved = append(moved, s)
		} else {
			rest = append(rest, s)
		}
	}
	c.Schedule = slices.Concat(c.Schedule[:first], moved, rest)
}

// siteThemeError is a config an admin may not save; Rows are 1-based.
type siteThemeError struct {
	Code string // "invalid", "theme", "date", "order", "too_long", "greeting"
	Rows []int
	// Theme and Language of a refused greeting.
	Theme, Language string
}

// siteThemeRefused is the body of a refused save: the sentence the admin page
// shows, the code it branches on and the rows that caused it (empty, never null).
func siteThemeRefused(err *siteThemeError) gin.H {
	rows := err.Rows
	if rows == nil {
		rows = []int{}
	}
	numbered := make([]string, len(rows))
	for i, row := range rows {
		numbered[i] = strconv.Itoa(row)
	}
	body := apiUserError(siteThemeMessage(err.Code, strings.Join(numbered, ", ")))
	body["code"] = err.Code
	body["rows"] = rows
	if err.Code == "greeting" {
		body["theme"], body["language"] = err.Theme, err.Language
	}
	return body
}

// siteThemeMessage is the sentence the admin page shows. rows names the rows that
// caused the problem, and is empty when the problem is the config as a whole.
func siteThemeMessage(code, rows string) string {
	switch code {
	case "theme":
		return "schedule rows " + rows + " carry an unknown theme"
	case "date":
		return "schedule rows " + rows + " are not days of a year between " + strconv.Itoa(siteYearLow) +
			" and " + strconv.Itoa(siteYearHigh)
	case "order":
		return "schedule rows " + rows + " end before they start"
	case "too_long":
		return "schedule rows " + rows + " last a year or longer"
	case "greeting":
		return "a greeting is one line of at most " + strconv.Itoa(maxGreetingLength) + " characters"
	default:
		return "the site theme mode, theme, schedule or greetings are not valid"
	}
}

// siteToday is the day of now in Vietnam time.
func siteToday(now time.Time) string {
	return now.In(statsZone).Format(time.DateOnly)
}

// siteDay parses a YYYY-MM-DD day, or the zero time when it is not one.
func siteDay(day string) time.Time {
	d, _ := time.Parse(time.DateOnly, day)
	return d
}

// lunarDays are the days of a solar run in the lunar calendar, as a schedule row holds
// them. It is false when the lunar table does not have them.
func lunarDays(from, until string) (themeDays, bool) {
	start, okStart := lunar.FromSolar(siteDay(from))
	end, okEnd := lunar.FromSolar(siteDay(until))
	if !okStart || !okEnd {
		return themeDays{}, false
	}
	// A run from a month into its leap month, such as 28/5 to 3/5, would read as almost a
	// year. Rows know regular months only, so it ends with the regular one.
	if start.Year == end.Year && start.Month == end.Month && end.Day < start.Day {
		end.Day = 30
	}
	return themeDays{themeDay(start).String(), themeDay(end).String()}, true
}

// themeDay is the Start or End of a row; year is 0 when it has none.
type themeDay struct{ Year, Month, Day int }

var themeDayFormat = regexp.MustCompile(`^(?:(\d{4})-)?(\d{2})-(\d{2})$`)

func parseThemeDay(raw string) (themeDay, bool) {
	parts := themeDayFormat.FindStringSubmatch(raw)
	if parts == nil {
		return themeDay{}, false
	}
	year, _ := strconv.Atoi(parts[1])
	month, _ := strconv.Atoi(parts[2])
	day, _ := strconv.Atoi(parts[3])
	return themeDay{year, month, day}, parts[1] != "0000"
}

func (d themeDay) String() string {
	if d.Year == 0 {
		return fmt.Sprintf("%02d-%02d", d.Month, d.Day)
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// before compares the places in a year of d and other.
func (d themeDay) before(other themeDay) bool {
	return d.Month < other.Month || d.Month == other.Month && d.Day < other.Day
}

// exists reports whether d is a real day of its calendar and names an accepted year, or none.
func (d themeDay) exists(isLunar bool) bool {
	if d.Year != 0 && (d.Year < siteYearLow || d.Year > siteYearHigh) {
		return false
	}
	if isLunar {
		return d.Month >= 1 && d.Month <= 12 && d.Day >= 1 && d.Day <= 30
	}
	year := d.Year
	if year == 0 {
		year = 2000 // a leap year: 29/02 is a day
	}
	at := time.Date(year, time.Month(d.Month), d.Day, 0, 0, 0, 0, time.UTC)
	return int(at.Month()) == d.Month && at.Day() == d.Day
}

// themeSpan is a row that passed check, ready to work out its runs.
type themeSpan struct {
	start, end    themeDay
	years         int // from the start to the end of a run: 1 when it goes over a new year
	yearly, lunar bool
}

// check is "" and the span of s, or the code of what is wrong with s.
func (s themeSchedule) check() (themeSpan, string) {
	if !siteThemeKnown(s.Theme) {
		return themeSpan{}, "theme"
	}
	start, okStart := parseThemeDay(s.Start)
	end, okEnd := parseThemeDay(s.End)
	if !okStart || !okEnd || !start.exists(s.Lunar) || !end.exists(s.Lunar) ||
		(start.Year == 0) != (end.Year == 0) || start.Year == 0 && !s.Yearly {
		return themeSpan{}, "date"
	}
	span := themeSpan{start: start, end: end, years: end.Year - start.Year, yearly: s.Yearly, lunar: s.Lunar}
	switch {
	case start.Year == 0:
		if end.before(start) {
			span.years = 1
		}
	case span.years < 0 || span.years == 0 && end.before(start):
		return themeSpan{}, "order"
	case (s.Yearly || s.Lunar) && (span.years > 1 || span.years == 1 && !end.before(start)):
		return themeSpan{}, "too_long"
	}
	return span, ""
}

// themeRun is one run in solar days. Year is the one it ends in, in its row's calendar.
type themeRun struct {
	year        int
	from, until string // YYYY-MM-DD
}

// in is the run that ends in year. It is false when that year has none.
func (s themeSpan) in(year int) (themeRun, bool) {
	var from, until time.Time
	if s.lunar {
		// A festival is in the regular month, never the leap one. A run that begins in an
		// earlier month begins on the last such day before its end, so that it does not
		// last a month longer when a leap month lies between.
		var okFrom, okUntil bool
		from, okFrom = lunar.Date{Year: year - s.years, Month: s.start.Month, Day: s.start.Day}.Solar(s.years > 0 || s.start.Month != s.end.Month)
		until, okUntil = lunar.Date{Year: year, Month: s.end.Month, Day: s.end.Day}.Solar(false)
		if !okFrom || !okUntil {
			return themeRun{}, false
		}
	} else {
		// Without a 29 February, a start moves to 1 March and an end to the 28th.
		from = time.Date(year-s.years, time.Month(s.start.Month), s.start.Day, 0, 0, 0, 0, time.UTC)
		until = time.Date(year, time.Month(s.end.Month), s.end.Day, 0, 0, 0, 0, time.UTC)
		if until.Day() != s.end.Day {
			until = until.AddDate(0, 0, -1)
		}
	}
	if until.Before(from) {
		return themeRun{}, false
	}
	return themeRun{year, from.Format(time.DateOnly), until.Format(time.DateOnly)}, true
}

// next is the run that holds day, or else the next one. It is false when none is left.
func (s themeSpan) next(day string) (themeRun, bool) {
	if !s.yearly {
		run, ok := s.in(s.end.Year)
		return run, ok && day <= run.until
	}
	year, _ := strconv.Atoi(day[:4])
	if s.lunar {
		year-- // the lunar year begins later
	}
	year = max(year, s.end.Year)
	// Two 29 Februaries are at most 8 years apart; a lunar row ends with the table.
	for last := year + 9; year <= last; year++ {
		if run, ok := s.in(year); ok && day <= run.until {
			return run, true
		}
	}
	return themeRun{}, false
}

// occurrence is the run of s that holds day, or else its next one. Both are empty when
// none is left or s may not be saved.
func (s themeSchedule) occurrence(day string) (from, until string) {
	span, code := s.check()
	if code != "" {
		return "", ""
	}
	run, ok := span.next(day)
	if !ok {
		return "", ""
	}
	return run.from, run.until
}

// validate is nil when the config may be saved, and otherwise names the first
// problem and the rows that caused it.
func (c siteThemeConfig) validate() *siteThemeError {
	if c.Mode != siteModeSchedule && c.Mode != siteModeManual {
		return &siteThemeError{Code: "invalid"}
	}
	// GET answers `theme` in both modes and the admin page only knows these names,
	// so an unknown one is refused whatever the mode is.
	if c.Theme != siteThemeDefault && !siteThemeKnown(c.Theme) {
		return &siteThemeError{Code: "invalid"}
	}
	for _, name := range c.English {
		if !siteThemeKnown(name) {
			return &siteThemeError{Code: "invalid"}
		}
	}
	for i, s := range c.Schedule {
		if _, code := s.check(); code != "" {
			return &siteThemeError{Code: code, Rows: []int{i + 1}}
		}
	}
	return nil
}

// themeOn is the theme of the site on day, and "default" when no schedule runs.
// With english, it is the one for people who use the site in English and did not
// ask for Vietnamese occasions: a theme hidden from them does not hide another.
func (c siteThemeConfig) themeOn(day string, english bool) string {
	hidden := func(theme string) bool { return english && !slices.Contains(c.English, theme) }
	if c.Mode == siteModeManual {
		if hidden(c.Theme) {
			return siteThemeDefault
		}
		return c.Theme
	}
	for _, s := range c.Schedule {
		if hidden(s.Theme) {
			continue
		}
		if from, _ := s.occurrence(day); from != "" && from <= day {
			return s.Theme
		}
	}
	return siteThemeDefault
}

// englishThemes is chosen once each and in calendar order, or the usual ones when
// nobody has chosen yet.
func englishThemes(chosen []string) []string {
	if chosen == nil {
		chosen = usualEnglishThemes
	}
	themes := []string{}
	for _, known := range seasonalThemes {
		if slices.Contains(chosen, known.Theme) {
			themes = append(themes, known.Theme)
		}
	}
	return themes
}

// parseSiteTheme reads the stored value. A plain theme name, the old
// format, means that look was picked by hand; anything unreadable or refused reads as a
// schedule with nothing in it.
func parseSiteTheme(raw string) siteThemeConfig {
	empty := siteThemeConfig{Mode: siteModeSchedule, Theme: siteThemeDefault, Schedule: []themeSchedule{}, English: englishThemes(nil)}
	if v := strings.ToLower(strings.TrimSpace(raw)); siteThemeKnown(v) {
		return siteThemeConfig{Mode: siteModeManual, Theme: v, Schedule: []themeSchedule{}, English: englishThemes(nil)}
	}
	var cfg siteThemeConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return empty
	}
	if cfg.Theme == "" {
		cfg.Theme = siteThemeDefault
	}
	if cfg.validate() != nil {
		return empty
	}
	if cfg.Schedule == nil {
		cfg.Schedule = []themeSchedule{}
	}
	cfg.English = englishThemes(cfg.English)
	return cfg
}

// loadSiteTheme reads the site_theme row, the lowest id when there are several.
// Having no row is not an error.
func loadSiteTheme() (siteThemeConfig, error) {
	var row models.MiscConfig
	err := db.DB.Where("`key` = ?", siteThemeKey).Order("id").Limit(1).Find(&row).Error
	return parseSiteTheme(row.Value), err
}

// siteThemeKnown reports whether name is one of the seasonal themes.
func siteThemeKnown(name string) bool {
	for _, known := range seasonalThemes {
		if name == known.Theme {
			return true
		}
	}
	return false
}

// siteThemeLunar reports whether the festival of a theme is a day of the lunar calendar.
func siteThemeLunar(name string) bool {
	return slices.ContainsFunc(seasonalThemes, func(s themeSchedule) bool { return s.Theme == name && s.Lunar })
}

// SiteTheme - GET /api/site-theme (public): one of seasonalThemes or "default", worked
// out for today in Vietnam time. english_theme is the same for people who use the
// site in English and did not ask for Vietnamese occasions. greetings has those of the two.
// A missing row, a value the site cannot read or a database error reads as "default".
func SiteTheme(c *gin.Context) {
	theme, english := siteThemeDefault, siteThemeDefault
	greetings := map[string]themeGreeting{}
	if cfg, err := loadSiteTheme(); err == nil {
		today := siteToday(time.Now())
		theme, english = cfg.themeOn(today, false), cfg.themeOn(today, true)
		for _, shown := range []string{theme, english} {
			if shown != siteThemeDefault {
				greetings[shown] = cfg.Greetings.of(shown)
			}
		}
	}
	c.JSON(http.StatusOK, gin.H{"theme": theme, "english_theme": english, "greetings": greetings})
}

// siteThemeAnswer is the JSON both admin endpoints answer with: the stored
// config, the day it is read for, the theme that day is in, and every row with the
// run of days that holds today, or else its next one (both empty when none is left).
// suggested has the usual days of each theme, in calendar order.
func siteThemeAnswer(cfg siteThemeConfig, now time.Time) gin.H {
	today := siteToday(now)
	rows := make([]gin.H, 0, len(cfg.Schedule))
	for _, row := range cfg.Schedule {
		from, until := row.occurrence(today)
		rows = append(rows, gin.H{"theme": row.Theme, "start": row.Start, "end": row.End,
			"yearly": row.Yearly, "lunar": row.Lunar, "from": from, "until": until})
	}
	suggested := make([]gin.H, 0, len(seasonalThemes))
	for _, usual := range seasonalThemes {
		suggested = append(suggested, gin.H{"theme": usual.Theme, "start": usual.Start, "end": usual.End, "lunar": usual.Lunar})
	}
	return gin.H{"mode": cfg.Mode, "theme": cfg.Theme, "today": today,
		"active": cfg.themeOn(today, false), "schedule": rows, "suggested": suggested, "english": cfg.English,
		"greetings": cfg.Greetings.all(), "default_greetings": customGreetings(nil).all(),
		"greeting_max": maxGreetingLength, "lunar_last_year": lunar.LastYear}
}

// themeDays are the first and last day of a run as a schedule row holds them.
type themeDays struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// themePreview is what an unsaved row comes to.
type themePreview struct {
	Code     string    `json:"code"` // why it may not be saved, or empty; the rest is then empty
	From     string    `json:"from"` // solar days of the current or next run, or of the only one
	Until    string    `json:"until"`
	Dated    themeDays `json:"dated"`    // that run with its years, in the calendar of the row
	Switched themeDays `json:"switched"` // that run in the other calendar, for the row to change to
}

// themeClash is two rows (1-based, the one that goes first is first) and days they share.
type themeClash struct {
	Rows  [2]int `json:"rows"`
	From  string `json:"from"`
	Until string `json:"until"`
}

// preview works out s for the admin page.
func (s themeSchedule) preview(today string) themePreview {
	span, code := s.check()
	if code != "" {
		return themePreview{Code: code}
	}
	run, ok := span.next(today)
	if !s.Yearly {
		run, ok = span.in(span.end.Year) // also when it is over
	}
	if !ok {
		return themePreview{}
	}
	p := themePreview{From: run.from, Until: run.until}
	solar := themeDays{run.from, run.until}
	if s.Lunar {
		start, end := span.start, span.end
		start.Year, end.Year = run.year-span.years, run.year
		p.Dated, p.Switched = themeDays{start.String(), end.String()}, solar
	} else {
		p.Dated = solar
		p.Switched, _ = lunarDays(run.from, run.until)
	}
	if s.Yearly && p.Switched.Start != "" {
		p.Switched.Start, p.Switched.End = p.Switched.Start[5:], p.Switched.End[5:]
	}
	return p
}

// themeClashes are the days that two rows share from today through 12 months.
func themeClashes(rows []themeSchedule, today string) []themeClash {
	last := siteDay(today).AddDate(1, 0, 0).Format(time.DateOnly)
	runs := make([][]themeRun, len(rows))
	for i, row := range rows {
		span, code := row.check()
		if code != "" {
			continue
		}
		for day := today; day <= last; {
			run, ok := span.next(day)
			if !ok || run.from > last {
				break
			}
			runs[i] = append(runs[i], run)
			day = siteDay(run.until).AddDate(0, 0, 1).Format(time.DateOnly)
		}
	}
	clashes := []themeClash{}
	for i := range runs {
		for j := i + 1; j < len(runs); j++ {
			for _, a := range runs[i] {
				for _, b := range runs[j] {
					if from, until := max(a.from, b.from, today), min(a.until, b.until, last); from <= until {
						clashes = append(clashes, themeClash{Rows: [2]int{i + 1, j + 1}, From: from, Until: until})
					}
				}
			}
		}
	}
	return clashes
}

// AdminSiteThemePreview - POST /api/admin/site-theme/preview: what unsaved rows come to,
// so that the page has no calendar of its own. It stores nothing.
func AdminSiteThemePreview(c *gin.Context) {
	var cfg siteThemeConfig
	if err := c.ShouldBindJSON(&cfg); err != nil || cfg.Schedule == nil || len(cfg.Schedule) > maxScheduleRows {
		c.JSON(http.StatusBadRequest, siteThemeRefused(&siteThemeError{Code: "invalid"}))
		return
	}
	today := siteToday(time.Now())
	rows := make([]themePreview, 0, len(cfg.Schedule))
	for _, row := range cfg.Schedule {
		rows = append(rows, row.preview(today))
	}
	c.JSON(http.StatusOK, gin.H{"rows": rows, "clashes": themeClashes(cfg.Schedule, today)})
}

// AdminSiteThemeGet - GET /api/admin/site-theme
func AdminSiteThemeGet(c *gin.Context) {
	cfg, err := loadSiteTheme()
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, siteThemeAnswer(cfg, time.Now()))
}

// AdminSiteThemeUpdate - PUT /api/admin/site-theme. Nothing is stored when the
// config is refused.
func AdminSiteThemeUpdate(c *gin.Context) {
	var cfg siteThemeConfig
	if err := c.ShouldBindJSON(&cfg); err != nil {
		c.JSON(http.StatusBadRequest, siteThemeRefused(&siteThemeError{Code: "invalid"}))
		return
	}
	if cfg.Schedule == nil || len(cfg.Schedule) > maxScheduleRows {
		c.JSON(http.StatusBadRequest, siteThemeRefused(&siteThemeError{Code: "invalid"}))
		return
	}
	if cfg.Theme == "" {
		cfg.Theme = siteThemeDefault
	}
	if err := cfg.validate(); err != nil {
		c.JSON(http.StatusBadRequest, siteThemeRefused(err))
		return
	}
	if cfg.greetingsError != nil {
		c.JSON(http.StatusBadRequest, siteThemeRefused(cfg.greetingsError))
		return
	}
	if cfg.English == nil || !cfg.greetingsGiven { // a page from before these existed
		stored, err := loadSiteTheme()
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		if cfg.English == nil {
			cfg.English = stored.English
		}
		if !cfg.greetingsGiven {
			cfg.Greetings = stored.Greetings
		}
	}
	cfg.English = englishThemes(cfg.English)
	raw, _ := json.Marshal(cfg)
	if err := db.InTx(db.DB, func(tx *gorm.DB) error {
		return miscconfig.Set(tx, siteThemeKey, string(raw))
	}); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, siteThemeAnswer(cfg, time.Now()))
}
