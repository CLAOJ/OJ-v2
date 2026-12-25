import { parseSortVisual, parseValues, sortSteps, SORTS, type SortStep } from '@/lib/sortSteps';

/** The values left to right; a hole or two values in one place shows as undefined. */
const row = (step: SortStep, values: number[]) =>
    values.map((_, place) => values[step.cells.findIndex((c) => c.place === place)]);

describe('sortSteps', () => {
    // Every array of 2 to 5 values from 1 to 4 covers ties, sorted and reversed input.
    const arrays: number[][] = [];
    for (let n = 2; n <= 5; n++) {
        for (let code = 0; code < 4 ** n; code++) {
            arrays.push(Array.from({ length: n }, (_, i) => (Math.floor(code / 4 ** i) % 4) + 1));
        }
    }
    arrays.push([10, 9, 8, 7, 6, 5, 4, 3, 2, 1], [99, 1, 50, 50, 1, 99, 7, 7, 42, 3]);

    it.each(SORTS)('%s ends sorted and never puts two values in one place', (sort) => {
        for (const values of arrays) {
            const steps = sortSteps(sort, values);
            const last = steps[steps.length - 1];
            const sorted = [...values].sort((a, b) => a - b);
            if (row(steps[0], values).join() !== values.join()) throw new Error(`start ${values}`);
            if (row(last, values).join() !== sorted.join()) throw new Error(`end ${values}`);
            if (!last.cells.every((c) => c.state === 'done' && !c.out)) throw new Error(`state ${values}`);
            for (const step of steps) {
                // Merge sort fills a second row, so only there may two bars share a column.
                if (new Set(step.cells.map((c) => `${c.place}${sort === 'merge' && c.out}`)).size !== values.length
                    || /undefined|NaN/.test(step.text)) throw new Error(`${values}: ${step.text}`);
            }
        }
    });

    it('stops bubble sort after one pass without a swap', () => {
        expect(sortSteps('bubble', [1, 2, 3]).map((s) => s.text)).toEqual([
            'Dãy ban đầu.',
            '1 không lớn hơn 2: giữ nguyên.',
            '2 không lớn hơn 3: giữ nguyên.',
            'Cả lượt không đổi chỗ lần nào: dãy đã đúng thứ tự.',
            'Xong: cả dãy đã đúng thứ tự.',
        ]);
    });
});

describe('parseValues', () => {
    it('reads numbers apart by spaces or commas', () => {
        expect(parseValues(' 5, 2  4,1 ')).toEqual([5, 2, 4, 1]);
    });

    it.each(['', '5', '1 2 3 4 5 6 7 8 9 10 11', '0 1', '100 1', '-1 2', '1.5 2', '1 a'])('refuses %p', (text) => {
        expect(parseValues(text)).toBeNull();
    });
});

describe('parseSortVisual', () => {
    it('reads the algorithm and its values', () => {
        expect(parseSortVisual('sort bubble 5 2 4 1')).toEqual({ sort: 'bubble', values: [5, 2, 4, 1] });
    });

    it.each(['', 'sort', 'sort bubble', 'sort bogo 1 2', 'tree bubble 1 2', 'sort bubble 1 2\nsort quick 1 2'])('refuses %p', (spec) => {
        expect(parseSortVisual(spec)).toBeNull();
    });
});
