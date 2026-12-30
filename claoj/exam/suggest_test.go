package exam

import (
	"bufio"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	for in, want := range map[string]parsed{
		"TS10 Đắk Lắk 2023 - Bài 1":                     {name: "TS10 Đắk Lắk 2023", year: 2023, category: categoryTS10, place: "dak-lak", number: 1},
		"HSG12  Long An 2015 - Vòng 1 - Bảng A – Bài 2": {name: "HSG12 Long An 2015 - Vòng 1 - Bảng A", year: 2015, category: categoryTHPT, place: "long-an", number: 2},
		"HSG12 Tây Ninh 2026 - Vòng 1 - Bài 1b":         {name: "HSG12 Tây Ninh 2026 - Vòng 1", year: 2026, category: categoryTHPT, place: "tay-ninh", number: 1, suffix: "b"},
		"HSG12 Long An 2010 - Bài 1 DB":                 {name: "HSG12 Long An 2010", year: 2010, category: categoryTHPT, place: "long-an", number: 1, suffix: "db"},
		"THT Long An 2024- Bảng C - Bài 1":              {name: "THT Long An 2024 - Bảng C", year: 2024, category: categoryTHT, place: "long-an", number: 1},
		"TS10 - Tiền Giang 2025 - Tính tổng":            {name: "TS10 - Tiền Giang 2025", year: 2025, category: categoryTS10, place: "tien-giang"},
		"Olympic 30/4 - năm 2013 - Khối 10 - Cáp quang": {name: "Olympic 30/4 - năm 2013 - Khối 10", year: 2013, category: categoryOlympic},
		"OLP 30/4 lần 22 năm 2016 - Khối 11 - Du thám":  {name: "OLP 30/4 lần 22 năm 2016 - Khối 11", year: 2016, category: categoryOlympic},
		"Trại hè Phương Nam 2019 - Bảng điện tử":        {name: "Trại hè Phương Nam 2019", year: 2019, category: categorySummer},
		"HSGQG 2024 - Ngày 2 - Bài 4":                   {name: "HSGQG 2024", year: 2024, category: categoryNational, day: 2, number: 4},
		"HSG12 Huế 2022 Vòng 2 Bài 3":                   {name: "HSG12 Huế 2022 - Vòng 2", year: 2022, category: categoryTHPT, place: "hue", number: 3},
		"HSG9 Hà Nội 2023-2024 - Bài 1":                 {name: "HSG9 Hà Nội 2023-2024", category: categoryTHCS, place: "ha-noi", number: 1},
		"TS10 2023 Đắk Lắk - Bài 1":                     {name: "TS10 2023 Đắk Lắk", year: 2023, category: categoryTS10, place: "dak-lak", number: 1},
		"TS10 2023 Huế":                                 {name: "TS10 2023 Huế", year: 2023, category: categoryTS10, place: "hue"},
		"HSG12 Long An 2024 - Vòng 2 (Ngày 1) - Bài 1":  {name: "HSG12 Long An 2024 - Vòng 2", year: 2024, category: categoryTHPT, place: "long-an", day: 1, number: 1},
		"THT Đà Nẵng 2022 - Bảng chuyên - Bài 1":        {name: "THT Đà Nẵng 2022 - Bảng chuyên", year: 2022, category: categoryTHT, place: "da-nang", number: 1},
		"THT Đà Nẵng 2022 - Bảng không chuyên - Bài 1":  {name: "THT Đà Nẵng 2022 - Bảng không chuyên", year: 2022, category: categoryTHT, place: "da-nang", number: 1},
		"HSG Cần Thơ 2020 - Bài 1":                      {name: "HSG Cần Thơ 2020", year: 2020, place: "can-tho", number: 1},
	} {
		got, ok := parse(in)
		require.True(t, ok, in)
		require.Len(t, got.key, 64)
		got.key = ""
		require.Equal(t, want, got, in)
	}
	for _, in := range []string{"Di cư", "Quân mã", "Free Contest 2023 - Bài 1", "HSG12 Long An", "Chơi với số 2024"} {
		_, ok := parse(in)
		require.False(t, ok, in)
	}
}

func TestParseIgnoresSpacesInTheKey(t *testing.T) {
	a, _ := parse("TS10 Đắk Lắk 2023 - Bài 1")
	b, _ := parse("TS 10 Đắk Lắk 2023 - Bài 2")
	require.Equal(t, a.key, b.key)
}

func problem(id uint, code, name string) Problem {
	return Problem{ID: id, Code: code, Name: name, Group: "HSG Tỉnh"}
}

func codes(s Suggestion) string {
	out := []string{}
	for _, p := range s.Problems {
		out = append(out, p.Code)
	}
	return strings.Join(out, " ")
}

func TestSuggestGroups(t *testing.T) {
	got, unmatched := Suggest([]Problem{
		problem(1, "b10", "HSG9 Cà Mau 2023 - Bài 10"),
		problem(2, "b2", "HSG9 CÀ MAU 2023 – Bài 2"),
		problem(3, "b1", "HSG9  Cà Mau 2023- Bài 1"),
		problem(4, "t10", "TS10 Hà Tĩnh 2024 - Số đẹp"),
		problem(5, "t_9", "TS10 Hà Tĩnh 2024 - Đoạn thẳng"),
		problem(6, "d2", "HSGQG 2022 - Ngày 2 - Bài 1"),
		problem(7, "d1", "HSGQG 2022 - Ngày 1 - Bài 3"),
		problem(8, "a", "THT Long An 2012 - Bảng B - Bài 1"),
		problem(9, "c", "THT Long An 2012 - Bảng C - Bài 1"),
		problem(10, "x", "Di cư"),
		{ID: 11, Code: "y", Name: "Luyện tập", Group: "Cơ bản"},
	}, nil)
	require.Len(t, got, 5)
	require.Equal(t, "TS10 Hà Tĩnh 2024", got[0].Name)
	require.Equal(t, "t_9 t10", codes(got[0]), "without numbers, codes give the order")
	require.Equal(t, "b1 b2 b10", codes(got[1]))
	require.Equal(t, "d1 d2", codes(got[2]))
	require.True(t, got[2].National)
	require.Equal(t, 1, got[2].Problems[0].Day)
	require.Equal(t, "THT Long An 2012 - Bảng B", got[3].Name)
	require.Equal(t, "THT Long An 2012 - Bảng C", got[4].Name)
	require.Len(t, unmatched, 1)
	require.Equal(t, "x", unmatched[0].Code)
}

func TestSuggestAdditions(t *testing.T) {
	in := problem(1, "b1", "TS10 Đắk Lắk 2023 - Bài 1")
	in.ExamIDs = []uint{7}
	placed := problem(2, "x", "Di cư") // unmatched by name, but already in an exam
	placed.ExamIDs = []uint{7}
	got, unmatched := Suggest([]Problem{in, placed, problem(3, "b6", "TS10 Đắk Lắk 2023 - Bài 6")},
		map[uint]string{7: "Đề Đắk Lắk"})
	require.Len(t, got, 1)
	require.Equal(t, uint(7), got[0].ExamID, "found through a problem of the exam")
	require.Equal(t, "b6", codes(got[0]))
	require.Empty(t, unmatched)

	got, _ = Suggest([]Problem{in, problem(3, "b6", "TS10 Đắk Lắk 2023 - Bài 6")},
		map[uint]string{7: "Khác", 9: "ts10 dak lak 2023"})
	require.Equal(t, uint(9), got[0].ExamID, "the exam's own name goes first")
}

// TestSuggestRealNames measures SC-002 on a list of code, group and name, one
// problem per line, in the file EXAM_NAMES.
func TestSuggestRealNames(t *testing.T) {
	path := os.Getenv("EXAM_NAMES")
	if path == "" {
		t.Skip("EXAM_NAMES is not set")
	}
	f, err := os.Open(path)
	require.NoError(t, err)
	defer f.Close()
	var problems []Problem
	inGroups := 0
	examGroups := map[string]bool{"HSG Tỉnh": true, "OLP 30/4": true, "THT Tỉnh": true, "Trại hè": true,
		"Trại hè Hùng Vương": true, "Trại hè Phương Nam": true, "Trại đông": true, "Tuyển sinh 10": true}
	for sc := bufio.NewScanner(f); sc.Scan(); {
		cols := strings.SplitN(sc.Text(), "\t", 3)
		problems = append(problems, Problem{ID: uint(len(problems) + 1), Code: cols[0], Group: cols[1], Name: cols[2]})
		if examGroups[cols[1]] {
			inGroups++
		}
	}
	suggestions, unmatched := Suggest(problems, nil)
	found, big := 0, 0
	for _, s := range suggestions {
		if len(s.Problems) >= 3 {
			big++
		}
		for _, p := range s.Problems {
			if examGroups[p.Group] {
				found++
			}
		}
		t.Logf("%s | %s | %d | %s | %s", s.Name, s.Category, s.Year, s.Place, codes(s))
	}
	t.Logf("%d of %d problems in %d suggestions, %d with 3 or more; %d unmatched", found, inGroups, len(suggestions), big, len(unmatched))
	require.GreaterOrEqual(t, float64(found), 0.85*float64(inGroups))
}
