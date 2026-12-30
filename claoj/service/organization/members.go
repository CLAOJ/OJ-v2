package organization

import (
	"errors"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/scoring"
	"gorm.io/gorm"
)

// membersChanged refreshes what the organization stores about its members.
func membersChanged(tx *gorm.DB, orgID uint) error {
	if err := tx.Model(&models.Organization{}).Where("id = ?", orgID).
		Update("member_count", tx.Table("judge_profile_organizations").Select("COUNT(*)").Where("organization_id = ?", orgID)).Error; err != nil {
		return err
	}
	return scoring.CalculateOrganizationPoints(tx, orgID)
}

// AddMember makes the person a member unless they are one, and closes what was open
// between the two: requests to join, ignoring them, invitations. The caller has
// locked the organization.
func AddMember(tx *gorm.DB, orgID, profileID uint) error {
	if err := models.AddOrganizationMember(tx, profileID, orgID); err != nil {
		return err
	}
	at := time.Now()
	return errors.Join(
		tx.Model(&models.OrganizationRequest{}).Where("organization_id = ? AND user_id = ? AND state = ?", orgID, profileID, "P").Update("state", "A").Error,
		tx.Where("organization_id = ? AND profile_id = ?", orgID, profileID).Delete(&models.OrganizationIgnored{}).Error,
		tx.Model(&models.OrganizationInvitation{}).Where("organization_id = ? AND profile_id = ? AND state = ?", orgID, profileID, models.InvitationWaiting).
			Updates(map[string]any{"state": models.InvitationAccepted, "answered_at": at}).Error,
		membersChanged(tx, orgID))
}

// SetRole gives a member another role. The caller has locked the organization.
func SetRole(tx *gorm.DB, orgID, profileID, by uint, role string) error {
	current, err := models.OrganizationRoleOf(tx, orgID, profileID)
	if err != nil {
		return err
	}
	if current == "" {
		return ErrNotMember
	}
	if current == role {
		return nil
	}
	if err := dropRole(tx, orgID, profileID); err != nil {
		return err
	}
	switch role {
	case models.OrgRoleAdmin:
		err = tx.Exec("INSERT INTO judge_organization_admins (organization_id, profile_id) VALUES (?, ?)", orgID, profileID).Error
	case models.OrgRoleDeputy:
		err = tx.Create(&models.OrganizationDeputy{OrganizationID: orgID, ProfileID: profileID, AppointedBy: by, CreatedAt: time.Now()}).Error
	default:
		return nil
	}
	return errors.Join(err, tx.Where("organization_id = ? AND profile_id = ?", orgID, profileID).Delete(&models.OrganizationPostBan{}).Error)
}

// dropRole leaves the person an ordinary member. It refuses the last administrator.
func dropRole(tx *gorm.DB, orgID, profileID uint) error {
	res := tx.Exec("DELETE FROM judge_organization_admins WHERE organization_id = ? AND profile_id = ?", orgID, profileID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected > 0 {
		others, err := models.OtherAdmins(tx, orgID, profileID)
		if err != nil {
			return err
		}
		if others == 0 {
			return models.ErrLastAdmin // the transaction takes the deletion back
		}
	}
	return tx.Where("organization_id = ? AND profile_id = ?", orgID, profileID).Delete(&models.OrganizationDeputy{}).Error
}

// RemoveMember ends the membership and any role. The caller has locked the organization.
func RemoveMember(tx *gorm.DB, orgID, profileID uint) error {
	if err := dropRole(tx, orgID, profileID); err != nil {
		return err
	}
	res := tx.Exec("DELETE FROM judge_profile_organizations WHERE organization_id = ? AND profile_id = ?", orgID, profileID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotMember
	}
	return membersChanged(tx, orgID)
}

// DropRoles ends all roles of a person whose account closes. It returns the
// organizations that would be left without an administrator; then nothing may be kept.
func DropRoles(tx *gorm.DB, profileID uint) (stuck []models.Organization, err error) {
	var ids []uint
	if err := tx.Raw(models.OrganizationStaffSQL+" ORDER BY organization_id", profileID, profileID).Scan(&ids).Error; err != nil {
		return nil, err
	}
	for _, id := range ids {
		org, err := models.LockOrganization(tx, id)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			continue
		}
		if err == nil {
			err = dropRole(tx, id, profileID)
		}
		if errors.Is(err, models.ErrLastAdmin) {
			stuck = append(stuck, org)
		} else if err != nil {
			return nil, err
		}
	}
	return stuck, nil
}

// AdminsAreMembers makes the administrators members where they are not, as v1 allowed
// that. It runs at every start and finds nothing the second time.
func AdminsAreMembers(db *gorm.DB) (int, error) {
	const missing = "SELECT a.organization_id, a.profile_id FROM judge_organization_admins a " +
		"WHERE NOT EXISTS (SELECT 1 FROM judge_profile_organizations m WHERE m.organization_id = a.organization_id AND m.profile_id = a.profile_id)"
	var rows []struct{ OrganizationID, ProfileID uint }
	if err := db.Raw(missing).Scan(&rows).Error; err != nil {
		return 0, err
	}
	for _, r := range rows {
		if err := db.Transaction(func(tx *gorm.DB) error {
			// Another replica may be doing the same; AddMember does not add twice.
			if _, err := models.LockOrganization(tx, r.OrganizationID); err != nil {
				return err
			}
			return AddMember(tx, r.OrganizationID, r.ProfileID)
		}); err != nil {
			return 0, err
		}
	}
	return len(rows), nil
}
