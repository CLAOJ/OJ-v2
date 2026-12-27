import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api_ from '@/lib/api';
import { lessonApi, type LearnPath, type LessonDetail } from '@/lib/lessons';
import LearnPageContent from '../../app/[locale]/learn/LearnPageContent';
import LessonPageContent from '../../app/[locale]/learn/[slug]/LessonPageContent';

// The real Vietnamese catalog, so the required copy is what gets asserted.
jest.mock('next-intl', () => {
    const vi = jest.requireActual('@/i18n/vi.json');
    return {
        useTranslations: (ns: string) => (key: string, values: Record<string, unknown> = {}) =>
            String(vi[ns]?.[key] ?? key).replace(/\{(\w+)\}/g, (_, name) => String(values[name])),
    };
});
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...props }: { href: string; children: React.ReactNode }) => <a href={href} {...props}>{children}</a>,
    usePathname: () => '/learn',
}));
jest.mock('@/components/lessons/LessonContent', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => <div>{content}</div>,
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
let mockUser: { username: string } | null = null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false }) }));
jest.mock('@/lib/lessons', () => ({
    ...jest.requireActual('@/lib/lessons'),
    lessonApi: { path: jest.fn(), detail: jest.fn(), enroll: jest.fn(), unenroll: jest.fn() },
}));

const me = api_.get as jest.Mock;
const api = lessonApi as unknown as Record<'path' | 'detail' | 'enroll' | 'unenroll', jest.Mock>;

const item = (slug: string, number: number, solved: number, total: number) => ({
    slug, title: slug.toUpperCase(), summary: '', number,
    required_total: total, required_solved: solved, is_complete: total > 0 && solved === total,
});
const path: LearnPath = {
    signed_in: true,
    stages: [
        { id: 1, title: 'Basics', summary: '', lessons: [item('a', 1, 3, 3), item('b', 2, 1, 3)] },
        { id: 2, title: 'Later', summary: 'Read elsewhere', lessons: [] },
    ],
    enrolled: true, total: 31, completed: 12, next: { slug: 'b', title: 'B', number: 2 },
};
const guestPath: LearnPath = {
    ...path,
    signed_in: false,
    enrolled: false,
    completed: 0,
    stages: [{ ...path.stages[0], lessons: [item('a', 1, 0, 3), item('b', 2, 0, 3)] }, path.stages[1]],
    next: { slug: 'a', title: 'A', number: 1 },
};

const problem = (code: string, extra: Partial<LessonDetail['problems'][number]>) => ({
    code, name: `Name ${code}`, points: 1, is_required: true, is_solved: false, has_editorial: false, ...extra,
});
const lesson: LessonDetail = {
    signed_in: true,
    slug: 'b', title: 'B', summary: 'S', content: 'Body', number: 2, is_complete: false,
    updated_at: '2026-12-24T00:00:00Z', author: 'teacher', stage: { id: 1, title: 'Basics' },
    problems: [
        problem('opt', { is_required: false }),
        problem('done', { is_solved: true, has_editorial: true }),
        problem('todo', {}),
    ],
    prev: { slug: 'a', title: 'A' }, next: null,
};

const show = (page: React.ReactNode) => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const wrap = (node: React.ReactNode) => <QueryClientProvider client={client}>{node}</QueryClientProvider>;
    const view = render(wrap(page));
    return { rerender: (node: React.ReactNode) => view.rerender(wrap(node)) };
};
// No progress of any kind: no totals, no exercise counts, no status icons.
const noProgress = () => {
    expect(screen.queryByText(/\d+\/\d+/)).toBeNull();
    expect(screen.queryByRole('img')).toBeNull();
    expect(screen.queryByText(/Đã giải|Chưa giải|Tiếp tục/)).toBeNull();
};
const links = () => screen.queryAllByRole('link').map((a) => a.getAttribute('href'));

beforeEach(() => {
    jest.resetAllMocks();
    mockUser = { username: 'u' };
});

describe('learning path', () => {
    const signedIn = async (data: LearnPath) => {
        api.path.mockResolvedValue({ data });
        show(<LearnPageContent initial={guestPath} />);
        await screen.findByText(`${data.completed}/${data.total} bài`);
    };

    it('shows totals, the continue link and unwritten stages', async () => {
        await signedIn(path);
        expect(screen.getByRole('link', { name: /Tiếp tục: Bài 2 · B/ })).toHaveAttribute('href', '/learn/b');
        expect(screen.getByText('Sắp ra mắt')).toBeInTheDocument();
        expect(screen.getByText('1/3 bài tập')).toBeInTheDocument();
    });

    it('asks a guest to sign in instead of showing zero progress', () => {
        mockUser = null;
        show(<LearnPageContent initial={guestPath} />);
        expect(screen.getByRole('link', { name: 'Đăng nhập' })).toHaveAttribute('href', '/login');
        expect(screen.queryByText(/0\//)).toBeNull();
        expect(screen.queryByText(/Tiếp tục/)).toBeNull();
        expect(screen.getAllByText('3 bài tập')).toHaveLength(2);
        expect(api.path).not.toHaveBeenCalled();
    });

    it('opens only the stage with the next lesson', async () => {
        const stages = [
            { id: 1, title: 'One', summary: '', lessons: [item('a', 1, 3, 3)] },
            { id: 2, title: 'Two', summary: '', lessons: [item('b', 2, 1, 3)] },
            { id: 3, title: 'Three', summary: '', lessons: [item('c', 3, 0, 3)] },
        ];
        const open = () => [...document.querySelectorAll('details')].map((d) => d.open);
        const personalPath = { ...path, stages };
        api.path.mockResolvedValue({ data: personalPath });
        show(<LearnPageContent initial={{ ...personalPath, signed_in: false, enrolled: false }} />);
        expect(open()).toEqual([true, false, false]); // the anonymous copy
        await waitFor(() => expect(open()).toEqual([false, true, false]));
    });

    it('shows no progress until the reader joins, and none again after leaving', async () => {
        let enrolled = false;
        api.path.mockImplementation(async () => ({ data: { ...path, enrolled } }));
        api.enroll.mockImplementation(async () => { enrolled = true; });
        api.unenroll.mockImplementation(async () => { enrolled = false; });
        show(<LearnPageContent initial={guestPath} />);

        const join = await screen.findByRole('button', { name: 'Tham gia khóa học' });
        noProgress();
        expect(document.querySelector('details')?.open).toBe(true);
        fireEvent.click(join);
        expect(await screen.findByText('12/31 bài')).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'Tham gia khóa học' })).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: 'Rời khóa học' }));
        await screen.findByRole('button', { name: 'Tham gia khóa học' });
        noProgress();
    });

    it('shows one bar for the whole path, full only when every lesson is done', async () => {
        await signedIn({ ...path, total: 200, completed: 199 });
        const bar = screen.getByRole('progressbar', { name: 'Tiến độ khóa học' });
        expect(bar).toHaveAttribute('aria-valuenow', '99');
        expect(bar).toHaveAttribute('aria-valuetext', '199/200 bài');
    });

    it('shows no bar to a guest', () => {
        show(<LearnPageContent initial={guestPath} />);
        expect(screen.queryByRole('progressbar')).toBeNull();
    });

    it('says when the path is finished', async () => {
        await signedIn({ ...path, completed: 31, next: null });
        expect(screen.getByText('Bạn đã hoàn thành toàn bộ khóa học!')).toBeInTheDocument();
    });

    it('shows an empty state for an empty path', () => {
        mockUser = null;
        show(<LearnPageContent initial={{ signed_in: false, enrolled: false, stages: [], total: 0, completed: 0, next: null }} />);
        expect(screen.getByText('Chưa có bài học nào.')).toBeInTheDocument();
    });

    it('shows an error with retry, not an empty path, when the API fails', async () => {
        mockUser = null;
        api.path.mockRejectedValueOnce(new Error('down')).mockResolvedValue({ data: guestPath });
        show(<LearnPageContent initial={null} />);
        const alert = await screen.findByRole('alert');
        expect(screen.queryByText('Chưa có bài học nào.')).toBeNull();
        fireEvent.click(within(alert).getByRole('button'));
        expect(await screen.findByText('Sắp ra mắt')).toBeInTheDocument();
    });
});

describe('whose progress', () => {
    const guestAnswer = { data: guestPath };

    it('drops the progress on sign-out', async () => {
        api.path.mockResolvedValue({ data: path });
        const page = <LearnPageContent initial={guestPath} />;
        const { rerender } = show(page);
        await screen.findByText('12/31 bài');
        expect(screen.getAllByRole('img', { name: 'Đã hoàn thành' })).toHaveLength(1);
        mockUser = null;
        rerender(<LearnPageContent initial={guestPath} />);
        noProgress();
    });

    it('shows a guest no solved state on a lesson', () => {
        mockUser = null;
        show(<LessonPageContent slug="b" initial={{ ...lesson, signed_in: false }} />);
        expect(screen.getByRole('link', { name: 'Name done' })).toBeInTheDocument();
        noProgress();
    });

    it('shows an error and no zeros when the signed-in read fails', async () => {
        api.path.mockRejectedValue(new Error('down'));
        show(<LearnPageContent initial={guestPath} />);
        await screen.findByRole('alert');
        expect(screen.getByText('Sắp ra mắt')).toBeInTheDocument();
        noProgress();
    });

    it('refreshes an expired session, then shows the real progress', async () => {
        api.path.mockResolvedValueOnce(guestAnswer).mockResolvedValue({ data: path });
        me.mockResolvedValue({});
        show(<LearnPageContent initial={guestPath} />);
        expect(await screen.findByText('12/31 bài')).toBeInTheDocument();
        expect(me).toHaveBeenCalledWith('/user/me', { _skipAuthRedirect: true });
        expect(api.path).toHaveBeenCalledTimes(2);
    });

    it.each([
        ['the answer is still a guest\'s', () => me.mockResolvedValue({}), 2],
        ['the refresh fails', () => me.mockRejectedValue(new Error('401')), 1],
    ])('shows no zeros and does not loop when %s', async (_, arrange, reads) => {
        api.path.mockResolvedValue(guestAnswer);
        arrange();
        show(<LearnPageContent initial={guestPath} />);
        await waitFor(() => expect(api.path).toHaveBeenCalledTimes(reads));
        await act(() => new Promise((r) => setTimeout(r, 20)));
        expect(api.path).toHaveBeenCalledTimes(reads);
        expect(me).toHaveBeenCalledTimes(1);
        noProgress();
    });
});

describe('lesson', () => {
    it('lists required problems first, labels solved ones and links only real editorials', async () => {
        api.detail.mockResolvedValue({ data: lesson });
        show(<LessonPageContent slug="b" initial={null} />);
        await screen.findByText('Body');
        expect(links().filter((h) => h?.startsWith('/problem/'))).toEqual([
            '/problem/done', '/problem/done/editorial', '/problem/todo', '/problem/opt',
        ]);
        const row = screen.getByRole('link', { name: 'Name done' }).closest('li') as HTMLElement;
        expect(within(row).getByText('Đã giải')).toBeInTheDocument();
        expect(screen.getByText('Không bắt buộc')).toBeInTheDocument();
        expect(links()).toContain('/learn/a');
    });

    it('says a missing lesson is not found', async () => {
        api.detail.mockRejectedValue({ response: { status: 404 } });
        show(<LessonPageContent slug="gone" initial={null} />);
        expect(await screen.findByText('Không tìm thấy bài học.')).toBeInTheDocument();
    });
});
