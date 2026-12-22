package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const apiTokenSubmitError = "submissions with an API token are not allowed during a live contest"

// submitAPITokenJSON is submitJSONAt with the flag the auth middleware sets on
// every request authenticated by a 64-hex API token.
func submitAPITokenJSON(t *testing.T, userID uint, code, query, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	path := "/problem/" + code + "/submit"
	if query != "" {
		path += "?" + query
	}
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router := authedRouter(userID, http.MethodPost, "/problem/:code/submit", func(c *gin.Context) {
		c.Set("via_api_token", true)
		Submit(c)
	})
	router.ServeHTTP(w, req)
	return w
}

func requireAPITokenRefusal(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	require.Equal(t, http.StatusForbidden, w.Code, w.Body.String())
	var body struct{ Error string }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, apiTokenSubmitError, body.Error)
}

func TestSubmit_APITokenRefusedInLiveContest(t *testing.T) {
	fx := setupSubmitDB(t)
	liveContestPart(t, fx, restrictionProfileOf(t, fx.userID))

	w := submitAPITokenJSON(t, fx.userID, "FILE1", "contest=c1", restrictionSubmitBody)

	requireAPITokenRefusal(t, w)
	var n int64
	require.NoError(t, db.DB.Model(&models.Submission{}).Count(&n).Error)
	require.Zero(t, n, "no submission is created")
}

func TestSubmit_APITokenRefusedWithoutContestKey(t *testing.T) {
	fx := setupSubmitDB(t)
	liveContestPart(t, fx, restrictionProfileOf(t, fx.userID))

	// No ?contest= at all: the live participation still governs the submit.
	w := submitAPITokenJSON(t, fx.userID, "FILE1", "", restrictionSubmitBody)

	requireAPITokenRefusal(t, w)
	var n int64
	require.NoError(t, db.DB.Model(&models.Submission{}).Count(&n).Error)
	require.Zero(t, n, "no submission is created")
}

func TestSubmit_APITokenAllowedInVirtual(t *testing.T) {
	fx := setupSubmitDB(t)
	virtualContestPart(t, fx, restrictionProfileOf(t, fx.userID))

	w := submitAPITokenJSON(t, fx.userID, "FILE1", "contest=c2", restrictionSubmitBody)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestSubmit_APITokenAllowedWhenNotJoined(t *testing.T) {
	fx := setupSubmitDB(t)

	w := submitAPITokenJSON(t, fx.userID, "FILE1", "", restrictionSubmitBody)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestSubmit_SessionAllowedInLiveContest(t *testing.T) {
	fx := setupSubmitDB(t)
	liveContestPart(t, fx, restrictionProfileOf(t, fx.userID))

	// A browser session (no API-token flag) keeps submitting in a live contest.
	w := submitJSONAt(t, fx.userID, "FILE1", "contest=c1", restrictionSubmitBody)

	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
}