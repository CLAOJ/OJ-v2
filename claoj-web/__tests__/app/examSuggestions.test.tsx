import { createElement } from 'react';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ExamSuggestionsPage from '@/app/[locale]/admin/exams/suggestions/page';
import AdminExamsPage from '@/app/[locale]/admin/exams/page';
import ExamCategoriesPage from '@/app/[locale]/admin/exams/categories/page';
import api from '@/lib/api';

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
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn(), put: jest.fn(), delete: jest.fn() } }));
let mockPermissions: string[] = [];
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { username: 'x', permissions: mockPermissions } }) }));
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const get = api.get as jest.Mock;
const choices = { categories: [{ id: 1, slug: 'a', name: 'TS10' }, { id: 2, slug: 'b', name: 'HSG' }], places: [] };
const row = { category_id: 1, place: 'Đắk Lắk', problem_count: 2, updated_at: '' };
const exams = {
    ...choices,
    data: [
        { ...row, id: 1, slug: 'live', name: 'Live exam', year: 2025, is_public: true, original_count: 2 },
        { ...row, id: 2, slug: 'draft', name: 'Draft exam', year: 2024, is_public: false, original_count: null },
    ],
};
const problems = [{ problem_id: 5, code: 'p', name: 'P', day: 0 }];
const suggestion = { name: 'New', category_id: null, year: null, scope: '', place: '', problems, exam: null };
const show = (page: React.ReactElement) => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{page}</QueryClientProvider>,
);

beforeEach(() => { jest.clearAllMocks(); mockPermissions = ['judge.edit_exam']; });

it('offers suggestions for review, but not additions to a published exam without the publish permission', async () => {
    get.mockResolvedValue({ data: { ...choices, dismissed: [], unmatched: [], data: [
        { ...suggestion, key: 'k1' }, { ...suggestion, key: 'k2', name: 'More', exam: { id: 1, name: 'Live exam', is_public: true } },
    ] } });
    show(<ExamSuggestionsPage />);
    expect(await screen.findByRole('link', { name: 'Review “New”' })).toHaveAttribute('href', '/admin/exams/new?suggestion=k1');
    expect(screen.queryByRole('link', { name: 'Review “More”' })).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Dismiss “New”' }));
    await waitFor(() => expect(api.post).toHaveBeenCalledWith('/admin/exam-suggestions/dismiss', { key: 'k1' }));
    await waitFor(() => expect(get).toHaveBeenCalledTimes(2));
});

it('finds drafts and exams without an original number, and lets only a publisher delete', async () => {
    get.mockResolvedValue({ data: exams });
    const page = show(<AdminExamsPage />);
    await screen.findByText('Live exam');
    expect(screen.queryByRole('button', { name: /Delete/ })).toBeNull();
    for (const value of ['draft', 'noCount']) {
        fireEvent.change(screen.getByLabelText('Show'), { target: { value } });
        expect(screen.queryByText('Live exam')).toBeNull();
        expect(screen.getByText('Draft exam')).toBeInTheDocument();
    }
    fireEvent.change(screen.getByLabelText('Show'), { target: { value: 'all' } });
    fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'dak lak 2025' } });
    expect(screen.getByText('Live exam')).toBeInTheDocument();
    expect(screen.queryByText('Draft exam')).toBeNull();
    page.unmount();

    mockPermissions = ['judge.publish_exam'];
    mockConfirm.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
    show(<AdminExamsPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'Delete “Live exam”' }));
    await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
    expect(api.delete).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole('button', { name: 'Delete “Live exam”' }));
    await waitFor(() => expect(api.delete).toHaveBeenCalledWith('/admin/exam/1'));
});

it('reorders categories and refuses to delete one in use', async () => {
    mockPermissions = ['judge.publish_exam'];
    get.mockResolvedValue({ data: exams });
    show(<ExamCategoriesPage />);
    fireEvent.click(await screen.findByRole('button', { name: 'Delete “TS10”' }));
    expect(mockConfirm).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole('button', { name: 'Move “HSG” up' }));
    await waitFor(() => expect(api.put).toHaveBeenCalledWith('/admin/exam-category-order', { ids: [2, 1] }));
});
