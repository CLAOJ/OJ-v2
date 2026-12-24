export type LessonSegment = { kind: 'md'; text: string } | { kind: 'tabs'; cpp: string; python: string };

interface Fence {
    lang: string;
    /** Line numbers of the opening and closing markers. */
    start: number;
    end: number;
}

/**
 * The closed code fences that start in column 0 and are not inside an HTML
 * block: splitting a `<blockquote class="spoiler">` would let its text out.
 */
function topFences(lines: string[]): Fence[] {
    const fences: Fence[] = [];
    let depth = 0;
    for (let i = 0; i < lines.length; i++) {
        const open = /^(`{3,}(?=[^`]*$)|~{3,})(.*)$/.exec(lines[i]);
        if (!open) {
            if (/^<(blockquote|details|div)\b/i.test(lines[i])) depth++;
            depth = Math.max(0, depth - (lines[i].match(/<\/(blockquote|details|div)>/gi)?.length ?? 0));
            continue;
        }
        const close = new RegExp(`^ {0,3}${open[1][0]}{${open[1].length},}[ \\t]*$`);
        let end = i + 1;
        while (end < lines.length && !close.test(lines[end])) end++;
        if (end === lines.length) break; // unclosed: everything after it is code
        if (depth === 0) fences.push({ lang: open[2].trim().split(/\s+/)[0], start: i, end });
        i = end;
    }
    return fences;
}

/** Cuts a lesson at each adjacent C++/Python pair of code blocks. */
export function splitLessonMarkdown(source: string): LessonSegment[] {
    // shortcut: each segment renders on its own, so a reference-style link or
    // footnote defined across a pair does not resolve; join the definitions if authors use them.
    const text = source.replace(/\r\n?/g, '\n');
    const lines = text.split('\n');
    const fences = topFences(lines);
    const segments: LessonSegment[] = [];
    let from = 0;
    const markdown = (to: number) => {
        const part = lines.slice(from, to).join('\n');
        if (part.trim()) segments.push({ kind: 'md', text: part });
    };
    const code = (f: Fence) => lines.slice(f.start + 1, f.end).join('\n');

    for (let i = 0; i + 1 < fences.length; i++) {
        const [a, b] = [fences[i], fences[i + 1]];
        const pair = `${a.lang}+${b.lang}`;
        if (pair !== 'cpp+python' && pair !== 'python+cpp') continue;
        if (lines.slice(a.end + 1, b.start).join('').trim()) continue;
        const [cpp, python] = a.lang === 'cpp' ? [a, b] : [b, a];
        markdown(a.start);
        segments.push({ kind: 'tabs', cpp: code(cpp), python: code(python) });
        from = b.end + 1;
        i++;
    }
    if (from === 0) return [{ kind: 'md', text }];
    markdown(lines.length);
    return segments;
}
