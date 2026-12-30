package v2

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/namestyle"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/CLAOJ/claoj/service/user"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The tests of permission groups run on SQLite, and on MariaDB with EXAM_TEST_DSN.

type permFixture struct {
	t        *testing.T
	router   *gin.Engine
	as       *models.AuthUser
	users    map[string]models.AuthUser
	profiles map[string]models.Profile
	groups   map[string]uint
	perms    map[string]uint
}

// Permissions that the tests give away. The first two need the admin area.
var fixturePerms = []string{"change_profile", "view_ticket", "add_problem", "edit_own_problem"}

func setupPermissionGroups(t *testing.T) *permFixture {
	t.Helper()
	oldDB, oldUsers, oldGroups := db.DB, userService, groupService
	t.Cleanup(func() { db.DB, userService, groupService = oldDB, oldUsers, oldGroups })
	db.DB, userService, groupService = openExamDB(t), nil, nil
	require.NoError(t, db.DB.AutoMigrate(models.OrganizationTables...))
	require.NoError(t, db.DB.AutoMigrate(
		&models.AuthUser{}, &models.AuthGroup{}, &models.DjangoContentType{}, &models.AuthPermission{},
		&models.AuthUserGroup{}, &models.AuthGroupPermission{}, &models.AuthUserPermission{}, &models.Profile{},
		&models.Organization{}, &models.ProfileOrganization{}, &models.OrganizationRequest{}, &models.OrganizationRight{},
		&models.Language{}, &models.WebAuthnCredential{}, &models.TotpDevice{}, &models.BackupCode{}, &models.UserPreference{},
		&models.UserRestriction{}, &models.UserRestrictionBaseline{}, &models.Notification{},
		&models.MiscConfig{}, &models.PermissionGroupSetting{}, &models.KnownPermission{}, &models.PermissionMark{}, &models.Rating{},
	))
	fx := &permFixture{t: t, users: map[string]models.AuthUser{}, profiles: map[string]models.Profile{},
		groups: map[string]uint{}, perms: map[string]uint{}}
	ct := models.DjangoContentType{AppLabel: "judge", Model: "x"}
	require.NoError(t, db.DB.Create(&ct).Error)
	for _, codename := range fixturePerms {
		p := models.AuthPermission{Name: codename, Codename: codename, ContentTypeID: ct.ID}
		require.NoError(t, db.DB.Create(&p).Error)
		fx.perms[codename] = p.ID
	}
	fx.user("root", true, true)
	fx.user("root2", true, true)
	for _, name := range []string{"ann", "ben", "cat"} {
		fx.user(name, false, false)
	}

	gin.SetMode(gin.TestMode)
	fx.router = gin.New()
	fx.router.Use(func(c *gin.Context) { c.Set("user_id", fx.as.ID) })
	r := fx.router
	r.GET("/groups", AdminGroupList)
	r.POST("/groups", AdminGroupCreate)
	r.GET("/group/:id", AdminGroupDetail)
	r.PATCH("/group/:id", AdminGroupUpdate)
	r.DELETE("/group/:id", AdminGroupDelete)
	r.GET("/group/:id/deletion", AdminGroupDeletion)
	r.POST("/group/:id/admin-access", AdminGroupFitAccess)
	r.POST("/group/:id/members", AdminGroupAddMember)
	r.DELETE("/group/:id/members/:userId", AdminGroupRemoveMember)
	r.PUT("/group-order", AdminGroupOrder)
	r.PUT("/user/:id/access", AdminUserSaveAccess)
	r.GET("/user/:id", AdminUserDetail)
	r.PATCH("/user/:id", AdminUserUpdate)
	r.GET("/users", AdminUserList)
	r.PUT("/name-style/:key/groups", AdminNameStyleGroups)
	r.PUT("/name-styles", AdminNameStylesUpdate)
	r.GET("/name-styles", NameStyles)
	fx.login("root")
	return fx
}

func (fx *permFixture) user(name string, staff, superuser bool) {
	u := models.AuthUser{Username: name, Email: name + "@example.com", IsActive: true, IsStaff: staff, IsSuperuser: superuser}
	require.NoError(fx.t, db.DB.Create(&u).Error)
	// Ids that differ, so that mixing them up is noticed.
	p := models.Profile{ID: u.ID + 100, UserID: u.ID, Timezone: "UTC", DisplayRank: namestyle.Automatic}
	require.NoError(fx.t, db.DB.Omit(clause.Associations).Create(&p).Error)
	fx.users[name], fx.profiles[name] = u, p
}

func (fx *permFixture) login(name string) { u := fx.users[name]; fx.as = &u }

func (fx *permFixture) do(method, path string, body any, status int) map[string]any {
	fx.t.Helper()
	raw := ""
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(fx.t, err)
		raw = string(b)
	}
	w := doRequest(fx.router, method, path, raw)
	require.Equal(fx.t, status, w.Code, "%s %s: %s", method, path, w.Body.String())
	return decodeBody(w)
}

func decodeBody(w *httptest.ResponseRecorder) map[string]any {
	out := map[string]any{}
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return out
}

func (fx *permFixture) group(name string, perms ...string) uint {
	fx.t.Helper()
	ids := []uint{}
	for _, p := range perms {
		ids = append(ids, fx.perms[p])
	}
	id := uint(fx.do(http.MethodPost, "/groups", gin.H{"name": name, "permission_ids": ids}, http.StatusCreated)["id"].(float64))
	fx.groups[name] = id
	return id
}

func (fx *permFixture) at(name, suffix string) string {
	return fmt.Sprintf("/user/%d%s", fx.profiles[name].ID, suffix)
}

func (fx *permFixture) access(name string, body gin.H, status int) map[string]any {
	fx.t.Helper()
	return fx.do(http.MethodPut, fx.at(name, "/access"), body, status)
}

func (fx *permFixture) account(name string) (u models.AuthUser, rank string) {
	fx.t.Helper()
	require.NoError(fx.t, db.DB.First(&u, fx.users[name].ID).Error)
	var p models.Profile
	require.NoError(fx.t, db.DB.First(&p, fx.profiles[name].ID).Error)
	return u, p.DisplayRank
}

// shown is the style of the name for every visitor, "" for none.
func (fx *permFixture) shown(name string) string {
	fx.t.Helper()
	body := fx.do(http.MethodGet, "/name-styles", nil, http.StatusOK)
	key, _ := body["users"].(map[string]any)[name].(string)
	require.Equal(fx.t, key, fx.do(http.MethodGet, fx.at(name, ""), nil, http.StatusOK)["name_style_shown"])
	return key
}

func (fx *permFixture) names(path string) []string {
	fx.t.Helper()
	out := []string{}
	for _, row := range fx.do(http.MethodGet, path, nil, http.StatusOK)["data"].([]any) {
		item := row.(map[string]any)
		if name, ok := item["username"].(string); ok {
			out = append(out, name)
		} else {
			out = append(out, item["name"].(string))
		}
	}
	return out
}

func TestExamPermissionGroups_OrderDecidesTheStyle(t *testing.T) {
	fx := setupPermissionGroups(t)
	a, b := fx.group("A"), fx.group("B")
	c := fx.group("0 last although first by name")
	require.Equal(t, []string{"A", "B", "0 last although first by name"}, fx.names("/groups"), "a new group goes last, also before anybody set an order")

	fx.do(http.MethodPut, "/group-order", gin.H{"ids": []uint{a, b, c}}, http.StatusOK)
	d := fx.group("00")
	require.Equal(t, []string{"A", "B", "0 last although first by name", "00"}, fx.names("/groups"), "a new group goes last")

	fx.do(http.MethodPatch, fmt.Sprintf("/group/%d", a), gin.H{"name_style": "teacher"}, http.StatusOK)
	fx.do(http.MethodPatch, fmt.Sprintf("/group/%d", b), gin.H{"name_style": "staff"}, http.StatusOK)
	fx.access("ann", gin.H{"group_ids": []uint{a, b}}, http.StatusOK)
	require.Equal(t, "teacher", fx.shown("ann"))
	fx.do(http.MethodPut, "/group-order", gin.H{"ids": []uint{d, b, a, c}}, http.StatusOK)
	require.Equal(t, "staff", fx.shown("ann"))
	require.Equal(t, "", fx.shown("ben"))

	for _, ids := range [][]uint{{a, b}, {a, a, b, c}, {a, b, c, 999}} {
		require.Equal(t, "changed", fx.do(http.MethodPut, "/group-order", gin.H{"ids": ids}, http.StatusConflict)["code"])
	}
	fx.do(http.MethodPatch, fmt.Sprintf("/group/%d", c), gin.H{"name_style": "admin"}, http.StatusBadRequest)
	fx.do(http.MethodPatch, fmt.Sprintf("/group/%d", c), gin.H{"name_style": "nope"}, http.StatusBadRequest)
}

func TestExamPermissionGroups_VersionStopsOverwriting(t *testing.T) {
	fx := setupPermissionGroups(t)
	url := fmt.Sprintf("/group/%d", fx.group("A", "add_problem"))
	version := fx.do(http.MethodGet, url, nil, http.StatusOK)["version"]
	fx.do(http.MethodPatch, url, gin.H{"version": version, "permission_ids": []uint{fx.perms["view_ticket"]}}, http.StatusOK)
	require.Equal(t, "changed", fx.do(http.MethodPatch, url, gin.H{"version": version, "name": "B"}, http.StatusConflict)["code"])
	detail := fx.do(http.MethodGet, url, nil, http.StatusOK)
	require.Equal(t, "A", detail["name"])
	require.Equal(t, true, detail["needs_admin"])
	// A refused part takes the rest with it.
	fx.do(http.MethodPatch, url, gin.H{"name": "B", "permission_ids": []uint{999}}, http.StatusBadRequest)
	fx.do(http.MethodPatch, url, gin.H{"name": "B", "name_style": "nope"}, http.StatusBadRequest)
	require.Equal(t, detail, fx.do(http.MethodGet, url, nil, http.StatusOK))
}

func TestExamPermissionGroups_AccessIsAllOrNothing(t *testing.T) {
	fx := setupPermissionGroups(t)
	g := fx.group("A", "view_ticket")
	fx.access("ann", gin.H{"is_staff": true, "group_ids": []uint{g}, "permission_ids": []uint{fx.perms["add_problem"]}, "name_style": "tst24"}, http.StatusOK)
	u, rank := fx.account("ann")
	require.True(t, u.IsStaff)
	require.Equal(t, "tst24", rank)

	for _, bad := range []gin.H{
		{"is_staff": false, "group_ids": []uint{999}},
		{"is_staff": false, "group_ids": []uint{}, "permission_ids": []uint{999}},
		{"is_staff": false, "group_ids": []uint{}, "name_style": "nope"},
		{"is_staff": false, "group_ids": []uint{}, "name_style": "admin"},
		{"is_staff": false, "group_ids": []uint{}, "name_style": "banned"},
	} {
		fx.access("ann", bad, http.StatusBadRequest)
		u, rank = fx.account("ann")
		require.True(t, u.IsStaff)
		require.Equal(t, "tst24", rank)
		detail := fx.do(http.MethodGet, fx.at("ann", ""), nil, http.StatusOK)
		require.Len(t, detail["groups"], 1)
		require.Len(t, detail["permissions"], 1)
	}

	fx.login("ann")
	fx.access("ann", gin.H{"is_superuser": true}, http.StatusForbidden)
	fx.login("root")
	fx.access("root", gin.H{"is_superuser": false}, http.StatusBadRequest)
	// Superusers always enter the admin area.
	fx.access("ben", gin.H{"is_superuser": true, "is_staff": false}, http.StatusOK)
	u, _ = fx.account("ben")
	require.True(t, u.IsStaff && u.IsSuperuser)
}

func TestExamPermissionGroups_AdminAccessThatDoesNotFit(t *testing.T) {
	fx := setupPermissionGroups(t)
	admin, plain := fx.group("needs", "view_ticket", "add_problem"), fx.group("plain", "add_problem")
	fx.access("ann", gin.H{"group_ids": []uint{admin}}, http.StatusOK)                                             // missing
	fx.access("ben", gin.H{"is_staff": true, "group_ids": []uint{plain}}, http.StatusOK)                           // extra
	fx.access("cat", gin.H{"is_staff": true, "permission_ids": []uint{fx.perms["change_profile"]}}, http.StatusOK) // fits by a direct permission

	require.ElementsMatch(t, []string{"ann"}, fx.names("/users?access=missing"))
	require.ElementsMatch(t, []string{"ben"}, fx.names("/users?access=extra"))
	require.ElementsMatch(t, []string{"ann", "ben"}, fx.names("/users?access=mismatch"))
	require.Len(t, fx.names("/users"), 5)
	fx.do(http.MethodGet, "/users?access=other", nil, http.StatusBadRequest)
	for _, row := range fx.do(http.MethodGet, "/users", nil, http.StatusOK)["data"].([]any) {
		item := row.(map[string]any)
		require.Equal(t, map[string]string{"ann": "missing", "ben": "extra"}[item["username"].(string)], item["access"])
	}

	adminURL := fmt.Sprintf("/group/%d", admin)
	require.EqualValues(t, 1, fx.do(http.MethodGet, adminURL, nil, http.StatusOK)["missing_access"])
	require.EqualValues(t, 1, fx.do(http.MethodPost, adminURL+"/admin-access", gin.H{"is_staff": true}, http.StatusOK)["changed"])
	u, _ := fx.account("ann")
	require.True(t, u.IsStaff)
	require.EqualValues(t, 0, fx.do(http.MethodPost, adminURL+"/admin-access", gin.H{"is_staff": false}, http.StatusOK)["changed"], "ann needs it")

	// With the group both go: cat keeps it for the direct permission, ann loses it.
	fx.do(http.MethodPost, adminURL+"/members", gin.H{"user_id": fx.profiles["cat"].ID}, http.StatusNoContent)
	preview := fx.do(http.MethodGet, adminURL+"/deletion", nil, http.StatusOK)
	require.EqualValues(t, 2, preview["members"])
	require.EqualValues(t, 1, preview["extra_access"])
	fx.do(http.MethodDelete, adminURL+"?remove_access=true", nil, http.StatusNoContent)
	ann, _ := fx.account("ann")
	cat, _ := fx.account("cat")
	ben, _ := fx.account("ben")
	require.False(t, ann.IsStaff)
	require.True(t, cat.IsStaff)
	require.True(t, ben.IsStaff, "not a member")

	plainURL := fmt.Sprintf("/group/%d", plain)
	fx.do(http.MethodPost, plainURL+"/members", gin.H{"user_id": fx.profiles["ann"].ID, "is_staff": true}, http.StatusNoContent)
	ann, _ = fx.account("ann")
	require.True(t, ann.IsStaff)
	fx.do(http.MethodDelete, fmt.Sprintf("%s/members/%d?is_staff=false", plainURL, fx.profiles["ann"].ID), nil, http.StatusNoContent)
	ann, _ = fx.account("ann")
	require.False(t, ann.IsStaff)
}

func TestExamPermissionGroups_TiedStyles(t *testing.T) {
	fx := setupPermissionGroups(t)
	g, other := fx.group("A"), fx.group("B")
	fx.access("ann", gin.H{"name_style": "teacher"}, http.StatusOK)
	fx.access("ben", gin.H{"name_style": "teacher", "group_ids": []uint{g}}, http.StatusOK)

	conflict := fx.do(http.MethodPut, "/name-style/teacher/groups", gin.H{"group_ids": []uint{g}}, http.StatusConflict)
	require.Equal(t, "style_in_use", conflict["code"])
	require.EqualValues(t, 1, conflict["count"])
	require.Equal(t, []any{"ann"}, conflict["usernames"])
	require.Equal(t, "teacher", fx.shown("ann"), "nothing changed")
	fx.do(http.MethodPut, "/name-style/teacher/groups", gin.H{"group_ids": []uint{g}, "confirm": true}, http.StatusOK)
	require.Equal(t, "", fx.shown("ann"))
	require.Equal(t, "teacher", fx.shown("ben"))

	require.Equal(t, "style_not_allowed", fx.access("ann", gin.H{"name_style": "teacher"}, http.StatusBadRequest)["code"])
	fx.do(http.MethodPatch, fx.at("ann", ""), gin.H{"display_rank": "teacher"}, http.StatusBadRequest)
	// Group and style in one save.
	fx.access("ann", gin.H{"name_style": "teacher", "group_ids": []uint{g}}, http.StatusOK)
	// Leaving the group ends the choice, also when coming back.
	fx.access("ann", gin.H{"group_ids": []uint{}}, http.StatusOK)
	_, rank := fx.account("ann")
	require.Equal(t, namestyle.Automatic, rank)
	// None hides the style of the group.
	fx.access("ben", gin.H{"name_style": "none"}, http.StatusOK)
	require.Equal(t, "", fx.shown("ben"))

	// Superusers show "admin" by default and may choose.
	require.Equal(t, "admin", fx.shown("root2"))
	fx.access("root2", gin.H{"name_style": "tst24"}, http.StatusOK)
	require.Equal(t, "tst24", fx.shown("root2"))
	fx.access("root2", gin.H{"name_style": "none"}, http.StatusOK)
	require.Equal(t, "", fx.shown("root2"))

	fx.do(http.MethodPut, "/name-style/teacher/groups", gin.H{"group_ids": []uint{other}}, http.StatusOK)
	require.Equal(t, "", fx.do(http.MethodGet, fmt.Sprintf("/group/%d", g), nil, http.StatusOK)["name_style"])
	fx.do(http.MethodPut, "/name-style/banned/groups", gin.H{"group_ids": []uint{other}}, http.StatusBadRequest)
	fx.login("ann")
	fx.do(http.MethodPut, "/name-style/teacher/groups", gin.H{"group_ids": []uint{}}, http.StatusForbidden)
}

func TestExamPermissionGroups_RemovedAndBuiltInStyles(t *testing.T) {
	fx := setupPermissionGroups(t)
	g := fx.group("A")
	fx.do(http.MethodPatch, fmt.Sprintf("/group/%d", g), gin.H{"name_style": "teacher"}, http.StatusOK)
	fx.access("ann", gin.H{"name_style": "tst24"}, http.StatusOK)

	look := map[string]namestyle.Style{"admin": {Bold: true}, "banned": {Strike: true}, "restricted": {Prefix: "⛔"}}
	fx.do(http.MethodPut, "/name-styles", look, http.StatusOK)
	_, rank := fx.account("ann")
	require.Equal(t, namestyle.Automatic, rank)
	require.Equal(t, "", fx.do(http.MethodGet, fmt.Sprintf("/group/%d", g), nil, http.StatusOK)["name_style"])

	delete(look, "banned")
	fx.do(http.MethodPut, "/name-styles", look, http.StatusBadRequest)
	look["banned"] = namestyle.Style{}
	fx.do(http.MethodPut, "/name-styles", look, http.StatusBadRequest)
	// A row from before without the built-in ones is filled up.
	require.NoError(t, db.DB.Model(&models.MiscConfig{}).Where("`key` = ?", namestyle.ConfigKey).Update("value", `{"tst24":{"bold":true}}`).Error)
	cache.Forget(namestyle.ConfigKey)
	require.Len(t, fx.do(http.MethodGet, "/name-styles", nil, http.StatusOK)["styles"], 4)
}

func TestExamPermissionGroups_BannedPeopleGetTheStyle(t *testing.T) {
	fx := setupPermissionGroups(t)
	fx.access("ann", gin.H{"name_style": "tst24"}, http.StatusOK)
	id := fx.profiles["ann"].ID
	require.NoError(t, getUserService().BanUser(user.BanUserRequest{UserID: id, Reason: "x"}))
	cache.Forget(namestyle.ConfigKey)
	require.Equal(t, "banned", fx.shown("ann"))
	require.Equal(t, "banned", fx.do(http.MethodGet, fx.at("ann", ""), nil, http.StatusOK)["name_style_locked"])
	fx.access("ann", gin.H{"name_style": "tst24"}, http.StatusConflict)
	fx.do(http.MethodPatch, fx.at("ann", ""), gin.H{"display_rank": "tst24"}, http.StatusConflict)
	require.NoError(t, getUserService().UnbanUser(user.UnbanUserRequest{UserID: id}))
	cache.Forget(namestyle.ConfigKey)
	require.Equal(t, "tst24", fx.shown("ann"))
}

func TestExamPermissionGroups_OneSuperuserStays(t *testing.T) {
	fx := setupPermissionGroups(t)
	now := time.Now()
	keep := func(name string) error {
		return db.InTx(db.DB, func(tx *gorm.DB) error { return restriction.KeepSuperuser(tx, fx.users[name].ID, now) })
	}
	require.NoError(t, keep("root"))
	require.NoError(t, keep("ann"))
	require.NoError(t, getUserService().BanUser(user.BanUserRequest{UserID: fx.profiles["root2"].ID, Reason: "x"}))
	require.ErrorIs(t, keep("root"), restriction.ErrLastSuperuser, "a banned superuser does not count")
	require.NoError(t, keep("root2"))
	fx.login("root2")
	require.Equal(t, "last_superuser", fx.access("root", gin.H{"is_superuser": false, "group_ids": []uint{}}, http.StatusConflict)["code"])

	id := fx.profiles["root"].ID
	no := false
	require.ErrorIs(t, getUserService().UpdateUser(user.UpdateUserRequest{UserID: id, IsActive: &no}), restriction.ErrLastSuperuser)
	require.ErrorIs(t, getUserService().UpdateUser(user.UpdateUserRequest{UserID: id, IsSuperuser: &no}), restriction.ErrLastSuperuser)
	require.ErrorIs(t, getUserService().DeleteUser(user.DeleteUserRequest{UserID: id}), restriction.ErrLastSuperuser)
	require.ErrorIs(t, getUserService().BanUser(user.BanUserRequest{UserID: id, Reason: "x"}), restriction.ErrLastSuperuser)
	var rows int64
	require.NoError(t, db.DB.Model(&models.UserRestriction{}).Where("user_id = ?", id).Count(&rows).Error)
	require.Zero(t, rows)
	root, _ := fx.account("root")
	require.True(t, root.IsActive && root.IsSuperuser)
}

// Two superusers who take the role from each other at the same moment.
func TestExamPermissionGroups_LastSuperusersAtOnce(t *testing.T) {
	if os.Getenv("EXAM_TEST_DSN") == "" {
		t.Skip("EXAM_TEST_DSN is not set")
	}
	for range 5 {
		fx := setupPermissionGroups(t)
		no := false
		errs := make([]error, 2)
		var wg sync.WaitGroup
		for i, name := range []string{"root", "root2"} {
			wg.Go(func() {
				errs[i] = getUserService().UpdateUser(user.UpdateUserRequest{UserID: fx.profiles[name].ID, IsSuperuser: &no})
			})
		}
		wg.Wait()
		require.True(t, (errs[0] == nil) != (errs[1] == nil), "%v", errs)
		var left int64
		require.NoError(t, db.DB.Model(&models.AuthUser{}).Where("is_superuser = ?", true).Count(&left).Error)
		require.EqualValues(t, 1, left)
	}
}

func TestAccessFit(t *testing.T) {
	require.Equal(t, "", auth.AccessFit(true, true, false))
	require.Equal(t, "", auth.AccessFit(false, true, true))
	require.Equal(t, "missing", auth.AccessFit(false, false, true))
	require.Equal(t, "extra", auth.AccessFit(false, true, false))
}
