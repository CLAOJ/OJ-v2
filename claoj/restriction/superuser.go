package restriction

import (
	"errors"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrLastSuperuser refuses a change after which nobody could manage the site.
var ErrLastSuperuser = errors.New("the site needs at least one active superuser")

// KeepSuperuser refuses to take away the last active superuser. Call it in the
// transaction of the change, before it, with the auth_user.id that is about to
// lose the role, be deactivated or be banned. It locks all superusers by id, so
// that of two such changes at the same moment the second sees the first.
func KeepSuperuser(tx *gorm.DB, authUserID uint, now time.Time) error {
	var ids []uint
	if err := tx.Model(&models.AuthUser{}).Where("is_superuser = ?", true).Order("id").Pluck("id", &ids).Error; err != nil {
		return err
	}
	if !slices.Contains(ids, authUserID) {
		return nil
	}
	var active []uint
	lock := clause.Locking{Strength: "UPDATE"}
	if err := tx.Model(&models.AuthUser{}).Clauses(lock).
		Where("id IN ? AND is_superuser = ? AND is_active = ?", ids, true, true).
		Order("id").Pluck("id", &active).Error; err != nil {
		return err
	}
	if !slices.Contains(active, authUserID) {
		return nil
	}
	var profiles []models.Profile
	if err := tx.Select("id", "user_id").Where("user_id IN ?", active).Find(&profiles).Error; err != nil {
		return err
	}
	profileIDs, userOf := []uint{0}, map[uint]uint{}
	for _, p := range profiles {
		profileIDs = append(profileIDs, p.ID)
		userOf[p.ID] = p.UserID
	}
	var banned []uint
	if err := activeQuery(tx, now).Clauses(lock).Where("kind = ? AND user_id IN ?", KindFull, profileIDs).
		Pluck("user_id", &banned).Error; err != nil {
		return err
	}
	left := map[uint]bool{}
	for _, id := range active {
		left[id] = id != authUserID
	}
	for _, id := range banned {
		left[userOf[id]] = false
	}
	for _, ok := range left {
		if ok {
			return nil
		}
	}
	return ErrLastSuperuser
}
