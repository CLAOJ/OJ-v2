package restriction

import (
	"encoding/json"
	"errors"
	"log"
	"reflect"
	"strings"
	"time"

	database "github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/CLAOJ/claoj/namestyle"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrBadKind  = errors.New("unknown restriction kind")
	ErrNoReason = errors.New("a reason is required")
)

// IssueInput is what an admin, the ban/mute wrappers or the migration supply.
type IssueInput struct {
	ProfileID uint
	Kind      string
	Reason    string
	Source    string
	EndsAt    *time.Time // nil = permanent
	IssuedBy  *uint
}

// OnPermanentFull is set from main to end every session of a user who just got
// a permanent full restriction: this package cannot import the session store.
var OnPermanentFull func(authUserID uint)

// Issue inserts a restriction, re-derives the legacy flags and notifies the
// user. A permanent full also drops the API token, as BanUser does.
func Issue(db *gorm.DB, in IssueInput, now time.Time) (models.UserRestriction, error) {
	if !ValidKind(in.Kind) {
		return models.UserRestriction{}, ErrBadKind
	}
	if strings.TrimSpace(in.Reason) == "" {
		return models.UserRestriction{}, ErrNoReason
	}
	source := in.Source
	if source == "" {
		source = "manual"
	}
	row := models.UserRestriction{
		UserID: in.ProfileID, Kind: in.Kind, Reason: in.Reason,
		StartsAt: now, EndsAt: in.EndsAt, IssuedBy: in.IssuedBy,
		Source: source, CreatedAt: now,
	}
	if err := database.InTx(db, func(tx *gorm.DB) error {
		row.ID = 0 // a retry inserts anew
		if in.Kind == KindFull {
			var target models.Profile
			if err := tx.Select("id", "user_id").First(&target, in.ProfileID).Error; err != nil {
				return err
			}
			if err := KeepSuperuser(tx, target.UserID, now); err != nil {
				return err
			}
		}
		if err := tx.Create(&row).Error; err != nil {
			return err
		}
		return Sync(tx, in.ProfileID, now)
	}); err != nil {
		return models.UserRestriction{}, err
	}
	if in.Kind == KindFull && in.EndsAt == nil {
		if err := db.Model(&models.Profile{}).Where("id = ?", in.ProfileID).
			Update("api_token", nil).Error; err != nil {
			return row, err
		}
		if OnPermanentFull != nil {
			var authUserID uint
			if err := db.Model(&models.Profile{}).Where("id = ?", in.ProfileID).
				Pluck("user_id", &authUserID).Error; err != nil {
				return row, err
			}
			OnPermanentFull(authUserID)
		}
	}
	return row, notifyUser(db, in.ProfileID, "restrictionIssued", row, now)
}

// Lift ends a restriction early. Lifting a row that already ended is a no-op.
func Lift(db *gorm.DB, id uint, liftedBy *uint, now time.Time) error {
	var row models.UserRestriction
	if err := db.First(&row, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}
	if row.LiftedAt != nil || (row.EndsAt != nil && !row.EndsAt.After(now)) {
		return nil
	}
	var liftedByValue any
	if liftedBy != nil {
		liftedByValue = *liftedBy
	}
	if err := db.Model(&models.UserRestriction{}).Where("id = ?", id).
		Updates(map[string]any{"lifted_at": now, "lifted_by": liftedByValue}).Error; err != nil {
		return err
	}
	row.LiftedAt = &now
	row.LiftedBy = liftedBy
	if err := Sync(db, row.UserID, now); err != nil {
		return err
	}
	return notifyUser(db, row.UserID, "restrictionLifted", row, now)
}

// Active returns the newest active row of one kind, or nil.
func Active(db *gorm.DB, profileID uint, kind string, now time.Time) (*models.UserRestriction, error) {
	var row models.UserRestriction
	err := activeQuery(db, now).Where("user_id = ? AND kind = ?", profileID, kind).
		Order("id DESC").Limit(1).Find(&row).Error
	if err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

// ActiveAll returns every active row of a profile.
func ActiveAll(db *gorm.DB, profileID uint, now time.Time) ([]models.UserRestriction, error) {
	var rows []models.UserRestriction
	err := activeQuery(db, now).Where("user_id = ?", profileID).Order("id ASC").Find(&rows).Error
	return rows, err
}

// ActiveAt returns the rows that were active at a moment that may have passed.
func ActiveAt(db *gorm.DB, profileID uint, at time.Time) ([]models.UserRestriction, error) {
	var rows []models.UserRestriction
	err := db.Where("user_id = ? AND starts_at <= ? AND (ends_at IS NULL OR ends_at > ?) AND (lifted_at IS NULL OR lifted_at > ?)",
		profileID, at, at, at).Order("id ASC").Find(&rows).Error
	return rows, err
}

func activeQuery(db *gorm.DB, now time.Time) *gorm.DB {
	return db.Model(&models.UserRestriction{}).
		Where("lifted_at IS NULL AND starts_at <= ? AND (ends_at IS NULL OR ends_at > ?)", now, now)
}

// ExpireDue ends every restriction whose end time has passed, re-derives the
// flags of each affected profile and returns how many rows ended. Each row is
// one transaction (lifted_at + Sync) so one bad row is logged and skipped
// instead of stopping the sweep; the notification is best-effort and sent after
// the commit.
func ExpireDue(db *gorm.DB, now time.Time) (int, error) {
	var due []models.UserRestriction
	if err := db.Where("lifted_at IS NULL AND ends_at IS NOT NULL AND ends_at <= ?", now).
		Order("id ASC").Find(&due).Error; err != nil {
		return 0, err
	}
	ended := 0
	for i := range due {
		row := due[i]
		own := models.UserRestriction{
			ID: row.ID, UserID: row.UserID, Kind: row.Kind, Reason: row.Reason,
			StartsAt: row.StartsAt, EndsAt: row.EndsAt, Source: row.Source,
		}
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := tx.Model(&models.UserRestriction{}).Where("id = ?", row.ID).
				Updates(map[string]any{"lifted_at": row.EndsAt, "lifted_by": nil}).Error; err != nil {
				return err
			}
			return Sync(tx, row.UserID, now)
		})
		if err != nil {
			log.Printf("restriction: expire row %d of profile %d: %v", row.ID, row.UserID, err)
			continue
		}
		ended++
		if err := notifyUser(db, row.UserID, "restrictionEnded", own, now); err != nil {
			log.Printf("restriction: notify expiry of row %d: %v", row.ID, err)
		}
	}
	return ended, nil
}

// ManagedFields lists the profile columns an active restriction currently owns
// (an entry in the profile's baseline). The admin editor must not overwrite one
// as if it were a plain field: the restriction derives it.
func ManagedFields(db *gorm.DB, profileID uint) (map[string]bool, error) {
	fields := map[string]bool{}
	var saved models.UserRestrictionBaseline
	if err := db.Where("user_id = ?", profileID).Limit(1).Find(&saved).Error; err != nil {
		return nil, err
	}
	if saved.UserID == 0 || saved.Fields == "" {
		return fields, nil
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(saved.Fields), &raw); err != nil {
		return nil, err
	}
	for field := range raw {
		fields[field] = true
	}
	return fields, nil
}

// Sync derives the legacy flags other code still reads from the active rows,
// remembering the pre-restriction value so the last lift restores it.
func Sync(db *gorm.DB, profileID uint, now time.Time) error {
	return db.Transaction(func(tx *gorm.DB) error {
		// Lock the profile row so two concurrent syncs of one profile serialize:
		// the active rows are read inside the same transaction. sqlite ignores
		// the lock and is single-writer anyway.
		var lock models.Profile
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Select("id").
			First(&lock, profileID).Error; err != nil {
			return err
		}
		rows, err := ActiveAll(tx, profileID, now)
		if err != nil {
			return err
		}
		want := map[string]any{}
		var full *models.UserRestriction
		mute := false
		restrictedRank := false
		for i := range rows {
			switch rows[i].Kind {
			case KindFull:
				if full == nil || (full.EndsAt != nil && rows[i].EndsAt == nil) {
					full = &rows[i]
				}
			case KindComment:
				mute = true
				restrictedRank = true
			case KindSubmit, KindContest, KindPost:
				restrictedRank = true
			}
		}
		if full != nil {
			want["is_unlisted"] = true
			want["mute"] = true
			want["display_rank"] = "banned"
			if full.EndsAt == nil { // permanent: exactly today's ban
				want["is_active"] = false
				want["ban_reason"] = full.Reason
			}
		}
		if mute {
			want["mute"] = true
		}
		if restrictedRank {
			if _, ok := want["display_rank"]; !ok {
				want["display_rank"] = "restricted"
			}
		}
		return syncFlags(tx, profileID, want)
	})
}

// syncFlags applies want and restores baseline fields no longer wanted, inside
// the caller's transaction. Unowned flags (soft delete, direct admin edits) are
// never touched: they are only written when a restriction needs to change them,
// and their old value lands in the baseline first.
func syncFlags(tx *gorm.DB, profileID uint, want map[string]any) error {
	var p models.Profile
	if err := tx.Select("id", "user_id", "mute", "is_unlisted", "ban_reason", "display_rank").
		First(&p, profileID).Error; err != nil {
		return err
	}
	var u models.AuthUser
	if err := tx.Select("id", "is_active").First(&u, p.UserID).Error; err != nil {
		return err
	}
	current := map[string]any{
		"mute": p.Mute, "is_unlisted": p.IsUnlisted,
		"ban_reason": deref(p.BanReason), "display_rank": p.DisplayRank,
		"is_active": u.IsActive,
	}

	base := map[string]any{}
	var saved models.UserRestrictionBaseline
	if err := tx.Where("user_id = ?", profileID).Limit(1).Find(&saved).Error; err != nil {
		return err
	}
	if saved.UserID != 0 && saved.Fields != "" {
		if err := json.Unmarshal([]byte(saved.Fields), &base); err != nil {
			return err
		}
	}

	profileUpd := map[string]any{}
	userUpd := map[string]any{}
	for field, value := range want {
		if reflect.DeepEqual(current[field], value) {
			continue
		}
		if _, ok := base[field]; !ok {
			base[field] = current[field]
		}
		setFlag(field, value, profileUpd, userUpd)
	}
	for field, value := range base {
		if _, ok := want[field]; ok {
			continue
		}
		setFlag(field, value, profileUpd, userUpd)
		delete(base, field)
	}

	if len(profileUpd) > 0 {
		if err := tx.Model(&models.Profile{}).Where("id = ?", profileID).
			Updates(profileUpd).Error; err != nil {
			return err
		}
	}
	if len(userUpd) > 0 {
		if err := tx.Model(&models.AuthUser{}).Where("id = ?", p.UserID).
			Updates(userUpd).Error; err != nil {
			return err
		}
	}
	// The style that comes back may belong to a group they left in the meantime.
	if style, ok := profileUpd["display_rank"]; ok && want["display_rank"] == nil && style != namestyle.Automatic && style != namestyle.None {
		if err := namestyle.Settle(tx, p.UserID); err != nil {
			return err
		}
	}
	if len(base) == 0 {
		return tx.Where("user_id = ?", profileID).Delete(&models.UserRestrictionBaseline{}).Error
	}
	raw, err := json.Marshal(base)
	if err != nil {
		return err
	}
	return tx.Save(&models.UserRestrictionBaseline{UserID: profileID, Fields: string(raw)}).Error
}

func setFlag(field string, value any, profileUpd, userUpd map[string]any) {
	if field == "is_active" {
		userUpd[field] = value
		return
	}
	profileUpd[field] = value
}

func deref(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func notifyUser(db *gorm.DB, profileID uint, key string, row models.UserRestriction, now time.Time) error {
	var userID uint
	if err := db.Model(&models.Profile{}).Where("id = ?", profileID).
		Pluck("user_id", &userID).Error; err != nil {
		return err
	}
	var endsAt any
	if row.EndsAt != nil {
		endsAt = row.EndsAt.UTC().Format(time.RFC3339)
	}
	n := models.TemplatedNotification(userID, "restriction", key,
		map[string]any{"kind": row.Kind, "reason": row.Reason, "endsAt": endsAt}, "/", now)
	return db.Create(&n).Error
}