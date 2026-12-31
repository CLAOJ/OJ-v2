package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

const (
	adminSiteTheme  = "/api/admin/site-theme"
	publicSiteTheme = "/api/site-theme"
)

// refusedSave is the body of a save the site turned down; rows are 1-based and
// empty (never null) when the problem names no row.
type refusedSave struct {
	Error string `json:"error"`
	Code  string `json:"code"`
	Rows  []int  `json:"rows"`
}

// storeSiteTheme adds `site_theme` rows in id order.
func storeSiteTheme(t *testing.T, values ...string) {
	t.Helper()
	for _, value := range values {
		require.NoError(t, db.DB.Create(&models.MiscConfig{Key: "site_theme", Value: value}).Error)
	}
}

// storedSiteTheme is the value of the lowest site_theme row, "" when there is none.
func storedSiteTheme(t *testing.T) string {
	t.Helper()
	var value string
	require.NoError(t, db.DB.Table("judge_miscconfig").Where("`key` = 'site_theme'").Order("id").Limit(1).
		Pluck("value", &value).Error)
	return value
}

func siteThemeRowCount(t *testing.T) int64 {
	t.Helper()
	var count int64
	require.NoError(t, db.DB.Table("judge_miscconfig").Where("`key` = 'site_theme'").Count(&count).Error)
	return count
}

func TestSiteTheme_Permissions(t *testing.T) {
	api := setupContributionAPI(t)
	for user, want := range map[string]int{
		"plain": http.StatusForbidden, "view": http.StatusOK, "change": http.StatusOK,
	} {
		code, _ := api.call(user, http.MethodGet, adminSiteTheme, "")
		require.Equal(t, want, code, "GET as %s", user)
	}
	body := `{"mode":"manual","theme":"noel","schedule":[]}`
	for user, want := range map[string]int{
		"plain": http.StatusForbidden, "view": http.StatusForbidden, "change": http.StatusOK,
	} {
		code, _ := api.call(user, http.MethodPut, adminSiteTheme, body)
		require.Equal(t, want, code, "PUT as %s", user)
	}
}

func TestSiteTheme_SaveAndRead(t *testing.T) {
	api := setupContributionAPI(t)
	storeSiteTheme(t, "noel")

	code, body := api.call("change", http.MethodGet, adminSiteTheme, "")
	require.Equal(t, http.StatusOK, code, body)
	var read map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &read), body)
	require.Equal(t, "manual", read["mode"])
	require.Equal(t, "noel", read["theme"])
	require.Equal(t, "noel", read["active"])
	require.Equal(t, []any{}, read["schedule"], "a hand-picked theme has no rows")
	today, _ := read["today"].(string)
	require.Len(t, read["suggested"], 14, "every theme comes with its usual days")
	require.NotEmpty(t, today, "the answer names the day it works the theme out for")

	put := fmt.Sprintf(`{"mode":"schedule","theme":"default","schedule":[{"theme":"noel","start":%q,"end":%q,"yearly":true}]}`, today, today)
	code, saved := api.call("change", http.MethodPut, adminSiteTheme, put)
	require.Equal(t, http.StatusOK, code, saved)

	code, readBack := api.call("change", http.MethodGet, adminSiteTheme, "")
	require.Equal(t, http.StatusOK, code, readBack)
	require.JSONEq(t, saved, readBack, "the GET reads back what the PUT answered")
	api.requireLogged("UPDATE", adminSiteTheme)

	// The same save, read row by row.
	require.NoError(t, json.Unmarshal([]byte(saved), &read), saved)
	require.Equal(t, "schedule", read["mode"])
	require.Equal(t, "default", read["theme"])
	require.Equal(t, "noel", read["active"])
	rows, ok := read["schedule"].([]any)
	require.True(t, ok, "schedule is a list: %v", read["schedule"])
	require.Len(t, rows, 1)
	row, ok := rows[0].(map[string]any)
	require.True(t, ok, "a row is an object: %v", rows[0])
	require.Equal(t, map[string]any{"theme": "noel", "start": today, "end": today, "yearly": true, "lunar": false,
		"from": today, "until": today}, row)

	code, theme := api.call("view", http.MethodGet, publicSiteTheme, "")
	require.Equal(t, http.StatusOK, code, theme)
	require.JSONEq(t, `{"theme":"noel","english_theme":"noel","greetings":{"noel":{"vi":"Giáng sinh an lành!","en":"Merry Christmas!"}}}`, theme, "the public endpoint shows the same theme")

	require.EqualValues(t, 1, siteThemeRowCount(t), "the save reuses the one row")
	var stored struct {
		Mode     string `json:"mode"`
		Schedule []any  `json:"schedule"`
	}
	require.NoError(t, json.Unmarshal([]byte(storedSiteTheme(t)), &stored))
	require.Equal(t, "schedule", stored.Mode)
	require.Len(t, stored.Schedule, 1)
}

func TestSiteTheme_DuplicateRows(t *testing.T) {
	api := setupContributionAPI(t)
	storeSiteTheme(t, "noel", "tet")

	put := `{"mode":"manual","theme":"tet","schedule":[]}`
	code, saved := api.call("change", http.MethodPut, adminSiteTheme, put)
	require.Equal(t, http.StatusOK, code, saved)

	code, read := api.call("change", http.MethodGet, adminSiteTheme, "")
	require.Equal(t, http.StatusOK, code, read)
	var answer map[string]any
	require.NoError(t, json.Unmarshal([]byte(saved), &answer))
	require.JSONEq(t, saved, read, "the GET reads back what the PUT saved")
	require.Equal(t, "manual", answer["mode"])
	require.Equal(t, "tet", answer["theme"])
	require.Equal(t, "tet", answer["active"])
	require.Equal(t, []any{}, answer["schedule"])
	require.EqualValues(t, 2, siteThemeRowCount(t), "no third row is created")
}

func TestSiteTheme_RefusedSavesNothing(t *testing.T) {
	api := setupContributionAPI(t)
	storeSiteTheme(t, "noel")

	refused := func(body, code string, rows []int) {
		status, raw := api.call("change", http.MethodPut, adminSiteTheme, body)
		require.Equal(t, http.StatusBadRequest, status, body)
		failed := refusedSave{}
		require.NoError(t, json.Unmarshal([]byte(raw), &failed), raw)
		require.NotEmpty(t, failed.Error, raw)
		require.Equal(t, code, failed.Code, body)
		require.Equal(t, rows, failed.Rows, body)
		require.Equal(t, "noel", storedSiteTheme(t), "the stored value survives %s", body)
	}

	// Row 2 ends before it starts.
	refused(`{"mode":"schedule","theme":"default","schedule":[`+
		`{"theme":"noel","start":"2026-12-20","end":"2026-12-31"},`+
		`{"theme":"tet","start":"2027-02-14","end":"2027-01-30"}]}`, "order", []int{2})
	refused(`{"mode":"schedule","theme":"default"}`, "invalid", []int{}) // no schedule
	refused(`{"mode":"manual","theme":"easter","schedule":[]}`, "invalid", []int{})
	refused(`not json`, "invalid", []int{})
}

// The switches for English users are kept by a save that does not name them, as
// from a page opened before they existed.
func TestSiteTheme_English(t *testing.T) {
	api := setupContributionAPI(t)
	english := func(method, body string) []any {
		code, raw := api.call("change", method, adminSiteTheme, body)
		require.Equal(t, http.StatusOK, code, raw)
		var answer map[string]any
		require.NoError(t, json.Unmarshal([]byte(raw), &answer))
		list, ok := answer["english"].([]any)
		require.True(t, ok, "english is a list: %s", raw)
		return list
	}
	usual := []any{"valentine", "women-day", "birthday", "halloween", "noel"}
	require.Equal(t, usual, english(http.MethodGet, ""), "no row")
	require.Equal(t, usual, english(http.MethodPut, `{"mode":"manual","theme":"martyrs-day","schedule":[]}`))

	code, theme := api.call("plain", http.MethodGet, publicSiteTheme, "")
	require.Equal(t, http.StatusOK, code)
	require.JSONEq(t, `{"theme":"martyrs-day","english_theme":"default","greetings":{"martyrs-day":{"vi":"","en":""}}}`, theme)

	require.Equal(t, []any{"martyrs-day"}, english(http.MethodPut, `{"mode":"manual","theme":"martyrs-day","schedule":[],"english":["martyrs-day"]}`))
	for _, body := range []string{`{"mode":"schedule","schedule":[]}`, `{"mode":"schedule","schedule":[],"english":null}`} {
		require.Equal(t, []any{"martyrs-day"}, english(http.MethodPut, body), body)
	}
	require.Equal(t, []any{}, english(http.MethodPut, `{"mode":"schedule","schedule":[],"english":[]}`), "none is a choice")
	require.Equal(t, []any{}, english(http.MethodGet, ""))
}

// Greetings differ from the defaults only where an admin wrote something, and a save that
// does not name them keeps them.
func TestSiteTheme_Greetings(t *testing.T) {
	api := setupContributionAPI(t)
	type texts map[string]map[string]string
	call := func(method, body string) (greetings, defaults texts) {
		code, raw := api.call("change", method, adminSiteTheme, body)
		require.Equal(t, http.StatusOK, code, raw)
		var answer struct {
			Greetings texts `json:"greetings"`
			Defaults  texts `json:"default_greetings"`
		}
		require.NoError(t, json.Unmarshal([]byte(raw), &answer))
		require.Len(t, answer.Greetings, 14)
		return answer.Greetings, answer.Defaults
	}
	const base = `{"mode":"manual","theme":"tet","schedule":[]`

	greetings, defaults := call(http.MethodGet, "")
	require.Equal(t, defaults, greetings, "no row")
	require.Equal(t, map[string]string{"vi": "Con Rồng cháu Tiên", "en": "Children of the Dragon and the Fairy"}, greetings["hung-kings"])

	changed, _ := call(http.MethodPut, base+`,"greetings":{"tet":{"vi":" An khang! ","en":""},"noel":{"vi":"Giáng sinh an lành!"}}}`)
	require.Equal(t, map[string]string{"vi": "An khang!", "en": ""}, changed["tet"])
	require.Equal(t, defaults["noel"], changed["noel"])
	require.Contains(t, storedSiteTheme(t), `"greetings":{"tet":{"en":"","vi":"An khang!"}}`, "defaults are not stored")

	code, theme := api.call("plain", http.MethodGet, publicSiteTheme, "")
	require.Equal(t, http.StatusOK, code)
	require.JSONEq(t, `{"theme":"tet","english_theme":"default","greetings":{"tet":{"vi":"An khang!","en":""}}}`, theme)

	for _, old := range []string{base + `}`, base + `,"greetings":null}`} {
		kept, _ := call(http.MethodPut, old)
		require.Equal(t, changed, kept, old)
	}

	before := storedSiteTheme(t)
	for body, want := range map[string][3]string{
		base + `,"greetings":{"tet":{"en":"a\nb"}}}`:                             {"greeting", "tet", "en"},
		base + `,"greetings":{"noel":{"vi":"` + strings.Repeat("ế", 41) + `"}}}`: {"greeting", "noel", "vi"},
		base + `,"greetings":{"easter":{"vi":"x"}}}`:                             {"invalid", "", ""},
		base + `,"greetings":"x"}`:                                               {"invalid", "", ""},
	} {
		code, raw := api.call("change", http.MethodPut, adminSiteTheme, body)
		require.Equal(t, http.StatusBadRequest, code, body)
		var refused struct{ Code, Theme, Language string }
		require.NoError(t, json.Unmarshal([]byte(raw), &refused))
		require.Equal(t, want, [3]string{refused.Code, refused.Theme, refused.Language}, body)
		require.Equal(t, before, storedSiteTheme(t))
	}
	code, _ = api.call("view", http.MethodPut, adminSiteTheme, base+`,"greetings":{}}`)
	require.Equal(t, http.StatusForbidden, code)

	reset, _ := call(http.MethodPut, base+`,"greetings":{}}`)
	require.Equal(t, defaults, reset)
	require.NotContains(t, storedSiteTheme(t), "greetings")
}

func TestSiteTheme_ReadErrorIs500(t *testing.T) {
	api := setupContributionAPI(t)
	require.NoError(t, db.DB.Migrator().DropTable("judge_miscconfig"))

	code, body := api.call("change", http.MethodGet, adminSiteTheme, "")
	require.Equal(t, http.StatusInternalServerError, code, body)

	code, theme := api.call("plain", http.MethodGet, publicSiteTheme, "")
	require.Equal(t, http.StatusOK, code, theme)
	require.JSONEq(t, `{"theme":"default","english_theme":"default","greetings":{}}`, theme)
}

// The preview answers for unsaved rows, to whoever may read the schedule, and stores nothing.
func TestSiteTheme_Preview(t *testing.T) {
	api := setupContributionAPI(t)
	storeSiteTheme(t, "noel")
	const path = adminSiteTheme + "/preview"
	body := `{"schedule":[{"theme":"tet","start":"2027-01-01","end":"2027-01-01","yearly":false,"lunar":true},` +
		`{"theme":"noel","start":"12-40","end":"12-41","yearly":true,"lunar":false}]}`
	for user, want := range map[string]int{
		"plain": http.StatusForbidden, "view": http.StatusOK, "change": http.StatusOK,
	} {
		code, raw := api.call(user, http.MethodPost, path, body)
		require.Equal(t, want, code, user)
		if code == http.StatusOK {
			require.JSONEq(t, `{"rows":[
				{"code":"","from":"2027-02-06","until":"2027-02-06","dated":{"start":"2027-01-01","end":"2027-01-01"},"switched":{"start":"2027-02-06","end":"2027-02-06"}},
				{"code":"date","from":"","until":"","dated":{"start":"","end":""},"switched":{"start":"","end":""}}],"clashes":[]}`, raw)
		}
	}
	// Neither route takes more than 100 rows.
	rows := func(n int) string {
		row := `{"theme":"noel","start":"12-24","end":"12-24","yearly":true,"lunar":false}`
		return `{"mode":"schedule","schedule":[` + strings.TrimSuffix(strings.Repeat(row+",", n), ",") + `]}`
	}
	for _, refused := range []string{`{}`, rows(101)} {
		code, _ := api.call("change", http.MethodPost, path, refused)
		require.Equal(t, http.StatusBadRequest, code)
		code, _ = api.call("change", http.MethodPut, adminSiteTheme, refused)
		require.Equal(t, http.StatusBadRequest, code)
	}
	code, _ := api.call("change", http.MethodPost, path, rows(100))
	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "noel", storedSiteTheme(t))
}
