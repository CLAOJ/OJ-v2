package achievement

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/CLAOJ/claoj/models"
	"gorm.io/gorm"
)

// permissionCodename gates the admin pages for custom achievements.
const permissionCodename = "manage_achievements"

// levels encodes a threshold list for the catalogue row.
func levels(thresholds ...int) string {
	raw, _ := json.Marshal(thresholds)
	return string(raw)
}

// builtin is one row of the catalogue before it reaches the database.
type builtin struct {
	key, nameVi, nameEn, descVi, descEn string
	icon, colour                        string
	hidden                              bool
	levels                              string
}

func catalogue(db *gorm.DB) ([]builtin, error) {
	rows := []builtin{
		{"solver", "Nhà giải thuật", "Solver",
			"Số bài công khai bạn đã giải", "Public problems solved",
			"Trophy", "#037d75", false, levels(10, 20, 50, 100, 200, 500, 1000, 2000)},
		{"streak", "Ngọn lửa bền bỉ", "Streak",
			"Chuỗi ngày giải bài liên tiếp dài nhất", "Longest daily solving streak",
			"Flame", "#b85600", false, levels(7, 14, 30, 90, 180, 365)},
		{"contestant", "Chiến binh đấu trường", "Contestant",
			"Số kỳ thi xếp hạng đã tham gia", "Rated contests entered",
			"Swords", "#0000ff", false, levels(1, 5, 10, 20, 50, 100)},
		{"polyglot", "Thông thạo đa ngôn ngữ", "Polyglot",
			"Số ngôn ngữ lập trình khác nhau bạn đã AC", "Distinct languages accepted",
			"Languages", "#aa00aa", false, levels(2, 3, 5, 7, 10)},
		{"pioneer", "Người tiên phong", "Pioneer",
			"Số bài công khai bạn là người giải được đầu tiên", "Problems you were the first to solve",
			"Flag", "#037d75", true, levels(1, 5, 10, 25, 50)},
		{"first_blood", "Chiến công đầu", "First Blood",
			"Giải được bài đầu tiên", "Your first accepted solution",
			"Droplet", "#d10000", false, ""},
		{"comeback", "Lội ngược dòng", "Comeback",
			"AC một bài sau ít nhất 10 lần nộp sai", "Accepted a problem after 10 failed submissions",
			"Undo2", "#b85600", false, ""},
		{"podium", "Bục vinh quang", "Podium",
			"Lọt top 3 một kỳ thi xếp hạng", "Top 3 in a rated contest",
			"Medal", "#b85600", false, ""},
		{"untouched", "Dũng sĩ vượt ải", "Untouched",
			"AC một bài công khai có tỉ lệ giải được dưới 5%", "Accepted a public problem fewer than 5% of attempted users solved",
			"Sparkles", "#037d75", false, ""},
	}
	for _, tier := range []struct {
		rating int
		name   string
		colour string
	}{
		{1400, "Specialist", "#037d75"},
		{1600, "Expert", "#0000ff"},
		{1900, "Candidate Master", "#aa00aa"},
		{2200, "Master", "#b85600"},
		{2400, "Grandmaster", "#d10000"},
	} {
		rows = append(rows, builtin{
			key:    "tier:" + strconv.Itoa(tier.rating),
			nameVi: tier.name,
			nameEn: tier.name,
			descVi: "Đạt mốc rating " + strconv.Itoa(tier.rating),
			descEn: "Reached a rating of " + strconv.Itoa(tier.rating),
			icon:   "Crown", colour: tier.colour,
		})
	}

	var types []models.ProblemType
	if err := db.Order("id ASC").Find(&types).Error; err != nil {
		return nil, err
	}
	for _, pt := range types {
		suffix := ":" + strconv.Itoa(int(pt.ID))
		rows = append(rows,
			builtin{
				key:    "specialist" + suffix,
				nameVi: "Chuyên gia " + pt.FullName, nameEn: "Specialist: " + pt.FullName,
				descVi: "Số bài công khai thuộc dạng " + pt.FullName + " bạn đã giải",
				descEn: "Public problems solved of type " + pt.FullName,
				icon:   "Puzzle", colour: "#037d75", levels: levels(25, 50, 100, 150, 200),
			},
			builtin{
				key:    "tag_master" + suffix,
				nameVi: "Bậc thầy " + pt.FullName, nameEn: "Master of " + pt.FullName,
				descVi: "Giải toàn bộ bài công khai thuộc dạng " + pt.FullName,
				descEn: "Solved every public problem of type " + pt.FullName,
				icon:   "Star", colour: "#aa00aa", hidden: true,
			},
		)
	}
	return rows, nil
}

// Seed creates the built-in catalogue and the manage permission. Re-running it
// refreshes the copy and thresholds but leaves an admin's hidden/active flags
// untouched, so it is safe on every start.
func Seed(db *gorm.DB) error {
	rows, err := catalogue(db)
	if err != nil {
		return err
	}
	now := time.Now()
	var renumbered []uint
	for _, b := range rows {
		var existing models.Achievement
		if err := db.Where("`key` = ?", b.key).Limit(1).Find(&existing).Error; err != nil {
			return err
		}
		if existing.ID == 0 {
			row := models.Achievement{
				Key: b.key, Builtin: true, Kind: "builtin",
				NameVi: b.nameVi, NameEn: b.nameEn, DescVi: b.descVi, DescEn: b.descEn,
				Icon: b.icon, Colour: b.colour, Hidden: b.hidden, Active: true,
				Levels: b.levels, CreatedAt: now,
			}
			if err := db.Create(&row).Error; err != nil {
				return err
			}
			continue
		}
		if err := db.Model(&models.Achievement{}).Where("id = ?", existing.ID).
			Updates(map[string]any{
				"builtin": true, "kind": "builtin",
				"name_vi": b.nameVi, "name_en": b.nameEn,
				"desc_vi": b.descVi, "desc_en": b.descEn,
				"icon": b.icon, "colour": b.colour, "levels": b.levels,
			}).Error; err != nil {
			return err
		}
		if existing.Levels != b.levels {
			renumbered = append(renumbered, existing.ID)
		}
	}
	// New thresholds renumber the levels, and the one-time backfill has
	// already run: re-evaluate everyone (silently; levels only go up).
	for _, id := range renumbered {
		if err := BackfillAchievement(db, id); err != nil {
			return err
		}
	}

	return seedPermission(db)
}

func seedPermission(db *gorm.DB) error {
	var ct models.DjangoContentType
	if err := db.Where("app_label = ? AND model = ?", "judge", "achievement").
		Limit(1).Find(&ct).Error; err != nil {
		return err
	}
	if ct.ID == 0 {
		ct = models.DjangoContentType{AppLabel: "judge", Model: "achievement"}
		if err := db.Create(&ct).Error; err != nil {
			return err
		}
	}

	var n int64
	if err := db.Model(&models.AuthPermission{}).
		Where("content_type_id = ? AND codename = ?", ct.ID, permissionCodename).
		Count(&n).Error; err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	return db.Create(&models.AuthPermission{
		Name:          "Can manage achievements",
		ContentTypeID: ct.ID,
		Codename:      permissionCodename,
	}).Error
}

// regradeOnce sets every holder of a builtin to the level its rule gives now,
// lowering or removing (with its featured slot) as well as raising. It is for
// a rule that came to count less; doneKey makes it run once.
func regradeOnce(db *gorm.DB, key, doneKey string) error {
	var done models.MiscConfig
	if db.Where("`key` = ?", doneKey).Limit(1).Find(&done); done.Value == "1" {
		return nil
	}
	var a models.Achievement
	if err := db.Where("`key` = ?", key).First(&a).Error; err != nil {
		return err
	}
	r := ruleFor(a)
	var holders []models.UserAchievement
	if err := db.Where("achievement_id = ?", a.ID).Find(&holders).Error; err != nil {
		return err
	}
	for _, h := range holders {
		value, err := r.Value(db, h.UserID, a)
		if err != nil {
			return err
		}
		level := levelFor(a.Thresholds(), value)
		switch {
		case level <= 0:
			err = db.Transaction(func(tx *gorm.DB) error {
				if err := tx.Delete(&models.UserAchievement{}, h.ID).Error; err != nil {
					return err
				}
				return tx.Where("user_id = ? AND achievement_id = ?", h.UserID, a.ID).
					Delete(&models.FeaturedAchievement{}).Error
			})
		case level != h.Level:
			err = db.Model(&models.UserAchievement{}).Where("id = ?", h.ID).Update("level", level).Error
		}
		if err != nil {
			return err
		}
	}
	return db.Where(models.MiscConfig{Key: doneKey}).Assign(models.MiscConfig{Value: "1"}).
		FirstOrCreate(&models.MiscConfig{}).Error
}
