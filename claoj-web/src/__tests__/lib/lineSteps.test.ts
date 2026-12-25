import { lineSteps, parseStations, parseThree, threeLines, type LineAlgo, type Station } from '@/lib/lineSteps';

let seed = 5;
const random = (n: number) => {
    seed = (seed * 48271) % 2147483647;
    return seed % n;
};
const some = (count: number, low: number, high: number) => {
    const all = Array.from({ length: high - low + 1 }, (_, i) => low + i);
    return Array.from({ length: count }, () => all.splice(random(all.length), 1)[0]);
};

function randomStations(algo: LineAlgo): Station[] {
    const n = 2 + random(5);
    const x = some(n, 0, 20).sort((a, b) => a - b);
    const p = algo === 'cht' ? some(n, 1, 20).sort((a, b) => b - a) : Array.from({ length: n }, () => 1 + random(20));
    return x.map((at, i) => ({ x: at, t: random(k()), p: p[i] }));
}
const k = () => [5, 30, 100][random(3)];

/** f[i] tried over every earlier station. */
function slow(stations: Station[]) {
    const f = [0];
    for (let i = 1; i < stations.length; i++) f.push(Math.min(...stations.slice(0, i).map((s, j) => f[j] + s.t + s.p * (stations[i].x - s.x))));
    return f;
}

describe.each(['cht', 'lichao'] as const)('lineSteps %s', (algo) => {
    it('finds every f of random roads', () => {
        let dropped = 0;
        for (let round = 0; round < 1500; round++) {
            const stations = randomStations(algo);
            const { steps, lines } = lineSteps(algo, stations);
            const f = slow(stations);
            for (const s of steps) {
                expect(s.text + s.list).not.toMatch(/undefined|NaN|Infinity/);
                expect(s.states).toHaveLength(lines.length);
            }
            const last = steps.at(-1)!;
            expect(last.list).toContain(`f: ${f.join(', ')}`);
            expect(last.text).toContain(`${f.at(-1)} đồng`);
            if (last.states.includes('skip')) dropped++;
        }
        expect(dropped).toBeGreaterThan(100);
    });
});

it('gives the answers of the two lessons', () => {
    expect(lineSteps('cht', parseStations('cht', '4\n0 5 10\n3 4 6\n5 15 2\n10 0 1')!).steps.at(-1)!.text).toContain('76 đồng');
    expect(lineSteps('lichao', parseStations('lichao', '4\n0 5 6\n3 4 10\n5 15 2\n10 0 8')!).steps.at(-1)!.text).toContain('60 đồng');
});

it('keeps the lowest line for every x on the way from the root', () => {
    for (let round = 0; round < 300; round++) {
        const stations = randomStations('lichao');
        const { steps, lines } = lineSteps('lichao', stations);
        const nodes = steps.at(-1)!.tree!;
        stations.forEach((s, i) => {
            const onPath = nodes.filter((n) => n.l <= i && i <= n.r && n.line !== undefined).map((n) => lines[n.line!]);
            const best = (all: { k: number; b: number }[]) => Math.min(...all.map((d) => d.k * s.x + d.b));
            expect(best(onPath)).toBe(best(lines));
        });
    }
});

it('calls the middle line useless exactly when it is never strictly lowest', () => {
    let useless = 0;
    for (let round = 0; round < 500; round++) {
        const [k1, k2, k3] = some(3, 0, 5).sort((a, b) => b - a);
        const lines = [k1, k2, k3].map((slope) => ({ k: slope, b: random(21) }));
        const at = (i: number, x60: number) => lines[i].k * x60 + 60 * lines[i].b;
        let lowest = false;
        // Crossings are at whole numbers over 1 to 5, so steps of 1/60 fall inside every gap.
        for (let x = -30 * 60; x <= 30 * 60 && !lowest; x++) lowest = at(1, x) < at(0, x) && at(1, x) < at(2, x);
        const result = threeLines(lines);
        expect(result.useful).toBe(lowest);
        expect(result.text).toMatch(lowest ? /thấp nhất với x từ/ : /vô ích/);
        if (!lowest) useless++;
    }
    expect(useless).toBeGreaterThan(100);
});

describe('parsing', () => {
    it.each<[string, LineAlgo, string]>([
        ['nothing', 'cht', ''], ['one station', 'cht', '1\n0 1 1'], ['too many', 'lichao', `7\n${Array.from({ length: 7 }, (_, i) => `${i} 1 1`).join('\n')}`],
        ['x not rising', 'lichao', '2\n3 1 1\n3 1 1'], ['prices not falling', 'cht', '2\n0 1 5\n1 1 5'], ['a far x', 'cht', '2\n0 1 5\n21 1 4'],
        ['a free price', 'cht', '2\n0 1 5\n2 1 0'], ['a big fee', 'cht', '2\n0 100 5\n2 1 1'], ['a missing number', 'cht', '2\n0 1 5\n2 1'], ['an extra one', 'cht', '2\n0 1 5\n2 1 1 1'],
    ])('parseStations refuses %s', (_, algo, text) => {
        expect(parseStations(algo, text)).toBeNull();
    });
    it('takes any prices for Li Chao', () => {
        expect(parseStations('lichao', '2\n0 1 5\n1 1 5')).toEqual([{ x: 0, t: 1, p: 5 }, { x: 1, t: 1, p: 5 }]);
    });
    it('reads three lines, the steepest first', () => {
        expect(parseThree('3 2\n1 8\n0 15')).toEqual([{ k: 3, b: 2 }, { k: 1, b: 8 }, { k: 0, b: 15 }]);
        for (const bad of ['', '3 2\n1 8', '1 2\n3 8\n0 15', '3 2\n3 8\n0 15', '6 2\n1 8\n0 15', '3 2\n1 21\n0 15', '3 2\n1 8\n0 15 1']) expect(parseThree(bad)).toBeNull();
    });
});
