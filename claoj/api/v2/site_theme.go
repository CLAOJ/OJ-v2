package v2

import (
	"encoding/json"
	"net/http"
	"slices"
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
	{Theme: themeValentine, Start: "2027-02-13", End: "2027-02-14", Yearly: true},     // 14/2
	{Theme: "women-day", Start: "2027-03-06", End: "2027-03-08", Yearly: true},        // 8/3 International Women's Day
	{Theme: themeHungKings, Start: "2027-04-14", End: "2027-04-16", Yearly: true},     // 10/3 of the lunar year
	{Theme: themeReunification, Start: "2027-04-28", End: "2027-05-01", Yearly: true}, // 30/4 Reunification Day, and 1/5
	{Theme: "birthday", Start: "2027-06-20", End: "2027-06-22", Yearly: true},         // 22/6 the site's birthday
	{Theme: "martyrs-day", Start: "2027-07-25", End: "2027-07-27", Yearly: true},      // 27/7 War Invalids and Martyrs Day
	{Theme: "independence", Start: "2027-08-31", End: "2027-09-02", Yearly: true},     // 2/9 Independence Day
	{Theme: themeMidAutumn, Start: "2027-09-10", End: "2027-09-15", Yearly: true},     // 15/8 of the lunar year
	{Theme: "vn-women-day", Start: "2027-10-18", End: "2027-10-20", Yearly: true},     // 20/10 Vietnamese Women's Day
	{Theme: "halloween", Start: "2027-10-25", End: "2027-10-31", Yearly: true},        // 31/10
	{Theme: "teacher-day", Start: "2027-11-18", End: "2027-11-20", Yearly: true},      // 20/11 Vietnamese Teachers' Day
	{Theme: "culture-day", Start: "2027-11-22", End: "2027-11-24", Yearly: true},      // 24/11 Vietnam Culture Day
	{Theme: "noel", Start: "2027-12-15", End: "2027-12-26", Yearly: true},
}

const (
	themeTet           = "tet"
	themeValentine     = "valentine"
	themeHungKings     = "hung-kings"
	themeReunification = "reunification"
	themeMidAutumn     = "mid-autumn"
)

// lunarDays are the themes whose yearly schedule follows the lunar calendar, each
// with the solar day of its festival in every year from 2027 to 2040: the first day
// of the year, the 10th of the third month and the 15th of the eighth. They go by
// the Vietnamese calendar (UTC+7); the Chinese Tet of 2030 is a day later. A yearly
// schedule ends with the last of them.
var lunarDays = map[string][]string{
	themeTet: {
		"2027-02-06", "2028-01-26", "2029-02-13", "2030-02-02", "2031-01-23", "2032-02-11", "2033-01-31",
		"2034-02-19", "2035-02-08", "2036-01-28", "2037-02-15", "2038-02-04", "2039-01-24", "2040-02-12",
	},
	themeHungKings: {
		"2027-04-16", "2028-04-04", "2029-04-23", "2030-04-12", "2031-04-01", "2032-04-19", "2033-04-09",
		"2034-04-28", "2035-04-17", "2036-04-06", "2037-04-24", "2038-04-13", "2039-04-03", "2040-04-20",
	},
	themeMidAutumn: {
		"2027-09-15", "2028-10-03", "2029-09-22", "2030-09-12", "2031-10-01", "2032-09-19", "2033-09-08",
		"2034-09-26", "2035-09-16", "2036-10-04", "2037-09-24", "2038-09-13", "2039-10-02", "2040-09-20",
	},
}

// The years lunarDays covers.
const lunarYearLow, lunarYearHigh = "2027", "2040"

// themeGivesWay names, for a theme that may share days with one other, the theme
// that then shows. The lunar ones move, so they meet the others in some years only.
var themeGivesWay = map[string]string{
	themeValentine:     themeTet,
	themeReunification: themeHungKings,
}

// usualEnglishThemes are shown to people who use the site in English until an admin
// says otherwise; the rest are Vietnamese occasions.
var usualEnglishThemes = []string{themeValentine, "women-day", "birthday", "halloween", "noel"}

// maxLunarOffset is how many days a yearly lunar schedule may reach before and
// after its festival.
const maxLunarOffset = 30

// siteYearLow and siteYearHigh are the years a date may name. Browser date inputs do accept a
// mistyped year such as 0026, so the bounds refuse it instead of reading it.
const siteYearLow, siteYearHigh = 2000, 2099

// themeSchedule is one booked run of a theme. Start and End are YYYY-MM-DD days
// in Vietnam time, both included; Yearly repeats them on the same dates every year,
// or for a lunar theme as many days before and after its festival.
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
	// English names the themes shown to people who use the site in English and did
	// not ask for Vietnamese occasions. nil = never chosen.
	English []string `json:"english"`
}

// siteThemeError is a config an admin may not save; Rows are 1-based.
type siteThemeError struct {
	Code string // "invalid", "theme", "date", "order", "tet", "lunar", "too_long", "overlap"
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
		return "schedule rows " + rows + " repeat Tet without holding its first day (" + lunarYearLow + " to " +
			lunarYearHigh + "), or reach more than " + strconv.Itoa(maxLunarOffset) + " days from it"
	case "lunar":
		return "schedule rows " + rows + " repeat a lunar festival without holding its day (" + lunarYearLow + " to " +
			lunarYearHigh + "), or reach more than " + strconv.Itoa(maxLunarOffset) + " days from it"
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
	return s.Yearly && lunarDays[s.Theme] != nil
}

// festivalIndex is the place in lunarDays of the festival s holds, or -1 when it
// holds none or reaches too far from it.
func (s themeSchedule) festivalIndex() int {
	for i, festival := range lunarDays[s.Theme] {
		day := siteDay(festival)
		if s.Start <= festival && festival <= s.End && !siteDay(s.Start).Before(day.AddDate(0, 0, -maxLunarOffset)) &&
			!siteDay(s.End).After(day.AddDate(0, 0, maxLunarOffset)) {
			return i
		}
	}
	return -1
}

// lunarOccurrence is occurrence for a yearly lunar theme: the same days counted
// from its festival in each year.
func (s themeSchedule) lunarOccurrence(day string) (from, until string) {
	i := s.festivalIndex()
	if i < 0 {
		return "", ""
	}
	festivals := lunarDays[s.Theme][i:]
	before := siteDay(s.Start).Sub(siteDay(festivals[0]))
	after := siteDay(s.End).Sub(siteDay(festivals[0]))
	for _, festival := range festivals {
		until = siteDay(festival).Add(after).Format(time.DateOnly)
		if day <= until {
			return siteDay(festival).Add(before).Format(time.DateOnly), until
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
		last = max(last, lunarYearHigh+"-12-31") // it moves, so every year it is known for counts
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
	for _, name := range c.English {
		if !siteThemeKnown(name) {
			return &siteThemeError{Code: "invalid"}
		}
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
		case s.lunar() && s.festivalIndex() < 0:
			if s.Theme == themeTet {
				return &siteThemeError{Code: "tet", Rows: row}
			}
			return &siteThemeError{Code: "lunar", Rows: row}
		case s.Yearly && !siteDay(s.End).Before(siteDay(s.Start).AddDate(1, 0, 0)):
			return &siteThemeError{Code: "too_long", Rows: row}
		}
	}
	for i := range c.Schedule {
		for j := i + 1; j < len(c.Schedule); j++ {
			a, b := c.Schedule[i].Theme, c.Schedule[j].Theme
			if themeGivesWay[a] == b || themeGivesWay[b] == a {
				continue
			}
			if schedulesOverlap(c.Schedule[i], c.Schedule[j]) {
				return &siteThemeError{Code: "overlap", Rows: []int{i + 1, j + 1}}
			}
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
	theme := siteThemeDefault
	for _, s := range c.Schedule {
		if hidden(s.Theme) {
			continue
		}
		// Two rows share a day only when one gives way to the other.
		if from, _ := s.occurrence(day); from != "" && from <= day && (theme == siteThemeDefault || themeGivesWay[theme] == s.Theme) {
			theme = s.Theme
		}
	}
	return theme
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

// SiteTheme - GET /api/site-theme (public): one of seasonalThemes or "default", worked
// out for today in Vietnam time. english_theme is the same for people who use the
// site in English and did not ask for Vietnamese occasions. A missing row, a value
// the site cannot read or a database error reads as "default".
func SiteTheme(c *gin.Context) {
	theme, english := siteThemeDefault, siteThemeDefault
	if cfg, err := loadSiteTheme(); err == nil {
		today := siteToday(time.Now())
		theme, english = cfg.themeOn(today, false), cfg.themeOn(today, true)
	}
	c.JSON(http.StatusOK, gin.H{"theme": theme, "english_theme": english})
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
		"active": cfg.themeOn(today, false), "schedule": rows, "suggested": suggested, "english": cfg.English}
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
	if cfg.English == nil { // a page from before the switches existed
		stored, err := loadSiteTheme()
		if err != nil {
			c.JSON(http.StatusInternalServerError, apiError(err.Error()))
			return
		}
		cfg.English = stored.English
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
