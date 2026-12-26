import type { ArrayCell, ArrayState } from './arraySteps';
import { readNumbers } from './readNumbers';

export const TABLE_ALGOS = ['coins', 'mango', 'streak', 'paths', 'knapsack', 'assign', 'floyd', 'sos', 'split', 'brackets', 'suffix'] as const;
export type TableAlgo = (typeof TABLE_ALGOS)[number];

export interface TableInput {
    /** The numbers of the first line. */
    size: number[];
    rows: number[][];
    /** The questions of Floyd and SOS DP. */
    queries: number[][];
    /** The streets of `paths`, or the text of `brackets` and `suffix`. */
    grid: string[];
}

export interface TableRow { name: string; cells: (ArrayCell | null)[] }
export interface Table {
    title?: string;
    head?: string[];
    rows: TableRow[];
}
export interface TableStep { text: string; list: string; tables: Table[] }

const upTo = (l: number, r: number) => Array.from({ length: Math.max(0, r - l + 1) }, (_, i) => l + i);

/** Reads the same input as the problem in the lesson; null when it is wrong or too big to draw. */
export function parseTable(algo: TableAlgo, text: string): TableInput | null {
    if (algo === 'paths') {
        const [n, m, ...grid] = text.trim().split(/\s+/);
        const fits = /^[1-6]$/.test(n) && /^[1-6]$/.test(m) && grid.length === Number(n) && grid.every((row) => row.length === Number(m) && /^[.#]+$/.test(row));
        return fits ? { size: [Number(n), Number(m)], rows: [], queries: [], grid } : null;
    }
    if (algo === 'brackets') {
        const word = text.trim();
        return /^[()[\]]{2,8}$/.test(word) ? { size: [word.length], rows: [], queries: [], grid: [word] } : null;
    }
    if (algo === 'suffix') {
        const word = text.trim();
        return /^[a-z]{1,8}$/.test(word) ? { size: [word.length], rows: [], queries: [], grid: [word] } : null;
    }
    const numbers = readNumbers(text);
    if (!numbers) return null;
    let at = 0;
    let good = true;
    /** The next numbers, one for each pair of limits. */
    const take = (...limits: [number, number][]) => limits.map(([low, high]) => {
        const x = numbers[at++];
        if (!(x >= low && x <= high)) good = false;
        return x;
    });
    /** `count` lines like that; none once something is wrong, as `count` may be too. */
    const lines = (count: number, ...limits: [number, number][]) => (good ? upTo(1, count).map(() => take(...limits)) : []);
    const line = (count: number, low: number, high: number) => [good ? take(...upTo(1, count).map((): [number, number] => [low, high])) : []];

    let size: number[];
    let rows: number[][];
    let queries: number[][] = [];
    if (algo === 'coins') {
        size = take([1, 12], [1, 4]);
        rows = line(size[1], 1, 99);
    } else if (algo === 'mango' || algo === 'streak') {
        size = take([1, 10]);
        rows = algo === 'mango' ? line(size[0], 1, 19) : line(size[0], -9, 9);
    } else if (algo === 'knapsack') {
        size = take([1, 4], [1, 10]);
        rows = lines(size[0], [1, 99], [1, 24]);
    } else if (algo === 'assign') {
        size = take([2, 4]);
        rows = lines(size[0], ...upTo(1, size[0] || 0).map((): [number, number] => [1, 24]));
    } else if (algo === 'floyd') {
        size = take([2, 5], [1, 10], [1, 4]);
        rows = lines(size[1], [1, size[0]], [1, size[0]], [1, 24]);
        queries = lines(size[2], [1, size[0]], [1, size[0]]);
        if (rows.some(([u, v]) => u === v)) good = false;
    } else if (algo === 'sos') {
        size = take([1, 3], [1, 8], [1, 4]);
        rows = line(size[1], 0, 2 ** size[0] - 1);
        queries = lines(size[2], [0, 2 ** size[0] - 1]);
    } else {
        size = take([1, 8]);
        size.push(...take([1, Math.min(4, size[0])]));
        rows = line(size[0], 1, 9);
    }
    return good && at === numbers.length ? { size, rows, queries, grid: [] } : null;
}

const show = (x: number) => (x === Infinity ? '∞' : String(x));
const names = (from: number, to: number) => upTo(from, to).map(String);

/** Every step of filling a table, with the names used in the lesson's own code. */
// shortcut: the steps are in Vietnamese only, like the lessons; translate them when lessons are.
export function tableSteps(algo: TableAlgo, { size, rows, queries, grid }: TableInput): TableStep[] {
    const steps: TableStep[] = [];
    const step = (text: string, tables: Table[], list = '') => { steps.push({ text, list, tables }); };
    /** A row of a table; a value that is not known yet leaves its cell blank. */
    const row = (name: string, values: (number | undefined)[], state: (i: number) => ArrayState | undefined = () => undefined): TableRow => ({
        name,
        cells: values.map((x, i) => ({ text: x === undefined ? '' : show(x), state: state(i) ?? 'idle' })),
    });

    const coins = () => {
        const [n] = size;
        const f: number[] = [0];
        const draw = (text: string, states: Record<number, ArrayState>) => step(text, [
            { head: names(0, n), rows: [row('f', upTo(0, n).map((i) => f[i]), (i) => states[i])] },
        ]);
        draw('f[i] là số tờ ít nhất để trả đúng i đồng. Trả 0 đồng thì không cần tờ nào: f[0] = 0.', { 0: 'compare' });
        for (const i of upTo(1, n)) {
            const usable = rows[0].filter((x) => x <= i);
            const best = usable.reduce((a, x) => (f[i - x] < f[i - a] ? x : a), usable[0]);
            f[i] = usable.length ? f[i - best] + 1 : Infinity;
            const tried = usable.map((x) => (f[i - x] === Infinity ? `tờ ${x} không được vì f[${i - x}] = ∞` : `tờ ${x} được f[${i - x}] + 1 = ${f[i - x] + 1}`));
            draw(
                usable.length ? `f[${i}]: ${tried.join(', ')}. Nhỏ nhất là ${show(f[i])}.` : `f[${i}]: tờ nào cũng lớn hơn ${i} đồng, nên f[${i}] = ∞.`,
                { ...Object.fromEntries(usable.map((x) => [i - x, 'mark'])), ...(f[i] < Infinity && { [i - best]: 'done' }), [i]: 'compare' },
            );
        }
        draw(f[n] === Infinity ? `f[${n}] = ∞: không trả đúng ${n} đồng được, in ra -1.` : `Xong: f[${n}] = ${f[n]}, in ra ${f[n]}.`, { [n]: 'done' });
    };

    const mango = () => {
        const [n] = size;
        const a = [0, ...rows[0]];
        const f: number[] = [0, a[1]];
        const draw = (text: string, stateA: Record<number, ArrayState>, stateF: Record<number, ArrayState>, known: number) => step(text, [{
            head: names(0, n),
            rows: [
                { name: 'a', cells: [null, ...row('', a.slice(1), (i) => stateA[i + 1]).cells] },
                row('f', upTo(0, n).map((i) => (i <= known ? f[i] : undefined)), (i) => stateF[i]),
            ],
        }]);
        draw('f[i] là số quả nhiều nhất khi chỉ xét i cây đầu tiên. Chưa xét cây nào: f[0] = 0.', {}, { 0: 'compare' }, 0);
        draw(`Chỉ có cây 1 thì hái luôn: f[1] = a[1] = ${a[1]}.`, { 1: 'done' }, { 1: 'compare' }, 1);
        for (const i of upTo(2, n)) {
            const [leave, pick] = [f[i - 1], f[i - 2] + a[i]];
            f[i] = Math.max(leave, pick);
            const sum = `f[${i - 2}] + a[${i}] = ${f[i - 2]} + ${a[i]} = ${pick}`;
            draw(
                `Cây ${i}: không hái được f[${i - 1}] = ${leave}, hái được ${sum}. ${pick === leave ? 'Hai cách bằng nhau.' : `Tốt hơn là ${pick > leave ? 'hái' : 'không hái'}.`}`,
                { [i]: pick > leave ? 'done' : 'mark' },
                { [i - 1]: pick > leave ? 'mark' : 'done', [i - 2]: pick > leave ? 'done' : 'mark', [i]: 'compare' },
                i,
            );
        }
        const picked: number[] = [];
        for (let i = n; i > 0;) {
            if (i > 1 && f[i] === f[i - 1]) i--;
            else {
                picked.unshift(i);
                i -= 2;
            }
        }
        draw(`Xong: f[${n}] = ${f[n]}. Đi ngược lại thấy các cây được hái: ${picked.join(', ')}.`, Object.fromEntries(picked.map((i) => [i, 'done'])), { [n]: 'done' }, n);
    };

    const streak = () => {
        const [n] = size;
        const a = rows[0];
        const f = [a[0]];
        let [start, best] = [0, a[0]];
        let bestPart = [0, 0];
        const draw = (text: string, last: number) => step(text, [{
            head: names(1, n),
            rows: [
                row('a', a, (i) => (last < 0 ? (i >= bestPart[0] && i <= bestPart[1] ? 'done' : 'idle') : i === last ? 'compare' : i >= start && i < last ? 'mark' : 'idle')),
                row('f', a.map((_, i) => f[i]), (i) => (last < 0 ? (i === bestPart[1] ? 'done' : 'idle') : i === last ? 'compare' : 'idle')),
            ],
        }], `kq = ${best}`);
        draw(`f[i] là tổng lớn nhất của đoạn kết thúc tại ngày i. Ngày 1: f[1] = ${a[0]}.`, 0);
        for (const i of upTo(1, n - 1)) {
            const joined = f[i - 1] + a[i];
            f.push(Math.max(joined, a[i]));
            if (joined < a[i]) start = i;
            const better = f[i] > best;
            if (better) {
                best = f[i];
                bestPart = [start, i];
            }
            draw(`Ngày ${i + 1}: nối tiếp được ${f[i - 1]} ${a[i] < 0 ? '-' : '+'} ${Math.abs(a[i])} = ${joined}, bắt đầu lại được ${a[i]}. Chọn ${joined < a[i] ? 'bắt đầu lại' : 'nối tiếp'}${better ? `, kq tăng lên ${best}` : ''}.`, i);
        }
        draw(`Xong: tổng lớn nhất là ${best}, của đoạn từ ngày ${bestPart[0] + 1} đến ngày ${bestPart[1] + 1}.`, -1);
    };

    const paths = () => {
        const [n, m] = size;
        const f = upTo(0, n).map(() => upTo(0, m).map(() => 0));
        const wall = (i: number, j: number) => grid[i - 1][j - 1] === '#';
        const draw = (text: string, i: number, j: number, state: ArrayState) => step(text, [{
            head: names(1, m),
            rows: upTo(1, n).map((r) => row(
                String(r),
                upTo(1, m).map((c) => (r < i || (r === i && c <= j) ? f[r][c] : undefined)),
                (c0) => {
                    const c = c0 + 1;
                    if (r === i && c === j) return state;
                    const near = (r === i - 1 && c === j) || (r === i && c === j - 1);
                    return wall(r, c) ? 'skip' : near && state === 'compare' && !wall(i, j) ? 'mark' : 'idle';
                },
            )),
        }]);
        draw('f[i][j] là số cách đi đến ô (i, j). Điền từ trên xuống dưới, từ trái sang phải. Hàng 0 và cột 0 coi như toàn số 0.', 0, 0, 'idle');
        for (const i of upTo(1, n)) {
            for (const j of upTo(1, m)) {
                const [up, left] = [f[i - 1][j], f[i][j - 1]];
                f[i][j] = wall(i, j) ? 0 : i + j === 2 ? 1 : up + left;
                draw(wall(i, j)
                    ? `Ô (${i}, ${j}) đang sửa đường: 0 cách.`
                    : i + j === 2 ? 'Ô xuất phát (1, 1): 1 cách.' : `f[${i}][${j}] = f[${i - 1}][${j}] + f[${i}][${j - 1}] = ${up} + ${left} = ${up + left}.`, i, j, 'compare');
            }
        }
        draw(`Xong: có ${f[n][m]} đường đi đến thư viện.`, n, m, 'done');
    };

    const knapsack = () => {
        const [n, w] = size;
        const f: (number | undefined)[][] = [upTo(0, w).map(() => 0)];
        const draw = (text: string, states: Record<string, ArrayState>) => step(text, [{
            head: names(0, w),
            rows: upTo(0, n).map((i) => row(i ? `Món ${i}` : 'Đầu', upTo(0, w).map((j) => f[i]?.[j]), (j) => states[`${i} ${j}`])),
        }]);
        draw('Mỗi dòng là mảng f sau khi xét thêm một món. Lúc đầu chưa có món nào, mọi f[j] = 0.', {});
        rows.forEach(([a, c], k) => {
            const i = k + 1;
            const before = f[k] as number[];
            f.push(before.map((x, j) => (j < a ? x : undefined)));
            draw(`Món ${i} nặng ${a}, giá trị ${c}. ${a > w ? 'Nặng quá ba lô nên không lấy được: giữ nguyên cả dòng.' : `Các ô j < ${a} giữ nguyên. Còn lại đi từ ${w} về ${a}.`}`, {});
            for (let j = w; j >= a; j--) {
                const taken = before[j - a] + c;
                f[i][j] = Math.max(before[j], taken);
                const better = taken > before[j];
                draw(
                    `f[${j}]: không lấy được ${before[j]}, lấy được f[${j - a}] + ${c} = ${before[j - a]} + ${c} = ${taken}. Chọn ${f[i][j]}.`,
                    { [`${k} ${j}`]: better ? 'mark' : 'done', [`${k} ${j - a}`]: better ? 'done' : 'mark', [`${i} ${j}`]: 'compare' },
                );
            }
        });
        const picked: number[] = [];
        const way: Record<string, ArrayState> = { [`${n} ${w}`]: 'done' };
        for (let i = n, j = w; i > 0; i--) {
            if (f[i][j] !== f[i - 1][j]) {
                picked.unshift(i);
                j -= rows[i - 1][0];
            }
            way[`${i - 1} ${j}`] = 'done';
        }
        draw(`Xong: f[${w}] = ${f[n][w]}. Đi ngược từ dòng cuối ${picked.length ? `thấy đã lấy món ${picked.join(', ')}` : 'thấy không lấy món nào'}.`, way);
    };

    const assign = () => {
        const [n] = size;
        const full = 2 ** n - 1;
        const f: number[] = upTo(0, full).map((mask) => (mask ? Infinity : 0));
        const bits = (mask: number) => mask.toString(2).padStart(n, '0');
        const count = (mask: number) => bits(mask).split('1').length - 1;
        const levels = upTo(0, n).map((c) => upTo(0, full).filter((mask) => count(mask) === c));
        const draw = (text: string, states: Record<number, ArrayState>, i = -1, j = -1) => step(text, [
            { title: 'a: bạn i làm việc j', head: names(0, n - 1), rows: rows.map((r, x) => row(`Bạn ${x}`, r, (y) => (x === i && y === j ? 'compare' : 'idle'))) },
            {
                title: 'f[mask]: xếp theo số bạn đã có việc',
                rows: levels.map((masks, c) => ({ name: `${c} bạn`, cells: masks.map((mask) => ({ text: show(f[mask]), sub: bits(mask), state: states[mask] ?? 'idle' })) })),
            },
        ]);
        draw('Bit thứ j đếm từ bên phải, bằng 1 nếu việc j đã có người làm. Chưa giao việc nào: f = 0.', { 0: 'compare' });
        for (let mask = 0; mask < full; mask++) {
            const i = count(mask);
            for (const j of upTo(0, n - 1)) {
                if ((mask >> j) & 1) continue;
                const next = mask | (1 << j);
                const total = f[mask] + rows[i][j];
                const old = f[next];
                f[next] = Math.min(old, total);
                draw(
                    `Từ ${bits(mask)}, giao việc ${j} cho bạn ${i}: ${f[mask]} + ${rows[i][j]} = ${total}. ${total < old ? `Nhỏ hơn ${show(old)}: f[${bits(next)}] = ${total}.` : `Không nhỏ hơn ${old}: giữ nguyên.`}`,
                    { [mask]: 'compare', [next]: 'mark' }, i, j,
                );
            }
        }
        draw(`Xong: mọi việc đã có người làm, f[${bits(full)}] = ${f[full]}.`, { [full]: 'done' });
    };

    const floyd = () => {
        const [n] = size;
        const d = upTo(0, n).map((i) => upTo(0, n).map((j) => (i === j ? 0 : Infinity)));
        for (const [u, v, w] of rows) d[u][v] = d[v][u] = Math.min(d[u][v], w);
        const out: number[] = [];
        const draw = (text: string, state: (i: number, j: number) => ArrayState | false) => step(text, [
            { head: names(1, n), rows: upTo(1, n).map((i) => row(String(i), d[i].slice(1), (j) => state(i, j + 1) || 'idle')) },
        ], out.length ? `In ra: ${out.join(', ')}` : '');
        draw('Lúc đầu d[i][j] là độ dài con đường nối thẳng i và j, chưa có đường thì là ∞.', () => false);
        for (const k of upTo(1, n)) {
            const pairs = upTo(1, n).flatMap((i) => upTo(i + 1, n).filter((j) => i !== k && j !== k && d[i][k] + d[k][j] < Infinity).map((j) => [i, j]));
            draw(`Cho phép đi qua đỉnh ${k}: dùng hàng ${k} và cột ${k}.${pairs.length ? '' : ` Không có cặp nào đi qua ${k} được.`}`, (i, j) => (i === k || j === k) && 'mark');
            for (const [i, j] of pairs) {
                const [old, through] = [d[i][j], d[i][k] + d[k][j]];
                const better = through < old;
                if (better) d[i][j] = d[j][i] = through;
                draw(
                    `Từ ${i} đến ${j}: qua ${k} là ${d[i][k]} + ${d[k][j]} = ${through}, ${better ? `nhỏ hơn ${show(old)}. Sửa cả hai chiều` : `không nhỏ hơn ${old}. Giữ nguyên`}.`,
                    (x, y) => ((x === i && y === j) || (x === j && y === i) ? (better ? 'done' : 'compare') : ((x === i && y === k) || (x === k && y === j)) && 'mark'),
                );
            }
        }
        for (const [u, v] of queries) {
            out.push(d[u][v] === Infinity ? -1 : d[u][v]);
            draw(`Hỏi từ ${u} đến ${v}: d[${u}][${v}] = ${show(d[u][v])}${d[u][v] === Infinity ? ', không đi được, in ra -1' : ''}.`, (i, j) => i === u && j === v && 'done');
        }
    };

    const sos = () => {
        const [k] = size;
        const last = 2 ** k - 1;
        const bits = (mask: number) => mask.toString(2).padStart(k, '0');
        const f: (number | undefined)[][] = [upTo(0, last).map((m) => rows[0].filter((x) => x === m).length)];
        const out: number[] = [];
        const draw = (text: string, states: Record<string, ArrayState> = {}) => step(text, [{
            head: upTo(0, last).map(bits),
            rows: upTo(0, k).map((r) => row(r ? `Bit ${r - 1}` : 'Đầu', upTo(0, last).map((m) => f[r]?.[m]), (m) => states[`${r} ${m}`])),
        }], out.length ? `In ra: ${out.join(', ')}` : '');
        draw('Lúc đầu f[m] là số bạn có bitmask đúng bằng m. Mỗi dòng sau là f khi đã xét thêm một bit.');
        for (const b of upTo(0, k - 1)) {
            const before = f[b] as number[];
            f.push(before.map((x, m) => ((m >> b) & 1 ? x : undefined)));
            draw(`Xét bit ${b}: tập đã có bit ${b} giữ nguyên.`, Object.fromEntries(upTo(0, last).filter((m) => (m >> b) & 1).map((m) => [`${b + 1} ${m}`, 'mark'])));
            for (const m of upTo(0, last)) {
                if ((m >> b) & 1) continue;
                const other = m | (1 << b);
                f[b + 1][m] = before[m] + before[other];
                draw(`f[${bits(m)}] nhận thêm f[${bits(other)}]: ${before[m]} + ${before[other]} = ${f[b + 1][m]}.`, { [`${b} ${m}`]: 'mark', [`${b} ${other}`]: 'mark', [`${b + 1} ${m}`]: 'compare' });
            }
        }
        queries.forEach(([y], i) => {
            out.push(f[k][y]!);
            draw(`Câu lạc bộ ${i + 1} cần ${bits(y)}: có ${f[k][y]} bạn biết đủ.`, { [`${k} ${y}`]: 'done' });
        });
    };

    const split = () => {
        const [n, k] = size;
        const a = [0, ...rows[0]];
        const cost = (l: number, r: number) => a.slice(l, r + 1).reduce((x, y) => x + y, 0) ** 2;
        const f: number[][] = [[], [0, ...upTo(1, n).map((i) => cost(1, i))]];
        const cuts: number[][] = [];
        const draw = (text: string, states: Record<string, ArrayState> = {}) => step(text, [{
            head: names(1, n),
            rows: [row('a', a.slice(1)), ...upTo(1, k).map((t) => row(`t = ${t}`, upTo(1, n).map((i) => f[t]?.[i]), (i) => (i + 1 < t ? 'skip' : states[`${t} ${i + 1}`])))],
        }]);
        draw('Lớp t = 1: cả i chương đầu đọc trong một ngày, f[1][i] là bình phương tổng số trang.');
        for (const t of upTo(2, k)) {
            f[t] = [];
            cuts[t] = [];
            const fill = (left: number, right: number, from: number, to: number) => {
                if (left > right) return;
                const mid = (left + right) >> 1;
                const tried = upTo(from, Math.min(to, mid - 1));
                const value = (j: number) => f[t - 1][j] + cost(j + 1, mid);
                const cut = tried.reduce((x, j) => (value(j) < value(x) ? j : x), from);
                f[t][mid] = value(cut);
                cuts[t][mid] = cut;
                draw(
                    `Lớp ${t}, đoạn từ ${left} đến ${right}: tính ở giữa, i = ${mid}. ${tried.length > 1 ? `Thử chỗ cắt từ ${from} đến ${tried[tried.length - 1]}, tốt nhất là ${cut}` : `Chỉ có một chỗ cắt là ${cut}`}: ${f[t - 1][cut]} + ${cost(cut + 1, mid)} = ${f[t][mid]}.`,
                    { ...Object.fromEntries(tried.map((j) => [`${t - 1} ${j}`, 'mark'])), [`${t - 1} ${cut}`]: 'done', [`${t} ${mid}`]: 'compare' },
                );
                fill(left, mid - 1, from, cut);
                fill(mid + 1, right, cut, to);
            };
            fill(t, n, t - 1, n - 1);
        }
        const days: string[] = [];
        for (let t = k, i = n; t > 0; t--) {
            const cut = t > 1 ? cuts[t][i] : 0;
            days.unshift(`(${a.slice(cut + 1, i + 1).join(', ')})`);
            i = cut;
        }
        draw(`Xong: tổng độ mệt nhỏ nhất là ${f[k][n]}. Mỗi ngày đọc: ${days.join(', ')}.`, { [`${k} ${n}`]: 'done' });
    };

    const brackets = () => {
        const [n] = size;
        const s = ` ${grid[0]}`;
        const f = upTo(0, n + 1).map(() => upTo(0, n + 1).map(() => 0));
        /** Where the best answer of a part comes from: 0 for its two ends, or the place of the cut. */
        const from = f.map((r) => r.map(() => 0));
        const draw = (text: string, length: number, start: number, ends: number[], states: Record<string, ArrayState>, state: ArrayState = 'compare') => step(text, [{
            head: names(1, n),
            rows: [
                { name: 's', cells: upTo(1, n).map((i) => ({ text: s[i], state: ends.includes(i) ? state : 'idle' })) },
                ...upTo(1, n).map((l) => ({
                    name: `l = ${l}`,
                    cells: upTo(1, n).map((r) => {
                        if (r < l) return null;
                        const known = r - l + 1 < length || (r - l + 1 === length && l <= start);
                        return { text: known ? String(f[l][r]) : '', state: states[`${l} ${r}`] ?? 'idle' };
                    }),
                })),
            ],
        }]);
        draw('Hàng là l, cột là r. Đoạn chỉ có một ký tự thì không giữ được gì: f[i][i] = 0.', 1, n, [], {});
        for (const length of upTo(2, n)) {
            for (const l of upTo(1, n - length + 1)) {
                const r = l + length - 1;
                const pair = ['()', '[]'].includes(s[l] + s[r]);
                const value = (k: number) => f[l][k] + f[k + 1][r];
                const cut = upTo(l, r - 1).reduce((a, k) => (value(k) >= value(a) ? k : a), l);
                const both = pair ? f[l + 1][r - 1] + 2 : -1;
                f[l][r] = Math.max(both, value(cut));
                from[l][r] = both > value(cut) ? 0 : cut;
                const useBoth = from[l][r] === 0;
                const ends = pair
                    ? `hai đầu ${s[l]} và ${s[r]} là một cặp, được ${length > 2 ? `f[${l + 1}][${r - 1}] + 2 = ${both - 2} + 2 = ${both}` : '2'}`
                    : `hai đầu ${s[l]} và ${s[r]} không phải một cặp`;
                draw(
                    `f[${l}][${r}]: ${ends}. Chia tốt nhất ở k = ${cut}, được f[${l}][${cut}] + f[${cut + 1}][${r}] = ${f[l][cut]} + ${f[cut + 1][r]} = ${value(cut)}. Chọn ${f[l][r]}.`,
                    length, l, [l, r],
                    {
                        [`${l} ${cut}`]: useBoth ? 'mark' : 'done', [`${cut + 1} ${r}`]: useBoth ? 'mark' : 'done',
                        ...(pair && length > 2 && { [`${l + 1} ${r - 1}`]: useBoth ? 'done' : 'mark' }), [`${l} ${r}`]: 'compare',
                    },
                );
            }
        }
        const kept: number[] = [];
        const keep = (l: number, r: number) => {
            if (r <= l || !f[l][r]) return;
            if (from[l][r]) {
                keep(l, from[l][r]);
                keep(from[l][r] + 1, r);
                return;
            }
            kept.push(l);
            keep(l + 1, r - 1);
            kept.push(r);
        };
        keep(1, n);
        draw(`Xong: f[1][${n}] = ${f[1][n]}. ${kept.length ? `Giữ lại ${kept.map((i) => s[i]).join('')}` : 'Phải xóa hết'}.`, n, 1, kept, { [`1 ${n}`]: 'done' }, 'done');
    };

    const suffix = () => {
        const [n] = size;
        const s = grid[0];
        /** The suffixes in the order they have now, and what each one's place says of it. */
        let sa = upTo(0, n - 1);
        let rank: (number | string)[] = [...s];
        const lcp: (number | undefined)[] = Array(n).fill(undefined);
        interface Look { third?: string; value?: (x: number) => string | number | undefined; state?: (x: number, column: 'hang' | 'third') => ArrayState | undefined; letter?: (x: number, c: number) => ArrayState | undefined }
        const draw = (text: string, { third = 'lcp', value = (x) => lcp[x], state, letter }: Look, list = '') => step(text, [{
            head: ['sa', 'hang', third, ...names(1, n)],
            rows: sa.map((i, x) => ({
                name: String(x),
                cells: [
                    { text: String(i), state: 'idle' },
                    { text: String(rank[i]), state: state?.(x, 'hang') ?? 'idle' },
                    { text: String(value(x) ?? ''), state: state?.(x, 'third') ?? 'idle' },
                    ...upTo(0, n - 1).map((c): ArrayCell | null => (i + c < n ? { text: s[i + c], state: letter?.(x, c) ?? 'idle' } : null)),
                ],
            })),
        }], list);
        draw('Mỗi dòng là một hậu tố, sa là vị trí bắt đầu. Lúc đầu hang là chính ký tự đầu tiên.', { letter: (_, c) => (c ? 'idle' : 'mark') });
        for (let k = 1; ; k *= 2) {
            const after = (i: number) => (i + k < n ? rank[i + k] : '–');
            draw(`k = ${k}: cột sau là hang[i + ${k}], dấu – khi đã hết chuỗi. Ghép thành cặp (hang, sau).`, {
                third: 'sau', value: (x) => after(sa[x]), state: () => 'compare', letter: (_, c) => (c < 2 * k ? 'mark' : 'idle'),
            });
            // Nothing left comes before everything else.
            const key = (i: number) => [rank[i], i + k < n ? rank[i + k] : -1].map((x) => (typeof x === 'string' ? x.charCodeAt(0) : x));
            const compare = (i: number, j: number) => key(i)[0] - key(j)[0] || key(i)[1] - key(j)[1];
            sa = [...sa].sort(compare);
            const next: number[] = [];
            sa.forEach((i, x) => { next[i] = x && next[sa[x - 1]] + (compare(sa[x - 1], i) ? 1 : 0); });
            rank = next;
            const last = next[sa[n - 1]] === n - 1;
            draw(`Xếp theo cặp rồi đánh hạng lại, tức là theo ${2 * k} ký tự đầu. ${last ? 'Các hạng đều khác nhau: dừng.' : 'Còn hạng bằng nhau: nhân đôi k.'}`, {
                third: 'sau', value: () => '', state: (_, column) => (column === 'hang' ? 'compare' : undefined), letter: (_, c) => (c < 2 * k ? 'mark' : 'idle'),
            });
            if (last) break;
        }
        let h = 0;
        for (const i of upTo(0, n - 1)) {
            const x = rank[i] as number;
            if (!x) {
                h = lcp[x] = 0;
                draw(`Hậu tố ${i} ở dòng đầu, không có dòng nào ngay trên: h = 0.`, { state: (y, column) => (y === x && column === 'third' ? 'compare' : undefined) }, 'h = 0');
                continue;
            }
            const j = sa[x - 1];
            const start = h;
            while (i + h < n && j + h < n && s[i + h] === s[j + h]) h++;
            lcp[x] = h;
            draw(`Hậu tố ${i} so với hậu tố ${j} ngay trên, bắt đầu từ h = ${start}: giống nhau ${h} ký tự, lcp = ${h}.`, {
                state: (y, column) => (y === x && column === 'third' ? 'compare' : undefined),
                letter: (y, c) => (y === x || y === x - 1 ? (c < h ? 'done' : c === h ? 'compare' : undefined) : undefined),
            }, `h = ${h}${h ? `, lượt sau bắt đầu từ ${h - 1}` : ''}`);
            if (h) h--;
        }
        const most = Math.max(...(lcp as number[]));
        const best = lcp.indexOf(most);
        const found = s.slice(sa[best], sa[best] + most);
        draw(most ? `Xong: lcp lớn nhất là ${most}, dòng đầu tiên đạt được là dòng ${best}. Đoạn cần tìm là ${found}.` : 'Xong: mọi lcp đều bằng 0, không có đoạn nào lặp lại.', {
            state: (x, column) => (most && x === best && column === 'third' ? 'done' : undefined),
            letter: (x, c) => (most && (x === best || x === best - 1) && c < most ? 'done' : undefined),
        }, most ? `In ra: ${most}, ${found}` : 'In ra: 0');
    };

    ({ coins, mango, streak, paths, knapsack, assign, floyd, sos, split, brackets, suffix })[algo]();
    return steps;
}
