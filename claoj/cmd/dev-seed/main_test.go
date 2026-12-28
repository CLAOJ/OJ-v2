package main

import "testing"

func TestCheckLocalRefusesOtherDatabases(t *testing.T) {
	for dsn, ok := range map[string]bool{
		"u:p@tcp(db:3306)/claoj_dev":            true,
		"u:p@tcp(127.0.0.1:3307)/claoj_dev":     true,
		"u:p@tcp(localhost:3307)/claoj_dev?a=b": true,
		"u:p@tcp(db:3306)/claoj":                false,
		"u:p@tcp(127.0.0.1:3306)/claoj":         false,
		"u:p@tcp(claoj_db:3306)/claoj_dev":      false,
		"u:p@tcp(10.0.0.5:3306)/claoj_dev":      false,
		"u:p@tcp(localhost.evil.io)/claoj_dev":  false,
		"u:p@unix(/run/mysqld.sock)/claoj_dev":  false,
		"":                                      false,
	} {
		if err := checkLocal(dsn); (err == nil) != ok {
			t.Errorf("checkLocal(%q) = %v, want ok=%v", dsn, err, ok)
		}
	}
}

// The stored outputs come from these functions, so the samples in the
// statements must agree with them.
func TestSamplesMatchSolutions(t *testing.T) {
	for _, p := range problems {
		if got := p.solve(p.sampleIn); got != p.sampleOut {
			t.Errorf("%s: solve(sample) = %q, want %q", p.code, got, p.sampleOut)
		}
	}
}
