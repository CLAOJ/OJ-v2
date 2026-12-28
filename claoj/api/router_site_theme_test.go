package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

const siteThemesPath = "/api/admin/site-themes"

// The whole router runs, so the permission gates and the audit log are tested too.
func TestSiteThemes_PermissionsAndAuditLog(t *testing.T) {
	f := setupContributionAPI(t)
	code, body := f.call("view", http.MethodGet, siteThemesPath, "")
	require.Equal(t, http.StatusOK, code, body)
	// What is read can be sent back.
	var settings map[string]any
	require.NoError(t, json.Unmarshal([]byte(body), &settings))
	settings["manual"] = "halloween"
	raw, err := json.Marshal(settings)
	require.NoError(t, err)

	for _, tc := range []struct {
		user, method string
		want         int
	}{
		{"", http.MethodGet, 401}, {"", http.MethodPut, 401},
		{"plain", http.MethodGet, 403}, {"plain", http.MethodPut, 403},
		{"view", http.MethodPut, 403},
	} {
		code, got := f.call(tc.user, tc.method, siteThemesPath, string(raw))
		require.Equal(t, tc.want, code, "%+v: %s", tc, got)
	}
	var rows int64
	require.NoError(t, db.DB.Model(&models.MiscConfig{}).Count(&rows).Error)
	require.Zero(t, rows, "a refused save stores nothing")

	code, body = f.call("change", http.MethodPut, siteThemesPath, string(raw))
	require.Equal(t, http.StatusOK, code, body)
	f.requireLogged("UPDATE", siteThemesPath)
	_, body = f.call("", http.MethodGet, "/api/site-theme", "")
	require.JSONEq(t, `{"theme":"halloween"}`, body, "guests see it")
}
