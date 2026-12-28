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

// siteYearBounds are the years a browser date input accepts, so a mistyped year
// such as 0026 is refused instead of being read.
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
	if c.Mode == siteModeManual && c.Theme != siteThemeDefault && !siteThemeKnown(c.Theme) {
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
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil || cfg.validate() != nil {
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
