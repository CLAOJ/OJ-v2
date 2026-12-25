import { cross, hullSteps, parsePoints, turnText, type Point } from '@/lib/pointSteps';

let seed = 11;
const random = (n: number) => {
    seed = (seed * 48271) % 2147483647;
    return seed % n;
};
const same = (a: Point, b: Point) => a.x === b.x && a.y === b.y;

describe('hullSteps', () => {
    it('ends on the hull for random points, with ties, repeats and straight lines', () => {
        let flat = 0;
        for (let k = 0; k < 2000; k++) {
            const size = 2 + random(6);
            const points = Array.from({ length: 3 + random(8) }, () => ({ x: random(size), y: random(k % 5 ? size : 1) }));
            const steps = hullSteps(points);
            for (const s of steps) expect(s.text + s.list).not.toMatch(/undefined|NaN/);
            const hull = steps.at(-1)!.path.map((i) => points[i]);
            if (points.every((p) => points.every((q) => cross(points[0], p, q) === 0))) {
                flat++;
                // One end and the other; both are the same point when all are.
                expect(hull).toHaveLength(2);
                for (const p of points) {
                    expect(p.x >= Math.min(hull[0].x, hull[1].x) && p.x <= Math.max(hull[0].x, hull[1].x)).toBe(true);
                    expect(p.y >= Math.min(hull[0].y, hull[1].y) && p.y <= Math.max(hull[0].y, hull[1].y)).toBe(true);
                }
                continue;
            }
            // Only left turns, and every point on the left of every side: that is the hull and nothing else.
            hull.forEach((a, i) => {
                const [b, c] = [hull[(i + 1) % hull.length], hull[(i + 2) % hull.length]];
                expect(cross(a, b, c)).toBeGreaterThan(0);
                for (const p of points) expect(cross(a, b, p)).toBeGreaterThanOrEqual(0);
                expect(hull.filter((p) => same(p, a))).toHaveLength(1);
            });
        }
        expect(flat).toBeGreaterThan(100);
    });

    it('fences the trees of the lesson with 14.00', () => {
        const steps = hullSteps(parsePoints('6\n0 0\n4 0\n2 1\n4 3\n0 3\n2 0')!);
        expect(steps.at(-1)!.text).toContain('14.00');
        expect(steps.at(-1)!.path).toHaveLength(4);
        expect(steps.some((s) => /T = 0.*thẳng hàng/.test(s.text))).toBe(true);
        expect(steps.some((s) => /T = -\d+ < 0.*rẽ phải/.test(s.text))).toBe(true);
    });
});

it.each([
    [[0, 0, 1, 0, 1, 1], 'T = (1 - 0) × (1 - 0) - (0 - 0) × (1 - 0) = 1 > 0: đến B thì rẽ trái.'],
    [[0, 0, 1, 1, 1, 0], '= -1 < 0: đến B thì rẽ phải.'],
    [[0, 0, 1, 1, 3, 3], '= 0: ba điểm thẳng hàng.'],
])('turnText %j', ([ax, ay, bx, by, cx, cy], text) => {
    expect(turnText([{ x: ax, y: ay }, { x: bx, y: by }, { x: cx, y: cy }])).toContain(text);
});

it.each([['nothing', ''], ['two points', '2\n0 0\n1 1'], ['too many', `11\n${'1 1\n'.repeat(11)}`], ['a missing number', '3\n0 0\n1 1\n2'], ['an extra one', '3\n0 0\n1 1\n2 2 2'], ['a negative', '3\n0 0\n1 1\n-1 2'], ['a far point', '3\n0 0\n1 1\n13 2'], ['words', '3\na b']])('parsePoints refuses %s', (_, text) => {
    expect(parsePoints(text)).toBeNull();
});
