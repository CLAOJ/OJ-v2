// Package group provides Django-group (role) management services.
package group

import (
	"maps"
	"slices"
	"strings"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/namestyle"
	"gorm.io/gorm"
)

// GroupService manages Django groups (roles) and their permissions by
// writing rows into Django's own auth_group / auth_group_permissions /
// auth_user_groups tables -- exactly like Django admin does.
type GroupService struct{}

// NewGroupService creates a new GroupService instance.
func NewGroupService() *GroupService {
	return &GroupService{}
}

// ListGroups returns a summary of every group, the highest first.
func (s *GroupService) ListGroups() ([]GroupSummary, error) {
	groups, err := namestyle.Groups(db.DB)
	if err != nil {
		return nil, err
	}
	needs, err := auth.AdminAreaPermIDs(db.DB)
	if err != nil {
		return nil, err
	}
	count := func(model any, where ...any) (map[uint]int, error) {
		var rows []struct {
			GroupID uint
			N       int
		}
		q := db.DB.Model(model).Select("group_id, COUNT(*) AS n").Group("group_id")
		if len(where) > 0 {
			q = q.Where(where[0], where[1:]...)
		}
		err := q.Scan(&rows).Error
		out := make(map[uint]int, len(rows))
		for _, r := range rows {
			out[r.GroupID] = r.N
		}
		return out, err
	}
	perms, err := count(&models.AuthGroupPermission{})
	if err != nil {
		return nil, err
	}
	users, err := count(&models.AuthUserGroup{})
	if err != nil {
		return nil, err
	}
	admin, err := count(&models.AuthGroupPermission{}, "permission_id IN ?", needs)
	if err != nil {
		return nil, err
	}
	// Not those that the picker of this version does not show.
	ids, err := catalogueIDs(db.DB)
	if err != nil {
		return nil, err
	}
	ordinary := []uint{}
	for _, levels := range ordinaryPermissions(ids) {
		ordinary = slices.AppendSeq(ordinary, maps.Keys(levels))
	}
	marks, err := count(&models.PermissionMark{}, "group_id <> 0 AND permission_id IN ?", ordinary)
	if err != nil {
		return nil, err
	}
	result := make([]GroupSummary, len(groups))
	for i, g := range groups {
		result[i] = GroupSummary{
			ID: g.GroupID, Name: g.Name, NameStyle: g.Style,
			UserCount: users[g.GroupID], PermissionCount: perms[g.GroupID], NeedsAdmin: admin[g.GroupID] > 0,
			NewPermissions: marks[g.GroupID],
		}
	}
	return result, nil
}

// GetGroup returns full detail for a single group: its permission IDs and
// member users (id, username).
func (s *GroupService) GetGroup(id uint) (*GroupDetail, error) {
	var g models.AuthGroup
	if err := db.DB.First(&g, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrGroupNotFound
		}
		return nil, err
	}

	var permIDs []uint
	if err := db.DB.Model(&models.AuthGroupPermission{}).
		Where("group_id = ?", id).
		Pluck("permission_id", &permIDs).Error; err != nil {
		return nil, err
	}
	if permIDs == nil {
		permIDs = []uint{}
	}

	var users []GroupUser
	if err := db.DB.Table("auth_user").
		Select("judge_profile.id AS id, auth_user.username AS username").
		Joins("JOIN auth_user_groups ON auth_user_groups.user_id = auth_user.id").
		Joins("JOIN judge_profile ON judge_profile.user_id = auth_user.id").
		Where("auth_user_groups.group_id = ?", id).
		Order("auth_user.username ASC").
		Scan(&users).Error; err != nil {
		return nil, err
	}
	if users == nil {
		users = []GroupUser{}
	}

	detail := &GroupDetail{ID: g.ID, Name: g.Name, PermissionIDs: permIDs, Users: users}
	var err error
	if detail.NameStyle, err = styleOf(db.DB, id); err != nil {
		return nil, err
	}
	if detail.NewPermissionIDs, err = NewPermissionsOf(db.DB, Holder{GroupID: id}); err != nil {
		return nil, err
	}
	detail.Version = version(g.Name, detail.NameStyle, permIDs)
	needs, err := auth.AdminAreaPermIDs(db.DB)
	if err != nil {
		return nil, err
	}
	detail.NeedsAdmin = slices.ContainsFunc(permIDs, func(p uint) bool { return slices.Contains(needs, p) })
	for kind, n := range map[string]*int64{auth.AccessMissing: &detail.MissingAccess, auth.AccessExtra: &detail.ExtraAccess} {
		if err := auth.WhereAccess(membersOf(db.DB, id), kind, needs).Count(n).Error; err != nil {
			return nil, err
		}
	}
	return detail, nil
}

// ListMembers returns one page of a group's members, joined with
// judge_profile for points. Search matches username or email. Rows carry
// judge_profile.id, matching the id space of GroupDetail.Users and the
// /admin/user/:id routes.
func (s *GroupService) ListMembers(req ListMembersRequest) (*ListMembersResponse, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}
	if req.PageSize > 100 {
		req.PageSize = 100
	}

	var g models.AuthGroup
	if err := db.DB.First(&g, req.GroupID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrGroupNotFound
		}
		return nil, err
	}

	query := db.DB.Table("judge_profile").
		Joins("JOIN auth_user ON auth_user.id = judge_profile.user_id").
		Joins("JOIN auth_user_groups ON auth_user_groups.user_id = auth_user.id").
		Where("auth_user_groups.group_id = ?", req.GroupID)

	if req.Search != "" {
		searchPattern := "%" + req.Search + "%"
		query = query.Where("auth_user.username LIKE ? OR auth_user.email LIKE ?", searchPattern, searchPattern)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	members := []GroupMember{}
	if err := query.
		Select("judge_profile.id AS id, auth_user.username AS username, auth_user.email AS email, " +
			"auth_user.is_active AS is_active, judge_profile.points AS points").
		Order("auth_user.username ASC, judge_profile.id ASC").
		Offset((req.Page - 1) * req.PageSize).
		Limit(req.PageSize).
		Scan(&members).Error; err != nil {
		return nil, err
	}

	return &ListMembersResponse{
		GroupID:   g.ID,
		GroupName: g.Name,
		Members:   members,
		Total:     total,
		Page:      req.Page,
		PageSize:  req.PageSize,
	}, nil
}

// CreateGroup creates a new Django group with the given permission set.
func (s *GroupService) CreateGroup(name string, permissionIDs []uint) (*GroupSummary, error) {
	name = strings.TrimSpace(name)
	if err := checkName(name); err != nil {
		return nil, err
	}

	var existing models.AuthGroup
	if err := db.DB.Where("name = ?", name).First(&existing).Error; err == nil {
		return nil, ErrGroupNameExists
	}

	if len(permissionIDs) > 0 {
		if err := validatePermissionIDs(db.DB, permissionIDs); err != nil {
			return nil, err
		}
	}

	var g models.AuthGroup
	if err := db.InTx(db.DB, func(tx *gorm.DB) error {
		g = models.AuthGroup{Name: name}
		// The others first, so that the new one goes last.
		if err := placeAll(tx); err != nil {
			return err
		}
		if err := tx.Create(&g).Error; err != nil {
			return err
		}
		if len(permissionIDs) > 0 {
			if err := tx.Model(&g).Association("Permissions").Replace(idsToPermissions(permissionIDs)); err != nil {
				return err
			}
		}
		return placeAll(tx)
	}); err != nil {
		return nil, err
	}

	auth.BumpPermVersion()

	return &GroupSummary{
		ID:              g.ID,
		Name:            g.Name,
		UserCount:       0,
		PermissionCount: len(permissionIDs),
	}, nil
}

// ListPermissions returns every Django permission, with its full
// "{app_label}.{codename}" wire identity.
func (s *GroupService) ListPermissions() ([]PermissionInfo, error) {
	var rows []struct {
		ID       uint
		Name     string
		Codename string
		AppLabel string
		Model    string
	}
	err := db.DB.
		Table("auth_permission").
		Select("auth_permission.id AS id, auth_permission.name AS name, auth_permission.codename AS codename, " +
			"django_content_type.app_label AS app_label, django_content_type.model AS model").
		Joins("JOIN django_content_type ON django_content_type.id = auth_permission.content_type_id").
		Order("django_content_type.app_label ASC, auth_permission.codename ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]PermissionInfo, len(rows))
	for i, r := range rows {
		result[i] = PermissionInfo{
			ID:       r.ID,
			Codename: r.AppLabel + "." + r.Codename,
			Name:     r.Name,
			AppLabel: r.AppLabel,
			Model:    r.Model,
		}
	}
	return result, nil
}

// validatePermissionIDs verifies that every ID in ids refers to an existing
// auth_permission row. Without this check, GORM's Association("Permissions").
// Replace happily INSERTs a phantom near-empty auth_permission row for any
// unknown ID (on schemas without FK enforcement) or throws a 500 (where FKs
// are enforced), instead of failing cleanly. Duplicate IDs in the input are
// de-duplicated before comparing against the row count, so passing the same
// valid ID twice is not falsely rejected.
func validatePermissionIDs(tx *gorm.DB, ids []uint) error {
	unique := make(map[uint]struct{}, len(ids))
	for _, id := range ids {
		unique[id] = struct{}{}
	}

	var count int64
	if err := tx.Model(&models.AuthPermission{}).Where("id IN ?", ids).Count(&count).Error; err != nil {
		return err
	}
	if int(count) != len(unique) {
		return ErrUnknownPermissionID
	}
	return nil
}

// idsToPermissions builds the []models.AuthPermission slice GORM needs to
// reference existing auth_permission rows by primary key for
// Association("Permissions").Replace. Duplicate IDs are collapsed to a
// single entry: auth_group_permissions has no unique constraint on
// (group_id, permission_id), so handing GORM the same ID twice would insert
// two join rows for one permission.
func idsToPermissions(ids []uint) []models.AuthPermission {
	seen := make(map[uint]struct{}, len(ids))
	perms := make([]models.AuthPermission, 0, len(ids))
	for _, id := range ids {
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		perms = append(perms, models.AuthPermission{ID: id})
	}
	return perms
}
