import { parseVisual } from '@/lib/lessonVisual';

it.each([
    ['sort bubble 5 2 4 1', { type: 'sort', sort: 'bubble', values: [5, 2, 4, 1] }],
    ['graph dfs\n3 2\n1 2\n2 3', { type: 'graph', algo: 'dfs', input: { n: 3, rows: [[1, 2], [2, 3]] } }],
    ['grid\n..\n#.', { type: 'grid', rows: ['..', '#.'] }],
])('reads %j', (spec, visual) => {
    expect(parseVisual(spec)).toEqual(visual);
});

it.each(['', 'sort', 'sort bubble', 'sort bogo 1 2', 'tree bubble 1 2', 'sort bubble 1 2\n3', 'graph', 'graph prim\n2 1\n1 2', 'graph dfs\n3 2\n1 2', 'grid', 'grid\n..\n.', 'grid 3\n..\n..'])('refuses %j', (spec) => {
    expect(parseVisual(spec)).toBeNull();
});
