// Package namestyle holds the one rule for how a name looks: which styles exist,
// who may have one, and which of them shows.
//
// judge_profile.display_rank is the choice made for a person: Automatic, None or
// a style. Restrictions write Banned and Restricted there. What shows is worked
// out when it is read (Rules.Show), so a stored choice that is no longer allowed
// never shows.
package namestyle

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	Automatic = "user" // Django's default for display_rank
	None      = "none"

	Banned     = "banned"
	Restricted = "restricted"
	Admin      = "admin"

	// ConfigKey is the judge_miscconfig row with the looks.
	ConfigKey = "display_rank_styles"
)

// Style is how a name looks.
type Style struct {
	Color     string `json:"color"`     // #rgb / #rrggbb, "" = keep the rating colour
	Bold      bool   `json:"bold"`      // bold name
	Strike    bool   `json:"strike"`    // struck-through name
	Italic    bool   `json:"italic"`    // italic name
	Underline bool   `json:"underline"` // underlined name (otherwise never underlined)
	Prefix    string `json:"prefix"`    // emoji / short text before the name
}

// Defaults are v1's ranks.scss.
var Defaults = map[string]Style{
	Admin:      {Bold: true},
	"staff":    {Color: "#ff888a", Bold: true, Prefix: "🔥"},
	"teacher":  {Prefix: "🧑‍🏫"},
	Banned:     {Strike: true, Prefix: "🚫"},
	Restricted: {Color: "#888888", Prefix: "⛔"},
	"tst24":    {Color: "#fb9ec6", Prefix: "👑"},
}

// BuiltIn styles always exist, and the site gives them by itself.
var BuiltIn = []string{Banned, Restricted, Admin}

func IsBuiltIn(key string) bool { return slices.Contains(BuiltIn, key) }

// Load reads the looks. Built-in ones that are missing get their first look.
func Load(db *gorm.DB) (map[string]Style, error) {
	var cfg models.MiscConfig
	if err := db.Where("`key` = ?", ConfigKey).Limit(1).Find(&cfg).Error; err != nil {
		return nil, err
	}
	styles := map[string]Style{}
	if cfg.ID == 0 || json.Unmarshal([]byte(cfg.Value), &styles) != nil || styles == nil {
		return Defaults, nil
	}
	for _, key := range BuiltIn {
		if _, ok := styles[key]; !ok {
			styles[key] = Defaults[key]
		}
	}
	return styles, nil
}

var (
	validKey   = regexp.MustCompile(`^[a-z0-9_]{1,10}$`) // display_rank is varchar(10)
	validColor = regexp.MustCompile(`^(#[0-9a-fA-F]{3}|#[0-9a-fA-F]{6})?$`)
)

// Validate returns a user-facing error, or "" when every entry is safe to drop
// into CSS (the web app builds selectors and content from these).
func Validate(styles map[string]Style) string {
	if len(styles) > 30 {
		return "too many ranks"
	}
	for key, s := range styles {
		if key == Automatic || key == None || !validKey.MatchString(key) {
			return "invalid rank: " + key
		}
		if !validColor.MatchString(s.Color) {
			return "invalid colour for " + key
		}
		if utf8.RuneCountInString(s.Prefix) > 8 || !utf8.ValidString(s.Prefix) {
			return "prefix too long for " + key
		}
	}
	for _, key := range BuiltIn {
		s, ok := styles[key]
		if !ok {
			return "the style " + key + " cannot be removed"
		}
		if s.Color == "" && !s.Bold && !s.Strike && !s.Italic && !s.Underline && strings.TrimSpace(s.Prefix) == "" {
			return "the style " + key + " needs at least one mark"
		}
	}
	return ""
}

// GroupStyle is a permission group in the order that superusers set.
type GroupStyle struct {
	GroupID uint
	Name    string
	Style   string // "" for none
}

// Groups returns all permission groups, the highest first. Those without a place come last, by name.
func Groups(db *gorm.DB) ([]GroupStyle, error) {
	var rows []struct {
		ID       uint
		Name     string
		Position *int
		Style    *string
	}
	if err := db.Table("auth_group g").Select("g.id, g.name, s.position, s.style").
		Joins("LEFT JOIN permission_group_setting s ON s.group_id = g.id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	place := func(p *int) int {
		if p == nil {
			return math.MaxInt
		}
		return *p
	}
	slices.SortFunc(rows, func(a, b struct {
		ID       uint
		Name     string
		Position *int
		Style    *string
	}) int {
		if pa, pb := place(a.Position), place(b.Position); pa != pb {
			if pa < pb {
				return -1
			}
			return 1
		}
		if c := strings.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return int(a.ID) - int(b.ID)
	})
	out := make([]GroupStyle, len(rows))
	for i, r := range rows {
		out[i] = GroupStyle{GroupID: r.ID, Name: r.Name}
		if r.Style != nil {
			out[i].Style = *r.Style
		}
	}
	return out, nil
}

// Rules are the styles that exist and the groups they are tied to.
type Rules struct {
	Styles map[string]Style
	groups []GroupStyle // only those with an existing optional style, the highest first
}

func LoadRules(db *gorm.DB) (Rules, error) {
	styles, err := Load(db)
	if err != nil {
		return Rules{}, err
	}
	all, err := Groups(db)
	if err != nil {
		return Rules{}, err
	}
	r := Rules{Styles: styles}
	for _, g := range all {
		if r.optional(g.Style) {
			r.groups = append(r.groups, g)
		}
	}
	return r, nil
}

func (r Rules) optional(key string) bool {
	_, ok := r.Styles[key]
	return ok && !IsBuiltIn(key)
}

// MayChoose reports whether a person in these groups may be given the style by hand.
func (r Rules) MayChoose(key string, groupIDs []uint) bool {
	if key == Automatic || key == None {
		return true
	}
	if !r.optional(key) {
		return false
	}
	tied := false
	for _, g := range r.groups {
		if g.Style == key {
			tied = true
			if slices.Contains(groupIDs, g.GroupID) {
				return true
			}
		}
	}
	return !tied
}

// Choice is what the editor shows as chosen: a stored value that is not allowed counts as Automatic.
func (r Rules) Choice(stored string, groupIDs []uint) string {
	if r.MayChoose(stored, groupIDs) {
		return stored
	}
	return Automatic
}

// Show is the style that a name has, "" for the plain rating colour.
func (r Rules) Show(stored string, superuser bool, groupIDs []uint) string {
	if stored == Banned || stored == Restricted {
		return stored
	}
	switch choice := r.Choice(stored, groupIDs); choice {
	case None:
		return ""
	case Automatic:
	default:
		return choice
	}
	if superuser {
		return Admin
	}
	for _, g := range r.groups {
		if slices.Contains(groupIDs, g.GroupID) {
			return g.Style
		}
	}
	return ""
}

// ShownAll maps the username of everyone whose name has a style to that style.
func (r Rules) ShownAll(db *gorm.DB) (map[string]string, error) {
	groupsOf := map[uint][]uint{} // auth_user.id
	ids := []uint{0}
	for _, g := range r.groups {
		ids = append(ids, g.GroupID)
	}
	var members []models.AuthUserGroup
	if err := db.Select("user_id", "group_id").Where("group_id IN ?", ids).Find(&members).Error; err != nil {
		return nil, err
	}
	for _, m := range members {
		groupsOf[m.UserID] = append(groupsOf[m.UserID], m.GroupID)
	}
	var people []struct {
		UserID      uint
		Username    string
		DisplayRank string
		IsSuperuser bool
	}
	if err := db.Table("judge_profile p").
		Select("p.user_id, au.username, p.display_rank, au.is_superuser").
		Joins("JOIN auth_user au ON au.id = p.user_id").
		Where("p.display_rank NOT IN ? OR au.is_superuser = ? OR EXISTS (SELECT 1 FROM auth_user_groups ug WHERE ug.user_id = p.user_id AND ug.group_id IN ?)",
			[]string{Automatic, None, ""}, true, ids).
		Scan(&people).Error; err != nil {
		return nil, err
	}
	shown := map[string]string{}
	for _, p := range people {
		if key := r.Show(p.DisplayRank, p.IsSuperuser, groupsOf[p.UserID]); key != "" {
			shown[p.Username] = key
		}
	}
	return shown, nil
}

// outsiders are the people who chose a tied style without being in one of its
// groups; userID 0 means anyone. The groups go in as values, because the
// two tables need not have the same collation.
func outsiders(tx *gorm.DB, style string, groupIDs []uint, userID uint) *gorm.DB {
	q := tx.Table("judge_profile").
		Where("judge_profile.display_rank = ?", style).
		Where("NOT EXISTS (SELECT 1 FROM auth_user_groups ug WHERE ug.user_id = judge_profile.user_id AND ug.group_id IN ?)", groupIDs)
	if userID != 0 {
		q = q.Where("judge_profile.user_id = ?", userID)
	}
	return q
}

func tied(tx *gorm.DB) (map[string][]uint, error) {
	var rows []models.PermissionGroupSetting
	// The join leaves out groups that were deleted outside this site's API, as Groups does.
	if err := tx.Joins("JOIN auth_group g ON g.id = permission_group_setting.group_id").
		Where("style <> ''").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[string][]uint{}
	for _, r := range rows {
		out[r.Style] = append(out[r.Style], r.GroupID)
	}
	return out, nil
}

// Settle puts people back to Automatic who chose a tied style and are in none of
// its groups any more. userID is an auth_user.id, 0 for everyone.
func Settle(tx *gorm.DB, userID uint) error {
	styles, err := tied(tx)
	if err != nil {
		return err
	}
	for style, groupIDs := range styles {
		if err := automatic(tx, func() *gorm.DB { return outsiders(tx, style, groupIDs, userID) }); err != nil {
			return err
		}
	}
	return nil
}

// automatic takes the chosen style from the people that match finds. They are
// read first and changed by id: display_rank has no index, so changing them in
// one go would lock every profile of the site.
func automatic(tx *gorm.DB, match func() *gorm.DB) error {
	var ids []uint
	if err := match().Pluck("judge_profile.id", &ids).Error; err != nil {
		return err
	}
	for chunk := range slices.Chunk(ids, 500) {
		if err := match().Where("judge_profile.id IN ?", chunk).UpdateColumn("display_rank", Automatic).Error; err != nil {
			return err
		}
	}
	return nil
}

// InUseError says who would lose a style that they chose.
type InUseError struct {
	Count     int64
	Usernames []string // the first ones
}

func (e *InUseError) Error() string {
	return fmt.Sprintf("%d people outside the group chose this style", e.Count)
}

// CheckOutsiders returns an InUseError when people chose one of these styles and may no longer have it.
func CheckOutsiders(tx *gorm.DB, styles ...string) error {
	groups, err := tied(tx)
	if err != nil {
		return err
	}
	found := &InUseError{Usernames: []string{}}
	slices.Sort(styles)
	for _, style := range slices.Compact(styles) {
		if len(groups[style]) == 0 {
			continue
		}
		var n int64
		if err := outsiders(tx, style, groups[style], 0).Count(&n).Error; err != nil {
			return err
		}
		found.Count += n
		var names []string
		if err := outsiders(tx, style, groups[style], 0).Joins("JOIN auth_user au ON au.id = judge_profile.user_id").
			Order("au.username").Limit(20).Pluck("au.username", &names).Error; err != nil {
			return err
		}
		found.Usernames = append(found.Usernames, names...)
	}
	if found.Count > 0 {
		return found
	}
	return nil
}

var (
	// ErrChanged refuses to replace styles that somebody else changed since they were read.
	ErrChanged = errors.New("somebody else changed the styles in the meantime")
	// ErrTied refuses to delete a style of a group for somebody who may not tie styles.
	ErrTied = errors.New("only superusers can delete a style that belongs to a group")
)

// Version tells whether the styles are still those that somebody read.
func Version(styles map[string]Style) string {
	raw, _ := json.Marshal(styles) // sorts the keys
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:8])
}

// Save stores the looks. Styles that are gone are also taken from groups and
// people. version, when not empty, is that of the styles the change began with;
// mayUntie allows deleting styles that belong to a group.
func Save(tx *gorm.DB, styles map[string]Style, version string, mayUntie bool) error {
	if msg := Validate(styles); msg != "" {
		return errors.New(msg)
	}
	// Locked, so that of two at the same moment the second sees the first.
	before, err := Load(tx.Clauses(clause.Locking{Strength: "UPDATE"}))
	if err != nil {
		return err
	}
	if version != "" && version != Version(before) {
		return ErrChanged
	}
	if !mayUntie {
		groups, err := tied(tx)
		if err != nil {
			return err
		}
		for key := range before {
			if _, kept := styles[key]; !kept && len(groups[key]) > 0 {
				return ErrTied
			}
		}
	}
	raw, err := json.Marshal(styles)
	if err != nil {
		return err
	}
	cfg := models.MiscConfig{Key: ConfigKey}
	if err := tx.Where("`key` = ?", ConfigKey).Assign(models.MiscConfig{Value: string(raw)}).FirstOrCreate(&cfg).Error; err != nil {
		return err
	}
	for key := range before {
		if _, kept := styles[key]; kept {
			continue
		}
		if err := tx.Model(&models.PermissionGroupSetting{}).Where("style = ?", key).Update("style", "").Error; err != nil {
			return err
		}
		if err := automatic(tx, func() *gorm.DB { return tx.Table("judge_profile").Where("display_rank = ?", key) }); err != nil {
			return err
		}
	}
	return nil
}
