import { hasLeftContest, joinConflict, joinContest, joinNotice } from '@/lib/contestJoin';

const codeRequired = { response: { status: 403, data: { error: 'access code required' } } };

describe('joinContest', () => {
    it('asks for the access code and retries with it', async () => {
        const post = jest.fn().mockRejectedValueOnce(codeRequired).mockResolvedValueOnce({ data: {} });
        await joinContest('c1', 'code?', { strict: true }, post, () => 's3cret');
        expect(post).toHaveBeenNthCalledWith(1, '/contest/c1/join', { strict: true });
        expect(post).toHaveBeenNthCalledWith(2, '/contest/c1/join', { strict: true, access_code: 's3cret' });
    });

    it('rethrows when the prompt is cancelled or the error is something else', async () => {
        const post = jest.fn().mockRejectedValue(codeRequired);
        await expect(joinContest('c1', 'code?', {}, post, () => null)).rejects.toBe(codeRequired);
        const other = { response: { status: 403, data: { error: 'banned' } } };
        const post2 = jest.fn().mockRejectedValue(other);
        const ask = jest.fn();
        await expect(joinContest('c1', 'code?', {}, post2, ask)).rejects.toBe(other);
        expect(ask).not.toHaveBeenCalled();
    });
});

const refused = (data: object) => ({ response: { status: 409, data } });

it.each([
    [{ code: 'attempt_running', exam: { slug: 'hsg', name: 'HSG' } }, { kind: 'exam', name: 'HSG', href: '/exams/hsg' }],
    [{ code: 'attempt_running', exam: { slug: null, name: 'HSG' } }, { kind: 'exam', name: 'HSG', href: '/exam-attempts' }],
    [{ code: 'contest_running', contest: { key: 'c2', name: 'C2' } }, { kind: 'contest', name: 'C2', href: '/contest/c2' }],
    [{ code: 'in_contest', contest: { key: 'c2', name: 'C2' } }, { kind: 'contest', name: 'C2', href: '/contest/c2' }],
    [{ code: 'contest_left' }, null],
    [{}, null],
])('names what is running: %j', (data, conflict) => expect(joinConflict(refused(data))).toEqual(conflict));

it('knows a contest that was left', () => {
    expect(hasLeftContest(refused({ code: 'contest_left' }))).toBe(true);
    expect(hasLeftContest(new Error())).toBe(false);
});

describe('joinNotice', () => {
    const HOUR = 3_600_000;
    const start = Date.parse('2026-01-01T00:00:00Z');
    const contest = { start_time: '2026-01-01T00:00:00Z', end_time: '2026-01-01T05:00:00Z' };
    const live = start + HOUR;
    const past = start + 6 * HOUR;

    it('says nothing about an ordinary live contest', () => expect(joinNotice(contest, live)).toBeNull());

    it('gives the time that is left', () => {
        expect(joinNotice({ ...contest, strict: true }, live)).toMatchObject({ strict: true, choice: false, virtual: false, duration: 4 * HOUR });
        expect(joinNotice({ ...contest, strict: true }, start - HOUR)).toMatchObject({ duration: 5 * HOUR });
        expect(joinNotice({ ...contest, strict: true, time_limit: 2 * HOUR * 1000 }, live)).toMatchObject({ duration: 2 * HOUR });
    });

    it('always warns about a virtual run, which has a clock', () =>
        expect(joinNotice(contest, past)).toMatchObject({ virtual: true, strict: false, choice: false, duration: 5 * HOUR }));

    it('lets a virtual run of a strict contest choose', () => {
        expect(joinNotice({ ...contest, strict: true }, past)).toMatchObject({ strict: false, choice: true });
        expect(joinNotice({ ...contest, strict: true }, live)).toMatchObject({ strict: true, choice: false });
    });

    it('says which submission counts', () => {
        expect(joinNotice({ ...contest, delayed_results: true, counted: 'best' }, live)).toMatchObject({ delayed: true, counted: 'best' });
        expect(joinNotice({ ...contest, delayed_results: true }, live)).toMatchObject({ counted: 'last' });
    });
});
