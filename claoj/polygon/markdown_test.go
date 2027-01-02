package polygon

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// picture is the address of the one picture that can be shown.
func picture(name string) string {
	if name == "shown.png" {
		return "/api/media/1.png"
	}
	return ""
}

func TestMarkdown(t *testing.T) {
	files := map[string]string{"example.01": "3\n1  2_3\n\n\n4\n", "example.01.a": "UD\n", "ticks": "```\n"}
	read := func(name string) (string, bool) {
		text, ok := files[name]
		return text, ok
	}
	for name, test := range map[string]struct{ tex, want string }{
		"problem and sections": {
			"\\begin{problem}{A {b}}{standard input}{standard output}{1 second}{256 megabytes}\n\nHello\nworld.\n\n\n\n\\InputFile\nOne $n$.\n\n\\OutputFile\nTwo.\n\\Scoring\nS\n\\Interaction I\n\\Note\nN\n\\end{problem}\n",
			"Hello\nworld.\n\n## Dữ liệu vào\n\nOne $n$.\n\n## Dữ liệu ra\n\nTwo.\n\n## Subtask\n\nS\n\n## Interaction\n\nI\n\n## Ghi chú\n\nN",
		},
		"document":          {"\\begin{document}Dominoes\\end{document}\n", "Dominoes"},
		"bold, both ways":   {`{\bf lên} hay \textbf{xuống}, \bf{U}, {\bfseries  x }.`, "**lên** hay **xuống**, **U**, **x** ."},
		"italic":            {`{\it a} \textit{b} \emph{c}`, "*a* *b* *c*"},
		"strike":            {`\sout{a}`, "~~a~~"},
		"code":              {"\\texttt{a_b\\_c*} \\t{x} {\\tt y} \\texttt{a`b}", "`a_b_c*` `x` `y` ``a`b``"},
		"math in code":      {`\t{a_$n$}`, `a\_$n$`},
		"other styles":      {`\underline{a} \textsc{b} {\small c}`, "a b c"},
		"math kept":         {`$a_1 * 70\% < \$5$ and $$x_1$$`, "$a_1 * 70\\% < \\$5$ and\n\n$$\nx_1\n$$"},
		"math brackets":     {`\(a\) \[b\]`, "$a$\n\n$$\nb\n$$"},
		"math environment":  {"\\begin{align*}a &= b \\\\\n\nc\\end{align*}", "$$\n\\begin{align*}\na &= b \\\\\nc\n\\end{align*}\n$$"},
		"tilde math":        {`Dòng ~n~ số, ~70\%~ điểm (~x~).`, "Dòng $n$ số, $70\\%$ điểm ($x$)."},
		"tilde space":       {`Fig.~1 and Fig.~2, $a~b~c$`, `Fig. 1 and Fig. 2, $a\ b\ c$`},
		"markdown escaped":  {"a*b_c <b> 5\\% \\$3 \\_ \\# \\& \\{x\\}\n# no\n- no\n> no", "a\\*b\\_c &lt;b> 5% \\$3 \\_ # & {x}\n\\# no\n\\- no\n\\> no"},
		"lone dollar":       {`costs $5`, `costs \$5`},
		"quotes and dashes": {"``a'' <<b>> c---d 1--2 \\ldots", "\"a\" «b» c—d 1–2 …"},
		"comment":           {"a% gone\n  b 5\\% c", "ab 5% c"},
		"line break":        {`a\\b`, "a  \nb"},
		"no indented code":  {"a\n\n    b", "a\n\nb"},
		"unknown stays":     {`a \foo{b} c`, `a \foo{b} c`},
		"links":             {`\url{http://a.b/c_d} \href{http://x.y}{z}`, "<http://a.b/c_d> [z](http://x.y)"},
		"picture":           {`\begin{center}\includegraphics[width=5cm]{pic_1.png}\end{center}`, "**[Picture: `pic_1.png`]**"},
		"shown picture":     {`a \includegraphics{ shown.png } b`, "a\n\n![](/api/media/1.png)\n\nb"},
		"dropped":           {`\vspace{5mm}\noindent a \centering b`, "a b"},
		"itemize":           {"A:\n\\begin{itemize}\n\\item a\n\n\\item b\nc\n\n  d\n\\end{itemize}\nB", "A:\n\n- a\n- b\n  c\n\n  d\n\nB"},
		"enumerate, nested": {"\\begin{enumerate}[a)]\\item x\\begin{itemize}\\item y\\end{itemize}\\item z\\end{enumerate}", "1. x\n\n   - y\n2. z"},
		"item label":        {`\begin{description}\item[k] v\end{description}`, "- **k** v"},
		"table":             {"\\begin{tabular}{|c|l|}\\hline\n\\textbf{a} & b|c \\\\ \\hline\n1 & \\multicolumn{1}{c}{2} \\\\ \\hline\n\\end{tabular}", "| **a** | b\\|c |\n| --- | --- |\n| 1 | 2 |"},
		"bars in a table":   {`\begin{tabular}{cc}$|a| \|b\|$ & x\end{tabular} $|c|$`, "| $\\vert a\\vert \\Vert b\\Vert$ | x |\n| --- | --- |\n\n$|c|$"},
		"verb":              {"\\verb|a_b| \\verb|c\nd|", "`a_b` c\nd|"},
		"verbatim":          {"\\begin{verbatim}\n a*b\\c\n\\end{verbatim}", "```\n a*b\\c\n```"},
		"example in place":  {"\\Examples\n\\begin{example}\n\\exmp{1 2\n}{3\n}%\n\\end{example}", "## Ví dụ\n\n### Input\n\n```\n1 2\n```\n\n### Output\n\n```\n3\n```"},
		"example files":     {"\\Example\n\\begin{example}\\exmpfile{example.01}{example.01.a}%\n\\exmpfile{ticks}{gone}\\end{example}", "## Ví dụ 1\n\n### Input\n\n```\n3\n1  2_3\n\n\n4\n```\n\n### Output\n\n```\nUD\n```\n\n## Ví dụ 2\n\n### Input\n\n~~~\n```\n~~~\n\n### Output\n\n**[File: `gone`]**"},
		// The headings the standard format reads, and the ones that stay as they are.
		"standard headings": {
			"\\begin{problem}{A}{i}{o}{1}{2}\n\\InputFile\\OutputFile\\Scoring\\Note\\Notes\\Explanation\\Explanations\\Tutorial\\Interaction\n\\end{problem}\n",
			"## Dữ liệu vào\n\n## Dữ liệu ra\n\n## Subtask\n\n## Ghi chú\n\n## Ghi chú\n\n## Ghi chú\n\n## Ghi chú\n\n## Tutorial\n\n## Interaction",
		},
		// An example that holds a fence of its own is fenced with tildes.
		"example with a fence": {"\\begin{example}\\exmp{a\n```\nb\n}{c\n}\\end{example}",
			"## Ví dụ\n\n### Input\n\n~~~\na\n```\nb\n~~~\n\n### Output\n\n```\nc\n```"},
		// The whole standard text, one box per part.
		"standard statement": {
			"\\begin{problem}{A}{in}{out}{1}{2}\n\nCâu chuyện\n\n\\InputFile\nHai số\n\n\\OutputFile\nTổng\n\n\\begin{example}\n\\exmp{2 3\n}{5\n}%\n\\exmp{4\n}{6\n}%\n\\end{example}\n\n\\Note\nGhi chú\n\\end{problem}\n",
			"Câu chuyện\n\n## Dữ liệu vào\n\nHai số\n\n## Dữ liệu ra\n\nTổng\n\n## Ví dụ 1\n\n### Input\n\n```\n2 3\n```\n\n### Output\n\n```\n5\n```\n\n## Ví dụ 2\n\n### Input\n\n```\n4\n```\n\n### Output\n\n```\n6\n```\n\n## Ghi chú\n\nGhi chú",
		},
		"never closed":       {`{\bf a \begin{itemize}\item b $c`, "a\n\n- b \\$c"},
		"closed too often":   {`a}b\end{x}c`, "ab\n\nc"},
		"command at the end": {`a\`, `a`},
		"empty":              {"", ""},
	} {
		t.Run(name, func(t *testing.T) { require.Equal(t, test.want, Markdown(test.tex, read, picture)) })
	}
}

// A package comes from outside: no source may cost much more than its size.
func TestMarkdownHostile(t *testing.T) {
	big := strings.Repeat("x", 100_000)
	read := func(string) (string, bool) { return big, true }
	for _, part := range []string{
		"{", "}", "$", "$$ $", `\(`, `\[`, `\verb`, `\verb|`, "~a", "~a~", "`", `\t{`, `{\bf `, `\bf`, `\bf{`, `\textbf{`, `\item`, "%", "\\",
		`\begin{itemize}\item `, `\begin{tabular}`, `\begin{tabular}{c}&`, `\begin{align}`, `\begin{verbatim}`, `\begin{`, `\begin{q}`,
		`\exmp{`, `\exmp{{`, `\exmpfile{a}{b}`, `\href{`, `\multicolumn{`, "\n", "a\n\n", "<", `\item[`, `\begin{example}`, `\\[`,
	} {
		t.Run(part, func(t *testing.T) {
			t.Parallel()
			source := strings.Repeat(part, 1<<20/len(part))
			start := time.Now()
			out := Markdown(source, read, picture)
			require.Less(t, time.Since(start), 10*time.Second)
			require.Less(t, len(out), 100<<20)
		})
	}
}

// Every delimiter is another one, so a remembered failed search does not help.
func TestMarkdownHostileVerb(t *testing.T) {
	var source strings.Builder
	for c := rune(0x4E00); c < 0x4E00+20_000; c++ {
		source.WriteString(`\verb` + string(c))
	}
	source.WriteString(strings.Repeat("x", 7<<20))
	start := time.Now()
	Markdown(source.String(), nil, picture)
	require.Less(t, time.Since(start), 2*time.Second)
}
