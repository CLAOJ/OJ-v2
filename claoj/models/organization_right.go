package models

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// OrganizationRight exists while an organization may create problems of its own.
// GrantedBy is a judge_profile id.
type OrganizationRight struct {
	OrganizationID uint      `gorm:"primaryKey;autoIncrement:false;column:organization_id"`
	GrantedBy      *uint     `gorm:"column:granted_by"`
	GrantedAt      time.Time `gorm:"column:granted_at;not null"`
}

func (OrganizationRight) TableName() string { return "organization_right" }

// OrganizationMayCreateProblems reports whether the organization has the right.
func OrganizationMayCreateProblems(tx *gorm.DB, organizationID uint) (bool, error) {
	var found []uint
	err := tx.Model(&OrganizationRight{}).Where("organization_id = ?", organizationID).Limit(1).Pluck("organization_id", &found).Error
	return len(found) > 0, err
}

// SetOrganizationRight gives or takes the right to create problems.
func SetOrganizationRight(tx *gorm.DB, organizationID, by uint, allowed bool) error {
	if !allowed {
		return tx.Where("organization_id = ?", organizationID).Delete(&OrganizationRight{}).Error
	}
	return tx.Clauses(clause.OnConflict{DoNothing: true}).
		Create(&OrganizationRight{OrganizationID: organizationID, GrantedBy: &by, GrantedAt: time.Now()}).Error
}
