import { change } from '@/lib/overview';
import {
    draftOfExam, draftOfProblem, emptyExam, emptyExamProblem, emptyProblem, examContent, loadTyped, matchGroups, problemContent, resultHref, saveTyped, suggestionError,
    type SuggestionFile,
} from '@/lib/suggestions';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { defaults: { baseURL: '/api' } } }));
jest.mock('@/lib/adminApi', () => ({ uploadSlices: jest.fn() }));

const group = (name: string) => ({ name, folder: `de/${name}/`, tests: 3 });

describe('matchGroups', () => {
    it('matches by name, whatever the accents and order', () => {
        expect(matchGroups([{ name: 'Đường đi' }, { name: 'Chia kẹo' }], [group('chiakeo'), group('duongdi')])).toEqual(['de/duongdi/', 'de/chiakeo/']);
    });
    it('gives what has no name of its own in order, and each folder once', () => {
        expect(matchGroups([{ name: 'Kho báu' }, { name: 'Chia kẹo' }, { name: 'Khác' }], [group('bai1'), group('chiakeo')])).toEqual(['de/bai1/', 'de/chiakeo/', '']);
    });
    it('keeps a folder chosen by hand', () => {
        expect(matchGroups([{ name: 'A', folder: 'de/B/' }, { name: 'B' }], [group('A'), group('B')])).toEqual(['de/B/', 'de/A/']);
    });
});

describe('content', () => {
    it('sends only the statement of the chosen kind', () => {
        const p = { ...emptyProblem(), name: 'A', statement: 'text', statement_file: { file: 'f1' } };
        expect(problemContent(p)).toMatchObject({ statement: '', statement_file: { file: 'f1' } });
        expect(problemContent({ ...p, mode: 'text' })).toMatchObject({ statement: 'text', statement_file: {} });
        expect(problemContent({ ...p, mode: 'package' })).toMatchObject({ statement: '', statement_file: {} });
        expect(problemContent(p)).not.toHaveProperty('mode');
    });
    it('reads points with a comma and drops what only the form needs', () => {
        const e = examContent({ ...emptyExam(), problems: [{ ...emptyExamProblem('2,5'), name: 'A', folder: 'a/' }] });
        expect(e.problems[0]).toMatchObject({ points: 2.5, name: 'A', folder: 'a/' });
        expect(e.problems[0]).not.toHaveProperty('key');
    });
    it('opens what was sent the way it was given', () => {
        const pack = { f: { id: 'f', report: { package: true } } as SuggestionFile };
        expect(draftOfProblem({ name: 'A', statement_file: {}, archive: { file: 'f' } }, pack).mode).toBe('package');
        expect(draftOfProblem({ name: 'A', statement: 'x', statement_file: {}, archive: {} }, {}).mode).toBe('text');
        const exam = draftOfExam({ name: 'E', date: '2026-03-05', paper: {}, tests: {}, problems: [{ name: 'A', points: 5, statement_file: {}, archive: { link: 'https://x.y' } }] }, {});
        expect(exam.problems[0]).toMatchObject({ mode: 'paper', points: '5' });
    });
});

it('keeps typed text on the device, without files', () => {
    saveTyped('problem', 'lan', { problem: { name: 'A', statement_file: { file: 'f1' }, archive: { link: 'https://x.y' } } });
    expect(loadTyped('problem', 'lan')).toEqual({ problem: { name: 'A', statement_file: {}, archive: { link: 'https://x.y' } } });
    expect(loadTyped('problem', 'minh')).toBeNull();
});

it('names what went wrong', () => {
    expect(suggestionError(new Error('x')).code).toBe('offline');
    expect(suggestionError({ response: { status: 400, data: { error: 'e', code: 'too_long', field: 'name', args: { max: 100 } } } })).toEqual({ code: 'too_long', field: 'name', args: { max: 100 } });
    expect(suggestionError({ response: { status: 409, data: { error: 'e', field: 'slug' } } })).toMatchObject({ code: 'check', field: 'slug' });
    expect(suggestionError({ response: { status: 500, data: {} } }).code).toBe('failed');
});

it('leads to the draft while it is one, else to the public page', () => {
    expect(resultHref({ kind: 'problem', result_id: 1, result_code: 'abc' }, true)).toBe('/admin/problems/abc/edit');
    expect(resultHref({ kind: 'exam', result_id: 7, result_code: 'hsg' }, false)).toBe('/exams/hsg');
    expect(resultHref({ kind: 'organization', result_id: 3, result_code: 'x' }, false)).toBe('/organization/3');
});

it('compares with the period before', () => {
    expect(change({ now: 1200, before: 1000 })).toBe(20);
    expect(change({ now: 0, before: 4 })).toBe(-100);
    expect(change({ now: 3, before: 0 })).toBeNull();
    expect(change({ now: 0, before: 0 })).toBe(0);
});
