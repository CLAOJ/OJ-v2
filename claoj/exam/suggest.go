package exam

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Slugs of the starting categories. A suggestion names one of them; when a
// publisher has renamed or deleted it, the category stays empty.
const (
	categoryTS10     = "tuyen-sinh-10"
	categoryTHCS     = "hsg-thcs"
	categoryTHPT     = "hsg-thpt-cap-tinh"
	categoryNational = "hsg-quoc-gia"
	categoryOlympic  = "olympic-30-4"
	categoryTHT      = "tin-hoc-tre"
	categorySummer   = "trai-he"
	categoryWinter   = "trai-dong"
)

// kinds finds the kind of exam in folded text; the first match wins. An empty
// category means that it is an exam, but not which kind.
var kinds = []struct {
	re       *regexp.Regexp
	category string
}{
	{regexp.MustCompile(`\b(ts ?10|tuyen sinh (vao )?(lop )?10|vao (lop )?10)\b`), categoryTS10},
	{regexp.MustCompile(`\b(hsg ?qg|hsg quoc gia|hoc sinh gioi quoc gia)\b|^voi\b`), categoryNational},
	{regexp.MustCompile(`\b(hsg ?9|(hsg|hoc sinh gioi) (lop 9|thcs))\b`), categoryTHCS},
	{regexp.MustCompile(`\b(hsg ?1[0-2]|(hsg|hoc sinh gioi) (lop 1[0-2]|thpt))\b`), categoryTHPT},
	{regexp.MustCompile(`\b(olp|olympic) 30 0?4\b`), categoryOlympic},
	{regexp.MustCompile(`\b(tht|tin hoc tre)\b`), categoryTHT},
	{regexp.MustCompile(`\btrai he\b`), categorySummer},
	{regexp.MustCompile(`\btrai dong\b`), categoryWinter},
	{regexp.MustCompile(`\b(hsg|hoc sinh gioi)\b`), ""},
}

func findKind(folded string) (category string, ok bool) {
	for _, k := range kinds {
		if k.re.MatchString(folded) {
			return k.category, true
		}
	}
	return "", false
}

var (
	yearRe = regexp.MustCompile(`\b((?:19|20)\d\d)\b(?:\s*[-–—/]\s*(?:19|20)\d\d\b)?`)
	// A round, table, grade or day, up to a separator or the next such word. One
	// short token or "chuyên" only: in "Bảng điện tử" the word is part of a title.
	partRe = regexp.MustCompile(`^[\s\-–—,.:(]*(vong|bang|khoi|lop|ngay|buoi)\s+((?:khong )?chuyen|[a-z]\d?|\d{1,2}[a-z]?|[ivx]{1,4})\)?(\s*[\-–—,.:(].*|\s*|\s+(?:vong|bang|khoi|lop|ngay|buoi|bai|cau)\s.*)$`)
	// What ends a place written after the year, as in "TS10 2023 Huế - Bài 1".
	placeEndRe = regexp.MustCompile(`[\-–—,.:(]|\s(?:vong|bang|khoi|lop|ngay|buoi|bai|cau)\s`)
	// "Bài 1", "Bài 1a", "Bài 1 DB".
	numberRe = regexp.MustCompile(`^[\s\-–—,.:]*(?:bai|cau|problem)\s*(\d{1,2})\s*([a-z]{0,2})\b`)
	digitsRe = regexp.MustCompile(`\d+`)
)

// parsed is what a problem's name says about its exam.
type parsed struct {
	key      string // the same for every problem of one exam
	name     string
	year     int // 0 for a school year such as 2023-2024
	category string
	place    string
	day      int
	number   int // 0 when the name has none
	suffix   string
}

// parse reads a problem or exam name, such as "HSG12 Long An 2014 - Vòng 1 -
// Bảng A - Bài 2". It fails without a known kind of exam and a year.
func parse(name string) (parsed, bool) {
	text := compose(strings.Join(strings.Fields(name), " "))
	folded := string(foldRunes(text))
	at := yearRe.FindStringSubmatchIndex(folded)
	if at == nil {
		return parsed{}, false
	}
	// Folding can shorten a rune's encoding, so positions are counted in runes.
	cut := func(end int) string { return string(text[:len([]rune(folded[:end]))]) }
	head := cut(at[1])
	kind := Fold(head)
	category, ok := findKind(kind)
	if !ok {
		return parsed{}, false
	}
	out := parsed{name: head, category: category}
	if year := folded[at[2]:at[3]]; at[1] == at[3] {
		out.year, _ = strconv.Atoi(year)
	}
	if p, ok := findPlace(kind); ok {
		out.place = p.Code
	}

	rest, pos := folded[at[1]:], at[1]
	if out.place == "" {
		after := rest
		if end := placeEndRe.FindStringIndex(rest); end != nil {
			after = rest[:end[0]]
		}
		if p, ok := findPlace(Fold(after)); ok {
			pos += len(after)
			rest = folded[pos:]
			out.place, out.name = p.Code, strings.TrimSpace(cut(pos))
		}
	}
	for {
		m := partRe.FindStringSubmatchIndex(rest)
		if m == nil {
			break
		}
		word, value := rest[m[2]:m[3]], rest[m[4]:m[5]]
		if word == "ngay" || word == "buoi" {
			out.day = dayNumber(value)
		} else {
			from, to := len([]rune(folded[:pos+m[2]])), len([]rune(folded[:pos+m[5]]))
			out.name += " - " + string(text[from:to])
		}
		pos += m[6]
		rest = folded[pos:]
	}
	if m := numberRe.FindStringSubmatch(rest); m != nil {
		out.number, _ = strconv.Atoi(m[1])
		out.suffix = m[2]
	}
	// Without spaces: "HSG 9" and "HSG9" are the same exam.
	sum := sha256.Sum256([]byte(strings.ReplaceAll(Fold(out.name), " ", "")))
	out.key = hex.EncodeToString(sum[:])
	return out, true
}

// dayNumber reads "1", "I" or "A"; 0 when it is none of these.
func dayNumber(s string) int {
	if n, err := strconv.Atoi(s); err == nil && n <= 9 {
		return n
	}
	if i := slices.Index([]string{"i", "ii", "iii", "iv"}, s); i >= 0 {
		return i + 1
	}
	if len(s) == 1 && s[0] >= 'a' && s[0] <= 'd' {
		return int(s[0]-'a') + 1
	}
	return 0
}

// Problem is a problem that may belong to an exam. ExamIDs holds the exams that
// have it already.
type Problem struct {
	ID      uint
	Code    string
	Name    string
	Group   string
	ExamIDs []uint
}

// SuggestedProblem is a problem in a suggestion, in exam order.
type SuggestedProblem struct {
	Problem
	Day int
}

// Suggestion is a possible exam, or problems to add to the exam ExamID. Key is
// the same as long as the problems' names say the same exam. Empty fields could
// not be told from the names.
type Suggestion struct {
	Key      string
	ExamID   uint
	Name     string
	Category string // slug
	Year     int
	Place    string // Place code
	National bool
	Problems []SuggestedProblem
}

// Suggest groups the problems that are in no exam by the exam their names give.
// examNames holds the existing exams. unmatched are problems of an exam group
// whose name gives no exam.
func Suggest(problems []Problem, examNames map[uint]string) (suggestions []Suggestion, unmatched []Problem) {
	exams := map[string]uint{} // key -> the exam its problems belong to
	claim := func(key string, id uint) {
		if old, ok := exams[key]; !ok || id < old {
			exams[key] = id
		}
	}
	for _, p := range problems {
		if len(p.ExamIDs) == 0 {
			continue
		}
		if got, ok := parse(p.Name); ok {
			for _, id := range p.ExamIDs {
				claim(got.key, id)
			}
		}
	}
	// An exam's own name is a better sign than that of a problem in it.
	named := map[string]uint{}
	for id, name := range examNames {
		if got, ok := parse(name); ok {
			if old, ok := named[got.key]; !ok || id < old {
				named[got.key] = id
			}
		}
	}
	for key, id := range named {
		exams[key] = id
	}

	type member struct {
		Problem
		parsed
	}
	groups := map[string][]member{}
	for _, p := range problems {
		if len(p.ExamIDs) > 0 {
			continue
		}
		if got, ok := parse(p.Name); ok {
			groups[got.key] = append(groups[got.key], member{p, got})
		} else if _, ok := findKind(Fold(p.Group)); ok {
			unmatched = append(unmatched, p)
		}
	}
	for key, members := range groups {
		slices.SortFunc(members, func(a, b member) int {
			return cmp.Or(cmp.Compare(a.day, b.day), cmp.Compare(a.number, b.number),
				cmp.Compare(a.suffix, b.suffix), compareCodes(a.Code, b.Code))
		})
		first := members[0]
		s := Suggestion{Key: key, ExamID: exams[key], Name: first.name, Category: first.category,
			Year: first.year, Place: first.place, National: first.category == categoryNational}
		// Days only when every problem has one: the editor allows no mix.
		days := !slices.ContainsFunc(members, func(m member) bool { return m.day == 0 })
		for _, m := range members {
			sp := SuggestedProblem{Problem: m.Problem}
			if days {
				sp.Day = m.day
			}
			s.Problems = append(s.Problems, sp)
		}
		suggestions = append(suggestions, s)
	}
	slices.SortFunc(suggestions, func(a, b Suggestion) int {
		return cmp.Or(cmp.Compare(b.Year, a.Year), cmp.Compare(Fold(a.Name), Fold(b.Name)), cmp.Compare(a.Key, b.Key))
	})
	slices.SortFunc(unmatched, func(a, b Problem) int {
		return cmp.Or(cmp.Compare(a.Group, b.Group), cmp.Compare(Fold(a.Name), Fold(b.Name)), cmp.Compare(a.ID, b.ID))
	})
	return suggestions, unmatched
}

// compareCodes orders codes with their numbers as numbers and without
// separators: ts10_2 before ts10_10, olp_22_2 before olp22_3.
func compareCodes(a, b string) int {
	pad := func(s string) string {
		return strings.ReplaceAll(digitsRe.ReplaceAllStringFunc(s, func(d string) string {
			return strings.Repeat("0", max(0, 12-len(d))) + d
		}), "_", "")
	}
	return cmp.Or(cmp.Compare(pad(a), pad(b)), cmp.Compare(a, b))
}
