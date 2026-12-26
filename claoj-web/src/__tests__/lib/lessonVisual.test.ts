import { parseVisual } from '@/lib/lessonVisual';

it.each([
    ['sort bubble 5 2 4 1', { type: 'sort', sort: 'bubble', values: [5, 2, 4, 1] }],
    ['graph dfs\n3 2\n1 2\n2 3', { type: 'graph', algo: 'dfs', input: { n: 3, rows: [[1, 2], [2, 3]] } }],
    ['grid\n..\n#.', { type: 'grid', rows: ['..', '#.'] }],
    ['array pair\n2 5\n1 4', { type: 'array', algo: 'pair', text: '2 5\n1 4', input: { n: 2, limit: 5, values: [1, 4], queries: [] } }],
    ['tree heap 3 0', { type: 'tree', algo: 'heap', text: '3 0', input: { n: 2, values: [3, 0], rows: [], edges: [], words: [] } }],
    ['net scc\n2 1\n1 2', { type: 'net', algo: 'scc', text: '2 1\n1 2', input: { n: 2, m: 0, caps: [], rows: [[1, 2]] } }],
    ['hanoi 3', { type: 'hanoi', disks: 3 }],
    ['code sum\n6', { type: 'code', algo: 'sum', text: '6', input: [6] }],
    ['table streak\n2\n1 -2', { type: 'table', algo: 'streak', text: '2\n1 -2', input: { size: [2], rows: [[1, -2]], queries: [], grid: [] } }],
    ['points turn\n0 0\n1 0\n1 1', { type: 'turn', points: [{ x: 0, y: 0 }, { x: 1, y: 0 }, { x: 1, y: 1 }] }],
    ['points hull\n3\n0 0\n1 0\n1 1', { type: 'hull', points: [{ x: 0, y: 0 }, { x: 1, y: 0 }, { x: 1, y: 1 }] }],
    ['lines three\n2 0\n1 3\n0 9', { type: 'three', lines: [{ k: 2, b: 0 }, { k: 1, b: 3 }, { k: 0, b: 9 }] }],
    ['lines cht\n2\n0 1 2\n1 1 1', { type: 'lines', algo: 'cht', stations: [{ x: 0, t: 1, p: 2 }, { x: 1, t: 1, p: 1 }] }],
])('reads %j', (spec, visual) => {
    expect(parseVisual(spec)).toEqual(visual);
});

it.each(['', 'sort', 'sort bubble', 'sort bogo 1 2', 'tree bubble 1 2', 'sort bubble 1 2\n3', 'graph', 'graph prim\n2 1\n1 2', 'graph dfs\n3 2\n1 2', 'grid', 'grid\n..\n.', 'grid 3\n..\n..', 'tree', 'tree heap', 'tree bfs 3 0', 'table', 'table coins', 'table heap\n1', 'code', 'code sum', 'code sum\n9', 'code heap\n1', 'hanoi', 'hanoi 6', 'hanoi 3\n1', 'net', 'net scc', 'net dfs\n2 1\n1 2', 'array', 'array pair', 'array heap\n2 5\n1 4', 'points', 'points turn\n0 0', 'points star\n0 0', 'lines', 'lines cht\n2', 'lines four\n1 1'])('refuses %j', (spec) => {
    expect(parseVisual(spec)).toBeNull();
});
