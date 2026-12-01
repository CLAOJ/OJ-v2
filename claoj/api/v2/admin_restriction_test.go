package v2

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// setupAdminRestrictionDB adds the restriction tables to the admin fixture and
// returns one superuser admin profile plus one ordinary target profile.
func setupAdminRestrictionDB(t *testing.T) (admin models.Profile, target models.Profile) {
	t.Helper()
	setupAdminSubmissionDB(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Notification{}))
	admin = seedRestrictionUser(t, "restrict-admin", true)
	target = seedRestrictionUser(t, "restrict-target", false)
	return admin, target
}

func seedRestrictionUser(t *testing.T, name string, superuser bool) models.Profile {
	t.Helper()
	u := models.AuthUser{Username: name, Password: "x", IsActive: true, IsSuperuser: superuser, DateJoined: time.Now()}
	require.NoError(t, db.DB.Create(&u).Error)
	p := models.Profile{UserID: u.ID, Timezone: "UTC", LanguageID: 1}
	require.NoError(t, db.DB.Create(&p).Error)
	return p
}

func adminRouter(userID uint, method, path string, handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Handle(method, path, func(c *gin.Context) {
		c.Set("user_id", userID)
	}, auth.RequirePerm("judge.restrict_user"), handler)
	return r
}

func callAdmin(t *testing.T, r *gin.Engine, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func userIDOf(t *testing.T, profileID uint) uint {
	t.Helper()
	var p models.Profile
	require.NoError(t, db.DB.Select("id", "user_id").First(&p, profileID).Error)
	return p.UserID
}

func TestAdminRestriction_CreateListLift(t *testing.T) {
	admin, target := setupAdminRestrictionDB(t)
	base := "/admin/user/" + strconv.Itoa(int(target.ID)) + "/restrictions"

	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/user/:id/restrictions", AdminRestrictionCreate),
		http.MethodPost, base, `{"kind":"submit","reason":"AI pastes","ends_at":"`+time.Now().Add(48*time.Hour).UTC().Format(time.RFC3339)+`"}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var created struct {
		ID   uint   `json:"id"`
		Kind string `json:"kind"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	require.NotZero(t, created.ID)
	require.Equal(t, restriction.KindSubmit, created.Kind)

	lw := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodGet, "/admin/user/:id/restrictions", AdminRestrictionList),
		http.MethodGet, base, "")
	require.Equal(t, http.StatusOK, lw.Code, lw.Body.String())
	var list struct {
		Data []struct {
			ID     uint   `json:"id"`
			Issue  string `json:"issuer"`
			Active bool   `json:"active"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(lw.Body.Bytes(), &list))
	require.Len(t, list.Data, 1)
	require.True(t, list.Data[0].Active)
	require.Equal(t, "restrict-admin", list.Data[0].Issue)

	liftPath := "/admin/restriction/" + strconv.Itoa(int(created.ID)) + "/lift"
	uw := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/restriction/:id/lift", AdminRestrictionLift),
		http.MethodPost, liftPath, "")
	require.Equal(t, http.StatusOK, uw.Code, uw.Body.String())

	var lifted models.UserRestriction
	require.NoError(t, db.DB.First(&lifted, created.ID).Error)
	require.NotNil(t, lifted.LiftedBy, "the lifting admin is recorded")
	require.Equal(t, admin.ID, *lifted.LiftedBy)

	lw = callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodGet, "/admin/user/:id/restrictions", AdminRestrictionList),
		http.MethodGet, base, "")
	require.NoError(t, json.Unmarshal(lw.Body.Bytes(), &list))
	require.False(t, list.Data[0].Active)
}

func TestAdminRestriction_RequiresPerm(t *testing.T) {
	_, target := setupAdminRestrictionDB(t)
	plain := seedRestrictionUser(t, "no-perm", false)

	w := callAdmin(t, adminRouter(userIDOf(t, plain.ID), http.MethodPost, "/admin/user/:id/restrictions", AdminRestrictionCreate),
		http.MethodPost, "/admin/user/"+strconv.Itoa(int(target.ID))+"/restrictions", `{"kind":"submit","reason":"x"}`)
	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestAdminRestriction_NotSelf(t *testing.T) {
	admin, _ := setupAdminRestrictionDB(t)
	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/user/:id/restrictions", AdminRestrictionCreate),
		http.MethodPost, "/admin/user/"+strconv.Itoa(int(admin.ID))+"/restrictions", `{"kind":"submit","reason":"x"}`)
	require.Equal(t, http.StatusBadRequest, w.Code)
	var n int64
	require.NoError(t, db.DB.Model(&models.UserRestriction{}).Count(&n).Error)
	require.Zero(t, n)
}

func TestAdminRestriction_BadSource(t *testing.T) {
	admin, target := setupAdminRestrictionDB(t)
	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/user/:id/restrictions", AdminRestrictionCreate),
		http.MethodPost, "/admin/user/"+strconv.Itoa(int(target.ID))+"/restrictions",
		`{"kind":"submit","reason":"x","source":"migrated"}`)
	require.Equal(t, http.StatusBadRequest, w.Code)
}

func adminBan(t *testing.T, admin, target models.Profile, body string) *httptest.ResponseRecorder {
	t.Helper()
	return callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/user/:id/ban", AdminUserBan),
		http.MethodPost, "/admin/user/"+strconv.Itoa(int(target.ID))+"/ban", body)
}

func TestAdminRestriction_NoSelfLift(t *testing.T) {
	admin, _ := setupAdminRestrictionDB(t)
	row, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: admin.ID, Kind: restriction.KindSubmit, Reason: "issued by another admin",
	}, time.Now())
	require.NoError(t, err)

	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/restriction/:id/lift", AdminRestrictionLift),
		http.MethodPost, "/admin/restriction/"+strconv.Itoa(int(row.ID))+"/lift", "")
	require.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())

	var lifted models.UserRestriction
	require.NoError(t, db.DB.First(&lifted, row.ID).Error)
	require.Nil(t, lifted.LiftedAt, "your own restriction stays until another admin lifts it")
}

func TestAdminUserBan_DaySetsEndsAt(t *testing.T) {
	admin, target := setupAdminRestrictionDB(t)
	w := adminBan(t, admin, target, `{"reason":"cool down","day":3}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var row models.UserRestriction
	require.NoError(t, db.DB.Where("user_id = ?", target.ID).First(&row).Error)
	require.Equal(t, restriction.KindFull, row.Kind)
	require.NotNil(t, row.EndsAt)
	require.WithinDuration(t, time.Now().Add(72*time.Hour), *row.EndsAt, time.Minute)
	require.NotNil(t, row.IssuedBy, "the acting admin is recorded")
	require.Equal(t, admin.ID, *row.IssuedBy)

	var u models.AuthUser
	require.NoError(t, db.DB.First(&u, target.UserID).Error)
	require.True(t, u.IsActive, "a timed ban keeps the account usable")
}

func TestAdminUserUnban_LiftsFull(t *testing.T) {
	admin, target := setupAdminRestrictionDB(t)
	require.Equal(t, http.StatusOK, adminBan(t, admin, target, `{"reason":"permanent"}`).Code)

	w := callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPost, "/admin/user/:id/unban", AdminUserUnban),
		http.MethodPost, "/admin/user/"+strconv.Itoa(int(target.ID))+"/unban", "")
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var row models.UserRestriction
	require.NoError(t, db.DB.Where("user_id = ?", target.ID).First(&row).Error)
	require.NotNil(t, row.LiftedAt)

	var u models.AuthUser
	require.NoError(t, db.DB.First(&u, target.UserID).Error)
	require.True(t, u.IsActive)
	var p models.Profile
	require.NoError(t, db.DB.First(&p, target.ID).Error)
	require.False(t, p.IsUnlisted)
	require.False(t, p.Mute)
}

func adminUpdateUser(t *testing.T, admin, target models.Profile, body string) *httptest.ResponseRecorder {
	t.Helper()
	return callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPatch, "/admin/user/:id", AdminUserUpdate),
		http.MethodPatch, "/admin/user/"+strconv.Itoa(int(target.ID)), body)
}

func TestAdminUserUpdate_UnchangedMuteIssuesNothing(t *testing.T) {
	admin, target := setupAdminRestrictionDB(t)
	ends := time.Now().Add(24 * time.Hour)
	_, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: target.ID, Kind: restriction.KindFull, Reason: "cool down", EndsAt: &ends,
	}, time.Now())
	require.NoError(t, err)

	var before int64
	require.NoError(t, db.DB.Model(&models.UserRestriction{}).Count(&before).Error)

	w := adminUpdateUser(t, admin, target, `{"mute":true}`)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var after int64
	require.NoError(t, db.DB.Model(&models.UserRestriction{}).Count(&after).Error)
	require.Equal(t, before, after, "echoing the derived mute must not issue a comment restriction")
}

func TestAdminUserUpdate_ManagedFieldConflict(t *testing.T) {
	admin, target := setupAdminRestrictionDB(t)
	ends := time.Now().Add(24 * time.Hour)
	_, err := restriction.Issue(db.DB, restriction.IssueInput{
		ProfileID: target.ID, Kind: restriction.KindFull, Reason: "cool down", EndsAt: &ends,
	}, time.Now())
	require.NoError(t, err)

	w := adminUpdateUser(t, admin, target, `{"display_rank":"teacher"}`)
	require.Equal(t, http.StatusConflict, w.Code, w.Body.String())
	var body struct {
		Error string `json:"error"`
		Field string `json:"field"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	require.Equal(t, "field_managed_by_restriction", body.Error)
	require.Equal(t, "display_rank", body.Field)

	// Echoing the derived value is not a change: the rest of the save lands.
	require.Equal(t, http.StatusOK,
		adminUpdateUser(t, admin, target, `{"display_rank":"banned","first_name":"New"}`).Code)
}

func TestAdminUserUpdate_MuteToggleUsesComment(t *testing.T) {
	admin, target := setupAdminRestrictionDB(t)
	path := "/admin/user/" + strconv.Itoa(int(target.ID))
	update := func(body string) *httptest.ResponseRecorder {
		return callAdmin(t, adminRouter(userIDOf(t, admin.ID), http.MethodPatch, "/admin/user/:id", AdminUserUpdate),
			http.MethodPatch, path, body)
	}

	require.Equal(t, http.StatusOK, update(`{"is_muted":true}`).Code)
	var row models.UserRestriction
	require.NoError(t, db.DB.Where("user_id = ? AND lifted_at IS NULL", target.ID).First(&row).Error)
	require.Equal(t, restriction.KindComment, row.Kind)
	require.NotNil(t, row.IssuedBy, "the acting admin is recorded")
	require.Equal(t, admin.ID, *row.IssuedBy)

	require.Equal(t, http.StatusOK, update(`{"is_muted":false}`).Code)
	var active int64
	require.NoError(t, db.DB.Model(&models.UserRestriction{}).
		Where("user_id = ? AND lifted_at IS NULL", target.ID).Count(&active).Error)
	require.Zero(t, active, "unmuting lifts the comment restriction")
	var p models.Profile
	require.NoError(t, db.DB.First(&p, target.ID).Error)
	require.False(t, p.Mute)
}