export type GridState = 'idle' | 'compare' | 'mark' | 'done' | 'path';

export interface GridStep {
    text: string;
    list: string;
    /** `kc` is the distance found, absent while the cell is unreached or a wall. */
    cells: { kc?: number; state: GridState }[][];
}

/** 2 to 8 rows of 2 to 8 cells: `.` free, `#` wall, `S` a start. Null for anything else. */
export function parseGrid(text: string): string[] | null {
    const rows = text.trim().split(/\s+/);
    const width = rows[0].length;
    if (rows.length < 2 || rows.length > 8 || width < 2 || width > 8) return null;
    if (!rows.every((r) => r.length === width && /^[.#S]+$/.test(r))) return null;
    const corners = rows[0][0] + rows[rows.length - 1][width - 1];
    return hasStarts(rows) || corners === '..' ? rows : null;
}

/** With an `S` the search spreads from every one; without, it goes from the first cell to the last. */
export const hasStarts = (rows: string[]) => rows.some((r) => r.includes('S'));

/** BFS over a garden, one step for each cell taken out of the queue. */
// shortcut: the steps are in Vietnamese only, like the lessons; translate them when lessons are.
export function gridSteps(rows: string[]): GridStep[] {
    const home = hasStarts(rows) ? null : { x: rows.length - 1, y: rows[0].length - 1 };
    const cells: GridStep['cells'] = rows.map((r) => [...r].map(() => ({ state: 'idle' })));
    const before = new Map<string, { x: number; y: number }>();
    const queue: { x: number; y: number }[] = [];
    const steps: GridStep[] = [];
    const name = ({ x, y }: { x: number; y: number }) => `(${x}, ${y})`;
    const step = (text: string) => steps.push({
        text,
        list: `Hàng đợi: ${queue.map(name).join(' ') || 'rỗng'}`,
        cells: cells.map((r) => r.map((c) => ({ ...c }))),
    });

    rows.forEach((r, x) => [...r].forEach((c, y) => {
        if (home ? x + y > 0 : c !== 'S') return;
        cells[x][y] = { kc: 0, state: 'mark' };
        queue.push({ x, y });
    }));
    step(queue.length > 1
        ? `Cho cả ${queue.length} nơi xuất phát vào hàng đợi với kc = 0.`
        : `Cho ô xuất phát ${name(queue[0])} vào hàng đợi với kc = 0.`);

    while (queue.length) {
        const cell = queue.shift()!;
        const { x, y } = cell;
        const kc = cells[x][y].kc!;
        const found: string[] = [];
        for (const [dx, dy] of [[1, 0], [-1, 0], [0, 1], [0, -1]]) {
            const next = { x: x + dx, y: y + dy };
            const there = cells[next.x]?.[next.y];
            if (!there || rows[next.x][next.y] === '#' || there.kc !== undefined) continue;
            there.kc = kc + 1;
            there.state = 'mark';
            before.set(name(next), cell);
            queue.push(next);
            found.push(name(next));
        }
        cells[x][y].state = 'compare';
        step(`Lấy ô ${name(cell)} ra, kc = ${kc}. ${found.length ? `Đến ${found.join(', ')} với kc = ${kc + 1}.` : 'Không có ô kề nào mới.'}`);
        cells[x][y].state = 'done';
    }

    if (!home) {
        step('Xong: số trong mỗi ô là khoảng cách đến nơi xuất phát gần nhất.');
        return steps;
    }
    const kc = cells[home.x][home.y].kc;
    if (kc === undefined) {
        step('Hàng đợi rỗng mà chưa đến ô nhà. Không về được nhà, in ra -1.');
        return steps;
    }
    for (let at: { x: number; y: number } | undefined = home; at; at = before.get(name(at))) cells[at.x][at.y].state = 'path';
    step(`Xong: về đến nhà sau ${kc} bước. Đi ngược theo truoc từ ô nhà thì được đường đi.`);
    return steps;
}
