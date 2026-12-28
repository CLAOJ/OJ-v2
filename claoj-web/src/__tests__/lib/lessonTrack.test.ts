import { buildTrack, trackLevel } from '@/lib/lessonTrack';

const lessons = ['a', 'b', 'c', 'd', 'e', 'f'].map((slug) => ({ slug }));
const items = (slugs: string | string[], level = 1) => [...slugs].map((slug) => ({ slug, level }));
const chart = (after: string | null, slugs: string, requires: Record<string, string[]>, cols = 4) =>
    buildTrack({ after, items: items(slugs) }, lessons, requires, 1, cols).nodes
        .map((n) => `${n.lesson.slug}@${n.row},${n.col}<${n.parents.join('')}${n.missing.length ? `!${n.missing.map((l) => l.slug).join('')}` : ''}`);

it('puts a lesson under all of its bases and drops arrows that others imply', () => {
    expect(chart(null, 'abcd', { b: ['a'], c: ['a', 'b'], d: ['a'] })).toEqual(['a@0,0<', 'b@1,0<a', 'c@2,0<b', 'd@2,1<a']);
});

it('starts a new row when one is full', () => {
    expect(chart(null, 'abc', {}, 2)).toEqual(['a@0,0<', 'b@0,1<', 'c@1,0<']);
});

it('names bases outside the chart unless they count as known, and draws the arrow through them', () => {
    const requires = { c: ['b'], b: ['a'], d: ['c'] };
    expect(chart(null, 'ad', requires)).toEqual(['a@0,0<', 'd@1,0<a!bc']);
    expect(chart('b', 'ad', requires)).toEqual(['a@0,0<', 'd@0,1<!c']);
});

it('keeps to the chosen level', () => {
    const track = { after: null, items: [...items('a'), ...items('b', 2), ...items('c', 3)] };
    expect([1, 2, 3].map((level) => buildTrack(track, lessons, {}, level).nodes.length)).toEqual([1, 2, 3]);
    expect([null, '2', '3', '9', 'x'].map(trackLevel)).toEqual([1, 2, 3, 1, 1]);
});

it('orders a base first even when the course has it later, and survives a cycle', () => {
    expect(chart(null, 'ab', { a: ['b'] })).toEqual(['b@0,0<', 'a@1,0<b']);
    expect(chart(null, 'ab', { a: ['b'], b: ['a'] })).toHaveLength(2);
});

it('takes a slug that is also an Object method', () => {
    const track = { after: null, items: items(['constructor']) };
    expect(buildTrack(track, [{ slug: 'constructor' }], {}, 1).nodes).toHaveLength(1);
});
