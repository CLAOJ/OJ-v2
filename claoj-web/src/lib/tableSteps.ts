import type { ArrayCell, ArrayState } from './arraySteps';
import { readNumbers } from './readNumbers';

export const TABLE_ALGOS = ['coins', 'mango', 'streak', 'paths', 'knapsack', 'assign', 'floyd', 'sos', 'split', 'brackets', 'euclid', 'winlose', 'grundy', 'xorbasis', 'gauss', 'suffix', 'digits', 'matpow', 'smalllarge', 'parallel', 'fft', 'lights', 'stairs', 'halves'] as const;
export type TableAlgo = (typeof TABLE_ALGOS)[number];

export interface TableInput {
    /** The numbers of the first line. */
    size: number[];
    rows: number[][];
    /** The questions of Floyd and SOS DP, or the rains of `parallel`. */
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

/** `gauss` counts remainders by this number. */
const PRIME = 7;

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
    } else if (algo === 'euclid') {
        size = take([1, 99], [0, 99]);
        rows = [];
    } else if (algo === 'winlose') {
        size = take([1, 10], [1, 3]);
        rows = line(size[1], 1, 10);
        if (new Set(rows[0]).size !== rows[0]?.length) good = false;
    } else if (algo === 'grundy') {
        size = take([1, 4]);
        rows = line(size[0], 1, 10);
    } else if (algo === 'xorbasis') {
        size = take([1, 6]);
        rows = line(size[0], 0, 63);
    } else if (algo === 'gauss') {
        size = take([1, 3], [1, 3]);
        rows = lines(size[0], ...upTo(0, size[1] || 0).map((): [number, number] => [0, PRIME - 1]));
    } else if (algo === 'digits') {
        size = take([1, 999]);
        rows = [];
    } else if (algo === 'matpow') {
        size = take([1, 16]);
        rows = [];
    } else if (algo === 'smalllarge') {
        size = take([2, 7]);
        rows = line(size[0], 1, 9);
        // Everybody's manager has a smaller number.
        rows.push(...(good ? [take(...upTo(2, size[0]).map((i): [number, number] => [1, i - 1]))] : []));
    } else if (algo === 'parallel') {
        size = take([1, 6], [1, 4], [1, 6]);
        rows = [...line(size[0], 1, size[1]), ...line(size[1], 1, 999)];
        queries = lines(size[2], [1, size[0]], [1, size[0]], [1, 9]);
        if (queries.some(([l, r]) => l > r)) good = false;
    } else if (algo === 'fft') {
        size = take([1, 4], [1, 4]);
        // The product then needs exactly 4 points, where every value is a whole number or has whole parts.
        if (size[0] + size[1] !== 4 && size[0] + size[1] !== 5) good = false;
        rows = [...line(size[0], 0, 5), ...line(size[1], 0, 5)];
    } else if (algo === 'lights') {
        size = take([1, 30], [1, 30], [1, 30], [1, 30]);
        rows = [];
    } else if (algo === 'stairs') {
        size = take([1, 5], [1, 3]);
        rows = [];
    } else if (algo === 'halves') {
        size = take([1, 6], [0, 999]);
        rows = line(size[0], 1, 99);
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

    /** The calls of extended Euclid, down to b = 0 and back up. */
    const euclid = () => {
        const calls: { a: number; b: number; x?: number; y?: number }[] = [{ a: size[0], b: size[1] }];
        while (calls[calls.length - 1].b) {
            const { a, b } = calls[calls.length - 1];
            calls.push({ a: b, b: a % b });
        }
        const last = calls.length - 1;
        const sign = (x: number) => (x < 0 ? `(${x})` : String(x));
        const draw = (text: string, known: number, now: number, up = false, list = '') => step(text, [{
            head: ['a', 'b', 'q', 'x', 'y'],
            rows: calls.map(({ a, b, x, y }, i) => row(`gọi ${i + 1}`, i > known ? Array(5).fill(undefined) : [a, b, b ? Math.floor(a / b) : undefined, x, y], (j) => {
                if (j > 2) return !up || x === undefined ? undefined : i === now ? 'compare' : i === now + 1 ? 'mark' : undefined;
                return !up && i === now && j < 2 ? 'compare' : undefined;
            })),
        }], list);
        calls.forEach(({ a, b }, i) => {
            if (b) draw(`gcd(${a}, ${b}): ${a} = ${Math.floor(a / b)} × ${b} + ${a % b}, nên gọi tiếp gcd(${b}, ${a % b}).`, i, i);
        });
        const g = calls[last].a;
        Object.assign(calls[last], { x: 1, y: 0 });
        draw(`b = 0 nên g = ${g}. Chọn x = 1, y = 0, vì ${g} × 1 + 0 × 0 = ${g}.`, last, last, true);
        for (const i of upTo(0, last - 1).reverse()) {
            const { a, b } = calls[i];
            const { x: x1, y: y1 } = calls[i + 1];
            const q = Math.floor(a / b);
            const [x, y] = [y1!, x1! - q * y1!];
            Object.assign(calls[i], { x, y });
            draw(`Trở lại lần gọi ${i + 1}: x = y1 = ${x}, y = x1 - q × y1 = ${x1} - ${q} × ${sign(y1!)} = ${y}. Kiểm tra: ${a} × ${sign(x)} + ${b} × ${sign(y)} = ${g}.`, last, i, true);
        }
        draw(`Xong: gcd(${size.join(', ')}) = ${g}, với x = ${calls[0].x} và y = ${calls[0].y}.`, last, 0, true, `g = ${g}, x = ${calls[0].x}, y = ${calls[0].y}`);
    };

    const winlose = () => {
        const [n] = size;
        const moves = [...rows[0]].sort((a, b) => a - b);
        const wins: boolean[] = [];
        const draw = (text: string, states: Record<number, ArrayState>) => step(text, [{
            title: 'Hàng trên là số sỏi. ✓: người sắp đi thắng, ✗: người sắp đi thua.',
            head: names(0, n),
            rows: [{ name: '', cells: upTo(0, n).map((i) => ({ text: i < wins.length ? (wins[i] ? '✓' : '✗') : '', state: states[i] ?? 'idle' })) }],
        }]);
        for (const x of upTo(0, n)) {
            const can = moves.filter((m) => m <= x);
            const good = can.filter((m) => !wins[x - m]);
            wins.push(good.length > 0);
            const text = !can.length ? `${x} viên: không còn nước đi, nên người sắp đi thua.`
                : good.length ? `${x} viên: lấy ${good[0]} viên thì còn ${x - good[0]}, đối thủ rơi vào trạng thái thua. Vậy ${x} viên là thắng.`
                    : `${x} viên: lấy ${can.join(', ')} viên thì còn ${can.map((m) => x - m).join(', ')}, đối thủ đều thắng. Vậy ${x} viên là thua.`;
            draw(text, { ...Object.fromEntries(can.map((m) => [x - m, wins[x - m] ? 'mark' : 'done'])), [x]: 'compare' });
        }
        draw(`Người sắp đi thua khi số sỏi là ${upTo(0, n).filter((x) => !wins[x]).join(', ')}. Bạn có thấy quy luật không?`, {});
    };

    /** Take one stone, or half of an even pile. */
    const grundy = () => {
        const piles = rows[0];
        const most = Math.max(...piles);
        const g: number[] = [];
        const draw = (text: string, states: Record<number, ArrayState>, piled: number, all = false) => {
            const bits = (x: number) => [x, x >> 1 & 1, x & 1];
            const blank = [undefined, undefined, undefined];
            step(text, [
                { title: 'Số Grundy của một đống có x viên', head: names(0, most), rows: [row('g', upTo(0, most).map((x) => g[x]), (x) => states[x])] },
                {
                    title: 'Số Grundy của từng đống và các bit của nó',
                    head: ['g', 'bit 1', 'bit 0'],
                    rows: [
                        ...piles.map((x, i) => row(`đống ${i + 1}: ${x} viên`, i < piled ? bits(g[x]) : blank, () => (piled && !all ? 'mark' : undefined))),
                        row('XOR', all ? bits(piles.reduce((a, x) => a ^ g[x], 0)) : blank, () => (all ? 'done' : undefined)),
                    ],
                },
            ]);
        };
        for (const x of upTo(0, most)) {
            const next = x ? [...new Set(x % 2 ? [x - 1] : [x - 1, x / 2])] : [];
            const reached = next.map((v) => g[v]);
            g.push(upTo(0, 2).find((v) => !reached.includes(v))!);
            draw(
                x ? `x = ${x}: đi được đến ${next.map((v) => `${v} (g = ${g[v]})`).join(' và ')}. mex{${reached.join(', ')}} = ${g[x]}, nên g(${x}) = ${g[x]}.` : 'x = 0: không còn nước đi nào. mex của tập rỗng là 0, nên g(0) = 0.',
                { ...Object.fromEntries(next.map((v) => [v, 'mark'])), [x]: 'compare' }, 0,
            );
        }
        draw('Ghi số Grundy của từng đống rồi viết ở hệ nhị phân.', Object.fromEntries(piles.map((x) => [x, 'mark'])), piles.length);
        const xor = piles.reduce((a, x) => a ^ g[x], 0);
        draw(`${piles.map((x) => g[x]).join(' XOR ')} = ${xor}, ${xor ? 'khác 0: người đi trước là An thắng.' : 'bằng 0: người đi trước là An thua, Bình thắng.'}`, {}, piles.length, true);
    };

    const xorbasis = () => {
        const width = Math.max(1, Math.max(...rows[0]).toString(2).length);
        const kept: (number | undefined)[] = Array(width).fill(undefined);
        const bits = (x: number | undefined) => [...upTo(0, width - 1).reverse().map((b) => (x === undefined ? undefined : x >> b & 1)), x];
        const draw = (text: string, x: number | undefined, bit = -1, holder: ArrayState = 'mark') => step(text, [{
            head: [...upTo(0, width - 1).reverse().map((b) => `bit ${b}`), 'số'],
            rows: [
                row('x', bits(x), (i) => (x !== undefined && i === width - 1 - bit ? 'compare' : undefined)),
                ...upTo(0, width - 1).reverse().map((b) => row(`giữ bit ${b}`, bits(kept[b]), () => (b === bit ? holder : undefined))),
            ],
        }], `h = ${kept.filter(Boolean).length}`);
        rows[0].forEach((value, i) => {
            let x = value;
            draw(`Lấy số thứ ${i + 1}: x = ${x}.`, x);
            while (x) {
                const b = x.toString(2).length - 1;
                const holder = kept[b];
                if (holder === undefined) {
                    kept[b] = x;
                    draw(`Bit cao nhất của ${x} là bit ${b}, chưa có số nào giữ: cất ${x} vào đây.`, undefined, b, 'done');
                    return;
                }
                draw(`Bit cao nhất của ${x} là bit ${b}, đã có ${holder} giữ.`, x, b);
                x ^= holder;
                draw(`Xor để xóa bit ${b}: ${x ^ holder} xor ${holder} = ${x}.`, x, b);
            }
            draw('x = 0: các số trước đã tạo được số này, nên không thêm gì.', 0);
        });
        const h = kept.filter(Boolean).length;
        draw(`Xong: xor basis có ${h} số, tạo ra được 2 mũ ${h}, tức là ${2 ** h} giá trị.`, undefined);
    };

    const gauss = () => {
        const [n, m] = size;
        const a = rows.map((r) => [...r]);
        /** The column of each pivot row. */
        const pivots: number[] = [];
        const draw = (text: string, state: (i: number, j: number) => ArrayState | undefined = () => undefined) => step(text, [{
            head: [...upTo(1, m).map((j) => `x${j}`), 'vế phải'],
            rows: a.map((r, i) => row(`hàng ${i + 1}`, r, (j) => state(i, j))),
        }], `Số hàng trụ đã xong: ${pivots.length}`);
        draw(`Mọi phép tính đều lấy phần dư khi chia cho ${PRIME}. Xét từng cột từ trái sang phải.`);
        for (const c of upTo(0, m - 1)) {
            const h = pivots.length;
            const p = a.findIndex((r, i) => i >= h && r[c] !== 0);
            if (p < 0) {
                draw(h === n ? `Không còn hàng nào để làm hàng trụ, nên x${c + 1} là ẩn tự do.` : `Cột x${c + 1}: từ hàng ${h + 1} trở xuống toàn số 0, nên x${c + 1} là ẩn tự do. Giữ nguyên hàng ${h + 1} cho cột sau.`);
                continue;
            }
            draw(`Cột x${c + 1}: hàng ${p + 1} có số ${a[p][c]} khác 0, lấy làm số trụ.`, (i, j) => (i !== p ? undefined : j === c ? 'compare' : 'mark'));
            if (p !== h) {
                [a[p], a[h]] = [a[h], a[p]];
                draw(`Đổi chỗ hàng ${p + 1} với hàng ${h + 1}, để hàng trụ nằm ở hàng ${h + 1}.`, (i) => (i === p || i === h ? 'done' : undefined));
            }
            pivots.push(c);
            const pivot = a[h][c];
            if (pivot !== 1) {
                const inverse = upTo(1, PRIME - 1).find((x) => (x * pivot) % PRIME === 1)!;
                a[h] = a[h].map((x) => (x * inverse) % PRIME);
                draw(`Nghịch đảo của ${pivot} là ${inverse}, vì ${pivot} × ${inverse} = ${pivot * inverse} dư 1. Nhân cả hàng ${h + 1} với ${inverse}.`, (i, j) => (i !== h ? undefined : j === c ? 'compare' : 'done'));
            }
            a.forEach((r, i) => {
                const times = r[c];
                if (i === h || !times) return;
                a[i] = r.map((x, j) => (((x - times * a[h][j]) % PRIME) + PRIME) % PRIME);
                draw(`Hàng ${i + 1} trừ ${times} lần hàng ${h + 1}: cột x${c + 1} của hàng ${i + 1} thành 0.`, (k, j) => (k === i ? 'done' : k !== h ? undefined : j === c ? 'compare' : 'mark'));
            });
        }
        const wrong = a.findIndex((r, i) => i >= pivots.length && r[m] !== 0);
        if (wrong >= 0) {
            draw(`Hàng ${wrong + 1} có vế trái toàn số 0 mà vế phải là ${a[wrong][m]}: hệ vô nghiệm.`, (i) => (i === wrong ? 'compare' : undefined));
            return;
        }
        const found = upTo(0, m - 1).map((c) => `x${c + 1} = ${pivots.includes(c) ? a[pivots.indexOf(c)][m] : 0}`).join(', ');
        draw(pivots.length === m ? `Mỗi cột có một số trụ, nên có đúng một nghiệm: ${found}.` : `Có ẩn tự do nên có nhiều nghiệm. Cho các ẩn tự do bằng 0 thì được ${found}.`, (i, j) => (i < pivots.length && j === m ? 'done' : undefined));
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

    const digits = () => {
        const [x] = size;
        const s = [...String(x)].map(Number);
        const d = s.length;
        /** Once x itself has a 4, no number can stay the same as x after it. */
        const four = s.indexOf(4);
        const reached = (i: number) => four < 0 || i <= four;
        const same: (number | undefined)[] = [];
        const below: (number | undefined)[] = [];
        const draw = (text: string, state: (name: 'same' | 'below', i: number) => ArrayState | undefined = () => undefined) => step(text, [{
            head: [...names(1, d), 'hết'],
            rows: [
                { name: 'x', cells: [...row('', s).cells, null] },
                { name: 'còn giống', cells: row('', upTo(0, d).map((i) => same[i]), (i) => (reached(i) ? state('same', i) : 'skip')).cells },
                { name: 'đã nhỏ hơn', cells: [null, ...row('', upTo(1, d).map((i) => below[i]), (i) => state('below', i + 1)).cells] },
            ],
        }]);
        draw(`Đếm các số từ 0 đến ${x} không có chữ số 4. Mỗi ô là số cách đặt các chữ số từ vị trí đó trở đi. Ô bên trái cần ô bên phải, nên điền từ phải sang trái.`);
        below[d] = 1;
        if (reached(d)) same[d] = 1;
        draw('Đã đặt hết các chữ số: được đúng 1 số.', (_, i) => (i === d ? 'compare' : undefined));
        for (const i of upTo(0, d - 1).reverse()) {
            if (i > 0) {
                below[i] = 9 * below[i + 1]!;
                draw(`Vị trí ${i + 1}, đã nhỏ hơn: chọn 0 đến 9, bỏ số 4, còn 9 cách. 9 × ${below[i + 1]} = ${below[i]}.`, (name, j) => (name !== 'below' ? undefined : j === i ? 'compare' : j === i + 1 ? 'mark' : undefined));
            }
            if (!reached(i)) continue;
            const smaller = upTo(0, s[i] - 1).filter((c) => c !== 4).length;
            const kept = s[i] === 4 ? 0 : same[i + 1]!;
            same[i] = smaller * below[i + 1]! + kept;
            const less = smaller ? `${smaller} chữ số nhỏ hơn ${s[i]}${s[i] > 4 ? ' (đã bỏ số 4)' : ''} chuyển sang "đã nhỏ hơn": ${smaller} × ${below[i + 1]} = ${smaller * below[i + 1]!}` : 'không có chữ số nào nhỏ hơn 0';
            draw(`Vị trí ${i + 1}, còn giống: ${less}. ${s[i] === 4 ? 'Chọn đúng 4 thì bị cấm' : `Chọn đúng ${s[i]} thì vẫn còn giống: thêm ${kept}`}. Tổng là ${same[i]}.`, (name, j) => {
                if (j === i) return name === 'same' ? 'compare' : undefined;
                return j === i + 1 && (name === 'below' ? smaller > 0 : kept > 0) ? 'mark' : undefined;
            });
        }
        draw(`Xong: dem(${x}) = ${same[0]}, tính cả số 0.`, (name, i) => (name === 'same' && i === 0 ? 'done' : undefined));
    };

    const matpow = () => {
        const [n] = size;
        const times = (a: number[][], b: number[][]) => a.map((r) => upTo(0, 1).map((j) => r[0] * b[0][j] + r[1] * b[1][j]));
        let t = [[1, 2], [1, 0]];
        let kq = [[1, 0], [0, 1]];
        let mu = n - 1;
        let power = 1;
        let reached = 0;
        const draw = (text: string, stateKq?: ArrayState, stateT?: ArrayState) => step(text, [
            { title: `kq = T mũ ${reached}`, rows: kq.map((r, i) => row(`hàng ${i + 1}`, r, () => (stateKq !== 'done' || i === 0 ? stateKq : undefined))) },
            { title: `t = T mũ ${power}`, rows: t.map((r, i) => row(`hàng ${i + 1}`, r, () => stateT)) },
        ], `mu = ${mu}`);
        draw(`Cần tính T mũ ${mu}, vì n - 1 = ${mu}. Lúc đầu kq là ma trận đơn vị, t = T.`);
        while (mu > 0) {
            if (mu % 2) {
                kq = times(kq, t);
                reached += power;
                draw(`mu = ${mu} là số lẻ: nhân kq với t.`, 'compare', 'mark');
            } else {
                draw(`mu = ${mu} là số chẵn: giữ nguyên kq.`);
            }
            t = times(t, t);
            power *= 2;
            mu = Math.floor(mu / 2);
            draw(`Nhân t với chính nó, rồi chia đôi mu, còn ${mu}.`, undefined, 'compare');
        }
        draw(`mu = 0 nên dừng. f[${n}] = kq[0][0] + kq[0][1] = ${kq[0][0]} + ${kq[0][1]} = ${kq[0][0] + kq[0][1]}.`, 'done');
    };

    const smalllarge = () => {
        const [n] = size;
        const homes = [...new Set(rows[0])].sort((a, b) => a - b);
        const dem = [new Map<number, number>(), ...rows[0].map((q) => new Map([[q, 1]]))];
        const kq: number[] = Array(n + 1).fill(0);
        let moved = 0;
        const draw = (text: string, state: (u: number) => ArrayState | undefined = () => undefined, changed = 0) => step(text, [{
            head: [...homes.map((q) => `quê ${q}`), 'kq'],
            rows: upTo(1, n).map((u) => ({
                name: `người ${u}`,
                cells: [
                    ...homes.map((q): ArrayCell => ({ text: String(dem[u].get(q) ?? ''), state: dem[u].size ? (dem[u].has(q) && state(u)) || 'idle' : 'skip' })),
                    { text: String(kq[u]), state: u === changed ? 'done' : 'idle' },
                ],
            })),
        }], `Đã chuyển ${moved} lần`);
        draw('Mỗi người giữ một tập: quê nào có bao nhiêu người trong đội. Lúc đầu, tập chỉ có chính người đó.');
        for (const i of upTo(2, n).reverse()) {
            const p = rows[1][i - 2];
            const [mine, theirs] = [dem[i].size, dem[p].size];
            const look = (u: number) => (u === i ? 'compare' : u === p ? 'mark' : undefined);
            if (mine > theirs) {
                [dem[i], dem[p]] = [dem[p], dem[i]];
                draw(`Gộp người ${i} vào quản lý ${p}: tập của ${i} có ${mine} quê, nhiều hơn ${theirs} quê của ${p}. Đổi chỗ hai tập trước.`, look);
            } else {
                draw(`Gộp người ${i} vào quản lý ${p}: tập của ${i} có ${mine} quê, không nhiều hơn ${theirs} quê của ${p}. Không cần đổi chỗ.`, look);
            }
            const pairs: string[] = [];
            const count = dem[i].size;
            for (const [q, c] of dem[i]) {
                const d = dem[p].get(q) ?? 0;
                if (d) pairs.push(`quê ${q} thêm ${c} × ${d} = ${c * d} cặp`);
                kq[p] += c * d;
                dem[p].set(q, c + d);
            }
            dem[i].clear();
            moved += count;
            draw(`Chuyển ${count} quê sang tập của ${p}: ${pairs.length ? `${pairs.join(', ')}. kq của ${p} là ${kq[p]}` : 'không có quê chung nên không thêm cặp nào'}.`, (u) => (u === p ? 'mark' : undefined), pairs.length ? p : 0);
        }
        draw(`Xong: in ra ${kq.slice(1).join(' ')}.`);
    };

    const parallel = () => {
        const [n, m, q] = size;
        const [owner, need] = rows;
        const left: number[] = Array(m).fill(1);
        const right: number[] = Array(m).fill(q + 1);
        let water: number[] = Array(n).fill(0);
        /** Whose name is on the list of which rain in this round, and what they found there. */
        let middle: (number | undefined)[] = [];
        let found: (number | undefined)[] = [];
        const draw = (text: string, rained: (j: number) => boolean = () => false, list = '') => step(text, [
            { title: 'Thửa ruộng', head: names(1, n), rows: [row('của bác', owner), row('số lít', water, (j) => (rained(j + 1) ? 'compare' : undefined))] },
            {
                title: 'Sau trận mưa thứ mấy thì đủ?',
                head: names(1, q + 1),
                rows: upTo(0, m - 1).map((i) => row(`bác ${i + 1}, cần ${need[i]}`, upTo(1, q + 1).map((t) => (t === middle[i] ? found[i] : undefined)), (k) => {
                    const t = k + 1;
                    if (t === middle[i] && found[i] === undefined) return 'compare';
                    if (t < left[i] || t > right[i]) return 'skip';
                    return left[i] === right[i] ? 'done' : 'mark';
                })),
            },
        ], list);
        draw(`Mỗi bác tìm trong khoảng từ 1 đến ${q + 1}. Cột ${q + 1} nghĩa là mưa hết vẫn không đủ.`);
        for (let round = 1; left.some((l, i) => l < right[i]); round++) {
            water = Array(n).fill(0);
            found = [];
            middle = left.map((l, i) => (l < right[i] ? Math.floor((l + right[i]) / 2) : undefined));
            const list = `Lượt ${round}`;
            draw(`Lượt ${round}: đưa các thửa về 0 lít. ${middle.map((t, i) => t && `Bác ${i + 1} chờ trận ${t}`).filter(Boolean).join(', ')}.`, undefined, list);
            queries.forEach(([l, r, x], k) => {
                const t = k + 1;
                water = water.map((w, j) => (j + 1 >= l && j + 1 <= r ? w + x : w));
                const checks = middle.flatMap((at, i) => {
                    if (at !== t) return [];
                    const total = water.reduce((sum, w, j) => (owner[j] === i + 1 ? sum + w : sum), 0);
                    found[i] = total;
                    if (total >= need[i]) right[i] = t;
                    else left[i] = t + 1;
                    return [`Bác ${i + 1} có ${total} lít, cần ${need[i]}: ${total >= need[i] ? `đủ, phải = ${t}` : `thiếu, trái = ${t + 1}`}.`];
                });
                draw(`Trận ${t}: ${l === r ? `thửa ${l}` : `mỗi thửa từ ${l} đến ${r}`} thêm ${x} lít. ${checks.join(' ') || 'Không ai chờ trận này.'}`, (j) => j >= l && j <= r, list);
            });
        }
        draw(`Khoảng của bác nào cũng chỉ còn một ô: in ra ${left.map((l) => (l <= q ? l : -1)).join(' ')}.`);
    };

    const fft = () => {
        /** A complex number: its real part, then its imaginary part. */
        type Complex = [number, number];
        const plus = (a: Complex, b: Complex): Complex => [a[0] + b[0], a[1] + b[1]];
        const times = (a: Complex, b: Complex): Complex => [a[0] * b[0] - a[1] * b[1], a[0] * b[1] + a[1] * b[0]];
        const minus = (a: Complex, b: Complex) => plus(a, times([-1, 0], b));
        const write = ([p, q]: Complex) => {
            const i = `${Math.abs(q) === 1 ? '' : Math.abs(q)}i`;
            if (!q) return String(p || 0);
            return p ? `${p}${q < 0 ? '-' : '+'}${i}` : `${q < 0 ? '-' : ''}${i}`;
        };
        /** In brackets when it cannot follow a sign as it is. */
        const part = (z: Complex) => (/[+-]/.test(write(z)) ? `(${write(z)})` : write(z));
        /** `u + v = z`, or only `u + v` when that is already how z is written. */
        const equation = (u: Complex, sign: string, v: Complex, z: Complex) => {
            const left = `${write(u)} ${sign} ${part(v)}`;
            return left.replaceAll(' ', '') === write(z) ? left : `${left} = ${write(z)}`;
        };
        const POWERS = ['', 'x', 'x²', 'x³'];
        const formula = (values: number[]) => values.flatMap((v, i) => (v ? [`${v === 1 && i ? '' : v}${POWERS[i]}`] : [])).join(' + ') || '0';

        const long = size[0] + size[1] - 1;
        const pad = (values: number[]) => upTo(0, 3).map((i): Complex => [values[i] ?? 0, 0]);
        const [a, b] = rows.map(pad);
        const blank = (): (Complex | undefined)[] => Array(4).fill(undefined);
        const cells = { a, b, half: blank(), atA: blank(), atB: blank(), product: blank(), four: blank(), c: blank() };
        type Name = keyof typeof cells;
        let halved = 'Chia đôi';
        const draw = (text: string, states: Partial<Record<Name, Partial<Record<number, ArrayState>>>> = {}) => {
            const line = (label: string, name: Name): TableRow => ({
                name: label,
                cells: cells[name].map((z, i) => ({ text: z ? write(z) : '', state: states[name]?.[i] ?? 'idle' })),
            });
            step(text, [
                { title: 'Hệ số', head: ['x⁰', 'x¹', 'x²', 'x³'], rows: [line('a', 'a'), line('b', 'b')] },
                { title: halved, head: ['C(1)', 'C(-1)', 'L(1)', 'L(-1)'], rows: [line('nửa', 'half')] },
                { title: 'Giá trị tại bốn điểm', head: ['1', 'i', '-1', '-i'], rows: [line('a', 'atA'), line('b', 'atB'), line('tích', 'product')] },
                { title: 'Hệ số của tích', head: ['x⁰', 'x¹', 'x²', 'x³'], rows: [line('4 × c', 'four'), line('c', 'c')] },
            ]);
        };

        /** The lesson's `fft` on 4 numbers, from one row of the drawing to another. */
        const turn = (from: Name, to: Name, back: boolean) => {
            const source = cells[from] as Complex[];
            cells.half = blank();
            halved = `Chia đôi ${back ? 'tích' : from}: C chẵn, L lẻ`;
            for (const odd of [0, 1]) {
                const [u, v] = [source[odd], source[odd + 2]];
                const [sum, rest] = [plus(u, v), minus(u, v)];
                cells.half[2 * odd] = sum;
                cells.half[2 * odd + 1] = rest;
                const name = 'CL'[odd];
                const start = back && !odd ? 'Đổi ngược: coi bốn tích như bốn hệ số rồi làm y hệt. ' : '';
                draw(
                    `${start}Vị trí ${odd ? 'lẻ' : 'chẵn'} của ${back ? 'tích' : from} có ${write(u)} và ${write(v)}: ${name}(1) = ${equation(u, '+', v, sum)}, ${name}(-1) = ${equation(u, '-', v, rest)}.`,
                    { [from]: { [odd]: 'mark', [odd + 2]: 'mark' }, half: { [2 * odd]: 'compare', [2 * odd + 1]: 'compare' } },
                );
            }
            const half = cells.half as Complex[];
            for (const k of [0, 1]) {
                const [even, odd] = [half[k], half[k + 2]];
                const added = k ? times([0, back ? -1 : 1], odd) : odd;
                const [sum, rest] = [plus(even, added), minus(even, added)];
                cells[to][k] = sum;
                cells[to][k + 2] = rest;
                const point = k ? 'i' : '1';
                const y = k ? '-1' : '1';
                const turned = k ? `${back ? 'Đi ngược chiều nên nhân' : 'Nhân'} L(-1) với ${back ? '-i' : 'i'} được ${write(added)}. ` : '';
                const [one, two] = back ? [`Ô x${'⁰¹'[k]}`, `ô x${'²³'[k]}`] : [`${from}(${point})`, `${from}(-${point})`];
                draw(
                    `${back ? '' : `Hai điểm ${point} và -${point} có cùng bình phương là ${y}, nên dùng chung C(${y}) và L(${y}). `}${turned}${one} = ${equation(even, '+', added, sum)}, ${two} = ${equation(even, '-', added, rest)}.`,
                    { half: { [k]: 'mark', [k + 2]: 'mark' }, [to]: { [k]: 'compare', [k + 2]: 'compare' } },
                );
            }
        };

        draw(`Nhân a = ${formula(rows[0])} với b = ${formula(rows[1])}. Tích có ${long} hệ số nên lấy n = 4, với bốn điểm 1, i, -1, -i.`);
        turn('a', 'atA', false);
        turn('b', 'atB', false);
        for (const k of [0, 1]) {
            const products = [k, k + 2].map((i) => {
                const [u, v] = [cells.atA[i]!, cells.atB[i]!];
                cells.product[i] = times(u, v);
                return `tại ${['1', 'i', '-1', '-i'][i]}: ${part(u)} × ${part(v)} = ${write(cells.product[i]!)}`;
            });
            const pair: Partial<Record<number, ArrayState>> = { [k]: 'mark', [k + 2]: 'mark' };
            draw(`Nhân từng điểm, ${products.join('; ')}.${k ? ' Nhớ rằng i² = -1.' : ''}`, { atA: pair, atB: pair, product: { [k]: 'compare', [k + 2]: 'compare' } });
        }
        turn('product', 'four', true);
        const c = cells.four.map((z) => z![0] / 4);
        cells.c = c.map((v): Complex => [v, 0]);
        draw(
            `Chia cả bốn số cho n = 4: ${c.join(', ')}. Vậy tích là ${formula(c)}.`,
            { four: { 0: 'mark', 1: 'mark', 2: 'mark', 3: 'mark' }, c: { 0: 'done', 1: 'done', 2: 'done', 3: 'done' } },
        );
    };

    const lights = () => {
        const [n, ...by] = size;
        const lcm = (a: number, b: number) => {
            let [x, y] = [a, b];
            while (y) [x, y] = [y, x % y];
            return (a / x) * b;
        };
        const [a, b, c] = by;
        const [ab, bc, ac] = [lcm(a, b), lcm(b, c), lcm(a, c)];
        const times: number[] = Array(n + 1).fill(0);
        const lit = (i: number) => by.some((d) => i % d === 0);
        const parts: string[] = [];
        let total = 0;
        const draw = (text: string, changed: (i: number) => boolean = () => false) => step(text, [{
            rows: upTo(0, Math.ceil(n / 6) - 1).map((r) => ({
                name: `${6 * r + 1}-${6 * r + 6}`,
                cells: upTo(6 * r + 1, 6 * r + 6).map((i) => (i > n ? null : {
                    text: String(i),
                    sub: String(times[i]),
                    state: changed(i) ? 'compare' : times[i] === 1 ? 'done' : times[i] || (parts.length && lit(i)) ? 'mark' : 'idle',
                })),
            })),
        }], parts.length ? `${parts.join(' ').replace(/^\+ /, '')} = ${total}` : 'Chưa cộng gì');
        draw('Số nhỏ dưới mỗi cột là số lần cột đó đã được đếm. Cột có đèn phải được đếm đúng 1 lần.');
        const count = (sign: 1 | -1, d: number, what: string) => {
            const many = Math.floor(n / d);
            for (let i = d; i <= n; i += d) times[i] += sign;
            total += sign * many;
            parts.push(`${sign > 0 ? '+' : '-'} ${many}`);
            draw(`${sign > 0 ? 'Cộng' : 'Trừ'} ${what} ${d}: có ${many} cột.`, (i) => i % d === 0);
        };
        count(1, a, `đèn đỏ, các cột chia hết cho`);
        count(1, b, `đèn xanh, các cột chia hết cho`);
        count(1, c, `đèn vàng, các cột chia hết cho`);
        count(-1, ab, `cột có cả đỏ và xanh, chia hết cho lcm(${a}, ${b}) =`);
        count(-1, bc, `cột có cả xanh và vàng, chia hết cho lcm(${b}, ${c}) =`);
        count(-1, ac, `cột có cả đỏ và vàng, chia hết cho lcm(${a}, ${c}) =`);
        count(1, lcm(ab, c), `lại cột có cả ba đèn, chia hết cho lcm(${a}, ${b}, ${c}) =`);
        draw(`Xong: cột nào có đèn cũng được đếm đúng 1 lần. Có ${total} cột có đèn.`);
    };

    const stairs = () => {
        const [n, k] = size;
        type Fraction = [number, number];
        const short = ([p, q]: Fraction): Fraction => {
            let [x, y] = [p, q];
            while (y) [x, y] = [y, x % y];
            return [p / x, q / x];
        };
        const plus = (a: Fraction, b: Fraction) => short([a[0] * b[1] + b[0] * a[1], a[1] * b[1]]);
        const write = ([p, q]: Fraction) => (q === 1 ? String(p) : `${p}/${q}`);
        const decimal = ([p, q]: Fraction) => String(Math.round((100 * p) / q) / 100).replace('.', ',');
        const E: (Fraction | undefined)[] = Array(n + 1).fill(undefined);
        E[n] = [0, 1];
        const cell = (z: Fraction | undefined, state: ArrayState = 'idle'): ArrayCell => (
            z ? { text: decimal(z), sub: z[1] === 1 ? undefined : write(z), state } : { text: '', state }
        );
        /** `at` is the step stood on, `shown` tells whether its spins are drawn. */
        const draw = (text: string, state: (i: number) => ArrayState | undefined, at = -1) => step(text, [
            { title: 'E[i]: số lượt trung bình còn lại', head: names(0, n), rows: [{ name: 'E', cells: E.map((z, i) => cell(z, state(i))) }] },
            {
                title: at < 0 ? 'Quay được' : `Đứng ở bậc ${at}, quay được`,
                head: names(1, k),
                rows: [
                    { name: 'đến bậc', cells: upTo(1, k).map((j) => ({ text: at < 0 ? '' : at + j >= n ? 'đích' : String(at + j), state: 'idle' })) },
                    { name: 'còn', cells: upTo(1, k).map((j) => (at < 0 ? cell(undefined) : cell(E[Math.min(n, at + j)], 'mark'))) },
                ],
            },
        ]);
        draw(`Đến bậc ${n} hoặc vượt quá là hết trò chơi, nên E[${n}] = 0. Tính lùi dần về bậc 0.`, (i) => (i === n ? 'compare' : undefined));
        for (let i = n - 1; i >= 0; i--) {
            const after = upTo(1, k).map((j) => E[Math.min(n, i + j)]!);
            const sum = after.reduce(plus);
            const window = (x: number): ArrayState | undefined => (x === i ? 'compare' : x > i && x <= i + k ? 'mark' : undefined);
            draw(`Đứng ở bậc ${i}: mỗi ô của vòng quay có khả năng như nhau. Xem từng ô đưa Tí đến đâu và còn mấy lượt.`, window, i);
            const mean = short([sum[0], sum[1] * k]);
            E[i] = plus([1, 1], mean);
            draw(`E[${i}] = 1 + (${after.map(write).join(' + ')}) / ${k} = 1 + ${write(mean)} = ${write(E[i]!)}. Số 1 là lượt vừa quay.`, window, i);
        }
        const answer = E[0]!;
        const exact = (100 * answer[0]) % answer[1] === 0;
        draw(`Xong: từ bậc 0, trung bình cần E[0] = ${write(answer)}${answer[1] === 1 ? '' : `, ${exact ? 'tức' : 'khoảng'} ${decimal(answer)}`} lượt quay.`, (i) => (i === 0 ? 'done' : undefined));
    };

    const halves = () => {
        const [n, s] = size;
        const [prices] = rows;
        const half = Math.floor(n / 2);
        /** A way to choose: its total, and which things as bits. */
        type Way = { sum: number; items: number };
        const lists: Way[][] = [[{ sum: 0, items: 0 }], [{ sum: 0, items: 0 }]];
        const long = [2 ** half, 2 ** (n - half)];
        let best = -1;
        const draw = (text: string, state: (list: number, i: number) => ArrayState | undefined = () => undefined, item: (i: number) => ArrayState | undefined = () => undefined) => step(text, [
            { title: `Giá các món: nửa đầu có ${half} món, nửa sau có ${n - half} món`, head: names(1, n), rows: [row('giá', prices, item)] },
            ...['A: mọi tổng của nửa đầu', 'B: mọi tổng của nửa sau'].map((title, l): Table => ({
                title,
                rows: [{ name: 'AB'[l], cells: upTo(0, long[l] - 1).map((i) => (lists[l][i] ? { text: String(lists[l][i].sum), state: state(l, i) ?? 'idle' } : null)) }],
            })),
        ], `s = ${s} · tot = ${Math.max(0, best)}`);

        draw('Chia các món thành hai nửa. Lúc đầu mỗi danh sách chỉ có tổng 0, tức là không chọn món nào.');
        prices.forEach((price, i) => {
            const l = i < half ? 0 : 1;
            const old = lists[l].length;
            lists[l].push(...lists[l].map(({ sum, items }) => ({ sum: sum + price, items: items | (1 << i) })));
            draw(`Món ${i + 1} giá ${price}: giữ ${old} tổng cũ của ${'AB'[l]}, thêm ${old} tổng mới bằng tổng cũ cộng ${price}.`, (m, j) => (m === l && j >= old ? 'mark' : undefined), (j) => (j === i ? 'mark' : undefined));
        });
        for (const l of lists) l.sort((x, y) => x.sum - y.sum);
        const [A, B] = lists;
        let j = B.length - 1;
        draw(`Sắp xếp A và B. Đi A từ nhỏ đến lớn, còn con trỏ trên B bắt đầu ở tổng lớn nhất là ${B[j].sum}.`, (l, i) => (l && i === j ? 'compare' : undefined));
        let chosen = 0;
        for (let i = 0; i < A.length; i++) {
            const x = A[i].sum;
            const look = (l: number, p: number): ArrayState | undefined => (l ? (p === j ? 'compare' : p > j ? 'skip' : undefined) : p === i ? 'compare' : undefined);
            const from = j;
            while (j >= 0 && x + B[j].sum > s) {
                draw(`${x} + ${B[j].sum} = ${x + B[j].sum}, quá ${s}: lùi con trỏ trên B. Các số sau của A không nhỏ hơn, nên không cần quay lại ${B[j].sum}.`, look);
                j--;
            }
            if (j < 0) {
                draw(`Với ${x}, không chọn gì ở nửa sau vẫn quá ${s}. Dừng.`, look);
                break;
            }
            const total = x + B[j].sum;
            const better = total > best;
            const before = Math.max(0, best);
            if (better) {
                best = total;
                chosen = A[i].items | B[j].items;
            }
            draw(`${x} + ${B[j].sum} = ${total}, không quá ${s}${from === j && i ? ', con trỏ đứng yên' : ''}. ${total > before ? `Tốt hơn ${before}, sửa tot = ${total}.` : `Không tốt hơn ${before}, giữ nguyên tot.`}`, look);
        }
        const bought = upTo(1, n).filter((i) => chosen & (1 << (i - 1)));
        draw(`Xong: tiêu được nhiều nhất ${best} đồng${bought.length ? `, mua món ${bought.join(', ')}` : ', không mua món nào'}.`, undefined, (i) => (chosen & (1 << i) ? 'done' : undefined));
    };

    ({ coins, mango, streak, paths, knapsack, assign, floyd, sos, split, brackets, euclid, winlose, grundy, xorbasis, gauss, suffix, digits, matpow, smalllarge, parallel, fft, lights, stairs, halves })[algo]();
    return steps;
}
