package exam

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPlaces(t *testing.T) {
	now, former := 0, 0
	codes, words := map[string]bool{}, map[string]string{}
	for _, p := range Places {
		require.Regexp(t, regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`), p.Code)
		require.LessOrEqual(t, len(p.Code), 40)
		require.False(t, codes[p.Code], p.Code)
		codes[p.Code] = true
		for _, w := range p.words {
			require.Empty(t, words[w], "%q means two places", w)
			words[w] = p.Code
		}
		if p.MergedInto == "" {
			now++
			continue
		}
		former++
		into, ok := PlaceByCode(p.MergedInto)
		require.True(t, ok)
		require.Empty(t, into.MergedInto, p.Name)
	}
	require.Equal(t, 34, now)
	require.Equal(t, 29, former)
	for code := range otherNames {
		require.True(t, codes[code], code)
	}
}

func TestFindPlace(t *testing.T) {
	for in, want := range map[string]string{
		"TS10 Đắk Lắk 2023":                  "dak-lak",
		"TS10 TP.HCM 2024":                   "tp-ho-chi-minh",
		"TS10 Phổ Thông Năng Khiếu HCM 2023": "tp-ho-chi-minh",
		"HSG9 Bà Rịa - Vũng Tàu 2020":        "ba-ria-vung-tau",
		"HSG9 Thừa Thiên Huế 2020":           "hue",
		"Trại hè Phương Nam 2019":            "",
		"Trại hè Đà Lạt 2020":                "",
	} {
		p, _ := findPlace(Fold(in))
		require.Equal(t, want, p.Code, in)
	}
}
