package integration_test

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CLAOJ/claoj/api"
	"github.com/CLAOJ/claoj/auditlog"
	"github.com/CLAOJ/claoj/integration"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// An import creates a problem and uploads a checker, so it needs the right to do
// both. The real router is used, so the guards are the mounted ones.
func TestPolygonImportAuthz(t *testing.T) {
	t.Chdir(t.TempDir())
	testDB := integration.SetupIntegrationDB(t)
	defer integration.CleanupDB(t, testDB)
	oldAudit := auditlog.Default
	auditlog.Default = auditlog.NewMemoryStore()
	t.Cleanup(func() { auditlog.Default = oldAudit })

	ct := models.DjangoContentType{AppLabel: "judge", Model: "problem"}
	require.NoError(t, testDB.DB.Create(&ct).Error)
	perms := map[string]uint{}
	for _, codename := range []string{"add_problem", "edit_own_problem", "edit_all_problem"} {
		perm := models.AuthPermission{Name: codename, ContentTypeID: ct.ID, Codename: codename}
		require.NoError(t, testDB.DB.Create(&perm).Error)
		perms[codename] = perm.ID
	}
	router := api.NewRouter()

	for _, tt := range []struct {
		user    string
		perms   []string
		super   bool
		allowed bool
	}{
		{user: "neither"},
		{user: "only_add", perms: []string{"add_problem"}},
		{user: "only_edit_own", perms: []string{"edit_own_problem"}},
		{user: "add_and_edit_own", perms: []string{"add_problem", "edit_own_problem"}, allowed: true},
		{user: "add_and_edit_all", perms: []string{"add_problem", "edit_all_problem"}, allowed: true},
		{user: "superuser", super: true, allowed: true},
	} {
		t.Run(tt.user, func(t *testing.T) {
			user := integration.CreateTestUser(testDB.DB, tt.user, "Password123!", true)
			makeStaff(t, testDB.DB, user.ID, tt.super, tt.super)
			for _, codename := range tt.perms {
				require.NoError(t, testDB.DB.Create(&models.AuthUserPermission{UserID: user.ID, PermissionID: perms[codename]}).Error)
			}
			token := loginToken(t, tt.user, "Password123!")

			for _, path := range []string{"/chunk", "/preview", ""} {
				var body bytes.Buffer
				mw := multipart.NewWriter(&body)
				require.NoError(t, mw.WriteField("upload_id", "0123456789abcdef0123456789abcdef"))
				require.NoError(t, mw.WriteField("index", "0"))
				part, err := mw.CreateFormFile("chunk", "blob")
				require.NoError(t, err)
				_, err = part.Write([]byte("slice"))
				require.NoError(t, err)
				require.NoError(t, mw.Close())

				req := httptest.NewRequest(http.MethodPost, "/api/admin/problems/import-polygon"+path, &body)
				req.Header.Set("Content-Type", mw.FormDataContentType())
				req.Header.Set("Authorization", "Bearer "+token)
				req.AddCookie(&http.Cookie{Name: "csrf_token", Value: "tok"})
				req.Header.Set("X-CSRF-Token", "tok")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, req)

				switch {
				case !tt.allowed:
					require.Equal(t, http.StatusForbidden, w.Code, "%s: %s", path, w.Body.String())
					require.Contains(t, w.Body.String(), "permission denied", "refused by the guard, not by CSRF")
				case path == "/chunk":
					require.Equal(t, http.StatusOK, w.Code, w.Body.String())
				default:
					// A form is no JSON body, so the handler itself refuses it.
					require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
				}
			}
		})
	}
}
