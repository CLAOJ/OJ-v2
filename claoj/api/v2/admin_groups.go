package v2

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/cache"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/namestyle"
	"github.com/CLAOJ/claoj/restriction"
	"github.com/CLAOJ/claoj/service/group"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ============================================================
// ADMIN DJANGO GROUP (ROLE) & PERMISSION MANAGEMENT API
//
// Writes rows into Django's own auth_group / auth_group_permissions /
// auth_user_groups tables, exactly like Django admin does.
// ============================================================

// groupError answers with what went wrong in the group service.
func groupError(c *gin.Context, err error) {
	var inUse *namestyle.InUseError
	switch {
	case errors.As(err, &inUse):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error(), "code": "style_in_use", "count": inUse.Count, "usernames": inUse.Usernames})
	case errors.Is(err, group.ErrGroupNotFound):
		c.JSON(http.StatusNotFound, apiUserError("group not found"))
	case errors.Is(err, group.ErrUserNotFound):
		c.JSON(http.StatusNotFound, apiUserError("user not found"))
	case errors.Is(err, group.ErrGroupNameExists):
		c.JSON(http.StatusBadRequest, gin.H{"error": "group name already exists", "code": "name_taken"})
	case errors.Is(err, group.ErrGroupNameTooLong):
		c.JSON(http.StatusBadRequest, apiUserError("group name is too long"))
	case errors.Is(err, group.ErrEmptyGroupName):
		c.JSON(http.StatusBadRequest, apiUserError("group name cannot be empty"))
	case errors.Is(err, group.ErrUnknownPermissionID):
		c.JSON(http.StatusBadRequest, apiUserError("one or more permission IDs do not exist"))
	case errors.Is(err, group.ErrUnknownGroupID):
		c.JSON(http.StatusBadRequest, apiUserError("one or more group IDs do not exist"))
	case errors.Is(err, group.ErrUnknownStyle):
		c.JSON(http.StatusBadRequest, gin.H{"error": "this style does not exist or cannot belong to a group", "code": "unknown_style"})
	case errors.Is(err, group.ErrStyleNotAllowed):
		c.JSON(http.StatusBadRequest, gin.H{"error": "this person may not have the style", "code": "style_not_allowed"})
	case errors.Is(err, group.ErrStyleLocked):
		c.JSON(http.StatusConflict, gin.H{"error": "field_managed_by_restriction", "field": "display_rank"})
	case errors.Is(err, group.ErrChanged):
		c.JSON(http.StatusConflict, gin.H{"error": "somebody else changed this in the meantime", "code": "changed"})
	case errors.Is(err, restriction.ErrLastSuperuser):
		lastSuperuser(c)
	default:
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
	}
}

func lastSuperuser(c *gin.Context) {
	c.JSON(http.StatusConflict, gin.H{"error": restriction.ErrLastSuperuser.Error(), "code": "last_superuser"})
}

// needSuperuser answers 403 to everyone else.
func needSuperuser(c *gin.Context) bool {
	if auth.GetAccess(c).IsSuperuser {
		return true
	}
	c.JSON(http.StatusForbidden, apiUserError("superuser access required"))
	return false
}

// AdminGroupList - GET /api/admin/groups
func AdminGroupList(c *gin.Context) {
	groups, err := getGroupService().ListGroups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		ID              uint   `json:"id"`
		Name            string `json:"name"`
		UserCount       int    `json:"user_count"`
		PermissionCount int    `json:"permission_count"`
		NameStyle       string `json:"name_style"`
		NeedsAdmin      bool   `json:"needs_admin"`
		NewPermissions  int    `json:"new_permissions"`
	}
	items := make([]Item, len(groups))
	for i, g := range groups {
		items[i] = Item(g)
	}
	c.JSON(http.StatusOK, apiList(items))
}

// AdminGroupDetail - GET /api/admin/group/:id
func AdminGroupDetail(c *gin.Context) {
	var id uint
	if err := parseUint(c.Param("id"), &id); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid group id"))
		return
	}

	detail, err := getGroupService().GetGroup(id)
	if err != nil {
		if errors.Is(err, group.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("group not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type UserItem struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
	}
	users := make([]UserItem, len(detail.Users))
	for i, u := range detail.Users {
		users[i] = UserItem{ID: u.ID, Username: u.Username}
	}

	c.JSON(http.StatusOK, gin.H{
		"id":                 detail.ID,
		"name":               detail.Name,
		"permission_ids":     detail.PermissionIDs,
		"users":              users,
		"name_style":         detail.NameStyle,
		"needs_admin":        detail.NeedsAdmin,
		"version":            detail.Version,
		"missing_access":     detail.MissingAccess,
		"extra_access":       detail.ExtraAccess,
		"new_permission_ids": detail.NewPermissionIDs,
	})
}

// AdminGroupCreate - POST /api/admin/groups
func AdminGroupCreate(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}

	var input struct {
		Name          string `json:"name" binding:"required"`
		PermissionIDs []uint `json:"permission_ids"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	created, err := getGroupService().CreateGroup(input.Name, input.PermissionIDs)
	if err != nil {
		groupError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": created.ID, "name": created.Name})
}

// AdminGroupUpdate - PATCH /api/admin/group/:id
func AdminGroupUpdate(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}

	var id uint
	if err := parseUint(c.Param("id"), &id); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid group id"))
		return
	}

	var input struct {
		Name          *string `json:"name"`
		PermissionIDs *[]uint `json:"permission_ids"`
		NameStyle     *string `json:"name_style"`
		Dismiss       []uint  `json:"dismiss_permission_ids"`
		Version       string  `json:"version"`
		Confirm       bool    `json:"confirm"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	if err := getGroupService().UpdateGroup(id, group.Edit{
		Name: input.Name, PermissionIDs: input.PermissionIDs, NameStyle: input.NameStyle,
		Dismiss: input.Dismiss, Version: input.Version, Confirm: input.Confirm,
	}); err != nil {
		groupError(c, err)
		return
	}
	cache.Forget(namestyle.ConfigKey)

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// AdminGroupDelete - DELETE /api/admin/group/:id
func AdminGroupDelete(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}

	var id uint
	if err := parseUint(c.Param("id"), &id); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid group id"))
		return
	}

	if err := getGroupService().DeleteGroup(id, c.Query("remove_access") == "true"); err != nil {
		groupError(c, err)
		return
	}
	cache.Forget(namestyle.ConfigKey)

	c.Status(http.StatusNoContent)
}

// AdminPermissionList - GET /api/admin/permissions
func AdminPermissionList(c *gin.Context) {
	perms, err := getGroupService().ListPermissions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		ID       uint   `json:"id"`
		Codename string `json:"codename"`
		Name     string `json:"name"`
		AppLabel string `json:"app_label"`
		Model    string `json:"model"`
		// Where the picker shows it; no object when it is not offered.
		Object     string `json:"object,omitempty"`
		Level      int    `json:"level"` // 0 with an object: special, no level switches it on
		Danger     bool   `json:"danger"`
		NeedsAdmin bool   `json:"needs_admin"`
	}
	items := make([]Item, len(perms))
	for i, p := range perms {
		info := auth.PermCatalogue[p.Codename]
		items[i] = Item{
			ID: p.ID, Codename: p.Codename, Name: p.Name, AppLabel: p.AppLabel, Model: p.Model,
			Object: info.Object, Level: info.Level, Danger: info.Danger, NeedsAdmin: info.NeedsAdmin,
		}
	}
	out := apiList(items)
	out["objects"] = auth.PermObjects
	c.JSON(http.StatusOK, out)
}

// resolveAuthUserID resolves the :id route param used across the
// /admin/user/:id/... family (a judge_profile.id, per the established
// convention in admin_users_roles.go) to the corresponding auth_user.id --
// the identity Django's auth_user_groups join table actually stores.
// Returns (authUserID, true) on success; on failure it has already written
// the error response and the caller must return.
func resolveAuthUserID(c *gin.Context, profileID uint) (uint, bool) {
	var profile models.Profile
	if err := db.DB.Select("user_id").First(&profile, profileID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("user not found"))
			return 0, false
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return 0, false
	}
	return profile.UserID, true
}

// AdminUserAddGroup - POST /api/admin/user/:id/groups
func AdminUserAddGroup(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}

	var profileID uint
	if err := parseUint(c.Param("id"), &profileID); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid user id"))
		return
	}

	var input struct {
		GroupID uint `json:"group_id" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	authUserID, ok := resolveAuthUserID(c, profileID)
	if !ok {
		return
	}

	if err := getGroupService().SetMembership(authUserID, input.GroupID, true, nil); err != nil {
		groupError(c, err)
		return
	}
	cache.Forget(namestyle.ConfigKey)

	c.Status(http.StatusNoContent)
}

// AdminUserRemoveGroup - DELETE /api/admin/user/:id/groups/:groupId
func AdminUserRemoveGroup(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}

	var profileID uint
	if err := parseUint(c.Param("id"), &profileID); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid user id"))
		return
	}
	var groupID uint
	if err := parseUint(c.Param("groupId"), &groupID); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid group id"))
		return
	}

	authUserID, ok := resolveAuthUserID(c, profileID)
	if !ok {
		return
	}

	if err := getGroupService().SetMembership(authUserID, groupID, false, nil); err != nil {
		groupError(c, err)
		return
	}
	cache.Forget(namestyle.ConfigKey)

	c.Status(http.StatusNoContent)
}

// AdminGroupMembers - GET /api/admin/group/:id/members
//
// Paginated member list (search by username or email). Readable by any
// staff member; membership mutations stay superuser-only.
func AdminGroupMembers(c *gin.Context) {
	var groupID uint
	if err := parseUint(c.Param("id"), &groupID); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid group id"))
		return
	}
	page, pageSize := parsePagination(c)

	resp, err := getGroupService().ListMembers(group.ListMembersRequest{
		GroupID:  groupID,
		Page:     page,
		PageSize: pageSize,
		Search:   c.Query("search"),
	})
	if err != nil {
		if errors.Is(err, group.ErrGroupNotFound) {
			c.JSON(http.StatusNotFound, apiUserError("group not found"))
			return
		}
		c.JSON(http.StatusInternalServerError, apiError(err.Error()))
		return
	}

	type Item struct {
		ID       uint    `json:"id"`
		Username string  `json:"username"`
		Email    string  `json:"email"`
		IsActive bool    `json:"is_active"`
		Points   float64 `json:"points"`
	}
	items := make([]Item, len(resp.Members))
	for i, m := range resp.Members {
		items[i] = Item{ID: m.ID, Username: m.Username, Email: m.Email, IsActive: m.IsActive, Points: m.Points}
	}

	out := PaginationResponseWithPage(items, resp.Total, resp.Page, resp.PageSize)
	out["group_id"] = resp.GroupID
	out["group_name"] = resp.GroupName
	c.JSON(http.StatusOK, out)
}

// AdminGroupAddMember - POST /api/admin/group/:id/members
//
// Body: {"user_id": <judge_profile.id>}. Additive rather than a PUT replace:
// replacing the set would delete and recreate every membership row, which is
// racy for large groups and wipes members added concurrently.
func AdminGroupAddMember(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}

	var groupID uint
	if err := parseUint(c.Param("id"), &groupID); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid group id"))
		return
	}

	var input struct {
		// UserID is a judge_profile.id (the id the admin user APIs and
		// pickers return), not an auth_user.id.
		UserID uint `json:"user_id" binding:"required"`
		// IsStaff also sets admin area access.
		IsStaff *bool `json:"is_staff"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, apiBindError(err))
		return
	}

	authUserID, ok := resolveAuthUserID(c, input.UserID)
	if !ok {
		return
	}

	if err := getGroupService().SetMembership(authUserID, groupID, true, input.IsStaff); err != nil {
		groupError(c, err)
		return
	}
	cache.Forget(namestyle.ConfigKey)

	c.Status(http.StatusNoContent)
}

// AdminGroupRemoveMember - DELETE /api/admin/group/:id/members/:userId
//
// :userId is a judge_profile.id, like AdminGroupAddMember's body.
func AdminGroupRemoveMember(c *gin.Context) {
	if !needSuperuser(c) {
		return
	}

	var groupID uint
	if err := parseUint(c.Param("id"), &groupID); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid group id"))
		return
	}
	var profileID uint
	if err := parseUint(c.Param("userId"), &profileID); err != nil {
		c.JSON(http.StatusBadRequest, apiUserError("invalid user id"))
		return
	}

	// ?is_staff=false also takes admin area access.
	var staff *bool
	if v, err := strconv.ParseBool(c.Query("is_staff")); err == nil {
		staff = &v
	}

	authUserID, ok := resolveAuthUserID(c, profileID)
	if !ok {
		return
	}

	if err := getGroupService().SetMembership(authUserID, groupID, false, staff); err != nil {
		groupError(c, err)
		return
	}
	cache.Forget(namestyle.ConfigKey)

	c.Status(http.StatusNoContent)
}
