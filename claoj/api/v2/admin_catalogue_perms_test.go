package v2

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/namestyle"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// Languages, licences, problem types and problem groups follow their own
// permissions: one lets somebody do exactly its work, without being a superuser.
func TestExamPermissionGroups_CataloguePermissions(t *testing.T) {
	fx := setupPermissionGroups(t)
	require.NoError(t, db.DB.AutoMigrate(&models.Problem{}, &models.Submission{}, &models.License{}, &models.ProblemType{}, &models.ProblemGroup{}))
	r := fx.router
	r.POST("/languages", AdminLanguageCreate)
	r.PATCH("/language/:id", AdminLanguageUpdate)
	r.DELETE("/language/:id", AdminLanguageDelete)
	r.POST("/licenses", AdminLicenseCreate)
	r.PATCH("/license/:id", AdminLicenseUpdate)
	r.DELETE("/license/:id", AdminLicenseDelete)
	r.POST("/problem-types", AdminProblemTypeCreate)
	r.PATCH("/problem-type/:id", AdminProblemTypeUpdate)
	r.DELETE("/problem-type/:id", AdminProblemTypeDelete)
	r.POST("/problem-groups", AdminProblemGroupCreate)
	r.PATCH("/problem-group/:id", AdminProblemGroupUpdate)
	r.DELETE("/problem-group/:id", AdminProblemGroupDelete)

	var ct models.DjangoContentType
	require.NoError(t, db.DB.First(&ct).Error)
	ann := fx.users["ann"].ID
	only := func(codename string) {
		t.Helper()
		require.NoError(t, db.DB.Where("user_id = ?", ann).Delete(&models.AuthUserPermission{}).Error)
		if codename != "" {
			p := models.AuthPermission{Name: codename, Codename: codename, ContentTypeID: ct.ID}
			require.NoError(t, db.DB.Where("codename = ?", codename).FirstOrCreate(&p).Error)
			require.NoError(t, db.DB.Create(&models.AuthUserPermission{UserID: ann, PermissionID: p.ID}).Error)
		}
		auth.BumpPermVersion()
	}
	fx.login("ann")

	named := gin.H{"name": "new", "full_name": "New"}
	for _, c := range []struct {
		path, object, model string
		create              gin.H
	}{
		{"language", "language", "judge_language", gin.H{"key": "NEW", "name": "New", "common_name": "New", "ace": "x", "pygments": "x", "extension": "x"}},
		{"license", "license", "judge_license", gin.H{"key": "new", "name": "New", "link": "https://example.com"}},
		{"problem-type", "problemtype", "judge_problemtype", named},
		{"problem-group", "problemgroup", "judge_problemgroup", named},
	} {
		t.Run(c.path, func(t *testing.T) {
			count := func() (n int64) { require.NoError(t, db.DB.Table(c.model).Count(&n).Error); return }
			before := count()
			// The other two permissions of the object do not help.
			for _, perm := range []string{"", "change_", "delete_"} {
				if perm != "" {
					perm += c.object
				}
				only(perm)
				fx.do(http.MethodPost, "/"+c.path+"s", c.create, http.StatusForbidden)
			}
			require.Equal(t, before, count())
			only("add_" + c.object)
			fx.do(http.MethodPost, "/"+c.path+"s", c.create, http.StatusCreated)
			require.Equal(t, before+1, count())

			var id uint
			require.NoError(t, db.DB.Table(c.model).Select("MAX(id)").Scan(&id).Error)
			one := fmt.Sprintf("/%s/%d", c.path, id)
			field := "full_name"
			if c.create["full_name"] == nil {
				field = "name"
			}
			value := func() (v string) {
				require.NoError(t, db.DB.Table(c.model).Where("id = ?", id).Pluck(field, &v).Error)
				return
			}
			fx.do(http.MethodPatch, one, gin.H{field: "Changed"}, http.StatusForbidden)
			fx.do(http.MethodDelete, one, nil, http.StatusForbidden)
			require.Equal(t, "New", value())
			only("change_" + c.object)
			fx.do(http.MethodPatch, one, gin.H{field: "Changed"}, http.StatusOK)
			require.Equal(t, "Changed", value())
			fx.do(http.MethodDelete, one, nil, http.StatusForbidden)
			require.Equal(t, before+1, count())
			only("delete_" + c.object)
			fx.do(http.MethodPatch, one, gin.H{field: "Again"}, http.StatusForbidden)
			fx.do(http.MethodDelete, one, nil, http.StatusOK)
			require.Equal(t, before, count())
		})
	}
}

func TestExamPermissionGroups_AccessVersion(t *testing.T) {
	fx := setupPermissionGroups(t)
	a, b := fx.group("A"), fx.group("B")
	version := func() any { return fx.do(http.MethodGet, fx.at("ann", ""), nil, http.StatusOK)["access_version"] }
	first := version()
	second := fx.access("ann", gin.H{"version": first, "group_ids": []uint{a}, "is_staff": true}, http.StatusOK)["version"]
	require.NotEqual(t, first, second)
	require.Equal(t, second, version(), "the answer has the new version")

	// An editor that was opened before does not undo it, not even in part.
	require.Equal(t, "changed", fx.access("ann", gin.H{"version": first, "group_ids": []uint{b}, "name_style": "tst24"}, http.StatusConflict)["code"])
	u, rank := fx.account("ann")
	require.True(t, u.IsStaff)
	require.Equal(t, namestyle.Automatic, rank)
	require.Equal(t, second, version())
	fx.access("ann", gin.H{"group_ids": []uint{b}}, http.StatusOK)
}

func TestExamPermissionGroups_StyleSetVersionAndTies(t *testing.T) {
	fx := setupPermissionGroups(t)
	fx.group("A")
	fx.do(http.MethodPut, "/name-style/teacher/groups", gin.H{"group_ids": []uint{fx.groups["A"]}}, http.StatusOK)
	got := fx.do(http.MethodGet, "/name-styles", nil, http.StatusOK)
	styles, version := got["styles"].(map[string]any), got["version"].(string)
	without := func(key string) map[string]any { m := maps.Clone(styles); delete(m, key); return m }

	// ann may change site settings, but a style of a group is for superusers.
	fx.login("ann")
	require.Equal(t, "style_tied", fx.do(http.MethodPut, "/name-styles", without("teacher"), http.StatusForbidden)["code"])
	require.Equal(t, "teacher", fx.styleOf("A"))
	after := fx.do(http.MethodPut, "/name-styles?version="+version, without("tst24"), http.StatusOK)["version"]
	require.Equal(t, "changed", fx.do(http.MethodPut, "/name-styles?version="+version, styles, http.StatusConflict)["code"])
	require.Equal(t, after, fx.do(http.MethodGet, "/name-styles", nil, http.StatusOK)["version"])
	fx.login("root")
	fx.do(http.MethodPut, "/name-styles", without("teacher"), http.StatusOK)
	require.Equal(t, "", fx.styleOf("A"))
}

func (fx *permFixture) styleOf(groupName string) string {
	fx.t.Helper()
	return fx.do(http.MethodGet, fmt.Sprintf("/group/%d", fx.groups[groupName]), nil, http.StatusOK)["name_style"].(string)
}

func TestExamPermissionGroups_NameStylesAnswerIsNotSentTwice(t *testing.T) {
	fx := setupPermissionGroups(t)
	first := doRequest(fx.router, http.MethodGet, "/name-styles", "")
	req := httptest.NewRequest(http.MethodGet, "/name-styles", nil)
	req.Header.Set("If-None-Match", first.Header().Get("ETag"))
	w := httptest.NewRecorder()
	fx.router.ServeHTTP(w, req)
	require.Equal(t, http.StatusNotModified, w.Code)
	require.Empty(t, w.Body.String())
}

// The style chosen together with a mute is hidden by it, and comes back after.
func TestExamPermissionGroups_StyleAndMuteInOneSave(t *testing.T) {
	fx := setupPermissionGroups(t)
	fx.do(http.MethodPatch, fx.at("ann", ""), gin.H{"mute": true, "display_rank": "tst24"}, http.StatusOK)
	require.Equal(t, "restricted", fx.shown("ann"))
	require.Equal(t, "restricted", fx.do(http.MethodGet, fx.at("ann", ""), nil, http.StatusOK)["name_style_locked"])
	fx.do(http.MethodPatch, fx.at("ann", ""), gin.H{"mute": false}, http.StatusOK)
	require.Equal(t, "tst24", fx.shown("ann"))
}

// Somebody who left the group during a ban does not get its style back with the next visit.
func TestExamPermissionGroups_BanDoesNotKeepATiedStyle(t *testing.T) {
	fx := setupPermissionGroups(t)
	a := fx.group("A")
	fx.do(http.MethodPut, "/name-style/teacher/groups", gin.H{"group_ids": []uint{a}}, http.StatusOK)
	fx.access("ann", gin.H{"group_ids": []uint{a}, "name_style": "teacher"}, http.StatusOK)
	ann := fx.profiles["ann"].ID
	row, err := restriction.Issue(db.DB, restriction.IssueInput{ProfileID: ann, Kind: restriction.KindFull, Reason: "x"}, time.Now())
	require.NoError(t, err)
	fx.access("ann", gin.H{"group_ids": []uint{}}, http.StatusOK)
	require.NoError(t, restriction.Lift(db.DB, row.ID, nil, time.Now()))
	_, rank := fx.account("ann")
	require.Equal(t, namestyle.Automatic, rank)
}

func TestExamPermissionGroups_NamesOfGroups(t *testing.T) {
	fx := setupPermissionGroups(t)
	one := fmt.Sprintf("/group/%d", fx.group("A"))
	for _, name := range []string{"  ", strings.Repeat("é", 151)} {
		fx.do(http.MethodPost, "/groups", gin.H{"name": name}, http.StatusBadRequest)
		fx.do(http.MethodPatch, one, gin.H{"name": name}, http.StatusBadRequest)
	}
	require.Equal(t, "name_taken", fx.do(http.MethodPost, "/groups", gin.H{"name": " A "}, http.StatusBadRequest)["code"])
	fx.do(http.MethodPatch, one, gin.H{"name": " B "}, http.StatusOK)
	require.Equal(t, "B", fx.do(http.MethodGet, one, nil, http.StatusOK)["name"])
}

// Plain text would get around the checks of the styles.
func TestExamPermissionGroups_MiscConfigLeavesNameStylesAlone(t *testing.T) {
	fx := setupPermissionGroups(t)
	r := fx.router
	r.POST("/misc-configs", AdminMiscConfigCreate)
	r.PATCH("/misc-config/:id", AdminMiscConfigUpdate)
	r.DELETE("/misc-config/:id", AdminMiscConfigDelete)
	row := models.MiscConfig{Key: namestyle.ConfigKey, Value: "{}"}
	other := models.MiscConfig{Key: "other", Value: "1"}
	require.NoError(t, db.DB.Create(&row).Error)
	require.NoError(t, db.DB.Create(&other).Error)
	fx.do(http.MethodPost, "/misc-configs", gin.H{"key": namestyle.ConfigKey, "value": "{}"}, http.StatusBadRequest)
	fx.do(http.MethodPatch, fmt.Sprintf("/misc-config/%d", row.ID), gin.H{"value": "x"}, http.StatusBadRequest)
	fx.do(http.MethodDelete, fmt.Sprintf("/misc-config/%d", row.ID), nil, http.StatusBadRequest)
	fx.do(http.MethodPatch, fmt.Sprintf("/misc-config/%d", other.ID), gin.H{"key": namestyle.ConfigKey, "value": "x"}, http.StatusBadRequest)
	fx.do(http.MethodPatch, fmt.Sprintf("/misc-config/%d", other.ID), gin.H{"value": "2"}, http.StatusOK)
}

// Two people who save at the same moment with the same version: one of them is told.
func TestExamPermissionGroups_SameVersionAtOnce(t *testing.T) {
	fx := setupPermissionGroups(t)
	groups := []uint{fx.group("A"), fx.group("B")}
	put := func(path string, body any) int {
		raw, _ := json.Marshal(body)
		return doRequest(fx.router, http.MethodPut, path, string(raw)).Code
	}
	oneWins := func(try func(i int) int) {
		t.Helper()
		codes := make([]int, 2)
		var wg sync.WaitGroup
		for i := range codes {
			wg.Add(1)
			go func() { defer wg.Done(); codes[i] = try(i) }()
		}
		wg.Wait()
		require.ElementsMatch(t, []int{http.StatusOK, http.StatusConflict}, codes)
	}
	for range 10 {
		fx.access("ann", gin.H{"group_ids": []uint{}}, http.StatusOK)
		version := fx.do(http.MethodGet, fx.at("ann", ""), nil, http.StatusOK)["access_version"]
		oneWins(func(i int) int {
			return put(fx.at("ann", "/access"), gin.H{"version": version, "group_ids": groups[i : i+1]})
		})

		got := fx.do(http.MethodGet, "/name-styles", nil, http.StatusOK)
		oneWins(func(i int) int {
			styles := maps.Clone(got["styles"].(map[string]any))
			color := fmt.Sprintf("#%06d", rand.IntN(1000000))
			styles[fmt.Sprintf("new%d", i)] = gin.H{"color": color}
			styles["tst24"] = gin.H{"color": color}
			return put("/name-styles?version="+got["version"].(string), styles)
		})
	}
}
