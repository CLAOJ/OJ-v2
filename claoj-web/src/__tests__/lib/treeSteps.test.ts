import { parseTree, TREE_ALGOS, treeSteps, type TreeAlgo, type TreeStep } from '@/lib/treeSteps';

let seed = 11;
const random = (n: number) => {
    seed = (seed * 48271) % 2147483647;
    return seed % n;
};
const between = (low: number, high: number) => low + random(high - low + 1);
const list = <T,>(count: number, make: (i: number) => T) => Array.from({ length: count }, (_, i) => make(i));
const times = (count: number, check: () => void) => { for (let i = 0; i < count; i++) check(); };
const segment = (n: number) => {
    const l = between(1, n);
    return [l, between(l, n)];
};

function run(algo: TreeAlgo, text: string): TreeStep[] {
    const input = parseTree(algo, text);
    if (!input) throw new Error(`refused ${algo}: ${text}`);
    const steps = treeSteps(algo, input);
    // Plain throws here: an expect for each of a million pairs would take most of a minute.
    for (const s of steps) {
        if (/undefined|NaN|Infinity|null/.test(JSON.stringify(s))) throw new Error(`bad value: ${algo} ${text}`);
        s.nodes.forEach((a, i) => {
            const half = (v: typeof a) => (v.w ?? 32) / 2;
            if (a.x - half(a) < 0 || a.x + half(a) > s.width || a.y > s.height) throw new Error(`outside: ${algo} ${text}`);
            for (const b of s.nodes.slice(i + 1)) {
                if (Math.abs(a.y - b.y) < 32 && Math.abs(a.x - b.x) < half(a) + half(b)) throw new Error(`overlap: ${algo} ${text}`);
            }
        });
        // The sweep line of `crowd` stands between the shapes.
        if (algo === 'persist') for (const e of s.edges) for (const [end, side] of [[e.from, 20], [e.to, -20]] as const) { if (!s.nodes.some((v) => Math.abs(v.x - end[0]) <= 10 && v.y + side === end[1])) throw new Error(`loose edge: ${algo} ${text}`); }
        else if (algo !== 'crowd') for (const e of s.edges) for (const end of [e.from, e.to]) if (!s.nodes.some((v) => v.x === end[0] && v.y === end[1])) throw new Error(`loose edge: ${algo} ${text}`);
    }
    return steps;
}
const lines = (...rows: (number | string)[][]) => rows.map((r) => r.join(' ')).join('\n');
const after = (s: TreeStep, label: string) => (new RegExp(`${label}: ([\\d, ]+)`).exec(s.list)?.[1] ?? '').split(', ').filter(Boolean).map(Number);
const printed = (steps: TreeStep[]) => after(steps.at(-1)!, 'In ra');

describe('treeSteps against the slow way', () => {
    it('heap takes out the largest and stays a heap', () => times(300, () => {
        const have: number[] = [];
        const taken: number[] = [];
        const jobs = list(between(1, 12), () => {
            if (have.length && (have.length === 10 || random(3) === 0)) {
                have.sort((a, b) => a - b);
                taken.push(have.pop()!);
                return 0;
            }
            have.push(between(1, 30));
            return have.at(-1)!;
        });
        const last = run('heap', jobs.join(' ')).at(-1)!;
        expect(after(last, 'Lấy ra')).toEqual(taken);
        const array = last.nodes.filter((v) => v.w).map((v) => Number(v.text));
        expect([...array].sort((a, b) => a - b)).toEqual(have.sort((a, b) => a - b));
        array.forEach((x, i) => { if (i) expect(array[(i - 1) >> 1]).toBeGreaterThanOrEqual(x); });
    }));

    it.each(['fenwick', 'segment'] as const)('%s', (algo) => times(300, () => {
        const n = between(2, 8);
        const a = list(n, () => (algo === 'segment' ? between(0, 99) : 0));
        const first = algo === 'segment' ? [[...a]] : [];
        const want: number[] = [];
        const jobs = list(between(1, 6), () => {
            if (random(2)) {
                const [i, x] = [between(1, n), between(1, 99)];
                a[i - 1] += x;
                return [1, i, x];
            }
            const [l, r] = segment(n);
            const part = a.slice(l - 1, r);
            want.push(algo === 'segment' ? Math.max(...part) : part.reduce((x, y) => x + y, 0));
            return [2, l, r];
        });
        const steps = run(algo, lines([n, jobs.length], ...first, ...jobs));
        expect(printed(steps)).toEqual(want);
        if (algo === 'fenwick') {
            steps.at(-1)!.nodes.filter((v) => v.sub).forEach((v, i) => {
                const end = i + 1;
                expect(Number(v.text)).toBe(a.slice(end - (end & -end), end).reduce((x, y) => x + y, 0));
            });
        }
    }));

    it('lca counts the edges between two vertices', () => times(300, () => {
        const n = between(2, 12);
        // Every shape from a path to a star, with the names mixed.
        const reach = between(1, n);
        const names = list(n, (i) => i + 1);
        names.forEach((_, i) => { const j = random(i + 1); [names[i], names[j]] = [names[j], names[i]]; });
        const edges = list(n - 1, (i) => [names[i + 1], names[between(Math.max(0, i + 1 - reach), i)]]);
        const far = list(n + 1, (i) => list(n + 1, (j) => (i === j ? 0 : 99) as number));
        for (const [a, b] of edges) far[a][b] = far[b][a] = 1;
        for (let k = 1; k <= n; k++) for (let i = 1; i <= n; i++) for (let j = 1; j <= n; j++) far[i][j] = Math.min(far[i][j], far[i][k] + far[k][j]);
        const queries = list(between(1, 3), () => [between(1, n), between(1, n)]);
        const steps = run('lca', lines([n, queries.length], ...edges, ...queries));
        expect(printed(steps)).toEqual(queries.map(([u, v]) => far[u][v]));
        const [u, v] = queries.at(-1)!;
        expect(steps.at(-1)!.edges.filter((e) => e.state === 'done')).toHaveLength(far[u][v]);
    }));

    it('trie', () => times(300, () => {
        const words = [...new Set(list(between(1, 6), () => list(between(1, 6), () => 'abc'[random(3)]).join('')))];
        const want = words.map((w) => {
            for (let i = 1; i < w.length; i++) if (words.filter((x) => x.startsWith(w.slice(0, i))).length === 1) return i;
            return w.length;
        });
        expect(printed(run('trie', lines([words.length], ...words.map((w) => [w]))))).toEqual(want);
    }));

    it('treap', () => times(400, () => {
        const songs: number[] = [];
        const want: number[] = [];
        const jobs = list(between(1, 10), () => {
            const kind = !songs.length ? 1 : songs.length === 7 ? between(2, 4) : between(1, 5) % 4 + 1;
            if (kind === 1) {
                const [k, x] = [between(0, songs.length), between(1, 99)];
                songs.splice(k, 0, x);
                return [1, k, x];
            }
            const [l, r] = segment(songs.length);
            if (kind === 3) {
                songs.splice(l - 1, r - l + 1, ...songs.slice(l - 1, r).reverse());
                return [3, l, r];
            }
            if (kind === 2) songs.splice(l - 1, 1);
            else want.push(songs[l - 1]);
            return [kind, l];
        });
        const steps = run('treap', lines([jobs.length], ...jobs));
        expect(printed(steps)).toEqual(want);
        expect(after(steps.at(-1)!, 'Danh sách')).toEqual(songs);
        // A parent always has the higher priority, in every drawing.
        for (const s of steps) {
            const priority = ([x, y]: [number, number]) => Number(s.nodes.find((v) => v.x === x && v.y === y)!.sub);
            for (const e of s.edges) expect(priority(e.from)).toBeGreaterThan(priority(e.to));
        }
    }));
});

it('gives the answers printed in the lessons', () => {
    const heap = run('heap', '3 6 5 7 9 8').at(-1)!;
    expect(heap.nodes.filter((v) => v.w).map((v) => v.text)).toEqual(['9', '7', '8', '3', '6', '5']);
    expect(printed(run('fenwick', '8 5\n1 3 50\n1 7 20\n2 1 6\n1 3 5\n2 3 8'))).toEqual([50, 75]);
    expect(printed(run('segment', '5 4\n3 8 2 6 5\n2 3 5\n1 3 7\n2 3 5\n2 1 2'))).toEqual([6, 9, 8]);
    expect(printed(run('lca', '6 3\n1 2\n1 3\n2 4\n2 5\n5 6\n4 6\n6 3\n2 2'))).toEqual([3, 4, 0]);
    expect(printed(run('trie', '4\nan\nanh\nao\nba'))).toEqual([2, 3, 2, 1]);
    expect(printed(run('treap', '8\n1 0 7\n1 1 5\n1 1 9\n4 2\n3 1 3\n4 1\n2 2\n4 2'))).toEqual([9, 5, 7]);
});

it('party invites the happiest guests, and nobody with their boss', () => times(300, () => {
    const n = between(1, 8);
    const joy = list(n, () => between(1, 9));
    const edges = list(n - 1, (i) => (random(2) ? [between(1, i + 1), i + 2] : [i + 2, between(1, i + 1)]));
    const fits = (all: number[]) => edges.every((e) => !e.every((v) => all.includes(v)));
    const total = (all: number[]) => all.reduce((sum, v) => sum + joy[v - 1], 0);
    const best = Math.max(...list(2 ** n, (mask) => list(n, (i) => i + 1).filter((v) => (mask >> (v - 1)) & 1)).filter(fits).map(total));
    const [, said, guests] = / = (\d+)\. Mời (.*)\./.exec(run('party', lines([n], joy, ...edges)).at(-1)!.text)!;
    const all = guests.split(', ').map(Number);
    expect([Number(said), total(all), fits(all)]).toEqual([best, best, true]);
}));

it.each(['reroot', 'inout'] as const)('%s', (algo) => times(300, () => {
    const n = between(1, 8);
    const parent = list(n - 1, (i) => between(1, i + 1));
    // Mixes the names of all but the root, so that a parent can have the larger number.
    const names = list(n + 1, (i) => i);
    for (let i = n; i > 2; i--) { const j = between(2, i); [names[i], names[j]] = [names[j], names[i]]; }
    const up: number[] = [];
    parent.forEach((p, i) => { up[names[i + 2]] = names[p]; });
    const kids = (u: number) => list(n - 1, (i) => i + 2).filter((v) => up[v] === u);
    if (algo === 'inout') {
        const seen: number[] = [];
        const want: string[] = [];
        const visit = (u: number) => {
            const first = seen.push(u);
            kids(u).forEach(visit);
            want[u - 1] = `${first}/${seen.length}`;
        };
        visit(1);
        const last = run('inout', lines([n], up.slice(2))).at(-1)!;
        expect(last.nodes.map((v) => v.sub)).toEqual(want);
        expect(last.list).toBe('Stack: rỗng');
        return;
    }
    const way = (u: number): number[] => (u === 1 ? [1] : [...way(up[u]), u]);
    const far = (u: number, v: number) => way(u).filter((x) => !way(v).includes(x)).length + way(v).filter((x) => !way(u).includes(x)).length;
    const steps = run('reroot', lines([n], ...list(n - 1, (i) => (random(2) ? [i + 2, up[i + 2]] : [up[i + 2], i + 2]))));
    expect(printed(steps)).toEqual(list(n, (u) => list(n, (v) => far(u + 1, v + 1)).reduce((x, y) => x + y, 0)));
}));

it('lazy', () => times(400, () => {
    const n = between(1, 8);
    const a = list(n, () => 0);
    const want: number[] = [];
    const jobs = list(between(1, 6), () => {
        const [l, r] = segment(n);
        if (random(3)) {
            const x = between(-10, 10);
            for (let i = l; i <= r; i++) a[i - 1] += x;
            return [1, l, r, x];
        }
        want.push(Math.max(...a.slice(l - 1, r)));
        return [2, l, r];
    });
    const steps = run('lazy', lines([n, jobs.length], ...jobs));
    expect((/In ra: (.*)/.exec(steps.at(-1)!.list)?.[1].split(', ') ?? []).map(Number)).toEqual(want);
    // A leaf plus every debt above it is the real number.
    const boxes = steps.at(-1)!.nodes.map((v) => ({ ends: v.sub!.split('–').map(Number), value: parseInt(v.text), debt: Number(/nợ (-?\d+)/.exec(v.text)?.[1] ?? 0) }));
    a.forEach((x, i) => {
        const over = boxes.filter((b) => b.ends[0] <= i + 1 && i + 1 <= b.ends.at(-1)!);
        const leaf = over.find((b) => b.ends.length === 1)!;
        expect(leaf.value + over.reduce((s, b) => s + b.debt, 0)).toBe(x);
    });
}));

/** A tree of n vertices of every shape from a path to a star, with the names mixed, and how far apart its vertices are. */
const anyTree = (n: number) => {
    const reach = between(1, n);
    const names = list(n, (i) => i + 1);
    names.forEach((_, i) => { const j = random(i + 1); [names[i], names[j]] = [names[j], names[i]]; });
    const edges = list(n - 1, (i) => [names[i + 1], names[between(Math.max(0, i + 1 - reach), i)]]);
    const far = list(n + 1, (i) => list(n + 1, (j) => (i === j ? 0 : 99) as number));
    for (const [a, b] of edges) far[a][b] = far[b][a] = 1;
    for (let k = 1; k <= n; k++) for (let i = 1; i <= n; i++) for (let j = 1; j <= n; j++) far[i][j] = Math.min(far[i][j], far[i][k] + far[k][j]);
    return { edges, far };
};

it('hld finds the worst junction on the way', () => times(400, () => {
    const n = between(1, 8);
    const { edges, far } = anyTree(n);
    const a = list(n, () => between(1, 99));
    const first = [...a];
    const want: number[] = [];
    const jobs = list(between(1, 4), () => {
        const [u, v] = [between(1, n), between(1, n)];
        if (random(3) === 0) return [1, u, a[u - 1] = between(1, 99)];
        want.push(Math.max(...a.filter((_, i) => far[u][i + 1] + far[i + 1][v] === far[u][v])));
        return [2, u, v];
    });
    const steps = run('hld', lines([n, jobs.length], first, ...edges, ...jobs));
    expect(steps.length).toBeLessThanOrEqual(40);
    expect(printed(steps)).toEqual(want);
    // Heavy children stand right after their parents, and every vertex has one place.
    const last = steps.at(-1)!;
    const line = last.nodes.slice(n).map((v) => Number(v.text));
    expect([...line].sort((x, y) => x - y)).toEqual(list(n, (i) => i + 1));
    for (const e of last.edges) {
        const [p, c] = [e.from, e.to].map(([x, y]) => Number(last.nodes.find((v) => v.x === x && v.y === y)!.text));
        if (e.state === 'done') expect(line.indexOf(c)).toBe(line.indexOf(p) + 1);
    }
}));

it('persist counts the marks of a range, and never changes an old version', () => times(400, () => {
    const [n, q] = [between(1, 6), between(1, 3)];
    const a = list(n, () => between(-9, 9));
    const asks = list(q, () => [...segment(n), between(-10, 10)]);
    const steps = run('persist', lines([n, q], a, ...asks));
    expect(printed(steps)).toEqual(asks.map(([l, r, x]) => a.slice(l - 1, r).filter((v) => v <= x).length));
    // Each version adds its own column, with a root that counts all the marks so far.
    list(n, (i) => i).forEach((i) => {
        const roots = steps[i].nodes.filter((v) => v.y === steps[i].nodes[0].y);
        expect(roots.map((v) => v.sub)).toEqual(list(i + 1, (k) => String(k + 1)));
        const bare = (s: TreeStep, count: number) => s.nodes.slice(0, count).map(({ x, y, text, sub }) => [x, y, text, sub]);
        if (i) expect(bare(steps[i], steps[i - 1].nodes.length)).toEqual(bare(steps[i - 1], steps[i - 1].nodes.length));
    });
}));

it('centroid counts the close pairs and halves every part', () => times(400, () => {
    const n = between(1, 8);
    const { edges, far } = anyTree(n);
    const k = between(1, n);
    const steps = run('centroid', lines([n, k], ...edges));
    expect(steps.length).toBeLessThanOrEqual(40);
    expect(printed(steps)).toEqual([list(n, (i) => list(i, (j) => far[i + 1][j + 1])).flat().filter((d) => d <= k).length]);
    expect(steps.at(-1)!.text).toContain('Xong');
    // The centroids of a tree are the vertices with the smallest sum of distances: one, or two side by side.
    const sums = list(n, (i) => list(n, (j) => far[i + 1][j + 1]).reduce((x, y) => x + y, 0));
    const middle = sums.flatMap((x, i) => (x === Math.min(...sums) ? [String(i + 1)] : []));
    const said = [/rọng tâm là (\d+)/, /Đỉnh (\d+) cũng/].flatMap((r) => steps[0].text.match(r)?.slice(1) ?? []);
    expect(said.sort()).toEqual(middle);
    // With parts at most half as large each time, 8 vertices need at most 4 levels.
    for (const v of steps.at(-1)!.nodes) expect(Number(v.sub!.split(' ')[1])).toBeLessThanOrEqual(Math.floor(Math.log2(n)) + 1);
}));

it('aho finds every banned word, and the longest way back', () => times(400, () => {
    const letters = 'abc'.slice(0, between(1, 3));
    const word = (most: number) => list(between(1, most), () => letters[random(letters.length)]).join('');
    let banned = list(between(1, 4), () => word(4));
    const starts = () => new Set(banned.flatMap((w) => list(w.length, (i) => w.slice(0, i + 1))));
    while (starts().size > 12) banned = banned.slice(1);
    const post = word(12);
    let [now, stars] = ['', 0];
    for (const c of post) {
        now += c;
        if (banned.some((w) => now.endsWith(w))) { stars++; now = ''; }
    }
    const steps = run('aho', lines([banned.length], ...banned.map((w) => [w]), [post]));
    expect(printed(steps)).toEqual([stars]);
    // Reads each node's text off the edges, then checks where its link goes.
    const last = steps.at(-1)!;
    const key = ([x, y]: [number, number]) => `${x} ${y}`;
    const up = new Map(last.edges.map((e) => [key(e.to), e]));
    const spell = (at: [number, number]): string => { const e = up.get(key(at)); return e ? spell(e.from) + e.text : ''; };
    const names = last.nodes.map((v) => spell([v.x, v.y]));
    expect(new Set(names.slice(1))).toEqual(starts());
    last.nodes.slice(1).forEach((v, i) => {
        const s = names[i + 1];
        const ends = list(s.length, (j) => s.slice(j + 1));
        expect(names[Number(v.sub!.slice(2))]).toBe(ends.find((x) => names.includes(x)));
        expect(v.state).toBe(banned.some((w) => s.endsWith(w)) ? 'compare' : 'idle');
    });
}));

it('gives the answers of the lessons on HLD, centroids and Aho-Corasick', () => {
    expect(printed(run('persist', '6 3\n5 1 7 3 5 9\n2 5 5\n1 6 0\n1 3 7'))).toEqual([3, 0, 3]);
    expect(printed(run('hld', '6 4\n3 8 2 5 9 4\n1 2\n1 3\n2 4\n2 5\n3 6\n2 4 6\n1 2 1\n2 4 6\n2 5 5'))).toEqual([8, 5, 9]);
    // The code prints the last maximum without storing it, so kq stays as the loop left it.
    expect(run('hld', '6 1\n3 8 2 5 9 4\n1 2\n1 3\n2 4\n2 5\n3 6\n2 5 5').at(-1)).toMatchObject({ text: expect.stringContaining('max(0, 9) = 9'), list: expect.stringContaining('kq = 0') });
    expect(printed(run('centroid', '6 2\n1 2\n2 3\n2 4\n4 5\n5 6'))).toEqual([10]);
    expect(printed(run('aho', '3\nshe\nhers\neat\nushersheat'))).toEqual([2]);
});

it('gives the answers of the lessons on rerooting, stacks and lazy propagation', () => {
    expect(printed(run('reroot', '5\n1 2\n1 3\n2 4\n2 5'))).toEqual([6, 5, 9, 8, 8]);
    expect(run('inout', '6\n3 1 3 4 1').at(-1)!.nodes.map((v) => v.sub)).toEqual(['1/6', '3/3', '2/5', '4/5', '5/5', '6/6']);
    expect(printed(run('lazy', '5 5\n1 1 3 10\n1 3 5 4\n2 1 5\n1 2 4 -8\n2 3 5'))).toEqual([14, 6]);
});

it('choose', () => {
    for (const n of [1, 2, 3]) {
        const all = list(2 ** n, (x) => list(n, (i) => 'AB'[x >> (n - 1 - i) & 1]).join('')).filter((s) => !s.includes('AA'));
        const steps = run('choose', String(n));
        expect(steps.at(-1)!.list).toBe(`Đã in: ${all.join(', ')}`);
        expect(steps.at(-1)!.nodes.filter((v) => v.state === 'done').map((v) => v.text)).toEqual(all);
        // The calls that wait are the starts of the one that runs.
        for (const s of steps) {
            const [here] = s.nodes.filter((v) => v.state === 'compare');
            expect(s.nodes.filter((v) => v.state === 'mark').map((v) => v.text)).toEqual(here.text === 'rỗng' ? [] : ['rỗng', ...list(here.text.length - 1, (i) => here.text.slice(0, i + 1))]);
        }
    }
});

it('crowd', () => times(300, () => {
    const guests = list(between(1, 5), () => { const a = between(0, 20); return [a, between(a, 22)]; });
    const steps = run('crowd', lines([guests.length], ...guests));
    const at = (time: number) => guests.filter(([a, b]) => a <= time && time <= b).length;
    expect(steps.at(-1)!.text).toBe(`Xong: lúc đông nhất có ${Math.max(...list(25, at))} khách.`);
    const minutes = steps[0].nodes.slice(guests.length).map((v) => Number(v.sub));
    steps.slice(1, -1).forEach((s, i) => {
        if (minutes[i] === minutes[i + 1]) return;
        expect(s.list).toMatch(`dangCo = ${at(minutes[i])} · `);
        expect(s.nodes.slice(0, guests.length).map((v) => v.state === 'mark')).toEqual(guests.map(([a, b]) => a <= minutes[i] && minutes[i] <= b));
    });
}));

it('draws the widest and deepest trees', () => {
    run('lca', lines([12, 1], ...list(11, (i) => [1, i + 2]), [2, 12]));
    run('lca', lines([12, 1], ...list(11, (i) => [i + 1, i + 2]), [1, 12]));
    run('trie', '6\naaaaaa\nbbbbbb\ncccccc\ndddddd\neeeeee\nffffff');
    run('segment', '1 1\n5\n2 1 1');
});

it.each<[TreeAlgo, string]>([
    ['heap', '0'], ['heap', '1 0 0'], ['heap', '100'], ['heap', '-1'], ['heap', '1 2 3 4 5 6 7 8 9 10 11'], ['heap', '1 0 1 0 1 0 1 0 1 0 1 0 1'],
    ['fenwick', '8 1\n1 0 5'], ['fenwick', '8 1\n1 9 5'], ['fenwick', '8 1\n2 5 3'], ['fenwick', '9 1\n1 1 1'], ['fenwick', '8 1\n3 1 1'], ['fenwick', '8 2\n1 1 1'], ['fenwick', '8 1\n1 1 100'], ['fenwick', '8 1\n1 1 1 1'],
    ['segment', '3 1\n1 2\n2 1 1'], ['segment', '3 1\n1 2 100\n2 1 1'], ['segment', '3 1\n1 2 3\n2 0 1'],
    ['lca', '3 1\n1 2\n2 1\n1 3'], ['lca', '3 1\n1 2\n3 3\n1 3'], ['lca', '3 1\n1 2\n1 3\n1 4'], ['lca', '13 1\n1 2'], ['lca', '3 1\n1 2\n1 3'],
    ['trie', '2\nan'], ['trie', '2\nan\nan'], ['trie', '1\nAn'], ['trie', '1\nabcdefg'], ['trie', 'an'], ['trie', '0'],
    ['party', '2\n1 2'], ['party', '2\n1 0\n1 2'], ['party', '3\n1 2 3\n1 2\n2 1'], ['party', '9\n1'],
    ['reroot', '3\n1 2'], ['reroot', '9\n1 2'], ['reroot', '3\n1 2\n2 1'], ['inout', '3\n1'], ['inout', '3\n3 2'], ['inout', '2\n3'], ['inout', '2\n2'],
    ['lazy', '3 1\n1 1 2'], ['lazy', '3 1\n1 2 1 5'], ['lazy', '3 1\n1 1 2 11'], ['lazy', '3 1\n2 1 4'], ['lazy', '3 1\n3 1 2'], ['lazy', '9 1\n2 1 1'], ['lazy', '3 1\n2 1 2 5'],
    ['choose', '0'], ['choose', '4'], ['choose', '1 2'], ['crowd', '1\n5 4'], ['crowd', '2\n1 2'], ['crowd', '6\n1 1'], ['crowd', '1\n0 99'], ['crowd', '0'],
    ['hld', '3 1\n1 2\n1 2\n1 3\n2 1 1'], ['hld', '2 5\n1 2\n1 2\n2 1 1\n2 1 1\n2 1 1\n2 1 1\n2 1 1'], ['hld', '2 1\n1 100\n1 2\n2 1 1'], ['hld', '2 1\n1 2\n1 2\n2 1 3'], ['hld', '2 1\n1 2\n1 2\n1 1 0'], ['hld', '3 1\n1 2 3\n1 2\n2 1\n2 1 1'],
    ['persist', '7 1\n1'], ['persist', '2 1\n1 2\n2 1 5'], ['persist', '2 1\n1 2\n1 3 5'], ['persist', '2 1\n1 100\n1 2 5'], ['persist', '2 1\n1 2\n1 2'], ['persist', '1 1\n1\n1 1 1 1'], ['persist', '1 4\n1'],
    ['centroid', '3 4\n1 2\n1 3'], ['centroid', '3 0\n1 2\n1 3'], ['centroid', '3 1\n1 2'], ['centroid', '9 1'], ['centroid', '3 1\n1 2\n2 1'],
    ['aho', '1\nshe'], ['aho', '2\nshe\nhe'], ['aho', '1\nshe\nAb'], ['aho', '1\nshells\na'], ['aho', '3\nabcde\nfghij\nklm\na'], ['aho', '1\na\naaaaaaaaaaaaa'], ['aho', '5\na\nb\nc\nd\ne\na'],
    ['treap', '1\n4 1'], ['treap', '1\n1 1 5'], ['treap', '2\n1 0 5\n2 2'], ['treap', '3\n1 0 5\n1 0 6\n3 2 1'], ['treap', '1\n5 1'], ['treap', '8\n1 0 1\n1 0 1\n1 0 1\n1 0 1\n1 0 1\n1 0 1\n1 0 1\n1 0 1'],
])('parseTree refuses %s %j', (algo, text) => {
    expect(parseTree(algo, text)).toBeNull();
});

it('refuses an empty text for every algorithm', () => {
    for (const algo of TREE_ALGOS) expect(parseTree(algo, '')).toBeNull();
});
