package exam

import (
	"slices"
	"strings"
)

// Place is a present province, or a former one that was merged into another on
// 1 July 2025.
type Place struct {
	Code string
	Name string
	// Code of the present province; "" for a present one.
	MergedInto string
	words      []string // folded names that mean this place
}

// present lists the 34 provinces, each followed by the former ones it took in.
var present = [][]string{
	{"An Giang", "Kiên Giang"},
	{"Bắc Ninh", "Bắc Giang"},
	{"Cà Mau", "Bạc Liêu"},
	{"Cao Bằng"},
	{"Cần Thơ", "Hậu Giang", "Sóc Trăng"},
	{"Đà Nẵng", "Quảng Nam"},
	{"Đắk Lắk", "Phú Yên"},
	{"Điện Biên"},
	{"Đồng Nai", "Bình Phước"},
	{"Đồng Tháp", "Tiền Giang"},
	{"Gia Lai", "Bình Định"},
	{"Hà Nội"},
	{"Hà Tĩnh"},
	{"Hải Phòng", "Hải Dương"},
	{"Huế"},
	{"Hưng Yên", "Thái Bình"},
	{"Khánh Hòa", "Ninh Thuận"},
	{"Lai Châu"},
	{"Lạng Sơn"},
	{"Lào Cai", "Yên Bái"},
	{"Lâm Đồng", "Bình Thuận", "Đắk Nông"},
	{"Nghệ An"},
	{"Ninh Bình", "Hà Nam", "Nam Định"},
	{"Phú Thọ", "Hòa Bình", "Vĩnh Phúc"},
	{"Quảng Ngãi", "Kon Tum"},
	{"Quảng Ninh"},
	{"Quảng Trị", "Quảng Bình"},
	{"Sơn La"},
	{"Tây Ninh", "Long An"},
	{"Thái Nguyên", "Bắc Kạn"},
	{"Thanh Hóa"},
	{"TP. Hồ Chí Minh", "Bà Rịa - Vũng Tàu", "Bình Dương"},
	{"Tuyên Quang", "Hà Giang"},
	{"Vĩnh Long", "Bến Tre", "Trà Vinh"},
}

// otherNames are folded spellings beside the name itself.
var otherNames = map[string][]string{
	"tp-ho-chi-minh":  {"ho chi minh", "hcm", "tphcm", "tp hcm"},
	"ba-ria-vung-tau": {"brvt", "br vt", "vung tau"},
	"hue":             {"thua thien hue"},
	"dak-lak":         {"daklak", "dac lac", "dak lac"},
	"dak-nong":        {"daknong", "dac nong"},
	"kon-tum":         {"kontum"},
	"bac-kan":         {"bac can"},
}

// Places holds the present provinces and then the former ones, each by name.
var Places = buildPlaces()

func buildPlaces() []Place {
	place := func(name, into string) Place {
		folded := Fold(name)
		code := strings.ReplaceAll(folded, " ", "-")
		return Place{Code: code, Name: name, MergedInto: into, words: append([]string{folded}, otherNames[code]...)}
	}
	var now, former []Place
	for _, names := range present {
		p := place(names[0], "")
		now = append(now, p)
		for _, name := range names[1:] {
			former = append(former, place(name, p.Code))
		}
	}
	slices.SortFunc(former, func(a, b Place) int { return strings.Compare(a.Code, b.Code) })
	return append(now, former...)
}

var placesByCode = func() map[string]Place {
	m := map[string]Place{}
	for _, p := range Places {
		m[p.Code] = p
	}
	return m
}()

// PlaceByCode returns the province with that code.
func PlaceByCode(code string) (Place, bool) {
	p, ok := placesByCode[code]
	return p, ok
}

// SearchText holds the folded names an exam of this place can be found by.
func (p Place) SearchText() string { return strings.Join(p.words, " ") }

// findPlace returns the province named in folded text, the longest name first.
func findPlace(folded string) (Place, bool) {
	var best Place
	length := 0
	for _, p := range Places {
		for _, w := range p.words {
			if len(w) > length && strings.Contains(" "+folded+" ", " "+w+" ") {
				best, length = p, len(w)
			}
		}
	}
	return best, length > 0
}
