package auth

import (
	"strings"

	"gorm.io/gorm"
)

// Admin area access is a switch on the person (auth_user.is_staff). It fits when
// people who hold a permission that needs the admin area have it, and others do
// not. Superusers always fit.
const (
	AccessMissing  = "missing"  // needs the admin area, cannot enter it
	AccessExtra    = "extra"    // can enter it, needs it for nothing
	AccessMismatch = "mismatch" // filter: either of them
)

// AccessFit is "", AccessMissing or AccessExtra.
func AccessFit(superuser, staff, needs bool) string {
	switch {
	case superuser || staff == needs:
		return ""
	case needs:
		return AccessMissing
	}
	return AccessExtra
}

// AdminAreaPermIDs are the auth_permission ids of the permissions that need the
// admin area, and 0, so that it can stand in an IN.
func AdminAreaPermIDs(db *gorm.DB) ([]uint, error) {
	var where []string
	var args []any
	for app, codenames := range AdminAreaPerms() {
		where = append(where, "(ct.app_label = ? AND p.codename IN ?)")
		args = append(args, app, codenames)
	}
	ids := []uint{}
	err := db.Table("auth_permission p").Joins("JOIN django_content_type ct ON ct.id = p.content_type_id").
		Where(strings.Join(where, " OR "), args...).Pluck("p.id", &ids).Error
	return append(ids, 0), err
}

const needsAdminSQL = `(EXISTS (SELECT 1 FROM auth_user_groups ug JOIN auth_group_permissions gp ON gp.group_id = ug.group_id
	WHERE ug.user_id = auth_user.id AND ug.group_id <> ? AND gp.permission_id IN ?)
	OR EXISTS (SELECT 1 FROM auth_user_user_permissions up WHERE up.user_id = auth_user.id AND up.permission_id IN ?))`

// WhereNeedsAdmin keeps the rows of auth_user who need the admin area, as if
// they were not in withoutGroup (0 for none). ids come from AdminAreaPermIDs.
func WhereNeedsAdmin(q *gorm.DB, ids []uint, withoutGroup uint) *gorm.DB {
	return q.Where(needsAdminSQL, withoutGroup, ids, ids)
}

// WhereNeedsNoAdmin is the opposite of WhereNeedsAdmin.
func WhereNeedsNoAdmin(q *gorm.DB, ids []uint, withoutGroup uint) *gorm.DB {
	return q.Where("NOT "+needsAdminSQL, withoutGroup, ids, ids)
}

// WhereAccess keeps the rows of auth_user whose access does not fit in this way.
func WhereAccess(q *gorm.DB, kind string, ids []uint) *gorm.DB {
	q = q.Where("auth_user.is_superuser = ?", false)
	switch kind {
	case AccessMissing:
		return WhereNeedsAdmin(q.Where("auth_user.is_staff = ?", false), ids, 0)
	case AccessExtra:
		return WhereNeedsNoAdmin(q.Where("auth_user.is_staff = ?", true), ids, 0)
	}
	return q.Where("auth_user.is_staff <> "+needsAdminSQL, 0, ids, ids)
}
