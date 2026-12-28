/**
 * Statement parts.
 *
 * A setter fills one box per part of a statement. `joinStatement` builds the one
 * standard Markdown text that goes into `problem.description`; `parseStatement`
 * splits such a text, or an old statement written in any of the heading styles of
 * the database, back into the boxes.
 *
 * A split that would drop or move a line, or a heading the splitter does not know,
 * gives `null`, so the editor keeps the text in the plain Markdown box.
 */

export interface StatementExample {
    input: string;
    output: string;
    note: string;
}

export interface StatementSubtask {
    points: string;
    condition: string;
}

export interface StatementParts {
    story: string;
    input: string;
    output: string;
    limits: string;
    subtaskText: string;
    subtasks: StatementSubtask[];
    examples: StatementExample[];
    notes: string;
}

/** Every box empty: a new problem. */
export function emptyStatement(): StatementParts {
    return {
        story: '',
        input: '',
        output: '',
        limits: '',
        subtaskText: '',
        subtasks: [],
        examples: [],
        notes: '',
    };
}

/* The names of the fixed Vietnamese headings of the standard format. */
const H_INPUT = 'Dữ liệu vào';
const H_OUTPUT = 'Dữ liệu ra';
const H_LIMITS = 'Ràng buộc';
const H_SUBTASK = 'Subtask';
const H_NOTES = 'Ghi chú';
const H_EXAMPLE = 'Ví dụ';
const H_EXAMPLE_INPUT = 'Input';
const H_EXAMPLE_OUTPUT = 'Output';
const H_EXAMPLE_NOTE = 'Giải thích';
const EXAMPLE_HEADING = /^Ví dụ(?: \d+)?$/;
const TABLE_HEADER = '| Subtask | Điểm | Điều kiện |';
const TABLE_RULE = '|---|---|---|';

const ATX_HEADING = /^\s{0,3}(#{1,6})\s*(.+?)\s*#*\s*$/;
/* A whole-line `**text**` is a heading while it is short; a long one is a sentence. */
const BOLD_HEADING = /^\s{0,3}\*\*(.{1,40}?)\*\*\s*:?\s*$/;
const FENCE_RUN = /^\s{0,3}(`{3,}|~{3,})/;
/* A credit or a remark on the whole statement, written under the last sample. */
const REMARK_LINE = /^(?:<\w+>|[\s*_+-])*(?:nguồn|problem credits|author|chú ý|lưu ý|ràng buộc)(?![\p{L}\p{N}])/iu;
const CREDIT_LINE = /^(?:<\w+>|[\s*_+-])*(?:nguồn|problem credits)(?![\p{L}\p{N}])/iu;
/* The heading of the box already says this. */
const NOTE_LABEL = /^\*\*giải thích:?\*\*\s*:?\s*/i;
const BR_LINE_END = /\s*(?:<\/?br\s*\/?>)+$/i;

/* Markup that cannot live inside a code fence, so such a sample stays Markdown. */
const IMAGE = /!\[|<img/i;
const HTML_TAG = /<\/?[a-zA-Z][^>]*>/;
const BOLD = /\*\*/;
const INLINE_FORMULA = /(?<!~)~(?!~)/;

const H2 = (name: string): string => `## ${name}`;
const H3 = (name: string): string => `### ${name}`;

/* ------------------------------------------------------------------ joining */

/** The boxes as one standard Markdown text, blank parts and their headings left out. */
export function joinStatement(parts: StatementParts): string {
    const blocks: string[] = [];
    const text = (heading: string, body: string): void => {
        const trimmed = trimText(body);
        if (trimmed) blocks.push(`${heading}\n\n${trimmed}`);
    };

    const story = parts.story.trim();
    if (story) blocks.push(story);
    text(H2(H_INPUT), parts.input);
    text(H2(H_OUTPUT), parts.output);
    text(H2(H_LIMITS), parts.limits);

    // Subtask: free text first, then the standard table when there are rows.
    const rows = parts.subtasks
        .filter((row) => row.points.trim() !== '' || row.condition.trim() !== '')
        .map((row, index) => `| ${index + 1} | ${tableCell(row.points)} | ${tableCell(row.condition)} |`);
    const subtask: string[] = [];
    const subtaskText = trimText(parts.subtaskText);
    if (subtaskText) subtask.push(subtaskText);
    if (rows.length > 0) {
        if (subtask.length > 0) subtask.push('');
        subtask.push(TABLE_HEADER, TABLE_RULE, ...rows);
    }
    if (subtask.length > 0) blocks.push(`${H2(H_SUBTASK)}\n\n${subtask.join('\n')}`);

    // Examples: one `## Ví dụ`, numbered headings for more.
    const examples = parts.examples.filter(
        (example) => example.input.trim() !== '' || example.output.trim() !== '' || example.note.trim() !== '',
    );
    examples.forEach((example, index) => {
        const heading = examples.length === 1 ? H2(H_EXAMPLE) : `${H2(H_EXAMPLE)} ${index + 1}`;
        const body: string[] = [];
        if (example.input.trim() !== '') body.push(`${H3(H_EXAMPLE_INPUT)}\n\n${codeBlock(example.input)}`);
        if (example.output.trim() !== '') body.push(`${H3(H_EXAMPLE_OUTPUT)}\n\n${codeBlock(example.output)}`);
        const note = trimText(example.note);
        if (note) body.push(`${H3(H_EXAMPLE_NOTE)}\n\n${note}`);
        blocks.push(`${heading}\n\n${body.join('\n\n')}`);
    });

    text(H2(H_NOTES), parts.notes);
    return blocks.join('\n\n');
}

/** A code block around sample text, with a marker the text does not already use. */
function codeBlock(text: string): string {
    const fence = fenceFor(text);
    return `${fence}\n${stripCodeEdges(text)}\n${fence}`;
}

function fenceFor(text: string): string {
    if (!text.includes('```')) return '```';
    if (!text.includes('~~~')) return '~~~';
    let length = 4;
    while (text.includes('`'.repeat(length))) length += 1;
    return '`'.repeat(length);
}

/** No blank edges. The indent of the first line stays: it sets the level of a list or a code line. */
function trimText(text: string): string {
    return text.replace(/^(?:[^\S\n]*\n)+/, '').trimEnd();
}

/** Leading blank lines and trailing whitespace go; the rest of the lines stay. */
function stripCodeEdges(text: string): string {
    const lines = text.split('\n');
    let start = 0;
    let end = lines.length;
    while (start < end && lines[start].trim() === '') start += 1;
    while (end > start && lines[end - 1].trim() === '') end -= 1;
    return lines.slice(start, end).join('\n').replace(/\s+$/, '');
}

/** One table cell: trimmed, a newline is a space, a bare `|` is escaped. */
function tableCell(text: string): string {
    return text
        .replace(/\s*\n\s*/g, ' ')
        .trim()
        .replace(/(?<!\\)\|/g, '\\|');
}

/* ----------------------------------------------------------------- scanning */

interface Heading {
    text: string;
    /** The number of `#`s; a whole-line `**bold**` heading is 0. */
    level: number;
}

interface Marker {
    run: string;
    open: boolean;
}

interface ScanLine {
    text: string;
    inside: boolean;
    marker: Marker | null;
    /** The heading of the line, when it is one and not inside a code block. */
    heading: Heading | null;
}

function headingOf(line: string): Heading | null {
    const atx = ATX_HEADING.exec(line);
    if (atx !== null) return { text: atx[2], level: atx[1].length };
    const bold = BOLD_HEADING.exec(line);
    if (bold !== null) return { text: bold[1], level: 0 };
    return null;
}

/**
 * The lines of a text with the state of the code blocks around them, so a heading
 * inside a block is never read as a heading.
 */
function* scanLines(text: string): Generator<ScanLine> {
    let marker = '';
    for (const line of text.split('\n')) {
        const run = fenceRun(line);
        if (marker !== '') {
            const closing = run !== null && run[0] === marker[0] && run.length >= marker.length;
            if (closing) marker = '';
            yield { text: line, inside: true, marker: closing ? { run, open: false } : null, heading: null };
            continue;
        }
        if (run !== null) {
            marker = run;
            yield { text: line, inside: true, marker: { run, open: true }, heading: null };
            continue;
        }
        yield { text: line, inside: false, marker: null, heading: headingOf(line) };
    }
}

function fenceRun(line: string): string | null {
    const match = FENCE_RUN.exec(line);
    return match === null ? null : match[1];
}

/* ---------------------------------------------------------------- splitting */

/* Every box a heading can open: the boxes of the statement, of one example, and
   the two names a heading may have without a box of its own. */
type Box =
    | 'story'
    | 'requirement'
    | 'input'
    | 'output'
    | 'limits'
    | 'subtask'
    | 'notes'
    | 'example'
    | 'exampleInput'
    | 'exampleOutput'
    | 'exampleNote'
    | 'explanation'
    | 'exampleOpener'
    | 'unknown';

interface Split {
    parts: StatementParts;
    /** The `**text**` lines this pass keeps as ordinary text. */
    kept: Set<string>;
    /** True when a heading or a body could not be placed. */
    broken: boolean;
}

/**
 * `null` when the text cannot be split without losing or moving something.
 * `standard: false` when the old heading names did the splitting.
 */
export function parseStatement(markdown: string): { parts: StatementParts; standard: boolean } | null {
    const text = markdown.replace(/\r\n/g, '\n');

    const standard = splitText(text, true);
    if (!standard.broken) {
        const joined = joinStatement(standard.parts);
        if (joined === text.trim() && onlyStandardHeadings(joined)) {
            return { parts: standard.parts, standard: true };
        }
    }

    const legacy = splitText(text, false);
    if (legacy.broken) return null;
    const parts = legacy.parts;
    // An example always has both of its halves.
    for (const example of parts.examples) {
        if ((example.input.trim() === '') !== (example.output.trim() === '')) return null;
    }
    if (!conserved(text, joinStatement(parts), legacy.kept)) return null;
    // The joined text has to split again into the same parts.
    const again = splitText(joinStatement(parts), true);
    if (again.broken || JSON.stringify(again.parts) !== JSON.stringify(parts)) return null;
    return { parts, standard: false };
}

/**
 * One pass over the text: every heading opens the box after it, and every other
 * line is the body of the box that is open. `standard` reads only the exact
 * headings of the standard format; the other pass reads the old heading names.
 */
function splitText(text: string, standard: boolean): Split {
    const parts = emptyStatement();
    const kept = new Set<string>();
    const filled = new Set<Box>();
    let section: Box = 'story';
    let body: string[] = [];
    let exampleSeen = false;
    let broken = false;
    const fail = (): void => {
        broken = true;
    };

    const current = (): StatementExample | null =>
        parts.examples.length === 0 ? null : parts.examples[parts.examples.length - 1];

    /** A new example, unless the one being read holds nothing yet. */
    const nextExample = (): void => {
        const example = current();
        if (example === null || example.input !== '' || example.output !== '' || example.note !== '') {
            parts.examples.push({ input: '', output: '', note: '' });
        }
    };

    /** One half of the example being read, or its note. */
    const putExample = (target: Box, lines: string[]): void => {
        const example = current();
        if (example === null) { fail(); return; }
        if (target === 'exampleNote') {
            if (example.note.trim() !== '') fail();
            else example.note = trimText(lines.join('\n'));
            return;
        }
        const body = codeBody(lines);
        if (body === null) { fail(); return; }
        const taken = target === 'exampleInput' ? example.input.trim() !== '' : example.output.trim() !== '';
        if (taken) { fail(); return; }
        if (target === 'exampleInput') example.input = body.code;
        else example.output = body.code;
        // Text after the sample is what the example says about itself, up to a
        // credit or a remark on the whole statement.
        const after = body.after.split('\n');
        const remark = after.findIndex((line) => REMARK_LINE.test(line));
        const own = trimText((remark < 0 ? after : after.slice(0, remark)).join('\n'));
        if (own !== '') {
            if (example.note.trim() !== '') fail();
            else example.note = own.replace(NOTE_LABEL, '');
        }
        if (remark >= 0) putText('notes', after.slice(remark));
    };

    /** A line the split does not read as a heading: it stays in the open box. */
    const keepAsText = (scan: ScanLine): void => {
        kept.add(scan.text.trim());
        body.push(scan.text);
    };

    /**
     * A box of the statement itself: its Markdown stays as it was written. A box
     * that a `**text**` line interrupted keeps both halves in order.
     */
    const putText = (target: Box, lines: string[]): void => {
        if (target === 'subtask') { readSubtask(parts, lines); return; }
        const chunk = trimText(lines.join('\n'));
        const merge = (box: string): string => (box.trim() === '' ? chunk : `${trimText(box)}\n\n${chunk}`);
        if (target === 'story') parts.story = merge(parts.story).trim();
        else if (target === 'input') parts.input = merge(parts.input);
        else if (target === 'output') parts.output = merge(parts.output);
        else if (target === 'limits') parts.limits = merge(parts.limits);
        else parts.notes = merge(parts.notes);
    };

    const flush = (): void => {
        const lines = body;
        body = [];
        if (section === 'story') {
            putText('story', lines);
        } else if (section === 'example') {
            // Rule 7: text of its own under an example heading cannot be placed.
            if (lines.some((line) => line.trim() !== '')) fail();
        } else if (section === 'exampleInput' || section === 'exampleOutput' || section === 'exampleNote') {
            putExample(section, lines);
        } else {
            // A credit written under the last part is about the whole statement.
            const credit = standard || section === 'notes' ? -1 : lines.findIndex((line) => CREDIT_LINE.test(line));
            putText(section, credit < 0 ? lines : lines.slice(0, credit));
            if (credit >= 0) putText('notes', lines.slice(credit));
        }
    };

    const open = (scan: ScanLine, heading: Heading): void => {
        const key = heading.text.trim();
        if (standard) {
            const target = standardName(key);
            if (target !== null) {
                if (target === 'example') parts.examples.push({ input: '', output: '', note: '' });
                section = target;
                return;
            }
            // A `**text**` line the standard format has no name for stays as text.
            keepAsText(scan);
            return;
        }

        let kind = classifyHeading(key);
        // Rule 4: an input / output heading after an example heading, or one whose
        // part is already filled, belongs to that example.
        if (kind === 'input' || kind === 'output') {
            const taken = kind === 'input' ? parts.input.trim() !== '' : parts.output.trim() !== '';
            if (exampleSeen || taken) kind = kind === 'input' ? 'exampleInput' : 'exampleOutput';
        }

        if (kind === 'exampleInput' || kind === 'exampleOutput') {
            const example = current();
            const taken = kind === 'exampleInput' ? example?.input.trim() !== '' : example?.output.trim() !== '';
            if (example === null || taken) nextExample();
            exampleSeen = true;
            section = kind;
        } else if (kind === 'exampleOpener') {
            // `## Ví dụ` followed by `### Ví dụ 1` is one example, not two.
            nextExample();
            exampleSeen = true;
            section = 'example';
        } else if (kind === 'explanation') {
            // A `## Giải thích` after two or more examples covers all of them, not
            // only the last one, so it goes to Ghi chú instead.
            const example = current();
            const coversAll = parts.examples.length >= 2 && heading.level <= 2;
            section = example !== null && example.note.trim() === '' && !coversAll ? 'exampleNote' : 'notes';
        } else if (kind === 'story') {
            if (parts.story.trim() === '') section = 'story';
            else fail();
        } else if (kind === 'requirement') {
            // The heading stays as a line inside the story box.
            if (section === 'story') body.push('**Yêu cầu:**');
            else fail();
        } else if (kind === 'unknown') {
            // Only an unknown `#` heading gives up; a `**text**` line is ordinary text.
            if (heading.level > 0) fail();
            else keepAsText(scan);
        } else {
            // Rule 10: a part of the statement that shows up twice.
            if (filled.has(kind)) fail();
            filled.add(kind);
            section = kind;
        }
    };

    for (const scan of scanLines(text)) {
        if (scan.heading === null) {
            body.push(scan.text);
            continue;
        }
        flush();
        open(scan, scan.heading);
    }
    flush();
    // Old statements often list the scores of the subtasks under "Ràng buộc".
    if (!standard && parts.subtaskText === '' && isScoreList(parts.limits)) {
        parts.subtaskText = parts.limits;
        parts.limits = '';
    }
    return { parts, kept, broken };
}

/**
 * The part of the statement a heading names. The name is lower-cased, stripped of
 * punctuation, digits and accents and of the doubled spaces old statements carry,
 * and the first rule that matches wins.
 */
function classifyHeading(text: string): Box {
    const key = headingKey(text);
    if (key === '') return 'unknown';
    const starts = (words: string[]): boolean => words.some((word) => key.startsWith(unaccent(word)));
    const has = (words: string[]): boolean => words.some((word) => key.includes(unaccent(word)));

    if (starts(['sample', 'ví dụ', 'example', 'test ví dụ', 'input mẫu', 'output mẫu'])) {
        if (has(['input', 'dữ liệu', 'vào'])) return 'exampleInput';
        if (has(['output', 'kết quả']) || key.split(' ').includes('ra')) return 'exampleOutput';
        return 'exampleOpener';
    }
    if (starts(['subtask', 'chấm điểm', 'tính điểm', 'scoring', 'thang điểm', 'phân nhóm', 'nhóm dữ liệu', 'nhóm điểm'])) {
        return 'subtask';
    }
    if (starts(['giải thích', 'explanation'])) return 'explanation';
    if (starts(['ghi chú', 'chú ý', 'chú thích', 'lưu ý', 'note'])) return 'notes';
    if (starts(['giới hạn', 'hạn chế', 'ràng buộc', 'constraint', 'điều kiện'])) return 'limits';
    if (starts(['yêu cầu'])) return 'requirement';
    if (starts(['đề bài', 'bài toán', 'nhiệm vụ', 'problem statement'])) return 'story';
    if (starts(['kết quả', 'output', 'dữ liệu ra', 'đầu ra'])) return 'output';
    if (starts(['dữ liệu', 'input', 'đầu vào'])) return 'input';
    // `### GCD.INP` names the file one example reads, `.OUT` the one it writes.
    if (key.endsWith('inp')) return 'exampleInput';
    if (key.endsWith('out')) return 'exampleOutput';
    return 'unknown';
}

/** A heading name in the form the rules compare: plain, short, one space apart. */
function headingKey(text: string): string {
    return unaccent(text.toLowerCase().replace(/[*#:_~\\`.]/g, '').replace(/\d+/g, '')).replace(/\s+/g, ' ').trim();
}

/** Vietnamese without its tone marks, so a mistyped tone still matches. */
function unaccent(text: string): string {
    return text.normalize('NFD').replace(/\p{M}/gu, '');
}

/** The box a heading line of the standard format opens, by the text after the `#`s. */
function standardName(name: string): Box | null {
    if (name === H_INPUT) return 'input';
    if (name === H_OUTPUT) return 'output';
    if (name === H_LIMITS) return 'limits';
    if (name === H_SUBTASK) return 'subtask';
    if (name === H_NOTES) return 'notes';
    if (EXAMPLE_HEADING.test(name)) return 'example';
    if (name === H_EXAMPLE_INPUT) return 'exampleInput';
    if (name === H_EXAMPLE_OUTPUT) return 'exampleOutput';
    if (name === H_EXAMPLE_NOTE) return 'exampleNote';
    return null;
}

/** The one heading line the standard format keeps as text: a requirement marker. */
const REQUIREMENT_LINE = '**Yêu cầu:**';

/** No heading of its own survives outside a code block in the text. */
function onlyStandardHeadings(text: string): boolean {
    for (const scan of scanLines(text)) {
        if (scan.heading === null) continue;
        if (scan.text.trim() === REQUIREMENT_LINE) continue;
        // A whole-line `**text**` is ordinary text, not a heading of the standard.
        if (scan.heading.level === 0) continue;
        if (standardName(scan.heading.text.trim()) === null) return false;
    }
    return true;
}

/**
 * The text of an example input or output: the leading code block is the sample, and
 * the text after it is what the example says about itself. A sample written without
 * any code is the text itself, with the `<br>` line ends taken out. Markup that
 * cannot live in a fence gives `null`.
 */
function codeBody(lines: string[]): { code: string; after: string } | null {
    const blocks: string[] = [];
    const before: string[] = [];
    const after: string[] = [];
    let inside: string[] | null = null;
    let indented: string[] | null = null;
    for (const scan of scanLines(lines.join('\n'))) {
        if (scan.marker?.open) {
            inside = [];
            indented = null;
            continue;
        }
        if (scan.marker !== null) {
            if (inside !== null) blocks.push(inside.join('\n'));
            inside = null;
            continue;
        }
        if (inside !== null) {
            inside.push(scan.text);
            continue;
        }
        // Four spaces of indent is code the way Markdown reads it.
        if (/^( {4}|\t)/.test(scan.text)) {
            if (indented === null) indented = [];
            indented.push(scan.text.replace(/^ {1,4}|^\t/, ''));
            continue;
        }
        // A blank line belongs to the block that is open.
        if (scan.text.trim() === '') {
            if (indented !== null) indented.push('');
            else if (after.length > 0) after.push('');
            continue;
        }
        keepIndented();
        (blocks.length > 0 ? after : before).push(scan.text);
    }
    // A block left open still holds its lines.
    keepIndented();
    if (inside !== null) blocks.push(inside.join('\n'));

    if (blocks.length === 0 && before.length === 0 && after.length === 0) return { code: '', after: '' };
    if (blocks.length === 0) {
        const code = stripCodeEdges(stripBrLines(before.concat(after).join('\n')));
        return hasMarkup(code) ? null : { code, after: '' };
    }
    // One sample block, nothing written before it.
    if (blocks.length !== 1 || before.length !== 0) return null;
    return { code: stripCodeEdges(blocks[0]), after: stripCodeEdges(after.join('\n')) };

    /** The indented lines are the sample only when they hold something. */
    function keepIndented(): void {
        if (indented === null) return;
        if (indented.some((line) => line.trim() !== '')) blocks.push(indented.join('\n'));
        indented = null;
    }
}

function stripBrLines(text: string): string {
    return text
        .split('\n')
        .map((line) => line.replace(BR_LINE_END, ''))
        .join('\n');
}

/** Image, HTML tag, bold, inline formula or table: keep such a sample as Markdown. */
function hasMarkup(text: string): boolean {
    return IMAGE.test(text) || HTML_TAG.test(text) || BOLD.test(text) || INLINE_FORMULA.test(text) || text.includes('|');
}

/** Every line gives the share of points of one subtask. */
function isScoreList(text: string): boolean {
    const lines = text.split('\n').filter((line) => line.trim() !== '');
    return lines.length > 0 && lines.every((line) => line.includes('%') || /subtask/i.test(line));
}

/** Subtask body: the standard table becomes rows, everything else stays as text. */
function readSubtask(parts: StatementParts, lines: string[]): void {
    const header = lines.findIndex((line) => line.trim() === TABLE_HEADER);
    const rule = header < 0 ? -1 : nextLine(lines, header + 1, isTableRule);
    if (header < 0 || rule < 0) { parts.subtaskText = trimText(lines.join('\n')); return; }
    const rows: StatementSubtask[] = [];
    const text: string[] = [];
    lines.forEach((line, index) => {
        if (index === header || index === rule) return;
        if (index > rule && /^\s*\|/.test(line)) {
            const cells = splitRow(line);
            rows.push({ points: cells[1] ?? '', condition: cells[2] ?? '' });
            return;
        }
        text.push(line);
    });
    parts.subtaskText = trimText(text.join('\n'));
    parts.subtasks = rows;
}

function nextLine(lines: string[], from: number, test: (line: string) => boolean): number {
    for (let index = from; index < lines.length; index += 1) {
        if (lines[index].trim() === '') continue;
        return test(lines[index]) ? index : -1;
    }
    return -1;
}

function isTableRule(line: string): boolean {
    return /^[\s|:-]+$/.test(line) && line.includes('-');
}

/** The cells of a table row; `\|` is one pipe, so it comes back unescaped. */
function splitRow(line: string): string[] {
    const body = line.trim().replace(/^\|/, '').replace(/\|$/, '');
    const cells: string[] = [];
    let cell = '';
    for (let index = 0; index < body.length; index += 1) {
        const char = body[index];
        if (char === '\\' && body[index + 1] === '|') {
            cell += '|';
            index += 1;
        } else if (char === '|') {
            cells.push(cell.trim());
            cell = '';
        } else {
            cell += char;
        }
    }
    cells.push(cell.trim());
    return cells;
}

/**
 * Every line with a word in it has to be in the joined text and back again, once
 * each. Only the heading lines the pass took, the fence markers and the `<br>` line
 * ends may differ.
 */
function conserved(source: string, joined: string, kept: Set<string>): boolean {
    const before = significantLines(source, kept).sort();
    const after = significantLines(joined, kept).sort();
    return (
        before.length === after.length &&
        before.every((line, index) => line === after[index]) &&
        headingsSayNothingMore(source, joined, kept)
    );
}

/* The words a heading name is made of, without accents. */
const NAME_WORDS = new Set(
    unaccent(
        'sample test input output format inputfile outputfile file tệp example examples constraint constraints note notes ' +
            'subtask subtasks scoring explanation problem statement dữ liệu vào ra nhập kết quả ví dụ mẫu yêu cầu giải thích ' +
            'chú giới hạn hạn chế ràng buộc điều kiện bổ sung ghi lưu ý đầu chấm tính thang điểm phân nhóm đề bài toán nhiệm vụ',
    ).split(' '),
);

/**
 * A heading may hold more than the name of its part (`## Subtask 1 (30%)`,
 * `### GCD.INP`). The split drops the heading, so each such word has to stand in
 * the joined text as well.
 */
function headingsSayNothingMore(source: string, joined: string, kept: Set<string>): boolean {
    const text = joined.toLowerCase();
    for (const scan of scanLines(source)) {
        if (scan.heading === null || kept.has(scan.text.trim())) continue;
        const words = stripBrLines(scan.heading.text).toLowerCase().split(/[\s*#:_~$`(),/-]+/);
        for (const word of words) {
            const bare = word.replace(/\.$/, '');
            const isName = NAME_WORDS.has(unaccent(bare).replace(/\d$/, ''));
            if (bare !== '' && !/^\d$/.test(bare) && !isName && !text.includes(bare)) return false;
        }
    }
    return true;
}

function significantLines(text: string, kept: Set<string>): string[] {
    const lines: string[] = [];
    for (const scan of scanLines(text)) {
        if (scan.text.trim() === '' || scan.marker !== null) continue;
        // A heading line goes, except the `**text**` lines kept as text.
        if (scan.heading !== null && !kept.has(scan.text.trim())) continue;
        lines.push(clean(scan.text));
    }
    return lines;
}

function clean(line: string): string {
    return line.trim().replace(BR_LINE_END, '').replace(NOTE_LABEL, '');
}
