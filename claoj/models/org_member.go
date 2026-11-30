package models

import "gorm.io/gorm"

// AddOrganizationMember adds profileID to orgID unless already a member.
// judge_profile_organizations is v1's sortedm2m table: sort_value is NOT NULL
// with no default and orders a user's organizations, so it is set the way
// sortedm2m does (the profile's max + 1). gorm's Association.Append writes
// only the two keys and fails on MariaDB.
func AddOrganizationMember(tx *gorm.DB, profileID, orgID uint) error {
	return tx.Exec(`INSERT INTO judge_profile_organizations (profile_id, organization_id, sort_value)
SELECT ?, ?, COALESCE(MAX(sort_value), 0) + 1 FROM judge_profile_organizations WHERE profile_id = ?
HAVING COALESCE(SUM(organization_id = ?), 0) = 0`, profileID, orgID, profileID, orgID).Error
}

// ProfileOrganization is judge_profile_organizations with v1's columns, for
// tests that build the table (the many2many tags on Profile/Organization only
// know the two keys).
// It has no id field so AutoMigrate can add sort_value to a join table gorm
// already created (SQLite cannot add a primary key column).
type ProfileOrganization struct {
	ProfileID      uint `gorm:"column:profile_id;not null"`
	OrganizationID uint `gorm:"column:organization_id;not null"`
	SortValue      int  `gorm:"column:sort_value;not null;default:0"`
}

func (ProfileOrganization) TableName() string { return "judge_profile_organizations" }
