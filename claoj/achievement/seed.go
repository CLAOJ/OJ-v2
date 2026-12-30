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
		// Hidden moments (2026-12-02 set): shown only once earned.
		{"reverse_sweep", "Lật kèo", "Reverse Sweep",
			"Vươn lên hạng 1 một kỳ thi xếp hạng nhờ bài nộp trong phút cuối", "Took 1st place in a rated contest with a submission in its final minute",
			"Rocket", "#d10000", true, ""},
		{"finishing_blow", "Đòn kết liễu", "Finishing Blow",
			"AC một bài trong phút cuối của kỳ thi xếp hạng", "Accepted a problem in the final minute of a rated contest",
			"Clock", "#b85600", true, ""},
		{"night_owl", "Cú đêm", "Night Owl",
			"AC một bài trong khoảng 2 giờ đến 4 giờ sáng", "Accepted a problem between 2 and 4 a.m.",
			"Moon", "#0000ff", true, ""},
		{"one_shot", "Bách phát bách trúng", "One Shot",
			"AC ngay lần nộp đầu tiên một bài có tỉ lệ giải được dưới 10%", "Accepted on the first try a problem fewer than 10% of attempting users solved",
			"Target", "#d10000", true, ""},
		{"first_to_solve", "Đánh nhanh thắng nhanh", "First to Solve",
			"Người đầu tiên giải trọn vẹn một bài trong kỳ thi xếp hạng", "First to fully solve a problem in a rated contest",
			"Zap", "#b85600", true, ""},
		{"clean_sweep", "Toàn thắng", "Clean Sweep",
			"Đạt điểm tối đa mọi bài của một kỳ thi xếp hạng", "Full score on every problem of a rated contest",
			"Award", "#aa00aa", true, ""},
		{"dark_horse", "Ngựa ô", "Dark Horse",
			"Tăng ít nhất 300 rating sau một kỳ thi", "Gained at least 300 rating in one contest",
			"Compass", "#037d75", true, ""},
		{"unyielding", "Bền bỉ", "Unyielding",
			"AC một bài sau ít nhất 50 lần nộp sai", "Accepted a problem after 50 failed submissions",
			"Mountain", "#b85600", true, ""},
		{"anniversary", "Mừng tuổi", "Anniversary",
			"Số lần AC vào ngày kỷ niệm tham gia CLAOJ", "Join anniversaries celebrated with an accepted solution",
			"Gift", "#aa00aa", true, levels(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)},
		{"bug_hunter", "Thợ săn bug", "Bug Hunter",
			"Số báo lỗi của bạn được xác nhận là đúng", "Your bug reports confirmed as real",
			"Bug", "#d10000", false, levels(1, 5, 15, 30)},
		{ExamTakerKey, "Sĩ tử", "Exam Taker",
			"Số đề thi bạn đã thi thử từ 30 phút trở lên và có điểm, ở chế độ bất kỳ", "Mock exams of at least 30 minutes finished with a score, in any mode",
			"ScrollText", "#037d75", false, levels(1, 5, 10, 25, 50, 100)},
		{ExamStrictKey, "Bản lĩnh trường thi", "Under Pressure",
			"Số đề thi bạn đã thi thử từ 30 phút trở lên và có điểm, ở chế độ Như thi thật", "Mock exams of at least 30 minutes finished with a score, in exam mode",
			"Timer", "#d10000", false, levels(1, 5, 10, 25, 50)},
		// Hidden: an account made later can never earn it (see LegacyKey).
		{LegacyKey, "Di sản", "Legacy",
			"Đồng hành cùng CLAOJ từ phiên bản đầu tiên (tạo tài khoản trước 02/12/2026)", "With CLAOJ since the first version days (joined before 2 Dec 2026)",
			"Gem", "#aa00aa", true, ""},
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
		if pt.Name == "uncategorized" || pt.Name == "adhoc" {
			continue // not topics: no badges
		}
		suffix := ":" + strconv.Itoa(int(pt.ID))
		rows = append(rows,
			builtin{
				key:    "specialist" + suffix,
				nameVi: "Chuyên gia " + pt.FullName, nameEn: "Specialist: " + pt.FullName,
				descVi: "Số bài công khai thuộc dạng " + pt.FullName + " bạn đã giải",
				descEn: "Public problems solved of type " + pt.FullName,
				icon:   "Puzzle", colour: "#037d75", levels: levels(5, 10, 25, 50, 100),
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
	keys := make([]string, 0, len(rows))
	for _, b := range rows {
		keys = append(keys, b.key)
	}
	// Built-ins that left the catalogue (a dropped type) are switched off, not
	// deleted: holders' rows stay.
	if err := db.Model(&models.Achievement{}).
		Where("builtin = ? AND `key` NOT IN ?", true, keys).
		Update("active", false).Error; err != nil {
		return err
	}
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
