import { readNumbers } from './readNumbers';

export const TREE_ALGOS = ['heap', 'fenwick', 'segment', 'lca', 'trie', 'treap', 'party', 'reroot', 'inout', 'lazy', 'choose', 'crowd', 'hld', 'centroid', 'aho', 'persist'] as const;
export type TreeAlgo = (typeof TREE_ALGOS)[number];

export interface TreeInput {
    n: number;
    values: number[];
    /** The jobs or questions, one row each. */
    rows: number[][];
    edges: number[][];
    words: string[];
}

export type TreeState = 'idle' | 'compare' | 'mark' | 'done' | 'skip';
/** A circle, or a box when it has a width. */
export interface TreeNode { x: number; y: number; text: string; sub?: string; w?: number; state: TreeState }
export interface TreeEdge { from: [number, number]; to: [number, number]; text?: string; state: TreeState }
interface TreeDrawing { nodes: TreeNode[]; edges: TreeEdge[]; labels?: { x: number; y: number; text: string }[] }
export interface TreeStep extends TreeDrawing { text: string; list: string; width: number; height: number }

/** The drawings are this wide unless the tree needs less. */
const WIDTH = 352;
const COLUMN = 44;
const TOP = 28;
const LEVEL = 58;
/** The treap's "random" priorities, in the order the nodes are made: fixed, so that a drawing can be repeated. */
const PRIORITIES = [62, 90, 35, 71, 18, 84, 47, 55, 29, 76];
const MOST_SONGS = 7;

const upTo = (l: number, r: number) => Array.from({ length: Math.max(0, r - l + 1) }, (_, i) => l + i);
const lowBit = (i: number) => i & -i;

/** Reads the same input as the problem in the lesson; null when it is wrong or too big to draw. */
export function parseTree(algo: TreeAlgo, text: string): TreeInput | null {
    const input: TreeInput = { n: 0, values: [], rows: [], edges: [], words: [] };
    if (algo === 'trie') {
        const [count, ...words] = text.trim().split(/\s+/);
        const fits = words.length >= 1 && words.length <= 6 && count === String(words.length)
            && words.every((w) => /^[a-z]{1,6}$/.test(w)) && new Set(words).size === words.length;
        return fits ? { ...input, n: words.length, words } : null;
    }
    if (algo === 'aho') {
        const [count, ...words] = text.trim().split(/\s+/);
        const nodes = new Set(words.slice(0, -1).flatMap((w) => upTo(1, w.length).map((i) => w.slice(0, i))));
        const fits = words.length >= 2 && words.length <= 5 && count === String(words.length - 1) && nodes.size <= 12
            && words.every((w, i) => /^[a-z]+$/.test(w) && w.length <= (i < words.length - 1 ? 5 : 12));
        return fits ? { ...input, n: words.length - 1, words } : null;
    }
    const numbers = readNumbers(text);
    if (!numbers?.length) return null;
    if (algo === 'choose') return numbers.length === 1 && numbers[0] >= 1 && numbers[0] <= 3 ? { ...input, n: numbers[0] } : null;
    if (algo === 'crowd') {
        const [count, ...times] = numbers;
        const rows = upTo(0, count - 1).map((i) => times.slice(2 * i, 2 * i + 2));
        const fits = count >= 1 && count <= 5 && times.length === 2 * count && rows.every(([a, b]) => a >= 0 && a <= b && b <= 98);
        return fits ? { ...input, n: count, rows } : null;
    }
    if (algo === 'heap') {
        let size = 0;
        for (const x of numbers) {
            size += x ? 1 : -1;
            if (x < 0 || x > 99 || size < 0 || size > 10) return null;
        }
        return numbers.length <= 12 ? { ...input, n: numbers.length, values: numbers } : null;
    }

    let at = 0;
    /** The next `count` numbers if all are there and between low and high. */
    const take = (count: number, low: number, high: number) => {
        const all = numbers.slice(at, at + count);
        at += count;
        return all.length === count && all.every((v) => v >= low && v <= high) ? all : null;
    };
    const done = () => (at === numbers.length ? input : null);

    if (algo === 'treap') {
        const [q] = take(1, 1, 10) ?? [];
        let size = 0;
        for (let i = 0; i < (q ?? 0); i++) {
            const [kind] = take(1, 1, 4) ?? [];
            const place = kind && take(kind === 3 ? 2 : 1, kind === 1 ? 0 : 1, size);
            const song = kind === 1 ? take(1, 1, 99) : [];
            if (!place || !song || place[0] > place[place.length - 1]) return null;
            size += kind === 1 ? 1 : kind === 2 ? -1 : 0;
            if (size > MOST_SONGS) return null;
            input.rows.push([kind, ...place, ...song]);
        }
        return q ? done() : null;
    }

    if (algo === 'persist') {
        const [n, q] = [...(take(1, 1, 6) ?? []), ...(take(1, 1, 3) ?? [])];
        const points = q && take(n, -99, 99);
        if (!points) return null;
        for (let i = 0; i < q; i++) {
            const [l, r, x] = [...(take(2, 1, n) ?? []), ...(take(1, -99, 99) ?? [])];
            if (x === undefined || l > r) return null;
            input.rows.push([l, r, x]);
        }
        return at === numbers.length ? { ...input, n, values: points } : null;
    }

    const whole = algo === 'party' || algo === 'reroot' || algo === 'inout' || algo === 'centroid';
    const heavy = algo === 'hld';
    const [n] = take(1, algo === 'segment' || algo === 'lazy' || whole || heavy ? 1 : 2, algo === 'lca' ? 12 : 8) ?? [];
    const [q] = whole ? [n] : take(1, 1, algo === 'lca' ? 3 : heavy ? 4 : 6) ?? [];
    if (!n || !q) return null;
    input.n = n;
    if (algo === 'centroid') {
        const k = take(1, 1, n);
        if (!k) return null;
        input.values = k;
    }
    if (algo === 'party' || heavy) {
        const values = take(n, 1, heavy ? 99 : 9);
        if (!values) return null;
        input.values = values;
    }
    if (algo === 'lca' || whole || heavy) {
        const reached = upTo(0, n);
        for (let i = 1; i < n; i++) {
            // `inout` gives the parent of 2, 3, ... n.
            const edge = algo === 'inout' ? [i + 1, ...(take(1, 1, n) ?? [i + 1])] : take(2, 1, n);
            // Joining two vertices that already meet would close a cycle.
            if (!edge || reached[edge[0]] === reached[edge[1]]) return null;
            const [a, b] = edge.map((v) => reached[v]);
            reached.forEach((r, v) => { if (r === a) reached[v] = b; });
            input.edges.push(edge);
        }
        for (let i = 0; algo === 'lca' && i < q; i++) {
            const query = take(2, 1, n);
            if (!query) return null;
            input.rows.push(query);
        }
        if (!heavy) return done();
    }
    if (algo === 'segment') {
        const values = take(n, 0, 99);
        if (!values) return null;
        input.values = values;
    }
    for (let i = 0; i < q; i++) {
        const [kind] = take(1, 1, 2) ?? [];
        if (algo === 'lazy') {
            const [l, r] = take(2, 1, n) ?? [];
            const add = kind === 1 ? take(1, -10, 10) : [];
            if (!kind || !l || l > r || !add) return null;
            input.rows.push([kind, l, r, ...add]);
            continue;
        }
        const job = kind === 1 ? [...(take(1, 1, n) ?? []), ...(take(1, 1, 99) ?? [])] : take(2, 1, n) ?? [];
        if (!kind || job.length !== 2 || (kind === 2 && !heavy && job[0] > job[1])) return null;
        input.rows.push([kind, ...job]);
    }
    return done();
}

/** Places for a tree: leaves side by side, each parent over the middle of its children. */
function places(children: number[][], root: number, spacing: number, level: number) {
    const at: [number, number][] = [];
    let leaves = 0;
    const place = (u: number, depth: number) => {
        children[u].forEach((v) => place(v, depth + 1));
        const kids = children[u].map((v) => at[v][0]);
        at[u] = [kids.length ? (kids[0] + kids[kids.length - 1]) / 2 : (leaves++ + 0.5) * spacing, TOP + depth * level];
    };
    place(root, 0);
    return { at, width: leaves * spacing };
}

/** Every step of an algorithm, with the names used in the lesson's own code. */
// shortcut: the steps are in Vietnamese only, like the lessons; translate them when lessons are.
export function treeSteps(algo: TreeAlgo, { n, values, rows, edges: links, words }: TreeInput): TreeStep[] {
    const steps: TreeStep[] = [];
    const out: number[] = [];
    let width = WIDTH;
    const printed = () => (out.length ? `In ra: ${out.join(', ')}` : '');
    const step = (text: string, drawing: TreeDrawing, list = printed()) => { steps.push({ text, list, width: 0, height: 0, ...drawing }); };

    const heap = () => {
        const a: number[] = [];
        const removed: number[] = [];
        let [size, most] = [0, 0];
        for (const x of values) most = Math.max(most, size += x ? 1 : -1);
        const level = (i: number) => Math.floor(Math.log2(i));
        const rowY = TOP + (level(most) + 1) * LEVEL;
        const place = (i: number): [number, number] => [(WIDTH * (i - 2 ** level(i) + 0.5)) / 2 ** level(i), TOP + level(i) * LEVEL];
        const boxX = (i: number) => WIDTH / 2 + (i - (most + 1) / 2) * 35;
        /** Positions count from 1, as in the lesson. */
        const draw = (text: string, states: Record<number, TreeState> = {}) => {
            const at = upTo(1, a.length);
            const state = (i: number) => states[i] ?? 'idle';
            step(text, {
                nodes: at.flatMap((i) => [
                    { x: place(i)[0], y: place(i)[1], text: String(a[i - 1]), state: state(i) },
                    { x: boxX(i), y: rowY, w: 32, text: String(a[i - 1]), state: state(i) },
                ]),
                edges: at.slice(1).map((i) => ({ from: place(i >> 1), to: place(i), state: 'idle' })),
                labels: upTo(1, most).map((i) => ({ x: boxX(i), y: rowY + 30, text: String(i) })),
            }, removed.length ? `Lấy ra: ${removed.join(', ')}` : '');
        };
        const swap = (i: number, j: number) => { [a[i - 1], a[j - 1]] = [a[j - 1], a[i - 1]]; };
        for (const x of values) {
            if (x) {
                a.push(x);
                let i = a.length;
                draw(`Thêm ${x}: đặt vào cuối mảng, ở vị trí ${i}.`, { [i]: 'compare' });
                while (i > 1 && a[i - 1] > a[(i >> 1) - 1]) {
                    const parent = i >> 1;
                    swap(i, parent);
                    draw(`${x} lớn hơn cha là ${a[i - 1]}: đổi chỗ, ${x} lên vị trí ${parent}.`, { [parent]: 'compare', [i]: 'mark' });
                    i = parent;
                }
                if (i > 1) draw(`${x} không lớn hơn cha là ${a[(i >> 1) - 1]}: dừng.`, { [i]: 'compare', [i >> 1]: 'mark' });
                else if (a.length > 1) draw(`${x} đã lên đến gốc: dừng.`, { 1: 'compare' });
                continue;
            }
            draw(`Lấy số lớn nhất: ${a[0]} ở gốc.`, { 1: 'done' });
            removed.push(a[0]);
            const last = a.pop()!;
            if (!a.length) {
                draw('Heap không còn số nào.');
                continue;
            }
            a[0] = last;
            draw(`Đưa ${last} ở cuối mảng lên gốc.`, { 1: 'compare' });
            for (let i = 1; ;) {
                const kids = [2 * i, 2 * i + 1].filter((j) => j <= a.length);
                const big = kids.reduce((x1, y) => (a[y - 1] > a[x1 - 1] ? y : x1), kids[0]);
                if (!kids.length || a[big - 1] <= last) {
                    draw(kids.length ? `${last} không nhỏ hơn con nào: dừng.` : `${last} không có con: dừng.`, { [i]: 'compare', ...Object.fromEntries(kids.map((j) => [j, 'mark'])) });
                    break;
                }
                swap(i, big);
                draw(`${last} nhỏ hơn ${kids.length > 1 ? 'con lớn hơn' : 'con'} là ${a[i - 1]}: đổi chỗ, ${last} xuống vị trí ${big}.`, { [big]: 'compare', [i]: 'mark' });
                i = big;
            }
        }
    };

    const fenwick = () => {
        width = n * COLUMN;
        const a = Array(n + 1).fill(0);
        const tree = Array(n + 1).fill(0);
        const levels = Math.floor(Math.log2(n)) + 1;
        const rowY = TOP + levels * 50 + 4;
        const draw = (text: string, now = 0, used: number[] = []) => step(text, {
            nodes: [
                ...upTo(1, n).map((i): TreeNode => ({
                    x: (i - lowBit(i) / 2) * COLUMN, y: TOP + (levels - 1 - Math.log2(lowBit(i))) * 50, w: lowBit(i) * COLUMN - 6,
                    text: String(tree[i]), sub: `ô ${i}`, state: i === now ? 'compare' : used.includes(i) ? 'done' : 'idle',
                })),
                ...upTo(1, n).map((i): TreeNode => ({ x: (i - 0.5) * COLUMN, y: rowY, w: COLUMN - 10, text: String(a[i]), state: i <= now && i > now - lowBit(now) ? 'mark' : 'idle' })),
            ],
            edges: [],
            labels: upTo(1, n).map((i) => ({ x: (i - 0.5) * COLUMN, y: rowY + 30, text: String(i) })),
        });
        draw('Mỗi ô của cây giữ tổng của các phần tử nằm ngay dưới nó. Lúc đầu tất cả bằng 0.');
        const sum = (i: number) => {
            const start = i;
            const used: number[] = [];
            let total = 0;
            for (; i > 0; i -= lowBit(i)) {
                total += tree[i];
                const next = i - lowBit(i);
                draw(`tong(${start}): cộng ô ${i}, kq = ${total}. ${i} - ${lowBit(i)} = ${next}${next ? '' : ': dừng'}.`, i, used);
                used.push(i);
            }
            return total;
        };
        for (const [kind, x, y] of rows) {
            if (kind === 1) {
                a[x] += y;
                const used: number[] = [];
                for (let i = x; i <= n; i += lowBit(i)) {
                    tree[i] += y;
                    const next = i + lowBit(i);
                    draw(`them(${x}, ${y}): cộng ${y} vào ô ${i}. ${i} + ${lowBit(i)} = ${next}${next > n ? `, vượt quá ${n}: dừng` : ''}.`, i, used);
                    used.push(i);
                }
                continue;
            }
            const [high, low] = [sum(y), sum(x - 1)];
            out.push(high - low);
            draw(`Tổng từ ${x} đến ${y}: tong(${y}) - tong(${x - 1}) = ${high} - ${low} = ${high - low}.`);
        }
    };

    /** The nodes of a segment tree over n numbers, and a way to draw them. */
    const ranges = () => {
        width = Math.max(n, 3) * COLUMN;
        const shift = (width - n * COLUMN) / 2;
        interface Part { k: number; l: number; r: number; depth: number }
        const parts: Part[] = [];
        const split = (k: number, l: number, r: number, depth: number) => {
            parts.push({ k, l, r, depth });
            if (l === r) return;
            const middle = Math.floor((l + r) / 2);
            split(2 * k, l, middle, depth + 1);
            split(2 * k + 1, middle + 1, r, depth + 1);
        };
        split(1, 1, n, 0);
        const x = ({ l, r }: Part) => shift + ((l - 1 + r) / 2) * COLUMN;
        const y = ({ depth }: Part) => TOP + depth * 66;
        const name = ({ l, r }: Part) => (l === r ? `lá ${l}` : `nút ${l}–${r}`);
        const Name = (p: Part) => name(p).replace(/^./, (c) => c.toUpperCase());
        const part = (k: number) => parts.find((p) => p.k === k)!;
        const paint = (text: string, value: (p: Part) => string, states: Record<number, TreeState>) => step(text, {
            nodes: parts.map((p) => ({ x: x(p), y: y(p), w: (p.r - p.l + 1) * COLUMN - 6, text: value(p), sub: p.l === p.r ? String(p.l) : `${p.l}–${p.r}`, state: states[p.k] ?? 'idle' })),
            edges: parts.filter((p) => p.k > 1).map((p) => ({ from: [x(part(p.k >> 1)), y(part(p.k >> 1))], to: [x(p), y(p)], state: 'idle' })),
        });
        return { parts, part, name, Name, paint };
    };

    const segment = () => {
        const { parts, part, Name, paint } = ranges();
        const tree: number[] = [];
        const draw = (text: string, states: Record<number, TreeState> = {}) => paint(text, ({ k }) => String(tree[k] ?? ''), states);
        const join = (p: (typeof parts)[number], before = '') => {
            const [a, b] = [tree[2 * p.k], tree[2 * p.k + 1]];
            tree[p.k] = Math.max(a, b);
            draw(`${before}${Name(p)}: max(${a}, ${b}) = ${tree[p.k]}.`, { [p.k]: 'compare', [2 * p.k]: 'mark', [2 * p.k + 1]: 'mark' });
        };

        for (const p of parts) if (p.l === p.r) tree[p.k] = values[p.l - 1];
        draw('Mỗi lá giữ một phần tử. Các nút khác được ghép từ hai con, từ dưới lên.');
        const build = (k: number) => {
            const p = part(k);
            if (p.l === p.r) return;
            build(2 * k);
            build(2 * k + 1);
            join(p);
        };
        build(1);

        for (const [kind, first, second] of rows) {
            if (kind === 1) {
                let { k } = parts.find((p) => p.l === first && p.r === first)!;
                const old = tree[k];
                tree[k] += second;
                draw(`Cộng ${second} cho phần tử ${first}: đi từ gốc xuống lá ${first}, sửa thành ${old} + ${second} = ${tree[k]}.`, { [k]: 'compare' });
                for (k >>= 1; k; k >>= 1) join(part(k), 'Ghép lại. ');
                continue;
            }
            const states: Record<number, TreeState> = {};
            const found: number[] = [];
            const ask = (k: number) => {
                const p = part(k);
                const outside = second < p.l || p.r < first;
                const inside = first <= p.l && p.r <= second;
                const what = outside ? 'không giao, bỏ qua' : inside ? `nằm trọn bên trong, lấy ${tree[k]}` : 'giao một phần, hỏi cả hai con';
                draw(`Hỏi từ ${first} đến ${second}. ${Name(p)}: ${what}.`, { ...states, [k]: 'compare' });
                if (outside) states[k] = 'skip';
                else if (inside) {
                    states[k] = 'done';
                    found.push(tree[k]);
                } else {
                    ask(2 * k);
                    ask(2 * k + 1);
                }
            };
            ask(1);
            out.push(Math.max(...found));
            draw(`Lớn nhất từ ${first} đến ${second}: ${found.length > 1 ? `max(${found.join(', ')}) = ` : ''}${Math.max(...found)}.`, states);
        }
    };

    const lazy = () => {
        const { part, name, Name, paint } = ranges();
        const tree: number[] = Array(4 * n).fill(0);
        const debt: number[] = Array(4 * n).fill(0);
        const leaf = (k: number) => part(k).l === part(k).r;
        const draw = (text: string, states: Record<number, TreeState> = {}) => paint(text, ({ k }) => `${tree[k]}${debt[k] ? ` nợ ${debt[k]}` : ''}`, {
            ...Object.fromEntries(debt.map((x, k): [number, TreeState] => [k, x ? 'mark' : 'idle'])), ...states,
        });
        const add = (k: number, x: number) => {
            tree[k] += x;
            // The lesson's code also writes a debt for a leaf, but nobody ever reads it.
            if (!leaf(k)) debt[k] += x;
        };
        draw('Mỗi nút giữ số lớn nhất của đoạn. Lúc đầu mọi số bằng 0 và chưa nút nào có nợ.');
        for (const [kind, l, r, x] of rows) {
            const title = kind === 1 ? `Cộng ${x} từ ${l} đến ${r}` : `Hỏi từ ${l} đến ${r}`;
            const states: Record<number, TreeState> = {};
            const found: number[] = [];
            const visit = (k: number) => {
                const p = part(k);
                if (r < p.l || p.r < l) {
                    draw(`${title}. ${Name(p)}: không giao, bỏ qua.`, { ...states, [k]: 'compare' });
                    states[k] = 'skip';
                    return;
                }
                if (l <= p.l && p.r <= r) {
                    if (kind === 1) add(k, x);
                    else found.push(tree[k]);
                    draw(`${title}. ${Name(p)}: nằm trọn bên trong, ${kind === 2 ? `lấy ${tree[k]}` : `cộng ${x} thành ${tree[k]}${leaf(k) ? '' : debt[k] ? `, ghi nợ ${debt[k]} rồi dừng` : ', nợ cũ và nợ mới vừa hết, dừng'}`}.`, { ...states, [k]: 'compare' });
                    states[k] = 'done';
                    return;
                }
                draw(`${title}. ${Name(p)}: giao một phần, phải đi xuống hai con.`, { ...states, [k]: 'compare' });
                if (debt[k]) {
                    const owed = debt[k];
                    debt[k] = 0;
                    add(2 * k, owed);
                    add(2 * k + 1, owed);
                    draw(`Đẩy xuống: trước khi đi tiếp, ${name(p)} chuyển nợ ${owed} cho hai con rồi xóa nợ.`, { ...states, [k]: 'compare' });
                }
                visit(2 * k);
                visit(2 * k + 1);
                if (kind === 2) return;
                const [a, b] = [tree[2 * k], tree[2 * k + 1]];
                tree[k] = Math.max(a, b);
                draw(`Ghép lại. ${Name(p)}: max(${a}, ${b}) = ${tree[k]}.`, { ...states, [k]: 'compare' });
            };
            visit(1);
            if (kind === 1) continue;
            out.push(Math.max(...found));
            draw(`Lớn nhất từ ${l} đến ${r}: ${found.length > 1 ? `max(${found.join(', ')}) = ` : ''}${Math.max(...found)}.`, states);
        }
    };

    /** The tree of `links` hung from vertex 1, and its vertices level by level. */
    const hang = () => {
        const parent: number[] = Array(n + 1).fill(0);
        const depth: number[] = Array(n + 1).fill(0);
        const children: number[][] = upTo(0, n).map(() => []);
        parent[1] = 1;
        const order = [1];
        for (const u of order) {
            for (const [a, b] of links) {
                const v = a === u ? b : b === u ? a : 0;
                if (!v || v === parent[u]) continue;
                parent[v] = u;
                depth[v] = depth[u] + 1;
                children[u].push(v);
                order.push(v);
            }
        }
        return { parent, depth, children, order };
    };

    const lca = () => {
        const { parent, depth, children } = hang();
        const leaves = children.slice(1).filter((c) => !c.length).length;
        const placed = places(children, 1, Math.min(56, 380 / leaves), Math.max(34, Math.min(50, 300 / Math.max(...depth))));
        const { at } = placed;
        width = Math.max(200, placed.width);
        for (const p of at) if (p) p[0] += (width - placed.width) / 2;
        let log = 1;
        while (2 ** log < n) log++;
        const up = (u: number, count: number) => {
            for (let i = 0; i < count; i++) u = parent[u];
            return u;
        };
        /** The vertices whose edge to the parent is walked from u up to p. */
        const way = (u: number, p: number) => {
            const all: number[] = [];
            for (; u !== p; u = parent[u]) all.push(u);
            return all;
        };
        const draw = (text: string, node: Record<number, TreeState>, edge: Record<number, TreeState>, list: string) => step(text, {
            nodes: upTo(1, n).map((v) => ({ x: at[v][0], y: at[v][1], text: String(v), state: node[v] ?? 'idle' })),
            edges: upTo(2, n).map((v) => ({ from: at[parent[v]], to: at[v], state: edge[v] ?? 'idle' })),
        }, [list, printed()].filter(Boolean).join(' · '));
        const paint = (all: number[], state: TreeState) => Object.fromEntries(all.map((v) => [v, state]));

        for (const [first, second] of rows) {
            let [u, v] = [first, second];
            const show = (text: string, walked: Record<number, TreeState> = {}) => draw(
                text, u === v ? { [u]: 'done' } : { [u]: 'compare', [v]: 'mark' }, walked, `u = ${u}, sau[u] = ${depth[u]} · v = ${v}, sau[v] = ${depth[v]}`,
            );
            show(`Từ ${u} đến ${v} qua bao nhiêu cạnh? Gốc là đỉnh 1.`);
            if (depth[u] < depth[v]) {
                [u, v] = [v, u];
                show(`${v} nông hơn ${u}: đổi u và v để u là đỉnh sâu hơn.`);
            }
            for (let k = log - 1; k >= 0; k--) {
                if (depth[u] - 2 ** k < depth[v]) continue;
                const from = u;
                u = up(u, 2 ** k);
                show(`Đưa u về cùng độ sâu với v: k = ${k}, nhảy ${2 ** k} bước từ ${from} lên ${u}.`, paint(way(from, u), 'compare'));
            }
            if (u === v) show(`u và v trùng nhau: LCA là ${u}.`);
            else {
                show('u và v đã cùng độ sâu nhưng chưa trùng nhau. Xét k từ lớn xuống nhỏ.');
                for (let k = log - 1; k >= 0; k--) {
                    const [a, b] = [up(u, 2 ** k), up(v, 2 ** k)];
                    if (a === b) {
                        show(`k = ${k}: nhảy ${2 ** k} bước thì cả hai cùng đến ${a}, có thể đã quá LCA. Không nhảy.`);
                        continue;
                    }
                    const walked = { ...paint(way(u, a), 'compare'), ...paint(way(v, b), 'mark') };
                    const text = `k = ${k}: nhảy ${2 ** k} bước đến ${a} và ${b}, khác nhau. Cả hai cùng nhảy.`;
                    [u, v] = [a, b];
                    show(text, walked);
                }
                const [a, b] = [u, v];
                u = v = parent[u];
                show(`Đã xét hết k. LCA là cha chung: ${u}.`, { [a]: 'compare', [b]: 'mark' });
            }
            const count = depth[first] + depth[second] - 2 * depth[u];
            out.push(count);
            const path = [...way(first, u), ...way(second, u)];
            draw(
                `sau[${first}] + sau[${second}] - 2 × sau[${u}] = ${depth[first]} + ${depth[second]} - 2 × ${depth[u]} = ${count} cạnh.`,
                paint([...path, u], 'done'), paint(path, 'done'), `LCA của ${first} và ${second} là ${u}`,
            );
        }
    };

    const trie = () => {
        /** Every node the names will need, so that nothing moves while they are added. */
        const all = [''];
        for (const word of words) for (const i of upTo(1, word.length)) if (!all.includes(word.slice(0, i))) all.push(word.slice(0, i));
        const children = all.map((p) => all.flatMap((c, i) => (c.length === p.length + 1 && c.startsWith(p) ? [i] : [])).sort((a, b) => (all[a] < all[b] ? -1 : 1)));
        const placed = places(children, 0, 56, 54);
        width = Math.max(200, placed.width);
        const at = (i: number): [number, number] => [placed.at[i][0] + (width - placed.width) / 2, placed.at[i][1]];
        const count: Record<string, number> = {};
        const draw = (text: string, now: string, state: TreeState = 'compare') => {
            const here = all.map((p, i) => ({ p, i })).filter(({ p }) => !p || count[p]);
            const stateOf = (p: string): TreeState => (p === now ? state : now.startsWith(p) && p ? 'mark' : 'idle');
            step(text, {
                nodes: here.map(({ p, i }) => ({ x: at(i)[0], y: at(i)[1], text: p ? String(count[p]) : 'gốc', state: stateOf(p) })),
                edges: here.slice(1).map(({ p, i }) => ({ from: at(all.indexOf(p.slice(0, -1))), to: at(i), text: p[p.length - 1], state: stateOf(p) })),
            });
        };
        draw('Lúc đầu chỉ có gốc. Số trong mỗi nút sẽ là dem: có bao nhiêu tên đi qua nút đó.', '');
        for (const word of words) {
            for (const i of upTo(1, word.length)) {
                const p = word.slice(0, i);
                const fresh = !count[p];
                count[p] = (count[p] ?? 0) + 1;
                draw(`Thêm ${word}: ${fresh ? `chưa có cạnh ${p[i - 1]}, tạo nút mới với dem = 1` : `đã có cạnh ${p[i - 1]}, đi theo và tăng dem lên ${count[p]}`}.`, p);
            }
        }
        for (const word of words) {
            for (const i of upTo(1, word.length)) {
                const p = word.slice(0, i);
                const stop = count[p] === 1 || i === word.length;
                if (stop) out.push(i);
                draw(`Tìm ${word}: gõ ${p}, ${count[p] === 1 ? `chỉ còn một tên. In ra ${i}` : `còn ${count[p]} tên${stop ? ` nhưng đã gõ hết. In ra ${i}` : ', gõ tiếp'}`}.`, p, stop ? 'done' : 'compare');
                if (stop) break;
            }
        }
    };

    const treap = () => {
        interface Song { x: number; priority: number; left: Tree; right: Tree; flip: boolean }
        type Tree = Song | null;
        let made = 0;
        let forest: Tree[] = [];
        const size = (u: Tree): number => (u ? size(u.left) + 1 + size(u.right) : 0);
        const read = (u: Tree, flipped = false): number[] => {
            if (!u) return [];
            const [first, last] = flipped ? [u.right, u.left] : [u.left, u.right];
            return [...read(first, flipped !== u.flip), u.x, ...read(last, flipped !== u.flip)];
        };
        const draw = (text: string, busy: Tree[] = [], own: Tree = null) => {
            const nodes: TreeNode[] = [];
            const edges: TreeEdge[] = [];
            const trees = forest.filter((u) => u);
            const slots = trees.reduce((s, u) => s + size(u), 0) + (trees.length - 1) / 2;
            let x = (WIDTH - slots * COLUMN) / 2;
            const place = (u: Song, depth: number, mine: boolean): [number, number] => {
                const y = TOP + depth * 60;
                const left = u.left && place(u.left, depth + 1, mine);
                const here: [number, number] = [x + COLUMN / 2, y];
                x += COLUMN;
                const right = u.right && place(u.right, depth + 1, mine);
                for (const kid of [left, right]) if (kid) edges.push({ from: here, to: kid, state: 'idle' });
                nodes.push({ x: here[0], y, w: COLUMN - 6, text: String(u.x), sub: String(u.priority), state: busy.includes(u) ? 'compare' : u.flip ? 'skip' : mine ? 'mark' : 'idle' });
                return here;
            };
            for (const u of trees) {
                place(u!, 0, u === own);
                x += COLUMN / 2;
            }
            step(text, { nodes, edges }, [`Danh sách: ${forest.flatMap((u) => read(u)).join(', ') || 'rỗng'}`, printed()].filter(Boolean).join(' · '));
        };
        const flip = (u: Tree) => {
            if (!u) return;
            [u.left, u.right] = [u.right, u.left];
            // A leaf has no children to owe anything to.
            u.flip = !u.flip && !!(u.left || u.right);
        };
        const push = (u: Song) => {
            if (!u.flip) return;
            flip(u.left);
            flip(u.right);
            u.flip = false;
            draw(`Nút ${u.x} còn nợ một lần đảo: đẩy xuống các con trước khi đi tiếp.`, [u]);
        };
        const split = (u: Tree, k: number): [Tree, Tree] => {
            // The code goes on down to an empty tree here, but moves nothing.
            if (!u || k === 0) return [null, u];
            if (k === size(u)) return [u, null];
            push(u);
            const before = size(u.left);
            const why = `Tách ${k} phần tử đầu: cây con trái của ${u.x} có ${before} phần tử`;
            if (before < k) {
                draw(`${why}, ít hơn ${k}. ${u.x} thuộc phần đầu${!u.right ? '' : k > before + 1 ? ', tách tiếp cây con phải' : ', cả cây con phải thuộc phần sau'}.`, [u]);
                const [a, b] = split(u.right, k - before - 1);
                u.right = a;
                return [u, b];
            }
            draw(`${why}, không ít hơn ${k}. ${u.x} thuộc phần sau${k < before ? ', tách tiếp cây con trái' : ', cả cây con trái thuộc phần đầu'}.`, [u]);
            const [a, b] = split(u.left, k);
            u.left = b;
            return [a, u];
        };
        const merge = (a: Tree, b: Tree): Tree => {
            if (!a || !b) return a ?? b;
            const [top, side] = a.priority > b.priority ? [a, 'phải'] : [b, 'trái'];
            push(top);
            const kid = top === a ? a.right : b.left;
            draw(`Ghép ${a.x} (ưu tiên ${a.priority}) với ${b.x} (ưu tiên ${b.priority}): ${top.x} làm gốc${kid ? `, ghép tiếp với cây con ${side} của ${top.x}` : ''}.`, [a, b]);
            if (top === a) a.right = merge(a.right, b);
            else b.left = merge(a, b.left);
            return top;
        };
        const joinAll = () => {
            const [first, middle, last] = forest;
            const whole = merge(first, middle);
            forest = [whole, last];
            forest = [merge(whole, last)];
        };

        draw('Danh sách ban đầu rỗng. Số lớn trong mỗi nút là bài hát, số nhỏ là độ ưu tiên.');
        for (const [kind, l, last] of rows) {
            const root = forest[0] ?? null;
            if (kind === 1) {
                const song: Song = { x: last, priority: PRIORITIES[made++], left: null, right: null, flip: false };
                const [a, b] = split(root, l);
                forest = [a, song, b];
                draw(`Chèn ${last} vào sau vị trí ${l}: nút mới có độ ưu tiên ${song.priority}.`, [], song);
                joinAll();
                draw(`Đã chèn ${last}.`);
                continue;
            }
            const r = kind === 3 ? last : l;
            const [front, c] = split(root, r);
            forest = [front, c];
            const [a, b] = split(front, l - 1);
            forest = [a, b, c];
            const what = l === r ? `vị trí ${l}` : `đoạn từ ${l} đến ${r}`;
            draw(`Đã tách ${what} thành một cây riêng.`, [], b);
            if (kind === 2) {
                forest = [a, null, c];
                draw(`Xóa ${b!.x}: bỏ cây ở giữa.`);
            } else if (kind === 3) {
                flip(b);
                draw(`Đảo ngược: đổi hai con của gốc ${b!.x}, rồi đánh dấu các con còn nợ một lần đảo.`, [], b);
            } else {
                out.push(b!.x);
                draw(`Bài hát ở vị trí ${l} là ${b!.x}.`, [], b);
            }
            joinAll();
            draw('Ghép lại xong.');
        }
    };

    /** That tree with a box for each vertex: its number, and what `sub` says below. */
    const boxes = (sub: (v: number) => string) => {
        const hung = hang();
        const { parent, children } = hung;
        const placed = places(children, 1, 50, 62);
        const { at } = placed;
        width = Math.max(200, placed.width);
        for (const p of at) if (p) p[0] += (width - placed.width) / 2;
        const draw = (text: string, node: Record<number, TreeState>, edge = 0, list = '') => step(text, {
            nodes: upTo(1, n).map((v) => ({ x: at[v][0], y: at[v][1], w: 46, text: String(v), sub: sub(v), state: node[v] ?? 'idle' })),
            edges: upTo(2, n).map((v) => ({ from: at[parent[v]], to: at[v], state: v === edge ? 'compare' : 'idle' })),
        }, list);
        return { ...hung, draw };
    };

    const party = () => {
        const out0: number[] = Array(n + 1).fill(0);
        const with1 = [0, ...values];
        const { parent, order, draw } = boxes((v) => `${out0[v]}/${with1[v]}`);
        draw('Dưới số của mỗi người là f[u][0]/f[u][1]: không mời/mời. Lúc đầu là 0 và điểm của người đó.', {});
        for (const v of [...order].reverse()) {
            if (v === 1) continue;
            const u = parent[v];
            const best = Math.max(out0[v], with1[v]);
            const text = `Người ${v} đã tính xong, cộng vào cấp trên ${u}. Không mời ${u}: ${out0[u]} + max(${out0[v]}, ${with1[v]}) = ${out0[u] + best}. Mời ${u}: ${with1[u]} + ${out0[v]} = ${with1[u] + out0[v]}.`;
            out0[u] += best;
            with1[u] += out0[v];
            draw(text, { [v]: 'compare', [u]: 'mark' }, v);
        }
        const invited: number[] = [];
        // A boss comes before their people in `order`.
        for (const u of order) if (with1[u] > out0[u] && !(u > 1 && invited.includes(parent[u]))) invited.push(u);
        draw(`Xong: max(${out0[1]}, ${with1[1]}) = ${Math.max(out0[1], with1[1])}. Mời ${invited.sort((a, b) => a - b).join(', ')}.`, Object.fromEntries(invited.map((v) => [v, 'done'])));
    };

    const reroot = () => {
        const count: number[] = Array(n + 1).fill(1);
        const below: number[] = Array(n + 1).fill(0);
        const total: number[] = [];
        const { parent, children, order, draw } = boxes((v) => `${count[v]}/${below[v]}`);
        const known = () => `tong: ${upTo(1, n).map((v) => total[v] ?? '?').join(', ')}`;
        draw('Dưới số của mỗi thôn là so/duoi: số thôn trong cây con, và tổng khoảng cách đến các thôn đó. Lúc đầu là 1/0.', {});
        const down = order.slice(1);
        for (const v of [...down].reverse()) {
            const u = parent[v];
            const text = `Lượt 1, thôn ${v} cộng vào cha ${u}: so[${u}] = ${count[u]} + ${count[v]} = ${count[u] + count[v]}, duoi[${u}] = ${below[u]} + ${below[v]} + ${count[v]} = ${below[u] + below[v] + count[v]}.`;
            count[u] += count[v];
            below[u] += below[v] + count[v];
            draw(text, { [u]: 'compare' }, v);
        }
        total[1] = below[1];
        draw(`Lượt 2 bắt đầu từ gốc: tong[1] = duoi[1] = ${total[1]}.`, { 1: 'compare' }, 0, known());
        for (const v of down) {
            const u = parent[v];
            const nearer = [v];
            for (const w of nearer) nearer.push(...children[w]);
            total[v] = total[u] - count[v] + (n - count[v]);
            draw(
                `Dời trường từ ${u} sang ${v}: ${count[v]} thôn gần hơn 1 km, ${n - count[v]} thôn xa hơn 1 km. tong[${v}] = ${total[u]} - ${count[v]} + ${n - count[v]} = ${total[v]}.`,
                Object.fromEntries(upTo(1, n).map((w) => [w, nearer.includes(w) ? 'done' : 'mark'])), v, known(),
            );
        }
        draw('Xong: chỉ hai lượt duyệt mà mọi thôn đều có đáp án.', {}, 0, `In ra: ${total.slice(1).join(', ')}`);
    };

    const inout = () => {
        const first: number[] = [];
        const last: number[] = [];
        const next: number[] = Array(n + 1).fill(0);
        const { children, draw } = boxes((v) => `${first[v] ?? '–'}/${last[v] ?? '–'}`);
        const stack = [1];
        const stateOf = (v: number): TreeState => (v === stack[stack.length - 1] ? 'compare' : stack.includes(v) ? 'mark' : last[v] ? 'done' : 'idle');
        const show = (text: string) => draw(
            text,
            Object.fromEntries(upTo(1, n).map((v) => [v, stateOf(v)])),
            0, stack.length ? `Stack: ${stack.join(', ')} · tiep: ${stack.map((v) => next[v]).join(', ')}` : 'Stack: rỗng',
        );
        let count = 1;
        first[1] = 1;
        show('Dưới số của mỗi đỉnh là vao/ra. Đặt đỉnh 1 vào stack, vao[1] = 1.');
        while (stack.length) {
            const u = stack[stack.length - 1];
            if (next[u] < children[u].length) {
                const v = children[u][next[u]++];
                first[v] = ++count;
                stack.push(v);
                show(`Đỉnh ${u} còn con chưa đi: tăng tiep[${u}] lên ${next[u]}, đặt ${v} lên trên cùng, vao[${v}] = ${count}.`);
                continue;
            }
            last[u] = count;
            stack.pop();
            show(`Đỉnh ${u} ${children[u].length ? 'đã đi hết các con' : 'không có con'}: ra[${u}] = ${count}, lấy ${u} ra.${stack.length ? ` Quay lại đỉnh ${stack[stack.length - 1]}.` : ' Stack rỗng, dừng.'}`);
        }
    };

    /** The calls of `thu()`; a place where A would stand next to A is crossed off. */
    const choose = () => {
        const at: Record<string, [number, number]> = {};
        let columns = 0;
        const place = (s: string): number => {
            const kids = s.length === n || s.endsWith('AA') ? [] : ['A', 'B'].map((c) => place(s + c));
            const x = kids.length ? (kids[0] + kids[1]) / 2 : 26 + 50 * columns++;
            at[s] = [x, TOP + LEVEL * s.length];
            return x;
        };
        place('');
        width = 50 * columns + 2;
        const shown: string[] = [];
        const done: string[] = [];
        const draw = (text: string, s: string, bad = '') => {
            const here = bad || s;
            if (!shown.includes(here)) shown.push(here);
            const state = (v: string): TreeState => (v.endsWith('AA') ? 'skip' : v === s ? 'compare' : s.startsWith(v) ? 'mark' : done.includes(v) ? 'done' : 'idle');
            step(text, {
                nodes: shown.map((v) => ({ x: at[v][0], y: at[v][1], w: 44, text: v || 'rỗng', state: state(v) })),
                edges: shown.filter(Boolean).map((v) => ({ from: at[v.slice(0, -1)], to: at[v], state: v.endsWith('AA') ? 'skip' : s.startsWith(v) ? 'mark' : 'idle' })),
            }, `Đã in: ${done.join(', ') || 'chưa có gì'}`);
        };
        const go = (s: string) => {
            if (s.length === n) {
                done.push(s);
                draw(`s = ${s} đã đủ ${n} chữ: in ra, rồi quay về lời gọi trước.`, s);
                return;
            }
            const now = s ? `s = ${s}` : 's đang rỗng';
            for (const c of ['A', 'B']) {
                if (c === 'A' && s.endsWith('A')) {
                    draw(`${now}, thử A: hai bạn nam đứng cạnh nhau, nên bỏ qua. Thử tiếp B.`, s, s + c);
                    continue;
                }
                draw(`${now}, chọn ${c}: s thành ${s + c}. Gọi thu() để ${s.length + 1 === n ? 'in ra' : 'chọn cho vị trí tiếp theo'}.`, s + c);
                go(s + c);
                draw(`Bỏ chọn ${c}: s ${s ? `trở lại ${s}` : 'lại rỗng'}. ${c === 'A' ? 'Thử tiếp B.' : 'Đã thử cả A và B.'}`, s);
            }
        };
        draw('Gọi thu() khi s còn rỗng. Ở mỗi vị trí, thử A trước rồi đến B.', '');
        go('');
        draw(`Xong: có ${done.length} cách xếp, đúng thứ tự từ điển.`, '');
    };

    /** The guests as bars over the minutes, and the events in the order they are swept. */
    const crowd = () => {
        const events = rows.flatMap(([a, b], i) => [[a, 1, i], [b + 1, -1, i]]).sort((p, q) => p[0] - q[0] || p[1] - q[1]);
        const minutes = [...new Set(events.map(([time]) => time))];
        const x = (time: number) => 20 + (minutes.indexOf(time) * (WIDTH - 40)) / (minutes.length - 1);
        const barY = (i: number) => 42 + 40 * i;
        const rowY = barY(n) + 14;
        let [now, most] = [0, 0];
        const draw = (text: string, count: number, current = -1) => {
            const seen = events.slice(0, count);
            const state = (i: number): TreeState => (seen.some((e) => e[2] === i && e[1] < 0) ? 'done' : seen.some((e) => e[2] === i) ? 'mark' : 'idle');
            const line = current < 0 ? [] : [x(events[current][0])];
            step(text, {
                nodes: [
                    ...rows.map(([a, b], i) => ({ x: (x(a) + x(b + 1)) / 2, y: barY(i), w: x(b + 1) - x(a), text: String(i + 1), state: state(i) })),
                    ...events.map(([time, d], i) => ({ x: WIDTH / 2 + (i - n + 0.5) * 35, y: rowY, w: 33, text: d > 0 ? '+1' : '-1', sub: String(time), state: (i === current ? 'compare' : 'idle') as TreeState })),
                ],
                edges: line.map((at) => ({ from: [at, 20], to: [at, barY(n) - 18], state: 'compare' })),
                labels: minutes.map((time) => ({ x: x(time), y: 10, text: String(time) })),
            }, `dangCo = ${now} · kq = ${most}`);
        };
        draw('Mỗi thanh là một khách, kéo từ phút a đến phút b + 1. Hàng dưới là các sự kiện đã sắp xếp.', 0);
        events.forEach(([time, d, i], k) => {
            now += d;
            const more = now > most;
            most = Math.max(most, now);
            draw(
                d > 0
                    ? `Phút ${time}: khách ${i + 1} đến, dangCo = ${now}. ${more ? `Đông hơn mọi lúc trước, nên kq = ${most}.` : `Không hơn kq = ${most}.`}`
                    : `Phút ${time}: khách ${i + 1} không còn ở quán, dangCo = ${now}.`,
                k + 1, k,
            );
        });
        draw(`Xong: lúc đông nhất có ${most} khách.`, events.length);
    };

    const hld = () => {
        const { parent, depth, children, order } = hang();
        const placed = places(children, 1, 50, Math.max(...depth) > 4 ? 50 : 62);
        const { at } = placed;
        const box = 40;
        width = Math.max(200, placed.width, box * n + 4);
        for (const p of at) if (p) p[0] += (width - placed.width) / 2;
        const rowY = Math.max(...at.filter(Boolean).map((p) => p[1])) + 66;
        const cellX = (i: number) => width / 2 + (i - (n - 1) / 2) * box;

        const a = [0, ...values];
        const count: number[] = Array(n + 1).fill(1);
        const big: number[] = Array(n + 1).fill(0);
        const top: number[] = Array(n + 1).fill(0);
        const place: number[] = [];
        /** The vertices in the order of their places. */
        const line: number[] = [];
        for (const u of order.slice(1).reverse()) count[parent[u]] += count[u];
        const known = new Set<number>();
        let sub = (u: number) => String(count[u]);
        const draw = (text: string, states: Record<number, TreeState> = {}, list = '') => step(text, {
            nodes: [
                ...upTo(1, n).map((v) => ({ x: at[v][0], y: at[v][1], w: 46, text: String(v), sub: sub(v), state: states[v] ?? 'idle' })),
                ...upTo(0, n - 1).map((i): TreeNode => ({
                    x: cellX(i), y: rowY, w: box - 4, text: line[i] ? String(line[i]) : '', sub: line[i] ? String(a[line[i]]) : '', state: states[line[i]] ?? 'idle',
                })),
            ],
            edges: upTo(2, n).map((v) => ({ from: at[parent[v]], to: at[v], state: !known.has(parent[v]) ? 'idle' : big[parent[v]] === v ? 'done' : 'skip' })),
            labels: upTo(0, n - 1).map((i) => ({ x: cellX(i), y: rowY + 30, text: String(i) })),
        }, list);

        draw('Số ở dưới mỗi ngã tư là co: số đỉnh của cây con. Hàng cuối là dãy vị trí, chưa có gì.');
        for (const u of order) {
            if (!children[u].length) continue;
            // The code goes through the vertices backwards, so the last of equal children wins.
            big[u] = children[u].reduceRight((x, y) => (count[y] > count[x] ? y : x), children[u].at(-1)!);
            known.add(u);
            draw(children[u].length === 1
                ? `Đỉnh ${u} chỉ có một con là ${big[u]}: con nặng của ${u} là ${big[u]}.`
                : `Đỉnh ${u} có các con ${children[u].map((v) => `${v} (co = ${count[v]})`).join(', ')}. Con nặng là ${big[u]}.`, { [u]: 'compare', [big[u]]: 'mark' });
        }
        for (const u of order) {
            if (u !== 1 && big[parent[u]] === u) continue;
            const chain: number[] = [];
            for (let v = u; v; v = big[v]) {
                top[v] = u;
                place[v] = line.length;
                line.push(v);
                chain.push(v);
            }
            const [first, last] = [place[u], line.length - 1];
            draw(`Chuỗi có đầu là ${u}: ${chain.join(', ')}. Xếp vào ${first === last ? `vị trí ${first}` : `các vị trí ${first} đến ${last}`}.`, Object.fromEntries(chain.map((v) => [v, 'compare'])));
        }
        sub = (u) => String(a[u]);
        draw('Từ đây, số ở dưới là mức kẹt xe. Mỗi chuỗi nằm liền nhau trên dãy.');
        for (const [kind, first, second] of rows) {
            if (kind === 1) {
                a[first] = second;
                draw(`Mức kẹt xe ở ngã tư ${first} đổi thành ${second}: sửa ô ở vị trí ${place[first]}.`, { [first]: 'compare' }, printed());
                continue;
            }
            let [u, v, best] = [first, second, 0];
            const asked: number[] = [];
            const show = (text: string, now: number[]) => draw(
                text, { ...Object.fromEntries(asked.map((w) => [w, 'mark'])), ...Object.fromEntries(now.map((w) => [w, 'compare'])) },
                [`u = ${u}, v = ${v}, kq = ${best}`, printed()].filter(Boolean).join(' · '),
            );
            show(`Hỏi từ ${u} đến ${v}. ${u === v ? 'Hai đầu trùng nhau.' : top[u] === top[v] ? 'Hai đỉnh cùng chuỗi.' : `Khác chuỗi: dau[${u}] = ${top[u]}, dau[${v}] = ${top[v]}.`}`, [u, v]);
            const ask = (from: number, to: number) => {
                const part = line.slice(place[from], place[to] + 1);
                const most = Math.max(...part.map((w) => a[w]));
                return { part, most, text: `hỏi ${part.length === 1 ? `vị trí ${place[from]}` : `vị trí ${place[from]} đến ${place[to]}`} được ${most}` };
            };
            while (top[u] !== top[v]) {
                if (depth[top[u]] < depth[top[v]]) [u, v] = [v, u];
                const from = u;
                const { part, most, text } = ask(top[u], u);
                best = Math.max(best, most);
                u = parent[top[u]];
                show(`Đầu chuỗi ${top[from]} ${depth[top[from]] > depth[top[v]] ? 'sâu hơn' : 'sâu bằng'} đầu chuỗi ${top[v]}: ${text}, rồi nhảy từ ${top[from]} lên cha là ${u}.`, part);
                asked.push(...part);
            }
            if (place[u] > place[v]) [u, v] = [v, u];
            const { part, most, text } = ask(u, v);
            // The code prints this maximum without putting it back in kq.
            const answer = Math.max(best, most);
            out.push(answer);
            show(`${u === v ? `Cả hai cùng ở đỉnh ${u}` : `${u} và ${v} cùng chuỗi`}: ${text}. LCA là ${u}. In ra max(${best}, ${most}) = ${answer}.`, part);
        }
    };

    const centroid = () => {
        const [k] = values;
        const note: string[] = Array(n + 1).fill('');
        const near = upTo(0, n).map((u) => links.flatMap(([x, y]) => (x === u ? [y] : y === u ? [x] : [])));
        const { parent, children } = hang();
        const placed = places(children, 1, 50, 62);
        const { at } = placed;
        width = Math.max(200, placed.width);
        for (const p of at) if (p) p[0] += (width - placed.width) / 2;
        const gone: number[] = [];
        let pairs = 0;
        const draw = (text: string, states: Record<number, TreeState>, list = '') => step(text, {
            nodes: upTo(1, n).map((v) => ({ x: at[v][0], y: at[v][1], w: 46, text: String(v), sub: note[v], state: states[v] ?? (gone.includes(v) ? 'skip' : 'idle') })),
            edges: upTo(2, n).map((v) => ({ from: at[parent[v]], to: at[v], state: gone.includes(v) || gone.includes(parent[v]) ? 'skip' : 'idle' })),
        }, list || `kq = ${pairs}${gone.length ? ` · Đã bỏ: ${gone.join(', ')}` : ''}`);
        const paint = (all: number[], state: TreeState) => Object.fromEntries(all.map((v) => [v, state]));

        /** The part that u is in, nearest first, with the way to each vertex. */
        const walk = (u: number, start: number) => {
            const all = [{ v: u, from: 0, far: start }];
            for (const { v, from, far } of all) for (const w of near[v]) if (w !== from && !gone.includes(w)) all.push({ v: w, from: v, far: far + 1 });
            return all;
        };
        const close = (all: { far: number }[]) => all.reduce((sum, x, i) => sum + all.slice(i + 1).filter((y) => x.far + y.far <= k).length, 0);

        const jobs = [{ start: 1, level: 1 }];
        while (jobs.length) {
            const { start, level } = jobs.pop()!;
            const part = walk(start, 0);
            const count: Record<number, number> = Object.fromEntries(part.map(({ v }) => [v, 1]));
            const [half, whole] = [part.length / 2, part.map(({ v }) => v)];
            for (const { v, from } of [...part].reverse()) if (from) count[from] += count[v];
            // The first one from the back that holds half of the part, as in the code.
            const c = [...whole].reverse().find((v) => count[v] >= half)!;
            // Cutting one edge into two equal parts leaves both of its ends as centroids.
            const other = count[c] * 2 === part.length ? part.find(({ v }) => v === c)!.from : 0;
            for (const v of whole) note[v] = `${count[v]}`;
            draw(part.length === 1
                ? `Phần này chỉ có đỉnh ${c}, nên trọng tâm là ${c}.`
                : `Phần đang xét có ${part.length} đỉnh, số ở dưới là co. Trọng tâm là ${c}: bỏ ${c} thì mỗi phần không quá ${Math.floor(half)} đỉnh.${other ? ` Đỉnh ${other} cũng là trọng tâm, nhưng chương trình gặp ${c} trước.` : ''}`, { ...paint(whole, 'mark'), [c]: 'compare' });
            const from = walk(c, 0);
            for (const { v, far } of from) note[v] = `${far}`;
            const all = close(from);
            pairs += all;
            if (part.length > 1) draw(`Số ở dưới là khoảng cách đến ${c}. Có ${all} cặp có tổng không quá ${k}: kq = ${pairs - all} + ${all} = ${pairs}.`, { ...paint(whole, 'mark'), [c]: 'compare' });
            gone.push(c);
            note[c] = `tầng ${level}`;
            const arms = near[c].filter((v) => !gone.includes(v));
            for (const v of arms) {
                const arm = walk(v, 1);
                const wrong = close(arm);
                pairs -= wrong;
                draw(`Bỏ ${c}. Nhánh ${v} có ${wrong} cặp cùng nhánh bị đếm nhầm: kq = ${pairs + wrong} - ${wrong} = ${pairs}.`, { ...paint(arm.map((x) => x.v), 'done'), [c]: 'compare' });
                jobs.push({ start: v, level: level + 1 });
            }
        }
        out.push(pairs);
        draw(`Xong: có ${pairs} cặp nhà cách nhau không quá ${k} con đường.`, {}, printed());
    };

    const aho = () => {
        const text = words[words.length - 1];
        /** The start of a word that each node stands for, in the order the code makes them. */
        const all = [''];
        const banned = words.slice(0, -1);
        for (const word of banned) for (const i of upTo(1, word.length)) if (!all.includes(word.slice(0, i))) all.push(word.slice(0, i));
        const children = all.map((p) => all.flatMap((c, i) => (c.length === p.length + 1 && c.startsWith(p) ? [i] : [])).sort((x, y) => (all[x] < all[y] ? -1 : 1)));
        const placed = places(children, 0, 56, 62);
        width = Math.max(200, placed.width);
        const at = all.map((_, i): [number, number] => [placed.at[i][0] + (width - placed.width) / 2, placed.at[i][1]]);
        const parent = all.map((p) => all.indexOf(p.slice(0, -1)));
        const back: number[] = [0];
        const danger = all.map((p) => banned.includes(p));
        /** Where a letter leads from node u: down a branch, or as far as the longest end that is in the trie. */
        const go = (u: number, c: string) => {
            for (let s = all[u] + c; ; s = s.slice(1)) if (all.includes(s)) return all.indexOf(s);
        };
        const name = (u: number) => (u ? `${u} (${all[u]})` : '0 (gốc)');
        const draw = (said: string, now: number, list: string, link = false) => step(said, {
            nodes: all.map((_, i) => ({
                x: at[i][0], y: at[i][1], w: 46, text: String(i), sub: i ? (back[i] === undefined ? '' : `→ ${back[i]}`) : 'gốc',
                state: i === now ? (danger[i] ? 'compare' : 'mark') : link && i === back[now] ? 'done' : danger[i] ? 'compare' : 'idle',
            })),
            edges: [
                ...all.slice(1).map((p, i): TreeEdge => ({ from: at[parent[i + 1]], to: at[i + 1], text: p[p.length - 1], state: i + 1 === now ? 'mark' : 'idle' })),
                ...(link ? [{ from: at[now], to: at[back[now]], state: 'done' as const }] : []),
            ],
        }, list);
        draw('Trie của các từ cấm. Nút kết thúc một từ là nút nguy hiểm. Giờ tính lui theo thứ tự BFS. Nếu lui của một nút là nút nguy hiểm thì nút đó cũng nguy hiểm.', -1, '');
        const queue = [...children[0]].sort((x, y) => (all[x] < all[y] ? -1 : 1));
        for (const v of queue) {
            const [u, c] = [parent[v], all[v].at(-1)!];
            back[v] = u ? go(back[u], c) : 0;
            queue.push(...children[v]);
            const why = u ? `lui[${v}] = con[lui[${u}]][${c}] = con[${back[u]}][${c}] = ${back[v]}` : `lui[${v}] = 0`;
            const spread = danger[back[v]] && !danger[v];
            danger[v] ||= danger[back[v]];
            draw(`Nút ${name(v)}${u ? '' : ' là con của gốc'}: ${why}.${spread ? ` Nút ${back[v]} nguy hiểm nên nút ${v} cũng vậy.` : ''}`, v, `Hàng đợi: ${queue.slice(queue.indexOf(v) + 1).join(', ') || 'rỗng'}`, true);
        }
        let [u, stars, seen] = [0, 0, ''];
        const read = () => `Bài viết: ${seen}${text.slice(seen.length)} · kq = ${stars}`;
        draw('Đọc bài viết, bắt đầu từ gốc.', 0, read());
        for (const c of text) {
            const v = go(u, c);
            const move = `Đọc ${c}: con[${u}][${c}] = ${v}`;
            seen += danger[v] ? '*' : c;
            if (danger[v]) stars++;
            draw(danger[v] ? `${move}, nút nguy hiểm. Thay chữ này bằng *, kq = ${stars}, rồi về gốc.` : `${move}${v ? `, đang khớp ${all[v]}` : ', chưa khớp gì'}.`, v, read());
            u = danger[v] ? 0 : v;
        }
        out.push(stars);
        draw(`Xong: phải thay ít nhất ${stars} chữ cái, được ${seen}.`, -1, printed());
    };

    const persist = () => {
        interface Made { left: number; right: number; count: number; version: number; depth: number; from: number; to: number }
        const b = [...values].sort((x, y) => x - y);
        // Node 0 is the empty tree. It is its own child and is not drawn.
        const tree: Made[] = [{ left: 0, right: 0, count: 0, version: 0, depth: 0, from: 0, to: 0 }];
        const roots = [0];
        const [column, level, half] = [56, 84, 20];
        width = Math.max(200, n * column);
        const x = (version: number) => (width - n * column) / 2 + (version - 0.5) * column;
        const y = (depth: number) => TOP + 16 + depth * level;
        const span = (from: number, to: number) => (from === to ? String(from) : `${from}-${to}`);
        const places = (from: number, to: number) => (from === to ? `vị trí ${from}` : `vị trí ${from} đến ${to}`);
        const list = () => [`b: ${b.join(' ')}`, printed()].filter(Boolean).join(' · ');
        const draw = (text: string, state: (node: number) => TreeState) => step(text, {
            nodes: tree.slice(1).map(({ version, depth, from, to, count }, i) => ({ x: x(version), y: y(depth), w: 44, text: span(from, to), sub: String(count), state: state(i + 1) })),
            // An edge leaves from the left or the right of the bottom, as both children may be in older columns.
            edges: tree.slice(1).flatMap(({ left, right, version, depth }, i) => [left, right].flatMap((child, side): TreeEdge[] => (child ? [{
                from: [x(version) + (side ? 10 : -10), y(depth) + half],
                to: [x(tree[child].version), y(depth + 1) - half],
                state: [state(i + 1), state(child)].includes('skip') ? 'skip' : state(i + 1) === 'done' && ['done', 'mark'].includes(state(child)) ? state(child) : 'idle',
            }] : []))),
            labels: roots.slice(1).map((_, i) => ({ x: x(i + 1), y: 12, text: `goc[${i + 1}]` })),
        }, list());

        const add = (old: number, from: number, to: number, place: number, version: number, depth: number): number => {
            const made = tree.length;
            tree.push({ ...tree[old], count: tree[old].count + 1, version, depth, from, to });
            if (from < to) {
                const middle = Math.floor((from + to) / 2);
                if (place <= middle) tree[made].left = add(tree[old].left, from, middle, place, version, depth + 1);
                else tree[made].right = add(tree[old].right, middle + 1, to, place, version, depth + 1);
            }
            return made;
        };
        values.forEach((value, i) => {
            const first = tree.length;
            const place = b.indexOf(value);
            roots.push(add(roots[i], 0, n - 1, place, i + 1, 0));
            const reused = new Set(tree.slice(first).flatMap(({ left, right }) => [left, right]).filter((c) => c && c < first));
            const fresh = tree.length - first;
            const shared = reused.size ? ` Nối sang ${reused.size} nút cũ thay vì chép lại.` : i ? ' Lần này không có nhánh cũ nào để nối sang.' : ' Cây rỗng không được vẽ.';
            draw(`Phiên bản ${i + 1}: thêm điểm ${value}, ở vị trí ${place} trong b. Tạo ${fresh} nút mới trên đường từ gốc xuống lá.${shared}`, (v) => (v >= first ? 'done' : reused.has(v) ? 'mark' : 'idle'));
        });

        for (const [l, r, most] of rows) {
            const k = b.filter((value) => value <= most).length;
            let [u, v, from, to, kq] = [roots[l - 1], roots[r], 0, n - 1, 0];
            const before = l > 1 ? `goc[${l - 1}]` : 'cây rỗng';
            const seen = new Set<number>();
            const visit = (node: number) => { if (node && !seen.has(node)) { seen.add(node); visit(tree[node].left); visit(tree[node].right); } };
            visit(u);
            visit(v);
            /** The empty tree has no node to colour, so say it. */
            const empty = () => (u && v ? '' : u || v ? (l === 1 ? '' : ` Phía ${u ? `goc[${r}]` : before} giờ là cây rỗng.`) : ' Cả hai phía đều là cây rỗng.');
            const taken = new Set<number>();
            const look = (text: string, now = [u, v]) => draw(text, (node) => (taken.has(node) ? 'done' : now.includes(node) ? 'compare' : seen.has(node) ? 'idle' : 'skip'));
            look(`Hỏi các bạn từ ${l} đến ${r}, không quá ${most} điểm: ${k ? `cần đếm ${places(0, k - 1)}. Đi xuống cùng lúc từ goc[${r}] và ${before}` : 'trong b không có điểm nào như vậy'}.`);
            const take = (a: number, c: number, text: string) => {
                const gain = tree[c].count - tree[a].count;
                kq += gain;
                [a, c].filter(Boolean).forEach((node) => taken.add(node));
                look(`${text}: ${tree[c].count} - ${tree[a].count} = ${gain}, kq = ${kq}.`);
            };
            while (k > from) {
                if (k > to) {
                    take(u, v, `Cần cả ${places(from, to)}`);
                    break;
                }
                const middle = Math.floor((from + to) / 2);
                if (k <= middle) {
                    [u, v, to] = [tree[u].left, tree[v].left, middle];
                    look(`Chỉ cần nhánh trái: cả hai cùng sang trái, ${places(from, to)}.${empty()}`);
                } else {
                    take(tree[u].left, tree[v].left, `Lấy cả nhánh trái, ${places(from, middle)}`);
                    [u, v, from] = [tree[u].right, tree[v].right, middle + 1];
                    if (k > from) look(`Còn thiếu ${places(from, k - 1)}: cả hai cùng sang phải, ${places(from, to)}.${empty()}`);
                }
            }
            out.push(kq);
            look(`Trả lời: ${kq} bạn.`, []);
        }
    };

    ({ heap, fenwick, segment, lca, trie, treap, party, reroot, inout, lazy, choose, crowd, hld, centroid, aho, persist })[algo]();
    // One size for all steps, so that the page does not jump.
    const height = Math.max(...steps.flatMap((s) => [...s.nodes.map((v) => v.y + 26), ...(s.labels ?? []).map((l) => l.y + 10)]), 54);
    return steps.map((s) => ({ ...s, width, height }));
}
