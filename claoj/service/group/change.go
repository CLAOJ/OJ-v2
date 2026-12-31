package group

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/namestyle"
	"github.com/CLAOJ/claoj/restriction"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var forUpdate = clause.Locking{Strength: "UPDATE"}

// membersOf selects the auth_user rows of a group.
func membersOf(tx *gorm.DB, groupID uint) *gorm.DB {
	return tx.Table("auth_user").
		Where("EXISTS (SELECT 1 FROM auth_user_groups m WHERE m.user_id = auth_user.id AND m.group_id = ?)", groupID)
}

func styleOf(tx *gorm.DB, groupID uint) (string, error) {
	var row models.PermissionGroupSetting
	err := tx.Where("group_id = ?", groupID).Limit(1).Find(&row).Error
	return row.Style, err
}

func version(name, style string, permissionIDs []uint) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%q %q %v", name, style, sorted(permissionIDs)))
	return hex.EncodeToString(sum[:8])
}

func lockGroup(tx *gorm.DB, id uint) (models.AuthGroup, error) {
	var g models.AuthGroup
	err := tx.Clauses(forUpdate).First(&g, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return g, ErrGroupNotFound
	}
	return g, err
}

// placeAll gives every group a row, so that setting a style or the order of one does not move the others.
func placeAll(tx *gorm.DB) error {
	groups, err := namestyle.Groups(tx)
	if err != nil {
		return err
	}
	var placed []uint
	if err := tx.Model(&models.PermissionGroupSetting{}).Clauses(forUpdate).Pluck("group_id", &placed).Error; err != nil {
		return err
	}
	last := 0
	if err := tx.Model(&models.PermissionGroupSetting{}).Select("COALESCE(MAX(position), 0)").Scan(&last).Error; err != nil {
		return err
	}
	for _, g := range groups {
		if slices.Contains(placed, g.GroupID) {
			continue
		}
		last++
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).
			Create(&models.PermissionGroupSetting{GroupID: g.GroupID, Position: last}).Error; err != nil {
			return err
		}
	}
	return nil
}

// checkName checks a name that is already trimmed.
func checkName(name string) error {
	if name == "" {
		return ErrEmptyGroupName
	}
	if utf8.RuneCountInString(name) > 150 { // auth_group.name
		return ErrGroupNameTooLong
	}
	return nil
}

func checkStyle(tx *gorm.DB, style string) error {
	if style == "" {
		return nil
	}
	styles, err := namestyle.Load(tx)
	if err != nil {
		return err
	}
	if _, ok := styles[style]; !ok || namestyle.IsBuiltIn(style) {
		return ErrUnknownStyle
	}
	return nil
}

// tie gives a style ("" for none) to groups. Unless confirmed it returns a
// namestyle.InUseError when people would lose a style that they chose.
func tie(tx *gorm.DB, style string, groupIDs []uint, confirm bool) error {
	if err := checkStyle(tx, style); err != nil {
		return err
	}
	if err := placeAll(tx); err != nil {
		return err
	}
	var touched []string
	if err := tx.Model(&models.PermissionGroupSetting{}).Where("group_id IN ?", groupIDs).Pluck("style", &touched).Error; err != nil {
		return err
	}
	if err := tx.Model(&models.PermissionGroupSetting{}).Where("group_id IN ?", groupIDs).Update("style", style).Error; err != nil {
		return err
	}
	return settleTied(tx, append(touched, style), confirm)
}

func settleTied(tx *gorm.DB, touched []string, confirm bool) error {
	if !confirm {
		if err := namestyle.CheckOutsiders(tx, touched...); err != nil {
			return err
		}
	}
	return namestyle.Settle(tx, 0)
}

// SetStyleGroups makes groupIDs the groups of an optional style.
func (s *GroupService) SetStyleGroups(style string, groupIDs []uint, confirm bool) error {
	return db.InTx(db.DB, func(tx *gorm.DB) error {
		if style == "" {
			return ErrUnknownStyle
		}
		if err := checkGroupIDs(tx, groupIDs); err != nil {
			return err
		}
		ids := append([]uint{0}, groupIDs...)
		if err := tx.Model(&models.PermissionGroupSetting{}).Where("style = ? AND group_id NOT IN ?", style, ids).
			Update("style", "").Error; err != nil {
			return err
		}
		return tie(tx, style, ids, confirm)
	})
}

func checkGroupIDs(tx *gorm.DB, ids []uint) error {
	var n int64
	if err := tx.Model(&models.AuthGroup{}).Where("id IN ?", append([]uint{0}, ids...)).Count(&n).Error; err != nil {
		return err
	}
	if int(n) != len(ids) {
		return ErrUnknownGroupID
	}
	return nil
}

// Reorder sets the order; ids are all groups, the highest first.
func (s *GroupService) Reorder(ids []uint) error {
	return db.InTx(db.DB, func(tx *gorm.DB) error {
		var all []uint
		if err := tx.Model(&models.AuthGroup{}).Order("id").Pluck("id", &all).Error; err != nil {
			return err
		}
		sorted := slices.Clone(ids)
		slices.Sort(sorted)
		if !slices.Equal(all, sorted) {
			return ErrChanged
		}
		if err := placeAll(tx); err != nil {
			return err
		}
		for i, id := range ids {
			if err := tx.Model(&models.PermissionGroupSetting{}).Where("group_id = ?", id).Update("position", i+1).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// Edit is a change of a group. Nil fields stay as they are; PermissionIDs replaces the whole set.
type Edit struct {
	Name          *string
	PermissionIDs *[]uint
	NameStyle     *string
	// Dismiss are new permissions that the group shall not get.
	Dismiss []uint
	// Version, when not empty, must be that of GroupDetail, or ErrChanged is returned.
	Version string
	// Confirm accepts that people lose a style (namestyle.InUseError).
	Confirm bool
}

// UpdateGroup applies all of the change or nothing.
func (s *GroupService) UpdateGroup(id uint, edit Edit) error {
	if edit.Name != nil {
		name := strings.TrimSpace(*edit.Name)
		edit.Name = &name
	}
	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		g, err := lockGroup(tx, id)
		if err != nil {
			return err
		}
		if edit.Version != "" {
			var ids []uint
			if err := tx.Model(&models.AuthGroupPermission{}).Where("group_id = ?", id).Pluck("permission_id", &ids).Error; err != nil {
				return err
			}
			style, err := styleOf(tx, id)
			if err != nil {
				return err
			}
			if edit.Version != version(g.Name, style, ids) {
				return ErrChanged
			}
		}
		if edit.PermissionIDs != nil && len(*edit.PermissionIDs) > 0 {
			if err := validatePermissionIDs(tx, *edit.PermissionIDs); err != nil {
				return err
			}
		}
		if edit.Name != nil && *edit.Name != g.Name {
			if err := checkName(*edit.Name); err != nil {
				return err
			}
			var taken int64
			if err := tx.Model(&models.AuthGroup{}).Where("name = ? AND id <> ?", *edit.Name, id).Count(&taken).Error; err != nil {
				return err
			}
			if taken > 0 {
				return ErrGroupNameExists
			}
			if err := tx.Model(&g).Update("name", *edit.Name).Error; err != nil {
				return err
			}
		}
		if edit.PermissionIDs != nil {
			if err := tx.Model(&g).Association("Permissions").Replace(idsToPermissions(*edit.PermissionIDs)); err != nil {
				return err
			}
		}
		if err := settleMarks(tx, Holder{GroupID: id}, edit.Dismiss); err != nil {
			return err
		}
		if edit.NameStyle != nil {
			current, err := styleOf(tx, id)
			if err != nil {
				return err
			}
			if current != *edit.NameStyle {
				return tie(tx, *edit.NameStyle, []uint{id}, edit.Confirm)
			}
		}
		return nil
	})
	if err == nil {
		auth.BumpPermVersion()
	}
	return err
}

// Deletion is what deleting a group brings about.
type Deletion struct {
	Members     int64
	ExtraAccess int64  // members who then need the admin area for nothing
	FreedStyle  string // style that then belongs to no group
}

func (s *GroupService) PreviewDeletion(id uint) (Deletion, error) {
	var d Deletion
	var g models.AuthGroup
	if err := db.DB.First(&g, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return d, ErrGroupNotFound
		}
		return d, err
	}
	if err := membersOf(db.DB, id).Count(&d.Members).Error; err != nil {
		return d, err
	}
	losing, err := losingNeed(db.DB, id)
	if err != nil {
		return d, err
	}
	d.ExtraAccess = int64(len(losing))
	style, err := styleOf(db.DB, id)
	if err != nil || style == "" {
		return d, err
	}
	var others int64
	err = db.DB.Model(&models.PermissionGroupSetting{}).Where("style = ? AND group_id <> ?", style, id).Count(&others).Error
	if others == 0 {
		d.FreedStyle = style
	}
	return d, err
}

// losingNeed are the members with admin area access who need it only because of this group.
func losingNeed(tx *gorm.DB, groupID uint) ([]uint, error) {
	needs, err := auth.AdminAreaPermIDs(tx)
	if err != nil {
		return nil, err
	}
	var ids []uint
	q := membersOf(tx, groupID).Where("auth_user.is_staff = ? AND auth_user.is_superuser = ?", true, false).
		Where("EXISTS (SELECT 1 FROM auth_group_permissions g WHERE g.group_id = ? AND g.permission_id IN ?)", groupID, needs)
	err = auth.WhereNeedsNoAdmin(q, needs, groupID).Pluck("auth_user.id", &ids).Error
	return ids, err
}

func setStaff(tx *gorm.DB, userIDs []uint, staff bool) error {
	for chunk := range slices.Chunk(userIDs, 500) {
		if err := tx.Model(&models.AuthUser{}).Where("id IN ? AND is_superuser = ?", chunk, false).Update("is_staff", staff).Error; err != nil {
			return err
		}
	}
	return nil
}

// DeleteGroup deletes a group with its permissions and memberships. removeAccess
// also takes admin area access from members who needed it only for this group.
func (s *GroupService) DeleteGroup(id uint, removeAccess bool) error {
	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		g, err := lockGroup(tx, id)
		if err != nil {
			return err
		}
		if removeAccess {
			losing, err := losingNeed(tx, id)
			if err != nil {
				return err
			}
			if err := setStaff(tx, losing, false); err != nil {
				return err
			}
		}
		if err := tx.Model(&g).Association("Permissions").Clear(); err != nil {
			return err
		}
		if err := tx.Where("group_id = ?", id).Delete(&models.AuthUserGroup{}).Error; err != nil {
			return err
		}
		for _, own := range []any{&models.PermissionGroupSetting{}, &models.PermissionMark{}} {
			if err := tx.Where("group_id = ?", id).Delete(own).Error; err != nil {
				return err
			}
		}
		if err := tx.Delete(&g).Error; err != nil {
			return err
		}
		return namestyle.Settle(tx, 0)
	})
	if err == nil {
		auth.BumpPermVersion()
	}
	return err
}

// SetMembership adds a user to a group or takes them out; both can be repeated.
// staff, when given, sets admin area access in the same step. userID is an auth_user.id.
func (s *GroupService) SetMembership(userID, groupID uint, member bool, staff *bool) error {
	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		var user models.AuthUser
		if err := tx.Clauses(forUpdate).Select("id").First(&user, userID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserNotFound
			}
			return err
		}
		if err := tx.Select("id").First(&models.AuthGroup{}, groupID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrGroupNotFound
			}
			return err
		}
		if member {
			join := models.AuthUserGroup{UserID: userID, GroupID: groupID}
			if err := tx.Where(join).FirstOrCreate(&join).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Where("user_id = ? AND group_id = ?", userID, groupID).Delete(&models.AuthUserGroup{}).Error; err != nil {
				return err
			}
			if err := namestyle.Settle(tx, userID); err != nil {
				return err
			}
		}
		if staff != nil {
			return setStaff(tx, []uint{userID}, *staff)
		}
		return nil
	})
	if err == nil {
		auth.BumpPermVersion()
	}
	return err
}

// FitAccess gives admin area access to the members who miss it, or takes it from
// those who need it for nothing. It returns how many changed.
func (s *GroupService) FitAccess(groupID uint, staff bool) (int, error) {
	changed := 0
	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		if _, err := lockGroup(tx, groupID); err != nil {
			return err
		}
		needs, err := auth.AdminAreaPermIDs(tx)
		if err != nil {
			return err
		}
		kind := auth.AccessExtra
		if staff {
			kind = auth.AccessMissing
		}
		var ids []uint
		if err := auth.WhereAccess(membersOf(tx, groupID), kind, needs).Pluck("auth_user.id", &ids).Error; err != nil {
			return err
		}
		changed = len(ids)
		return setStaff(tx, ids, staff)
	})
	if err == nil {
		auth.BumpPermVersion()
	}
	return changed, err
}

// Access is a change of everything that decides what a person may do. Nil fields stay as they are.
type Access struct {
	IsSuperuser   *bool
	IsStaff       *bool
	GroupIDs      *[]uint
	PermissionIDs *[]uint
	NameStyle     *string
	// Dismiss are new permissions that the person shall not get.
	Dismiss []uint
	// Version, when not empty, must be that of AccessVersion, or ErrChanged is returned.
	Version string
}

// AccessVersion tells whether the rights of a person are still those that
// somebody read. The style is not part of it: a ban changes that too.
func AccessVersion(superuser, staff bool, groupIDs, permissionIDs []uint) string {
	return version(fmt.Sprint(superuser, staff), fmt.Sprint(sorted(groupIDs)), permissionIDs)
}

func sorted(ids []uint) []uint {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	return ids
}

// SaveAccess applies all of the change or nothing. profileID is a judge_profile.id.
// It returns the new AccessVersion.
func (s *GroupService) SaveAccess(profileID uint, a Access) (string, error) {
	after := ""
	err := db.InTx(db.DB, func(tx *gorm.DB) error {
		var profile models.Profile
		if err := tx.Select("id", "user_id", "display_rank").First(&profile, profileID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrUserNotFound
			}
			return err
		}
		// Before the row of the person, in the order KeepSuperuser always locks.
		if a.IsSuperuser != nil && !*a.IsSuperuser {
			if err := restriction.KeepSuperuser(tx, profile.UserID, time.Now()); err != nil {
				return err
			}
		}
		var user models.AuthUser
		if err := tx.Clauses(forUpdate).Select("id", "is_staff", "is_superuser").First(&user, profile.UserID).Error; err != nil {
			return err
		}
		superuser, staff := user.IsSuperuser, user.IsStaff
		if a.Version != "" {
			current, err := currentAccessVersion(tx, user)
			if err != nil {
				return err
			}
			if a.Version != current {
				return ErrChanged
			}
		}
		if a.IsSuperuser != nil {
			superuser = *a.IsSuperuser
		}
		if a.IsStaff != nil {
			staff = *a.IsStaff
		}
		// Superusers always have access to the admin area.
		if err := tx.Model(&models.AuthUser{}).Where("id = ?", user.ID).
			Updates(map[string]any{"is_superuser": superuser, "is_staff": staff || superuser}).Error; err != nil {
			return err
		}
		if a.GroupIDs != nil {
			if err := ReplaceGroups(tx, user.ID, *a.GroupIDs); err != nil {
				return err
			}
		}
		if a.PermissionIDs != nil {
			if err := ReplacePermissions(tx, user.ID, *a.PermissionIDs); err != nil {
				return err
			}
		}
		if len(a.Dismiss) > 0 {
			if err := settleMarks(tx, Holder{UserID: user.ID}, a.Dismiss); err != nil {
				return err
			}
		}
		if a.NameStyle != nil && *a.NameStyle != profile.DisplayRank {
			if err := CheckNameStyle(tx, profileID, user.ID, *a.NameStyle); err != nil {
				return err
			}
			if err := tx.Model(&models.Profile{}).Where("id = ?", profileID).UpdateColumn("display_rank", *a.NameStyle).Error; err != nil {
				return err
			}
		}
		user.IsSuperuser, user.IsStaff = superuser, staff || superuser
		var err error
		after, err = currentAccessVersion(tx, user)
		return err
	})
	if err == nil {
		auth.BumpPermVersion()
	}
	return after, err
}

// CheckNameStyle says whether a person may be given a style by hand.
func CheckNameStyle(tx *gorm.DB, profileID, authUserID uint, style string) error {
	managed, err := restriction.ManagedFields(tx, profileID)
	if err != nil {
		return err
	}
	if managed["display_rank"] {
		return ErrStyleLocked
	}
	rules, err := namestyle.LoadRules(tx)
	if err != nil {
		return err
	}
	groupIDs, err := GroupIDsOf(tx, authUserID)
	if err != nil {
		return err
	}
	if !rules.MayChoose(style, groupIDs) {
		return ErrStyleNotAllowed
	}
	return nil
}

// currentAccessVersion locks what it reads: a plain read would show the state of
// when the transaction began, without a change that was saved while it waited.
func currentAccessVersion(tx *gorm.DB, user models.AuthUser) (string, error) {
	groupIDs, err := GroupIDsOf(tx.Clauses(forUpdate), user.ID)
	if err != nil {
		return "", err
	}
	var permissionIDs []uint
	if err := tx.Clauses(forUpdate).Model(&models.AuthUserPermission{}).Where("user_id = ?", user.ID).Pluck("permission_id", &permissionIDs).Error; err != nil {
		return "", err
	}
	return AccessVersion(user.IsSuperuser, user.IsStaff, groupIDs, permissionIDs), nil
}

func GroupIDsOf(tx *gorm.DB, authUserID uint) ([]uint, error) {
	var ids []uint
	err := tx.Model(&models.AuthUserGroup{}).Where("user_id = ?", authUserID).Pluck("group_id", &ids).Error
	return ids, err
}

// ReplaceGroups sets the groups of a person, and drops a chosen style that none of them allows.
func ReplaceGroups(tx *gorm.DB, authUserID uint, ids []uint) error {
	ids = unique(ids)
	if err := checkGroupIDs(tx, ids); err != nil {
		return err
	}
	if err := tx.Where("user_id = ?", authUserID).Delete(&models.AuthUserGroup{}).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := tx.Create(&models.AuthUserGroup{UserID: authUserID, GroupID: id}).Error; err != nil {
			return err
		}
	}
	return namestyle.Settle(tx, authUserID)
}

// ReplacePermissions sets the permissions that a person has besides those of groups.
func ReplacePermissions(tx *gorm.DB, authUserID uint, ids []uint) error {
	ids = unique(ids)
	if len(ids) > 0 {
		if err := validatePermissionIDs(tx, ids); err != nil {
			return err
		}
	}
	if err := tx.Where("user_id = ?", authUserID).Delete(&models.AuthUserPermission{}).Error; err != nil {
		return err
	}
	for _, id := range ids {
		if err := tx.Create(&models.AuthUserPermission{UserID: authUserID, PermissionID: id}).Error; err != nil {
			return err
		}
	}
	return settleMarks(tx, Holder{UserID: authUserID}, nil)
}

func unique(ids []uint) []uint {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}
