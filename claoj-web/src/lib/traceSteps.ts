export const HOLDER_KINDS = ['vector', 'stack', 'queue', 'deque', 'priority_queue', 'set', 'map', 'list', 'dict', 'heapq'] as const;
export type HolderKind = (typeof HOLDER_KINDS)[number];
/** The ones read by position: numbered cells, and maybe several rows. */
export const isIndexed = (kind: HolderKind) => kind === 'vector' || kind === 'list';

/** A container of the program. */
export interface Holder {
    kind: HolderKind;
    name: string;
    /** One row, or more for a table. Queues list the next one out first, a stack lists it last. */
    rows: string[][];
    /** The row and column being looked at. */
    now?: [number, number];
}

export interface TraceStep {
    /** From 1, or 0 before the first line runs. */
    line: number;
    vars: { name: string; value: string; changed: boolean }[];
    holders: Holder[];
    /** Everything printed so far. */
    out: string;
    text: string;
}

export interface Trace {
    source: string;
    steps: TraceStep[];
}

const isText = (x: unknown): x is string => typeof x === 'string';

function readHolder(x: unknown): Holder | null {
    const { kind, name, rows, now } = (x ?? {}) as Partial<Holder>;
    if (!HOLDER_KINDS.includes(kind!) || !isText(name) || !Array.isArray(rows)) return null;
    if (rows.length < 1 || rows.length > (isIndexed(kind!) ? 8 : 1)) return null;
    if (!rows.every((r) => Array.isArray(r) && r.length <= 12 && r.every(isText))) return null;
    if (now === undefined) return { kind: kind!, name, rows };
    if (!Array.isArray(now) || !isText(rows[now[0]]?.[now[1]])) return null;
    return { kind: kind!, name, rows, now };
}

/**
 * Reads a program and the steps of one run of it: the program, a line `===`, then one JSON array
 * per step, `[line, {name: value}, [container], printed, text]`. Null when any part is wrong.
 */
export function parseTrace(text: string): Trace | null {
    const [, source, data] = /^([^]*?)\n===\n([^]+)$/.exec(text) ?? [];
    if (!source?.trim()) return null;
    const lines = source.split('\n').length;
    const rows = data.trim().split('\n');
    if (lines > 40 || rows.length < 2 || rows.length > 80) return null;

    const steps: TraceStep[] = [];
    for (const row of rows) {
        let step: unknown;
        try {
            step = JSON.parse(row);
        } catch {
            return null;
        }
        if (!Array.isArray(step)) return null;
        const [line, vars, holders, printed, note] = step;
        if (!Number.isInteger(line) || line < 0 || line > lines) return null;
        if (!vars || typeof vars !== 'object' || Array.isArray(vars) || !Array.isArray(holders) || holders.length > 2) return null;
        const entries = Object.entries(vars);
        if (entries.length > 8 || !entries.every(([, value]) => isText(value))) return null;
        if (!isText(printed) || !isText(note) || !note) return null;
        const read = holders.map(readHolder);
        if (read.includes(null)) return null;

        const before = steps.at(-1);
        steps.push({
            line,
            vars: (entries as [string, string][]).map(([name, value]) => ({
                name,
                value,
                changed: !!before && before.vars.find((v) => v.name === name)?.value !== value,
            })),
            holders: read as Holder[],
            out: (before?.out ?? '') + printed,
            text: note,
        });
    }
    return { source, steps };
}
