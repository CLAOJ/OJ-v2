import { afterSolving, readTrail, saveTrail } from '@/lib/problemTrail';

const item = (code: string, solved = false) => ({ code, name: code.toUpperCase(), solved });

beforeEach(() => sessionStorage.clear());

it('leads to the next unsolved problem of the list, and back to it with its filters', () => {
    window.history.replaceState(null, '', '/problems?type=3');
    saveTrail({ items: [item('a'), item('b', true), item('c')] });
    expect(afterSolving(readTrail(), 'a')).toEqual({ href: '/problems?type=3', name: undefined, next: item('c'), done: false });
    expect(afterSolving(readTrail(), 'c')).toEqual({ href: '/problems?type=3', name: undefined, next: null, done: false });
    saveTrail({ items: [item('a'), item('b', true)] });
    expect(afterSolving(readTrail(), 'a')).toMatchObject({ next: null, done: true });
});

it('knows nothing of a problem opened from elsewhere, or without a usable record', () => {
    saveTrail({ items: [item('a')] });
    expect(afterSolving(readTrail(), 'z')).toBeNull();
    for (const saved of [null, 'not json', '{}', JSON.stringify({ href: 'https://evil.example', items: [item('a')] }), JSON.stringify({ href: '//evil.example', items: [item('a')] })]) {
        expect(afterSolving(saved, 'a')).toBeNull();
    }
});
