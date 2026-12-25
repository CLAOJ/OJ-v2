import { graphSteps, labelPlaces, parseGraphInput, GRAPH_ALGOS, type GraphAlgo, type GraphInput } from '@/lib/graphSteps';

const run = (algo: GraphAlgo, text: string, start = 1) => {
    const input = parseGraphInput(algo, text);
    if (!input) throw new Error(`refused: ${text}`);
    const steps = graphSteps(algo, input, start);
    return { steps, last: steps[steps.length - 1] };
};
const labels = (step: { nodes: { label?: string }[] }) => step.nodes.map((n) => n.label);

// The same small generator every run, so a failure can be repeated.
let seed = 7;
const random = (n: number) => {
    seed = (seed * 48271) % 2147483647;
    return seed % n;
};
function randomInput(directed: boolean, low: number, high: number): GraphInput {
    const n = 2 + random(6);
    const pairs: number[][] = [];
    for (let u = 1; u <= n; u++) for (let v = 1; v <= n; v++) if (directed ? u !== v : u < v) pairs.push([u, v]);
    pairs.sort(() => random(3) - 1);
    return { n, rows: pairs.slice(0, 1 + random(12)).map(([u, v]) => [u, v, low + random(high - low + 1)]) };
}
/** All shortest distances by Floyd; index 0 is unused. */
function floyd({ n, rows }: GraphInput, directed: boolean, weight = (w: number) => w) {
    const d = Array.from({ length: n + 1 }, (_, i) => Array.from({ length: n + 1 }, (_, j) => (i === j ? 0 : Infinity)));
    for (const [u, v, w] of rows) {
        d[u][v] = Math.min(d[u][v], weight(w));
        if (!directed) d[v][u] = Math.min(d[v][u], weight(w));
    }
    for (let k = 1; k <= n; k++) for (let i = 1; i <= n; i++) for (let j = 1; j <= n; j++) d[i][j] = Math.min(d[i][j], d[i][k] + d[k][j]);
    return d;
}
const shown = (d: number[]) => d.slice(1).map((x) => (x === Infinity ? '∞' : String(x)));
const inputs = (directed: boolean, low = 1, high = 9) => Array.from({ length: 200 }, () => randomInput(directed, low, high));

describe('graphSteps on random graphs', () => {
    it.each(GRAPH_ALGOS.filter((a) => a !== 'dsu'))('%s never writes undefined and ends with nothing in hand', (algo) => {
        for (const input of inputs(algo === 'topo' || algo === 'bellman')) {
            const steps = graphSteps(algo, input, 1);
            for (const s of steps) expect(JSON.stringify([s.text, s.list ?? ''])).not.toMatch(/undefined|NaN|Infinity/);
            expect(steps[steps.length - 1].nodes.some((n) => n.state === 'compare' || n.state === 'mark')).toBe(false);
        }
    });

    it.each(['dfs', 'stack', 'bfs'] as const)('%s finishes exactly the vertices it can reach', (algo) => {
        for (const input of inputs(false)) {
            const start = 1 + random(input.n);
            const steps = graphSteps(algo, input, start);
            const hops = floyd(input, false, () => 1)[start];
            const last = steps[steps.length - 1];
            expect(last.nodes.map((x) => x.state === 'done')).toEqual(hops.slice(1).map((x) => x < Infinity));
            if (algo === 'bfs') expect(labels(last)).toEqual(shown(hops));
        }
    });

    it('dijkstra ends on the shortest distances', () => {
        for (const input of inputs(false)) {
            const start = 1 + random(input.n);
            const steps = graphSteps('dijkstra', input, start);
            expect(labels(steps[steps.length - 1])).toEqual(shown(floyd(input, false)[start]));
        }
    });

    it('bellman finds the distances, or a negative cycle exactly when one can be reached', () => {
        let cycles = 0;
        for (const input of inputs(true, -4, 9)) {
            const d = floyd(input, true);
            const reached = d[1].some((x, v) => v > 0 && x < Infinity && d[v][v] < 0);
            const steps = graphSteps('bellman', input, 1);
            const last = steps[steps.length - 1];
            expect(/chu trình âm/.test(last.text)).toBe(reached);
            if (reached) cycles++;
            else expect(labels(last)).toEqual(shown(d[1]));
        }
        expect(cycles).toBeGreaterThan(20);
    });

    it('topo puts every edge forward, or reports a cycle', () => {
        let cycles = 0;
        for (const input of inputs(true)) {
            const d = floyd(input, true);
            const cycle = input.rows.some(([u, v]) => d[v][u] < Infinity);
            const steps = graphSteps('topo', input, 1);
            const last = steps[steps.length - 1];
            expect(/chu trình/.test(last.text)).toBe(cycle);
            if (cycle) cycles++;
            else {
                const order = /Thứ tự: ([\d, ]+)/.exec(last.list ?? '')![1].split(', ').map(Number);
                expect([...order].sort()).toEqual(Array.from({ length: input.n }, (_, i) => i + 1));
                for (const [u, v] of input.rows) expect(order.indexOf(u)).toBeLessThan(order.indexOf(v));
            }
        }
        expect(cycles).toBeGreaterThan(20);
    });

    it('kruskal picks a tree of the least total', () => {
        for (const input of inputs(false)) {
            const { n, rows } = input;
            // Prim, from every set of joined vertices at once.
            let total = 0;
            const inside = new Set([1]);
            for (;;) {
                const next = rows.filter(([u, v]) => inside.has(u) !== inside.has(v)).sort((a, b) => a[2] - b[2])[0];
                if (!next) break;
                total += next[2];
                inside.add(next[0]).add(next[1]);
            }
            const last = graphSteps('kruskal', input, 1).at(-1)!;
            const picked = last.edges.filter((e) => e.state === 'done');
            if (inside.size === n) {
                expect(picked).toHaveLength(n - 1);
                expect(last.text).toContain(`tổng là ${total}.`);
            } else expect(last.text).toContain('không có cây khung');
        }
    });

    it('dsu keeps the right groups and sizes', () => {
        for (let k = 0; k < 200; k++) {
            const n = 2 + random(7);
            const rows = Array.from({ length: 1 + random(12) }, () => (random(4) ? [1, 1 + random(n), 1 + random(n)] : [2, 1 + random(n)]));
            const group = Array.from({ length: n + 1 }, (_, i) => i);
            const answers: number[] = [];
            for (const [type, u, v] of rows) {
                if (type === 2) answers.push(group.filter((g, i) => i > 0 && g === group[u]).length);
                else {
                    const [a, b] = [group[u], group[v]];
                    group.forEach((g, i) => { if (g === a) group[i] = b; });
                }
            }
            const steps = graphSteps('dsu', { n, rows }, 1);
            const last = steps.at(-1)!;
            const up = Array.from({ length: n + 1 }, (_, i) => i);
            last.edges.forEach((e) => { up[e.from] = e.to; });
            const root = (u: number): number => (up[u] === u ? u : root(up[u]));
            for (let u = 1; u <= n; u++) for (let v = 1; v <= n; v++) expect(root(u) === root(v)).toBe(group[u] === group[v]);
            for (let u = 1; u <= n; u++) if (up[u] === u) expect(last.nodes[u - 1].label).toBe(String(group.filter((g, i) => i > 0 && g === group[u]).length));
            if (answers.length) expect(last.list).toContain(`In ra: ${answers.join(', ')}`);
            for (const s of steps) expect(new Set(s.nodes.map((p) => `${p.x} ${p.y}`)).size).toBe(n);
        }
    });
});

describe('graphSteps on the lessons\' own examples', () => {
    it('visits in the order of the DFS figure', () => {
        expect(run('dfs', '5 5\n1 4\n4 2\n2 1\n2 5\n1 3').last.list).toBe('Thứ tự thăm: 1, 4, 2, 5, 3');
    });
    it('throws away the old pair (10, 2)', () => {
        const { steps, last } = run('dijkstra', '4 4\n1 2 10\n1 3 2\n3 2 3\n2 4 4');
        expect(steps.some((s) => s.text.startsWith('Lấy (10, 2) ra: cặp cũ'))).toBe(true);
        expect(labels(last)).toEqual(['0', '5', '2', '9']);
    });
    it('needs one pass, or three when the edges come in reverse', () => {
        const edges = ['1 2 2', '1 3 5', '3 2 -4', '2 4 3', '3 4 1'];
        const passes = (rows: string[]) => new Set(run('bellman', `4 5\n${rows.join('\n')}`).steps.map((s) => /^Lượt (\d)/.exec(s.list ?? '')?.[1])).size;
        expect(run('bellman', `4 5\n${edges.join('\n')}`).steps.at(-1)!.nodes[3].label).toBe('4');
        expect(passes([...edges].reverse())).toBeGreaterThan(passes(edges));
    });
    it('stops Kruskal at four roads costing 16', () => {
        const { last } = run('kruskal', '5 7\n1 2 4\n1 3 2\n2 3 3\n2 4 6\n3 4 7\n3 5 8\n4 5 5');
        expect(last.text).toContain('tổng là 16.');
        expect(last.edges.filter((e) => e.state === 'skip')).toHaveLength(1);
    });
    it('answers the friends example', () => {
        expect(run('dsu', '5 6\n1 1 2\n2 1\n1 3 4\n1 2 4\n2 3\n2 5').last.list).toContain('In ra: 2, 4, 1');
    });
});

describe('parseGraphInput', () => {
    it.each<[string, GraphAlgo, string]>([
        ['nothing', 'dfs', ''],
        ['one vertex', 'dfs', '1 0'],
        ['too many vertices', 'dfs', '9 1\n1 2'],
        ['no edges', 'dfs', '3 0'],
        ['too many edges', 'topo', `8 15\n${Array.from({ length: 15 }, (_, i) => `${(i % 7) + 1} 8`).join('\n')}`],
        ['a missing edge', 'dfs', '3 2\n1 2'],
        ['an extra number', 'dfs', '3 1\n1 2 5'],
        ['a missing weight', 'dijkstra', '3 1\n1 2'],
        ['a vertex out of range', 'dfs', '3 1\n1 4'],
        ['vertex 0', 'dfs', '3 1\n0 1'],
        ['a loop', 'dfs', '3 1\n2 2'],
        ['the same edge twice', 'dfs', '3 2\n1 2\n2 1'],
        ['a negative weight for Dijkstra', 'dijkstra', '3 1\n1 2 -1'],
        ['a big weight', 'bellman', '3 1\n1 2 100'],
        ['words', 'dfs', '3 1\n1 b'],
        ['an unknown DSU event', 'dsu', '3 1\n3 1'],
        ['a cut DSU event', 'dsu', '3 1\n1 2'],
        ['too few DSU events', 'dsu', '3 2\n2 1'],
        ['too many DSU events', 'dsu', '3 1\n2 1\n2 2'],
    ])('refuses %s', (_, algo, text) => {
        expect(parseGraphInput(algo, text)).toBeNull();
    });
    it('takes both directions of a directed pair and negative weights', () => {
        expect(parseGraphInput('bellman', '2 2\r\n1 2 -3\r\n2 1 4\r\n')).toEqual({ n: 2, rows: [[1, 2, -3], [2, 1, 4]] });
    });
});

describe('labelPlaces', () => {
    it('moves a label off a crossing', () => {
        const [[x, y], [a, b]] = labelPlaces([[0, 0, 200, 0], [100, -100, 100, 100]]);
        expect(y).toBeCloseTo(0);
        expect(a).toBeCloseTo(100);
        expect(Math.abs(x - 100)).toBeGreaterThanOrEqual(17);
        expect(Math.abs(b)).toBeGreaterThanOrEqual(17);
    });
    it('stays in the middle when nothing is near, or the line is short', () => {
        expect(labelPlaces([[0, 0, 100, 0]])).toEqual([[50, 0]]);
        expect(labelPlaces([[0, 0, 10, 0], [5, -5, 5, 5]])[0]).toEqual([5, 0]);
    });
});
