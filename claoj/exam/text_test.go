package exam

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/text/unicode/norm"
)

func TestFold(t *testing.T) {
	for in, want := range map[string]string{
		"HSG9 – Hải Phòng  2026":         "hsg9 hai phong 2026",
		norm.NFD.String("Đắk Lắk ở Huế"): "dak lak o hue",
		"Olympic 30/4":                   "olympic 30 4",
		"TP. Hồ Chí Minh":                "tp ho chi minh",
		"ƯỚC SỐ":                         "uoc so",
		"  ":                             "",
	} {
		require.Equal(t, want, Fold(in))
	}
}

func TestMatches(t *testing.T) {
	text := Fold("HSG9 Hải Phòng 2026")
	for query, want := range map[string]bool{
		"Hải Phòng": true, "hai phong hsg9": true, "HSG9 2026": true, "hai ph": true, "": true,
		"hsg9 2025": false, "hong": false,
	} {
		require.Equal(t, want, Matches(text, Fold(query)), query)
	}
}
