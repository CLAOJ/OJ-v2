package v2

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/miscconfig"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// The seasonal look of the whole site, set by admins on the Site themes page:
// one theme turned on by hand, else the theme whose days include today.
const (
	siteThemeKey         = "site_theme"          // the theme turned on by hand; anything else = none
	siteThemeScheduleKey = "site_theme_schedule" // JSON: theme -> themeDays
)

// themeDays is when a theme shows by itself, every year: first and last day,
// both included, as month*100+day. From after To runs over New Year. For Tet
// they are days counted from the first day of the lunar year, as in -14 and 6.
type themeDays struct {
	Auto bool `json:"auto"`
	From int  `json:"from"`
	To   int  `json:"to"`
}

// The themes the web app has a look for (SEASONS in claoj-web/src/lib/season.ts)
// in calendar order, with the days suggested to admins. All start with Auto off.
var seasonThemes = []struct {
	key      string
	from, to int
}{
	{"tet", -14, 6},
	{"valentine", 213, 214},      // 14/2; gives way to Tet
	{"women-day", 306, 308},      // 8/3 International Women's Day
	{"reunification", 428, 501},  // 30/4 Reunification Day, and 1/5
	{"birthday", 620, 622},       // 22/6 the site's birthday
	{"independence", 831, 902},   // 2/9 Independence Day
	{"vn-women-day", 1018, 1020}, // 20/10 Vietnamese Women's Day
	{"halloween", 1025, 1031},    // 31/10
	{"teacher-day", 1118, 1120},  // 20/11 Vietnamese Teachers' Day
	{"culture-day", 1122, 1124},  // 24/11 Vietnam Culture Day
	{"noel", 1215, 1226},
}

// How far from Tet its days may reach.
const maxTetOffset = 30

// First day of Tet as month*100+day, by the Vietnamese calendar (UTC+7), which
// is a day before the Chinese one in 2030. Past the last year, Tet needs turning
// on by hand.
var tetDays = map[int]int{
	2027: 206, 2028: 126, 2029: 213, 2030: 202, 2031: 123, 2032: 211, 2033: 131,
	2034: 219, 2035: 208, 2036: 128, 2037: 215, 2038: 204, 2039: 124, 2040: 212,
}

var vietnamTime = time.FixedZone("ICT", 7*60*60)

func isSeasonTheme(key string) bool {
	for _, theme := range seasonThemes {
		if theme.key == key {
			return true
		}
	}
	return false
}

func tetDate(year int) (time.Time, bool) {
	day, ok := tetDays[year]
	return time.Date(year, time.Month(day/100), day%100, 0, 0, 0, 0, vietnamTime), ok
}

// includes reports whether the theme's days include day, a midnight in Vietnam.
func (d themeDays) includes(theme string, day time.Time) bool {
	if theme == "tet" {
		// Days before Tet can fall in the year before it.
		for _, year := range []int{day.Year(), day.Year() + 1} {
			if first, ok := tetDate(year); ok {
				offset := int(day.Sub(first).Hours()) / 24
				if d.From <= offset && offset <= d.To {
					return true
				}
			}
		}
		return false
	}
	today := int(day.Month())*100 + day.Day()
	if d.From <= d.To {
		return d.From <= today && today <= d.To
	}
	return today >= d.From || today <= d.To
}

type themeSettings struct {
	Manual string               `json:"manual"` // "" = none
	Themes map[string]themeDays `json:"themes"`
}

func midnight(now time.Time) time.Time {
	now = now.In(vietnamTime)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, vietnamTime)
}

// scheduled lists the themes whose days include day. Tet, which covers 14/2 in
// some years, takes Valentine's place; no other two themes may share a day.
func (s themeSettings) scheduled(day time.Time) []string {
	var keys []string
	for _, theme := range seasonThemes {
		if d := s.Themes[theme.key]; d.Auto && d.includes(theme.key, day) {
			keys = append(keys, theme.key)
		}
	}
	if slices.Contains(keys, "tet") {
		keys = slices.DeleteFunc(keys, func(key string) bool { return key == "valentine" })
	}
	return keys
}

// showing is the theme at the given moment, or "default".
func (s themeSettings) showing(now time.Time) string {
	if s.Manual != "" {
		return s.Manual
	}
	if keys := s.scheduled(midnight(now)); len(keys) > 0 {
		return keys[0]
	}
	return "default"
}

func (s themeSettings) validate() error {
	if s.Manual != "" && !isSeasonTheme(s.Manual) {
		return fmt.Errorf("unknown theme %q", s.Manual)
	}
	for key := range s.Themes {
		if !isSeasonTheme(key) {
			return fmt.Errorf("unknown theme %q", key)
		}
	}
	for _, theme := range seasonThemes {
		d, ok := s.Themes[theme.key]
		if !ok || !d.valid(theme.key) {
			return fmt.Errorf("%s: invalid days", theme.key)
		}
	}
	// Tet moves, so every year it is known for is checked.
	years := make([]int, 0, len(tetDays))
	for year := range tetDays {
		years = append(years, year)
	}
	slices.Sort(years)
	last := time.Date(years[len(years)-1], 12, 31, 0, 0, 0, 0, vietnamTime)
	for day := time.Date(years[0], 1, 1, 0, 0, 0, 0, vietnamTime); !day.After(last); day = day.AddDate(0, 0, 1) {
		if keys := s.scheduled(day); len(keys) > 1 {
			return fmt.Errorf("%s and %s would both show on %s", keys[0], keys[1], day.Format("02/01/2006"))
		}
	}
	return nil
}

func (d themeDays) valid(theme string) bool {
	if theme == "tet" {
		return -maxTetOffset <= d.From && d.From <= 0 && 0 <= d.To && d.To <= maxTetOffset
	}
	for _, day := range []int{d.From, d.To} {
		// 2000 is a leap year, so 29 February is a day.
		if _, err := time.Parse("20060102", fmt.Sprintf("2000%04d", day)); err != nil {
			return false
		}
	}
	return true
}

// loadThemeSettings reads both rows. The generic config editor can store
// anything in them, so what is missing or invalid gets the suggested days, off.
func loadThemeSettings(tx *gorm.DB) (themeSettings, error) {
	settings := themeSettings{Themes: map[string]themeDays{}}
	var rows []models.MiscConfig
	if err := tx.Where("`key` IN ?", []string{siteThemeKey, siteThemeScheduleKey}).Order("id DESC").Find(&rows).Error; err != nil {
		return settings, err
	}
	// The key is not unique: the first row of each is read last and wins.
	stored := map[string]string{}
	for _, row := range rows {
		stored[row.Key] = row.Value
	}
	if manual := strings.ToLower(strings.TrimSpace(stored[siteThemeKey])); isSeasonTheme(manual) {
		settings.Manual = manual
	}
	var schedule map[string]themeDays
	if raw := stored[siteThemeScheduleKey]; raw != "" {
		if err := json.Unmarshal([]byte(raw), &schedule); err != nil {
			log.Printf("site theme: %s is not valid, no theme shows by itself: %v", siteThemeScheduleKey, err)
			schedule = nil
		}
	}
	for _, theme := range seasonThemes {
		days, ok := schedule[theme.key]
		if !ok || !days.valid(theme.key) {
			days = themeDays{From: theme.from, To: theme.to}
		}
		settings.Themes[theme.key] = days
	}
	return settings, nil
}

// SiteTheme - GET /api/site-theme (public): the theme to show now or "default".
func SiteTheme(c *gin.Context) {
	theme := "default"
	if settings, err := loadThemeSettings(db.DB); err == nil {
		theme = settings.showing(time.Now())
	}
	c.JSON(http.StatusOK, gin.H{"theme": theme})
}

// nextTet is the first day of the coming Tet, or of the one whose days are still
// running; "" when it is not known.
func (s themeSettings) nextTet(now time.Time) string {
	today := midnight(now)
	for _, year := range []int{today.Year(), today.Year() + 1} {
		if first, ok := tetDate(year); ok && !today.After(first.AddDate(0, 0, s.Themes["tet"].To)) {
			return first.Format(time.DateOnly)
		}
	}
	return ""
}

func themeSettingsResponse(settings themeSettings) gin.H {
	now := time.Now()
	order := make([]string, len(seasonThemes))
	for i, theme := range seasonThemes {
		order[i] = theme.key
	}
	return gin.H{
		"manual": settings.Manual, "themes": settings.Themes, "order": order,
		"showing": settings.showing(now), "next_tet": settings.nextTet(now),
	}
}

// AdminSiteThemesGet - GET /api/admin/site-themes
func AdminSiteThemesGet(c *gin.Context) {
	settings, err := loadThemeSettings(db.DB)
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, themeSettingsResponse(settings))
}

// AdminSiteThemesUpdate - PUT /api/admin/site-themes {"manual": "", "themes": {all themes}}
func AdminSiteThemesUpdate(c *gin.Context) {
	var settings themeSettings
	if err := c.ShouldBindJSON(&settings); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("manual and themes are required"))
		return
	}
	if err := settings.validate(); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError(err.Error()))
		return
	}
	manual := settings.Manual
	if manual == "" {
		manual = "default"
	}
	schedule, err := json.Marshal(settings.Themes)
	if err == nil {
		err = db.InTx(db.DB, func(tx *gorm.DB) error {
			if err := miscconfig.Set(tx, siteThemeKey, manual); err != nil {
				return err
			}
			return miscconfig.Set(tx, siteThemeScheduleKey, string(schedule))
		})
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}
	c.JSON(http.StatusOK, themeSettingsResponse(settings))
}
