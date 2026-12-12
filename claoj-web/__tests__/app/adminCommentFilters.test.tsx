import { createElement } from 'react';
import { render, screen, fireEvent, act, waitFor } from '@testing-library/react';
import CommentsPage from '@/app/[locale]/admin/comments/page';
import { adminCommentApi } from '@/lib/adminApi';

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
            const s = get(full(key)) ?? key;
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('@/lib/adminApi', () => ({
    adminCommentApi: { list: jest.fn(), update: jest.fn(), delete: jest.fn(), bulkHide: jest.fn() },
}));
jest.mock('@/lib/adminSearch', () => ({ searchUsers: jest.fn(async () => []) }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const commentApi = adminCommentApi as jest.Mocked<typeof adminCommentApi>;

const comment = (id: number, body: string) => ({
    id,
    author_id: 1,
    username: 'carol',
    page: '/problem/abc',
    body,
    score: 0,
    hidden: false,
    time: '2026-01-01T00:00:00Z',
    revisions: 0,
});

async function settle() {
    await act(async () => {
        await new Promise(resolve => setTimeout(resolve, 350));
    });
}

beforeEach(() => {
    jest.clearAllMocks();
    commentApi.list.mockResolvedValue({ data: { data: [], total: 60 } } as any);
});

describe('admin comment list filters', () => {
    it('resets to page 1 and sends one request per filter change', async () => {
        render(createElement(CommentsPage));
        await settle();
        expect(commentApi.list).toHaveBeenCalledWith(1, 20, {});

        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await settle();
        expect(commentApi.list).toHaveBeenLastCalledWith(2, 20, {});

        // Typing filters as it goes (debounced), from page 1: the submit button
        // must not fire a second request with the page that is still current.
        fireEvent.change(screen.getByPlaceholderText('Search by body, username, or page...'), { target: { value: 'bug' } });
        await settle();
        const withSearch = commentApi.list.mock.calls.filter(([, , filters]) => (filters as any)?.search === 'bug');
        expect(withSearch).toHaveLength(1);
        expect(withSearch[0][0]).toBe(1);

        fireEvent.click(screen.getByRole('button', { name: /Filter/ }));
        await settle();
        expect(commentApi.list.mock.calls.filter(([, , filters]) => (filters as any)?.search === 'bug')).toHaveLength(1);

        fireEvent.change(document.querySelectorAll('select')[1], { target: { value: 'true' } });
        await settle();
        expect(commentApi.list).toHaveBeenLastCalledWith(1, 20, { search: 'bug', hidden: 'true' });
    });

    it('ignores a slow response that belongs to a filter the admin already changed', async () => {
        const pending: ((value: any) => void)[] = [];
        commentApi.list.mockImplementation(() => new Promise(resolve => {
            pending.push((value) => resolve(value));
        }));

        render(createElement(CommentsPage));
        await settle();
        expect(pending).toHaveLength(1);
        // Page 1 answers first, so the pager knows there is a page 2.
        await act(async () => {
            pending[0]({ data: { data: [comment(1, 'page one row')], total: 60 } });
        });

        // Second page request, then a filter change while it is still in
        // flight: the page-2 answer must not overwrite the filtered rows.
        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await settle();
        expect(pending).toHaveLength(2);

        fireEvent.change(screen.getByPlaceholderText('Search by body, username, or page...'), { target: { value: 'newer' } });
        await settle();
        expect(pending).toHaveLength(3);

        await act(async () => {
            pending[2]({ data: { data: [comment(3, 'newest filter row')], total: 1 } });
        });
        await act(async () => {
            pending[1]({ data: { data: [comment(2, 'stale page two row')], total: 60 } });
        });

        await waitFor(() => expect(screen.getByText('newest filter row')).toBeInTheDocument());
        expect(screen.queryByText('stale page two row')).not.toBeInTheDocument();
    });
});
