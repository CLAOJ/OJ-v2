/**
 * Normalize CLAOJ/DMOJ-flavored markdown into the dialect that
 * react-markdown + remark-math understands.
 *
 * CLAOJ inherits DMOJ's math conventions: inline math is delimited with a
 * single tilde (`~x~`) and display math with `$$...$$`
 * (see judge/utils/mathoid.py in the v1 codebase). remark-math only speaks
 * `$...$` / `$$...$$`, and remark-gfm would otherwise treat `~x~` as
 * strikethrough — so without this step every inline formula renders as
 * struck-through raw LaTeX.
 *
 * It also repairs two other DMOJ-isms that remark renders wrong: ATX headings
 * written without the space CommonMark requires (`##Input` -> `## Input`) and
 * literal `<br>` / `</br>` tags (which render as raw text without rehype-raw).
 *
 * This rewrites inline `~...~` to `$...$`, leaves `$$...$$` display math and
 * `~~strikethrough~~` alone, and never touches text inside inline code spans
 * or fenced code blocks.
 */
export function normalizeDmojMarkdown(content: string): string {
    if (!content) return content;

    // Spoilers must be normalized before the code split below: a DMOJ spoiler
    // wraps a fenced code block, so the blank lines this inserts are what let
    // that fence be recognized as code in the first place.
    const withSpoilers = convertSpoilers(content);

    // Split out code so tildes inside it are preserved verbatim. A capturing
    // group means the code segments land at odd indices of the result array.
    const codePattern = /(```[\s\S]*?```|~~~[\s\S]*?~~~|`[^`\n]+`)/g;

    return withSpoilers
        .split(codePattern)
        .map((segment, i) =>
            i % 2 === 1
                ? segment
                : convertInlineMath(convertUserReferences(convertLineBreaks(convertListIndent(convertHeadings(segment))))))
        .join('');
}

// DMOJ spoilers are raw `<blockquote class="spoiler">` wrapping a fenced code
// block with no blank line between them. CommonMark's HTML-block rule then
// consumes the open tag, the fence, and everything up to the next blank line as
// a SINGLE raw-HTML node, so the fence never parses as code (and rehype-raw even
// mis-parses tokens like `<bits/stdc++.h>` as tags). Re-emitting the block with
// blank lines around the inner content lets remark parse the fence as a real
// code block while the `<blockquote class="spoiler">` wrapper survives for
// rehype-raw to turn into an actual (collapsible) spoiler element. Idempotent:
// `inner.trim()` + fixed blank lines means running it twice is a no-op. Many old
// editorials never close their last spoiler, so the end of the text closes it.
function convertSpoilers(text: string): string {
    return text.replace(
        /<blockquote\s+class\s*=\s*["']spoiler["']\s*>\s*\n([\s\S]*?)(?:\n\s*<\/blockquote>|$)/gi,
        (_match, inner) => `<blockquote class="spoiler">\n\n${inner.trim()}\n\n</blockquote>`,
    );
}

// `##Heading` -> `## Heading`. DMOJ statements often omit the space CommonMark
// requires after the leading 1-6 `#`s, so remark renders the line as literal
// text. Only fires at the start of a line (multiline `^`) when a non-space,
// non-`#` character follows, so mid-line hashes (`#5`) are left alone.
function convertHeadings(text: string): string {
    return text.replace(/^(#{1,6})(?=[^\s#])/gm, '$1 ');
}

// A list item indented by ONE space under another item (` + sub`) is nested in
// v1 (python-markdown) but CommonMark needs the parent's content column, so it
// would render as a flat sibling list. Re-indent it to 4 spaces, which nests
// under both `- ` and `1. ` parents. Only fires right after a list-item line,
// so a stray indented line elsewhere never becomes an indented code block.
function convertListIndent(text: string): string {
    return text.replace(/(?<=^[ \t]*(?:[-+*]|\d+[.)]) [^\n]*\n) (?=(?:[-+*]|\d+[.)]) )/gm, '    ');
}

// `<br>`, `<br/>`, `<br />`, and the malformed `</br>` -> a markdown hard line
// break (two trailing spaces + newline). These render as literal text when
// rehype-raw is disabled, so normalizing keeps the intended break in both modes.
function convertLineBreaks(text: string): string {
    return text.replace(/<\/?br\s*\/?>/gi, '  \n');
}

// `~latex~` -> `$latex$`. The lookarounds keep double-tilde runs (`~~strike~~`)
// intact, and a formula stays on one line so a stray tilde swallows nothing. Only a
// `\begin{..}..\end{..}` formula may cross lines, and it is joined onto one.
// A blank line or a `$` in between means the two tildes are not a pair. Inside a
// DMOJ quote each of its lines starts with `>!`, which is not part of the formula.
function convertInlineMath(text: string): string {
    // Split and walk instead of one regex: users write this text, and a regex that
    // looks ahead for `\begin` and `\end` takes quadratic time on hostile input.
    const parts = text.split(/(?<!~)~(?!~)/);
    let out = parts[0];
    for (let i = 1; i < parts.length; i++) {
        const formula = i + 1 < parts.length ? inlineFormula(parts[i]) : null;
        out += formula === null ? `~${parts[i]}` : `$${formula}$${parts[++i]}`;
    }
    return out;
}

// The formula between two tildes, or null when the tildes are not a pair.
function inlineFormula(body: string): string | null {
    if (!body || body.includes('~')) return null;
    // remark-math ends a formula at any `$`, even an escaped one.
    if (!body.includes('\n')) return allowBreaks(body.replaceAll('\\$', '\\text{\\textdollar}'));
    const begin = body.indexOf('\\begin{');
    if (begin < 0 || body.indexOf('\\end{', begin) < 0 || body.includes('$')) return null;
    const lines = body.split('\n').map((line) => line.trim().replace(/^>!\s*/, ''));
    if (lines.slice(1, -1).includes('')) return null;
    return lines.join(' ').trim();
}

// KaTeX wraps a formula only at operators, so a long list (`2, 3, 5, ...`) ran out
// of its box. Lets it wrap after a comma or semicolon, outside brackets if it can.
function allowBreaks(formula: string): string {
    if (formula.length <= 40 || formula.includes('\\begin{')) return formula;
    const outside: number[] = [];
    const inside: number[] = [];
    let group = 0;
    let bracket = 0;
    // `\\.` skips commands, so `\,` and `\{` count as neither; `3,14` is a number.
    for (const { 0: token, index } of formula.matchAll(/\\.|[{}()[\]]|[,;](?!\d)/g)) {
        if (token === '{') group++;
        else if (token === '}') group--;
        else if (token === '(' || token === '[') bracket++;
        else if (token === ')' || token === ']') bracket--;
        else if (group === 0 && token.length === 1) (bracket > 0 ? inside : outside).push(index + 1);
    }
    let out = '';
    let from = 0;
    for (const at of outside.length > 0 ? outside : inside) {
        out += `${formula.slice(from, at)}\\allowbreak `;
        from = at;
    }
    return out + formula.slice(from);
}

// DMOJ reference syntax `[user:name]` / `[ruser:name]` (see judge/jinja2/reference.py,
// regex \[(r?user):(\w+)\]) -> a plain markdown link to the user's page. The rated
// `ruser` badge is rendered as a normal link here; only `user`/`ruser` are recognized,
// so `[problem:x]`, `[Link:x]`, etc. pass through untouched.
function convertUserReferences(text: string): string {
    return text.replace(/\[r?user:([\p{L}\p{N}_]+)\]/gu, (_match, name) => `[${name}](/user/${name})`);
}
