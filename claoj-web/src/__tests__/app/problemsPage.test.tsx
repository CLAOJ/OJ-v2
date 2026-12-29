import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api from '@/lib/api';
import ProblemsPageContent from '@/app/[locale]/problems/ProblemsPageContent';

jest.mock('next-intl', () => ({ useTranslations: () => (key: string) => key, useLocale: () => 'vi' }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
jest.mock('@/navigation', () => ({
    Link: ({ href, children, prefetch: _, ...props }: { href: string; children: React.ReactNode; prefetch?: boolean }) => <a href={href} {...props}>{children}</a>,
}));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: null, loading: false }) }));
jest.mock('@/components/streak/StreakCalendar', () => ({ StreakCalendar: () => null }));
jest.mock('@/components/common/SuggestEntry', () => ({ SuggestEntry: () => null }));
jest.mock('@/components/ui/PaginationBar', () => ({ PaginationBar: () => null }));
// Like Next, the address in the hook follows history.replaceState.
jest.mock('next/navigation', () => {
    const { useMemo, useSyncExternalStore } = jest.requireActual('react');
    const listeners = new Set<() => void>();
    const replace = window.history.replaceState.bind(window.history);
    window.history.replaceState = (...args) => { replace(...args); listeners.forEach(l => l()); };
    const subscribe = (l: () => void) => { listeners.add(l); return () => listeners.delete(l); };
    return { useSearchParams: () => {
        const search = useSyncExternalStore(subscribe, () => window.location.search);
        return useMemo(() => new URLSearchParams(search), [search]);
    } };
});

const get = api.get as jest.Mock;
const problem = (code: string, is_solved = false) => ({ code, name: `Name ${code}`, points: 1, ac_rate: 50, user_count: 1, group: '', is_solved });
let rows: object[];
const show = async (address = '') => {
    window.history.replaceState(null, '', `/problems${address}`);
    await act(async () => {
        render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><ProblemsPageContent /></QueryClientProvider>);
    });
};
const searchBox = () => screen.getAllByLabelText('search')[0];
const type = (value: string) => fireEvent.change(searchBox(), { target: { value } });
// In steps, as React renders only between them.
const settle = async (ms = 500) => {
    for (let i = 0; i < ms; i += 50) await act(async () => { await jest.advanceTimersByTimeAsync(50); });
};
const asked = () => get.mock.calls.map(c => c[0] as string).filter(u => u.startsWith('/problems?'));

beforeEach(() => {
    jest.useFakeTimers();
    sessionStorage.clear();
    rows = [problem('a', true), problem('b')];
    get.mockReset().mockImplementation(async (url: string) => ({ data: { data: url.startsWith('/problems?') ? rows : [], total: rows.length } }));
});
afterEach(() => jest.useRealTimers());

it('starts from the address and keeps it', async () => {
    await show('?search=day&status=unsolved&page=2');
    await settle();
    expect(searchBox()).toHaveValue('day');
    expect(asked()).toHaveLength(1);
    expect(asked()[0]).toMatch(/search=day&status=unsolved.*page=2/);
    expect(window.location.search).toBe('?search=day&status=unsolved&page=2');
});

it('writes the search into the address once typing stops, back on page 1, with one request', async () => {
    await show('?page=2');
    await settle();
    get.mockClear();
    type('f');
    await settle(200);
    type('fi');
    await settle(200);
    expect(window.location.search).toBe('?page=2');
    expect(asked()).toEqual([]);
    await settle();
    expect(window.location.search).toBe('?search=fi');
    expect(asked()).toHaveLength(1);
    expect(asked()[0]).toMatch(/search=fi&.*page=1&/);
});

it('follows a link that changes the address, but never undoes typing', async () => {
    await show();
    type('fib');
    await settle();
    // The own write has arrived; the reader types on.
    type('fibo');
    expect(searchBox()).toHaveValue('fibo');
    await settle();
    expect(window.location.search).toBe('?search=fibo');
    await act(async () => { window.history.replaceState(null, '', '/problems'); });
    await settle();
    expect(searchBox()).toHaveValue('');
    expect(window.location.search).toBe('');
});

it('says that nothing was found and resets the filters', async () => {
    rows = [];
    await show('?search=zzz');
    await settle();
    expect(screen.getByText('noneFound')).toBeInTheDocument();
    rows = [problem('a')];
    fireEvent.click(screen.getAllByRole('button', { name: 'resetFilters' }).at(-1)!);
    await settle();
    expect(screen.getByRole('link', { name: 'Name a' })).toBeInTheDocument();
    expect(window.location.search).toBe('');
});

it('saves the list, with its filters, for the way to the next problem', async () => {
    await show('?group=2');
    await settle();
    await waitFor(() => expect(JSON.parse(sessionStorage.getItem('problemTrail')!)).toEqual({
        href: '/problems?group=2', items: [{ code: 'a', name: 'Name a', solved: true }, { code: 'b', name: 'Name b', solved: false }],
    }));
});
