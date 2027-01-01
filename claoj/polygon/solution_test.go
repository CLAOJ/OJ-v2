package polygon

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSolutionLanguage(t *testing.T) {
	all := []string{"C", "C11", "CPP03", "CPP17", "CPP20", "CPP98", "JAVA8", "JAVA17", "PAS", "PY2", "PY3", "PYPY3", "RKT"}
	for _, tc := range []struct {
		compiler string
		keys     []string
		want     string
	}{
		{"cpp.g++17", all, "CPP17"},
		{"cpp.gcc13-64-winlibs-g++20", all, "CPP20"},
		{"cpp.gcc14-64-msys2-g++23", all, "CPP20"}, // no such version: the newest
		{"cpp.ms2017", all, "CPP20"},
		{"cpp.g++17", []string{"PY3", "CPP98", "CPP03"}, "CPP03"},
		{"cpp.g++17", []string{"CPP98"}, "CPP98"},
		{"cpp.g++17", []string{"C", "PY3"}, ""},
		{"c.gcc", all, "C"},
		{"c.gcc", []string{"C11", "CPP17"}, "C11"},
		{"java21", all, "JAVA17"},
		{"java8", all, "JAVA8"},
		{"pas.fpc", all, "PAS"},
		{"python.3", all, "PY3"},
		{"python.3", []string{"PYPY3"}, "PYPY3"},
		{"python.pypy3-64", all, "PYPY3"},
		{"python.pypy3.10-64", []string{"PY3"}, "PY3"},
		{"python.2", all, "PY2"},
		{"python.pypy2", []string{"PY3"}, ""},
		{"csharp.mono", all, ""},
		{"", all, ""},
	} {
		assert.Equal(t, tc.want, Solution{Type: tc.compiler}.Language(tc.keys), "%s in %v", tc.compiler, tc.keys)
	}
}
