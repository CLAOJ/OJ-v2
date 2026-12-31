package v2

import (
	"net/http"

	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/namestyle"
	"github.com/CLAOJ/claoj/service/group"
	"github.com/gin-gonic/gin"
)

// AdminUserSaveAccess - PUT /api/v2/admin/user/:id/access
//
// Everything that decides what a person may do and which style the name has, all
// or nothing. Fields that are left out stay as they are. :id is a judge_profile.id.
func AdminUserSaveAccess(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}
	// An app's token must not become a way to more rights.
	if c.GetBool("via_oauth") {
		c.JSON(http.StatusForbidden, apiUserError("changing rights needs you to sign in on the site"))
		return
	}
	var profileID uint
	if err := parseUint(c.Param("id"), &profileID); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid user id"))
		return
	}
	var input struct {
		IsSuperuser   *bool   `json:"is_superuser"`
		IsStaff       *bool   `json:"is_staff"`
		GroupIDs      *[]uint `json:"group_ids"`
		PermissionIDs *[]uint `json:"permission_ids"`
		NameStyle     *string `json:"name_style"`
		Dismiss       []uint  `json:"dismiss_permission_ids"`
		Version       string  `json:"version"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	authUserID, ok := resolveAuthUserID(c, profileID)
	if !ok {
		return
	}
	if authUserID == c.GetUint("user_id") && input.IsSuperuser != nil && !*input.IsSuperuser {
		c.JSON(http.StatusBadRequest, apiUserError("you cannot remove your own superuser status"))
		return
	}
	version, err := getGroupService().SaveAccess(profileID, group.Access(input))
	if err != nil {
		groupError(c, err)
		return
	}
	cache.Forget(namestyle.ConfigKey)
	c.JSON(http.StatusOK, gin.H{"success": true, "version": version})
}

// AdminGroupOrder - PUT /api/v2/admin/group-order
func AdminGroupOrder(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}
	var input struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	if err := getGroupService().Reorder(input.IDs); err != nil {
		groupError(c, err)
		return
	}
	cache.Forget(namestyle.ConfigKey)
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// AdminGroupDeletion - GET /api/v2/admin/group/:id/deletion
// What deleting the group brings about, to be shown before.
func AdminGroupDeletion(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}
	var id uint
	if err := parseUint(c.Param("id"), &id); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid group id"))
		return
	}
	d, err := getGroupService().PreviewDeletion(id)
	if err != nil {
		groupError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"members": d.Members, "extra_access": d.ExtraAccess, "freed_style": d.FreedStyle})
}

// AdminGroupFitAccess - POST /api/v2/admin/group/:id/admin-access
// Gives admin area access to members who miss it (is_staff true), or takes it
// from those whose permissions do not need it (false).
func AdminGroupFitAccess(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}
	var id uint
	if err := parseUint(c.Param("id"), &id); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid group id"))
		return
	}
	var input struct {
		IsStaff *bool `json:"is_staff" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}
	changed, err := getGroupService().FitAccess(id, *input.IsStaff)
	if err != nil {
		groupError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"changed": changed})
}
