package utils

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

func makeZip(t *testing.T, entries map[string]int) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for name, size := range entries {
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte(strings.Repeat("A", size)))
	}
	w.Close()
	return buf.Bytes()
}

// A small archive must not expand without bound in the shared API process
// (audit finding ExtractZIP-unbounded-decompression).
func TestExtractZIP_EnforcesLimits(t *testing.T) {
	oldTotal, oldEntries := maxZipUncompressed, maxZipEntries
	maxZipUncompressed, maxZipEntries = 1<<20, 3
	t.Cleanup(func() { maxZipUncompressed, maxZipEntries = oldTotal, oldEntries })

	if _, err := ExtractZIP(makeZip(t, map[string]int{"1.in": 1000, "1.out": 1000})); err != nil {
		t.Fatalf("within limits: %v", err)
	}
	if _, err := ExtractZIP(makeZip(t, map[string]int{"1.in": 600 << 10, "1.out": 600 << 10})); err == nil {
		t.Fatal("archive over the uncompressed budget was accepted")
	}
	if _, err := ExtractZIP(makeZip(t, map[string]int{"1.in": 1, "2.in": 1, "3.in": 1, "4.in": 1})); err == nil {
		t.Fatal("archive over the entry limit was accepted")
	}
}

// Themis-style archives (TEST01/TEST01.INP + .OUT) must pair like .in/.out.
func TestExtractZIP_ThemisInp(t *testing.T) {
	a, err := ExtractZIP(makeZip(t, map[string]int{
		"TEST01/TEST01.INP": 1, "TEST01/TEST01.OUT": 2,
		"TEST02/TEST02.INP": 3, "TEST02/TEST02.OUT": 4,
	}))
	if err != nil {
		t.Fatal(err)
	}
	if len(a.TestCases) != 2 || a.TestCases[1].InputName != "TEST02.INP" || a.TestCases[1].OutputName != "TEST02.OUT" {
		t.Fatalf("got %+v", a.TestCases)
	}
}
