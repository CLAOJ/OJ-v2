import { ellipse, type GraphState, type GraphStep } from './graphSteps';
import { readNumbers } from './readNumbers';

export const NET_ALGOS = ['scc', 'bridge', 'matching', 'flow', 'euler', 'twosat', 'truck'] as const;
export type NetAlgo = (typeof NET_ALGOS)[number];

/** `rows` are the edges `u v`, or the requests of 2-SAT as `kind a b`, kind being its place in REQUESTS, or the roads `u v minutes tonnes` of `truck`. */
export interface NetInput {
    n: number;
    /** How many there are on the right side, for matching and flow. */
    m: number;
    /** The capacities from the source, then those to the sink; the time allowed for `truck`. */
    caps: number[];
    rows: number[][];
}

export interface NetStep extends GraphStep {
    nodes: (GraphStep['nodes'][number] & { text: string })[];
    /** Headings over the columns. */
    captions?: { x: number; text: string }[];
}

const REQUESTS = ['sang', 'khac', 'cung'];
/** Edges written the same way more often than this cannot be drawn apart. */
const REPEATS: Partial<Record<NetAlgo, number>> = { bridge: 2, euler: 2 };

const inside = (low: number, x: number, high: number) => x >= low && x <= high;

function parseRequests(text: string): NetInput | null {
    const [first = '', ...lines] = text.trim().split(/\s*\n\s*/);
    const [n, m, ...more] = readNumbers(first) ?? [];
    if (!inside(1, n, 4) || !inside(1, m, 6) || more.length || lines.length !== m) return null;
    const rows = lines.map((line) => {
        const [word, ...rest] = line.split(/\s+/);
        return [REQUESTS.indexOf(word), ...(readNumbers(rest.join(' ')) ?? [])];
    });
    const good = rows.every(([kind, a, b, ...extra]) => kind >= 0 && !extra.length && inside(1, a, n) && inside(1, b, n) && (a !== b || kind === 0));
    return good ? { n, m, caps: [], rows } : null;
}

function parseRoads(text: string): NetInput | null {
    const [n, m, most, ...rest] = readNumbers(text) ?? [];
    if (!inside(2, n, 7) || !inside(1, m, 10) || !inside(1, most, 999) || rest.length !== 4 * m) return null;
    const rows = Array.from({ length: m }, (_, i) => rest.slice(4 * i, 4 * i + 4));
    const good = rows.every(([u, v, t, c]) => inside(1, u, n) && inside(1, v, n) && u !== v && inside(1, t, 99) && inside(1, c, 99));
    const pairs = new Set(rows.map(([u, v]) => `${Math.min(u, v)} ${Math.max(u, v)}`));
    return good && pairs.size === m ? { n, m: 0, caps: [most], rows } : null;
}

/** Reads the input of the lesson's own problem; null when it cannot be drawn. */
export function parseNet(algo: NetAlgo, text: string): NetInput | null {
    if (algo === 'twosat') return parseRequests(text);
    if (algo === 'truck') return parseRoads(text);
    const numbers = readNumbers(text);
    if (!numbers) return null;
    const sides = algo === 'matching' || algo === 'flow';
    const head = algo === 'euler' ? 1 : sides ? 3 : 2;
    const [n, m, k] = numbers;
    let caps: number[] = [];
    let count = m;
    if (sides) {
        const most = algo === 'flow' ? 4 : 5;
        if (!inside(1, n, most) || !inside(1, m, most) || !inside(1, k, 12)) return null;
        count = k;
        if (algo === 'flow') caps = numbers.slice(3, 3 + n + m);
        if (caps.some((c) => !inside(0, c, 9))) return null;
    } else if (algo === 'euler') {
        if (!inside(1, n, 12)) return null;
        count = n;
    } else if (!inside(2, n, 8) || !inside(1, m, 14)) return null;

    const rest = numbers.slice(head + caps.length);
    if (rest.length !== 2 * count) return null;
    const rows = Array.from({ length: count }, (_, i) => rest.slice(2 * i, 2 * i + 2));
    const high = algo === 'euler' ? 99 : n;
    if (rows.some(([u, v]) => !inside(1, u, high) || !inside(1, v, sides ? m : high))) return null;
    if (algo === 'euler' ? new Set(rest).size > 8 : !sides && rows.some(([u, v]) => u === v)) return null;
    const seen = new Map<string, number>();
    for (const [u, v] of rows) {
        const key = `${REPEATS[algo] ? [Math.min(u, v), Math.max(u, v)] : [u, v]}`;
        const times = (seen.get(key) ?? 0) + 1;
        // A loop can be drawn once; on two sides, `u u` is no loop.
        if (times > (u === v ? 1 : REPEATS[algo] ?? 1)) return null;
        seen.set(key, times);
    }
    return { n, m: sides ? m : 0, caps, rows };
}

type Event = 'enter' | 'seen' | 'finish' | 'turn' | 'open' | 'join' | 'grouped';

/** Kosaraju on vertices 1..n, telling `see` what happens; returns each vertex's group, numbered in topological order. */
function kosaraju(n: number, edges: number[][], see: (event: Event, u: number, v: number, e: number) => void = () => {}): number[] {
    const next = (u: number, from: number) => edges.flatMap((edge, e) => (edge[from] === u ? [[edge[1 - from], e]] : []));
    const order: number[] = [];
    const visited = new Set<number>();
    const visit = (u: number, before: number, by: number) => {
        visited.add(u);
        see('enter', before, u, by);
        for (const [v, e] of next(u, 0)) {
            if (visited.has(v)) see('seen', u, v, e);
            else visit(v, u, e);
        }
        order.push(u);
        see('finish', u, before, -1);
    };
    for (let s = 1; s <= n; s++) if (!visited.has(s)) visit(s, 0, -1);
    see('turn', 0, 0, -1);
    const group: number[] = Array(n + 1).fill(0);
    let groups = 0;
    for (const s of order.reverse()) {
        if (group[s]) continue;
        group[s] = ++groups;
        see('open', s, groups, -1);
        const waiting = [s];
        while (waiting.length) {
            const u = waiting.pop()!;
            for (const [v, e] of next(u, 1)) {
                if (group[v]) {
                    see('grouped', u, v, e);
                    continue;
                }
                group[v] = groups;
                waiting.push(v);
                see('join', u, v, e);
            }
        }
    }
    return group;
}

const join = (xs: (number | string)[]) => (xs.length ? xs.join(', ') : 'rỗng');

/** Every step of an algorithm, written the way the lesson's own code does it. */
// shortcut: the steps are in Vietnamese only, like the lessons; translate them when lessons are.
export function netSteps(algo: NetAlgo, { n, m, caps, rows }: NetInput): NetStep[] {
    const steps: NetStep[] = [];
    const vertices = Array.from({ length: n }, (_, i) => i + 1);

    /** Records steps of one drawing; `state` and `edgeState` are what to change between them. */
    const drawing = (places: { x: number; y: number; lx: number; ly: number; text: string }[], edges: number[][], captions?: NetStep['captions']) => {
        const board = {
            state: Array(places.length + 1).fill('idle') as GraphState[],
            edgeState: edges.map(() => 'idle') as GraphState[],
            label: (() => undefined) as (v: number) => string | undefined,
            edgeLabel: (() => undefined) as (e: number) => string | undefined,
            list: (() => undefined) as () => string | undefined,
            flipped: false,
            /** `busy` vertices and `edge` are the ones being looked at. */
            step: (text: string, busy: number[] = [], edge = -1) => {
                steps.push({
                    text,
                    list: board.list(),
                    captions,
                    nodes: places.map((place, i) => ({ ...place, state: busy.includes(i + 1) ? 'compare' : board.state[i + 1], label: board.label(i + 1) })),
                    edges: edges.map(([a, b], e) => ({
                        from: board.flipped ? b : a, to: board.flipped ? a : b, label: board.edgeLabel(e), state: e === edge ? 'compare' : board.edgeState[e],
                    })),
                });
            },
        };
        return board;
    };
    const round = (names: (number | string)[]) => ellipse(names.length).map((place, i) => ({ ...place, text: String(names[i]) }));

    const scc = () => {
        const board = drawing(round(vertices), rows);
        const { state, edgeState, step } = board;
        const order: number[] = [];
        const group: number[] = [];
        let groups = 0;
        board.list = () => `Danh sách: ${join(order)}`;
        step('Lần một: DFS trên đồ thị gốc. Đỉnh nào đi xong thì ghi vào cuối danh sách.');
        kosaraju(n, rows, (event, u, v, e) => {
            if (event === 'enter') {
                if (u) state[u] = 'mark';
                step(u ? `Từ ${u} sang ${v}: chưa thăm, đi tiếp.` : `Bắt đầu DFS từ đỉnh ${v}.`, [v], e);
                state[v] = 'mark';
            } else if (event === 'seen') {
                step(`Từ ${u} nhìn sang ${v}: đã thăm, bỏ qua.`, [u], e);
            } else if (event === 'finish') {
                order.push(u);
                state[u] = 'done';
                step(`Đỉnh ${u} không còn cạnh nào để đi: xong, ghi ${u} vào danh sách.`, [u]);
            } else if (event === 'turn') {
                state.fill('idle');
                board.flipped = true;
                board.label = (x) => (group[x] ? String(group[x]) : undefined);
                step('Lần hai: đảo chiều mọi cạnh, rồi xét danh sách từ cuối về đầu.');
            } else if (event === 'open') {
                groups = group[u] = v;
                step(`Đỉnh ${u} chưa có nhóm: mở nhóm ${v}. Số bên cạnh đỉnh là số của nhóm.`, [u]);
                state[u] = 'done';
            } else if (event === 'join') {
                group[v] = groups;
                step(`Từ ${u} sang ${v}: chưa có nhóm, cho ${v} vào nhóm ${groups}.`, [v], e);
                state[v] = 'done';
                edgeState[e] = 'done';
            } else {
                step(`Từ ${u} nhìn sang ${v}: đã thuộc nhóm ${group[v]}, bỏ qua.`, [u], e);
            }
        });
        board.flipped = false;
        rows.forEach(([u, v], e) => { edgeState[e] = group[u] === group[v] ? 'done' : 'skip'; });
        const largest = Math.max(...vertices.map((g) => group.filter((x) => x === g).length));
        step(`Xong: có ${groups} nhóm, nhóm đông nhất có ${largest} đỉnh.${edgeState.includes('skip') ? ' Cạnh nét đứt nối hai nhóm khác nhau.' : ''}`);
    };

    const bridge = () => {
        const board = drawing(round(vertices), rows);
        const { state, edgeState, step } = board;
        const near = (u: number) => rows.flatMap(([a, b], e) => (a === u ? [[b, e]] : b === u ? [[a, e]] : []));
        const num: number[] = Array(n + 1).fill(0);
        const low: number[] = [];
        const parent: number[] = Array(n + 1).fill(0);
        const above: number[] = Array(n + 1).fill(-1);
        const order: number[] = [];
        board.label = (v) => (low[v] ? `${num[v]}/${low[v]}` : num[v] ? String(num[v]) : undefined);
        board.list = () => `Thứ tự thăm: ${join(order)}`;
        step('Lượt một: DFS để đánh số num theo thứ tự thăm.');
        const visit = (u: number) => {
            num[u] = order.push(u);
            step(parent[u] ? `Từ ${parent[u]} sang ${u}: chưa thăm. num[${u}] = ${num[u]}.` : `Bắt đầu từ đỉnh ${u}: num[${u}] = ${num[u]}.`, [u], above[u]);
            state[u] = 'mark';
            if (above[u] >= 0) edgeState[above[u]] = 'mark';
            for (const [v, e] of near(u)) {
                if (num[v]) continue;
                parent[v] = u;
                above[v] = e;
                visit(v);
            }
        };
        for (const s of vertices) if (!num[s]) visit(s);
        state.fill('idle');
        rows.forEach((_, e) => { if (edgeState[e] === 'idle') edgeState[e] = 'skip'; });
        step(`Đã thăm hết. ${edgeState.includes('skip') ? 'Cạnh nét đứt là cạnh ngược. ' : ''}Lượt hai: đi thứ tự thăm từ cuối về đầu để tính low, ghi dạng num/low.`);

        const bridges: string[] = [];
        const cuts: number[] = [];
        board.list = () => `Cầu: ${bridges.join(', ') || 'chưa có'} · Khớp: ${cuts.join(', ') || 'chưa có'}`;
        const cut = (u: number) => {
            if (!cuts.includes(u)) cuts.push(u);
            state[u] = 'done';
        };
        for (const u of [...order].reverse()) {
            const children = near(u).filter(([v, e]) => above[v] === e);
            const up = near(u).filter(([v, e]) => e !== above[u] && above[v] !== e && num[v] < num[u]);
            low[u] = Math.min(num[u], ...children.map(([v]) => low[v]), ...up.map(([v]) => num[v]));
            const reasons = [
                ...up.map(([v]) => `cạnh ngược lên ${v} có num = ${num[v]}`),
                ...children.map(([v]) => `con ${v} có low = ${low[v]}`),
            ];
            step(`Đỉnh ${u}: num = ${num[u]}, ${reasons.join(', ') || 'không có con và cạnh ngược lên'}. Vậy low[${u}] = ${low[u]}.`, [u]);
            for (const [v, e] of children) {
                const root = !parent[u];
                if (low[v] > num[u]) {
                    bridges.push(`${u}-${v}`);
                    if (!root) cut(u);
                    step(`low[${v}] = ${low[v]} lớn hơn num[${u}] = ${num[u]}: cạnh ${u}-${v} là cầu${root ? '' : `, đỉnh ${u} là khớp`}.`, [], e);
                    edgeState[e] = 'done';
                } else if (low[v] === num[u]) {
                    if (!root) cut(u);
                    step(`low[${v}] = ${low[v]} bằng num[${u}]: ${u}-${v} không là cầu${root ? '' : `, nhưng đỉnh ${u} là khớp`}.`, [], e);
                } else {
                    step(`low[${v}] = ${low[v]} nhỏ hơn num[${u}] = ${num[u]}: nhánh của ${v} có đường vòng lên trên ${u}.`, [], e);
                }
            }
            if (!parent[u]) {
                if (children.length > 1) cut(u);
                step(`Đỉnh ${u} là gốc, có ${children.length} con: ${children.length > 1 ? 'là khớp' : 'không là khớp'}.`, [u]);
            }
        }
        step(`Xong: có ${cuts.length} khớp và ${bridges.length} cầu.`);
    };

    /** x of a column, and y of its i-th vertex out of count. */
    const column = (x: number, count: number, names: (i: number) => string) => Array.from({ length: count }, (_, i) => {
        const y = 150 + (i - (count - 1) / 2) * (count > 4 ? 48 : 60);
        return { x, y, lx: x, ly: y - 28, text: names(i + 1) };
    });

    const matching = () => {
        const edges = rows.map(([u, v]) => [u, n + v]);
        const board = drawing([...column(80, n, String), ...column(280, m, String)], edges, [{ x: 80, text: 'Người' }, { x: 280, text: 'Máy' }]);
        const { step } = board;
        const ofPerson: number[] = Array(n + 1).fill(0);
        const ofMachine: number[] = Array(m + 1).fill(0);
        const near = (u: number) => rows.flatMap(([a, v], e) => (a === u ? [[v, e]] : []));
        const chain: number[] = [];
        let turn = 1;
        let pairs = 0;
        let asked = new Set<number>();
        board.list = () => `Lượt ${turn} · Số cặp: ${pairs}`;
        const say = (text: string, busy: number[], edge = -1) => {
            vertices.forEach((u) => { board.state[u] = chain.includes(u) ? 'mark' : ofPerson[u] ? 'done' : 'idle'; });
            for (let v = 1; v <= m; v++) board.state[n + v] = ofMachine[v] ? 'done' : 'idle';
            rows.forEach(([u, v], e) => { board.edgeState[e] = ofPerson[u] === v && ofMachine[v] === u ? 'done' : 'idle'; });
            step(text, busy, edge);
        };
        const give = (u: number, v: number) => {
            ofPerson[u] = v;
            ofMachine[v] = u;
        };
        const seek = (u: number): boolean => {
            asked.add(u);
            chain.push(u);
            const free = near(u).find(([v]) => !ofMachine[v]);
            if (free) {
                const moved = ofPerson[u];
                give(u, free[0]);
                chain.pop();
                if (!chain.length) pairs++;
                say(`Người ${u}: máy ${free[0]} còn trống, ${moved ? `chuyển từ máy ${moved} sang` : 'ghép luôn'}.`, [u, n + free[0]], free[1]);
                return true;
            }
            for (const [v, e] of near(u)) {
                const w = ofMachine[v];
                if (asked.has(w)) {
                    if (w !== u) say(`Người ${u}: máy ${v} của người ${w}, đã hỏi trong lượt này, bỏ qua.`, [u, n + v], e);
                    continue;
                }
                say(`Người ${u}: máy ${v} đang của người ${w}. Hỏi người ${w} đổi máy.`, [u, n + v], e);
                if (!seek(w)) continue;
                give(u, v);
                chain.pop();
                if (!chain.length) pairs++;
                say(`Người ${w} đã nhường máy ${v}: giao cho người ${u}.`, [u, n + v], e);
                return true;
            }
            say(near(u).length ? `Người ${u} không tìm được máy nào khác.` : `Người ${u} không hợp với máy nào.`, [u]);
            chain.pop();
            return false;
        };
        say('Mỗi lượt, xét từng người chưa có máy và tìm máy cho họ.', []);
        for (let more = true; more;) {
            more = false;
            asked = new Set();
            for (const u of vertices) if (!ofPerson[u] && !asked.has(u) && seek(u)) more = true;
            if (!more) break;
            if (vertices.every((u) => ofPerson[u])) break;
            turn++;
            say(`Lượt ${turn - 1} có ghép thêm: xóa đánh dấu, thử lại những người chưa có máy.`, []);
        }
        say(pairs === n
            ? `Mọi người đều có máy: ghép được ${pairs} cặp.`
            : `Lượt này không ghép thêm được cặp nào: nhiều nhất là ${pairs} cặp.`, []);
    };

    const flow = () => {
        const sink = n + m + 2;
        const right = (j: number) => n + 1 + j;
        const edges = [
            ...vertices.map((i) => [1, i + 1]),
            ...Array.from({ length: m }, (_, j) => [right(j + 1), sink]),
            ...rows.map(([i, j]) => [i + 1, right(j)]),
        ];
        const cap = edges.map((_, e) => caps[e] ?? 1);
        const used = edges.map(() => 0);
        const name = (v: number) => (v === 1 ? 's' : v === sink ? 't' : v <= n + 1 ? `HS ${v - 1}` : `ca ${v - n - 1}`);
        const board = drawing(
            [...column(24, 1, () => 's'), ...column(130, n, String), ...column(230, m, String), ...column(336, 1, () => 't')],
            edges,
            [{ x: 130, text: 'Học sinh' }, { x: 230, text: 'Ca' }],
        );
        const { state, edgeState, step } = board;
        let level: number[] = [];
        let total = 0;
        board.label = (v) => (level[v] >= 0 ? String(level[v]) : undefined);
        board.edgeLabel = (e) => (e < n + m ? `${used[e]}/${cap[e]}` : undefined);
        board.list = () => `Tổng luồng: ${total}`;
        /** The edges out of u that still have room: where to, which one, and how much; back edges give water back. */
        const near = (u: number) => edges.flatMap(([a, b], e) => (a === u
            ? [{ v: b, e, room: cap[e] - used[e], back: false }]
            : b === u ? [{ v: a, e, room: used[e], back: true }] : []));
        const spread = () => {
            level = Array(sink + 1).fill(-1);
            level[1] = 0;
            const queue = [1];
            for (const u of queue) {
                for (const { v, room } of near(u)) {
                    if (room > 0 && level[v] < 0) {
                        level[v] = level[u] + 1;
                        queue.push(v);
                    }
                }
            }
            return level[sink] >= 0;
        };
        const paint = () => edges.forEach((_, e) => { edgeState[e] = used[e] ? 'done' : 'idle'; });
        step('Số trên cạnh là luồng/sức chứa. Cạnh không ghi số có sức chứa 1.');
        for (let turn = 1; ; turn++) {
            const reached = spread();
            step(reached
                ? `Lượt ${turn}: BFS chia mức, ghi phía trên mỗi đỉnh. Trong lượt này chỉ đi xuống mức kế tiếp.`
                : `Lượt ${turn}: BFS theo các cạnh còn chỗ không đến được t. Luồng cực đại là ${total}.`);
            if (!reached) break;
            const tried: number[] = Array(sink + 1).fill(0);
            const push = (u: number): ReturnType<typeof near> | null => {
                if (u === sink) return [];
                for (const all = near(u); tried[u] < all.length; tried[u]++) {
                    const edge = all[tried[u]];
                    if (edge.room === 0 || level[edge.v] !== level[u] + 1) continue;
                    const rest = push(edge.v);
                    if (rest) return [edge, ...rest];
                }
                return null;
            };
            for (let path = push(1); path; path = push(1)) {
                const amount = Math.min(...path.map((p) => p.room));
                const on = [1, ...path.map((p) => p.v)];
                const back = path.flatMap((p, i) => (p.back ? [` Đi ngược từ ${name(on[i])} về ${name(p.v)}: ${name(p.v)} trả lại ${name(on[i])}.`] : []));
                for (const p of path) edgeState[p.e] = p.back ? 'mark' : 'compare';
                step(`Đường tăng luồng ${on.map(name).join(' → ')}, chỗ hẹp nhất là ${amount}.${back.join('')}`, on);
                for (const p of path) used[p.e] += p.back ? -amount : amount;
                total += amount;
                paint();
                step(`Đẩy ${amount} qua đường đó, tổng luồng là ${total}.`);
            }
            step(`Không còn đường nào đi đúng mức: hết lượt ${turn}.`);
        }
        const reached = edges.flatMap(([, v], e) => [v, edges[e][0]]).filter((v, i, all) => level[v] >= 0 && all.indexOf(v) === i).sort((a, b) => a - b);
        const cut = edges.flatMap(([u, v], e) => (level[u] >= 0 && level[v] < 0 && cap[e] ? [e] : []));
        reached.forEach((v) => { state[v] = 'done'; });
        cut.forEach((e) => { edgeState[e] = 'skip'; });
        step(`Theo cạnh còn chỗ, từ s chỉ đến được: ${reached.map(name).join(', ')}. ${cut.length
            ? `Các cạnh nét đứt là lát cắt cực tiểu, tổng sức chứa ${cut.length > 1 ? `${cut.map((e) => cap[e]).join('\u00a0+\u00a0')}\u00a0=\u00a0` : ''}${total}.`
            : 'Lát cắt cực tiểu bằng 0.'}`);
    };

    const euler = () => {
        const values = [...new Set(rows.flat())].sort((a, b) => a - b);
        const at = (value: number) => values.indexOf(value) + 1;
        const board = drawing(round(values), rows.map(([a, b]) => [at(a), at(b)]));
        const { state, edgeState, step } = board;
        const near = new Map(values.map((x) => [x, rows.flatMap(([a, b], e) => [...(a === x ? [e] : []), ...(b === x ? [e] : [])])]));
        const odd = values.filter((x) => near.get(x)!.length % 2);
        if (odd.length > 2) {
            odd.forEach((x) => { state[at(x)] = 'skip'; });
            step(`Các số ${odd.join(', ')} xuất hiện lẻ lần, nhiều hơn 2 số. Không xếp được: in ra KHONG.`);
            return;
        }
        const start = odd[0] ?? rows[0][0];
        const stack = [start];
        const by = [-1];
        const answer: number[] = [];
        const used = new Set<number>();
        board.list = () => `Stack: ${join(stack)} · Kết quả: ${join(answer)}`;
        const paint = () => values.forEach((x) => { state[at(x)] = stack.includes(x) ? 'mark' : answer.includes(x) ? 'done' : 'idle'; });
        paint();
        step(odd.length
            ? `Số ${odd.join(' và ')} xuất hiện lẻ lần nên nằm ở hai đầu. Bắt đầu từ ${start}.`
            : `Số nào cũng xuất hiện chẵn lần. Bắt đầu từ ${start}.`, [at(start)]);
        while (stack.length) {
            const u = stack[stack.length - 1];
            // The lesson's code takes edges from the end of the list.
            const e = near.get(u)!.filter((x) => !used.has(x)).pop();
            if (e === undefined) {
                answer.push(u);
                stack.pop();
                const back = by.pop()!;
                if (back >= 0) edgeState[back] = 'done';
                paint();
                step(`Ở ${u} không còn quân nào chưa dùng: ghi ${u}${stack.length ? `, lùi về ${stack[stack.length - 1]}` : ''}.`, [at(u)]);
                continue;
            }
            used.add(e);
            const v = rows[e][0] + rows[e][1] - u;
            stack.push(v);
            by.push(e);
            paint();
            step(`Dùng quân ${u}-${v}: đi từ ${u} sang ${v}.`, [at(v)], e);
            edgeState[e] = 'mark';
        }
        board.list = () => `Kết quả: ${answer.join(' ')}`;
        step(answer.length === n + 1
            ? `Xong: hàng domino là ${answer.slice(1).map((x, i) => `${answer[i]}-${x}`).join(', ')}.`
            : `Chỉ ghi được ${answer.length} số, cần ${n + 1}: còn quân ở phần rời. In ra KHONG.`);
    };

    const twosat = () => {
        // Vertex 2i - 1 is "i in the morning" and 2i "i in the afternoon".
        const other = (x: number) => (x % 2 ? x + 1 : x - 1);
        const name = (x: number) => `${Math.ceil(x / 2)}${x % 2 ? 'S' : 'C'}`;
        const either = (kind: number, a: number, b: number) => (kind === 0 ? [[a, b]] : kind === 1 ? [[a, b], [other(a), other(b)]] : [[a, other(b)], [other(a), b]]);
        const requests = rows.map(([kind, a, b]) => either(kind, 2 * a - 1, 2 * b - 1));
        const edges: number[][] = [];
        // Morning on the upper half and afternoon right below it: no edge runs through a third vertex.
        const places = vertices.flatMap((i) => [-1, 1].map((side) => {
            const angle = Math.PI * (1 - (i - 0.5) / n);
            const place = (rx: number, ry: number) => [Math.round(180 + rx * Math.cos(angle)), Math.round(135 + side * ry * Math.sin(angle))];
            const [[x, y], [lx, ly]] = [place(130, 88), place(162, 121)];
            return { x, y, lx, ly, text: `${i}${side < 0 ? 'S' : 'C'}` };
        }));
        const board = drawing(places, edges);
        const { state, edgeState, step } = board;
        step('S là trực sáng, C là trực chiều. Mỗi yêu cầu thêm các mũi tên “nếu… thì…”.');
        rows.forEach(([kind, a, b], i) => {
            const added = requests[i].flatMap(([u, v]) => [[other(u), v], [other(v), u]]);
            edgeState.fill('idle');
            for (const [u, v] of added) {
                const old = edges.findIndex(([x, y]) => x === u && y === v);
                if (old < 0) edges.push([u, v]);
                edgeState[old < 0 ? edges.length - 1 : old] = 'mark';
            }
            const arrows = [...new Set(added.map(([u, v]) => `${name(u)} → ${name(v)}`))];
            step(`${REQUESTS[kind]} ${a} ${b}: thêm ${arrows.join(', ')}.`);
        });
        edgeState.fill('idle');
        const group = kosaraju(2 * n, edges);
        let shown = 0;
        board.label = (x) => (group[x] <= shown ? String(group[x]) : undefined);
        const all = Array.from({ length: 2 * n }, (_, i) => i + 1);
        for (shown = 1; shown <= Math.max(...group); shown++) {
            const members = all.filter((x) => group[x] === shown);
            step(`Nhóm ${shown} theo thứ tự topo: ${members.map(name).join(', ')}.${members.length > 1 ? ' Chọn một đỉnh là phải chọn cả nhóm.' : ''}`, members);
        }
        let result = '';
        board.list = () => `Kết quả: ${result || 'chưa có'}`;
        for (const i of vertices) {
            const [s, c] = [2 * i - 1, 2 * i];
            if (group[s] === group[c]) {
                result = 'KHONG';
                step(`Bạn ${i}: ${name(s)} và ${name(c)} cùng nằm trong nhóm ${group[s]}. Không có cách nào.`, [s, c]);
                return;
            }
            const pick = group[s] > group[c] ? s : c;
            result += pick === s ? 'S' : 'C';
            state[pick] = 'done';
            state[other(pick)] = 'skip';
            step(`Bạn ${i}: nhóm của ${name(s)} là ${group[s]}, của ${name(c)} là ${group[c]}. Chọn nhóm lớn hơn: ${name(pick)}.`);
        }
        step(`Xong: ${result}. Không mũi tên nào đi từ đỉnh được chọn đến đỉnh bị bỏ.`);
    };

    const truck = () => {
        const [most] = caps;
        const board = drawing(round(vertices), rows);
        const { state, edgeState, step } = board;
        const loads = [...new Set(rows.map((r) => r[3]))].sort((a, b) => a - b);
        let left = 0;
        let right = loads.length - 1;
        let best: { x: number; time: number; route: number[] } | undefined;
        let far: number[] = [];
        board.edgeLabel = (e) => `${rows[e][2]}/${rows[e][3]}`;
        board.label = (v) => (far[v] === undefined ? undefined : `${far[v]}`);
        board.list = () => `Mức còn xét: ${loads.slice(left, right + 1).join(', ') || 'hết'} · kq = ${best?.x ?? 'chưa có'}`;
        /** Dijkstra on the roads that hold x tonnes; the roads of the fastest route when it is in time. */
        const inTime = (x: number): number[] | undefined => {
            const by: number[] = [];
            const fixed = new Set<number>();
            far = [];
            far[1] = 0;
            state.fill('idle');
            rows.forEach((r, e) => { edgeState[e] = r[3] < x ? 'skip' : 'idle'; });
            state[1] = 'mark';
            step(`Thử x = ${x}, mức ở giữa. Bỏ các đường chở dưới ${x} tấn (nét đứt), rồi chạy Dijkstra từ 1.`);
            for (;;) {
                const waiting = vertices.filter((v) => far[v] !== undefined && !fixed.has(v));
                if (!waiting.length) return undefined;
                const u = waiting.reduce((a, b) => (far[b] < far[a] ? b : a));
                fixed.add(u);
                if (u === n) {
                    const route: number[] = [];
                    for (let v = n; v !== 1; v = rows[route[0]][0] === v ? rows[route[0]][1] : rows[route[0]][0]) route.unshift(by[v]);
                    return route;
                }
                const news: string[] = [];
                rows.forEach(([a, b, t, c], e) => {
                    if (c < x || (a !== u && b !== u)) return;
                    const v = a === u ? b : a;
                    const time = far[u] + t;
                    if (fixed.has(v) || time >= (far[v] ?? Infinity)) return;
                    if (time > most) {
                        news.push(`Sang ${v} hết ${time} phút, quá ${most}: bỏ.`);
                        return;
                    }
                    far[v] = time;
                    by[v] = e;
                    state[v] = 'mark';
                    news.push(`Sang ${v}: ${time} phút.`);
                });
                step(`Chốt thành phố ${u}: ${far[u]} phút. ${news.join(' ') || 'Không rút ngắn được đường đến thành phố nào.'}`, [u]);
                state[u] = 'done';
            }
        };

        step(`Mỗi đường ghi số phút/số tấn chở được. Có ${most} phút để đi từ 1 đến ${n}. Đáp án là một trong các mức tải ${loads.join(', ')}.`);
        while (left <= right) {
            const middle = Math.floor((left + right) / 2);
            const x = loads[middle];
            const route = inTime(x);
            if (route) {
                best = { x, time: far[n], route };
                left = middle + 1;
                for (const e of route) edgeState[e] = 'done';
                state[n] = 'done';
                step(`Đến ${n} hết ${far[n]} phút, không quá ${most}: chở được ${x} tấn. ${left <= right ? 'Thử các mức nặng hơn.' : 'Không còn mức nặng hơn để thử.'}`);
            } else {
                right = middle - 1;
                step(`Không đến được ${n} trong ${most} phút: ${x} tấn là quá nặng. ${left <= right ? 'Thử các mức nhẹ hơn.' : 'Không còn mức nhẹ hơn để thử.'}`);
            }
        }
        far = [];
        state.fill('idle');
        edgeState.fill('idle');
        if (!best) {
            step('Xong: mức nào cũng không kịp giờ, in ra -1.');
            return;
        }
        const cities = [1];
        for (const e of best.route) {
            edgeState[e] = 'done';
            const [a, b] = rows[e];
            cities.push(a === cities[cities.length - 1] ? b : a);
        }
        for (const v of cities) state[v] = 'done';
        step(`Xong: chở được nhiều nhất ${best.x} tấn, theo đường ${cities.join(' → ')} hết ${best.time} phút.`);
    };

    ({ scc, bridge, matching, flow, euler, twosat, truck })[algo]();
    return steps;
}
