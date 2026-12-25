import { hanoiSteps, parseDisks } from '@/lib/hanoiSteps';

it('reads 1 to 5 disks', () => {
    expect(['1', ' 5 ', '0', '6', '', '1 2', '1.5'].map(parseDisks)).toEqual([1, 5, null, null, null, null, null]);
});

it.each([1, 2, 3, 4, 5])('moves %i disks by the rules, in the fewest moves', (n) => {
    const steps = hanoiSteps(n);
    const all = Array.from({ length: n }, (_, i) => n - i);
    expect(steps[0]).toMatchObject({ pegs: [all, [], []], moves: 0, calls: [] });
    expect(steps.at(-1)).toMatchObject({ pegs: [[], [], all], moves: 2 ** n - 1, calls: [] });
    steps.forEach(({ pegs, moves, calls, text }, i) => {
        // Never a disk on a smaller one.
        for (const peg of pegs) expect(peg).toEqual([...peg].sort((a, b) => b - a));
        expect(calls.length).toBeLessThanOrEqual(n);
        if (!i) return;
        const before = steps[i - 1];
        const moved = pegs.flatMap((peg, to) => peg.filter((d) => !before.pegs[to].includes(d)).map((d) => ({ d, to })));
        expect(moved).toHaveLength(moves - before.moves);
        for (const { d, to } of moved) {
            const from = before.pegs.findIndex((peg) => peg.at(-1) === d);
            expect(from).not.toBe(-1);
            expect(text).toContain(`chuyển đĩa ${d} từ ${'ABC'[from]} sang ${'ABC'[to]}.`);
        }
    });
});

it('makes the moves in the order of the problem hn2', () => {
    const said = hanoiSteps(2).flatMap(({ text }) => /chuyển đĩa (\d) từ (.) sang (.)\./.exec(text)?.slice(1).join(' ') ?? []);
    expect(said).toEqual(['1 A B', '2 A C', '1 B C']);
});
