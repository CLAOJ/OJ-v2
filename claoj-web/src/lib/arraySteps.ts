import { readNumbers } from './readNumbers';

export const ARRAY_ALGOS = ['prefix', 'diff', 'pair', 'window', 'bound', 'answer', 'sieve', 'linear', 'visible', 'maxima', 'sparse', 'kmp', 'zfunc', 'mo'] as const;
export type ArrayAlgo = (typeof ARRAY_ALGOS)[number];

export interface ArrayInput {
    /** The length, or the last number for the sieves. */
    n: number;
    /** The second number of the first line, when it is not a count: s, t, d or k. */
    limit: number;
    values: number[];
    queries: number[][];
    /** The text of `kmp` and `zfunc`. */
    word?: string;
}

export type ArrayState = 'idle' | 'compare' | 'mark' | 'done' | 'skip';
export interface ArrayCell { text: string; state: ArrayState; sub?: string }
export interface ArrayRow {
    name?: string;
    /** One for each column from the left; null leaves the place empty. */
    cells: (ArrayCell | null)[];
    /** Draws the values as bars. */
    bars?: boolean;
}
export interface ArrayStep {
    text: string;
    list: string;
    columns: number;
    /** The number over the first column; absent when the columns have no numbers. */
    from?: number;
    rows: ArrayRow[];
    pointers: { at: number; name: string }[];
}

/** Reads the same input as the problem in the lesson; null when it is wrong or too big to draw. */
export function parseArray(algo: ArrayAlgo, text: string): ArrayInput | null {
    if (algo === 'kmp' || algo === 'zfunc') {
        const word = text.trim();
        return /^[a-z#]{2,10}$/.test(word) ? { n: word.length, limit: 0, values: [], queries: [], word } : null;
    }
    const numbers = readNumbers(text);
    if (!numbers?.length) return null;
    let at = 0;
    const fits = (all: number[], low: number, high: number) => all.every((v) => v >= low && v <= high);
    /** The next `count` numbers if all are there and between low and high, or an empty list. */
    const take = (count: number, low: number, high: number) => {
        const all = numbers.slice(at, at + count);
        at += count;
        return all.length === count && fits(all, low, high) ? all : null;
    };

    if (algo === 'sieve' || algo === 'linear') {
        const [n] = take(1, 2, 50) ?? [];
        return n && numbers.length === 1 ? { n, limit: 0, values: [], queries: [] } : null;
    }
    const small = algo === 'prefix' || algo === 'diff' || algo === 'mo';
    const [n] = take(1, algo === 'pair' ? 2 : 1, small ? 8 : 10) ?? [];
    if (!n) return null;
    const asks = small || algo === 'bound' || algo === 'sparse';
    const [low, high] = asks ? [1, algo === 'diff' ? 5 : algo === 'mo' ? 3 : 4] : algo === 'maxima' ? [1, n] : algo === 'answer' ? [n, 999] : [1, 999];
    const [second] = algo === 'visible' ? [0] : take(1, low, high) ?? [];
    if (second === undefined) return null;
    const least = (asks && algo !== 'mo') || algo === 'maxima' ? 0 : 1;
    const values = algo === 'diff' ? [] : take(n, least, algo === 'answer' ? 40 : algo === 'mo' ? n : 99);
    if (!values || (algo === 'bound' && values.some((v, i) => i > 0 && values[i - 1] > v))) return null;

    const queries: number[][] = [];
    for (let i = 0; asks && i < second; i++) {
        const query = algo === 'bound' ? take(1, 0, 99) : take(2, 1, n);
        if (!query || query[0] > (query[1] ?? query[0])) return null;
        if (algo === 'diff') {
            const amount = take(1, 1, 20);
            if (!amount) return null;
            query.push(...amount);
        }
        queries.push(query);
    }
    return at === numbers.length ? { n, limit: asks ? 0 : second, values, queries } : null;
}

const plus = (a: number, b: number) => `${a} ${b < 0 ? '-' : '+'} ${Math.abs(b)}`;
const upTo = (l: number, r: number) => Array.from({ length: Math.max(0, r - l + 1) }, (_, i) => l + i);
const cell = (value: number | string, state: ArrayState = 'idle'): ArrayCell => ({ text: String(value), state });

/** Every step of an algorithm, with the names used in the lesson's own code. */
// shortcut: the steps are in Vietnamese only, like the lessons; translate them when lessons are.
export function arraySteps(algo: ArrayAlgo, { n, limit, values: a, queries, word = '' }: ArrayInput): ArrayStep[] {
    const steps: ArrayStep[] = [];
    const out: number[] = [];
    const answers = () => (out.length ? `In ra: ${out.join(', ')}` : '');
    const step = (text: string, rows: ArrayRow[], more: Partial<ArrayStep> = {}) => {
        const columns = more.columns ?? n;
        steps.push({ text, list: answers(), rows, from: 0, ...more, columns, pointers: (more.pointers ?? []).filter((p) => p.at < columns) });
    };
    /** Numbers 1 to `last`, ten in a row. */
    const table = (text: string, last: number, draw: (x: number) => ArrayCell, list: string) => {
        const rows = upTo(0, Math.ceil(last / 10) - 1).map((r) => ({ cells: upTo(1, 10).map((c) => (10 * r + c <= last ? draw(10 * r + c) : null)) }));
        step(text, rows, { columns: 10, from: undefined, list });
    };

    const prefix = () => {
        const p = [0];
        const draw = (text: string, stateA: (i: number) => ArrayState, stateP: (i: number) => ArrayState) => step(text, [
            { name: 'a', cells: [null, ...a.map((v, i) => cell(v, stateA(i + 1)))] },
            { name: 'p', cells: upTo(0, n).map((i) => (i < p.length ? cell(p[i], stateP(i)) : cell('', 'idle'))) },
        ], { columns: n + 1 });
        draw('Đặt p[0] = 0.', () => 'idle', (i) => (i ? 'idle' : 'done'));
        for (const i of upTo(1, n)) {
            p.push(p[i - 1] + a[i - 1]);
            draw(`p[${i}] = p[${i - 1}] + a[${i}] = ${p[i - 1]} + ${a[i - 1]} = ${p[i]}.`, (j) => (j === i ? 'compare' : 'idle'), (j) => (j === i ? 'done' : j === i - 1 ? 'compare' : 'idle'));
        }
        for (const [l, r] of queries) {
            out.push(p[r] - p[l - 1]);
            draw(`Tổng từ ${l} đến ${r}: p[${r}] - p[${l - 1}] = ${p[r]} - ${p[l - 1]} = ${p[r] - p[l - 1]}.`, (j) => (j >= l && j <= r ? 'mark' : 'idle'), (j) => (j === r || j === l - 1 ? 'compare' : 'idle'));
        }
    };

    const diff = () => {
        const d: number[] = Array(n + 2).fill(0);
        const draw = (text: string, busy: number[]) => step(text, [
            { name: 'd', cells: upTo(1, n + 1).map((i) => cell(d[i], busy.includes(i) ? 'compare' : 'idle')) },
            { name: 'số ly nước', cells: upTo(1, n).map((i) => (i <= out.length ? cell(out[i - 1], 'done') : cell(''))) },
        ], { columns: n + 1, from: 1 });
        draw('Lúc đầu mọi dấu mốc đều bằng 0.', []);
        for (const [l, r, k] of queries) {
            d[l] += k;
            d[r + 1] -= k;
            draw(`Tưới từ chậu ${l} đến chậu ${r}, mỗi chậu ${k} ly: cộng ${k} vào d[${l}], trừ ${k} ở d[${r + 1}].`, [l, r + 1]);
        }
        let water = 0;
        for (const i of upTo(1, n)) {
            const sum = plus(water, d[i]);
            water += d[i];
            out.push(water);
            draw(`Cộng dồn đến chậu ${i}: nuoc = ${sum} = ${water}.`, [i]);
        }
    };

    const pair = () => {
        const sorted = [...a].sort((x, y) => x - y);
        let [i, j] = [0, n - 1];
        const draw = (text: string, state: ArrayState) => step(
            text,
            [{ name: 'a', cells: sorted.map((v, c) => cell(v, c < i || c > j ? 'skip' : c === i || c === j ? state : 'idle')) }],
            { pointers: [{ at: i, name: 'i' }, { at: j, name: 'j' }] },
        );
        draw(`Sắp xếp tăng dần. Cần tìm hai thanh có tổng ${limit}.`, 'idle');
        while (i < j) {
            const total = sorted[i] + sorted[j];
            const sum = `a[${i}] + a[${j}] = ${sorted[i]} + ${sorted[j]} = ${total}`;
            if (total === limit) return draw(`${sum}: đúng bằng ${limit}, in ra YES.`, 'done');
            if (total < limit) {
                draw(`${sum}, nhỏ hơn ${limit}: bỏ thanh ngắn nhất, tăng i.`, 'compare');
                i++;
            } else {
                draw(`${sum}, lớn hơn ${limit}: bỏ thanh dài nhất, giảm j.`, 'compare');
                j--;
            }
        }
        draw('i và j gặp nhau, không còn cặp nào: in ra NO.', 'idle');
    };

    const window = () => {
        let [total, left, best] = [0, 0, 0];
        let bestEnd = -1;
        const draw = (text: string, right: number, list = `tong = ${total} · kq = ${best}`) => step(
            text,
            [{ name: 'a', cells: a.map((v, i) => cell(v, right < 0 ? (i <= bestEnd && i > bestEnd - best ? 'done' : 'idle') : i < left ? 'skip' : i > right ? 'idle' : i === right ? 'compare' : 'mark')) }],
            { list, pointers: right < 0 ? [] : [{ at: left, name: 'trai' }, { at: right, name: 'phai' }] },
        );
        draw(`Tìm đoạn dài nhất có tổng không quá ${limit}. Lúc đầu đoạn rỗng.`, -1);
        for (const right of upTo(0, n - 1)) {
            total += a[right];
            let text = `Thêm a[${right}] = ${a[right]}: tong = ${total}`;
            while (total > limit) {
                draw(`${text}, vượt quá ${limit}.`, right);
                total -= a[left];
                text = `Bỏ a[${left}] = ${a[left]}: tong = ${total}`;
                left++;
            }
            if (right - left + 1 > best) {
                best = right - left + 1;
                bestEnd = right;
            }
            draw(`${text}, không quá ${limit}. Đoạn dài ${right - left + 1}, kq = ${best}.`, right);
        }
        out.push(best);
        draw(`Xong: đoạn dài nhất có ${best} phần tử.`, -1, answers());
    };

    const bound = () => {
        for (const [x] of queries) {
            let [left, right] = [0, n];
            const draw = (text: string, mid = -1) => step(
                `x = ${x}. ${text}`,
                [{ name: 'a', cells: [...a.map((v, i) => cell(v, i === mid ? 'compare' : i < left ? 'done' : i >= right ? 'skip' : 'idle')), null] }],
                { columns: n + 1, pointers: [{ at: left, name: 'trai' }, ...(mid < 0 ? [] : [{ at: mid, name: 'giua' }]), { at: right, name: 'phai' }] },
            );
            draw(`Đáp án nằm từ trai = 0 đến phai = ${n}.`);
            while (left < right) {
                const mid = Math.floor((left + right) / 2);
                const small = a[mid] <= x;
                draw(`giua = ${mid}, a[${mid}] = ${a[mid]} ${small ? 'không lớn hơn' : 'lớn hơn'} ${x}: đặt ${small ? `trai = ${mid + 1}` : `phai = ${mid}`}.`, mid);
                if (small) left = mid + 1;
                else right = mid;
            }
            out.push(left);
            draw(`trai = phai = ${left}: có ${left} số không vượt quá ${x}.`);
        }
    };

    const answer = () => {
        const most = Math.max(...a);
        let [left, right] = [1, most];
        const draw = (text: string, now = 0) => table(
            text,
            most,
            (v) => cell(v, v === now ? 'mark' : v < left ? 'compare' : v >= right ? 'done' : 'idle'),
            out.length ? answers() : `trai = ${left} · phai = ${right}`,
        );
        draw(`Mỗi ô là một giá trị v. Đọc ${most} trang mỗi ngày thì quyển nào cũng xong trong một ngày, chắc chắn kịp.`);
        while (left < right) {
            const v = Math.floor((left + right) / 2);
            const days = a.map((x) => Math.ceil(x / v));
            const total = days.reduce((x, y) => x + y, 0);
            const good = total <= limit;
            draw(`Thử v = ${v}: cần ${n > 1 ? `${days.join(' + ')} = ` : ''}${total} ngày, ${good ? `kịp trong ${limit} ngày. Mọi v lớn hơn cũng kịp, đặt phai = ${v}` : `quá ${limit} ngày. Mọi v nhỏ hơn cũng không kịp, đặt trai = ${v + 1}`}.`, v);
            if (good) right = v;
            else left = v + 1;
        }
        out.push(left);
        draw(`trai = phai = ${left}: v nhỏ nhất là ${left}.`);
    };

    const sieve = () => {
        const crossed: boolean[] = Array(n + 1).fill(false);
        const draw = (text: string, state: (x: number) => ArrayState | undefined) => table(
            text, n, (x) => cell(x, state(x) ?? (x === 1 || crossed[x] ? 'skip' : 'idle')), '',
        );
        draw('Bỏ số 1. Các số còn lại đều chưa bị gạch.', () => undefined);
        let i = 2;
        const known = (x: number) => (x > 1 && x < i && !crossed[x] ? 'done' : undefined);
        for (; i * i <= n; i++) {
            if (crossed[i]) {
                draw(`${i} đã bị gạch: bỏ qua.`, (x) => (x === i ? 'compare' : known(x)));
                continue;
            }
            draw(`${i} chưa bị gạch: ${i} là số nguyên tố.`, (x) => (x === i ? 'compare' : known(x)));
            const fresh = upTo(i * i, n).filter((x) => x % i === 0 && !crossed[x]);
            fresh.forEach((x) => { crossed[x] = true; });
            draw(`Gạch các bội của ${i}, bắt đầu từ ${i} × ${i} = ${i * i}. ${fresh.length ? `Mới bị gạch: ${fresh.join(', ')}` : 'Các số này đều đã bị gạch'}.`, (x) => (x === i ? 'compare' : fresh.includes(x) ? 'mark' : known(x)));
        }
        draw(`${i} × ${i} = ${i * i} vượt quá ${n}: dừng. Các số chưa bị gạch đều là số nguyên tố.`, (x) => (x > 1 && !crossed[x] ? 'done' : undefined));
    };

    const linear = () => {
        const least: number[] = Array(n + 1).fill(0);
        const primes: number[] = [];
        const draw = (text: string, now: number, fresh: number[] = []) => table(
            text, n,
            (x) => ({
                ...cell(x, x === now ? 'compare' : fresh.includes(x) ? 'mark' : primes.includes(x) ? 'done' : x === 1 || least[x] ? 'skip' : 'idle'),
                sub: least[x] ? String(least[x]) : undefined,
            }),
            `nguyenTo: ${primes.join(', ') || 'rỗng'}`,
        );
        draw('Số nhỏ bên dưới mỗi số là uoc, tức ước nguyên tố nhỏ nhất. Lúc đầu chưa có gì.', 0);
        for (const i of upTo(2, n)) {
            const isPrime = least[i] === 0;
            if (isPrime) {
                least[i] = i;
                primes.push(i);
            }
            const fresh: number[] = [];
            let stop = '';
            for (const p of primes) {
                if (p > least[i]) stop = `Dừng vì ${p} > uoc[${i}].`;
                else if (i * p > n) stop = `Dừng vì ${i} × ${p} = ${i * p} vượt quá ${n}.`;
                if (stop) break;
                least[i * p] = p;
                fresh.push(i * p);
            }
            const crossed = fresh.map((x) => `${i} × ${least[x]} = ${x}`).join(', ');
            draw([
                isPrime ? `i = ${i} chưa bị gạch: là số nguyên tố.` : `i = ${i}, uoc[${i}] = ${least[i]}.`,
                ...(crossed ? [`Gạch ${crossed}.`] : []),
                ...(stop ? [stop] : []),
            ].join(' '), i, fresh);
        }
        draw(`Xong: có ${primes.length} số nguyên tố, mỗi số khác bị gạch đúng một lần.`, 0);
    };

    const visible = () => {
        const stack: number[] = [];
        const draw = (text: string, now: number, seen = 0) => step(text, [
            { name: 'chiều cao', bars: true, cells: a.map((v, c) => cell(v, c + 1 === now ? 'compare' : c + 1 === seen ? 'done' : stack.includes(c + 1) ? 'mark' : c + 1 < now || !now ? 'skip' : 'idle')) },
            { name: 'nhìn thấy', cells: a.map((_, c) => cell(out[c] ?? '')) },
        ], { from: 1, list: now ? `Stack: ${stack.join(', ') || 'rỗng'}` : answers() });
        for (const i of upTo(1, n)) {
            const height = a[i - 1];
            while (stack.length && a[stack[stack.length - 1] - 1] <= height) {
                const top = stack[stack.length - 1];
                draw(`Bạn ${i} cao ${height}. Đỉnh stack là bạn ${top} cao ${a[top - 1]}, không cao hơn: bỏ bạn ${top}.`, i);
                stack.pop();
            }
            const top = stack[stack.length - 1];
            out.push(top ?? 0);
            stack.push(i);
            draw(top === undefined
                ? `Bạn ${i} cao ${height}. Stack rỗng nên không thấy ai, ghi 0. Thêm bạn ${i} vào stack.`
                : `Bạn ${i} cao ${height}. Đỉnh stack là bạn ${top} cao ${a[top - 1]}: bạn ${i} nhìn thấy bạn ${top}. Thêm bạn ${i} vào stack.`, i, top);
        }
        draw('Xong: mỗi bạn vào stack một lần và bị bỏ nhiều nhất một lần.', 0);
    };

    const maxima = () => {
        const deque: number[] = [];
        const draw = (text: string, now: number, best = -1) => step(
            text,
            [{ name: 'nhiệt độ', bars: true, cells: a.map((v, i) => cell(v, i === best ? 'done' : i === now ? 'compare' : deque.includes(i) ? 'mark' : i < now ? 'skip' : 'idle')) }],
            { list: [`Deque: ${deque.join(', ') || 'rỗng'}`, answers()].filter(Boolean).join(' · ') },
        );
        for (const i of upTo(0, n - 1)) {
            while (deque.length && a[deque[deque.length - 1]] <= a[i]) {
                const back = deque[deque.length - 1];
                draw(`a[${i}] = ${a[i]} đến. Cuối deque là a[${back}] = ${a[back]}, không lớn hơn: bỏ vị trí ${back}.`, i);
                deque.pop();
            }
            deque.push(i);
            let text = `Thêm vị trí ${i} vào cuối deque.`;
            if (deque[0] <= i - limit) text += ` Vị trí ${deque.shift()} đã ra khỏi đoạn: bỏ ở đầu.`;
            if (i < limit - 1) {
                draw(`${text} Chưa đủ ${limit} ngày.`, i);
                continue;
            }
            out.push(a[deque[0]]);
            draw(`${text} Từ ${i - limit + 1} đến ${i}, lớn nhất là a[${deque[0]}] = ${a[deque[0]]} ở đầu deque.`, i, deque[0]);
        }
    };

    const sparse = () => {
        /** least[k][i] is for the 2^k numbers from i, counted from 1. */
        const least = [[0, ...a]];
        const rows = Math.floor(Math.log2(n));
        const draw = (text: string, state: (k: number, i: number) => ArrayState | undefined) => step(
            text,
            upTo(0, rows).map((k) => ({
                name: `k = ${k}, đoạn dài ${2 ** k}`,
                cells: upTo(1, n - 2 ** k + 1).map((i) => cell(least[k]?.[i] ?? '', state(k, i))),
            })),
            { from: 1 },
        );
        draw('Hàng k = 0 là dãy ban đầu.', () => undefined);
        for (const k of upTo(1, rows)) {
            const half = 2 ** (k - 1);
            least.push([0]);
            for (const i of upTo(1, n - 2 * half + 1)) {
                const [x, y] = [least[k - 1][i], least[k - 1][i + half]];
                least[k].push(Math.min(x, y));
                draw(
                    `nho[${k}][${i}] = min(nho[${k - 1}][${i}], nho[${k - 1}][${i + half}]) = min(${x}, ${y}) = ${least[k][i]}.`,
                    (r, c) => (r === k && c === i ? 'done' : r === k - 1 && (c === i || c === i + half) ? 'compare' : undefined),
                );
            }
        }
        for (const [l, r] of queries) {
            const k = Math.floor(Math.log2(r - l + 1));
            const second = r - 2 ** k + 1;
            const [x, y] = [least[k][l], least[k][second]];
            out.push(Math.min(x, y));
            draw(
                `Hỏi từ ${l} đến ${r}: dai = ${r - l + 1} nên k = ${k}. min(nho[${k}][${l}], nho[${k}][${second}]) = min(${x}, ${y}) = ${Math.min(x, y)}.`,
                (row, c) => (row === k && (c === l || c === second) ? 'compare' : row === 0 && c >= l && c <= r ? 'mark' : undefined),
            );
        }
    };

    const kmp = () => {
        const s = ` ${word}`;
        const pi = [0, 0];
        /** The start of the text, laid so that its next letter is under letter i. */
        const draw = (text: string, i: number, k: number, state: ArrayState, used = 0) => step(text, [
            { name: 's', cells: upTo(1, n).map((j) => cell(s[j], j === i ? state : j < i && j >= i - k ? 'mark' : 'idle')) },
            { name: 'phần đầu của s, đặt cho thẳng với đoạn đang khớp', cells: upTo(1, n).map((j) => (i && j <= i && j >= i - k ? cell(s[j - i + k + 1], j === i ? state : 'mark') : null)) },
            { name: 'pi', cells: upTo(1, n).map((j) => cell(pi[j] ?? '', j === used ? 'compare' : 'idle')) },
        ], { from: 1, list: `k = ${used ? pi[used] : pi[i] ?? k}` });
        draw('pi[1] = 0: không tính cả đoạn từ đầu đến vị trí đang xét.', 0, 0, 'idle');
        let k = 0;
        for (const i of upTo(2, n)) {
            while (k > 0 && s[k + 1] !== s[i]) {
                draw(`i = ${i}: s[${k + 1}] = ${s[k + 1]} khác s[${i}] = ${s[i]}. Lùi về đoạn ngắn hơn: k = pi[${k}] = ${pi[k]}.`, i, k, 'compare', k);
                k = pi[k];
            }
            const same = s[k + 1] === s[i];
            pi.push(same ? k + 1 : 0);
            draw(same
                ? `i = ${i}: s[${k + 1}] và s[${i}] đều là ${s[i]}, nối dài được: k = ${k + 1}, pi[${i}] = ${k + 1}.`
                : `i = ${i}: s[1] = ${s[1]} khác s[${i}] = ${s[i]}, và k đã bằng 0: pi[${i}] = 0.`, i, k, same ? 'done' : 'compare');
            k = pi[i];
        }
        step(k ? `Xong: pi[${n}] = ${k}, nên ${k} ký tự đầu giống ${k} ký tự cuối.` : `Xong: pi[${n}] = 0, không có đoạn nào vừa ở đầu vừa ở cuối.`, [
            { name: 's', cells: upTo(1, n).map((j) => cell(s[j], j <= k || j > n - k ? 'done' : 'idle')) },
            { name: 'phần đầu của s, đặt cho thẳng với đoạn đang khớp', cells: upTo(1, n).map((j) => (j > n - k ? cell(s[j - n + k], 'done') : null)) },
            { name: 'pi', cells: upTo(1, n).map((j) => cell(pi[j], j === n ? 'done' : 'idle')) },
        ], { from: 1, list: `pi: ${pi.slice(1).join(', ')}` });
    };

    const zfunc = () => {
        const z: (number | undefined)[] = [];
        let [l, r, total] = [0, 0, 0];
        const draw = (text: string, i: number, k: number, next: ArrayState = 'idle', used = 0) => step(text, [
            { name: 's', cells: [...upTo(0, n - 1).map((j) => cell(word[j], i && j >= i && j < i + k ? 'done' : i && j === i + k && next !== 'idle' ? next : j >= l && j < r ? 'mark' : 'idle')), null] },
            { name: 'phần đầu của s, đặt cho thẳng với vị trí i', cells: upTo(0, n).map((j) => (i && j >= i && j <= i + k && j < n && (j < i + k || next !== 'idle') ? cell(word[j - i], j < i + k ? 'done' : next) : null)) },
            { name: 'z', cells: [...upTo(0, n - 1).map((j) => cell(z[j] ?? '', used && j === used ? 'compare' : 'idle')), null] },
        ], { columns: n + 1, list: out.length ? answers() : `tong = ${total}`, pointers: [...(i ? [{ at: i, name: 'i' }] : []), ...(r ? [{ at: l, name: 'l' }, { at: r, name: 'r' }] : [])] });
        draw('Vị trí 0 là cả chuỗi so với chính nó nên không cần tính. Bắt đầu từ i = 1.', 0, 0);
        for (const i of upTo(1, n - 1)) {
            let k = 0;
            if (i < r) {
                const known = z[i - l] ?? 0;
                k = Math.min(r - i, known);
                draw(`i = ${i} nằm trong đoạn đã so, ứng với vị trí i - l = ${i - l} ở phần đầu. Bắt đầu với min(r - i, z[${i - l}]) = min(${r - i}, ${known}) = ${k}.`, i, k, 'idle', i - l);
            }
            while (i + k < n && word[k] === word[i + k]) {
                draw(`i = ${i}: s[${k}] và s[${i + k}] đều là ${word[k]}, khớp được ${k + 1} ký tự.`, i, k, 'compare');
                k++;
            }
            const why = i + k < n ? `s[${k}] = ${word[k]} khác s[${i + k}] = ${word[i + k]}` : 'đã đến cuối chuỗi';
            z[i] = k;
            total += k;
            const further = i + k > r;
            if (further) [l, r] = [i, i + k];
            draw(`i = ${i}: ${why}, dừng. z[${i}] = ${k}.${further ? ` Vị trí đã so xa nhất tăng lên: đặt l = ${l}, r = ${r}.` : ''}`, i, k, i + k < n ? 'compare' : 'idle');
        }
        out.push(total);
        draw(`Xong: tổng các z[i] là ${total}.`, 0, 0);
    };

    const mo = () => {
        const count: number[] = Array(n + 1).fill(0);
        const size = Math.floor(Math.sqrt(n));
        const block = (i: number) => Math.floor(i / size);
        const order = queries.map(([x, y], i) => ({ x, y, i })).sort((p, q) => block(p.x) - block(q.x) || p.y - q.y);
        let [l, r, pairs] = [1, 0, 0];
        const draw = (text: string, now = 0, state: ArrayState = 'mark', list = `soCach = ${pairs}`) => step(text, [
            { name: 'a: màu của từng chiếc', cells: upTo(1, n).map((i) => cell(a[i - 1], i === now ? state : i >= l && i <= r ? 'mark' : 'idle')) },
            { name: 'dem: đang có bao nhiêu chiếc của mỗi màu', cells: upTo(1, n).map((c) => cell(count[c], now && a[now - 1] === c ? 'compare' : 'idle')) },
        ], { from: 1, list, pointers: r ? [{ at: l - 1, name: 'l' }, { at: r - 1, name: 'r' }] : [] });
        const add = (i: number) => {
            const c = a[i - 1];
            pairs += count[c]++;
            draw(`Thêm chiếc ${i} màu ${c}: đang có ${count[c] - 1} chiếc cùng màu, soCach = ${pairs - count[c] + 1} + ${count[c] - 1} = ${pairs}.`, i, 'done');
        };
        const drop = (i: number) => {
            const c = a[i - 1];
            pairs -= --count[c];
            draw(`Bớt chiếc ${i} màu ${c}: còn ${count[c]} chiếc cùng màu, soCach = ${pairs + count[c]} - ${count[c]} = ${pairs}.`, i, 'skip');
        };
        draw(`Khối dài B = ${size}. Xếp câu hỏi theo khối chứa l, cùng khối thì theo r: ${order.map(({ x, y }) => `[${x}, ${y}]`).join(', ')}.`);
        for (const { x, y, i } of order) {
            while (l > x) add(--l);
            while (r < y) add(++r);
            while (l < x) drop(l++);
            while (r > y) drop(r--);
            out[i] = pairs;
            draw(`Đoạn đang giữ đúng là [${x}, ${y}]: đáp án của câu hỏi ${i + 1} là ${pairs}.`);
        }
        draw('Xong: in các đáp án theo thứ tự câu hỏi lúc đầu.', 0, 'mark', answers());
    };

    ({ prefix, diff, pair, window, bound, answer, sieve, linear, visible, maxima, sparse, kmp, zfunc, mo })[algo]();
    return steps;
}
