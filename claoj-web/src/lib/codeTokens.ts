// A small highlighter and indenter for the phone code editor. Monaco does not
// support mobile browsers, so touch devices get a plain textarea with these
// colours drawn underneath it. The tokens always join back into the exact
// source: the overlay only lines up with the textarea if not one character
// is added or lost.

import { resolveLanguage } from '@/lib/codeLanguage';

export type TokenKind = 'kw' | 'ctl' | 'ty' | 'str' | 'num' | 'com' | 'pre' | 'fn';
export type Token = { text: string; kind?: TokenKind };

type Family = 'c' | 'py' | 'pas' | 'plain';

const words = (s: string) => new Set(s.split(/\s+/).filter(Boolean));

// One generous set for every C-like language: colouring a Java keyword in a
// C++ file costs nothing, and it keeps the list short.
const C_KW = words(`
    auto bool char class const constexpr default delete double enum explicit extern false float friend inline int long
    mutable namespace new noexcept nullptr operator private protected public register short signed sizeof static struct
    template this true typedef typename union unsigned using virtual void volatile
    abstract boolean byte extends final implements import instanceof interface package super synchronized throws var
    null let function func fn mut pub impl trait mod use crate self Self val fun object data when is
    type struct chan map interface go defer select fallthrough range readonly sealed override base internal
`);
const C_CTL = words('if else for while do return break continue switch case goto try catch finally throw loop match yield await async');
const C_TY = words(`
    string vector map set pair queue stack deque priority_queue unordered_map unordered_set multiset multimap bitset array
    ll ull ld pii pll vi vll size_t int64_t uint64_t int32_t String Integer Long Scanner ArrayList HashMap List
    BufferedReader InputStreamReader StringTokenizer PrintWriter cin cout cerr endl std usize isize i32 i64 u32 u64 f64
`);
const PY_KW = words('and as assert async class def del False global import from in is lambda None nonlocal not or pass True with self');
const PY_CTL = words('if elif else for while return break continue try except finally raise yield await');
const PY_TY = words('print input range len int str float list dict set tuple map sorted min max sum abs enumerate zip open sys bool');
const PAS_KW = words(`
    program begin end var const type integer longint int64 qword real extended boolean char string array of record set
    function procedure uses and or not xor div mod shl shr true false nil in file text ansistring
`);
const PAS_CTL = words('if then else for to downto do while repeat until case exit break continue with');
const PAS_TY = words('readln writeln read write assign reset rewrite close length inc dec sqr sqrt abs');

const C_LIKE = words('c cpp java kotlin go rust javascript csharp d dart scala swift groovy php');

function familyOf(languageKey: string): Family {
    const lang = resolveLanguage(languageKey);
    if (lang === 'python' || lang === 'ruby' || lang === 'perl') return 'py';
    if (lang === 'pascal') return 'pas';
    return C_LIKE.has(lang) ? 'c' : 'plain';
}

// Groups: 1 comment, 2 string, 3 preprocessor line, 4 number, 5 word.
const PATTERNS: Record<Exclude<Family, 'plain'>, RegExp> = {
    c: /(\/\/[^\n]*|\/\*[\s\S]*?(?:\*\/|$(?![\s\S])))|("(?:[^"\\\n]|\\.)*"?|'(?:[^'\\\n]|\\.)*'?|`[^`]*`?)|(^[ \t]*#[^\n]*)|(\b(?:0[xX][\da-fA-F']+|\d[\d']*(?:\.\d*)?(?:[eE][+-]?\d+)?)[uUlLfF]*\b)|([A-Za-z_]\w*)/gm,
    py: /(#[^\n]*)|("""[\s\S]*?(?:"""|$(?![\s\S]))|'''[\s\S]*?(?:'''|$(?![\s\S]))|"(?:[^"\\\n]|\\.)*"?|'(?:[^'\\\n]|\\.)*'?)|(\u0000)|(\b\d[\d_]*(?:\.\d*)?(?:[eE][+-]?\d+)?j?\b)|([A-Za-z_]\w*)/gm,
    pas: /(\/\/[^\n]*|\{[\s\S]*?(?:\}|$(?![\s\S]))|\(\*[\s\S]*?(?:\*\)|$(?![\s\S])))|('(?:[^'\n]|'')*'?)|(\u0000)|(\b\d+(?:\.\d+)?(?:[eE][+-]?\d+)?\b|\$[\da-fA-F]+)|([A-Za-z_]\w*)/gm,
};

function wordKind(family: Exclude<Family, 'plain'>, word: string, next: string): TokenKind | undefined {
    if (family === 'pas') {
        const w = word.toLowerCase();
        if (PAS_CTL.has(w)) return 'ctl';
        if (PAS_KW.has(w)) return 'kw';
        if (PAS_TY.has(w)) return 'fn';
        return undefined;
    }
    const [kw, ctl, ty] = family === 'py' ? [PY_KW, PY_CTL, PY_TY] : [C_KW, C_CTL, C_TY];
    if (ctl.has(word)) return 'ctl';
    if (kw.has(word)) return 'kw';
    if (ty.has(word)) return 'ty';
    if (next === '(') return 'fn';
    return undefined;
}

/** Split source into coloured runs. Joining every token's text gives back `source`. */
export function tokenize(source: string, languageKey: string): Token[] {
    const family = familyOf(languageKey);
    if (family === 'plain') return [{ text: source }];
    const re = new RegExp(PATTERNS[family]);
    const nextChar = /\s*(.)/y;
    const out: Token[] = [];
    let last = 0;
    let m: RegExpExecArray | null;
    while ((m = re.exec(source)) !== null) {
        if (m[0] === '') { re.lastIndex++; continue; }
        if (m.index > last) out.push({ text: source.slice(last, m.index) });
        let kind: TokenKind | undefined;
        if (m[1] !== undefined) kind = 'com';
        else if (m[2] !== undefined) kind = 'str';
        else if (m[3] !== undefined) kind = 'pre';
        else if (m[4] !== undefined) kind = 'num';
        else {
            nextChar.lastIndex = re.lastIndex;
            kind = wordKind(family, m[0], nextChar.exec(source)?.[1] ?? '');
        }
        out.push({ text: m[0], kind });
        last = re.lastIndex;
    }
    if (last < source.length) out.push({ text: source.slice(last) });
    return out;
}

export const INDENT = '    ';

/**
 * What Enter should insert at `pos`: a newline, the current line's indent, one
 * more level after an opening bracket (or `:` in Python, `begin` in Pascal),
 * and when the caret sits between `{` and `}` the closing one moves to its own
 * line. `caret` is where the cursor goes, counted from the start of `text`.
 */
export function newlineAt(source: string, pos: number, languageKey: string): { text: string; caret: number } {
    const lineStart = source.lastIndexOf('\n', pos - 1) + 1;
    const line = source.slice(lineStart, pos);
    const indent = line.match(/^[ \t]*/)![0];
    const head = line.trimEnd();
    const family = familyOf(languageKey);
    const opens = /[{([]$/.test(head)
        || (family === 'py' && /:$/.test(head))
        || (family === 'pas' && /\b(begin|then|do|else|repeat|of|var|const|record)$/i.test(head));
    const inner = '\n' + indent + (opens ? INDENT : '');
    const closes = opens && /^[ \t]*[})\]]/.test(source.slice(pos, source.indexOf('\n', pos) === -1 ? undefined : source.indexOf('\n', pos)));
    if (closes) return { text: inner + '\n' + indent, caret: inner.length };
    return { text: inner, caret: inner.length };
}

/** How many characters to remove before typing `}` so it lines up with its `{`. */
export function dedentBeforeClose(source: string, pos: number): number {
    const lineStart = source.lastIndexOf('\n', pos - 1) + 1;
    const before = source.slice(lineStart, pos);
    if (!/^[ \t]+$/.test(before)) return 0;
    if (before.endsWith('\t')) return 1;
    return before.length >= INDENT.length ? INDENT.length : before.length;
}
