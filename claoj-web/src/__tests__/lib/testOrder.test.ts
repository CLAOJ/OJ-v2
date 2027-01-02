import { move, numbersOf, onlyTests, toBlocks, toOrder, type TestRow } from '@/lib/testOrder';

const rows = (types: string): TestRow[] => [...types].map((type, i) => ({ id: i + 1, type: type as TestRow['type'] }));
const ids = (types: string) => toBlocks(rows(types))?.map(b => [b.id, b.tests.map(t => t.id)]);

it('keeps a subtask together', () => {
    expect(ids('CSCCEC')).toEqual([[1, [1]], [2, [3, 4]], [6, [6]]]);
    // The next start closes a subtask without an end row.
    expect(ids('SCSCE')).toEqual([[1, [2]], [3, [4]]]);
});

it.each(['CE', 'SE', 'SCESE'])('offers no order for the broken subtasks %s', types => expect(ids(types)).toBeUndefined());

it('numbers every row, with the start and end of a subtask around its tests', () => {
    const blocks = toBlocks(rows('CSCCE'))!;
    expect(toOrder(move(blocks, 0, 1))).toEqual([2, 3, 4, 5, 1].map((id, i) => ({ id, order: i + 1 })));
});

it('takes a place outside the list as its nearest end', () => {
    expect(move([1, 2, 3], 0, 99)).toEqual([2, 3, 1]);
    expect(move([1, 2, 3], 2, -5)).toEqual([3, 1, 2]);
});

it('counts and numbers tests and subtasks apart, as people do', () => {
    const list = rows('SCCECSCE');
    expect(onlyTests(list).map(row => row.id)).toEqual([2, 3, 5, 7]);
    expect([...numbersOf(list)]).toEqual([[1, 1], [2, 1], [3, 2], [5, 3], [6, 2], [7, 4]]);
});
