package polygon

// program.go makes one file of a checker or an interactor and the header files of the
// package it needs. The judge compiles every file it is given by itself, and a header
// often does not compile without what the program includes before it.

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// maxProgram limits a checker or interactor, alone and with its headers; a variable so
// a test can shrink it.
var maxProgram = 8 << 20

// maxHeaders is how often headers may be put into one program.
const maxHeaders = 1000

// maxIncludes is how many include lines of a program and its headers are looked at.
const maxIncludes = 10_000

// testlib.h is the judge's own: every package carries one, of any age.
const testlibHeader = "testlib.h"

// Program is the checker or interactor file with the headers of the package in place of
// the lines that include them, and #line before each part, so an error still names the
// right file and line. A file that needs none is returned as it is.
func (p *Package) Program(dir, file string) (string, []Message, error) {
	x := &expander{p: p, dir: dir, program: file, noted: map[string]bool{}, resources: map[string]string{}}
	for _, resource := range p.resources {
		name := path.Base(strings.ReplaceAll(resource, `\`, "/"))
		if x.resources[name] != "" {
			continue
		}
		if file, there, err := p.at(dir, resource); err == nil && there {
			x.resources[name] = file
		}
	}
	source, err := x.read(file)
	if err != nil {
		return "", nil, err
	}
	if err := x.add(file, source, false); err != nil {
		return "", nil, err
	}
	return x.out.String(), x.notes, nil
}

type expander struct {
	p       *Package
	dir     string
	program string
	out     strings.Builder
	within  []string // the files being expanded, the innermost last
	headers int      // put in so far
	lines   int      // include lines looked at
	size    int      // bytes read: a header may be read often and leave nothing in out
	notes   []Message
	noted   map[string]bool

	resources map[string]string // the file of each resource, by its name without folders
}

func (x *expander) read(file string) (string, error) {
	full := filepath.Join(x.dir, filepath.FromSlash(file))
	info, err := os.Stat(full)
	if err != nil {
		return "", err
	}
	if info.Size() > int64(maxProgram) {
		return "", x.tooBig(file)
	}
	if x.size += int(info.Size()); x.size > maxProgram {
		return "", x.tooBig(x.program)
	}
	source, err := os.ReadFile(full)
	return string(source), err
}

func (x *expander) tooBig(file string) error {
	return BadFile("program", file, fmt.Sprintf("the file and its headers are larger than %d bytes", maxProgram))
}

func (x *expander) write(text string) error {
	if x.out.Len()+len(text) > maxProgram {
		return x.tooBig(x.program)
	}
	x.out.WriteString(text)
	return nil
}

// add writes the source of a file. conditional says that the line that includes it may
// be left out by a compiler.
func (x *expander) add(file, source string, conditional bool) error {
	x.within = append(x.within, file)
	defer func() { x.within = x.within[:len(x.within)-1] }()

	done := 0
	for _, d := range directives(source) {
		if d.kind != "include" {
			continue
		}
		if x.lines++; x.lines > maxIncludes {
			return BadFile("program", x.program, fmt.Sprintf("it and its headers have more than %d include lines", maxIncludes))
		}
		if d.angled && standardHeader(d.name) {
			continue
		}
		header, known := x.find(file, d.name)
		if d.angled && !known {
			continue // most likely a library of the compiler
		}
		if !known {
			if err := x.missing(d.name, conditional || d.conditional); err != nil {
				return err
			}
			continue
		}
		if header == "" {
			continue // the judge's own
		}
		if err := x.write(source[done:d.start]); err != nil {
			return err
		}
		done = d.end
		// A file within itself adds nothing: its own guard leaves it out.
		if !slices.Contains(x.within, header) {
			if err := x.addHeader(header, conditional || d.conditional); err != nil {
				return err
			}
		}
		if err := x.write(fmt.Sprintf("\n#line %d %s\n", d.line, lineName(file))); err != nil {
			return err
		}
	}
	return x.write(source[done:])
}

func (x *expander) addHeader(header string, conditional bool) error {
	if x.headers++; x.headers > maxHeaders {
		return BadFile("program", x.program, fmt.Sprintf("it includes headers more than %d times", maxHeaders))
	}
	source, err := x.read(header)
	if err != nil {
		return err
	}
	source = strings.TrimPrefix(source, "\ufeff")
	// #pragma once knows files only, and there is one file now.
	before, after := "", "\n"
	var kept strings.Builder
	done := 0
	for _, d := range directives(source) {
		if d.kind == "once" {
			kept.WriteString(source[done:d.start])
			done = d.end
		}
	}
	if done > 0 {
		kept.WriteString(source[done:])
		source = kept.String()
		guard := "CLAOJ_ONCE_" + notNameRe.ReplaceAllString(header, "_")
		before, after = fmt.Sprintf("#ifndef %s\n#define %s\n", guard, guard), "\n#endif\n"
	}
	if err := x.write(fmt.Sprintf("%s#line 1 %s\n", before, lineName(header))); err != nil {
		return err
	}
	if err := x.add(header, source, conditional); err != nil {
		return err
	}
	return x.write(after)
}

var notNameRe = regexp.MustCompile(`[^A-Za-z0-9]`)

// lineName is a file's name as #line takes it.
func lineName(file string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", "", "\r", "").Replace(path.Base(file)) + `"`
}

// find is the file of the package that an include means: the one beside the file that
// includes it, or else a resource, which Polygon puts beside every program. It is ""
// for a header the judge has itself. known is false when there is neither.
func (x *expander) find(from, name string) (file string, known bool) {
	name = strings.ReplaceAll(name, `\`, "/")
	if path.Base(name) == testlibHeader {
		return "", true
	}
	// problem.xml gives its names without Root.
	folder := path.Dir(from)
	if x.p.Root != "" {
		folder = strings.TrimPrefix(strings.TrimPrefix(folder, x.p.Root), "/")
	}
	if file, there, err := x.p.at(x.dir, path.Join(folder, name)); err == nil && there {
		return file, true
	}
	if file := x.resources[name]; file != "" {
		return file, true
	}
	return "", standardHeader(name)
}

func (x *expander) missing(name string, conditional bool) error {
	program := x.program
	if x.p.Root != "" {
		program = strings.TrimPrefix(program, x.p.Root+"/")
	}
	args := map[string]string{"program": short(program), "file": short(name)}
	if !conditional {
		return refusal(codeMissingHeader,
			fmt.Sprintf("%s needs %s, which is not in the package: add it to the resource files on Polygon and build the package again.",
				shownName(program), shownName(name)), args)
	}
	if !x.noted[name] {
		x.noted[name] = true
		x.notes = append(x.notes, message(codeHeaderMaybeMissing,
			fmt.Sprintf("%s includes %s under a condition, and the package does not hold it: try a solution before the problem is used.",
				shownName(program), shownName(name)), args))
	}
	return nil
}

var cHeaders = strings.Fields(`assert complex ctype errno fcntl fenv float inttypes iso646 limits locale malloc math
	memory poll pthread sched semaphore setjmp signal stdalign stdarg stdatomic stdbool stddef stdint stdio stdlib
	stdnoreturn string strings tgmath threads time uchar unistd wchar wctype`)

// standardHeader says whether the judge's compiler brings the header itself.
func standardHeader(name string) bool {
	for _, folder := range []string{"bits/", "sys/", "ext/", "experimental/", "tr1/", "tr2/"} {
		if strings.HasPrefix(name, folder) {
			return true
		}
	}
	base, isC := strings.CutSuffix(name, ".h")
	return !strings.ContainsAny(name, "./") || isC && slices.Contains(cHeaders, base)
}

// --- the source ---

// directive is one line for the preprocessor that matters here.
type directive struct {
	kind        string // include, once, if, ifndef, define, else, endif
	name        string
	start, end  int // where its text is, without the end of the line
	line        int // from 1
	conditional bool
	angled      bool // include <name>
}

var directiveRe = regexp.MustCompile(`^[ \t]*#[ \t]*(?:` +
	`(include)[ \t]*("[^"\r\n]+"|<[^>\r\n]+>)` +
	`|pragma[ \t]+(once)\b` +
	`|(if)[ \t]*![ \t]*defined[ \t]*\(?[ \t]*(\w+)[ \t]*\)?[ \t]*(?:\r?\n|$)` +
	`|(ifndef|define)[ \t]+(\w+)` +
	`|(ifdef|if|elif|else|endif)\b)`)

// directives lists them in order. What stands in a comment or a text is left out.
// The source comes from strangers and may be megabytes: nothing here may look at the
// same part again and again.
func directives(s string) []directive {
	var found []directive
	line := 1
	fresh := true // only blanks so far on this line
	for i := 0; i < len(s); {
		if fresh {
			if m := directiveRe.FindStringSubmatchIndex(s[i:]); m != nil {
				d := directive{start: i, line: line}
				group := func(n int) string {
					if m[2*n] < 0 {
						return ""
					}
					return s[i+m[2*n] : i+m[2*n+1]]
				}
				switch {
				case group(1) != "":
					d.kind, d.name, d.angled = "include", group(2)[1:len(group(2))-1], group(2)[0] == '<'
				case group(3) != "":
					d.kind = "once"
				case group(4) != "":
					d.kind, d.name = "ifndef", group(5)
				case group(6) != "":
					d.kind, d.name = group(6), group(7)
				default:
					d.kind = group(8)
				}
				d.end = i + len(strings.TrimRight(s[i:i+m[1]], "\r\n"))
				found = append(found, d)
				i, fresh = d.end, false
				continue
			}
		}
		end := i + 1
		switch {
		case s[i] == ' ', s[i] == '\t':
			// All of them at once: directiveRe reads over them too.
			for end < len(s) && (s[end] == ' ' || s[end] == '\t') {
				end++
			}
		case s[i] == '\n':
			fresh = true
			line++
			i++
			continue
		case s[i] == '\\':
			// The next character belongs to this one; a line may go on below.
			if strings.HasPrefix(s[i+1:], "\r\n") {
				end = i + 3
			} else {
				end = min(i+2, len(s))
			}
		case strings.HasPrefix(s[i:], "//"):
			end = endOfLine(s, i)
		case strings.HasPrefix(s[i:], "/*"):
			end = after(s, i+2, "*/")
			line += strings.Count(s[i:end], "\n")
			i = end
			continue // a directive may follow a comment
		case s[i] == '"' && i > 0 && s[i-1] == 'R' && (i < 2 || !isWord(s[i-2]) || strings.ContainsRune("uUL8", rune(s[i-2]))):
			end = i + 1
			if open := strings.IndexByte(s[i:min(len(s), i+18)], '('); open > 0 {
				end = after(s, i+open, ")"+s[i+1:i+open]+`"`)
			}
		case s[i] == '"', s[i] == '\'' && (i == 0 || !isWord(s[i-1])): // not the ' of 1'000
			end = endOfText(s, i)
		}
		if s[i] != ' ' && s[i] != '\t' && s[i] != '\r' {
			fresh = false
		}
		line += strings.Count(s[i:end], "\n")
		i = end
	}

	// The guard around a whole header is no condition.
	var open []bool
	conditions := 0 // how many of open are true
	push := func(condition bool) {
		open = append(open, condition)
		if condition {
			conditions++
		}
	}
	pop := func() {
		if open[len(open)-1] {
			conditions--
		}
		open = open[:len(open)-1]
	}
	for i := range found {
		switch d := &found[i]; d.kind {
		case "if", "ifdef":
			push(true)
		case "ifndef":
			guard := i+1 < len(found) && found[i+1].kind == "define" && found[i+1].name == d.name
			push(!guard)
		case "elif", "else":
			if len(open) > 0 {
				pop()
				push(true)
			}
		case "endif":
			if len(open) > 0 {
				pop()
			}
		default:
			d.conditional = conditions > 0
		}
	}
	return found
}

func isWord(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// after is the position behind the next end mark, or the end of the source.
func after(s string, from int, mark string) int {
	if from >= len(s) {
		return len(s)
	}
	if n := strings.Index(s[from:], mark); n >= 0 {
		return from + n + len(mark)
	}
	return len(s)
}

// endOfLine is the next end of a line that does not go on below.
func endOfLine(s string, i int) int {
	for ; i < len(s) && s[i] != '\n'; i++ {
		if s[i] != '\\' {
			continue
		}
		if strings.HasPrefix(s[i+1:], "\r\n") {
			i += 2
		} else if strings.HasPrefix(s[i+1:], "\n") {
			i++
		}
	}
	return min(i, len(s))
}

// endOfText is the position behind a text or character, or the end of its line.
func endOfText(s string, i int) int {
	quote := s[i]
	for i++; i < len(s) && s[i] != '\n'; i++ {
		if s[i] == '\\' {
			i++
		} else if s[i] == quote {
			return i + 1
		}
	}
	return min(i, len(s))
}

var pointsCallRe = regexp.MustCompile(`\b(?:quitp|_points)\b`)

// givesPoints says whether a testlib checker may give points itself.
func givesPoints(source string) bool { return pointsCallRe.MatchString(source) }
