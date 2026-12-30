package v2

import (
	"testing"

	"github.com/CLAOJ/claoj/namestyle"
)

// Styles end up inside CSS on every page, so anything that could break out of
// a selector or a content string must be rejected.
func TestValidNameStyles(t *testing.T) {
	if msg := namestyle.Validate(namestyle.Defaults); msg != "" {
		t.Fatalf("defaults rejected: %s", msg)
	}
	bad := []map[string]namestyle.Style{
		{"user": {}},
		{"Staff": {}},
		{"a\"]{}": {}},
		{"staff": {Color: "red;}"}},
		{"staff": {Color: "#12345"}},
		{"staff": {Prefix: "123456789"}},
	}
	for _, s := range bad {
		// Otherwise a missing built-in style alone would refuse it.
		for key, style := range namestyle.Defaults {
			if _, ok := s[key]; !ok {
				s[key] = style
			}
		}
		if namestyle.Validate(s) == "" {
			t.Errorf("accepted %v", s)
		}
	}
}
