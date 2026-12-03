package jobs

import (
	"crypto/md5"
	"encoding/hex"
	"regexp"
	"strings"
	"time"
)

// Thresholds and shingle parameters tuned on prod data (Python prototype).
const (
	shapeK                   = 4
	shapeMinShingles         = 40
	simMinContest    float64 = 0.6
	simMinBurst      float64 = 0.7
	simMinLarge      float64 = 0.5 // contestant-vs-contestant: shared part must also be >= 50% of the larger program
	simMargin        float64 = 0.15
	skeletonWindow           = 180 * time.Second
)

// Fingerprint holds coding-style counts for one source file.
type Fingerprint struct {
	Lines, Tab, Sp2, Sp4, Camel, Snake int
	Template                           string
}

var (
	camelIdentRe    = regexp.MustCompile(`^[a-z]+[A-Z]\w*$`)
	snakeIdentRe    = regexp.MustCompile(`^[a-z]+_[a-z_0-9]+$`)
	templateLineRe  = regexp.MustCompile(`^\s*(#define|using |typedef |#pragma)`)
	identRe         = regexp.MustCompile(`\b[A-Za-z_]\w*`)
	stringOrComment = regexp.MustCompile(`"(?:\\.|[^"\\\n])*"|//[^\n]*|(?s:/\*.*?\*/)`)
)

// FingerprintOf counts indentation and naming styles and hashes the template lines
// (#define, using, typedef, #pragma) so that programs sharing a template can be grouped.
func FingerprintOf(src string) Fingerprint {
	var f Fingerprint
	var tmpl []string
	for _, line := range strings.Split(src, "\n") {
		line = strings.TrimRight(line, "\r") // CRLF and LF sources must hash the same
		if strings.TrimSpace(line) == "" {
			continue
		}
		f.Lines++
		if templateLineRe.MatchString(line) {
			tmpl = append(tmpl, line)
		}
		// Unindented lines carry no style information, so they are not counted.
		indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
		switch {
		case indent == "":
		case strings.Contains(indent, "\t"):
			f.Tab++
		case len(indent)%4 == 0:
			f.Sp4++
		default:
			f.Sp2++
		}
	}
	if len(tmpl) > 0 {
		sum := md5.Sum([]byte(strings.Join(tmpl, "\n")))
		f.Template = hex.EncodeToString(sum[:])[:6]
	}

	// Naming scan skips #include lines, library names, *_t types and qualified names
	// (ns::x, obj.x, p->x): those are not the contestant's own naming style.
	var code []string
	for _, line := range strings.Split(src, "\n") {
		if !strings.HasPrefix(strings.TrimLeft(line, " \t"), "#include") {
			code = append(code, line)
		}
	}
	text := stripStringsAndComments(strings.Join(code, "\n"))
	seen := map[string]bool{}
	for _, loc := range identRe.FindAllStringIndex(text, -1) {
		id := text[loc[0]:loc[1]]
		if seen[id] || shapeKeywords[id] || namingLibraryNames[id] || strings.HasSuffix(id, "_t") {
			continue
		}
		before := text[:loc[0]]
		if strings.HasSuffix(before, "::") || strings.HasSuffix(before, ".") || strings.HasSuffix(before, "->") {
			continue
		}
		seen[id] = true
		if camelIdentRe.MatchString(id) {
			f.Camel++
		}
		if snakeIdentRe.MatchString(id) {
			f.Snake++
		}
	}
	return f
}

// namingLibraryNames are common library functions outside shapeKeywords that would
// otherwise match the snake_case rule.
var namingLibraryNames = keywordSet(`make_pair emplace_back pop_back push_front pop_front to_string ios_base numeric_limits max_element min_element next_permutation prev_permutation is_sorted`)

// Flags returns the style warnings for this fingerprint.
func (f Fingerprint) Flags() []string {
	var out []string
	if f.Tab >= 2 && f.Sp2+f.Sp4 >= 2 {
		out = append(out, "MIXED_INDENT")
	}
	if f.Camel >= 1 && f.Snake >= 1 {
		out = append(out, "MIXED_NAMING")
	}
	return out
}

func stripStringsAndComments(src string) string {
	return stringOrComment.ReplaceAllStringFunc(src, func(m string) string {
		if m[0] == '"' {
			return `""`
		}
		return " "
	})
}

// Shape is the set of token shingles of a program, with identifiers and numbers abstracted away.
type Shape map[string]struct{}

var (
	defineLineRe  = regexp.MustCompile(`(?m)^[ \t]*#define.*$`)
	shapeTokenRe  = regexp.MustCompile(`"(?:\\.|[^"\\\n])*"|//[^\n]*|(?s:/\*.*?\*/)|[A-Za-z_]\w*|\d+|\S`)
	shapeKeywords = keywordSet(`int long double float char bool void string vector map set pair if else for while do return break continue auto const struct class using namespace std include define cin cout endl main sort min max swap push_back size begin end true false unsigned signed static typedef template typename new delete nullptr printf scanf getline memset sizeof queue stack deque priority_queue unordered_map unordered_set lower_bound upper_bound abs sqrt pow ios sync_with_stdio tie`)
)

func keywordSet(words string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(words) {
		m[w] = true
	}
	return m
}

// ShapeOf returns the shingles of src with identifiers mapped to I, numbers to N and
// strings to S, so renaming variables does not change the shape.
func ShapeOf(src string) Shape {
	src = defineLineRe.ReplaceAllString(src, "")
	var toks []string
	for _, m := range shapeTokenRe.FindAllString(src, -1) {
		c := m[0]
		switch {
		case strings.HasPrefix(m, "//"), strings.HasPrefix(m, "/*"):
			continue
		case c == '"' && len(m) > 1:
			toks = append(toks, "S")
		case c >= '0' && c <= '9':
			toks = append(toks, "N")
		case c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z'):
			if shapeKeywords[m] {
				toks = append(toks, m)
			} else {
				toks = append(toks, "I")
			}
		case m == "{" || m == "}" || m == "(" || m == ")" || m == ";":
			continue
		default:
			toks = append(toks, m)
		}
	}
	shape := Shape{}
	for i := 0; i+shapeK <= len(toks); i++ {
		shape[strings.Join(toks[i:i+shapeK], "\x00")] = struct{}{}
	}
	return shape
}

// Containment is |A∩B| / min(|A|,|B|), or 0 when either shape is too small to judge.
func Containment(a, b Shape) float64 {
	small, _ := Overlap(a, b)
	return small
}

// Overlap returns the shared shingles over the smaller shape and over the larger shape.
// Both are 0 when either shape has fewer than shapeMinShingles shingles.
func Overlap(a, b Shape) (small, large float64) {
	if len(a) < shapeMinShingles || len(b) < shapeMinShingles {
		return 0, 0
	}
	inter := 0
	for k := range a {
		if _, ok := b[k]; ok {
			inter++
		}
	}
	lo, hi := len(a), len(b)
	if lo > hi {
		lo, hi = hi, lo
	}
	return float64(inter) / float64(lo), float64(inter) / float64(hi)
}

var (
	defineNameRe  = regexp.MustCompile(`#define\s+([A-Za-z_]\w*)`)
	usingAliasRe  = regexp.MustCompile(`\busing\s+([A-Za-z_]\w*)\s*=`)
	typedefNameRe = regexp.MustCompile(`\btypedef\b[^;\n]*?\b([A-Za-z_]\w*)\s*;`)
	templateFnRe  = regexp.MustCompile(`\btemplate\s*<[^>]*>\s*[^(;]*?\b([A-Za-z_]\w*)\s*\(`)
)

// TemplateNames returns the names a program defines through #define, using NAME =,
// typedef ... NAME; and template<...> ... NAME(.
func TemplateNames(src string) map[string]bool {
	names := map[string]bool{}
	for _, re := range []*regexp.Regexp{defineNameRe, usingAliasRe, typedefNameRe, templateFnRe} {
		for _, m := range re.FindAllStringSubmatch(src, -1) {
			names[m[1]] = true
		}
	}
	return names
}
