package polygon

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// Deeper groups and lists lose their style, not their text: this bounds the
	// work and the stack a crafted source can cost.
	maxTexDepth = 20
	// The example files one statement can take in.
	maxExampleFiles = 200
	maxExampleBytes = 1 << 20
	// The longest formula between two tildes.
	maxTildeMath = 200
	// The longest \verb text, which stays on one line.
	maxVerb = 1000
)

// Markdown turns a Polygon LaTeX statement into the Markdown the site shows. It
// covers what Polygon statements use; a command it does not know stays in the text
// for the setter to see. read gives a file that lies next to the statement, and
// picture the address a picture has on the site, or "" to keep its name in the text.
func Markdown(source string, read func(name string) (string, bool), picture func(name string) string) string {
	r := &texReader{s: unixLines(source), read: read, picture: picture, missing: map[string]int{}}
	out, _ := r.block("", texText)
	return strings.Trim(out, " \n")
}

func unixLines(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// texReader reads the source once from left to right.
type texReader struct {
	s       string
	i       int
	depth   int
	code    int  // above 0 inside a code span: nothing is escaped or styled
	tables  int  // above 0 inside a table, where a bar ends a cell
	sawMath bool // a formula stood in the code span
	missing map[string]int
	read    func(string) (string, bool)
	picture func(string) string
	files   int
	bytes   int
}

// Where block stands: only a list ends at \item, and only a table at & and \\.
type texMode int

const (
	texText texMode = iota
	texList
	texTable
)

// What ended a block.
const (
	stopClosed = "closed"
	stopItem   = "item"
	stopCell   = "cell"
	stopRow    = "row"
	stopEOF    = "eof"
)

var (
	// A heading written into the statement is fixed Vietnamese text. An empty one
	// means the command writes nothing: the example environment heads what it holds.
	texHeadings = map[string]string{
		"InputFile": "Dữ liệu vào", "OutputFile": "Dữ liệu ra", "Interaction": "Interaction", "Scoring": "Subtask",
		"Note": "Ghi chú", "Notes": "Ghi chú", "Example": "", "Examples": "",
		"Explanation": "Ghi chú", "Explanations": "Ghi chú", "Tutorial": "Tutorial",
	}
	texStyles = map[string]string{
		"textbf": "**", "bf": "**", "bfseries": "**",
		"textit": "*", "it": "*", "itshape": "*", "emph": "*", "em": "*", "sl": "*", "textsl": "*",
		"sout": "~~", "st": "~~",
		"texttt": "`", "t": "`", "tt": "`", "ttfamily": "`",
	}
	// These work without an argument too, on the rest of their group.
	texDeclarations = map[string]bool{"bf": true, "bfseries": true, "it": true, "itshape": true, "em": true, "sl": true, "tt": true, "ttfamily": true}
	// The argument is the text.
	texPlain = map[string]bool{"underline": true, "textsc": true, "textrm": true, "textsf": true, "textnormal": true, "text": true, "mbox": true, "caption": true}
	// Layout only; the number is how many arguments go with it.
	texDropped = map[string]int{
		"noindent": 0, "centering": 0, "hline": 0, "toprule": 0, "midrule": 0, "bottomrule": 0, "hfill": 0, "vfill": 0,
		"small": 0, "footnotesize": 0, "scriptsize": 0, "tiny": 0, "normalsize": 0, "large": 0, "Large": 0, "LARGE": 0, "huge": 0, "Huge": 0,
		"bigskip": 0, "medskip": 0, "smallskip": 0, "newpage": 0, "clearpage": 0, "pagebreak": 0, "rm": 0, "relax": 0, "item": 0,
		"vspace": 1, "hspace": 1, "cline": 1, "label": 1, "usepackage": 1, "documentclass": 1, "setlength": 2,
	}
	texSymbols = map[string]string{
		"ldots": "…", "dots": "…", "textellipsis": "…", "textbackslash": `\`, "textasciitilde": "~", "textasciicircum": "^",
		"textless": "<", "textgreater": ">", "textendash": "–", "textemdash": "—", "textbar": "|", "textunderscore": "_",
		"S": "§", "LaTeX": "LaTeX", "TeX": "TeX",
	}
	texMathEnvs = map[string]bool{"equation": true, "align": true, "alignat": true, "gather": true, "eqnarray": true, "multline": true, "displaymath": true}
)

// mdText is Markdown being written; it keeps blank lines and spaces single.
type mdText struct{ b []byte }

func (o *mdText) lineStart() bool { return len(o.b) == 0 || o.b[len(o.b)-1] == '\n' }

func (o *mdText) trim() {
	for len(o.b) > 0 && (o.b[len(o.b)-1] == ' ' || o.b[len(o.b)-1] == '\n') {
		o.b = o.b[:len(o.b)-1]
	}
}

// space writes white space that held this many line ends.
func (o *mdText) space(lines int) {
	last := byte(0)
	if len(o.b) > 0 {
		last = o.b[len(o.b)-1]
	}
	switch {
	case lines > 1:
		o.trim()
		o.b = append(o.b, "\n\n"...)
	case last == '\n':
	case lines == 1:
		o.b = append(o.b, '\n')
	case last != ' ':
		o.b = append(o.b, ' ')
	}
}

// add writes Markdown that is ready, a piece another mdText wrote.
func (o *mdText) add(x string) {
	if strings.HasPrefix(x, "\n\n") {
		o.trim()
	} else if len(o.b) > 0 && (o.b[len(o.b)-1] == ' ' || o.b[len(o.b)-1] == '\n') {
		x = strings.TrimLeft(x, " \n")
	}
	o.b = append(o.b, x...)
}

// para writes a paragraph of its own.
func (o *mdText) para(x string) {
	if x == "" {
		return
	}
	o.space(2)
	o.b = append(o.b, x...)
	o.space(2)
}

// lit writes text so that Markdown shows it as it is.
func (r *texReader) lit(o *mdText, x string) {
	if r.code == 0 {
		switch x {
		case "*", "_", "`", `\`, "$":
			x = `\` + x
		case "<":
			x = "&lt;"
		case "~": // the site reads ~x~ as a formula, escaped or not
			x = "&#126;"
		case "#", "-", "+", ">":
			if o.lineStart() {
				x = `\` + x
			}
		}
	}
	o.b = append(o.b, x...)
}

func (r *texReader) has(prefix string) bool { return strings.HasPrefix(r.s[r.i:], prefix) }

func (r *texReader) skipSpaces() {
	for r.i < len(r.s) && (r.s[r.i] == ' ' || r.s[r.i] == '\t') {
		r.i++
	}
}

// block reads up to the end of the group or environment named end ("}" for a
// group, "" for the whole source) and says what ended it.
func (r *texReader) block(end string, mode texMode) (string, string) {
	r.depth++
	defer func() { r.depth-- }()
	o := &mdText{}
	for r.i < len(r.s) {
		c := r.s[r.i]
		switch {
		case c == '\\':
			if stop := r.command(o, end, mode); stop != "" {
				return string(o.b), stop
			}
		case c == '{':
			r.i++
			if r.depth < maxTexDepth {
				inner, _ := r.block("}", texText)
				o.add(inner)
			}
		case c == '}':
			r.i++
			if end == "}" {
				return string(o.b), stopClosed
			}
		case c == '&' && mode == texTable:
			r.i++
			return string(o.b), stopCell
		case c == '$':
			r.dollar(o)
		case c == '%':
			if n := strings.IndexByte(r.s[r.i:], '\n'); n >= 0 {
				r.i += n + 1
				r.skipSpaces()
			} else {
				r.i = len(r.s)
			}
		case c == '~':
			r.tilde(o)
		case c == ' ' || c == '\t' || c == '\n' || c == '\r':
			lines := 0
			for ; r.i < len(r.s) && strings.IndexByte(" \t\r\n", r.s[r.i]) >= 0; r.i++ {
				if r.s[r.i] == '\n' {
					lines++
				}
			}
			o.space(lines)
		default:
			r.plain(o)
		}
	}
	return string(o.b), stopEOF
}

// plain writes one character of text, or a pair of them TeX prints as one.
func (r *texReader) plain(o *mdText) {
	if r.code == 0 {
		for _, pair := range [...][2]string{{"``", `"`}, {"''", `"`}, {"<<", "«"}, {">>", "»"}, {"---", "—"}, {"--", "–"}} {
			if r.has(pair[0]) {
				r.i += len(pair[0])
				o.b = append(o.b, pair[1]...)
				return
			}
		}
	}
	_, size := utf8.DecodeRuneInString(r.s[r.i:])
	r.lit(o, r.s[r.i:r.i+size])
	r.i += size
}

// until reads up to mark and steps over it. A failed search is remembered, so many
// marks that never close cost one search.
func (r *texReader) until(mark string) (string, bool) {
	if from, failed := r.missing[mark]; failed && r.i >= from {
		return "", false
	}
	for at := r.i; ; {
		n := strings.Index(r.s[at:], mark)
		if n < 0 {
			r.missing[mark] = r.i
			return "", false
		}
		at += n
		slashes := 0
		for mark[0] == '$' && at-slashes > r.i && r.s[at-slashes-1] == '\\' {
			slashes++
		}
		if slashes%2 == 1 {
			at++
			continue
		}
		body := r.s[r.i:at]
		r.i = at + len(mark)
		return body, true
	}
}

func (r *texReader) dollar(o *mdText) {
	if r.has("$$") {
		r.i += 2
		if body, ok := r.until("$$"); ok {
			r.display(o, "", body)
			return
		}
		r.lit(o, "$")
		r.lit(o, "$")
		return
	}
	r.i++
	if body, ok := r.until("$"); ok {
		r.inline(o, body)
		return
	}
	r.lit(o, "$")
}

// formula keeps a formula but for ~, which would open another one on the site, and
// bars in a table, where an escaped bar would print as a double one.
func (r *texReader) formula(body string) string {
	body = strings.ReplaceAll(body, "~", `\ `)
	if r.tables > 0 {
		body = strings.NewReplacer(`\\`, `\\`, `\|`, `\Vert `, "|", `\vert `).Replace(body)
	}
	return body
}

func (r *texReader) inline(o *mdText, body string) {
	r.sawMath = true
	body = strings.Join(strings.Fields(r.formula(body)), " ")
	if body == "" {
		return
	}
	if len(o.b) > 0 && o.b[len(o.b)-1] == '$' {
		o.b = append(o.b, ' ')
	}
	o.b = append(o.b, "$"+body+"$"...)
}

// display writes a formula on lines of its own, inside env when there is one.
func (r *texReader) display(o *mdText, env, body string) {
	r.sawMath = true
	var lines []string
	for _, line := range strings.Split(r.formula(body), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 0 {
		return
	}
	body = strings.Join(lines, "\n")
	if env != "" {
		body = `\begin{` + env + "}\n" + body + "\n" + `\end{` + env + "}"
	}
	o.para("$$\n" + body + "\n$$")
}

// tilde is TeX's space that does not break, but setters used to CLAOJ also write
// ~n~ for a formula.
func (r *texReader) tilde(o *mdText) {
	r.i++
	if len(o.b) == 0 || strings.IndexByte(" \n(", o.b[len(o.b)-1]) >= 0 {
		rest := r.s[r.i:min(len(r.s), r.i+maxTildeMath)]
		n := strings.IndexAny(rest, "~\n$")
		if n > 0 && rest[n] == '~' && strings.TrimSpace(rest[:n]) == rest[:n] {
			next, _ := utf8.DecodeRuneInString(r.s[r.i+n+1:])
			if !unicode.IsLetter(next) && !unicode.IsDigit(next) {
				r.i += n + 1
				r.inline(o, rest[:n])
				return
			}
		}
	}
	o.space(0)
}

// rawArg reads a {...} argument as it stands.
func (r *texReader) rawArg() string {
	at := r.i
	for at < len(r.s) && strings.IndexByte(" \t\n", r.s[at]) >= 0 {
		at++
	}
	if at == len(r.s) || r.s[at] != '{' {
		return ""
	}
	start, depth := at+1, 0
	for ; at < len(r.s); at++ {
		switch r.s[at] {
		case '\\':
			at++
		case '{':
			depth++
		case '}':
			if depth--; depth == 0 {
				r.i = at + 1
				return r.s[start:at]
			}
		}
	}
	r.i = len(r.s)
	return r.s[start:]
}

// option reads a [...] argument that follows at once.
func (r *texReader) option() string {
	if !r.has("[") {
		return ""
	}
	r.i++
	body, _ := r.until("]")
	return body
}

// arg reads a {...} argument as text.
func (r *texReader) arg() string {
	r.skipSpaces()
	if !r.has("{") {
		return ""
	}
	r.i++
	if r.depth >= maxTexDepth {
		return ""
	}
	text, _ := r.block("}", texText)
	return text
}

// styled puts mark around what parse reads.
func (r *texReader) styled(mark string, parse func() (string, string)) (string, string) {
	if r.code > 0 {
		return parse()
	}
	if mark == "`" {
		start := r.i
		r.sawMath = false
		r.code++
		text, stop := parse()
		r.code--
		if !r.sawMath {
			return codeSpan(text), stop
		}
		// A code span would show the formula's source.
		r.i = start
		return parse()
	}
	text, stop := parse()
	body := strings.Trim(text, " \n")
	if body == "" || strings.Contains(body, "\n\n") {
		return text, stop
	}
	at := strings.Index(text, body)
	return text[:at] + mark + body + mark + text[at+len(body):], stop
}

// ticks is a run of at least n backticks that text does not hold.
func ticks(text string, n int) string { return fence(text, n, '`') }

// fence is a run of mark long enough for text, which may hold a longer one.
func fence(text string, n int, mark byte) string {
	run := 0
	for _, c := range []byte(text) {
		if c != mark {
			run = 0
			continue
		}
		run++
		n = max(n, run+1)
	}
	return strings.Repeat(string(mark), n)
}

func codeSpan(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return ""
	}
	mark := ticks(text, 1)
	if text[0] == '`' || text[len(text)-1] == '`' {
		text = " " + text + " "
	}
	return mark + text + mark
}

func codeBlock(text string) string {
	text = strings.TrimRight(strings.TrimPrefix(unixLines(text), "\n"), " \n")
	// A fence of its own inside: backticks cannot close it, so tildes take it.
	mark := ticks(text, 3)
	if strings.Contains(text, "```") {
		mark = fence(text, 3, '~')
	}
	return mark + "\n" + text + "\n" + mark
}

// command reads one command; what it returns, unless empty, ends the block.
func (r *texReader) command(o *mdText, end string, mode texMode) string {
	r.i++
	if r.i == len(r.s) {
		return ""
	}
	start := r.i
	for r.i < len(r.s) && (r.s[r.i]|0x20 >= 'a' && r.s[r.i]|0x20 <= 'z') {
		r.i++
	}
	name := r.s[start:r.i]
	if name == "" {
		return r.symbol(o, mode)
	}
	if r.has("*") {
		r.i++
	}
	if heading, ok := texHeadings[name]; ok {
		if heading != "" {
			o.para("## " + heading)
		}
		return ""
	}
	if mark, ok := texStyles[name]; ok {
		if !texDeclarations[name] || r.has("{") {
			text, _ := r.styled(mark, func() (string, string) { return r.arg(), "" })
			o.add(text)
			return ""
		}
		r.skipSpaces()
		if r.depth >= maxTexDepth {
			return ""
		}
		text, stop := r.styled(mark, func() (string, string) { return r.block(end, mode) })
		o.add(text)
		return stop
	}
	if name == "item" && mode == texList {
		return stopItem
	}
	if count, ok := texDropped[name]; ok {
		r.option()
		for range count {
			r.rawArg()
		}
		r.skipSpaces()
		return ""
	}
	if symbol, ok := texSymbols[name]; ok {
		r.lit(o, symbol)
		return ""
	}
	if texPlain[name] {
		o.add(r.arg())
		return ""
	}
	switch name {
	case "begin":
		r.begin(o)
	case "end":
		if env := r.rawArg(); env == end && end != "" {
			return stopClosed
		}
		o.space(2)
	case "par":
		o.space(2)
	case "newline", "linebreak":
		r.lineBreak(o)
	case "tabularnewline":
		if mode == texTable {
			return stopRow
		}
	case "quad", "qquad":
		o.space(0)
	case "section", "subsection", "subsubsection", "paragraph":
		if title := strings.Join(strings.Fields(r.arg()), " "); title != "" {
			o.para("### " + title)
		}
	case "includegraphics":
		r.option()
		name := strings.TrimSpace(r.rawArg())
		if url := r.picture(name); url != "" {
			o.para("![](" + url + ")")
		} else {
			o.para(fileNote("Picture", name))
		}
	case "exmp":
		o.para(example("", codeBlock(r.rawArg()), codeBlock(r.rawArg())))
	case "exmpfile":
		o.para(example("", r.file(r.rawArg()), r.file(r.rawArg())))
	case "url":
		o.add("<" + r.rawArg() + ">")
	case "href":
		url := r.rawArg()
		o.add("[" + r.arg() + "](" + url + ")")
	case "footnote":
		o.space(0)
		o.add("(" + r.arg() + ")")
	case "multicolumn", "multirow":
		r.rawArg()
		r.rawArg()
		o.add(r.arg())
	case "verb":
		if r.i < len(r.s) {
			_, size := utf8.DecodeRuneInString(r.s[r.i:])
			mark := r.s[r.i : r.i+size]
			r.i += size
			// Any character can be the mark, so the search itself is short.
			rest := r.s[r.i:min(len(r.s), r.i+maxVerb)]
			rest, _, _ = strings.Cut(rest, "\n")
			if body, _, ok := strings.Cut(rest, mark); ok {
				r.i += len(body) + size
				o.add(codeSpan(body))
			}
		}
	default:
		o.b = append(o.b, `\`+name...)
		if r.has("{") {
			o.b = append(o.b, "{"+r.arg()+"}"...)
		}
	}
	return ""
}

// symbol reads a command that is one character and not a letter.
func (r *texReader) symbol(o *mdText, mode texMode) string {
	c := r.s[r.i]
	switch c {
	case '\\':
		r.i++
		if r.has("*") {
			r.i++
		}
		r.option()
		if mode == texTable {
			return stopRow
		}
		r.lineBreak(o)
	case '(', '[':
		r.i++
		mark := `\)`
		if c == '[' {
			mark = `\]`
		}
		if body, ok := r.until(mark); !ok {
			r.lit(o, string(c))
		} else if c == '[' {
			r.display(o, "", body)
		} else {
			r.inline(o, body)
		}
	case '%', '$', '#', '&', '_', '{', '}':
		r.i++
		r.lit(o, string(c))
	case ' ', '\n', '\t', ',', ';', ':':
		r.i++
		o.space(0)
	default:
		if c < utf8.RuneSelf { // a hyphenation hint, an accent and the like
			r.i++
		}
	}
	return ""
}

func (r *texReader) lineBreak(o *mdText) {
	if r.code > 0 {
		o.space(0)
		return
	}
	for len(o.b) > 0 && o.b[len(o.b)-1] == ' ' {
		o.b = o.b[:len(o.b)-1]
	}
	if !o.lineStart() {
		o.b = append(o.b, "  \n"...)
	}
}

// begin reads an environment. One it does not know leaves its content in place.
func (r *texReader) begin(o *mdText) {
	env := r.rawArg()
	name := strings.TrimSuffix(env, "*")
	switch {
	case name == "problem":
		for range 5 { // name, input, output, time limit, memory limit
			r.rawArg()
		}
	case texMathEnvs[name]:
		if body, ok := r.until(`\end{` + env + "}"); ok {
			if name == "displaymath" {
				env = ""
			}
			r.display(o, env, body)
		}
	case name == "verbatim" || name == "lstlisting":
		r.option()
		if body, ok := r.until(`\end{` + env + "}"); ok {
			o.para(codeBlock(body))
		}
	case name == "comment":
		_, _ = r.until(`\end{comment}`)
	case name == "example":
		r.examples(o)
	case r.depth >= maxTexDepth:
	case name == "itemize" || name == "enumerate" || name == "description":
		r.option()
		r.list(o, env, name == "enumerate")
	case name == "tabular":
		if name != env {
			r.rawArg() // the width
		}
		r.option()
		r.rawArg()
		r.table(o, env)
	default:
		r.option()
	}
	o.space(2)
}

func (r *texReader) list(o *mdText, env string, numbered bool) {
	before, stop := r.block(env, texList)
	o.para(strings.Trim(before, " \n"))
	var items strings.Builder
	for n := 1; stop == stopItem; n++ {
		label := ""
		if r.has("[") {
			inner := &texReader{s: r.option(), depth: r.depth, read: r.read, missing: map[string]int{}, files: maxExampleFiles}
			label, _ = inner.styled("**", func() (string, string) { return inner.block("", texText) })
		}
		var text string
		text, stop = r.block(env, texList)
		text = strings.Trim(label+" "+strings.TrimLeft(text, " \n"), " \n")
		marker := "- "
		if numbered {
			marker = fmt.Sprintf("%d. ", n)
		}
		if n > 1 {
			items.WriteByte('\n')
		}
		items.WriteString(marker)
		indent := strings.Repeat(" ", len(marker))
		for i, line := range strings.Split(text, "\n") {
			if i > 0 {
				items.WriteByte('\n')
				if line != "" {
					items.WriteString(indent)
				}
			}
			items.WriteString(line)
		}
	}
	o.para(items.String())
}

func (r *texReader) table(o *mdText, env string) {
	r.tables++
	defer func() { r.tables-- }()
	var rows [][]string
	var row []string
	width := 0
	for stop := ""; stop != stopClosed && stop != stopEOF; {
		var cell string
		cell, stop = r.block(env, texTable)
		cell = strings.ReplaceAll(strings.Join(strings.Fields(cell), " "), "|", `\|`)
		row = append(row, cell)
		if stop == stopCell {
			continue
		}
		if len(row) > 1 || cell != "" {
			rows = append(rows, row)
			width = max(width, len(row))
		}
		row = nil
	}
	if len(rows) == 0 {
		return
	}
	// The first row is the header, which names the number of columns.
	rows[0] = append(rows[0], make([]string, width-len(rows[0]))...)
	var text strings.Builder
	for i, row := range rows {
		text.WriteString("| " + strings.Join(row, " | ") + " |\n")
		if i == 0 {
			text.WriteString("|" + strings.Repeat(" --- |", width) + "\n")
		}
	}
	o.para(strings.TrimSuffix(text.String(), "\n"))
}

// examples reads the example environment, which holds \exmp and \exmpfile only.
func (r *texReader) examples(o *mdText) {
	var found [][2]string
	for r.i < len(r.s) {
		switch {
		case r.has(`\exmpfile`):
			r.i += len(`\exmpfile`)
			found = append(found, [2]string{r.file(r.rawArg()), r.file(r.rawArg())})
		case r.has(`\exmp`):
			r.i += len(`\exmp`)
			found = append(found, [2]string{codeBlock(r.rawArg()), codeBlock(r.rawArg())})
		case r.has(`\end`):
			r.i += len(`\end`)
			r.rawArg()
			o.para(numberedExamples(found))
			return
		default:
			r.i++
		}
	}
	o.para(numberedExamples(found))
}

func numberedExamples(found [][2]string) string {
	all := make([]string, len(found))
	for i, pair := range found {
		number := ""
		if len(found) > 1 {
			number = fmt.Sprintf(" %d", i+1)
		}
		all[i] = example(number, pair[0], pair[1])
	}
	return strings.Join(all, "\n\n")
}

// example is one example of the standard format: a heading of its own, then its
// input and output under headings that carry no number.
func example(number, input, output string) string {
	return "## Ví dụ" + number + "\n\n### Input\n\n" + input + "\n\n### Output\n\n" + output
}

// file is an example file as a code block, or a note when it cannot be read.
func (r *texReader) file(name string) string {
	if r.files++; r.files <= maxExampleFiles && r.bytes < maxExampleBytes {
		if text, ok := r.read(name); ok {
			r.bytes += len(text)
			return codeBlock(text)
		}
	}
	return fileNote("File", name)
}

func fileNote(what, name string) string {
	if span := codeSpan(name); span != "" {
		return "**[" + what + ": " + span + "]**"
	}
	return ""
}
