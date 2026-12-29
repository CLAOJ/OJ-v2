// Package exam holds the logic of the exam library that needs no request:
// text matching, provinces and suggestions from problem names.
package exam

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// compose returns s with every accented letter as a single rune, so that
// foldRunes keeps the positions.
func compose(s string) []rune {
	out := []rune{}
	for _, r := range norm.NFC.String(s) {
		if !unicode.Is(unicode.Mn, r) {
			out = append(out, r)
		}
	}
	return out
}

// foldRunes lower-cases composed text and drops its accents, rune for rune.
func foldRunes(in []rune) []rune {
	out := make([]rune, len(in))
	for i, r := range in {
		r = unicode.ToLower(r)
		if r == 'đ' { // has no decomposition
			r = 'd'
		} else if r > unicode.MaxASCII {
			r = []rune(norm.NFD.String(string(r)))[0]
		}
		out[i] = r
	}
	return out
}

// Fold turns text into lower-case words without accents, one space apart:
// "HSG9 – Hải Phòng" becomes "hsg9 hai phong".
func Fold(s string) string {
	return strings.Join(strings.FieldsFunc(string(foldRunes(compose(s))), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
}

// Matches reports whether every word of the folded query starts a word of the
// folded text.
func Matches(text, query string) bool {
	for _, word := range strings.Fields(query) {
		if !strings.Contains(" "+text, " "+word) {
			return false
		}
	}
	return true
}
