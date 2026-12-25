export const GRAPH_ALGOS = ['dfs', 'stack', 'bfs', 'dijkstra', 'bellman', 'topo', 'kruskal', 'dsu'] as const;
export type GraphAlgo = (typeof GRAPH_ALGOS)[number];

/** `rows` are the lines after the first: edges `u v` or `u v w`, or DSU events `1 u v` and `2 u`. */
export interface GraphInput { n: number; rows: number[][] }

export type GraphState = 'idle' | 'compare' | 'mark' | 'done' | 'skip';

export interface GraphStep {
    text: string;
    /** The queue, stack or order at this moment. */
    list?: string;
    /** Vertex i + 1 is nodes[i]; its label (distance, in-degree, size) stands at lx, ly. */
    nodes: { x: number; y: number; lx: number; ly: number; state: GraphState; label?: string }[];
    edges: { from: number; to: number; label?: string; state: GraphState }[];
}

export const GRAPH_WIDTH = 360;
export const GRAPH_HEIGHT = 270;

export const DIRECTED: readonly GraphAlgo[] = ['topo', 'bellman', 'dsu'];
export const HAS_START: readonly GraphAlgo[] = ['dfs', 'stack', 'bfs', 'dijkstra', 'bellman'];
const LOWEST_WEIGHT: Partial<Record<GraphAlgo, number>> = { dijkstra: 1, kruskal: 1, bellman: -99 };

/** Reads the same input a problem would give, so a sample can be pasted; null when it cannot be drawn. */
export function parseGraphInput(algo: GraphAlgo, text: string): GraphInput | null {
    const words = text.split(/\s+/).filter(Boolean);
    if (words.length < 2 || !words.every((w) => /^-?\d{1,3}$/.test(w))) return null;
    const [n, m, ...rest] = words.map(Number);
    if (n < 2 || n > 8 || m < 1 || m > 14) return null;
    const lowest = LOWEST_WEIGHT[algo];
    const rows: number[][] = [];
    const seen = new Set<string>();
    let at = 0;
    for (let i = 0; i < m; i++) {
        const size = algo === 'dsu' ? (rest[at] === 1 ? 3 : 2) : lowest === undefined ? 2 : 3;
        const row = rest.slice(at, at + size);
        at += size;
        if (row.length < size) return null;
        const vertices = algo === 'dsu' ? row.slice(1) : row.slice(0, 2);
        if (vertices.some((v) => v < 1 || v > n)) return null;
        if (algo === 'dsu') {
            if (row[0] !== 1 && row[0] !== 2) return null;
        } else {
            const key = (DIRECTED.includes(algo) ? vertices : [...vertices].sort()).join();
            if (vertices[0] === vertices[1] || seen.has(key)) return null;
            seen.add(key);
            if (lowest !== undefined && (row[2] < lowest || row[2] > 99)) return null;
        }
        rows.push(row);
    }
    return at === rest.length ? { n, rows } : null;
}

type Place = Pick<GraphStep['nodes'][number], 'x' | 'y' | 'lx' | 'ly'>;

/** Vertices on an ellipse, 1 at the left: no edge can then run through a third vertex. */
function ellipse(n: number): Place[] {
    return Array.from({ length: n }, (_, i) => {
        const angle = Math.PI + (2 * Math.PI * i) / n;
        const [cos, sin] = [Math.cos(angle), Math.sin(angle)];
        const at = (rx: number, ry: number) => [Math.round(GRAPH_WIDTH / 2 + rx * cos), Math.round(GRAPH_HEIGHT / 2 + ry * sin)];
        const [x, y] = at(130, 88);
        const [lx, ly] = at(164, 121);
        return { x, y, lx, ly };
    });
}

/** Every DSU tree side by side, each parent over the middle of its children. */
function forest(up: number[]): Place[] {
    const n = up.length - 1;
    const column: number[] = [];
    const depth: number[] = [];
    let leaves = 0;
    const put = (u: number, level: number) => {
        depth[u] = level;
        const children = up.flatMap((p, v) => (v > 0 && v !== u && p === u ? [v] : []));
        children.forEach((v) => put(v, level + 1));
        column[u] = children.length ? (column[children[0]] + column[children[children.length - 1]]) / 2 : leaves++;
    };
    for (let u = 1; u <= n; u++) if (up[u] === u) put(u, 0);
    return Array.from({ length: n }, (_, i) => {
        const x = Math.round(((column[i + 1] + 0.5) * GRAPH_WIDTH) / leaves);
        const y = 52 + 62 * depth[i + 1];
        return { x, y, lx: x, ly: y - 31 };
    });
}

/** For each line `x1 y1 x2 y2`, the point on it for its label: far from the other lines and labels. */
export function labelPlaces(lines: number[][]): [number, number][] {
    const placed: [number, number][] = [];
    lines.forEach(([x1, y1, x2, y2], i) => {
        const length = Math.hypot(x2 - x1, y2 - y1);
        let best = -Infinity;
        for (let t = 0.5; t >= 0; t -= 0.05) {
            for (const at of [t, 1 - t]) {
                // Clear of both vertices, but the middle is always allowed.
                if (t < 0.5 && t * length < 16) continue;
                const [x, y] = [x1 + (x2 - x1) * at, y1 + (y2 - y1) * at];
                const gaps = [
                    ...lines.flatMap(([a, b, c, d], j) => {
                        if (j === i) return [];
                        const along = Math.max(0, Math.min(1, ((x - a) * (c - a) + (y - b) * (d - b)) / ((c - a) ** 2 + (d - b) ** 2)));
                        return [Math.hypot(x - a - along * (c - a), y - b - along * (d - b))];
                    }),
                    ...placed.map(([a, b]) => Math.hypot(x - a, y - b) - 10),
                ];
                // 18 is clear enough; after that, the nearer the middle the better.
                const score = Math.min(18, ...gaps) - 4 * (0.5 - t);
                if (score > best) {
                    best = score;
                    placed[i] = [x, y];
                }
            }
        }
    });
    return placed;
}

const show = (x: number) => (x === Infinity ? '∞' : String(x));
const join = (xs: (number | string)[]) => (xs.length ? xs.join(', ') : 'rỗng');

/** Every step of an algorithm, written the way the lesson's own code does it. */
// shortcut: the steps are in Vietnamese only, like the lessons; translate them when lessons are.
export function graphSteps(algo: GraphAlgo, { n, rows }: GraphInput, start: number): GraphStep[] {
    const steps: GraphStep[] = [];
    const vertices = Array.from({ length: n }, (_, i) => i + 1);
    const circle = ellipse(n);
    const state: GraphState[] = Array(n + 1).fill('idle');
    const edgeState: GraphState[] = rows.map(() => 'idle');
    let label: (v: number) => string | undefined = () => undefined;
    let list: () => string | undefined = () => undefined;

    /** Records a step; `edge` is the row being looked at. */
    const step = (text: string, edge = -1) => {
        steps.push({
            text,
            list: list(),
            nodes: vertices.map((v) => ({ ...circle[v - 1], state: state[v], label: label(v) })),
            edges: rows.map(([from, to, w], i) => ({
                from, to, label: w === undefined ? undefined : String(w), state: i === edge ? 'compare' : edgeState[i],
            })),
        });
    };

    /** near[u] is u's adjacency list in input order; e is the row the edge came from. */
    const near: { v: number; w: number; e: number }[][] = vertices.concat(0).map(() => []);
    if (algo !== 'dsu') {
        rows.forEach(([u, v, w], e) => {
            near[u].push({ v, w, e });
            if (!DIRECTED.includes(algo)) near[v].push({ v: u, w, e });
        });
    }
    const unreached = () => {
        const left = vertices.filter((v) => state[v] === 'idle');
        return left.length ? ` Không đến được: ${left.join(', ')}.` : '';
    };

    const dfs = () => {
        const order: number[] = [];
        list = () => `Thứ tự thăm: ${join(order)}`;
        step(`Bắt đầu từ đỉnh ${start}. Chưa đỉnh nào được thăm.`);
        const visit = (u: number) => {
            state[u] = 'compare';
            order.push(u);
            step(`Thăm đỉnh ${u}.`);
            for (const { v, e } of near[u]) {
                if (state[v] !== 'idle') {
                    step(`Từ ${u} nhìn sang ${v}: đã thăm, bỏ qua.`, e);
                    continue;
                }
                step(`Từ ${u} nhìn sang ${v}: chưa thăm, đi tiếp.`, e);
                edgeState[e] = 'done';
                state[u] = 'mark';
                visit(v);
                state[v] = 'done';
                state[u] = 'compare';
                step(`Đỉnh ${v} hết đường, quay lại đỉnh ${u}.`, e);
            }
        };
        visit(start);
        state[start] = 'done';
        step(`Xong: đỉnh ${start} cũng hết đường.${unreached()}`);
    };

    const search = () => {
        const queue = algo === 'bfs';
        const name = queue ? 'hàng đợi' : 'ngăn xếp';
        const waiting = [start];
        const far: number[] = Array(n + 1).fill(Infinity);
        let count = 0;
        list = () => (queue ? `Hàng đợi: ${join(waiting)}` : `Ngăn xếp: ${join(waiting)} · dem = ${count}`);
        if (queue) label = (v) => show(far[v]);
        far[start] = 0;
        state[start] = 'mark';
        step(`Đánh dấu đỉnh ${start}, cho vào ${name}.`);
        while (waiting.length) {
            const u = (queue ? waiting.shift() : waiting.pop())!;
            state[u] = 'compare';
            count++;
            step(queue ? `Lấy đỉnh ${u} ở đầu hàng đợi ra.` : `Lấy đỉnh ${u}, đỉnh được thêm vào sau cùng, ra khỏi ngăn xếp.`);
            for (const { v, e } of near[u]) {
                if (state[v] !== 'idle') {
                    step(`Đỉnh ${v} đã đánh dấu: bỏ qua.`, e);
                    continue;
                }
                state[v] = 'mark';
                far[v] = far[u] + 1;
                waiting.push(v);
                step(`Đỉnh ${v} chưa đánh dấu: đánh dấu, cho vào ${name}.`, e);
                edgeState[e] = 'done';
            }
            state[u] = 'done';
        }
        step(`Xong: ${name} rỗng.${unreached()}`);
    };

    const dijkstra = () => {
        const far: number[] = Array(n + 1).fill(Infinity);
        const before: number[] = [];
        const queue: [number, number][] = [[0, start]];
        label = (v) => show(far[v]);
        list = () => `Hàng đợi ưu tiên: ${join(queue.map(([d, v]) => `(${d}, ${v})`))}`;
        far[start] = 0;
        state[start] = 'mark';
        step(`Đặt kc[${start}] = 0, cho cặp (0, ${start}) vào hàng đợi.`);
        while (queue.length) {
            const [d, u] = queue.shift()!;
            if (d > far[u]) {
                step(`Lấy (${d}, ${u}) ra: cặp cũ, vì kc[${u}] đã là ${far[u]}. Bỏ qua.`);
                continue;
            }
            state[u] = 'compare';
            step(`Lấy (${d}, ${u}) ra: nhỏ nhất trong hàng đợi, chốt kc[${u}] = ${d}.`);
            for (const { v, w, e } of near[u]) {
                const old = far[v];
                if (d + w >= old) {
                    step(`Đi sang ${v}: ${d} + ${w} = ${d + w}, không nhỏ hơn ${old}. Giữ nguyên.`, e);
                    continue;
                }
                far[v] = d + w;
                state[v] = 'mark';
                if (before[v] !== undefined) edgeState[before[v]] = 'idle';
                before[v] = e;
                queue.push([d + w, v]);
                queue.sort((a, b) => a[0] - b[0] || a[1] - b[1]);
                step(`Đi sang ${v}: ${d} + ${w} = ${d + w}, nhỏ hơn ${show(old)}. Sửa kc[${v}] = ${d + w}.`, e);
                edgeState[e] = 'done';
            }
            state[u] = 'done';
        }
        step(`Xong: số bên cạnh mỗi đỉnh là khoảng cách ngắn nhất từ ${start}.${unreached()}`);
    };

    const bellman = () => {
        const far: number[] = Array(n + 1).fill(Infinity);
        const before: number[] = [];
        let pass = 0;
        far[start] = 0;
        label = (v) => show(far[v]);
        list = () => (pass ? `Lượt ${pass}/${n - 1}` : undefined);
        const relax = (e: number) => {
            const [u, v, w] = rows[e];
            if (far[u] === Infinity) {
                step(`Cạnh ${u} → ${v}: chưa đến được ${u}, bỏ qua.`, e);
                return false;
            }
            const [old, now] = [far[v], far[u] + w];
            const sum = `${far[u]} ${w < 0 ? '-' : '+'} ${Math.abs(w)} = ${now}`;
            if (now >= old) {
                step(`Cạnh ${u} → ${v}: ${sum}, không nhỏ hơn ${old}. Giữ nguyên.`, e);
                return false;
            }
            far[v] = now;
            state[v] = 'mark';
            if (before[v] !== undefined) edgeState[before[v]] = 'idle';
            before[v] = e;
            step(`Cạnh ${u} → ${v}: ${sum}, nhỏ hơn ${show(old)}. Sửa kc[${v}] = ${now}.`, e);
            edgeState[e] = 'done';
            return true;
        };
        const finish = (text: string) => {
            for (const v of vertices) state[v] = far[v] < Infinity ? 'done' : 'idle';
            step(text);
        };
        step(`Đặt kc[${start}] = 0. Mỗi lượt xét tất cả các cạnh theo thứ tự nhập vào.`);
        for (pass = 1; pass < n; pass++) {
            state.fill('idle');
            let changed = false;
            rows.forEach((_, e) => { if (relax(e)) changed = true; });
            if (!changed) return finish(`Lượt ${pass} không rút ngắn được đỉnh nào: dừng.`);
        }
        pass = n - 1;
        const [u, v] = rows.find(([a, b, w]) => far[a] + w < far[b]) ?? [];
        finish(u
            ? `Đã đủ ${n - 1} lượt mà cạnh ${u} → ${v} vẫn rút ngắn được: có chu trình âm.`
            : `Đã đủ ${n - 1} lượt: số bên cạnh mỗi đỉnh là khoảng cách ngắn nhất từ ${start}.`);
    };

    const topo = () => {
        const into: number[] = Array(n + 1).fill(0);
        rows.forEach(([, v]) => into[v]++);
        const queue = vertices.filter((v) => into[v] === 0);
        const order: number[] = [];
        label = (v) => String(into[v]);
        list = () => `Hàng đợi: ${join(queue)} · Thứ tự: ${join(order)}`;
        queue.forEach((v) => { state[v] = 'mark'; });
        step('Số bên cạnh mỗi đỉnh là vao, tức số cạnh đi vào đỉnh đó. Đỉnh có vao = 0 vào hàng đợi.');
        while (queue.length) {
            const u = queue.shift()!;
            state[u] = 'compare';
            order.push(u);
            step(`Lấy đỉnh ${u} ra, xếp vào thứ tự.`);
            for (const { v, e } of near[u]) {
                into[v]--;
                if (into[v] === 0) {
                    queue.push(v);
                    state[v] = 'mark';
                }
                step(`Xóa cạnh ${u} → ${v}: vao của ${v} còn ${into[v]}${into[v] ? '' : `, cho ${v} vào hàng đợi`}.`, e);
                edgeState[e] = 'skip';
            }
            state[u] = 'done';
        }
        const left = vertices.filter((v) => into[v] > 0);
        step(left.length
            ? `Hàng đợi rỗng mà còn các đỉnh ${left.join(', ')}: đồ thị có chu trình, không xếp được.`
            : 'Xong: xếp theo thứ tự này thì mọi cạnh đều đi từ trái sang phải.');
    };

    const kruskal = () => {
        const group = vertices.concat(0).map((_, i) => i);
        let groups = n;
        let total = 0;
        list = () => `Số nhóm: ${groups} · Tổng: ${total}`;
        step('Sắp xếp các cạnh theo trọng số tăng dần. Lúc đầu mỗi đỉnh là một nhóm.');
        const sorted = rows.map((_, e) => e).sort((a, b) => rows[a][2] - rows[b][2]);
        for (const e of sorted) {
            if (groups === 1) break;
            const [u, v, w] = rows[e];
            const [a, b] = [group[u], group[v]];
            if (a === b) {
                step(`Cạnh ${u}-${v} (${w}): hai đầu đã cùng nhóm, bỏ qua.`, e);
                edgeState[e] = 'skip';
                continue;
            }
            group.forEach((g, i) => { if (g === b) group[i] = a; });
            groups--;
            total += w;
            step(`Cạnh ${u}-${v} (${w}): hai đầu khác nhóm, chọn và gộp hai nhóm.`, e);
            edgeState[e] = 'done';
        }
        if (groups > 1) {
            step(`Hết cạnh mà vẫn còn ${groups} nhóm: đồ thị không liên thông, không có cây khung.`);
            return;
        }
        state.fill('done');
        step(`Đã chọn đủ ${n - 1} cạnh: cây khung nhỏ nhất có tổng là ${total}.`);
    };

    const dsu = () => {
        const up = vertices.concat(0).map((_, i) => i);
        const size: number[] = Array(n + 1).fill(1);
        const answers: number[] = [];
        const snap = (text: string, busy: number[] = []) => {
            const places = forest(up);
            steps.push({
                text,
                list: `cha: ${up.slice(1).join(' ')}${answers.length ? ` · In ra: ${answers.join(', ')}` : ''}`,
                nodes: vertices.map((v) => ({
                    ...places[v - 1],
                    state: busy.includes(v) ? 'compare' : up[v] === v ? 'done' : 'idle',
                    label: up[v] === v ? String(size[v]) : undefined,
                })),
                edges: vertices.filter((v) => up[v] !== v).map((v) => ({ from: v, to: up[v], state: 'idle' })),
            });
        };
        const find = (u: number) => {
            while (up[u] !== u) {
                const over = up[up[u]];
                if (over !== up[u]) {
                    up[u] = over;
                    snap(`Nén đường đi: cho ${u} trỏ thẳng lên ${over}.`, [u, over]);
                }
                u = up[u];
            }
            return u;
        };
        snap('Lúc đầu mỗi người là trưởng nhóm của chính mình. Số ở trên là số người trong nhóm.');
        for (const [type, u, v] of rows) {
            if (type === 2) {
                snap(`Hỏi nhóm của ${u} có bao nhiêu người.`, [u]);
                const a = find(u);
                answers.push(size[a]);
                snap(`Trưởng nhóm của ${u} là ${a}, nhóm có ${size[a]} người.`, [u, a]);
                continue;
            }
            snap(`${u} và ${v} kết bạn: tìm trưởng nhóm của từng người.`, [u, v]);
            let [a, b] = [find(u), find(v)];
            if (a === b) {
                snap(`Cả hai có cùng trưởng nhóm ${a}: đã chung nhóm, không phải gộp.`, [a]);
                continue;
            }
            const why = size[a] === size[b] ? 'hai nhóm đông bằng nhau' : 'nhóm ít người nhập vào nhóm đông';
            if (size[a] < size[b]) [a, b] = [b, a];
            snap(`Trưởng nhóm là ${a} (${size[a]} người) và ${b} (${size[b]} người).`, [a, b]);
            up[b] = a;
            size[a] += size[b];
            snap(`Gộp: ${why}, cho ${b} trỏ lên ${a}. Nhóm mới có ${size[a]} người.`, [a, b]);
        }
        snap('Xong: mỗi cây là một nhóm.');
    };

    ({ dfs, stack: search, bfs: search, dijkstra, bellman, topo, kruskal, dsu })[algo]();
    return steps;
}
