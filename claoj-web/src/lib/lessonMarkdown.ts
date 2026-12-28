import { parseQuiz, type QuizQuestion } from './lessonQuiz';
import { parseVisual, type LessonVisual } from './lessonVisual';

export type LessonSegment =
    | { kind: 'md'; text: string }
    | { kind: 'tabs'; cpp: string; python: string }
    | { kind: 'visual'; spec: string; visual: LessonVisual }
    | { kind: 'quiz'; spec: string; questions: QuizQuestion[] };

interface Fence {
    lang: string;
    /** Line numbers of the opening and closing markers. */
    start: number;
    end: number;
}

const TAG = /<(\/?)(blockquote|details|div)(?![\w-])/gi;
const CODE_SPAN = /(?<!`)(`+)(?!`).*?(?<!`)\1(?!`)/g;

/**
 * The closed code fences that may become tabs, a visual or a quiz: in column 0, outside HTML blocks
 * and comments, because splitting a `<blockquote class="spoiler">` would show
 * its text. When in doubt a fence is left out: lost tabs are harmless.
 */
function topFences(lines: string[]): Fence[] {
    const fences: Fence[] = [];
    // Per tag, so a stray closer of one cannot close another.
    const depth: Record<string, number> = {};
    let comment = false;
    for (let i = 0; i < lines.length; i++) {
        const open = /^( {0,3})(`{3,}(?=[^`]*$)|~{3,})(.*)$/.exec(lines[i]);
        if (!open) {
            let line = lines[i].replace(/\\`/g, '').replace(CODE_SPAN, '');
            if (comment) {
                const end = line.indexOf('-->');
                if (end < 0) continue;
                comment = false;
                line = line.slice(end + 3);
            }
            line = line.replace(/<!--.*?-->/g, '');
            const start = line.indexOf('<!--');
            if (start >= 0) {
                comment = true;
                line = line.slice(0, start);
            }
            for (const [, slash, name] of line.matchAll(TAG)) {
                const tag = name.toLowerCase();
                depth[tag] = Math.max(0, (depth[tag] ?? 0) + (slash ? -1 : 1));
            }
            continue;
        }
        const [, indent, marker, info] = open;
        const close = new RegExp(`^ {0,3}${marker[0]}{${marker.length},}[ \\t]*$`);
        let end = i + 1;
        while (end < lines.length && !close.test(lines[end])) end++;
        if (end === lines.length) break; // unclosed: everything after it is code
        // A line left of an indented fence means it sits in a list and ends
        // differently from what was just read; stop rather than guess.
        if (lines.slice(i + 1, end + 1).some((l) => l.trim() && !l.startsWith(indent))) break;
        if (!indent && !comment && Object.values(depth).every((d) => d === 0)) {
            fences.push({ lang: info.trim().split(/\s+/)[0], start: i, end });
        }
        i = end;
    }
    return fences;
}

/** Cuts a lesson at each adjacent C++/Python pair of code blocks and each `visual` or `quiz` block. */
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

    for (let i = 0; i < fences.length; i++) {
        const [a, b] = [fences[i], fences[i + 1]];
        // One that does not parse stays a code block, so its author sees it.
        const visual = a.lang === 'visual' ? parseVisual(code(a)) : null;
        if (visual) {
            markdown(a.start);
            segments.push({ kind: 'visual', spec: code(a), visual });
            from = a.end + 1;
        }
        const questions = a.lang === 'quiz' ? parseQuiz(code(a)) : null;
        if (questions) {
            markdown(a.start);
            segments.push({ kind: 'quiz', spec: code(a), questions });
            from = a.end + 1;
        }
        if (!b) break;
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
