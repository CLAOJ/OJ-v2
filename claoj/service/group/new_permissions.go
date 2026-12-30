package group

import (
	"maps"
	"slices"
	"strings"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Holder is a group or a person (auth_user.id); the other id is 0.
type Holder struct{ GroupID, UserID uint }

type idSet map[uint]bool

func setOf(ids []uint) idSet {
	s := idSet{}
	for _, id := range ids {
		s[id] = true
	}
	return s
}

// levelAt is the lowest level of an object whose ordinary permissions are
// exactly those held, or 0. levels holds the ordinary permissions of the object.
// Pending ones do not count unless they are held. The picker does the same
// (levelOf in permissionLevels.ts).
func levelAt(levels map[uint]int, held, pending idSet) int {
	exact := func(level int) bool {
		for id, l := range levels {
			if held[id] != (l <= level) && (held[id] || !pending[id]) {
				return false
			}
		}
		return true
	}
	if exact(0) {
		return 0
	}
	for level := 1; level <= 2; level++ {
		if exact(level) {
			return level
		}
	}
	return 0
}

// ordinaryPermissions are the ids and levels of the ordinary permissions, by object.
func ordinaryPermissions(ids map[string]uint) map[string]map[uint]int {
	out := map[string]map[uint]int{}
	for name, id := range ids {
		info := auth.PermCatalogue[name]
		if info.Level == 0 {
			continue
		}
		if out[info.Object] == nil {
			out[info.Object] = map[uint]int{}
		}
		out[info.Object][id] = info.Level
	}
	return out
}

// catalogueIDs are the auth_permission ids of the catalogue, by codename.
func catalogueIDs(tx *gorm.DB) (map[string]uint, error) {
	var rows []struct {
		ID                 uint
		AppLabel, Codename string
	}
	err := tx.Table("auth_permission p").Joins("JOIN django_content_type ct ON ct.id = p.content_type_id").
		Select("p.id, ct.app_label, p.codename").Order("p.id DESC").Scan(&rows).Error
	ids := map[string]uint{}
	for _, r := range rows {
		if name := r.AppLabel + "." + r.Codename; auth.PermCatalogue[name].Object != "" {
			ids[name] = r.ID
		}
	}
	return ids, err
}

// NotePermissions finds the permissions that came with a release. It creates
// those that are missing in auth_permission, and marks every group and person at
// a level that one joins, until a superuser grants or dismisses it. Nobody gets
// one by itself. Where nothing was noted before, all of them are taken as known.
func NotePermissions(database *gorm.DB) error {
	return db.InTx(database, func(tx *gorm.DB) error {
		var known []string
		if err := tx.Model(&models.KnownPermission{}).Pluck("codename", &known).Error; err != nil {
			return err
		}
		fresh := []string{}
		for _, name := range slices.Sorted(maps.Keys(auth.PermCatalogue)) {
			if slices.Contains(known, name) {
				continue
			}
			// Of several replicas, the one that inserts it does the rest.
			res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.KnownPermission{Codename: name})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected > 0 {
				fresh = append(fresh, name)
			}
		}
		if len(fresh) == 0 {
			return nil
		}
		ids, err := catalogueIDs(tx)
		if err != nil {
			return err
		}
		for _, name := range fresh {
			if ids[name] == 0 {
				if err := createPermission(tx, name); err != nil {
					return err
				}
			}
		}
		if len(known) == 0 {
			return nil
		}
		if ids, err = catalogueIDs(tx); err != nil {
			return err
		}
		return markHolders(tx, ids, fresh)
	})
}

func createPermission(tx *gorm.DB, name string) error {
	app, codename, _ := strings.Cut(name, ".")
	_, model, _ := strings.Cut(codename, "_")
	_, err := models.SeedAppPermissions(tx, app, strings.ReplaceAll(model, "_", ""),
		models.AuthPermission{Codename: codename, Name: "Can " + strings.ReplaceAll(codename, "_", " ")})
	return err
}

// markHolders marks the fresh permissions for everyone at a level that one joins.
func markHolders(tx *gorm.DB, ids map[string]uint, fresh []string) error {
	var grants, marks []models.PermissionMark
	if err := tx.Model(&models.AuthGroupPermission{}).Select("group_id, 0 AS user_id, permission_id").Scan(&grants).Error; err != nil {
		return err
	}
	var own []models.PermissionMark
	if err := tx.Model(&models.AuthUserPermission{}).Select("0 AS group_id, user_id, permission_id").Scan(&own).Error; err != nil {
		return err
	}
	if err := tx.Find(&marks).Error; err != nil {
		return err
	}
	byHolder := func(rows []models.PermissionMark) map[Holder]idSet {
		out := map[Holder]idSet{}
		for _, r := range rows {
			h := Holder{r.GroupID, r.UserID}
			if out[h] == nil {
				out[h] = idSet{}
			}
			out[h][r.PermissionID] = true
		}
		return out
	}
	pending := byHolder(marks)
	objects := ordinaryPermissions(ids)
	for holder, held := range byHolder(append(grants, own...)) {
		waiting := maps.Clone(pending[holder])
		if waiting == nil {
			waiting = idSet{}
		}
		for _, name := range fresh {
			waiting[ids[name]] = true
		}
		for _, name := range fresh {
			info, id := auth.PermCatalogue[name], ids[name]
			if info.Level == 0 || held[id] || levelAt(objects[info.Object], held, waiting) < info.Level {
				continue
			}
			mark := models.PermissionMark{GroupID: holder.GroupID, UserID: holder.UserID, PermissionID: id}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&mark).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func marksOf(tx *gorm.DB, h Holder) *gorm.DB {
	return tx.Model(&models.PermissionMark{}).Where("group_id = ? AND user_id = ?", h.GroupID, h.UserID)
}

// NewPermissionsOf are the ids of the new permissions that wait for a decision.
func NewPermissionsOf(tx *gorm.DB, h Holder) ([]uint, error) {
	ids := []uint{}
	err := marksOf(tx, h).Order("permission_id").Pluck("permission_id", &ids).Error
	return ids, err
}

// settleMarks removes the marks that need no decision any more: those dismissed
// or granted, and those of a level that the holder has left.
func settleMarks(tx *gorm.DB, h Holder, dismissed []uint) error {
	marks, err := NewPermissionsOf(tx, h)
	if err != nil || len(marks) == 0 {
		return err
	}
	var heldIDs []uint
	q := tx.Model(&models.AuthGroupPermission{}).Where("group_id = ?", h.GroupID)
	if h.UserID != 0 {
		q = tx.Model(&models.AuthUserPermission{}).Where("user_id = ?", h.UserID)
	}
	if err := q.Pluck("permission_id", &heldIDs).Error; err != nil {
		return err
	}
	ids, err := catalogueIDs(tx)
	if err != nil {
		return err
	}
	held, waiting, no := setOf(heldIDs), setOf(marks), setOf(dismissed)
	keep := idSet{}
	for _, levels := range ordinaryPermissions(ids) {
		at := levelAt(levels, held, waiting)
		for id, level := range levels {
			keep[id] = waiting[id] && !held[id] && !no[id] && at >= level
		}
	}
	gone := slices.DeleteFunc(marks, func(id uint) bool { return keep[id] })
	if len(gone) == 0 {
		return nil
	}
	return marksOf(tx, h).Where("permission_id IN ?", gone).Delete(&models.PermissionMark{}).Error
}
