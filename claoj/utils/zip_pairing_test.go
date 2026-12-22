package utils

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// zipNamed builds a zip whose files each contain their own path.
func zipNamed(t *testing.T, names ...string) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, n := range names {
		w, err := zw.Create(n)
		require.NoError(t, err)
		_, err = w.Write([]byte(n))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	return b.Bytes()
}

func TestExtractZIP_PairsEachInputWithItsOwnAnswer(t *testing.T) {
	for name, tc := range map[string]struct {
		files []string
		want  []string // "input|output" in test order
	}{
		"plain, numeric order": {
			[]string{"10.in", "2.in", "1.in", "1.out", "10.out", "2.out"},
			[]string{"1.in|1.out", "2.in|2.out", "10.in|10.out"}},
		"Themis folders, no number in the file names": {
			[]string{"TEST10/ABC.INP", "TEST02/ABC.INP", "TEST01/ABC.INP", "TEST02/ABC.OUT", "TEST01/ABC.OUT", "TEST10/ABC.OUT"},
			[]string{"TEST01/ABC.INP|TEST01/ABC.OUT", "TEST02/ABC.INP|TEST02/ABC.OUT", "TEST10/ABC.INP|TEST10/ABC.OUT"}},
		"same numbers in two folders": {
			[]string{"b/1.in", "a/1.in", "a/1.ans", "b/1.ans"},
			[]string{"a/1.in|a/1.ans", "b/1.in|b/1.ans"}},
		"same first number": {
			[]string{"1-2.in", "1-1.in", "1-10.in", "1-10.out", "1-1.out", "1-2.out"},
			[]string{"1-1.in|1-1.out", "1-2.in|1-2.out", "1-10.in|1-10.out"}},
		"input and output folders": {
			[]string{"input/2.in", "input/1.in", "output/1.out", "output/2.out"},
			[]string{"input/1.in|output/1.out", "input/2.in|output/2.out"}},
		"input and output prefixes": {
			[]string{"input02.in", "input01.in", "output1.out", "output2.out"},
			[]string{"input01.in|output1.out", "input02.in|output2.out"}},
		"prefixes inside subtask folders": {
			[]string{"s1/input1.in", "s2/input1.in", "s2/output1.out", "s1/output1.out"},
			[]string{"s1/input1.in|s1/output1.out", "s2/input1.in|s2/output1.out"}},
		"input and output suffixes, with samples": {
			[]string{"ts1_input.in", "ts1_output.out", "sample_ts1_input.in", "sample_ts1_output.out"},
			[]string{"sample_ts1_input.in|sample_ts1_output.out", "ts1_input.in|ts1_output.out"}},
		"doubled extensions": {
			[]string{"b_test01.in", "b_test01.out", "test01.inp.in", "test01.out.out"},
			[]string{"b_test01.in|b_test01.out", "test01.inp.in|test01.out.out"}},
		"Windows separators": {
			[]string{`t2\a.in`, `t1\a.in`, `t1\a.out`, `t2\a.out`},
			[]string{`t1\a.in|t1\a.out`, `t2\a.in|t2\a.out`}},
		"macOS metadata is ignored": {
			[]string{"1.in", "1.out", "__MACOSX/._1.in", "__MACOSX/._1.out"},
			[]string{"1.in|1.out"}},
	} {
		t.Run(name, func(t *testing.T) {
			a, err := ExtractZIP(zipNamed(t, tc.files...))
			require.NoError(t, err)
			var got []string
			for i, c := range a.TestCases {
				require.Equal(t, i, c.Order)
				got = append(got, string(c.InputData)+"|"+string(c.OutputData))
			}
			require.Equal(t, tc.want, got)
		})
	}
}

func TestExtractZIP_RefusesUnusableArchives(t *testing.T) {
	for name, tc := range map[string]struct {
		files []string
		want  string
	}{
		"Polygon package": {
			[]string{"problem.xml", "tests/01", "tests/01.a", "files/check.cpp"}, "Polygon"},
		"Polygon package with usable samples": {
			[]string{"problem.xml", "tests/01", "tests/01.a", "statements/example.01.in", "statements/example.01.out"}, "Polygon"},
		"no tests":       {[]string{"checker.cpp", "readme.txt"}, "no test files"},
		"empty":          {nil, "no test files"},
		"missing answer": {[]string{"1.in", "1.out", "2.in"}, "2.in"},
		"missing input":  {[]string{"1.in", "1.out", "2.out"}, "2.out"},
		"equal counts, different tests": {
			[]string{"1.in", "2.in", "1.out", "3.out"}, "2.in, 3.out"},
		"two answers for one input": {[]string{"1.in", "1.out", "1.ans"}, "1.ans"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ExtractZIP(zipNamed(t, tc.files...))
			require.ErrorContains(t, err, tc.want)
		})
	}
}

// A file that cannot be read must stop the upload, not vanish from the test set.
func TestExtractZIP_RefusesADamagedFile(t *testing.T) {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, n := range []string{"1.in", "1.out"} {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: n, Method: zip.Store})
		require.NoError(t, err)
		_, err = w.Write([]byte("payload-" + n))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	bad := strings.Replace(b.String(), "payload-1.in", "PAYLOAD-1.in", 1)
	_, err := ExtractZIP([]byte(bad))
	require.ErrorContains(t, err, "1.in")
}
