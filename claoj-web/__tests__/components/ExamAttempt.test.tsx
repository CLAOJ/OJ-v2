import { createElement, Suspense } from 'react';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ExamAttemptPage from '@/app/[locale]/exam-attempts/[id]/page';
import { AttemptBar } from '@/components/exams/AttemptBar';
import { ExamGuard } from '@/components/exams/ExamGuard';
import { Comparison } from '@/components/exams/Cutoffs';
import { MyAttempts } from '@/components/exams/MyAttempts';
import { StartExam } from '@/components/exams/StartExam';
import { ProblemTimeLeft } from '@/components/exams/TimeLeft';
import api from '@/lib/api';
import { timeMark, toLocalEnd, useRecountAttempt, type AttemptDetail, type AttemptSummary, type RunningAttempt } from '@/lib/examAttempts';
import { openInExamMode } from '@/lib/examLock';
import { toast } from 'sonner';
import type { ExamDetail } from '@/lib/exams';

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
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
jest.mock('sonner', () => ({ toast: { error: jest.fn(), info: jest.fn() } }));

const get = api.get as jest.Mock;
const post = api.post as jest.Mock;
const running: RunningAttempt = {
    id: 7, exam: { slug: 'hsg', name: 'HSG 2026' }, day: 0, mode: 'exam', started_at: '2026-01-01T00:00:00Z', ends_at: '2026-01-01T02:30:00Z',
    problems: [{ code: 'a', name: 'Bài A', submissions: 2 }, { code: 'b', name: 'Bài B', submissions: 0 }],
};
/** What the API answers: an attempt with `left` milliseconds to go, or none. */
let left: number | null;
let mode: RunningAttempt['mode'];
let slug: string | null;
const answers: Record<string, unknown> = {};
beforeEach(() => {
    jest.clearAllMocks();
    mockUser = { username: 'student' };
    left = null;
    mode = 'exam';
    slug = 'hsg';
    mockPath = '/';
    for (const k of Object.keys(answers)) delete answers[k];
    get.mockImplementation(async (url: string) => {
        if (url === '/me/exam-attempt') {
            return { data: left === null ? { now: running.ends_at, attempt: null } : { now: new Date(Date.parse(running.ends_at) - left).toISOString(), attempt: { ...running, mode, exam: { ...running.exam, slug } } } };
        }
        if (url === '/me/contest') return { data: { now: running.ends_at, contest: null } };
        if (!(url in answers)) throw Object.assign(new Error(url), { response: { status: 404 } });
        return { data: answers[url] };
    });
});
const show = (ui: React.ReactElement) => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><Suspense>{ui}</Suspense></QueryClientProvider>,
);
const MIN = 60_000;

it('follows the clock of the server, not of the device', () => {
    // The device is a day behind.
    const received = Date.parse('2025-12-31T01:00:00Z');
    expect(toLocalEnd('2026-01-01T01:00:00Z', running, received).localEnd - received).toBe(90 * MIN);
});

it('announces 15, 5 and 1 minutes', () => {
    expect([16, 15, 6, 5, 2, 1, 0].map(m => timeMark(m * MIN))).toEqual([null, 15, 15, 5, 5, 1, 1]);
});

describe('the bar', () => {
    it('shows time, problems and submissions', async () => {
        left = 90 * MIN;
        show(<AttemptBar current="a" />);
        expect(await screen.findByRole('timer')).toHaveTextContent(/01:(30:00|29:59)/);
        expect(screen.getByText('Bài A')).toHaveAttribute('aria-current', 'page');
        expect(screen.getByRole('link', { name: 'Bài B' })).toHaveAttribute('href', '/problem/b');
        expect(screen.getByText('(2 lần nộp)')).toBeInTheDocument();
        expect(screen.getByRole('status')).toBeEmptyDOMElement();
    });

    it('counts a submission at once', async () => {
        left = 90 * MIN;
        const Submit = () => <button onClick={useRecountAttempt()}>submit</button>;
        show(<><AttemptBar current="a" /><Submit /></>);
        expect(await screen.findByText('(2 lần nộp)')).toBeInTheDocument();
        const { problems } = running;
        running.problems = [{ ...problems[0], submissions: 3 }, problems[1]];
        try {
            fireEvent.click(screen.getByRole('button', { name: 'submit' }));
            expect(await screen.findByText('(3 lần nộp)')).toBeInTheDocument();
        } finally {
            running.problems = problems;
        }
    });

    it('is not there for a guest, who is not even asked about', async () => {
        mockUser = null;
        const { container } = show(<AttemptBar />);
        await act(async () => {});
        expect(container).toBeEmptyDOMElement();
        expect(get).not.toHaveBeenCalled();
    });

    it('does not say that the exam ended when the student logs out', async () => {
        left = 60 * MIN;
        const view = () => <QueryClientProvider client={client}><AttemptBar /></QueryClientProvider>;
        const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
        const { rerender, container } = render(view());
        await screen.findByRole('timer');
        mockUser = null;
        rerender(view());
        await act(async () => {});
        expect(container).toBeEmptyDOMElement();
    });

    it('says that the exam ended when time runs out', async () => {
        left = 4 * MIN;
        jest.useFakeTimers();
        try {
            show(<AttemptBar />);
            await act(async () => { await jest.advanceTimersByTimeAsync(10); });
            expect(screen.getByRole('status')).toHaveTextContent('Còn 5 phút.');
            left = null;
            await act(async () => { await jest.advanceTimersByTimeAsync(4 * MIN + 1000); });
            expect(screen.getByText(/Bài thi thử đã kết thúc/)).toBeInTheDocument();
            expect(screen.getByRole('link', { name: 'Xem kết quả' })).toHaveAttribute('href', '/exam-attempts/7');
        } finally {
            jest.useRealTimers();
        }
    });

    it.each([[121, true], [120, false]])('warns that a short exam does not count: %d minutes left of 150', async (minutes, warns) => {
        left = minutes * MIN;
        mockConfirm.mockResolvedValue(false);
        show(<AttemptBar />);
        const button = await screen.findByRole('button', { name: 'Kết thúc bài thi' });
        await act(async () => { fireEvent.click(button); });
        expect(/mới làm bài được 29 phút: bài thi dưới 30 phút/.test(mockConfirm.mock.calls[0][0])).toBe(warns);
    });

    it('finishes only when confirmed', async () => {
        left = 90 * MIN;
        mockConfirm.mockResolvedValueOnce(false).mockResolvedValue(true);
        post.mockResolvedValue({ data: { id: 7 } });
        show(<AttemptBar />);
        const button = await screen.findByRole('button', { name: 'Kết thúc bài thi' });
        await act(async () => { fireEvent.click(button); });
        expect(post).not.toHaveBeenCalled();
        fireEvent.click(button);
        await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/exam-attempts/7'));
        expect(post).toHaveBeenCalledWith('/me/exam-attempt/7/finish');
    });
});

it('puts the clock beside the submit button only for problems of the exam', async () => {
    left = 90 * MIN;
    show(<><ProblemTimeLeft code="a" /><ProblemTimeLeft code="zzz" /></>);
    expect(await screen.findAllByRole('timer')).toHaveLength(1);
});

const problem = { day: 0, points: 7, max_score: null, ac_rate: 50, user_count: 4, has_editorial: false, is_solved: false, is_attempted: false };
const exam: ExamDetail = {
    slug: 'hsg', name: 'HSG 2026', category: { slug: 'x', name: 'X' }, year: 2026, date: null, scope: '', place: null, problem_count: 3,
    original_count: 4, solved_count: 0, points_min: 1, points_max: 2, signed_in: true, duration: null, source: '', note: '', cutoffs: [],
    problems: [{ ...problem, id: 1, code: 'a', name: 'A', day: 1 }, { ...problem, id: 2, code: 'b', name: 'B', day: 2 }, { ...problem, id: 3, code: 'c', name: 'C', day: 2 }],
};

describe('starting', () => {
    const open = async () => { fireEvent.click(screen.getByRole('button', { name: 'Thi thử' })); return within(await screen.findByRole('dialog')); };

    it('explains the rules and starts with the chosen mode, day and minutes', async () => {
        post.mockResolvedValue({ data: { id: 7 } });
        window.scrollTo = jest.fn();
        show(<StartExam exam={exam} />);
        const dialog = await open();
        expect(dialog.getByText(/lần nộp cuối cùng/)).toBeInTheDocument();
        expect(dialog.getByText(/3\/4 bài/)).toBeInTheDocument();
        expect(dialog.getByText(/chưa thể đăng xuất/)).toBeInTheDocument();
        fireEvent.click(dialog.getByRole('radio', { name: /Luyện tập/ }));
        expect(dialog.getByText(/lần nộp tốt nhất/)).toBeInTheDocument();
        expect(dialog.queryByText(/chưa thể đăng xuất/)).toBeNull();
        fireEvent.change(dialog.getByLabelText('Ngày thi'), { target: { value: '2' } });
        expect(dialog.getByText('2 bài, tổng 200 điểm.')).toBeInTheDocument();
        fireEvent.change(dialog.getByLabelText('Thời gian làm bài (phút)'), { target: { value: '60' } });
        fireEvent.click(dialog.getByRole('button', { name: 'Bắt đầu tính giờ' }));
        await waitFor(() => expect(post).toHaveBeenCalledWith('/exam/hsg/attempts', { mode: 'practice', day: 2, minutes: 60 }));
    });

    it('leaves the minutes to an exam that has a duration', async () => {
        post.mockResolvedValue({ data: { id: 7 } });
        window.scrollTo = jest.fn();
        show(<StartExam exam={{ ...exam, duration: 180 }} />);
        const dialog = await open();
        expect(dialog.queryByLabelText('Thời gian làm bài (phút)')).toBeNull();
        fireEvent.click(dialog.getByRole('button', { name: 'Bắt đầu tính giờ' }));
        await waitFor(() => expect(post).toHaveBeenCalledWith('/exam/hsg/attempts', { mode: 'exam', day: 1 }));
    });

    it.each([['in_contest', /rời kỳ thi/], ['attempt_running', /đang làm một đề khác/], [undefined, /Hãy thử lại/]])('explains a refusal: %s', async (code, message) => {
        post.mockRejectedValue({ response: { status: 409, data: { code } } });
        show(<StartExam exam={exam} />);
        const dialog = await open();
        fireEvent.click(dialog.getByRole('button', { name: 'Bắt đầu tính giờ' }));
        expect(await dialog.findByRole('alert')).toHaveTextContent(message);
    });

    it('sends a guest to sign in', () => {
        mockUser = null;
        show(<StartExam exam={exam} />);
        fireEvent.click(screen.getByRole('button', { name: 'Thi thử' }));
        expect(mockPush).toHaveBeenCalledWith('/login');
        expect(screen.queryByRole('dialog')).toBeNull();
    });
});

const summary: AttemptSummary = {
    id: 7, exam: { slug: 'hsg', name: 'HSG 2026' }, day: 0, mode: 'exam', minutes: 150, own_minutes: false, started_at: '2026-01-01T00:00:00Z',
    seconds: 3600, score: 7.5, max_score: 14, pending: false, best: false,
};

describe('a result', () => {
    const row = { max_score: 7, score: 7, pending: false, submissions: 1, submission_id: 9, submission_ids: [8, 9], seconds: 600, solved_before: false, has_editorial: false };
    const detail: AttemptDetail = {
        ...summary, now: '', ends_at: '', running: false, comparison: null, standing: { higher_than: 80, attempts: 12 },
        problems: [{ ...row, code: 'a', name: 'Bài A', solved_before: true, has_editorial: true }, { ...row, code: null, name: null, score: 0, submissions: 0, submission_id: null, submission_ids: [], seconds: null }],
    };
    const open = async () => { await act(async () => { show(<ExamAttemptPage params={Promise.resolve({ id: '7' })} />); }); };

    it('gives the score and the way to each problem', async () => {
        answers['/exam-attempt/7'] = detail;
        await open();
        expect(await screen.findByRole('heading', { name: 'HSG 2026' })).toBeInTheDocument();
        expect(screen.getByText('7.5')).toBeInTheDocument();
        expect(screen.getByText('Điểm của bạn cao hơn 80% trong số 12 lượt thi khác của đề này.')).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'Bài A' })).toHaveAttribute('href', '/problem/a');
        expect(screen.getByRole('link', { name: /Bài nộp được tính/ })).toHaveAttribute('href', '/submission/9');
        expect(screen.getByRole('link', { name: '#8' })).toHaveAttribute('href', '/submission/8');
        expect(screen.getByRole('link', { name: 'Lời giải' })).toHaveAttribute('href', '/problem/a/editorial');
        expect(screen.getByText('Đã giải trước đó')).toBeInTheDocument();
        expect(screen.getByText('Bài này hiện không còn công khai')).toBeInTheDocument();
        expect(screen.getByText('Chưa nộp')).toBeInTheDocument();
    });

    it.each([[19, 0], [20, 1]])('compares with the others from 20%% on: %d%%', async (higher_than, shown) => {
        answers['/exam-attempt/7'] = { ...detail, standing: { higher_than, attempts: 12 } };
        await open();
        await screen.findByRole('heading', { name: 'HSG 2026' });
        expect(screen.queryAllByText(/lượt thi khác/)).toHaveLength(shown);
    });

    it('never shows a score while something is missing', async () => {
        answers['/exam-attempt/7'] = { ...detail, standing: null, score: null, pending: true, problems: [{ ...detail.problems[0], score: null, pending: true }] };
        await open();
        expect(await screen.findByText(/tự cập nhật/)).toBeInTheDocument();
        expect(screen.getByText('Đang chờ')).toBeInTheDocument();
        expect(screen.queryByText(/lượt thi khác/)).toBeNull();
    });

    it('is not found for someone else', async () => {
        await open();
        expect(await screen.findByText('Không tìm thấy bài thi thử này.')).toBeInTheDocument();
    });
});

describe('past attempts at an exam', () => {
    it('groups them by day, marks the best and adds up the days', async () => {
        answers['/me/exam-attempts?exam=hsg'] = {
            total: 3, comparison: null, best: [{ day: 1, score: 7.5, max_score: 14 }, { day: 2, score: 5, max_score: 14 }],
            data: [{ ...summary, id: 3, day: 2, score: 5, best: true }, { ...summary, id: 2, day: 1, score: 1 }, { ...summary, id: 1, day: 1, best: true }],
        };
        show(<MyAttempts slug="hsg" dayCount={2} />);
        expect(await screen.findByText('Tổng điểm tốt nhất của 2/2 ngày: 12.5/28')).toBeInTheDocument();
        expect(screen.getAllByRole('heading', { level: 3 }).map(h => h.textContent)).toEqual(['Ngày 1', 'Ngày 2']);
        expect(screen.getAllByRole('listitem').map(li => !!within(li).queryByText('Tốt nhất'))).toEqual([false, true, true]);
    });

    it('takes no room before the first one', async () => {
        answers['/me/exam-attempts?exam=hsg'] = { total: 0, comparison: null, best: [], data: [] };
        const { container } = show(<MyAttempts slug="hsg" dayCount={0} />);
        await waitFor(() => expect(get).toHaveBeenCalled());
        expect(container).toBeEmptyDOMElement();
    });
});

it.each([
    [{ comparable: true, score: 12, missing_days: [], reached: 'Nhất' }, 'Với 12 điểm, bạn đạt mức Nhất.'],
    [{ comparable: true, score: 9.4, missing_days: [], reached: null }, 'Bạn được 9.4 điểm, còn thiếu 0.1 điểm để đạt mức Nhì.'],
    [{ comparable: true, score: null, missing_days: [2], reached: null }, 'Hãy làm thêm ngày 2 để so với điểm chuẩn.'],
    [{ comparable: false, score: null, missing_days: [], reached: null }, /^Chỉ để tham khảo/],
])('compares with the cutoffs: %j', (c, text) => {
    show(<Comparison comparison={{ ...c, cutoffs: [{ name: 'Nhất', score: 12 }, { name: 'Nhì', score: 9.5 }] }} />);
    expect(screen.getByText(text)).toBeInTheDocument();
    expect(screen.getAllByRole('term').map(x => x.textContent)).toEqual(['Nhất', 'Nhì']);
});

it.each([
    ['/exams/hsg', true], ['/exam-attempts/7', true], ['/problem/a', true], ['/problem/b/print', true], ['/submission/9', true],
    ['/settings', true], ['/email/change/confirm', true], ['/auth/renew', true],
    ['/', false], ['/exams/other', false], ['/exam-attempts', false], ['/exam-attempts/70', false], ['/problem/zzz', false], ['/problem/a/editorial', false],
    ['/problem/a/tickets', false], ['/submissions', false], ['/submissions/diff/9', false], ['/admin', false], ['/settingsx', false], ['/problem/%', false],
])('exam mode: %s stays open: %s', (path, open) => expect(openInExamMode(path, running)).toBe(open));

describe('the guard around every page', () => {
    const settle = () => act(async () => { await new Promise(r => setTimeout(r, 20)); });
    const visit = async (path: string) => { mockPath = path; show(<ExamGuard>the page</ExamGuard>); await settle(); };

    it('leads from a closed page back to the exam', async () => {
        left = 60 * MIN;
        await visit('/problems');
        expect(mockReplace).toHaveBeenCalledWith('/exams/hsg');
        expect(toast.info).toHaveBeenCalledTimes(1);
        expect(screen.queryByText('the page')).toBeNull();
    });

    it('leads to the attempt when the exam is no longer public', async () => {
        left = 60 * MIN;
        slug = null;
        await visit('/exams');
        expect(mockReplace).toHaveBeenCalledWith('/exam-attempts/7');
    });

    it.each(['practice', 'exam'] as const)('leads from the list to the exam, without a warning, in %s mode', async m => {
        left = 60 * MIN;
        mode = m;
        await visit('/exams');
        expect(mockReplace).toHaveBeenCalledWith('/exams/hsg');
        expect(toast.info).not.toHaveBeenCalled();
    });

    it('leaves other pages alone in practice mode, without an attempt, and for staff viewing as the student', async () => {
        left = 60 * MIN;
        mode = 'practice';
        await visit('/problems');
        left = null;
        await visit('/exams');
        left = 60 * MIN;
        mode = 'exam';
        mockUser = { username: 'student', impersonator_username: 'admin' };
        await visit('/problems');
        expect(screen.getAllByText('the page')).toHaveLength(3);
        expect(mockReplace).not.toHaveBeenCalled();
    });

    it('puts the clock on the settings', async () => {
        left = 60 * MIN;
        await visit('/settings');
        expect(screen.getByRole('timer')).toBeInTheDocument();
        expect(screen.getByText('the page')).toBeInTheDocument();
    });
});
