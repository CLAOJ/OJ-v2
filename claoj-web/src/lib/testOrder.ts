/** A row of the test list: C is a test, S and E open and close a subtask. */
export interface TestRow {
    id: number;
    type?: 'C' | 'S' | 'E';
}

/** What moves as a whole: a loose test, or a subtask with its start and end rows. */
export interface Block<T extends TestRow> {
    /** The id of its first row. */
    id: number;
    tests: T[];
    /** The start and the end row of a subtask. */
    subtask?: { start: T; end?: T };
}

/** The blocks of a list, or null when its subtasks are broken. */
export function toBlocks<T extends TestRow>(rows: T[]): Block<T>[] | null {
    const blocks: Block<T>[] = [];
    let open: Block<T> | null = null;
    for (const row of rows) {
        if (row.type === 'S') {
            // The next start closes a subtask without an end row, as for the judges.
            open = { id: row.id, tests: [], subtask: { start: row } };
            blocks.push(open);
        } else if (row.type === 'E') {
            if (!open?.subtask) return null;
            open.subtask.end = row;
            open = null;
        } else if (open) open.tests.push(row);
        else blocks.push({ id: row.id, tests: [row] });
    }
    return blocks.every(b => b.tests.length > 0) ? blocks : null;
}

/** The place of every row, from 1. */
export function toOrder<T extends TestRow>(blocks: Block<T>[]): { id: number; order: number }[] {
    return blocks
        .flatMap(({ subtask, tests }) => subtask ? [subtask.start, ...tests, ...(subtask.end ? [subtask.end] : [])] : tests)
        .map((row, i) => ({ id: row.id, order: i + 1 }));
}

/** The list with one item at another place; a place outside is the nearest end. */
export function move<T>(list: T[], from: number, to: number): T[] {
    const next = [...list];
    const [item] = next.splice(from, 1);
    next.splice(Math.min(Math.max(to, 0), list.length - 1), 0, item);
    return next;
}

/** The rows that are tests, without those around subtasks. */
export const onlyTests = <T extends TestRow>(rows: T[]): T[] => rows.filter(row => row.type !== 'S' && row.type !== 'E');

/** The number people know each test and each subtask by, from 1, by the id of its row. End rows have none. */
export function numbersOf(rows: TestRow[]): Map<number, number> {
    let tests = 0, subtasks = 0;
    return new Map(rows.filter(row => row.type !== 'E').map(row => [row.id, row.type === 'S' ? ++subtasks : ++tests]));
}
