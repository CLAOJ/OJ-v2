import { createElement } from 'react';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { ContestBar } from '@/components/contests/ContestBar';
import { RegisterButton } from '@/components/contests/RegisterButton';
import { ExamGuard } from '@/components/exams/ExamGuard';
import { ProblemTimeLeft } from '@/components/exams/TimeLeft';
import { useJoinContest } from '@/hooks/useJoinContest';
import type { ActiveContest } from '@/lib/activeContest';
import api from '@/lib/api';
import { openInStrictContest } from '@/lib/examLock';
import { toast } from 'sonner';

jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/vi.json');
    const useTranslations = (ns?: string) => (key: string, values?: Record<string, string | number>) => {
        let node: any = messages;
        for (const k of (ns ? `${ns}.${key}` : key).split('.')) node = node?.[k];
        if (typeof node !== 'string') throw new Error(`missing message ${ns}.${key}`);
        return node.replace(/\{(\w+)\}/g, (_: string, k: string) => String(values?.[k] ?? `{${k}}`));
    };
    return { useTranslations, useLocale: () => 'vi' };
});
const mockPush = jest.fn();
const mockReplace = jest.fn();
let mockPath = '/';
jest.mock('@/navigation', () => ({
    Link: ({ href, children, prefetch: _, ...rest }: any) => createElement('a', { href, ...rest }, children),
    useRouter: () => ({ push: mockPush, replace: mockReplace }),
    usePathname: () => mockPath,
    routing: { locales: ['vi', 'en'] },
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn() } }));
let mockUser: { username: string; impersonator_username?: string } | null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false }) }));
jest.mock('@/hooks/useRequireAuth', () => ({ useRequireAuth: () => ({ requireAuth: (go: () => void) => go() }) }));
jest.mock('sonner', () => ({ toast: { error: jest.fn(), info: jest.fn(), success: jest.fn() } }));

const get = api.get as jest.Mock;
const post = api.post as jest.Mock;
const MIN = 60_000;
const END = '2026-01-01T05:00:00Z';
const live: ActiveContest = {
    key: 'live', name: 'Vòng 1', virtual: false, spectating: false, strict: true, delayed_results: false,
    started_at: '2026-01-01T00:00:00Z', ends_at: END, problems: ['a', 'b'],
};
/** The contest the API gives, with an hour to go, or none. */
let contest: ActiveContest | null;
let left = 60 * MIN;
beforeEach(() => {
    jest.clearAllMocks();
    jest.spyOn(Math, 'random').mockReturnValue(0); // no wait of up to 3 s at the end
    window.scrollTo = jest.fn();
    mockUser = { username: 'student' };
    contest = live;
    left = 60 * MIN;
    mockPath = '/';
    get.mockImplementation(async (url: string) => {
        if (url === '/me/exam-attempt') return { data: { now: END, attempt: null } };
        if (url === '/me/contest') return { data: { now: new Date(Date.parse(END) - left).toISOString(), contest } };
        return { data: { key: 'old', name: 'Kỳ thi cũ' } };
    });
    post.mockResolvedValue({ data: {} });
});
const show = (ui: React.ReactElement) => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{ui}</QueryClientProvider>,
);
const settle = () => act(async () => { await new Promise(r => setTimeout(r, 20)); });

it.each([
    ['/contest/live', true], ['/contest/live/rank/a', true], ['/problem/a', true], ['/problem/b/print', true], ['/submission/9', true],
    ['/submissions', true], ['/settings', true],
    ['/', false], ['/contests', false], ['/contest/live2', false], ['/problem/zzz', false], ['/problem/a/editorial', false], ['/submissions/diff/9', false], ['/admin', false],
])('strict contest: %s stays open: %s', (path, open) => expect(openInStrictContest(path, live)).toBe(open));

describe('the guard', () => {
    const visit = async (path: string) => { mockPath = path; show(<ExamGuard>the page</ExamGuard>); await settle(); };

    it('leads from a closed page to the contest and says why', async () => {
        await visit('/problems');
        expect(mockReplace).toHaveBeenCalledWith('/contest/live');
        expect(toast.info).toHaveBeenCalledWith(expect.stringMatching(/thi xong/), expect.anything());
        expect(screen.queryByText('the page')).toBeNull();
    });

    it('leads from the list to an ordinary contest, and leaves other pages open', async () => {
        contest = { ...live, strict: false };
        await visit('/contests');
        expect(mockReplace).toHaveBeenCalledWith('/contest/live');
        expect(toast.info).not.toHaveBeenCalled();
        mockReplace.mockClear();
        await visit('/problems');
        expect(screen.getByText('the page')).toBeInTheDocument();
        expect(mockReplace).not.toHaveBeenCalled();
    });

    it('does not hold staff who view the site as the student', async () => {
        mockUser = { username: 'student', impersonator_username: 'admin' };
        await visit('/problems');
        expect(screen.getByText('the page')).toBeInTheDocument();
    });
});

describe('the bar', () => {
    it('shows the time left and a virtual run, on any problem of the active contest', async () => {
        contest = { ...live, virtual: true };
        show(<ContestBar problem="a" />);
        expect(await screen.findByRole('timer')).toHaveTextContent(/(01:00:00|59:59)/);
        expect(screen.getByRole('link', { name: 'Vòng 1' })).toHaveAttribute('href', '/contest/live');
        expect(screen.getByText('Tham gia ảo')).toBeInTheDocument();
    });

    it('leads to the submissions of the contest, only their own while it is strict', async () => {
        const { unmount } = show(<ContestBar problem="a" />);
        expect(await screen.findByRole('link', { name: 'Bài nộp' })).toHaveAttribute('href', '/submissions?contest=live&user=student');
        unmount();
        contest = { ...live, strict: false };
        show(<ContestBar contestKey="live" current="submissions" />);
        expect(await screen.findByRole('timer')).toBeInTheDocument();
        const link = screen.getByRole('link', { name: 'Bài nộp' });
        expect(link).toHaveAttribute('href', '/submissions?contest=live');
        expect(link).toHaveAttribute('aria-current', 'page');
    });

    it('has no clock for another contest, and is not there without one', async () => {
        show(<ContestBar contestKey="old" problem="zzz" />);
        expect(await screen.findByRole('link', { name: 'Kỳ thi cũ' })).toBeInTheDocument();
        expect(screen.queryByRole('timer')).toBeNull();
        const { container } = show(<ContestBar problem="zzz" />);
        await settle();
        expect(container).toBeEmptyDOMElement();
    });

    it('says that the contest ended', async () => {
        jest.useFakeTimers();
        try {
            mockPath = '/problem/a';
            left = MIN / 2; // before the next question of every minute
            show(<ExamGuard><ContestBar problem="a" /></ExamGuard>);
            await act(async () => { await jest.advanceTimersByTimeAsync(10); });
            expect(screen.getByRole('timer')).toBeInTheDocument();
            contest = null;
            await act(async () => { await jest.advanceTimersByTimeAsync(MIN / 2 + 1000); });
            expect(screen.getByText(/Lượt thi .* của bạn đã kết thúc/)).toBeInTheDocument();
        } finally {
            jest.useRealTimers();
        }
    });
});

it('puts the clock beside the submit button', async () => {
    show(<><ProblemTimeLeft code="a" /><ProblemTimeLeft code="zzz" /></>);
    expect(await screen.findAllByRole('timer')).toHaveLength(1);
});

describe('entering', () => {
    const rules = { key: 'c', name: 'C', start_time: new Date(Date.now() - 60 * MIN).toISOString(), end_time: new Date(Date.now() + 60 * MIN).toISOString() };
    const past = { ...rules, end_time: new Date(Date.now() - MIN).toISOString() };
    function Join({ c }: { c: Parameters<ReturnType<typeof useJoinContest>['join']>[0] }) {
        const { join, dialog } = useJoinContest();
        return <>{dialog}<button onClick={() => join(c)}>go</button></>;
    }
    const press = async (c: Parameters<typeof Join>[0]['c']) => { show(<Join c={c} />); await act(async () => { fireEvent.click(screen.getByText('go')); }); };

    it('goes straight into an ordinary live contest', async () => {
        await press(rules);
        await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/contest/c'));
        expect(post).toHaveBeenCalledWith('/contest/c/join', {});
    });

    it('warns before a strict one', async () => {
        await press({ ...rules, strict: true });
        const dialog = within(await screen.findByRole('dialog'));
        expect(dialog.getByText(/chỉ mở được kỳ thi này/)).toBeInTheDocument();
        expect(dialog.getByText(/không thể vào lại/)).toBeInTheDocument();
        expect(post).not.toHaveBeenCalled();
        fireEvent.click(dialog.getByRole('button', { name: 'Tham gia kỳ thi' }));
        await waitFor(() => expect(post).toHaveBeenCalledWith('/contest/c/join', {}));
    });

    it('lets a virtual run of a strict contest choose, not strict at first', async () => {
        await press({ ...past, strict: true });
        const dialog = within(await screen.findByRole('dialog'));
        expect(dialog.getByRole('radio', { name: /Tự do/ })).toBeChecked();
        expect(dialog.queryByText(/chỉ mở được kỳ thi này/)).toBeNull();
        fireEvent.click(dialog.getByRole('radio', { name: /Nghiêm ngặt/ }));
        expect(dialog.getByText(/chỉ mở được kỳ thi này/)).toBeInTheDocument();
        fireEvent.click(dialog.getByRole('button', { name: 'Tham gia ảo' }));
        await waitFor(() => expect(post).toHaveBeenCalledWith('/contest/c/join', { strict: true }));
    });

    it('names what is already running and leads there', async () => {
        post.mockRejectedValue({ response: { status: 409, data: { code: 'contest_running', contest: { key: 'live', name: 'Vòng 1' } } } });
        await press(rules);
        await waitFor(() => expect(toast.error).toHaveBeenCalled());
        const [message, { action }] = (toast.error as jest.Mock).mock.calls[0];
        expect(message).toMatch(/Vòng 1/);
        action.onClick();
        expect(mockPush).toHaveBeenCalledWith('/contest/live');
    });

    it('warns when registering, as nobody is asked again', async () => {
        const upcoming = { ...rules, strict: true, start_time: new Date(Date.now() + 60 * MIN).toISOString(), end_time: new Date(Date.now() + 120 * MIN).toISOString() };
        show(<RegisterButton contest={upcoming} registered={false} />);
        fireEvent.click(screen.getByRole('button'));
        const dialog = within(await screen.findByRole('dialog'));
        expect(post).not.toHaveBeenCalled();
        fireEvent.click(dialog.getByRole('button', { name: 'Đăng ký' }));
        await waitFor(() => expect(post).toHaveBeenCalledWith('/contest/c/register'));
    });
});
