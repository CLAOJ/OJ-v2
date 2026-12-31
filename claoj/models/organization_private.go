package models

import (
	"errors"
	"slices"
	"time"

	"gorm.io/gorm"
)

// ============================================================
// PRIVATE ORGANIZATIONS
//
// While OrganizationSetting.IsPrivate is set, v1's is_unlisted is set and is_open is
// not, so all that leaves out unlisted organizations leaves private ones out too. Its
// public problems and contests are private to it meanwhile, each noted as
// OrganizationClosed. service/organization turns the setting on and off.
// ============================================================

// Kinds of an OrganizationClosed.
const (
	ClosedProblem = "problem"
	ClosedContest = "contest"
)

// OrganizationClosed is a problem or contest that was public until its organization
// became private. The note goes when the item is public again. It outlives the
// organization, as the points and ratings from before rest on it.
type OrganizationClosed struct {
	Kind           string    `gorm:"primaryKey;column:kind;size:8"`
	ItemID         uint      `gorm:"primaryKey;autoIncrement:false;column:item_id"`
	OrganizationID uint      `gorm:"column:organization_id;not null;index"`
	ClosedAt       time.Time `gorm:"column:closed_at;not null"`
	// Somebody changed who sees the item since, so turning the setting off leaves it.
	StaysPrivate bool `gorm:"column:stays_private;not null;default:0"`
}

func (OrganizationClosed) TableName() string { return "organization_closed" }

const (
	// PrivateOrganizationsSQL selects the ids of private organizations.
	PrivateOrganizationsSQL = "SELECT organization_id FROM organization_setting WHERE is_private = 1"
	// PausedOrganizationsSQL selects the ids of those that take no requests to join.
	PausedOrganizationsSQL = "SELECT organization_id FROM organization_setting WHERE is_private = 1 OR requests_paused = 1"
)

// OrganizationSettingOf are the settings of the organization, the defaults if it has none.
func OrganizationSettingOf(tx *gorm.DB, orgID uint) (OrganizationSetting, error) {
	found := []OrganizationSetting{}
	err := tx.Where("organization_id = ?", orgID).Limit(1).Find(&found).Error
	if err != nil || len(found) == 0 {
		return OrganizationSetting{OrganizationID: orgID}, err
	}
	return found[0], nil
}

// Paused reports whether the organization takes no requests to join.
func (s OrganizationSetting) Paused() bool { return s.IsPrivate || s.RequestsPaused }

// ErrOrganizationPrivate refuses to make public what a private organization owns.
var ErrOrganizationPrivate = errors.New("the organization is private, so its problems and contests cannot be public")

// ItemVisibility is who sees a problem or contest, as far as organizations matter.
type ItemVisibility struct {
	Shown, OrganizationPrivate, Private bool
	Organizations                       []uint `gorm:"-"`
}

func (v ItemVisibility) public() bool { return v.Shown && !v.OrganizationPrivate && !v.Private }

// VisibilityOf reads it before a change; KeepVisibility compares after it.
func VisibilityOf(tx *gorm.DB, kind string, id uint) (v ItemVisibility, err error) {
	columns := "is_public AS shown, is_organization_private AS organization_private"
	if kind == ClosedContest {
		columns = "is_visible AS shown, is_organization_private AS organization_private, is_private AS private"
	}
	err = errors.Join(
		tx.Table("judge_"+kind).Select(columns).Where("id = ?", id).Scan(&v).Error,
		tx.Table("judge_"+kind+"_organizations").Where(kind+"_id = ?", id).Order("organization_id").Pluck("organization_id", &v.Organizations).Error)
	return v, err
}

// KeepVisibility ends the transaction with ErrOrganizationPrivate if a problem or
// contest that belongs, or belonged before, to a private organization alone became
// public. Once somebody decided anew, the organization does not open the item any more.
func KeepVisibility(tx *gorm.DB, kind string, id uint, before ItemVisibility) error {
	now, err := VisibilityOf(tx, kind, id)
	if err != nil {
		return err
	}
	if now.Shown == before.Shown && now.OrganizationPrivate == before.OrganizationPrivate && now.Private == before.Private &&
		slices.Equal(now.Organizations, before.Organizations) {
		return nil
	}
	if now.public() {
		owners := [][]uint{now.Organizations}
		if !before.public() {
			owners = append(owners, before.Organizations)
		}
		for _, ids := range owners {
			if private, err := ofPrivateAlone(tx, ids); err != nil {
				return err
			} else if private {
				return ErrOrganizationPrivate
			}
		}
		return tx.Where("kind = ? AND item_id = ?", kind, id).Delete(&OrganizationClosed{}).Error
	}
	return tx.Model(&OrganizationClosed{}).Where("kind = ? AND item_id = ?", kind, id).Update("stays_private", true).Error
}

// ofPrivateAlone reports whether these are one private organization, dissolved ones
// aside. It locks it, as it may be about to become private.
func ofPrivateAlone(tx *gorm.DB, ids []uint) (bool, error) {
	if len(ids) == 0 {
		return false, nil
	}
	var live []uint
	if err := tx.Model(&Organization{}).Scopes(NotDissolved).Where("judge_organization.id IN ?", ids).Pluck("judge_organization.id", &live).Error; err != nil || len(live) != 1 {
		return false, err
	}
	if _, err := LockOrganization(tx, live[0]); err != nil {
		return false, err
	}
	// A locking read too: a plain one could see the time before the lock.
	var n int64
	err := tx.Raw("SELECT COUNT(*) FROM organization_setting WHERE organization_id = ? AND is_private = 1"+forUpdate(tx), live[0]).Scan(&n).Error
	return n > 0, err
}

// forUpdate makes a raw query a locking one, where the database has that.
func forUpdate(tx *gorm.DB) string {
	if tx.Name() == "sqlite" {
		return ""
	}
	return " FOR UPDATE"
}
