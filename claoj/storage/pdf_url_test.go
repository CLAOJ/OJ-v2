package storage

import "testing"

func TestValidPDFURL(t *testing.T) {
	ok := []string{"statement.pdf", "statement-0a1b.pdf", "/pdf/0a1b.pdf"}
	bad := []string{"", "..", "../victim.txt", "../P2/testcase/1.in", "a/b.pdf", `a\b.pdf`,
		"/", "/pdf/", "/pdf/../x.pdf", "/problems/OTHER/statement.pdf", "/pdf/a/b.pdf"}
	for _, s := range ok {
		if !ValidPDFURL(s) {
			t.Errorf("ValidPDFURL(%q) = false, want true", s)
		}
	}
	for _, s := range bad {
		if ValidPDFURL(s) {
			t.Errorf("ValidPDFURL(%q) = true, want false", s)
		}
	}
}
