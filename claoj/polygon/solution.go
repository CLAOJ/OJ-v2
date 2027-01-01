package polygon

import (
	"regexp"
	"strconv"
	"strings"
)

// Solution is the main solution of a package: its author's own, accepted one.
type Solution struct {
	Path string // like the other paths of a Package
	Type string // Polygon's name of the compiler, such as cpp.g++17
}

const codeSolutionLeftOut = "solution_left_out"

// Why the main solution of a package is not taken over.
const (
	NoSolution       = "none"     // the package names none, or does not hold it
	SolutionLanguage = "language" // in a language that the problem does not allow
	SolutionSource   = "source"   // empty, too long or not text
)

// SolutionLeftOut says that the setter has to give the sample code by hand.
func SolutionLeftOut(why string, s *Solution) Message {
	kind := ""
	if s != nil {
		kind = s.Type
	}
	text := map[string]string{
		NoSolution:       "The package has no main solution, so the problem has no sample code yet.",
		SolutionLanguage: "The main solution (" + shownName(kind) + ") is in no language that the problem allows: add a sample code by hand.",
		SolutionSource:   "The main solution is empty, too long or not text: add a sample code by hand.",
	}[why]
	return message(codeSolutionLeftOut, text, map[string]string{"why": why, "type": short(kind)})
}

// The judge's languages that can stand for a compiler of Polygon, the best family first.
var families = []struct {
	compiler *regexp.Regexp // the group is a version
	keys     []*regexp.Regexp
}{
	{regexp.MustCompile(`^cpp\.(?:.*\+\+(\d+))?`), []*regexp.Regexp{regexp.MustCompile(`^CPP(\d+)$`)}},
	{regexp.MustCompile(`^c\.(?:.*c(\d+))?`), []*regexp.Regexp{regexp.MustCompile(`^C(\d*)$`)}},
	{regexp.MustCompile(`^java(\d*)`), []*regexp.Regexp{regexp.MustCompile(`^JAVA(\d*)$`)}},
	{regexp.MustCompile(`^pas\.()`), []*regexp.Regexp{regexp.MustCompile(`^PAS()$`)}},
	{regexp.MustCompile(`^python\.pypy3()`), []*regexp.Regexp{regexp.MustCompile(`^PYPY3()$`), regexp.MustCompile(`^PY3()$`)}},
	{regexp.MustCompile(`^python\.3()`), []*regexp.Regexp{regexp.MustCompile(`^PY3()$`), regexp.MustCompile(`^PYPY3()$`)}},
	{regexp.MustCompile(`^python\.pypy2?()`), []*regexp.Regexp{regexp.MustCompile(`^PYPY2?()$`), regexp.MustCompile(`^PY2()$`)}},
	{regexp.MustCompile(`^python\.2()`), []*regexp.Regexp{regexp.MustCompile(`^PY2()$`), regexp.MustCompile(`^PYPY2?()$`)}},
}

// Language picks the key that the solution can be judged as: the same version of its
// language, or else the newest. "" when there is none.
func (s Solution) Language(keys []string) string {
	kind := strings.ToLower(strings.TrimSpace(s.Type))
	for _, f := range families {
		compiler := f.compiler.FindStringSubmatch(kind)
		if compiler == nil {
			continue
		}
		for _, family := range f.keys {
			best, newest := "", -2
			for _, key := range keys {
				m := family.FindStringSubmatch(key)
				if m == nil {
					continue
				}
				if m[1] == compiler[1] {
					return key
				}
				year, err := strconv.Atoi(m[1])
				if err != nil || year > 90 {
					year = -1 // C++98, or a key without a version
				}
				if year > newest {
					best, newest = key, year
				}
			}
			if best != "" {
				return best
			}
		}
		return ""
	}
	return ""
}
