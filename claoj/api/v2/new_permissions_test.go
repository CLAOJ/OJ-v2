package v2

import (
	"maps"
	"net/http"
	"sync"
	"testing"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/service/group"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// release starts the API once more with other permissions in the catalogue.
func release(t *testing.T, added map[string]auth.PermInfo) {
	t.Helper()
	before := auth.PermCatalogue
	t.Cleanup(func() { auth.PermCatalogue = before })
	auth.PermCatalogue = maps.Clone(before)
	maps.Copy(auth.PermCatalogue, added)
	require.NoError(t, group.NotePermissions(db.DB))
}

func permID(t *testing.T, codename string) uint {
	t.Helper()
	var p models.AuthPermission
	require.NoError(t, db.DB.Where("codename = ?", codename).First(&p).Error)
	return p.ID
}

func TestExamPermissionGroups_NewPermission(t *testing.T) {
	fx := setupPermissionGroups(t)
	require.NoError(t, group.NotePermissions(db.DB))
	fx.perms["view_ticket"], fx.perms["change_ticket"], fx.perms["delete_ticket"] = permID(t, "view_ticket"), permID(t, "change_ticket"), permID(t, "delete_ticket")
	manage := []string{"view_ticket", "change_ticket", "delete_ticket"}
	view, all, custom, none := fx.group("view", "view_ticket"), fx.group("all", manage...), fx.group("custom", "delete_ticket"), fx.group("none", "add_problem")
	second := fx.group("second", manage...)
	fx.access("ann", gin.H{"permission_ids": []uint{fx.perms["view_ticket"], fx.perms["change_ticket"], fx.perms["delete_ticket"]}}, http.StatusOK)

	var marks int64
	require.NoError(t, db.DB.Model(&models.PermissionMark{}).Count(&marks).Error)
	require.Zero(t, marks, "nothing is new on the first start")

	release(t, map[string]auth.PermInfo{
		"judge.merge_ticket": {Object: "tickets", Level: 2, NeedsAdmin: true},
		"judge.wipe_ticket":  {Object: "tickets"}, // special
	})
	merge := permID(t, "merge_ticket")
	require.NotZero(t, permID(t, "wipe_ticket"), "both can be chosen without a step by hand")
	waiting := func(path string) []any {
		return fx.do(http.MethodGet, path, nil, http.StatusOK)["new_permission_ids"].([]any)
	}
	at := func(id uint) string { return "/group/" + itoa(id) }
	require.Equal(t, []any{float64(merge)}, waiting(at(all)))
	require.Equal(t, []any{float64(merge)}, waiting(fx.at("ann", "")))
	for _, id := range []uint{view, custom, none} {
		require.Empty(t, waiting(at(id)))
	}
	require.NotContains(t, fx.do(http.MethodGet, at(all), nil, http.StatusOK)["permission_ids"], float64(merge), "nobody gets it by itself")
	counts := map[string]any{}
	for _, g := range fx.do(http.MethodGet, "/groups", nil, http.StatusOK)["data"].([]any) {
		counts[g.(map[string]any)["name"].(string)] = g.(map[string]any)["new_permissions"]
	}
	require.EqualValues(t, map[string]any{"view": 0.0, "all": 1.0, "custom": 0.0, "none": 0.0, "second": 1.0}, counts)

	// Another change keeps the mark, and so does the next start.
	fx.do(http.MethodPatch, at(all), gin.H{"name": "everything"}, http.StatusOK)
	require.NoError(t, group.NotePermissions(db.DB))
	require.Len(t, waiting(at(all)), 1)

	// Dismissed, and it does not come back.
	fx.do(http.MethodPatch, at(all), gin.H{"dismiss_permission_ids": []uint{merge}}, http.StatusOK)
	require.NoError(t, group.NotePermissions(db.DB))
	require.Empty(t, waiting(at(all)))

	// Granted, then taken away again: that is a decision too.
	ids := []uint{fx.perms["view_ticket"], fx.perms["change_ticket"], fx.perms["delete_ticket"]}
	fx.access("ann", gin.H{"permission_ids": append(ids, merge)}, http.StatusOK)
	require.Empty(t, waiting(fx.at("ann", "")))
	fx.access("ann", gin.H{"permission_ids": ids}, http.StatusOK)
	require.Empty(t, waiting(fx.at("ann", "")))

	// A group that leaves the level is not asked about it any more.
	fx.do(http.MethodPatch, at(second), gin.H{"permission_ids": ids[:1]}, http.StatusOK)
	require.Empty(t, waiting(at(second)))
}

func TestExamPermissionGroups_NewPermissionGoesWithItsGroup(t *testing.T) {
	fx := setupPermissionGroups(t)
	require.NoError(t, group.NotePermissions(db.DB))
	fx.perms["manage_achievements"] = permID(t, "manage_achievements")
	id := fx.group("badges", "manage_achievements")
	add := map[string]auth.PermInfo{
		"judge.sort_achievements":  {Object: "achievements", Level: 1},
		"judge.print_achievements": {Object: "achievements", Level: 1},
	}
	release(t, add)
	path := "/group/" + itoa(id)
	require.Len(t, fx.do(http.MethodGet, path, nil, http.StatusOK)["new_permission_ids"], 2)

	// One of the next release joins a level where two still wait.
	release(t, map[string]auth.PermInfo{"judge.paint_achievements": {Object: "achievements", Level: 1}})
	require.Len(t, fx.do(http.MethodGet, path, nil, http.StatusOK)["new_permission_ids"], 3)

	// A later release makes one special: the list counts what the picker shows.
	release(t, map[string]auth.PermInfo{"judge.paint_achievements": {Object: "achievements"}})
	groups := fx.do(http.MethodGet, "/groups", nil, http.StatusOK)["data"].([]any)
	require.EqualValues(t, 2, groups[0].(map[string]any)["new_permissions"])

	fx.do(http.MethodDelete, path, nil, http.StatusNoContent)
	var left int64
	require.NoError(t, db.DB.Model(&models.PermissionMark{}).Count(&left).Error)
	require.Zero(t, left)
}

// Replicas start at the same moment.
func TestExamPermissionGroups_NewPermissionOnTwoReplicas(t *testing.T) {
	fx := setupPermissionGroups(t)
	require.NoError(t, group.NotePermissions(db.DB))
	fx.perms["manage_achievements"] = permID(t, "manage_achievements")
	id := fx.group("badges", "manage_achievements")
	before := auth.PermCatalogue
	t.Cleanup(func() { auth.PermCatalogue = before })
	auth.PermCatalogue = maps.Clone(before)
	auth.PermCatalogue["judge.sort_achievements"] = auth.PermInfo{Object: "achievements", Level: 1}
	errs := make([]error, 3)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Go(func() { errs[i] = group.NotePermissions(db.DB) })
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}
	var n int64
	require.NoError(t, db.DB.Model(&models.AuthPermission{}).Where("codename = ?", "sort_achievements").Count(&n).Error)
	require.EqualValues(t, 1, n)
	require.Len(t, fx.do(http.MethodGet, "/group/"+itoa(id), nil, http.StatusOK)["new_permission_ids"], 1)
}
