import { NET_ALGOS, netSteps, parseNet, type NetAlgo, type NetInput } from '@/lib/netSteps';

const run = (algo: NetAlgo, text: string) => {
    const input = parseNet(algo, text);
    if (!input) throw new Error(`refused: ${text}`);
    return netSteps(algo, input);
};
const texts = (algo: NetAlgo, text: string) => run(algo, text).map((s) => s.text);
const check = (good: boolean, input: NetInput, what: unknown) => {
    if (!good) throw new Error(`${JSON.stringify(input)} gave ${JSON.stringify(what)}`);
};

// The same small generator every run, so a failure can be repeated.
let seed = 11;
const random = (n: number) => {
    seed = (seed * 48271) % 2147483647;
    return seed % n;
};
const repeat = (count: number, make: () => number[]) => Array.from({ length: count }, make);
const unique = (rows: number[][]) => [...new Map(rows.map((r) => [r.join(), r])).values()];
const write = ({ n, m, caps, rows }: NetInput, algo: NetAlgo) => {
    if (algo === 'twosat') return [`${n} ${rows.length}`, ...rows.map(([k, a, b]) => `${['sang', 'khac', 'cung'][k]} ${a} ${b}`)].join('\n');
    const head = algo === 'truck' ? [n, rows.length, ...caps] : algo === 'euler' ? [rows.length] : algo === 'matching' || algo === 'flow' ? [n, m, rows.length] : [n, rows.length];
    return [head, algo === 'truck' ? [] : caps, ...rows].map((r) => r.join(' ')).join('\n');
};
function randomInput(algo: NetAlgo): NetInput {
    for (;;) {
        const sides = algo === 'matching' || algo === 'flow';
        const n = sides || algo === 'twosat' ? 1 + random(4) : 2 + random(7);
        const m = sides ? 1 + random(4) : 0;
        const caps = algo === 'truck' ? [1 + random(random(2) ? 60 : 250)] : algo === 'flow' ? Array.from({ length: n + m }, () => random(random(2) ? 3 : 10)) : [];
        const high = algo === 'twosat' ? 6 : 12;
        let rows = repeat(1 + random(high), () => (algo === 'twosat'
            ? [random(3), 1 + random(n), 1 + random(n)]
            : [1 + random(n), 1 + random(sides ? m : n), ...(algo === 'truck' ? [1 + random(40), 1 + random(random(2) ? 5 : 99)] : [])]));
        if (algo !== 'bridge' && algo !== 'euler' && algo !== 'twosat') rows = unique(rows);
        const input = parseNet(algo, write({ n, m, caps, rows }, algo));
        if (input) return input;
    }
}
const inputs = (algo: NetAlgo) => Array.from({ length: 300 }, () => randomInput(algo));
const range = (n: number) => Array.from({ length: n }, (_, i) => i + 1);
/** Which vertices reach which, by Floyd. */
function reach(n: number, edges: number[][]) {
    const can = range(n + 1).map((_, i) => range(n + 1).map((__, j) => i === j));
    for (const [u, v] of edges) can[u][v] = true;
    for (const k of range(n)) for (const i of range(n)) for (const j of range(n)) can[i][j] ||= can[i][k] && can[k][j];
    return can;
}
const both = (edges: number[][]) => [...edges, ...edges.map(([u, v]) => [v, u])];

describe('netSteps on random data', () => {
    it.each(NET_ALGOS)('%s writes whole sentences and draws inside the picture', (algo) => {
        for (const input of inputs(algo)) {
            for (const s of netSteps(algo, input)) {
                check(!/undefined|NaN|Infinity|(^|[^\d])-1/.test(`${s.text.replace('in ra -1', '')} ${s.list ?? ''} ${s.nodes.map((x) => x.label)} ${s.edges.map((e) => e.label)}`), input, s.text);
                check(s.nodes.every(({ x, y }) => x >= 20 && x <= 340 && y >= 20 && y <= 250), input, s.nodes);
                // Every edge stays clear of the vertices it does not touch.
                for (const { from, to } of s.edges) {
                    const [a, b] = [s.nodes[from - 1], s.nodes[to - 1]];
                    if (from === to) continue;
                    s.nodes.forEach((p, i) => {
                        if (i === from - 1 || i === to - 1) return;
                        const t = Math.max(0, Math.min(1, ((p.x - a.x) * (b.x - a.x) + (p.y - a.y) * (b.y - a.y)) / ((b.x - a.x) ** 2 + (b.y - a.y) ** 2)));
                        check(Math.hypot(p.x - a.x - t * (b.x - a.x), p.y - a.y - t * (b.y - a.y)) > 18, input, [from, to, i + 1]);
                    });
                }
            }
        }
    });

    it('truck finds the heaviest load in time', () => {
        let late = 0;
        for (const input of inputs('truck')) {
            const { n, caps: [most], rows } = input;
            // The slow way: Floyd for every load.
            const fits = rows.map((r) => r[3]).filter((x) => {
                const d = range(n + 1).map((_, i) => range(n + 1).map((__, j) => (i === j ? 0 : Infinity)));
                for (const [u, v, t, c] of rows) if (c >= x) d[u][v] = d[v][u] = t;
                for (const k of range(n)) for (const i of range(n)) for (const j of range(n)) d[i][j] = Math.min(d[i][j], d[i][k] + d[k][j]);
                return d[1][n] <= most;
            });
            const last = netSteps('truck', input).at(-1)!;
            if (!fits.length) {
                late++;
                check(last.text === 'Xong: mức nào cũng không kịp giờ, in ra -1.', input, last.text);
                continue;
            }
            const [, x, route, time] = /nhiều nhất (\d+) tấn, theo đường (.*) hết (\d+) phút/.exec(last.text) ?? [];
            const cities = route.split(' → ').map(Number);
            const roads = cities.slice(1).map((v, i) => rows.find(([a, b]) => (a === v && b === cities[i]) || (b === v && a === cities[i]))!);
            check(cities[0] === 1 && cities.at(-1) === n && Number(x) === Math.max(...fits) && Number(time) <= most
                && roads.every((r) => r[3] >= Number(x)) && roads.reduce((sum, r) => sum + r[2], 0) === Number(time), input, last.text);
        }
        expect(late).toBeGreaterThan(20);
        expect(late).toBeLessThan(280);
    });

    it('truck gives the answer of the sample in the lesson', () => {
        expect(texts('truck', '4 5 10\n1 2 3 8\n2 4 4 5\n1 3 6 9\n3 4 5 9\n2 3 2 7').at(-1)).toBe('Xong: chở được nhiều nhất 7 tấn, theo đường 1 → 2 → 3 → 4 hết 10 phút.');
    });

    it('scc groups the vertices that reach each other, in topological order', () => {
        for (const input of inputs('scc')) {
            const can = reach(input.n, input.rows);
            const last = netSteps('scc', input).at(-1)!;
            const group = last.nodes.map((x) => Number(x.label));
            for (const u of range(input.n)) for (const v of range(input.n)) check((group[u - 1] === group[v - 1]) === (can[u][v] && can[v][u]), input, group);
            for (const [u, v] of input.rows) check(group[u - 1] <= group[v - 1], input, group);
            const largest = Math.max(...group.map((g) => group.filter((x) => x === g).length));
            check(last.text.includes(`có ${new Set(group).size} nhóm, nhóm đông nhất có ${largest} đỉnh`), input, last.text);
        }
    });

    it('bridge finds what really cuts the graph', () => {
        const parts = (vertices: number[], edges: number[][]) => {
            const can = reach(8, both(edges));
            return vertices.filter((v) => !vertices.some((u) => u < v && can[u][v])).length;
        };
        for (const input of inputs('bridge')) {
            const all = range(input.n);
            const now = parts(all, input.rows);
            const last = netSteps('bridge', input).at(-1)!;
            const cuts = all.filter((v) => parts(all.filter((u) => u !== v), input.rows.filter((r) => !r.includes(v))) > now);
            const bridges = input.rows.filter((_, e) => parts(all, input.rows.filter((__, i) => i !== e)) > now);
            check(last.text === `Xong: có ${cuts.length} khớp và ${bridges.length} cầu.`, input, last.text);
            check(all.every((v) => (last.nodes[v - 1].state === 'done') === cuts.includes(v)), input, cuts);
            check(input.rows.every((r, e) => (last.edges[e].state === 'done') === bridges.includes(r)), input, bridges);
        }
    });

    it('matching makes as many pairs as can be made', () => {
        const best = (rows: number[][], u: number, taken: number[]): number => (u > 5 ? 0 : Math.max(
            best(rows, u + 1, taken),
            ...rows.filter(([a, v]) => a === u && !taken.includes(v)).map(([, v]) => 1 + best(rows, u + 1, [...taken, v])),
        ));
        for (const input of inputs('matching')) {
            const last = netSteps('matching', input).at(-1)!;
            const pairs = last.edges.filter((e) => e.state === 'done');
            check(pairs.length === best(input.rows, 1, []), input, last.text);
            check(new Set(pairs.flatMap((e) => [e.from, e.to])).size === 2 * pairs.length, input, pairs);
            check(last.text.includes(`${pairs.length} cặp`), input, last.text);
        }
    });

    it('flow reaches the smallest cut, and shows one of that size', () => {
        for (const input of inputs('flow')) {
            const { n, m, caps, rows } = input;
            // Pick the students on the source's side; each shift then goes where it is cheaper.
            const least = Math.min(...Array.from({ length: 2 ** n }, (_, set) => {
                const near = (i: number) => Boolean(set & (1 << (i - 1)));
                const students = range(n).reduce((sum, i) => sum + (near(i) ? 0 : caps[i - 1]), 0);
                return range(m).reduce((sum, j) => sum + Math.min(caps[n + j - 1], rows.filter(([i, x]) => x === j && near(i)).length), students);
            }));
            const steps = netSteps('flow', input);
            const last = steps.at(-1)!;
            check(last.list === `Tổng luồng: ${least}`, input, last.list);
            const cut = last.edges.filter((e) => e.state === 'skip');
            check(cut.reduce((sum, e) => sum + (e.label ? Number(e.label.split('/')[1]) : 1), 0) === least, input, cut);
            for (const s of steps) for (const { label } of s.edges) if (label) check(Number(label[0]) <= Number(label[2]), input, label);
        }
    });

    it('euler uses every domino once, or says why it cannot', () => {
        const counts = { yes: 0, no: 0 };
        for (const input of inputs('euler')) {
            const values = [...new Set(input.rows.flat())];
            const odd = values.filter((x) => input.rows.flat().filter((y) => y === x).length % 2).length;
            const can = reach(8, both(input.rows));
            const possible = odd <= 2 && values.every((x) => can[values[0]][x]);
            const last = netSteps('euler', input).at(-1)!;
            check(/KHONG/.test(last.text) !== possible, input, last.text);
            counts[possible ? 'yes' : 'no']++;
            if (!possible) continue;
            const row = last.list!.replace('Kết quả: ', '').split(' ').map(Number);
            const sorted = (rows: number[][]) => rows.map((r) => [...r].sort().join('-')).sort().join();
            check(sorted(row.slice(1).map((x, i) => [row[i], x])) === sorted(input.rows), input, row);
        }
        expect(Math.min(counts.yes, counts.no)).toBeGreaterThan(20);
    });

    it('twosat finds an answer exactly when there is one', () => {
        const counts = { yes: 0, no: 0 };
        for (const input of inputs('twosat')) {
            const fits = (answer: string) => input.rows.every(([kind, a, b]) => {
                const [x, y] = [answer[a - 1], answer[b - 1]];
                return kind === 0 ? x === 'S' || y === 'S' : kind === 1 ? x !== y : x === y;
            });
            const possible = Array.from({ length: 2 ** input.n }, (_, set) => range(input.n).map((i) => (set & (1 << (i - 1)) ? 'S' : 'C')).join('')).some(fits);
            const result = netSteps('twosat', input).at(-1)!.list!.replace('Kết quả: ', '');
            check(possible ? fits(result) && result.length === input.n : result === 'KHONG', input, result);
            counts[possible ? 'yes' : 'no']++;
        }
        expect(Math.min(counts.yes, counts.no)).toBeGreaterThan(20);
    });
});

describe('netSteps on the lessons\' own examples', () => {
    it('finishes in the order 5, 4, 3, 2, 1', () => {
        const steps = run('scc', '5 6\n1 2\n2 3\n3 1\n3 4\n4 5\n5 4');
        expect(steps.at(-1)!.list).toBe('Danh sách: 5, 4, 3, 2, 1');
        expect(steps.at(-1)!.text).toContain('có 2 nhóm, nhóm đông nhất có 3 đỉnh');
    });
    it('finds two articulation points and one bridge, and no bridge in a double road', () => {
        const last = run('bridge', '6 7\n1 2\n2 3\n3 1\n3 4\n4 5\n5 6\n6 4').at(-1)!;
        expect(last.text).toBe('Xong: có 2 khớp và 1 cầu.');
        expect(last.nodes.map((x) => x.label)).toEqual(['1/1', '2/1', '3/1', '4/4', '5/4', '6/4']);
        expect(run('bridge', '3 3\n1 2\n1 2\n2 3').at(-1)!.list).toBe('Cầu: 2-3 · Khớp: 2');
    });
    it('passes the request along until someone finds a free machine', () => {
        const said = texts('matching', '3 3 5\n1 1\n1 2\n2 2\n2 3\n3 1');
        expect(said).toContain('Người 2: máy 3 còn trống, chuyển từ máy 2 sang.');
        expect(said.at(-1)).toBe('Mọi người đều có máy: ghép được 3 cặp.');
    });
    it('gets the fifth shift by going back over an edge', () => {
        const steps = run('flow', '3 3 6\n2 1 2\n1 2 2\n1 1\n1 2\n2 2\n3 1\n3 3\n1 3');
        expect(steps.some((s) => s.text.includes('s → HS 3 → ca 1 → HS 1 → ca 3 → t') && s.edges.some((e) => e.state === 'mark'))).toBe(true);
        expect(steps.at(-1)!.list).toBe('Tổng luồng: 5');
    });
    it('lays out the domino train of the sample', () => {
        expect(run('euler', '6\n2 5\n4 4\n3 2\n5 4\n2 4\n3 5').at(-1)!.list).toBe('Kết quả: 5 2 3 5 4 4 2');
        expect(texts('euler', '2\n1 2\n3 3').at(-1)).toContain('KHONG');
    });
    it('chooses SSCS from four groups', () => {
        const steps = run('twosat', '4 4\nsang 1 2\nkhac 2 3\ncung 1 4\nsang 3 4');
        expect(steps.at(-1)!.list).toBe('Kết quả: SSCS');
        expect(steps.at(-1)!.nodes.map((x) => `${x.text}${x.label}`).join(' ')).toBe('1S4 1C1 2S3 2C2 3S2 3C3 4S4 4C1');
        expect(run('twosat', '2 2\nkhac 1 2\ncung 1 2').at(-1)!.list).toBe('Kết quả: KHONG');
    });
});

describe('parseNet', () => {
    it.each<[string, NetAlgo, string]>([
        ['nothing', 'scc', ''],
        ['one vertex', 'scc', '1 1\n1 1'],
        ['a loop', 'bridge', '2 1\n1 1'],
        ['the same arrow twice', 'scc', '2 2\n1 2\n1 2'],
        ['three roads between two places', 'bridge', '2 3\n1 2\n2 1\n1 2'],
        ['a missing edge', 'scc', '3 2\n1 2'],
        ['a machine out of range', 'matching', '2 1 1\n1 2'],
        ['a person out of range', 'matching', '1 2 1\n2 1'],
        ['the same pair twice', 'matching', '1 1 2\n1 1\n1 1'],
        ['a big capacity', 'flow', '1 1 1\n10 1\n1 1'],
        ['missing capacities', 'flow', '2 2 1\n1 1'],
        ['too many students', 'flow', '5 1 1\n1 1 1 1 1\n1\n1 1'],
        ['no dominoes', 'euler', '0'],
        ['a double twice', 'euler', '2\n4 4\n4 4'],
        ['nine numbers', 'euler', '5\n1 2\n3 4\n5 6\n7 8\n9 1'],
        ['an unknown request', 'twosat', '2 1\nchieu 1 2'],
        ['a missing name', 'twosat', '2 1\nsang 1'],
        ['an extra name', 'twosat', '2 1\nsang 1 2 1'],
        ['someone different from themselves', 'twosat', '2 1\nkhac 1 1'],
        ['two roads between two cities', 'truck', '2 2 9\n1 2 3 4\n2 1 5 6'],
        ['a road from a city to itself', 'truck', '2 1 9\n1 1 3 4'],
        ['a road without its load', 'truck', '2 1 9\n1 2 3'],
        ['a load of nothing', 'truck', '2 1 9\n1 2 3 0'],
        ['too few requests', 'twosat', '2 2\nsang 1 2'],
    ])('refuses %s', (_, algo, text) => {
        expect(parseNet(algo, text)).toBeNull();
    });
    it('takes what looks close to wrong', () => {
        expect(parseNet('bridge', '2 2\n1 2\n2 1')).not.toBeNull();
        expect(parseNet('matching', '1 1 1\n1 1')).not.toBeNull();
        expect(parseNet('euler', '1\n4 4')).not.toBeNull();
        expect(parseNet('twosat', '1 1\r\nsang 1 1\r\n')).not.toBeNull();
    });
});
