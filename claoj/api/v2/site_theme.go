package v2

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
)

// The seasonal look of the whole site, set by admins on the Site Theme page.
const siteThemeKey = "site_theme"

const (
	siteModeSchedule = "schedule"
	siteModeManual   = "manual"
	siteThemeDefault = "default"
)

// seasonalThemes are the themed looks. "default" is the normal one: it may be
// picked by hand but never appears in a schedule row.
var seasonalThemes = []string{"noel", "tet"}

// siteYearLow and siteYearHigh are the years a date may name. Browser date inputs do accept a
// mistyped year such as 0026, so the bounds refuse it instead of reading it.
const siteYearLow, siteYearHigh = 2000, 2099

// themeSchedule is one booked run of a theme. Start and End are YYYY-MM-DD days
// in Vietnam time, both included; Yearly repeats them on the same dates every year.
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
	Code string // "invalid", "theme", "date", "order", "too_long", "overlap"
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

// occurrence is the run of s that holds day, or else its next one. Both are
// empty when none is left.
func (s themeSchedule) occurrence(day string) (from, until string) {
	if !s.Yearly {
		if day > s.End {
			return "", ""
		}
		return s.Start, s.End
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
		case s.Yearly && !siteDay(s.End).Before(siteDay(s.Start).AddDate(1, 0, 0)):
			return &siteThemeError{Code: "too_long", Rows: row}
		}
	}
	for i := range c.Schedule {
		for j := i + 1; j < len(c.Schedule); j++ {
			if schedulesOverlap(c.Schedule[i], c.Schedule[j]) {
				return &siteThemeError{Code: "overlap", Rows: []int{i + 1, j + 1}}
			}
		}
	}
	return nil
}

// themeOn is the theme of the site on day, and "default" when no schedule runs.
func (c siteThemeConfig) themeOn(day string) string {
	if c.Mode == siteModeManual {
		return c.Theme
	}
	for _, s := range c.Schedule {
		if from, _ := s.occurrence(day); from != "" && from <= day {
			return s.Theme
		}
	}
	return siteThemeDefault
}

// parseSiteTheme reads the stored value. The old plain values "noel" and "tet"
// mean that look was picked by hand; anything unreadable or refused reads as a
// schedule with nothing in it.
func parseSiteTheme(raw string) siteThemeConfig {
	empty := siteThemeConfig{Mode: siteModeSchedule, Theme: siteThemeDefault, Schedule: []themeSchedule{}}
	if v := strings.ToLower(strings.TrimSpace(raw)); v == "noel" || v == "tet" {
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
		if name == known {
			return true
		}
	}
	return false
}

// SiteTheme - GET /api/site-theme (public): "noel", "tet" or "default", worked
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
func siteThemeAnswer(cfg siteThemeConfig, now time.Time) gin.H {
	today := siteToday(now)
	rows := make([]gin.H, 0, len(cfg.Schedule))
	for _, row := range cfg.Schedule {
		from, until := row.occurrence(today)
		rows = append(rows, gin.H{"theme": row.Theme, "start": row.Start, "end": row.End,
			"yearly": row.Yearly, "from": from, "until": until})
	}
	return gin.H{"mode": cfg.Mode, "theme": cfg.Theme, "today": today,
		"active": cfg.themeOn(today), "schedule": rows}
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
// config is refused; the site_theme row is reused, the lowest one.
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
	row := models.MiscConfig{Key: siteThemeKey}
	if err := db.DB.Where("`key` = ?", siteThemeKey).Assign(models.MiscConfig{Value: string(raw)}).FirstOrCreate(&row).Error; err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, siteThemeAnswer(cfg, time.Now()))
}
