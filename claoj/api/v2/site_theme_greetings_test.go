package v2

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDefaultGreetings(t *testing.T) {
	require.Len(t, defaultGreetings, len(seasonalThemes))
	for _, known := range seasonalThemes {
		greeting, ok := defaultGreetings[known.Theme]
		require.True(t, ok, known.Theme)
		for _, language := range greetingLanguages {
			text := greeting.in(language)
			require.True(t, greetingAllowed(text), text)
			require.Equal(t, known.Theme == "martyrs-day", text == "", known.Theme)
		}
	}
}

func TestReadGreetings(t *testing.T) {
	long := strings.Repeat("ế", 40)
	for _, tc := range []struct {
		name, raw string
		want      customGreetings
		err       *siteThemeError
	}{
		{"none", `{}`, nil, nil},
		{"changed, emptied and trimmed", `{"tet":{"vi":" An khang! ","en":""}}`, customGreetings{"tet": {"vi": "An khang!", "en": ""}}, nil},
		{"the default is not kept", `{"tet":{"vi":"Chúc mừng năm mới!","en":"Hi"}}`, customGreetings{"tet": {"en": "Hi"}}, nil},
		{"none on a day of remembrance", `{"martyrs-day":{"vi":"","en":" "}}`, nil, nil},
		{"40 characters, not bytes", `{"noel":{"vi":"` + long + `"}}`, customGreetings{"noel": {"vi": long}}, nil},
		{"markup is only text", `{"noel":{"en":"<b>Hi</b> 👩‍💻"}}`, customGreetings{"noel": {"en": "<b>Hi</b> 👩‍💻"}}, nil},
		{"41 characters", `{"noel":{"vi":"` + long + `!","en":"Hi"}}`, customGreetings{"noel": {"en": "Hi"}}, &siteThemeError{Code: "greeting", Theme: "noel", Language: "vi"}},
		{"line break", `{"noel":{"en":"a\nb"}}`, nil, &siteThemeError{Code: "greeting", Theme: "noel", Language: "en"}},
		{"line separator", `{"noel":{"en":"a\u2028b"}}`, nil, &siteThemeError{Code: "greeting", Theme: "noel", Language: "en"}},
		{"text turned around", `{"noel":{"en":"a\u202eb"}}`, nil, &siteThemeError{Code: "greeting", Theme: "noel", Language: "en"}},
		{"the first in the order of the year", `{"noel":{"en":"a\nb"},"tet":{"en":"a\nb"}}`, nil, &siteThemeError{Code: "greeting", Theme: "tet", Language: "en"}},
		{"unknown theme", `{"easter":{"vi":"x"},"tet":{"vi":"x"}}`, customGreetings{"tet": {"vi": "x"}}, &siteThemeError{Code: "invalid"}},
		{"unknown language", `{"tet":{"vi":"x","fr":"y"}}`, customGreetings{"tet": {"vi": "x"}}, &siteThemeError{Code: "invalid"}},
		{"not a text", `{"tet":{"vi":5,"en":null},"noel":{"vi":"x"}}`, customGreetings{"noel": {"vi": "x"}}, &siteThemeError{Code: "invalid"}},
		{"not languages", `{"tet":"x","noel":{"vi":"x"}}`, customGreetings{"noel": {"vi": "x"}}, &siteThemeError{Code: "invalid"}},
		{"not themes", `[1]`, nil, &siteThemeError{Code: "invalid"}},
	} {
		custom, err := readGreetings(json.RawMessage(tc.raw))
		require.Equal(t, tc.want, custom, tc.name)
		require.Equal(t, tc.err, err, tc.name)
	}
}

// A damaged greeting falls back to its default and costs neither the schedule nor the others.
func TestStoredGreetings(t *testing.T) {
	const schedule = `"mode":"schedule","theme":"default","schedule":[{"theme":"noel","start":"12-20","end":"12-31","yearly":true,"lunar":false}]`
	for _, greetings := range []string{`"x"`, `[]`, `null`, `{"tet":{"vi":7}}`, `{"tet":{"vi":"a\nb"}}`} {
		cfg := parseSiteTheme(`{` + schedule + `,"greetings":` + greetings + `}`)
		require.Len(t, cfg.Schedule, 1, greetings)
		require.Equal(t, defaultGreetings["tet"], cfg.Greetings.of("tet"), greetings)
	}
	cfg := parseSiteTheme(`{` + schedule + `,"greetings":{"tet":{"vi":7,"en":""},"noel":{"vi":"Noel ơi"}}}`)
	require.Equal(t, themeGreeting{Vi: "Chúc mừng năm mới!"}, cfg.Greetings.of("tet"))
	require.Equal(t, themeGreeting{Vi: "Noel ơi", En: "Merry Christmas!"}, cfg.Greetings.of("noel"))
}
