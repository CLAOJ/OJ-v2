import { dropDraft, isStaleDraft, loadDraft, saveDraft } from '@/lib/codeDraft';

const free = { attempted: false, attempt: null };
const attempted = { attempted: true, attempt: null };
const exam = { attempted: false, attempt: 7 };
const load = (rules: Parameters<typeof loadDraft>[2]) => loadDraft('a', 'CPP17', rules);
const save = (code: string, attempt: number | null | undefined) => saveDraft('a', 'CPP17', code, attempt);
beforeEach(() => localStorage.clear());

it('keeps unsent code until it is dropped, also for a problem submitted to before', () => {
    save('x', null);
    expect(load(free)).toBe('x');
    expect(load(attempted)).toBe('x');
    expect(loadDraft('a', 'PY3', free)).toBeNull();
    dropDraft('a', 'CPP17');
    expect(load(free)).toBeNull();
    expect(localStorage).toHaveLength(0);
});

it('takes an old draft without a mark for the solution once the problem was submitted to', () => {
    localStorage.setItem('claoj-draft:a:CPP17', 'old');
    expect(load(free)).toBe('old');
    expect(load(attempted)).toBeNull();
    expect(load(exam)).toBeNull();
    save('old', null); // only opened, not changed
    expect(load(attempted)).toBeNull();
    save('new', null);
    expect(load(attempted)).toBe('new');
});

it('starts an exam without anything written before it, another attempt included', () => {
    for (const before of [null, 6]) {
        save(`unsent ${before}`, before);
        save(`unsent ${before}`, 7); // only opened during the exam
        expect(load(exam)).toBeNull();
        expect(isStaleDraft('a', 'CPP17', `unsent ${before}`, exam)).toBe(true);
        expect(isStaleDraft('a', 'CPP17', 'typed just now', exam)).toBe(false);
    }
    save('written in the exam', 7);
    expect(load(exam)).toBe('written in the exam');
    expect(isStaleDraft('a', 'CPP17', 'written in the exam', exam)).toBe(false);
    expect(load(attempted)).toBe('written in the exam');
});

it('keeps what was typed before the page knew about the exam', () => {
    save('typed at once', undefined);
    expect(load(exam)).toBe('typed at once');
    save('typed at once', null);
    expect(load(exam)).toBeNull();
});
