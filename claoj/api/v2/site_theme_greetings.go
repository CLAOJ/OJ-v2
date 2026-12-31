package v2

import (
	"encoding/json"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
)

// The greeting of a theme takes the place of "Kết quả đúng" on the page of an accepted
// submission while the theme shows.

const maxGreetingLength = 40 // characters, not bytes

var greetingLanguages = []string{"vi", "en"}

// themeGreeting is a greeting in both languages; an empty text is none.
type themeGreeting struct {
	Vi string `json:"vi"`
	En string `json:"en"`
}

func (g themeGreeting) in(language string) string {
	if language == "en" {
		return g.En
	}
	return g.Vi
}

// defaultGreetings hold wherever an admin has not written something else. The day of
// remembrance on 27/7 has none on purpose.
var defaultGreetings = map[string]themeGreeting{
	"tet":           {"Chúc mừng năm mới!", "Happy New Year!"},
	"valentine":     {"Valentine vui vẻ!", "Happy Valentine's Day!"},
	"women-day":     {"Mừng ngày Quốc tế Phụ nữ!", "Happy Women's Day!"},
	"hung-kings":    {"Con Rồng cháu Tiên", "Children of the Dragon and the Fairy"},
	"reunification": {"Đất nước trọn niềm vui!", "Happy Reunification Day!"},
	"birthday":      {"Chúc mừng sinh nhật CLAOJ!", "Happy birthday, CLAOJ!"},
	"martyrs-day":   {},
	"independence":  {"Chúc mừng Quốc khánh 2/9!", "Happy Independence Day!"},
	"mid-autumn":    {"Tặng bạn một chiếc bánh!", "A mooncake for you!"},
	"vn-women-day":  {"Mừng ngày Phụ nữ Việt Nam!", "Happy Vietnamese Women's Day!"},
	"halloween":     {"Halloween vui vẻ!", "Happy Halloween!"},
	"teacher-day":   {"Điểm 10 gửi thầy cô!", "A perfect 10 for our teachers!"},
	"culture-day":   {"Tự hào văn hóa Việt Nam!", "Celebrating Vietnamese culture!"},
	"noel":          {"Giáng sinh an lành!", "Merry Christmas!"},
}

// customGreetings are the texts that differ from the defaults, by theme and language.
// An empty one switches the greeting off.
type customGreetings map[string]map[string]string

// readGreetings takes the usable texts out of raw. err is the first thing in it that may
// not be saved; when the stored config is read, that text just gives way to its default.
func readGreetings(raw json.RawMessage) (custom customGreetings, err *siteThemeError) {
	refuse := func(e siteThemeError) {
		if err == nil {
			err = &e
		}
	}
	var themes map[string]json.RawMessage
	if json.Unmarshal(raw, &themes) != nil {
		return nil, &siteThemeError{Code: "invalid"}
	}
	for theme := range themes {
		if !siteThemeKnown(theme) {
			refuse(siteThemeError{Code: "invalid"})
		}
	}
	for _, known := range seasonalThemes { // not the map, whose order changes
		value, given := themes[known.Theme]
		if !given {
			continue
		}
		var texts map[string]json.RawMessage
		if json.Unmarshal(value, &texts) != nil {
			refuse(siteThemeError{Code: "invalid"})
			continue
		}
		found := 0
		for _, language := range greetingLanguages {
			value, given := texts[language]
			if !given {
				continue
			}
			found++
			var text *string
			if json.Unmarshal(value, &text) != nil || text == nil {
				refuse(siteThemeError{Code: "invalid"})
				continue
			}
			greeting := strings.TrimSpace(*text)
			if !greetingAllowed(greeting) {
				refuse(siteThemeError{Code: "greeting", Theme: known.Theme, Language: language})
				continue
			}
			if greeting == defaultGreetings[known.Theme].in(language) {
				continue
			}
			if custom == nil {
				custom = customGreetings{}
			}
			if custom[known.Theme] == nil {
				custom[known.Theme] = map[string]string{}
			}
			custom[known.Theme][language] = greeting
		}
		if found < len(texts) {
			refuse(siteThemeError{Code: "invalid"})
		}
	}
	return custom, err
}

// greetingAllowed reports whether text is one short line. The joiner holds emoji together.
func greetingAllowed(text string) bool {
	return utf8.RuneCountInString(text) <= maxGreetingLength && !strings.ContainsFunc(text, func(r rune) bool {
		return !unicode.IsPrint(r) && !unicode.Is(unicode.Zs, r) && r != '\u200d'
	})
}

// of is the greeting of theme as readers see it.
func (g customGreetings) of(theme string) themeGreeting {
	greeting := defaultGreetings[theme]
	if text, ok := g[theme]["vi"]; ok {
		greeting.Vi = text
	}
	if text, ok := g[theme]["en"]; ok {
		greeting.En = text
	}
	return greeting
}

// all are the greetings of every theme, for the admin page.
func (g customGreetings) all() gin.H {
	greetings := gin.H{}
	for _, known := range seasonalThemes {
		greetings[known.Theme] = g.of(known.Theme)
	}
	return greetings
}
