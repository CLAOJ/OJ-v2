import { ARRAY_ALGOS, arraySteps, parseArray, type ArrayAlgo, type ArrayStep } from '@/lib/arraySteps';

let seed = 3;
const random = (n: number) => {
    seed = (seed * 48271) % 2147483647;
    return seed % n;
};
const some = (count: number, low: number, high: number) => Array.from({ length: count }, () => low + random(high - low + 1));
const range = (l: number, r: number) => Array.from({ length: Math.max(0, r - l + 1) }, (_, i) => l + i);
const segment = (n: number) => {
    const l = 1 + random(n);
    return [l, l + random(n - l + 1)];
};
const sum = (all: number[]) => all.reduce((a, b) => a + b, 0);

function run(algo: ArrayAlgo, lines: (number | string)[][]): ArrayStep[] {
    const text = lines.map((line) => line.join(' ')).join('\n');
    const input = parseArray(algo, text);
    if (!input) throw new Error(`refused ${algo}: ${text}`);
    const steps = arraySteps(algo, input);
    for (const s of steps) {
        expect(JSON.stringify(s)).not.toMatch(/undefined|NaN|Infinity|null,"text"/);
        for (const p of s.pointers) expect(p.at >= 0 && p.at < s.columns).toBe(true);
        for (const row of s.rows) expect(row.cells.length).toBeLessThanOrEqual(s.columns);
    }
    return steps;
}
const printed = (steps: ArrayStep[]) => (/In ra: (.+)$/.exec(steps.at(-1)!.list)?.[1] ?? '').split(', ').map(Number);
const primes = (n: number) => range(2, n).filter((x) => range(2, x - 1).every((d) => x % d));
const times = (count: number, check: () => void) => { for (let i = 0; i < count; i++) check(); };

describe('arraySteps against the slow way', () => {
    it('prefix', () => times(200, () => {
        const a = some(1 + random(8), 0, 99);
        const queries = Array.from({ length: 1 + random(4) }, () => segment(a.length));
        expect(printed(run('prefix', [[a.length, queries.length], a, ...queries]))).toEqual(queries.map(([l, r]) => sum(a.slice(l - 1, r))));
    }));
    it('diff', () => times(200, () => {
        const n = 1 + random(8);
        const events = Array.from({ length: 1 + random(5) }, () => [...segment(n), 1 + random(20)]);
        expect(printed(run('diff', [[n, events.length], ...events]))).toEqual(range(1, n).map((i) => sum(events.filter(([l, r]) => l <= i && i <= r).map((e) => e[2]))));
    }));
    it('pair', () => {
        let found = 0;
        times(300, () => {
            const a = some(2 + random(9), 1, 20);
            const s = 2 + random(40);
            const exists = a.some((x, i) => a.some((y, j) => i < j && x + y === s));
            const last = run('pair', [[a.length, s], a]).at(-1)!;
            expect(last.text).toContain(exists ? 'YES' : 'NO');
            if (exists) found++;
        });
        expect(found).toBeGreaterThan(50);
        expect(found).toBeLessThan(250);
    });
    it('window', () => times(300, () => {
        const a = some(1 + random(10), 1, 12);
        const t = 1 + random(30);
        const best = Math.max(0, ...a.flatMap((_, l) => a.map((_, r) => (l <= r && sum(a.slice(l, r + 1)) <= t ? r - l + 1 : 0))));
        expect(printed(run('window', [[a.length, t], a]))).toEqual([best]);
    }));
    it('bound', () => times(300, () => {
        const a = some(1 + random(10), 0, 15).sort((x, y) => x - y);
        const xs = some(1 + random(4), 0, 16);
        const steps = run('bound', [[a.length, xs.length], a, xs]);
        expect(printed(steps)).toEqual(xs.map((x) => a.filter((v) => v <= x).length));
        // Never calls a cell known before it is, nor wrongly.
        for (const s of steps) {
            const x = Number(/^x = (\d+)/.exec(s.text)![1]);
            s.rows[0].cells.forEach((c) => {
                if (c?.state === 'done') expect(Number(c.text)).toBeLessThanOrEqual(x);
                if (c?.state === 'skip') expect(Number(c.text)).toBeGreaterThan(x);
            });
        }
    }));
    it('answer', () => times(300, () => {
        const a = some(1 + random(6), 1, 40);
        const d = a.length + random(20);
        const good = (v: number) => sum(a.map((x) => Math.ceil(x / v))) <= d;
        const steps = run('answer', [[a.length, d], a]);
        expect(printed(steps)).toEqual([range(1, 40).find(good)]);
        for (const c of steps.at(-1)!.rows.flatMap((r) => r.cells)) if (c) expect(c.state).toBe(good(Number(c.text)) ? 'done' : 'compare');
    }));
    it.each(['sieve', 'linear'] as const)('%s for every n', (algo) => {
        for (const n of range(2, 50)) {
            const steps = run(algo, [[n]]);
            const cells = steps.at(-1)!.rows.flatMap((r) => r.cells).filter((c) => c !== null);
            expect(cells.filter((c) => c.state === 'done').map((c) => Number(c.text))).toEqual(primes(n));
            if (algo === 'linear') {
                for (const c of cells.slice(1)) expect(c.sub).toBe(String(range(2, n).find((d) => Number(c.text) % d === 0)));
                // Each number that is not prime is crossed out exactly once.
                expect(sum(steps.map((s) => (s.text.match(/ = \d+/g) ?? []).length))).toBeGreaterThanOrEqual(n - 1 - primes(n).length);
                expect(sum(steps.map((s) => s.rows.flatMap((r) => r.cells).filter((c) => c?.state === 'mark').length))).toBe(n - 1 - primes(n).length);
            }
        }
    });
    it('visible', () => times(300, () => {
        const a = some(1 + random(10), 1, 9);
        const seen = a.map((x, i) => range(0, i - 1).reverse().find((j) => a[j] > x));
        expect(printed(run('visible', [[a.length], a]))).toEqual(seen.map((j) => (j === undefined ? 0 : j + 1)));
    }));
    it('maxima', () => times(300, () => {
        const a = some(1 + random(10), 0, 9);
        const k = 1 + random(a.length);
        expect(printed(run('maxima', [[a.length, k], a]))).toEqual(range(0, a.length - k).map((i) => Math.max(...a.slice(i, i + k))));
    }));
    it('sparse', () => times(200, () => {
        const a = some(1 + random(10), 0, 99);
        const queries = Array.from({ length: 1 + random(4) }, () => segment(a.length));
        const steps = run('sparse', [[a.length, queries.length], a, ...queries]);
        expect(printed(steps)).toEqual(queries.map(([l, r]) => Math.min(...a.slice(l - 1, r))));
        steps.at(-1)!.rows.forEach((row, k) => expect(row.cells.map((c) => Number(c!.text))).toEqual(range(0, a.length - 2 ** k).map((i) => Math.min(...a.slice(i, i + 2 ** k)))));
    }));
    it('mo keeps the right range and answers in the first order', () => times(400, () => {
        const n = 1 + random(8);
        const a = some(n, 1, 1 + random(n));
        const queries = range(1, 1 + random(3)).map(() => segment(n));
        const pairs = (l: number, r: number) => sum(range(l, r).map((i) => range(i + 1, r).filter((j) => a[i - 1] === a[j - 1]).length));
        const steps = run('mo', [[n, queries.length], a, ...queries]);
        expect(steps.length).toBeLessThanOrEqual(40);
        expect(printed(steps)).toEqual(queries.map(([l, r]) => pairs(l, r)));
        for (const s of steps.slice(1, -1)) {
            const [l, r] = ['l', 'r'].map((name) => (s.pointers.find((p) => p.name === name)?.at ?? -1) + 1);
            expect(s.list).toBe(`soCach = ${l ? pairs(l, r) : 0}`);
            s.rows[1].cells.forEach((c, i) => expect(Number(c!.text)).toBe(l ? a.slice(l - 1, r).filter((x) => x === i + 1).length : 0));
        }
    }));
    it.each(['kmp', 'zfunc'] as const)('%s', (algo) => times(400, () => {
        const s = some(2 + random(9), 0, 1 + random(2)).map((c) => 'ab#'[c]).join('');
        const steps = run(algo, [[s]]);
        const last = steps.at(-1)!.rows[2].cells.slice(0, s.length).map((c) => c!.text);
        if (algo === 'kmp') {
            expect(last.map(Number)).toEqual(range(1, s.length).map((i) => Math.max(...range(0, i - 1).filter((k) => s.slice(0, k) === s.slice(i - k, i)))));
        } else {
            const z = range(1, s.length - 1).map((i) => Math.max(...range(0, s.length - i).filter((k) => s.slice(0, k) === s.slice(i, i + k))));
            expect(last).toEqual(['', ...z.map(String)]);
            expect(printed(steps)).toEqual([sum(z)]);
        }
        // Letters said to match must be the same as the ones above them.
        for (const step of steps) step.rows[1].cells.forEach((c, i) => { if (c && c.state !== 'compare' && c.state !== 'idle') expect(c.text).toBe(s[i]); });
    }));
});

it('gives the answers printed in the lessons', () => {
    expect(printed(run('diff', [[5, 2], [1, 3, 2], [2, 5, 1]]))).toEqual([2, 3, 3, 1, 1]);
    expect(run('pair', [[5, 13], [8, 3, 11, 5, 6]]).at(-1)!.text).toContain('YES');
    expect(printed(run('window', [[6, 10], [4, 2, 3, 1, 5, 6]]))).toEqual([4]);
    expect(printed(run('bound', [[6, 3], [2, 4, 4, 7, 9, 10], [4, 1, 8]]))).toEqual([3, 0, 4]);
    expect(printed(run('answer', [[3, 6], [30, 11, 20]]))).toEqual([11]);
    expect(printed(run('visible', [[6], [5, 3, 4, 4, 1, 6]]))).toEqual([0, 1, 1, 1, 4, 0]);
    expect(run('kmp', [['ababaca']]).at(-1)!.list).toBe('pi: 0, 0, 1, 2, 3, 0, 1');
    expect(run('kmp', [['aa#aaa']]).at(-1)!.list).toBe('pi: 0, 1, 0, 1, 2, 2');
    expect(printed(run('zfunc', [['abacabab']]))).toEqual([6]);
    expect(printed(run('mo', [[6, 3], [1, 2, 1, 1, 2, 3], [1, 4], [2, 5], [5, 6]]))).toEqual([3, 2, 0]);
    expect(printed(run('maxima', [[7, 3], [30, 28, 31, 29, 27, 26, 33]]))).toEqual([31, 31, 31, 29, 33]);
});

it.each<[ArrayAlgo, string]>([
    ['prefix', '2 1\n1 2\n2 1'], ['prefix', '2 1\n1 2\n0 1'], ['prefix', '2 1\n1 2\n1 3'], ['prefix', '9 1\n1 2 3 4 5 6 7 8 9\n1 1'], ['prefix', '2 5\n1 2\n1 1\n1 1\n1 1\n1 1\n1 1'], ['prefix', '2 1\n1 100\n1 1'], ['prefix', '2 1\n1 2\n1 1 1'],
    ['diff', '2 1\n1 2 0'], ['diff', '2 1\n1 2'], ['diff', '2 1\n1 2 21'], ['pair', '1 5\n3'], ['pair', '2 5\n3'], ['pair', '2 5\n0 3'], ['window', '2 0\n3 4'], ['window', '11 5\n1 1 1 1 1 1 1 1 1 1 1'],
    ['kmp', 'a'], ['kmp', 'abcabcabcab'], ['kmp', 'aB'], ['kmp', 'a b'], ['zfunc', 'a1'], ['mo', '9 1\n1 1 1 1 1 1 1 1 1\n1 1'], ['mo', '2 4\n1 1\n1 1\n1 1\n1 1\n1 1'], ['mo', '2 1\n1 3\n1 2'], ['mo', '2 1\n0 1\n1 2'], ['mo', '2 1\n1 1\n2 1'],
    ['bound', '3 1\n1 3 2\n2'], ['bound', '3 2\n1 2 3\n2'], ['answer', '3 2\n1 2 3'], ['answer', '1 2\n41'], ['sieve', '1'], ['sieve', '51'], ['sieve', '20 3'], ['linear', ''], ['visible', '2\n1'], ['visible', '2\n1 a'], ['maxima', '3 4\n1 2 3'], ['maxima', '3 0\n1 2 3'],
])('parseArray refuses %s %j', (algo, text) => {
    expect(parseArray(algo, text)).toBeNull();
});

it('refuses an empty text for every algorithm', () => {
    for (const algo of ARRAY_ALGOS) expect(parseArray(algo, '')).toBeNull();
});
