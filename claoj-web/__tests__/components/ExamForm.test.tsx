import { createElement } from 'react';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ExamForm } from '@/components/admin/ExamForm';
import api from '@/lib/api';
import type { AdminExam, ExamSuggestion } from '@/lib/exams';

jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/en.json');
    const get = (path: string): string | undefined => {
        let node: any = messages;
        for (const k of path.split('.')) node = node?.[k];
        return typeof node === 'string' ? node : undefined;
    };
    const useTranslations = (ns?: string) => {
        const full = (key: string) => (ns ? `${ns}.${key}` : key);
        const t = (key: string, values?: Record<string, string | number>) => {
            const s = get(full(key)) ?? full(key);
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
const mockReplace = jest.fn();
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children),
    useRouter: () => ({ replace: mockReplace }),
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn(), patch: jest.fn(), delete: jest.fn() } }));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/common/MarkdownEditor', () => ({
    MarkdownEditor: ({ value, onChange }: any) => createElement('textarea', { 'aria-label': 'note', value, onChange: (e: any) => onChange(e.target.value) }),
}));
jest.mock('@/hooks/useLeaveGuard', () => ({ useLeaveGuard: jest.fn() }));

const patch = api.patch as jest.Mock;
const post = api.post as jest.Mock;

const exam: AdminExam = {
    id: 7, version: 3, name: 'HSG 2024', slug: 'hsg-2024', category_id: 2, year: 2024, date: null, scope: '', place: '', duration: null,
    source: '', note: '', original_count: null, cutoffs: [], is_public: false,
    problems: [
        { problem_id: 11, day: 1, code: 'one', name: 'One', is_public: true },
        { problem_id: 12, day: 1, code: 'two', name: 'Two', is_public: false },
        { problem_id: 13, day: 2, code: '', name: '', is_public: false },
    ],
};
const choices = {
    categories: [{ id: 1, slug: 'a', name: 'TS10' }, { id: 2, slug: 'b', name: 'HSG' }],
    places: [{ code: 'tay-ninh', name: 'Tây Ninh', merged_into: '' }, { code: 'long-an', name: 'Long An', merged_into: 'Tây Ninh' }],
};

function show(props: Partial<Parameters<typeof ExamForm>[0]> = {}) {
    render(
        <QueryClientProvider client={new QueryClient()}>
            <ExamForm exam={exam} canPublish {...choices} {...props} />
        </QueryClientProvider>,
    );
}
const save = () => fireEvent.click(screen.getByRole('button', { name: 'Save' }));

beforeEach(() => jest.clearAllMocks());

it('saves the whole exam with its version, days in order', async () => {
    patch.mockResolvedValue({ data: { version: 4 } });
    show();
    fireEvent.change(screen.getByLabelText('Exam name'), { target: { value: 'HSG quốc gia 2024' } });
    fireEvent.click(screen.getByRole('button', { name: 'Move Problem #13 (you cannot view it) up' }));
    fireEvent.click(screen.getByRole('button', { name: 'Remove “one — One”' }));
    save();
    await waitFor(() => expect(patch).toHaveBeenCalledTimes(1));
    const { problems, ...fields } = exam;
    const { id, ...sent } = fields;
    expect(problems).toHaveLength(3);
    expect(patch).toHaveBeenCalledWith(`/admin/exam/${id}`, {
        ...sent, name: 'HSG quốc gia 2024', version: 3,
        problems: [{ problem_id: 12, day: 1, max_score: null }, { problem_id: 13, day: 1, max_score: null }],
    });
    // The next save goes out with the new version.
    await waitFor(() => expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled());
    save();
    await waitFor(() => expect(patch).toHaveBeenCalledTimes(2));
    expect(patch.mock.calls[1][1].version).toBe(4);
});

it('warns about a date in another year, and still saves it', async () => {
    patch.mockResolvedValue({ data: { version: 4 } });
    show();
    const date = screen.getByLabelText('Date');
    fireEvent.change(date, { target: { value: '2024-03-01' } });
    expect(screen.queryByText(/not in the exam’s year/)).toBeNull();
    fireEvent.change(date, { target: { value: '2023-12-25' } });
    expect(date).toHaveAccessibleDescription(/The date is in 2023, not in the exam’s year \(2024\)/);
    save();
    await waitFor(() => expect(patch).toHaveBeenCalledTimes(1));
    expect(patch.mock.calls[0][1]).toMatchObject({ year: 2024, date: '2023-12-25' });
});

it('saves maximum scores and cutoffs', async () => {
    patch.mockResolvedValue({ data: { version: 4 } });
    show();
    for (const [title, score] of [['one — One', '7'], ['two — Two', '6.5'], ['Problem #13 (you cannot view it)', '6.5']]) {
        fireEvent.change(screen.getByLabelText(`Maximum score of ${title}`), { target: { value: score } });
    }
    const add = screen.getByRole('button', { name: 'Add a cutoff' });
    fireEvent.click(add);
    fireEvent.click(add);
    fireEvent.change(screen.getByLabelText('Name of cutoff 2'), { target: { value: 'Gold' } });
    fireEvent.change(screen.getByLabelText('Score of cutoff 2'), { target: { value: '18.5' } });
    fireEvent.click(screen.getByRole('button', { name: 'Remove cutoff 1' }));
    save();
    await waitFor(() => expect(patch).toHaveBeenCalled());
    expect(patch.mock.calls[0][1]).toMatchObject({ cutoffs: [{ name: 'Gold', score: 18.5 }], problems: [{ max_score: 7 }, { max_score: 6.5 }, { max_score: 6.5 }] });
});

it('marks problems that are not public', () => {
    show();
    const rows = screen.getAllByRole('listitem');
    expect(rows.map(r => !!within(r).queryByText('Not public'))).toEqual([false, true, true]);
});

it.each([
    [409, 'version', /Someone else saved this exam/],
    [400, 'max_score', /Maximum scores must be/],
    [400, 'cutoffs', /Cutoffs need a maximum score/],
    [409, 'slug', /Another exam uses this address/],
    [400, 'original_count', /The original number of problems cannot/],
    [500, undefined, /Your text is still here/],
])('keeps the text when the save fails with %s on %s', async (status, field, message) => {
    patch.mockRejectedValue({ response: { status, data: { error: 'raw', field } } });
    show();
    fireEvent.change(screen.getByLabelText('Exam name'), { target: { value: 'Typed' } });
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent(message);
    expect(screen.getByLabelText('Exam name')).toHaveValue('Typed');
    expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled();
});

it('does not let an editor publish a draft or change a published exam', () => {
    show({ canPublish: false });
    expect(screen.getByRole('checkbox', { name: /Published/ })).toBeDisabled();
    expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled();
});

it('shows a published exam to an editor read-only', () => {
    show({ canPublish: false, exam: { ...exam, is_public: true } });
    expect(screen.getByLabelText('Exam name')).toBeDisabled();
    expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
    expect(screen.getByText(/only someone with the publish permission/)).toBeInTheDocument();
});

const suggestion: ExamSuggestion = {
    key: 'k', name: 'TS10 Long An 2023', category_id: null, year: 2023, scope: 'province', place: 'long-an', exam: null,
    problems: [{ problem_id: 21, code: 'a', name: 'A', day: 0 }, { problem_id: 22, code: 'b', name: 'B', day: 0 }],
};

it('fills in a new exam from a suggestion, leaving out what is unknown', async () => {
    post.mockResolvedValue({ data: { id: 9 } });
    show({ exam: null, suggestion });
    expect(screen.getByLabelText('Kind of exam')).toHaveValue('');
    fireEvent.change(screen.getByLabelText('Kind of exam'), { target: { value: '1' } });
    save();
    await waitFor(() => expect(mockReplace).toHaveBeenCalledWith('/admin/exams/9'));
    expect(post.mock.calls[0][1]).toMatchObject({
        name: 'TS10 Long An 2023', slug: 'ts10-long-an-2023', category_id: 1, year: 2023, scope: 'province', place: 'long-an', is_public: false,
        problems: [{ problem_id: 21, day: 0, max_score: null }, { problem_id: 22, day: 0, max_score: null }],
    });
});

it('adds suggested problems to an exam and keeps its fields', async () => {
    patch.mockResolvedValue({ data: { version: 4 } });
    show({ suggestion: { ...suggestion, exam: { id: 7, name: 'HSG 2024', is_public: false } } });
    save();
    await waitFor(() => expect(patch).toHaveBeenCalled());
    expect(patch.mock.calls[0][1]).toMatchObject({ name: 'HSG 2024', year: 2024, place: '' });
    expect(patch.mock.calls[0][1].problems.map((x: any) => `${x.problem_id}/${x.day}`)).toEqual(['11/1', '12/1', '21/1', '22/1', '13/2']);
});
