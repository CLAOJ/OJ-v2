import { readNumbers } from './readNumbers';

export const LINE_ALGOS = ['cht', 'lichao'] as const;
export type LineAlgo = (typeof LINE_ALGOS)[number];

/** A place to rent a car: at km x, for a fee t and then p for each km. */
export interface Station { x: number; t: number; p: number }
/** y = kx + b */
export interface Line { k: number; b: number }

export type LineState = 'hidden' | 'idle' | 'compare' | 'done' | 'skip';

/** A Li Chao node over stations l to r; `line` is the index of the line it holds. */
export interface TreeNode { l: number; r: number; depth: number; line?: number; state: 'idle' | 'compare' | 'mark' }

export interface LineStep {
    text: string;
    list: string;
    states: LineState[];
    /** The x being asked, or compared at. */
    x?: number;
    /** Where two lines cross, when the step talks about it. */
    crossings: number[][];
    tree?: TreeNode[];
}

/** `n`, then n lines `x t p`; for `cht` the prices must fall. Null for anything that cannot be drawn. */
export function parseStations(algo: LineAlgo, text: string): Station[] | null {
    const [n, ...rest] = readNumbers(text) ?? [];
    if (!(n >= 2 && n <= 6) || rest.length !== 3 * n) return null;
    const stations = Array.from({ length: n }, (_, i) => ({ x: rest[3 * i], t: rest[3 * i + 1], p: rest[3 * i + 2] }));
    const fine = stations.every(({ x, t, p }, i) => {
        const before = stations[i - 1];
        return x >= 0 && x <= 20 && t >= 0 && t <= 99 && p >= 1 && p <= 20
            && (!before || (before.x < x && (algo !== 'cht' || before.p > p)));
    });
    return fine ? stations : null;
}

/** Three lines `k b`, k from 5 down to 0 and b from 0 to 20. */
export function parseThree(text: string): Line[] | null {
    const v = readNumbers(text);
    if (v?.length !== 6) return null;
    const lines = [0, 2, 4].map((i) => ({ k: v[i], b: v[i + 1] }));
    const fine = lines.every(({ k, b }, i) => k >= 0 && k <= 5 && b >= 0 && b <= 20 && (!i || lines[i - 1].k > k));
    return fine ? lines : null;
}

export const valueAt = ({ k, b }: Line, x: number) => k * x + b;
/** The x where two lines of different slopes meet. */
export const crossing = (a: Line, b: Line) => (b.b - a.b) / (a.k - b.k);
/** Is b never the lowest between a and c? Slopes fall from a to c. */
const isUseless = (a: Line, b: Line, c: Line) => (c.b - a.b) * (a.k - b.k) <= (b.b - a.b) * (a.k - c.k);

const show = (x: number) => String(Math.round(x * 100) / 100).replace('.', ',');
const formula = ({ k, b }: Line) => `y = ${k === 1 ? '' : k}x${b ? ` ${b < 0 ? '-' : '+'} ${Math.abs(b)}` : ''}`;

// shortcut: all texts are in Vietnamese only, like the lessons; translate them when lessons are.
/** What the reader learns about B while moving three lines. */
export function threeLines([a, b, c]: Line[]): { useful: boolean; text: string } {
    const [ab, ac] = [crossing(a, b), crossing(a, c)];
    const useful = !isUseless(a, b, c);
    const places = `A và C cắt nhau tại x = ${show(ac)}; A và B cắt nhau tại x = ${show(ab)}. `;
    return {
        useful,
        text: places + (useful ? `Đường B thấp nhất với x từ ${show(ab)} đến ${show(crossing(b, c))}.` : 'Đường B vô ích.'),
    };
}

/** The car rental example with the Convex Hull Trick or a Li Chao tree. The last station's line is never asked, so it is left out. */
export function lineSteps(algo: LineAlgo, stations: Station[]): { steps: LineStep[]; lines: Line[] } {
    const n = stations.length;
    const lines: Line[] = [];
    const steps: Omit<LineStep, 'states'>[] = [];
    const states: LineState[][] = [];
    const f = [0];
    const at = (line: number, x: number) => valueAt(lines[line], x);

    const step = (text: string, state: (line: number) => LineState, list: string, more: Partial<LineStep> = {}) => {
        steps.push({ text, list: `${list}f: ${f.join(', ')}`, crossings: [], ...more });
        states.push(lines.map((_, i) => state(i)));
    };
    const addLine = (i: number) => {
        const { x, t, p } = stations[i];
        lines.push({ k: p, b: f[i] + t - p * x });
    };
    const finish = `Xong: đến trạm ${n} hết ít nhất`;

    const cht = () => {
        /** The lines kept, as a deque whose front is `kept[head]`. */
        const kept: number[] = [];
        let head = 0;
        const draw = (text: string, compare: number[] = [], more?: Partial<LineStep>) => step(
            text,
            (j) => (compare.includes(j) ? 'compare' : j === kept[head] ? 'done' : kept.indexOf(j) > head ? 'idle' : 'skip'),
            `Dãy đường: ${kept.slice(head).map((j) => j + 1).join(', ') || 'rỗng'} · `,
            more,
        );
        for (let i = 0; i < n; i++) {
            const { x } = stations[i];
            if (i > 0) {
                const here = `Hỏi x = ${x} (trạm ${i + 1}): `;
                for (;;) {
                    const [now, next] = [kept[head], kept[head + 1]];
                    const value = at(now, x);
                    if (next !== undefined && at(next, x) <= value) {
                        draw(`${here}đường ${now + 1} cho ${value}, đường ${next + 1} cho ${at(next, x)}. Chuyển sang đường ${next + 1}.`, [now, next], { x });
                        head++;
                        continue;
                    }
                    f.push(value);
                    draw(next === undefined
                        ? `${here}chỉ còn đường ${now + 1}, cho ${value}. Vậy f[${i + 1}] = ${value}.`
                        : `${here}đường ${now + 1} cho ${value}, đường ${next + 1} cho ${at(next, x)}. Giữ đường ${now + 1}, f[${i + 1}] = ${value}.`,
                    next === undefined ? [] : [next], { x });
                    break;
                }
            }
            if (i === n - 1) break;
            addLine(i);
            draw(`Trạm ${i + 1} cho đường mới ${i + 1}: ${formula(lines[i])}.`, [i]);
            while (kept.length >= head + 2) {
                const [a, b] = kept.slice(-2);
                const meet = [crossing(lines[a], lines[i]), crossing(lines[a], lines[b])];
                const useless = isUseless(lines[a], lines[b], lines[i]);
                draw(
                    `Đường ${a + 1} cắt đường ${i + 1} tại x = ${show(meet[0])}; cắt đường ${b + 1} tại x = ${show(meet[1])}. ${useless ? `Đường ${b + 1} vô ích, bỏ` : `Đường ${b + 1} còn có ích, giữ lại`}.`,
                    [a, b, i],
                    { crossings: meet.map((x0) => [x0, at(a, x0)]) },
                );
                if (!useless) break;
                kept.pop();
            }
            kept.push(i);
        }
        draw(`${finish} ${f[n - 1]} đồng.`);
    };

    const lichao = () => {
        const nodes = new Map<number, TreeNode>();
        const build = (id: number, l: number, r: number, depth: number) => {
            nodes.set(id, { l, r, depth, state: 'idle' });
            if (l === r) return;
            const mid = Math.floor((l + r) / 2);
            build(2 * id, l, mid, depth + 1);
            build(2 * id + 1, mid + 1, r, depth + 1);
        };
        build(1, 0, n - 1, 0);

        /** `path` ends with the node being looked at. */
        const draw = (text: string, path: number[] = [], compare: number[] = [], best?: number, x?: number) => {
            const tree = [...nodes].map(([id, node]): TreeNode => ({ ...node, state: id === path[path.length - 1] ? 'compare' : path.includes(id) ? 'mark' : 'idle' }));
            const held = tree.map((node) => node.line);
            step(text, (j) => (j === best ? 'done' : compare.includes(j) ? 'compare' : held.includes(j) ? 'idle' : 'skip'), '', { tree, x });
        };
        const nameOf = ({ l, r }: TreeNode) => (l === r ? `Lá x = ${stations[l].x}` : `Nút x từ ${stations[l].x} đến ${stations[r].x}`);

        const ask = (i: number) => {
            const { x } = stations[i];
            const path: number[] = [];
            let best: number | undefined;
            for (let id = 1; ;) {
                const node = nodes.get(id)!;
                path.push(id);
                let text = `Hỏi x = ${x} (trạm ${i + 1}). ${nameOf(node)} `;
                if (node.line === undefined) text += 'chưa giữ đường nào.';
                else {
                    text += `giữ đường ${node.line + 1}, cho ${at(node.line, x)}.`;
                    if (best === undefined || at(node.line, x) < at(best, x)) best = node.line;
                }
                const leaf = node.l === node.r;
                // The root always holds the first line, so there is a best one by now.
                if (leaf) {
                    f.push(at(best!, x));
                    text += ` Nhỏ nhất trên đường đi: f[${i + 1}] = ${f[i]}.`;
                }
                draw(text, path, node.line === undefined ? [] : [node.line], best, x);
                if (leaf) return;
                id = 2 * id + (i <= Math.floor((node.l + node.r) / 2) ? 0 : 1);
            }
        };

        const add = (i: number) => {
            addLine(i);
            draw(`Trạm ${i + 1} cho đường mới ${i + 1}: ${formula(lines[i])}. Đưa vào từ gốc.`, [], [i]);
            const path: number[] = [];
            for (let id = 1, down = i; ;) {
                const node = nodes.get(id)!;
                path.push(id);
                if (node.line === undefined) {
                    node.line = down;
                    draw(`${nameOf(node)} chưa giữ đường nào: đường ${down + 1} ở lại đây.`, path, [down]);
                    return;
                }
                const x = stations[Math.floor((node.l + node.r) / 2)].x;
                const old = node.line;
                const where = node.l === node.r ? nameOf(node) : `${nameOf(node)}, điểm giữa x = ${x}`;
                const values = `đường ${down + 1} cho ${at(down, x)}, đường ${old + 1} cho ${at(old, x)}`;
                if (at(down, x) < at(old, x)) [node.line, down] = [down, old];
                const stay = node.line;
                const wins = (end: number) => at(down, stations[end].x) < at(stay, stations[end].x);
                const side = node.l === node.r ? undefined : wins(node.l) ? 0 : wins(node.r) ? 1 : undefined;
                draw(
                    `${where}: ${values}. Đường ${stay + 1} ở lại. Đường ${down + 1} ${side === undefined
                        ? (node.l === node.r ? 'bị bỏ.' : 'không thắng ở đầu nào, bỏ.')
                        : `thắng ở đầu ${side ? 'phải' : 'trái'}, xuống nửa ${side ? 'phải' : 'trái'}.`}`,
                    path, [stay, down], undefined, x,
                );
                if (side === undefined) return;
                id = 2 * id + side;
            }
        };

        for (let i = 0; i < n; i++) {
            if (i > 0) ask(i);
            if (i < n - 1) add(i);
        }
        draw(`${finish} ${f[n - 1]} đồng.`);
    };

    ({ cht, lichao })[algo]();
    return { lines, steps: steps.map((s, i) => ({ ...s, states: lines.map((_, j) => states[i][j] ?? 'hidden') })) };
}
