import { gridSteps, parseGrid } from '@/lib/gridSteps';

const lesson = '..#..\n#.#..\n#....\n###..';
const kc = (rows: string[]) => gridSteps(rows).at(-1)!.cells.map((r) => r.map((c) => c.kc ?? -1));

describe('gridSteps', () => {
    it('finds the way home of the lesson and marks its 8 cells', () => {
        const last = gridSteps(parseGrid(lesson)!).at(-1)!;
        expect(last.cells[3][4].kc).toBe(7);
        expect(last.text).toContain('7 bước');
        expect(last.cells.flat().filter((c) => c.state === 'path')).toHaveLength(8);
    });

    it('spreads from every S at once', () => {
        expect(kc(parseGrid('S.....\n.#....\n...#.S\n......')!)).toEqual([
            [0, 1, 2, 3, 3, 2], [1, -1, 3, 3, 2, 1], [2, 3, 4, -1, 1, 0], [3, 4, 4, 3, 2, 1],
        ]);
    });

    it('says when home cannot be reached', () => {
        expect(gridSteps(parseGrid('.#.\n#..')!).at(-1)!.text).toContain('Không về được nhà');
    });

    it('agrees with repeated relaxing on every 3 by 3 garden', () => {
        for (let code = 0; code < 512; code++) {
            const flat = Array.from({ length: 9 }, (_, i) => ((code >> i) & 1 ? '#' : '.'));
            flat[0] = flat[8] = '.';
            const d: number[] = flat.map((_, i) => (i ? 99 : 0));
            for (let k = 0; k < 9; k++) {
                for (let i = 0; i < 9; i++) for (let j = 0; j < 9; j++) {
                    const apart = Math.abs(Math.floor(i / 3) - Math.floor(j / 3)) + Math.abs((i % 3) - (j % 3));
                    if (apart === 1 && flat[i] === '.' && flat[j] === '.') d[j] = Math.min(d[j], d[i] + 1);
                }
            }
            const rows = [0, 3, 6].map((i) => flat.slice(i, i + 3).join(''));
            expect(kc(rows).flat()).toEqual(d.map((x) => (x === 99 ? -1 : x)));
        }
    });
});

it.each([['a short row', '...\n..'], ['one row', '....'], ['nine columns', '.........\n.........'], ['another letter', '..\n.x'], ['a wall at the start', '#.\n..'], ['a wall at home', '..\n.#'], ['nothing', '']])('refuses %s', (_, text) => {
    expect(parseGrid(text)).toBeNull();
});

it('allows walls in the corners when an S says where to start', () => {
    expect(parseGrid('#S\n.#')).toEqual(['#S', '.#']);
});
