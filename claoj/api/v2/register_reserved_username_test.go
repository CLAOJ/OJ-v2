package v2

import (
	"net/http"
	"testing"

	authHandlers "github.com/CLAOJ/claoj/api/v2/auth"
	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// "deleted_<number>" is the anonymized namespace self-service account deletion
// writes (api/v2/auth.DeleteAccount). If a live account could take such a name,
// the deletion of the account owning that id would fail with a duplicate key.
func TestRegister_RejectsReservedDeletedUsername(t *testing.T) {
	setupAdminUserCreateDB(t)
	authHandlers.OneTimeTokens = tokenstore.NewMemoryOneTime()
	oldSend := sendVerificationEmail
	sendVerificationEmail = func(string, string, string) error { return nil }
	t.Cleanup(func() { sendVerificationEmail = oldSend })

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/register", Register)
	reg := func(user, email string) int {
		return doRequest(r, http.MethodPost, "/register",
			`{"username":"`+user+`","email":"`+email+`","password":"GoodPass1"}`).Code
	}

	require.Equal(t, http.StatusBadRequest, reg("deleted_5", "reserved1@example.com"))
	require.Equal(t, http.StatusBadRequest, reg("Deleted_5", "reserved2@example.com"))
	require.Equal(t, http.StatusBadRequest, reg("DELETED_12", "reserved3@example.com"))

	var n int64
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("LOWER(username) LIKE ?", "deleted\\_%").Count(&n).Error)
	require.Zero(t, n, "a reserved username was registered")

	// The guard is exact: only "deleted_" + digits, case-insensitive.
	require.Equal(t, http.StatusCreated, reg("deleted_x", "allowed1@example.com"))
	require.Equal(t, http.StatusCreated, reg("deleted_5x", "allowed2@example.com"))
	require.Equal(t, http.StatusCreated, reg("undelated_5", "allowed3@example.com"))
}

// The admin creation door must refuse the same namespace, with the same error
// style as the invalid-username error it sits next to.
func TestAdminUserCreate_RejectsReservedDeletedUsername(t *testing.T) {
	setupAdminUserCreateDB(t)

	router := authedRouter(1, http.MethodPost, "/admin/users", AdminUserCreate)
	w := doRequest(router, http.MethodPost, "/admin/users",
		`{"username":"deleted_9","email":"reserved@example.com","password":"Passw0rdOK"}`)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	require.Contains(t, w.Body.String(), "reserved")

	var n int64
	require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("LOWER(username) LIKE ?", "deleted\\_%").Count(&n).Error)
	require.Zero(t, n, "a reserved username was created")
}

// The admin rename door can move a live account into the reserved namespace just
// as well, so it refuses too (service/user.UpdateUser).
func TestAdminUserUpdate_RejectsReservedDeletedUsername(t *testing.T) {
	setupAdminUserCreateDB(t)
	root, _ := seedAccount(t, "root", true, true)
	target, targetProfile := seedAccount(t, "renameme", false, false)

	router := authedRouter(root.ID, http.MethodPatch, "/admin/user/:id", AdminUserUpdate)
	w := doRequest(router, http.MethodPatch, profileURL(targetProfile, ""), `{"username":"deleted_3"}`)
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	var after models.AuthUser
	require.NoError(t, db.DB.First(&after, target.ID).Error)
	require.Equal(t, "renameme", after.Username)
}
