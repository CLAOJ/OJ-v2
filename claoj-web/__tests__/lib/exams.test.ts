import { formatExamDate, groupByDay, moveExamProblem, withDays } from '@/lib/exams';

const p = (id: string, day: number) => ({ id, day });
const show = (list: { id: string; day: number }[]) => list.map(x => `${x.id}${x.day}`).join(' ');

describe('exam problems', () => {
    it('are grouped by day, or kept together without days', () => {
        expect(groupByDay([p('a', 1), p('b', 1), p('c', 2)]).map(g => [g.day, show(g.problems)])).toEqual([[1, 'a1 b1'], [2, 'c2']]);
        expect(groupByDay([p('a', 0), p('b', 0)])).toHaveLength(1);
        expect(groupByDay([])).toEqual([]);
    });

    it('move within a day, and across its edge change day', () => {
        const list = [p('a', 1), p('b', 1), p('c', 2)];
        expect(show(moveExamProblem(list, 1, -1))).toBe('b1 a1 c2');
        expect(show(moveExamProblem(list, 2, -1))).toBe('a1 b1 c1');
        expect(show(moveExamProblem(list, 1, 1))).toBe('a1 b2 c2');
        expect(moveExamProblem(list, 0, -1)).toBe(list);
        expect(moveExamProblem(list, 2, 1)).toBe(list);
        expect(show(list)).toBe('a1 b1 c2');
    });

    it('get days for all or for none, in order', () => {
        expect(show(withDays([p('a', 2), p('b', 0), p('c', 1)], true))).toBe('b1 c1 a2');
        expect(show(withDays([p('a', 1), p('b', 2)], false))).toBe('a0 b0');
    });
});

it('shows the date of an exam without a time zone shift', () => {
    expect(formatExamDate('2025-06-06', 'en')).toBe('June 6, 2025');
});
