package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Roles in an organization. Administrators are v1's judge_organization_admins,
// deputies are v2's. Both are always members too.
const (
	OrgRoleAdmin  = "admin"
	OrgRoleDeputy = "deputy"
	OrgRoleMember = "member"
)

// OrganizationDeputy helps the administrators: members, contests and posts.
// ProfileID and AppointedBy are judge_profile ids.
type OrganizationDeputy struct {
	OrganizationID uint      `gorm:"primaryKey;autoIncrement:false;column:organization_id"`
	ProfileID      uint      `gorm:"primaryKey;autoIncrement:false;column:profile_id;index"`
	AppointedBy    uint      `gorm:"column:appointed_by;not null"`
	CreatedAt      time.Time `gorm:"column:created_at;not null"`
}

func (OrganizationDeputy) TableName() string { return "organization_deputy" }

// OrganizationSetting holds what v1's table has no column for. No row means the defaults.
type OrganizationSetting struct {
	OrganizationID uint `gorm:"primaryKey;autoIncrement:false;column:organization_id"`
	MembersPost    bool `gorm:"column:members_post;not null;default:0"` // all members may write posts
	IsPrivate      bool `gorm:"column:is_private;not null;default:0"`   // see organization_private.go
	RequestsPaused bool `gorm:"column:requests_paused;not null;default:0"`
	// v1's is_open and is_unlisted from before it became private.
	KeptOpen     bool `gorm:"column:kept_open;not null;default:0"`
	KeptUnlisted bool `gorm:"column:kept_unlisted;not null;default:0"`
}

func (OrganizationSetting) TableName() string { return "organization_setting" }

// OrganizationPostBan names a member who may not write posts. ProfileID and
// BannedBy are judge_profile ids.
type OrganizationPostBan struct {
	OrganizationID uint      `gorm:"primaryKey;autoIncrement:false;column:organization_id"`
	ProfileID      uint      `gorm:"primaryKey;autoIncrement:false;column:profile_id"`
	BannedBy       uint      `gorm:"column:banned_by;not null"`
	CreatedAt      time.Time `gorm:"column:created_at;not null"`
}

func (OrganizationPostBan) TableName() string { return "organization_post_ban" }

// OrganizationIgnored: requests of this person to join are put aside, also later
// ones, until one is decided or moved back. The person is never told. ProfileID and
// IgnoredBy are judge_profile ids.
type OrganizationIgnored struct {
	OrganizationID uint      `gorm:"primaryKey;autoIncrement:false;column:organization_id"`
	ProfileID      uint      `gorm:"primaryKey;autoIncrement:false;column:profile_id"`
	IgnoredBy      uint      `gorm:"column:ignored_by;not null"`
	IgnoredAt      time.Time `gorm:"column:ignored_at;not null"`
}

func (OrganizationIgnored) TableName() string { return "organization_ignored" }

// States of an OrganizationInvitation. One that waits past ExpiresAt has expired.
const (
	InvitationWaiting   = "waiting"
	InvitationAccepted  = "accepted"
	InvitationDeclined  = "declined"
	InvitationWithdrawn = "withdrawn"
	InvitationExpired   = "expired" // shown, never stored
)

// InvitationLife is how long an invitation can be accepted, and how long the
// organization waits after a refusal.
const InvitationLife = 30 * 24 * time.Hour

// OrganizationInvitation asks a person to join. ProfileID and InvitedBy are
// judge_profile ids.
type OrganizationInvitation struct {
	ID             uint       `gorm:"primaryKey;column:id"`
	OrganizationID uint       `gorm:"column:organization_id;not null;index:idx_organization_invitation,priority:1"`
	ProfileID      uint       `gorm:"column:profile_id;not null;index:idx_organization_invitation,priority:2;index"`
	InvitedBy      uint       `gorm:"column:invited_by;not null"`
	State          string     `gorm:"column:state;size:12;not null"`
	SentAt         time.Time  `gorm:"column:sent_at;not null"`
	ExpiresAt      time.Time  `gorm:"column:expires_at;not null"`
	AnsweredAt     *time.Time `gorm:"column:answered_at"`
}

func (OrganizationInvitation) TableName() string { return "organization_invitation" }

// StateAt is the state to show.
func (i OrganizationInvitation) StateAt(now time.Time) string {
	if i.State == InvitationWaiting && !now.Before(i.ExpiresAt) {
		return InvitationExpired
	}
	return i.State
}

// OrganizationDissolution exists from dissolving an organization until it is erased
// or restored. Meanwhile the organization exists for site staff only. Kept is what
// restoring needs (JSON of service/organization). DissolvedBy is a judge_profile id.
type OrganizationDissolution struct {
	OrganizationID uint       `gorm:"primaryKey;autoIncrement:false;column:organization_id"`
	DissolvedBy    uint       `gorm:"column:dissolved_by;not null"`
	DissolvedAt    time.Time  `gorm:"column:dissolved_at;not null"`
	EraseAt        time.Time  `gorm:"column:erase_at;not null;index"`
	ErasingAt      *time.Time `gorm:"column:erasing_at"` // claimed; cannot be restored any more
	Kept           string     `gorm:"column:kept;type:longtext;not null"`
}

func (OrganizationDissolution) TableName() string { return "organization_dissolution" }

// OrganizationTables are the tables of this file.
var OrganizationTables = []any{
	&OrganizationDeputy{}, &OrganizationSetting{}, &OrganizationPostBan{}, &OrganizationIgnored{},
	&OrganizationInvitation{}, &OrganizationDissolution{}, &OrganizationClosed{},
}

// NotDissolved leaves out dissolved organizations. The query is on judge_organization.
func NotDissolved(tx *gorm.DB) *gorm.DB {
	return tx.Where("judge_organization.id NOT IN (SELECT organization_id FROM organization_dissolution)")
}

// OrganizationRoleOf is the role of a person, "" for an outsider.
func OrganizationRoleOf(tx *gorm.DB, orgID, profileID uint) (string, error) {
	if profileID == 0 {
		return "", nil
	}
	var roles []string
	err := tx.Raw("SELECT ? FROM judge_organization_admins WHERE organization_id = ? AND profile_id = ? "+
		"UNION ALL SELECT ? FROM organization_deputy WHERE organization_id = ? AND profile_id = ? "+
		"UNION ALL SELECT ? FROM judge_profile_organizations WHERE organization_id = ? AND profile_id = ?",
		OrgRoleAdmin, orgID, profileID, OrgRoleDeputy, orgID, profileID, OrgRoleMember, orgID, profileID).Scan(&roles).Error
	best := ""
	for _, role := range roles {
		if role == OrgRoleAdmin || best == "" || role == OrgRoleDeputy && best == OrgRoleMember {
			best = role
		}
	}
	return best, err
}

// RunsOrganization reports whether the role is that of an administrator or a deputy.
func RunsOrganization(role string) bool { return role == OrgRoleAdmin || role == OrgRoleDeputy }

// OrganizationStaffSQL selects the ids of the organizations that a person runs, as
// administrator or deputy. It has two placeholders, both for the judge_profile id.
const OrganizationStaffSQL = "SELECT organization_id FROM judge_organization_admins WHERE profile_id = ? " +
	"UNION SELECT organization_id FROM organization_deputy WHERE profile_id = ?"

// OrganizationStaffUsers returns the auth_user ids of who runs an organization.
func OrganizationStaffUsers(tx *gorm.DB, orgID uint) (users []uint, err error) {
	// Joined: MariaDB reads every profile for "id IN (… UNION …)".
	err = tx.Raw("SELECT p.user_id FROM (SELECT profile_id FROM judge_organization_admins WHERE organization_id = ? "+
		"UNION SELECT profile_id FROM organization_deputy WHERE organization_id = ?) s JOIN judge_profile p ON p.id = s.profile_id",
		orgID, orgID).Scan(&users).Error
	return users, err
}

// ErrLastAdmin refuses to leave an organization without an administrator.
var ErrLastAdmin = errors.New("the organization needs another administrator first")

// OtherAdmins counts the administrators besides profileID whose account is active. It
// locks them: a plain read could still count one who left after the transaction began.
func OtherAdmins(tx *gorm.DB, orgID, profileID uint) (int64, error) {
	var n int64
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Table("judge_organization_admins a").Joins("JOIN judge_profile p ON p.id = a.profile_id").
		Joins("JOIN auth_user u ON u.id = p.user_id").
		Where("a.organization_id = ? AND a.profile_id <> ? AND u.is_active = ?", orgID, profileID, true).Count(&n).Error
	return n, err
}

// LockOrganization holds the organization until the transaction ends, so that
// changes of its roles and members follow each other. A dissolved one is not found.
func LockOrganization(tx *gorm.DB, orgID uint) (Organization, error) {
	var org Organization
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Scopes(NotDissolved).
		Where("judge_organization.id = ?", orgID).Take(&org).Error
	return org, err
}

// MembersMayPost reports whether all members of the organization may write posts.
func MembersMayPost(tx *gorm.DB, orgID uint) (bool, error) {
	var found []bool
	err := tx.Model(&OrganizationSetting{}).Where("organization_id = ?", orgID).Pluck("members_post", &found).Error
	return len(found) > 0 && found[0], err
}

// BannedFromPosting reports whether the person may not write posts there.
func BannedFromPosting(tx *gorm.DB, orgID, profileID uint) (bool, error) {
	var n int64
	err := tx.Model(&OrganizationPostBan{}).Where("organization_id = ? AND profile_id = ?", orgID, profileID).Count(&n).Error
	return n > 0, err
}
