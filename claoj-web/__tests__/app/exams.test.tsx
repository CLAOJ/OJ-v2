import { createElement } from 'react';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ExamsPageContent from '@/app/[locale]/exams/ExamsPageContent';
import ExamPageContent from '@/app/[locale]/exams/[slug]/ExamPageContent';
import api from '@/lib/api';
import type { ExamDetail, ExamList, ExamListItem } from '@/lib/exams';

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
            const s = (get(full(key)) ?? full(key)).replace(/\{(\w+), plural, one \{([^}]*)\} other \{([^}]*)\}\}/g,
                (_, k, one, other) => (Number(values?.[k]) === 1 ? one : other).replace('#', String(values?.[k])));
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('@/hooks/useRequireAuth', () => ({ useRequireAuth: () => ({ requireAuth: jest.fn() }) }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/navigation', () => ({ useRouter: () => ({}), Link: ({ href, children, prefetch: _, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: ({ content }: any) => content }));
let mockUser: { username: string } | null = null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false }) }));
// Like Next, the address in the hook follows history.replaceState.
jest.mock('next/navigation', () => {
    const { useSyncExternalStore } = jest.requireActual('react');
    const listeners = new Set<() => void>();
    const replace = window.history.replaceState.bind(window.history);
    window.history.replaceState = (...args) => { replace(...args); listeners.forEach(l => l()); };
    const subscribe = (l: () => void) => { listeners.add(l); return () => listeners.delete(l); };
    return {
        usePathname: () => '/exams',
        useSearchParams: () => new URLSearchParams(useSyncExternalStore(subscribe, () => window.location.search)),
    };
});

const get = api.get as jest.Mock;
const item: ExamListItem = {
    slug: 'ts10', name: 'TS10 2025', category: { slug: 'tuyen-sinh-10', name: 'Tuyển sinh 10' }, year: 2025, date: null, scope: 'province',
    place: { code: 'dak-lak', name: 'Đắk Lắk' }, problem_count: 2, original_count: 5, solved_count: 1, points_min: 3, points_max: 8,
};
const list = (signed_in: boolean, data = [item]): ExamList => ({
    signed_in, data, total: data.length, years: [{ year: 2025, count: 1 }], places: [],
    categories: data.length ? [{ slug: 'tuyen-sinh-10', name: 'Tuyển sinh 10', count: 1, first_year: 2025, last_year: 2025 }] : [],
});
const problem = { day: 0, points: 7, max_score: null, ac_rate: 50, user_count: 4, has_editorial: false, is_solved: false, is_attempted: false };
const detail = (signed_in: boolean): ExamDetail => ({
    ...item, signed_in, duration: null, source: '', note: '', cutoffs: [{ name: 'Gold', score: 180 }],
    problems: [{ ...problem, id: 1, code: 'a', name: 'A', is_solved: true, has_editorial: true }, { ...problem, id: 2, code: 'b', name: 'B', is_attempted: true }],
});
const show = (page: React.ReactElement) => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{page}</QueryClientProvider>,
);

beforeEach(() => {
    get.mockReset();
    mockUser = null;
    window.history.replaceState(null, '', '/exams');
});

describe('the exam list', () => {
    it('shows a guest what the server rendered, without progress or points', () => {
        show(<ExamsPageContent initial={list(false)} initialQuery="" />);
        expect(screen.getByRole('link', { name: 'TS10 2025' })).toHaveAttribute('href', '/exams/ts10');
        expect(screen.getByText(/2.of.5.problems/)).toBeInTheDocument();
        expect(screen.queryByText('1/2')).toBeNull();
        expect(screen.queryByText(/3–8 points/)).toBeNull();
        expect(get).not.toHaveBeenCalled();
        fireEvent.click(screen.getByRole('checkbox', { name: 'Show points' }));
        expect(screen.getByText(/3–8 points/)).toBeInTheDocument();
    });

    it('shows progress only from an answer for the reader', async () => {
        mockUser = { username: 'student' };
        get.mockResolvedValue({ data: list(true) });
        show(<ExamsPageContent initial={list(false)} initialQuery="" />);
        expect(screen.queryByText('1/2')).toBeNull();
        expect(await screen.findByText('1/2')).toBeInTheDocument();
    });

    it('keeps the search in the address, and clears it when nothing is found', async () => {
        get.mockResolvedValue({ data: list(false, []) });
        show(<ExamsPageContent initial={list(false)} initialQuery="" />);
        fireEvent.change(screen.getByLabelText('Search exams'), { target: { value: 'zzz' } });
        expect(window.location.search).toBe('');
        expect(await screen.findByText('No exam matches.')).toBeInTheDocument();
        expect(window.location.search).toBe('?search=zzz');
        expect(get).toHaveBeenCalledTimes(1);
        expect(get).toHaveBeenCalledWith('/exams?search=zzz');
        fireEvent.click(screen.getByRole('button', { name: 'Clear the search' }));
        expect(await screen.findByRole('link', { name: 'TS10 2025' })).toBeInTheDocument();
        expect(window.location.search).toBe('');
    });

    it('keeps the other categories on phones once one is chosen', () => {
        window.history.replaceState(null, '', '/exams?category=tuyen-sinh-10');
        const two = list(false);
        two.categories.push({ slug: 'trai-he', name: 'Trại hè', count: 2, first_year: 2019, last_year: 2025 });
        show(<ExamsPageContent initial={two} initialQuery="?category=tuyen-sinh-10" />);
        // jsdom loads no Tailwind, so the class is what tells.
        const other = screen.getByRole('button', { name: /Trại hè/ });
        expect(other).not.toHaveClass('max-lg:hidden');
        fireEvent.click(other);
        expect(window.location.search).toBe('?category=trai-he');
    });

    it('offers to try again when the list cannot be loaded', async () => {
        get.mockRejectedValueOnce(new Error('down')).mockResolvedValue({ data: list(false) });
        show(<ExamsPageContent initial={null} initialQuery="" />);
        expect(await screen.findByRole('alert')).toHaveTextContent('Could not load the exams.');
        fireEvent.click(screen.getByRole('button', { name: 'Retry' }));
        expect(await screen.findByRole('link', { name: 'TS10 2025' })).toBeInTheDocument();
    });
});

describe('an exam page', () => {
    it('hides the cutoffs until asked', () => {
        show(<ExamPageContent slug="ts10" initial={detail(false)} />);
        expect(screen.queryByText('Gold')).toBeNull();
        fireEvent.click(screen.getByRole('checkbox', { name: 'Show cutoffs' }));
        expect(screen.getByText('Gold')).toBeInTheDocument();
    });

    it('hides points and topics until asked, and only then loads the topics', async () => {
        get.mockResolvedValue({ data: { data: { a: [{ slug: 'nope', name: 'Tham lam' }] } } });
        show(<ExamPageContent slug="ts10" initial={detail(false)} />);
        expect(screen.queryByText(/7 points/)).toBeNull();
        expect(get).not.toHaveBeenCalled();
        expect(screen.getByRole('checkbox', { name: 'Show topics' })).toHaveAccessibleDescription(/give away the solution/);
        fireEvent.click(screen.getByRole('checkbox', { name: 'Show topics' }));
        expect(await screen.findByText(/Tham lam/)).toBeInTheDocument();
        expect(get.mock.calls).toEqual([['/exam/ts10/topics']]);
        fireEvent.click(screen.getByRole('checkbox', { name: 'Show points' }));
        expect(screen.getAllByText(/7 points/)).toHaveLength(2);
    });

    it('hides the AC rate and the number of solvers until asked', () => {
        show(<ExamPageContent slug="ts10" initial={detail(false)} />);
        expect(screen.queryByText(/AC rate 50%|4 solvers/)).toBeNull();
        fireEvent.click(screen.getByRole('checkbox', { name: 'Show AC rate' }));
        expect(screen.getAllByText('AC rate 50% · 4 solvers')).toHaveLength(2);
    });

    it('hides editorials until asked, and offers them only when there are any', () => {
        const exam = detail(false);
        const { unmount } = show(<ExamPageContent slug="ts10" initial={exam} />);
        expect(screen.queryByRole('link', { name: 'Editorial of A' })).toBeNull();
        fireEvent.click(screen.getByRole('checkbox', { name: 'Show editorials' }));
        expect(screen.getByRole('link', { name: 'Editorial of A' })).toHaveAttribute('href', '/problem/a/editorial');
        expect(screen.queryByRole('link', { name: 'Editorial of B' })).toBeNull();
        unmount();
        show(<ExamPageContent slug="ts10" initial={{ ...exam, problems: exam.problems.map(p => ({ ...p, has_editorial: false })) }} />);
        expect(screen.queryByRole('checkbox', { name: 'Show editorials' })).toBeNull();
    });

    it('always shows what each problem is worth during a mock exam, without asking', async () => {
        mockUser = { username: 'student' };
        const exam = { ...detail(true), problems: detail(true).problems.map((p, i) => ({ ...p, max_score: i ? null : 3.5, has_editorial: false })) };
        const end = new Date(Date.now() + 3_600_000).toISOString();
        get.mockImplementation(async (url: string) => ({
            data: url === '/me/exam-attempt' ? {
                now: new Date().toISOString(),
                attempt: { id: 1, exam: { slug: 'ts10', name: 'TS10 2025' }, day: 0, mode: 'exam', started_at: end, ends_at: end, problems: [] },
            } : url.startsWith('/me/') ? { data: [], total: 0, comparison: null, best: [] } : exam,
        }));
        show(<ExamPageContent slug="ts10" initial={exam} />);
        expect(await screen.findByText(/3\.5 points in the exam/)).toBeInTheDocument();
        expect(screen.getByText(/100 points in the exam/)).toBeInTheDocument();
        expect(screen.queryByText(/7 points/)).toBeNull();
        expect(screen.queryByText(/AC rate 50%/)).toBeNull();
        fireEvent.click(screen.getByRole('checkbox', { name: 'Show AC rate' }));
        expect(screen.getAllByText(/AC rate 50%.*4 solvers.*in the exam/)).toHaveLength(2);
        for (const name of ['Show points', 'Show editorials', 'Show topics']) expect(screen.queryByRole('checkbox', { name })).toBeNull();
    });

    it('shows what was sent in the running attempt, not what was solved before', async () => {
        mockUser = { username: 'student' };
        const end = new Date(Date.now() + 3_600_000).toISOString();
        get.mockImplementation(async (url: string) => ({
            data: url === '/me/exam-attempt' ? {
                now: new Date().toISOString(),
                attempt: { id: 1, exam: { slug: 'ts10', name: 'TS10 2025' }, day: 0, mode: 'practice', started_at: end, ends_at: end,
                    problems: [{ code: 'a', name: 'A', submissions: 0 }, { code: 'b', name: 'B', submissions: 2 }] },
            } : url.startsWith('/me/') ? { data: [], total: 0, comparison: null, best: [] } : detail(true),
        }));
        show(<ExamPageContent slug="ts10" initial={detail(true)} />);
        const row = (name: string) => screen.getAllByRole('link', { name }).map(a => a.closest('li')).find(li => li?.textContent?.includes('in the exam'));
        await waitFor(() => expect(row('A')).toHaveTextContent(/nothing/i));
        expect(row('B')).toHaveTextContent(/2 submissions/);
        expect(screen.queryByRole('img', { name: 'Solved' })).toBeNull();
    });

    it('marks solved and tried problems for the reader, never for a guest', async () => {
        const guest = show(<ExamPageContent slug="ts10" initial={detail(false)} />);
        expect(screen.queryByRole('img', { name: 'Solved' })).toBeNull();
        guest.unmount();
        mockUser = { username: 'student' };
        get.mockResolvedValue({ data: detail(true) });
        show(<ExamPageContent slug="ts10" initial={null} />);
        expect(await screen.findByRole('img', { name: 'Solved' })).toBeInTheDocument();
        expect(screen.getByRole('img', { name: 'Attempted, not solved' })).toBeInTheDocument();
    });

    it('says when the exam is not there', async () => {
        get.mockRejectedValue({ response: { status: 404 } });
        show(<ExamPageContent slug="gone" initial={null} />);
        await waitFor(() => expect(screen.getByRole('heading')).toHaveTextContent('This exam was not found.'));
        expect(screen.queryByRole('button', { name: 'Retry' })).toBeNull();
    });
});
