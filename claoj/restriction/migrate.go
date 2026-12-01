package restriction

import (
	"encoding/json"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// MigrateLegacy turns today's bans and mutes into restriction rows so they
// become liftable, timed and visible. It skips any profile that already has a
// row, so it is safe to run on every start; it sends no notifications.
func MigrateLegacy(db *gorm.DB, now time.Time) (int, error) {
	var rows []struct {
		ID          uint
		UserID      uint
		BanReason   *string
		DisplayRank string
		Mute        bool
		IsActive    bool
		HasRow      bool
	}
	if err := db.Table("judge_profile AS jp").
		Select("jp.id, jp.user_id, jp.ban_reason, jp.display_rank, jp.mute, au.is_active, "+
			"EXISTS(SELECT 1 FROM user_restriction ur WHERE ur.user_id = jp.id) AS has_row").
		Joins("JOIN auth_user AS au ON au.id = jp.user_id").
		Where("(COALESCE(jp.ban_reason, '') <> '' AND au.is_active = 0) OR jp.mute = 1").
		Scan(&rows).Error; err != nil {
		return 0, err
	}

	migrated := 0
	for _, r := range rows {
		if r.HasRow {
			continue
		}
		var (
			kind   string
			reason string
			base   map[string]any
		)
		if r.BanReason != nil && *r.BanReason != "" && !r.IsActive {
			kind, reason = KindFull, *r.BanReason
			base = map[string]any{
				"is_active": true, "is_unlisted": false, "mute": false,
				"ban_reason": nil, "display_rank": preBanRank(r.DisplayRank),
			}
		} else {
			kind, reason = KindComment, "Migrated mute"
			base = map[string]any{"mute": false, "display_rank": r.DisplayRank}
		}

		raw, err := json.Marshal(base)
		if err != nil {
			return migrated, err
		}
		err = db.Transaction(func(tx *gorm.DB) error {
			row := models.UserRestriction{
				UserID: r.ID, Kind: kind, Reason: reason,
				StartsAt: now, Source: "migrated", CreatedAt: now,
			}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
			if err := tx.Save(&models.UserRestrictionBaseline{UserID: r.ID, Fields: string(raw)}).Error; err != nil {
				return err
			}
			return Sync(tx, r.ID, now)
		})
		if err != nil {
			return migrated, err
		}
		migrated++
	}
	return migrated, nil
}

// preBanRank is the rank to restore after a ban: "banned" was the ban marker,
// not something the user had before it.
func preBanRank(current string) string {
	if current == "" || current == "banned" {
		return "user"
	}
	return current
}