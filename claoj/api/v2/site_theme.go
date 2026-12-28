package v2

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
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
	{Theme: themeTet, Start: "2027-01-23", End: "2027-02-12", Yearly: true},
	{Theme: themeValentine, Start: "2027-02-13", End: "2027-02-14", Yearly: true},  // 14/2
	{Theme: "women-day", Start: "2027-03-06", End: "2027-03-08", Yearly: true},     // 8/3 International Women's Day
	{Theme: "reunification", Start: "2027-04-28", End: "2027-05-01", Yearly: true}, // 30/4 Reunification Day, and 1/5
	{Theme: "birthday", Start: "2027-06-20", End: "2027-06-22", Yearly: true},      // 22/6 the site's birthday
	{Theme: "independence", Start: "2027-08-31", End: "2027-09-02", Yearly: true},  // 2/9 Independence Day
	{Theme: "vn-women-day", Start: "2027-10-18", End: "2027-10-20", Yearly: true},  // 20/10 Vietnamese Women's Day
	{Theme: "halloween", Start: "2027-10-25", End: "2027-10-31", Yearly: true},     // 31/10
	{Theme: "teacher-day", Start: "2027-11-18", End: "2027-11-20", Yearly: true},   // 20/11 Vietnamese Teachers' Day
	{Theme: "culture-day", Start: "2027-11-22", End: "2027-11-24", Yearly: true},   // 24/11 Vietnam Culture Day
	{Theme: "noel", Start: "2027-12-15", End: "2027-12-26", Yearly: true},
}

const (
	themeTet       = "tet"
	themeValentine = "valentine"
)

// tetDays is the first day of the lunar year, by the Vietnamese calendar (UTC+7),
// which is a day before the Chinese one in 2030. A yearly Tet ends with the last
// of them.
var tetDays = []string{
	"2027-02-06", "2028-01-26", "2029-02-13", "2030-02-02", "2031-01-23", "2032-02-11", "2033-01-31",
	"2034-02-19", "2035-02-08", "2036-01-28", "2037-02-15", "2038-02-04", "2039-01-24", "2040-02-12",
}

// maxTetOffset is how many days a yearly Tet may reach before and after its first day.
const maxTetOffset = 30

// siteYearLow and siteYearHigh are the years a date may name. Browser date inputs do accept a
// mistyped year such as 0026, so the bounds refuse it instead of reading it.
const siteYearLow, siteYearHigh = 2000, 2099

// themeSchedule is one booked run of a theme. Start and End are YYYY-MM-DD days
// in Vietnam time, both included; Yearly repeats them on the same dates every year,
// or for Tet as many days before and after the lunar new year.
type themeSchedule struct {
	Theme  string `json:"theme"`
	Start  string `json:"start"`
	End    string `json:"end"`
	Yearly bool   `json:"yearly"`
}

// siteThemeConfig is the value of the site_theme row.
type siteThemeConfig struct {
	Mode     string          `json:"mode"`     // "schedule" or "manual"
	Theme    string          `json:"theme"`    // used in manual mode
	Schedule []themeSchedule `json:"schedule"` // used in schedule mode
}

// siteThemeError is a config an admin may not save; Rows are 1-based.
type siteThemeError struct {
	Code string // "invalid", "theme", "date", "order", "tet", "too_long", "overlap"
	Rows []int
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
	case "tet":
		return "schedule rows " + rows + " repeat Tet without holding its first day (" + tetDays[0][:4] + " to " +
			tetDays[len(tetDays)-1][:4] + "), or reach more than " + strconv.Itoa(maxTetOffset) + " days from it"
	case "too_long":
		return "schedule rows " + rows + " repeat for longer than a year"
	case "overlap":
		return "schedule rows " + rows + " share a day"
	default:
		return "the site theme mode, theme or schedule is not valid"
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

// siteDayValid reports whether day is a real day inside the accepted years.
func siteDayValid(day string) bool {
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return false
	}
	return d.Year() >= siteYearLow && d.Year() <= siteYearHigh
}

// lunar reports whether s follows the lunar calendar.
func (s themeSchedule) lunar() bool {
	return s.Yearly && s.Theme == themeTet
}

// tetIndex is the place in tetDays of the first day of Tet s holds, or -1 when it
// holds none or reaches too far from it.
func (s themeSchedule) tetIndex() int {
	for i, tet := range tetDays {
		first := siteDay(tet)
		if s.Start <= tet && tet <= s.End && !siteDay(s.Start).Before(first.AddDate(0, 0, -maxTetOffset)) &&
			!siteDay(s.End).After(first.AddDate(0, 0, maxTetOffset)) {
			return i
		}
	}
	return -1
}

// lunarOccurrence is occurrence for a yearly Tet: the same days counted from the
// first day of each lunar year.
func (s themeSchedule) lunarOccurrence(day string) (from, until string) {
	i := s.tetIndex()
	if i < 0 {
		return "", ""
	}
	before := siteDay(s.Start).Sub(siteDay(tetDays[i]))
	after := siteDay(s.End).Sub(siteDay(tetDays[i]))
	for _, tet := range tetDays[i:] {
		until = siteDay(tet).Add(after).Format(time.DateOnly)
		if day <= until {
			return siteDay(tet).Add(before).Format(time.DateOnly), until
		}
	}
	return "", ""
}

// occurrence is the run of s that holds day, or else its next one. Both are
// empty when none is left.
func (s themeSchedule) occurrence(day string) (from, until string) {
	if !s.Yearly {
		if day > s.End {
			return "", ""
		}
		return s.Start, s.End
	}
	if s.lunar() {
		return s.lunarOccurrence(day)
	}
	start, _ := time.Parse(time.DateOnly, s.Start)
	end, _ := time.Parse(time.DateOnly, s.End)
	year, _ := strconv.Atoi(day[:4])
	for shift := max(0, year-end.Year()); ; shift++ {
		// Without a 29 February, a start moves to 1 March and an end to the 28th.
		f := time.Date(start.Year()+shift, start.Month(), start.Day(), 0, 0, 0, 0, time.UTC)
		u := time.Date(end.Year()+shift, end.Month(), end.Day(), 0, 0, 0, 0, time.UTC)
		if u.Day() != end.Day() {
			u = u.AddDate(0, 0, -1)
		}
		from, until = f.Format(time.DateOnly), u.Format(time.DateOnly)
		if from <= until && day <= until {
			return from, until
		}
	}
}

// schedulesOverlap reports whether a and b share a day, counting the later years
// of a yearly schedule.
func schedulesOverlap(a, b themeSchedule) bool {
	day := max(a.Start, b.Start)
	last := siteDay(day).AddDate(9, 0, 0).Format(time.DateOnly) // two 29 Februaries are at most 8 years apart
	if a.lunar() || b.lunar() {
		last = max(last, tetDays[len(tetDays)-1][:4]+"-12-31") // Tet moves, so every year it is known for counts
	}
	for day <= last {
		af, au := a.occurrence(day)
		bf, bu := b.occurrence(day)
		if af == "" || bf == "" {
			return false
		}
		if max(af, bf) <= min(au, bu) {
			return true
		}
		day = siteDay(min(au, bu)).AddDate(0, 0, 1).Format(time.DateOnly)
	}
	return false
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
	for i, s := range c.Schedule {
		row := []int{i + 1}
		switch {
		case !siteThemeKnown(s.Theme):
			return &siteThemeError{Code: "theme", Rows: row}
		case !siteDayValid(s.Start) || !siteDayValid(s.End):
			return &siteThemeError{Code: "date", Rows: row}
		case s.End < s.Start:
			return &siteThemeError{Code: "order", Rows: row}
		case s.lunar() && s.tetIndex() < 0:
			return &siteThemeError{Code: "tet", Rows: row}
		case s.Yearly && !siteDay(s.End).Before(siteDay(s.Start).AddDate(1, 0, 0)):
			return &siteThemeError{Code: "too_long", Rows: row}
		}
	}
	for i := range c.Schedule {
		for j := i + 1; j < len(c.Schedule); j++ {
			if tetOverValentine(c.Schedule[i], c.Schedule[j]) {
				continue
			}
			if schedulesOverlap(c.Schedule[i], c.Schedule[j]) {
				return &siteThemeError{Code: "overlap", Rows: []int{i + 1, j + 1}}
			}
		}
	}
	return nil
}

// tetOverValentine reports whether a and b are the only two themes that may share
// a day: in some years Tet covers 14 February, and then Tet shows.
func tetOverValentine(a, b themeSchedule) bool {
	return a.Theme == themeTet && b.Theme == themeValentine || a.Theme == themeValentine && b.Theme == themeTet
}

// themeOn is the theme of the site on day, and "default" when no schedule runs.
func (c siteThemeConfig) themeOn(day string) string {
	if c.Mode == siteModeManual {
		return c.Theme
	}
	theme := siteThemeDefault
	for _, s := range c.Schedule {
		// Two rows share a day only when one is Tet, which wins.
		if from, _ := s.occurrence(day); from != "" && from <= day && theme != themeTet {
			theme = s.Theme
		}
	}
	return theme
}

// parseSiteTheme reads the stored value. A plain theme name, the old
// format, means that look was picked by hand; anything unreadable or refused reads as a
// schedule with nothing in it.
func parseSiteTheme(raw string) siteThemeConfig {
	empty := siteThemeConfig{Mode: siteModeSchedule, Theme: siteThemeDefault, Schedule: []themeSchedule{}}
	if v := strings.ToLower(strings.TrimSpace(raw)); siteThemeKnown(v) {
		return siteThemeConfig{Mode: siteModeManual, Theme: v, Schedule: []themeSchedule{}}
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

// SiteTheme - GET /api/site-theme (public): one of seasonalThemes or "default", worked
// out for today in Vietnam time. A missing row, a value the site cannot read or
// a database error reads as "default".
func SiteTheme(c *gin.Context) {
	theme := siteThemeDefault
	if cfg, err := loadSiteTheme(); err == nil {
		theme = cfg.themeOn(siteToday(time.Now()))
	}
	c.JSON(http.StatusOK, gin.H{"theme": theme})
}

// siteThemeAnswer is the JSON both admin endpoints answer with: the stored
// config, the day it is read for, the theme that day is in, and every row with the
// run of days that holds today, or else its next one (both empty when none is left).
// suggested is the next run of the usual days of each theme, in calendar order.
func siteThemeAnswer(cfg siteThemeConfig, now time.Time) gin.H {
	today := siteToday(now)
	rows := make([]gin.H, 0, len(cfg.Schedule))
	for _, row := range cfg.Schedule {
		from, until := row.occurrence(today)
		rows = append(rows, gin.H{"theme": row.Theme, "start": row.Start, "end": row.End,
			"yearly": row.Yearly, "from": from, "until": until})
	}
	suggested := make([]gin.H, 0, len(seasonalThemes))
	for _, usual := range seasonalThemes {
		if from, until := usual.occurrence(today); from != "" {
			suggested = append(suggested, gin.H{"theme": usual.Theme, "start": from, "end": until})
		}
	}
	return gin.H{"mode": cfg.Mode, "theme": cfg.Theme, "today": today,
		"active": cfg.themeOn(today), "schedule": rows, "suggested": suggested}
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
	if cfg.Schedule == nil {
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
	raw, _ := json.Marshal(cfg)
	if err := db.InTx(db.DB, func(tx *gorm.DB) error {
		return miscconfig.Set(tx, siteThemeKey, string(raw))
	}); err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, siteThemeAnswer(cfg, time.Now()))
}
