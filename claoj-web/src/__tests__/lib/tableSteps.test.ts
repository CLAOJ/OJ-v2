import { parseTable, TABLE_ALGOS, tableSteps, type TableAlgo, type TableStep } from '@/lib/tableSteps';

let seed = 17;
const random = (n: number) => {
    seed = (seed * 48271) % 2147483647;
    return seed % n;
};
const between = (low: number, high: number) => low + random(high - low + 1);
const list = <T,>(count: number, make: (i: number) => T) => Array.from({ length: count }, (_, i) => make(i));
const times = (count: number, check: () => void) => { for (let i = 0; i < count; i++) check(); };
const lines = (...rows: (number | string)[][]) => rows.map((r) => r.join(' ')).join('\n');

function run(algo: TableAlgo, text: string): TableStep[] {
    const input = parseTable(algo, text);
    if (!input) throw new Error(`refused ${algo}: ${text}`);
    const steps = tableSteps(algo, input);
    const shape = (s: TableStep) => JSON.stringify(s.tables.map((t) => [t.head?.length, t.rows.map((r) => [r.name, r.cells.length])]));
    for (const s of steps) {
        if (/undefined|NaN|Infinity/.test(JSON.stringify(s))) throw new Error(`bad value: ${algo} ${text}: ${s.text}`);
        // A table that changes size would make the page jump.
        if (shape(s) !== shape(steps[0])) throw new Error(`table changes size: ${algo} ${text}`);
    }
    return steps;
}
/** The values of a row of the last table; -1 for "no way". */
const row = (steps: TableStep[], name: string, table = 0) => steps.at(-1)!.tables[table].rows.find((r) => r.name === name)!.cells.map((c) => (c?.text === '∞' ? -1 : Number(c?.text)));
const printed = (steps: TableStep[]) => (/In ra: (.*)/.exec(steps.at(-1)!.list)?.[1] ?? '').split(', ').map(Number);
const least = (all: number[]) => Math.min(...all);

describe('tableSteps against the slow way', () => {
    it('coins', () => times(300, () => {
        const [n, k] = [between(1, 12), between(1, 4)];
        const coins = list(k, () => between(1, 14));
        const pay = (left: number): number => (left ? least(coins.filter((x) => x <= left).map((x) => 1 + pay(left - x))) : 0);
        const steps = run('coins', lines([n, k], coins));
        expect(row(steps, 'f')).toEqual(list(n + 1, (i) => (pay(i) === Infinity ? -1 : pay(i))));
        expect(steps.at(-1)!.text).toContain(`in ra ${row(steps, 'f')[n]}.`);
    }));

    it('mango', () => times(300, () => {
        const a = list(between(1, 10), () => between(1, 19));
        const pick = (i: number): number => (i >= a.length ? 0 : Math.max(pick(i + 1), a[i] + pick(i + 2)));
        const steps = run('mango', lines([a.length], a));
        expect(row(steps, 'f').at(-1)).toBe(pick(0));
        const trees = /được hái: (.*)\./.exec(steps.at(-1)!.text)![1].split(', ').map(Number);
        expect(trees.reduce((sum, i) => sum + a[i - 1], 0)).toBe(pick(0));
        trees.forEach((x, i) => { if (i) expect(x - trees[i - 1]).toBeGreaterThan(1); });
    }));

    it('streak', () => times(300, () => {
        const a = list(between(1, 10), () => between(-9, 9));
        const sum = (l: number, r: number) => a.slice(l, r + 1).reduce((x, y) => x + y, 0);
        const best = Math.max(...a.flatMap((_, l) => list(a.length - l, (d) => sum(l, l + d))));
        const [, total, l, r] = /là (-?\d+), của đoạn từ ngày (\d+) đến ngày (\d+)/.exec(run('streak', lines([a.length], a)).at(-1)!.text)!.map(Number);
        expect([total, sum(l - 1, r - 1)]).toEqual([best, best]);
    }));

    it('paths', () => times(300, () => {
        const [n, m] = [between(1, 6), between(1, 6)];
        const grid = list(n, () => list(m, () => (random(5) ? '.' : '#')).join(''));
        const go = (i: number, j: number): number => (i >= n || j >= m || grid[i][j] === '#' ? 0 : i === n - 1 && j === m - 1 ? 1 : go(i + 1, j) + go(i, j + 1));
        expect(row(run('paths', [`${n} ${m}`, ...grid].join('\n')), String(n)).at(-1)).toBe(go(0, 0));
    }));

    it('knapsack', () => times(300, () => {
        const [n, w] = [between(1, 4), between(1, 10)];
        const items = list(n, () => [between(1, 12), between(1, 24)]);
        const total = (chosen: number[][], i: number) => chosen.reduce((x, y) => x + y[i], 0);
        const best = Math.max(...list(2 ** n, (mask) => items.filter((_, i) => (mask >> i) & 1)).filter((c) => total(c, 0) <= w).map((c) => total(c, 1)));
        const steps = run('knapsack', lines([n, w], ...items));
        expect(row(steps, `Món ${n}`).at(-1)).toBe(best);
        const taken = (/đã lấy món (.*)\./.exec(steps.at(-1)!.text)?.[1].split(', ') ?? []).map((i) => items[Number(i) - 1]);
        expect(total(taken, 1)).toBe(best);
        expect(total(taken, 0)).toBeLessThanOrEqual(w);
    }));

    it('assign', () => times(200, () => {
        const n = between(2, 4);
        const a = list(n, () => list(n, () => between(1, 24)));
        const give = (i: number, used: number[]): number => (i === n ? 0 : least(list(n, (j) => j).filter((j) => !used.includes(j)).map((j) => a[i][j] + give(i + 1, [...used, j]))));
        expect(row(run('assign', lines([n], ...a)), `${n} bạn`, 1)).toEqual([give(0, [])]);
    }));

    it('floyd', () => times(300, () => {
        const [n, m, q] = [between(2, 5), between(1, 10), between(1, 4)];
        const roads = list(m, () => {
            const u = between(1, n);
            return [u, ((u - 1 + between(1, n - 1)) % n) + 1, between(1, 24)];
        });
        const asks = list(q, () => [between(1, n), between(1, n)]);
        const walk = (u: number, v: number, seen: number[]): number => (u === v ? 0 : least(roads.flatMap(([a, b, w]) => [[a, b, w], [b, a, w]]).filter(([a, b]) => a === u && !seen.includes(b)).map(([, b, w]) => w + walk(b, v, [...seen, b]))));
        const far = (u: number, v: number) => (walk(u, v, [u]) === Infinity ? -1 : walk(u, v, [u]));
        const steps = run('floyd', lines([n, m, q], ...roads, ...asks));
        expect(printed(steps)).toEqual(asks.map(([u, v]) => far(u, v)));
        for (let u = 1; u <= n; u++) expect(row(steps, String(u))).toEqual(list(n, (v) => far(u, v + 1)));
    }));

    it('sos', () => times(300, () => {
        const [k, n, q] = [between(1, 3), between(1, 8), between(1, 4)];
        const people = list(n, () => random(2 ** k));
        const clubs = list(q, () => random(2 ** k));
        const steps = run('sos', lines([k, n, q], people, clubs));
        const fit = (y: number) => people.filter((x) => (x & y) === y).length;
        expect(printed(steps)).toEqual(clubs.map(fit));
        expect(row(steps, `Bit ${k - 1}`)).toEqual(list(2 ** k, fit));
    }));

    it('euclid', () => times(400, () => {
        const [a, b] = [between(1, 99), between(0, 99)];
        const steps = run('euclid', `${a} ${b}`);
        const [, g, x, y] = /g = (\d+), x = (-?\d+), y = (-?\d+)/.exec(steps.at(-1)!.list)!.map(Number);
        expect(g).toBe(Math.max(...list(99, (i) => i + 1).filter((d) => a % d === 0 && b % d === 0)));
        expect(a * x + b * y).toBe(g);
        for (const r of steps.at(-1)!.tables[0].rows) {
            const [u, v, , p, q] = r.cells.map((c) => Number(c!.text));
            expect(u * p + v * q).toBe(g);
        }
    }));

    it('winlose', () => times(400, () => {
        const n = between(1, 10);
        const moves = list(10, (i) => i + 1).sort(() => random(3) - 1).slice(0, between(1, 3));
        const wins = (x: number): boolean => moves.some((m) => m <= x && !wins(x - m));
        expect(run('winlose', lines([n, moves.length], moves)).at(-1)!.tables[0].rows[0].cells.map((c) => c!.text === '✓')).toEqual(list(n + 1, wins));
    }));

    it('grundy', () => times(200, () => {
        // Plays the piles out, instead of using Grundy numbers.
        const seen = new Map<string, boolean>();
        const wins = (piles: number[]): boolean => {
            const key = [...piles].sort().join();
            if (!seen.has(key)) seen.set(key, piles.some((x, i) => x > 0 && [x - 1, ...(x % 2 ? [] : [x / 2])].some((y) => !wins(piles.map((v, j) => (i === j ? y : v))))));
            return seen.get(key)!;
        };
        const piles = list(between(1, 4), () => between(1, 10));
        expect(run('grundy', lines([piles.length], piles)).at(-1)!.text.includes('An thắng')).toBe(wins(piles));
    }));

    it('xorbasis', () => times(400, () => {
        const a = list(between(1, 6), () => random(2 ** between(1, 6)));
        const sums = (all: number[]) => new Set(list(2 ** all.length, (s) => all.reduce((x, v, i) => (s >> i & 1 ? x ^ v : x), 0)));
        const last = run('xorbasis', lines([a.length], a)).at(-1)!;
        const kept = last.tables[0].rows.slice(1).map((r) => r.cells.at(-1)!.text).filter(Boolean).map(Number);
        expect(sums(kept)).toEqual(sums(a));
        expect(last.text).toContain(`tức là ${sums(a).size} giá trị`);
    }));

    it('gauss', () => times(400, () => {
        const [n, m] = [between(1, 3), between(1, 3)];
        const a = list(n, () => list(m + 1, () => (random(3) ? random(7) : 0)));
        const good = list(7 ** m, (s) => list(m, (j) => Math.floor(s / 7 ** j) % 7)).filter((x) => a.every((r) => (r.slice(0, m).reduce((sum, v, j) => sum + v * x[j], 0) - r[m]) % 7 === 0));
        const { text } = run('gauss', lines([n, m], ...a)).at(-1)!;
        expect(text).toContain(good.length === 0 ? 'vô nghiệm' : good.length === 1 ? 'đúng một nghiệm' : 'nhiều nghiệm');
        if (good.length) expect(good).toContainEqual([...text.matchAll(/x\d = (\d)/g)].map((x) => Number(x[1])));
    }));

    it('split', () => times(300, () => {
        const n = between(1, 8);
        const k = between(1, Math.min(4, n));
        const a = list(n, () => between(1, 9));
        const read = (from: number, days: number): number => {
            if (!days) return from === n ? 0 : Infinity;
            return least(list(n - from, (d) => a.slice(from, from + d + 1).reduce((x, y) => x + y, 0) ** 2 + read(from + d + 1, days - 1)));
        };
        const steps = run('split', lines([n, k], a));
        expect(row(steps, `t = ${k}`).at(-1)).toBe(read(0, k));
        const days = [...steps.at(-1)!.text.matchAll(/\((.*?)\)/g)].map((d) => d[1].split(', ').map(Number));
        expect(days.flat()).toEqual(a);
        expect(days).toHaveLength(k);
        expect(days.reduce((sum, d) => sum + d.reduce((x, y) => x + y, 0) ** 2, 0)).toBe(read(0, k));
    }));

    it('brackets', () => times(400, () => {
        const s = list(between(2, 8), () => '()[]'[random(4)]);
        const right = (word: string): boolean => (word ? /\(\)|\[\]/.test(word) && right(word.replace(/\(\)|\[\]/, '')) : true);
        const best = (part: string[]) => Math.max(...list(2 ** part.length, (mask) => part.filter((_, i) => (mask >> i) & 1).join('')).filter(right).map((w) => w.length));
        const steps = run('brackets', s.join(''));
        steps.at(-1)!.tables[0].rows.slice(1).forEach((r, l) => {
            expect(r.cells.map((c) => c && Number(c.text))).toEqual(s.map((_, i) => (i < l ? null : best(s.slice(l, i + 1)))));
        });
        const kept = /Giữ lại (.*)\./.exec(steps.at(-1)!.text)?.[1] ?? '';
        expect([kept.length, right(kept)]).toEqual([best(s), true]);
        expect(steps.at(-1)!.tables[0].rows[0].cells.filter((c) => c!.state === 'done').map((c) => c!.text).join('')).toBe(kept);
    }));

    it('suffix', () => times(400, () => {
        const s = list(between(1, 8), () => 'abc'[random(between(1, 3))]).join('');
        const sorted = list(s.length, (i) => i).sort((i, j) => (s.slice(i) < s.slice(j) ? -1 : 1));
        const common = (x: string, y: string) => { let h = 0; while (h < x.length && x[h] === y[h]) h++; return h; };
        const lcp = sorted.map((i, x) => (x ? common(s.slice(sorted[x - 1]), s.slice(i)) : 0));
        const steps = run('suffix', s);
        const rows = steps.at(-1)!.tables[0].rows;
        expect(rows.map((r) => r.cells.slice(0, 3).map((c) => Number(c!.text)))).toEqual(sorted.map((i, x) => [i, x, lcp[x]]));
        const twice = list(s.length, (i) => list(s.length - i, (l) => s.slice(i, i + l + 1))).flat().filter((w) => s.indexOf(w) !== s.lastIndexOf(w));
        const best = twice.sort((x, y) => y.length - x.length || (x < y ? -1 : 1))[0];
        expect(steps.at(-1)!.list).toBe(best ? `In ra: ${best.length}, ${best}` : 'In ra: 0');
        // The letters of a row always belong to the suffix it names.
        for (const step of steps) for (const r of step.tables[0].rows) expect(r.cells.slice(3).map((c) => c?.text ?? '').join('')).toBe(s.slice(Number(r.cells[0]!.text)));
    }));

    it('digits', () => {
        for (let x = 1, right = 1; x <= 999; x++) {
            if (!String(x).includes('4')) right++;
            expect(run('digits', String(x)).at(-1)!.text).toBe(`Xong: dem(${x}) = ${right}, tính cả số 0.`);
        }
    });

    it('matpow', () => {
        const f = [1, 1];
        for (let n = 1; n <= 16; n++) {
            f[n + 1] = f[n] + 2 * f[n - 1];
            expect(run('matpow', String(n)).at(-1)!.text).toMatch(new RegExp(` = ${f[n]}\\.$`));
        }
    });

    it('smalllarge', () => times(400, () => {
        const n = between(2, 7);
        const home = list(n, () => between(1, between(1, 9)));
        const boss = [0, 0, ...list(n - 1, (i) => between(1, i + 1))];
        const above = (u: number): number[] => (u ? [u, ...above(boss[u])] : []);
        const right: number[] = Array(n).fill(0);
        for (let a = 1; a <= n; a++) for (let b = 1; b < a; b++) if (home[a - 1] === home[b - 1]) right[above(a).find((u) => above(b).includes(u))! - 1]++;
        expect(run('smalllarge', lines([n], home, boss.slice(2))).at(-1)!.text).toBe(`Xong: in ra ${right.join(' ')}.`);
    }));

    it('lights', () => times(400, () => {
        const [n, a, b, c] = [between(1, 30), between(1, 30), between(1, 9), between(1, 6)];
        const steps = run('lights', `${n} ${a} ${b} ${c}`);
        const lit = (i: number) => i % a === 0 || i % b === 0 || i % c === 0;
        const many = list(n, (i) => i + 1).filter(lit).length;
        expect(steps.at(-1)!.text).toBe(`Xong: cột nào có đèn cũng được đếm đúng 1 lần. Có ${many} cột có đèn.`);
        expect(steps.at(-1)!.list).toMatch(new RegExp(` = ${many}$`));
        const cells = steps.at(-1)!.tables[0].rows.flatMap((r) => r.cells).filter((x) => x !== null);
        expect(cells.map((x) => [x.text, x.sub, x.state])).toEqual(list(n, (i) => (lit(i + 1) ? [String(i + 1), '1', 'done'] : [String(i + 1), '0', 'idle'])));
    }));

    it('stairs', () => {
        // Every sequence of spins, each with its chance.
        const mean = (left: number, k: number): number => (left <= 0 ? 0 : 1 + list(k, (j) => mean(left - j - 1, k)).reduce((x, y) => x + y) / k);
        for (let n = 1; n <= 5; n++) {
            for (let k = 1; k <= 3; k++) {
                const [, p, q = '1'] = /E\[0\] = (\d+)(?:\/(\d+))?/.exec(run('stairs', `${n} ${k}`).at(-1)!.text)!;
                expect(Number(p) / Number(q)).toBeCloseTo(mean(n, k), 9);
            }
        }
    });

    it('halves', () => times(400, () => {
        const n = between(1, 6);
        const prices = list(n, () => between(1, between(1, 99)));
        const s = between(0, between(0, 300));
        let best = 0;
        for (let mask = 0; mask < 2 ** n; mask++) {
            const total = prices.reduce((sum, p, i) => sum + (mask & (1 << i) ? p : 0), 0);
            if (total <= s) best = Math.max(best, total);
        }
        const steps = run('halves', lines([n, s], prices));
        const last = steps.at(-1)!;
        expect(last.text.startsWith(`Xong: tiêu được nhiều nhất ${best} đồng`)).toBe(true);
        expect(last.list).toBe(`s = ${s} · tot = ${best}`);
        const bought = (/mua món ([\d, ]+)\.$/.exec(last.text)?.[1] ?? '').split(', ').filter(Boolean).map(Number);
        expect(bought.reduce((sum, i) => sum + prices[i - 1], 0)).toBe(best);
        const sorted = (name: string, table: number) => { const v = row(steps, name, table); expect(v).toEqual([...v].sort((x, y) => x - y)); };
        sorted('A', 1);
        sorted('B', 2);
    }));

    it('fft', () => times(400, () => {
        const p = between(1, 4);
        const q = between(4, 5) - p;
        if (!q) return;
        const [a, b] = [list(p, () => between(0, 5)), list(q, () => between(0, 5))];
        const right = [0, 0, 0, 0];
        a.forEach((x, i) => b.forEach((y, j) => { right[i + j] += x * y; }));
        const steps = run('fft', lines([p, q], a, b));
        expect(row(steps, 'c', 3)).toEqual(right);
        // The values at 1 and at -1 are easy to check without complex numbers.
        const at = (values: number[], x: number) => values.reduce((sum, v, i) => sum + v * x ** i, 0);
        const values = steps.at(-1)!.tables[2].rows.map((r) => [r.cells[0]!.text, r.cells[2]!.text].map(Number));
        expect(values).toEqual([a, b, right].map((v) => [at(v, 1), at(v, -1)]));
        for (const s of steps) for (const t of s.tables) for (const r of t.rows) for (const c of r.cells) expect(c!.text.length).toBeLessThanOrEqual(7);
    }));

    it('parallel', () => times(400, () => {
        const [n, m, q] = [between(1, 6), between(1, 4), between(1, 6)];
        const owner = list(n, () => between(1, m));
        const need = list(m, () => between(1, between(1, 99)));
        const rains = list(q, () => { const l = between(1, n); return [l, between(l, n), between(1, 9)]; });
        const right = need.map((p, i) => {
            let total = 0;
            const t = rains.findIndex(([l, r, x]) => { total += x * owner.filter((o, j) => o === i + 1 && j + 1 >= l && j + 1 <= r).length; return total >= p; });
            return t < 0 ? -1 : t + 1;
        });
        expect(run('parallel', lines([n, m, q], owner, need, ...rains)).at(-1)!.text).toBe(`Khoảng của bác nào cũng chỉ còn một ô: in ra ${right.join(' ')}.`);
    }));
});

it('gives the answers of the samples in the lessons', () => {
    expect(run('digits', '50').at(-1)!.text).toBe('Xong: dem(50) = 37, tính cả số 0.');
    expect(run('lights', '20 2 3 5').at(-1)!.text).toMatch(/Có 14 cột có đèn\.$/);
    expect(run('stairs', '3 2').at(-1)!.text).toBe('Xong: từ bậc 0, trung bình cần E[0] = 9/4, tức 2,25 lượt quay.');
    expect(run('halves', '5 20\n7 9 14 3 25').at(-1)!.text).toBe('Xong: tiêu được nhiều nhất 19 đồng, mua món 1, 2, 4.');
    const fft = run('fft', '3 2\n3 2 5\n1 4');
    expect(fft.at(-1)!.text).toBe('Chia cả bốn số cho n = 4: 3, 14, 13, 20. Vậy tích là 3 + 14x + 13x² + 20x³.');
    expect(fft.at(-1)!.tables[2].rows.map((r) => r.cells.map((c) => c!.text))).toEqual([['10', '-2+2i', '6', '-2-2i'], ['5', '1+4i', '-3', '1-4i'], ['50', '-10-6i', '-18', '-10+6i']]);
    expect(run('matpow', '3').at(-1)!.text).toMatch(/ = 5\.$/);
    expect(run('smalllarge', '7\n5 8 5 8 8 5 8\n1 1 2 2 3 3').at(-1)!.text).toBe('Xong: in ra 5 3 1 0 0 0 0.');
    expect(run('parallel', '4 3 3\n1 2 1 3\n10 5 100\n1 2 4\n2 4 3\n1 3 2').at(-1)!.text).toMatch(/in ra 3 2 -1\.$/);
    expect(row(run('coins', '6 3\n1 3 4'), 'f')).toEqual([0, 1, 2, 1, 1, 2, 2]);
    expect(row(run('mango', '5\n4 9 6 1 7'), 'f').at(-1)).toBe(17);
    expect(run('streak', '7\n2 -5 3 4 -1 6 -8').at(-1)!.list).toBe('kq = 12');
    expect(row(run('paths', '3 4\n....\n.#..\n....'), '3')).toEqual([1, 1, 2, 4]);
    expect(row(run('knapsack', '3 10\n6 13\n5 10\n5 10'), 'Món 3').at(-1)).toBe(20);
    expect(row(run('assign', '3\n4 2 8\n4 3 7\n3 1 6'), '3 bạn', 1)).toEqual([12]);
    expect(printed(run('floyd', '5 4 3\n1 2 4\n2 3 1\n1 3 7\n4 5 2\n1 3\n5 4\n1 5'))).toEqual([5, 2, -1]);
    expect(printed(run('sos', '3 4 3\n5 7 2 1\n1 4 0'))).toEqual([3, 2, 4]);
    expect(run('brackets', '([)]()').at(-1)!.text).toBe('Xong: f[1][6] = 4. Giữ lại ()().');
    expect(run('suffix', 'banana').at(-1)!.tables[0].rows.map((r) => r.cells[2]!.text).join('')).toBe('013002');
    expect(row(run('split', '5 3\n4 2 6 3 5'), 't = 3').at(-1)).toBe(136);
});

it.each<[TableAlgo, string]>([
    ['coins', '13 1\n1'], ['coins', '6 2\n1'], ['coins', '6 1\n0'], ['coins', '6 1\n1 1'], ['coins', '0 1\n1'], ['coins', '6 999\n1'],
    ['mango', '11\n1'], ['mango', '2\n1 20'], ['mango', '3\n1 2'], ['streak', '1\n10'], ['streak', '1\n-10'],
    ['paths', '2 2\n..\n.'], ['paths', '7 1\n.\n.\n.\n.\n.\n.\n.'], ['paths', '1 1\nS'], ['paths', '1 2\n..\n..'], ['paths', '2 2'],
    ['knapsack', '5 5\n1 1'], ['knapsack', '1 11\n1 1'], ['knapsack', '2 5\n1 1'], ['knapsack', '1 5\n0 1'], ['knapsack', '1 5\n1 25'],
    ['assign', '1\n1'], ['assign', '2\n1 2 3'], ['assign', '5\n1'], ['assign', '2\n1 2 3 0'],
    ['floyd', '3 1 1\n1 1 5\n1 2'], ['floyd', '3 1 1\n1 4 5\n1 2'], ['floyd', '3 1 1\n1 2 5'], ['floyd', '6 1 1\n1 2 5\n1 2'], ['floyd', '3 1 1\n1 2 25\n1 2'],
    ['sos', '4 1 1\n1\n1'], ['sos', '2 1 1\n4\n1'], ['sos', '2 1 1\n1\n4'], ['sos', '2 1 1\n1'],
    ['euclid', '0 5'], ['euclid', '5'], ['euclid', '100 5'], ['winlose', '5 2\n1 1'], ['winlose', '11 1\n1'], ['winlose', '5 2\n1'], ['grundy', '1\n0'], ['grundy', '5\n1 1 1 1 1'], ['xorbasis', '1\n64'], ['xorbasis', '2\n1'], ['gauss', '1 1\n7 1'], ['gauss', '4 1\n1 1'], ['gauss', '2 2\n1 1 1'],
    ['brackets', '('], ['brackets', '()()()()('], ['brackets', '(a)'], ['brackets', '() ()'], ['suffix', 'abcabcabc'], ['suffix', 'aB'], ['suffix', 'a b'], ['suffix', 'a1'],
    ['digits', '0'], ['digits', '1000'], ['digits', '5 5'], ['matpow', '0'], ['matpow', '17'],
    ['smalllarge', '1\n1'], ['smalllarge', '2\n1 10\n1'], ['smalllarge', '3\n1 1 1\n1 3'], ['smalllarge', '3\n1 1 1\n1'], ['smalllarge', '8\n1'],
    ['parallel', '2 1 1\n1 2\n5\n1 2 3'], ['parallel', '2 1 1\n1 1\n5\n2 1 3'], ['parallel', '2 1 1\n1 1\n5\n1 2 10'], ['parallel', '7 1 1\n1'], ['parallel', '2 1 1\n1 1\n0\n1 2 3'],
    ['lights', '31 2 3 5'], ['lights', '20 2 3'], ['lights', '20 0 3 5'], ['stairs', '6 2'], ['stairs', '3 4'], ['stairs', '3'], ['halves', '7 9\n1 1 1 1 1 1 1'], ['halves', '2 9\n1'], ['halves', '1 9\n100'],
    ['fft', '1 1\n1\n1'], ['fft', '3 3\n1 1 1\n1 1 1'], ['fft', '2 2\n1 6\n1 1'], ['fft', '2 2\n1 -1\n1 1'], ['fft', '2 2\n1 1\n1'], ['fft', '5 0\n1 1 1 1 1'],
    ['split', '3 4\n1 2 3'], ['split', '9 1\n1'], ['split', '3 0\n1 2 3'], ['split', '3 2\n1 2 10'], ['split', '3 x\n1 2 3'],
])('parseTable refuses %s %j', (algo, text) => {
    expect(parseTable(algo, text)).toBeNull();
});

it('refuses an empty text for every algorithm', () => {
    for (const algo of TABLE_ALGOS) expect(parseTable(algo, '')).toBeNull();
});
