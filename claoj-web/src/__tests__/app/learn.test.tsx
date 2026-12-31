import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api_ from '@/lib/api';
import { lessonApi, type Course, type LearnPath, type LessonDetail } from '@/lib/lessons';
import CoursesPageContent from '../../app/[locale]/learn/CoursesPageContent';
import CoursePageContent from '../../app/[locale]/learn/khoa/[slug]/CoursePageContent';
import type { LessonTracks } from '@/lib/lessonTrack';
import TrackPageContent from '../../app/[locale]/learn/lo-trinh/[slug]/TrackPageContent';
import LessonPageContent from '../../app/[locale]/learn/[slug]/LessonPageContent';

// The real Vietnamese catalog, so the required copy is what gets asserted.
jest.mock('next-intl', () => {
    const vi = jest.requireActual('@/i18n/vi.json');
    return {
        useTranslations: (ns: string) => (key: string, values: Record<string, unknown> = {}) =>
            String(vi[ns]?.[key] ?? key).replace(/\{(\w+)\}/g, (_, name) => String(values[name])),
        useLocale: () => 'vi',
    };
});
jest.mock('@/navigation', () => ({
    Link: ({ href, children, replace: _r, scroll: _s, ...props }: { href: string; children: React.ReactNode; replace?: boolean; scroll?: boolean }) => <a href={href} {...props}>{children}</a>,
    usePathname: () => '/learn',
}));
let mockSearch = '';
jest.mock('next/navigation', () => ({ useSearchParams: () => new URLSearchParams(mockSearch) }));
jest.mock('@/components/common/Comments', () => ({ __esModule: true, default: ({ page }: { page: string }) => <p>comments of {page}</p> }));
jest.mock('@/components/lessons/LessonContent', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => <div>{content}</div>,
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
let mockUser: { username: string } | null = null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false }) }));
jest.mock('@/lib/lessons', () => ({
    ...jest.requireActual('@/lib/lessons'),
    lessonApi: { courses: jest.fn(), path: jest.fn(), detail: jest.fn(), tracks: jest.fn(), enroll: jest.fn(), unenroll: jest.fn(), follow: jest.fn(), unfollow: jest.fn(), rate: jest.fn() },
}));

const me = api_.get as jest.Mock;
const api = lessonApi as unknown as Record<'courses' | 'path' | 'detail' | 'tracks' | 'enroll' | 'unenroll' | 'follow' | 'unfollow' | 'rate', jest.Mock>;

const item = (slug: string, number: number, solved: number, total: number) => ({
    slug, title: slug.toUpperCase(), summary: '', number,
    required_total: total, required_solved: solved, is_complete: total > 0 && solved === total,
});
const path: LearnPath = {
    course: { slug: 'cp', title: 'Lập trình thi đấu', summary: '' },
    signed_in: true, following: null,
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
    signed_in: true, id: 12,
    slug: 'b', title: 'B', summary: 'S', content: 'Body', number: 2, is_complete: false,
    updated_at: '2026-12-24T00:00:00Z', author: 'teacher', course: { slug: 'cp', title: 'Lập trình thi đấu' }, stage: { id: 1, title: 'Basics' },
    problems: [
        problem('opt', { is_required: false }),
        problem('done', { is_solved: true, has_editorial: true }),
        problem('todo', {}),
    ],
    rating: { average: null, count: 0 }, comments: 3,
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
    mockSearch = '';
});

describe('course list', () => {
    const course = (slug: string, extra: Partial<Course> = {}): Course => ({
        slug, title: slug.toUpperCase(), summary: `About ${slug}`, lessons: 4, first: { slug: `${slug}-1`, title: 'One', number: 1 },
        enrolled_at: null, following: false, total: 3, completed: 0, next: { slug: `${slug}-2`, title: 'Two', number: 2 }, ...extra,
    });
    const card = (title: string) => within(screen.getByRole('heading', { name: title }).closest('li') as HTMLElement);

    it('shows a guest what each course is, without progress', () => {
        mockUser = null;
        show(<CoursesPageContent initial={{ signed_in: false, courses: [course('cp'), course('cpp'), course('soon', { lessons: 0, first: null, total: 0, next: null })] }} />);
        expect(card('CPP').getByText('About cpp')).toBeInTheDocument();
        expect(card('CPP').getByText('4 bài')).toBeInTheDocument();
        expect(card('CPP').getByRole('link', { name: 'CPP' })).toHaveAttribute('href', '/learn/khoa/cpp');
        expect(screen.getByRole('link', { name: 'Xem khóa học: CPP' })).toHaveAttribute('href', '/learn/khoa/cpp');
        expect(card('SOON').getByText('Sắp ra mắt')).toBeInTheDocument();
        expect(screen.queryByRole('progressbar')).toBeNull();
        noProgress();
        expect(api.courses).not.toHaveBeenCalled();
    });

    it('shows a member the progress and the way on, along the track if there is one', async () => {
        const joined = { enrolled_at: '2026-12-30T00:00:00Z', completed: 1 };
        api.courses.mockResolvedValue({ data: { signed_in: true, courses: [course('cp', { ...joined, following: true }), course('cpp', joined), course('py')] } });
        show(<CoursesPageContent initial={null} />);
        expect(await screen.findByRole('link', { name: 'Tiếp tục: Bài 2 · Two' })).toHaveAttribute('href', '/learn/cpp-2');
        expect(card('CPP').getByRole('progressbar')).toHaveAttribute('aria-valuetext', '1/3 bài');
        expect(screen.getByRole('progressbar', { name: 'Tiến độ khóa học: CP' })).toBeInTheDocument();
        expect(card('PY').queryByRole('progressbar')).toBeNull();
    });

    it('offers a retry when it cannot be loaded, and says when there is no course', async () => {
        mockUser = null;
        api.courses.mockRejectedValueOnce(new Error('down')).mockResolvedValue({ data: { signed_in: false, courses: [] } });
        show(<CoursesPageContent initial={null} />);
        fireEvent.click(within(await screen.findByRole('alert')).getByRole('button'));
        expect(await screen.findByText('Chưa có khóa học nào.')).toBeInTheDocument();
    });
});

describe('learning path', () => {
    it('says a hidden course is not found', async () => {
        api.path.mockRejectedValue({ response: { status: 404 } });
        show(<CoursePageContent slug="gone" initial={null} />);
        expect(await screen.findByText('Không tìm thấy khóa học.')).toBeInTheDocument();
        expect(screen.queryByRole('alert')).toBeNull();
    });

    const signedIn = async (data: LearnPath) => {
        api.path.mockResolvedValue({ data });
        show(<CoursePageContent slug="cp" initial={guestPath} />);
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
        show(<CoursePageContent slug="cp" initial={guestPath} />);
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
        show(<CoursePageContent slug="cp" initial={{ ...personalPath, signed_in: false, enrolled: false }} />);
        expect(open()).toEqual([true, false, false]); // the anonymous copy
        await waitFor(() => expect(open()).toEqual([false, true, false]));
    });

    it('shows no progress until the reader joins, and none again after leaving', async () => {
        let enrolled = false;
        api.path.mockImplementation(async () => ({ data: { ...path, enrolled } }));
        api.enroll.mockImplementation(async () => { enrolled = true; });
        api.unenroll.mockImplementation(async () => { enrolled = false; });
        show(<CoursePageContent slug="cp" initial={guestPath} />);

        const join = await screen.findByRole('button', { name: 'Tham gia khóa học' });
        noProgress();
        expect(document.querySelector('details')?.open).toBe(true);
        expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent('Khóa học Lập trình thi đấu');
        fireEvent.click(join);
        expect(await screen.findByText('12/31 bài')).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'Tham gia khóa học' })).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: 'Rời khóa học' }));
        await screen.findByRole('button', { name: 'Tham gia khóa học' });
        noProgress();
        for (const call of [api.enroll, api.unenroll, api.path]) expect(call).toHaveBeenCalledWith('cp');
    });

    it('shows one bar for the whole path, full only when every lesson is done', async () => {
        await signedIn({ ...path, total: 200, completed: 199 });
        const bar = screen.getByRole('progressbar', { name: 'Tiến độ khóa học' });
        expect(bar).toHaveAttribute('aria-valuenow', '99');
        expect(bar).toHaveAttribute('aria-valuetext', '199/200 bài');
    });

    it('shows no bar to a guest', () => {
        show(<CoursePageContent slug="cp" initial={guestPath} />);
        expect(screen.queryByRole('progressbar')).toBeNull();
    });

    it('says when the path is finished', async () => {
        await signedIn({ ...path, completed: 31, next: null });
        expect(screen.getByText('Bạn đã hoàn thành toàn bộ khóa học!')).toBeInTheDocument();
    });

    it('shows an empty state for an empty path', () => {
        mockUser = null;
        show(<CoursePageContent slug="cp" initial={{ ...guestPath, stages: [], total: 0, completed: 0, next: null }} />);
        expect(screen.getByText('Chưa có bài học nào.')).toBeInTheDocument();
    });

    it('shows an error with retry, not an empty path, when the API fails', async () => {
        mockUser = null;
        api.path.mockRejectedValueOnce(new Error('down')).mockResolvedValue({ data: guestPath });
        show(<CoursePageContent slug="cp" initial={null} />);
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
        const page = <CoursePageContent slug="cp" initial={guestPath} />;
        const { rerender } = show(page);
        await screen.findByText('12/31 bài');
        expect(screen.getAllByRole('img', { name: 'Đã hoàn thành' })).toHaveLength(1);
        mockUser = null;
        rerender(<CoursePageContent slug="cp" initial={guestPath} />);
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
        show(<CoursePageContent slug="cp" initial={guestPath} />);
        await screen.findByRole('alert');
        expect(screen.getByText('Sắp ra mắt')).toBeInTheDocument();
        noProgress();
    });

    it('refreshes an expired session, then shows the real progress', async () => {
        api.path.mockResolvedValueOnce(guestAnswer).mockResolvedValue({ data: path });
        me.mockResolvedValue({});
        show(<CoursePageContent slug="cp" initial={guestPath} />);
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
        show(<CoursePageContent slug="cp" initial={guestPath} />);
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

describe('stats and ratings', () => {
    const rating = { average: 4.6, count: 12 };

    it('shows the course figures, and the histogram only when there is one', () => {
        mockUser = null;
        const { rerender } = show(<CoursePageContent slug="cp" initial={guestPath} stats={{ enrolled: 6, histogram: null, rating: { average: null, count: 2 } }} />);
        expect(screen.getByText('6 người đang học')).toBeInTheDocument();
        expect(screen.queryByText(/đánh giá/)).toBeNull();
        expect(screen.queryByText('Mọi người đã học đến đâu?')).toBeNull();
        rerender(<CoursePageContent slug="cp" initial={guestPath} stats={{ enrolled: 25, histogram: [10, 5, 4, 3, 2, 1], rating }} />);
        expect(screen.getByText('4,6/5 (12 đánh giá)')).toBeInTheDocument();
        expect(screen.getAllByRole('definition').map((d) => d.textContent)).toEqual(['10 người', '5 người', '4 người', '3 người', '2 người', '1 người']);
    });

    it('lets a guest read the average but not rate', () => {
        mockUser = null;
        show(<LessonPageContent slug="b" initial={{ ...lesson, signed_in: false, rating }} />);
        expect(screen.getByText('4,6/5 (12 đánh giá)')).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: '5 sao' })).toBeNull();
        expect(screen.getByRole('link', { name: 'Đăng nhập để đánh giá' })).toHaveAttribute('href', '/login');
    });

    it('saves the stars and shows them', async () => {
        let mine: number | undefined;
        api.detail.mockImplementation(async () => ({ data: { ...lesson, rating: { average: null, count: mine ? 1 : 0, mine } } }));
        api.rate.mockImplementation(async (_: string, stars: number) => { mine = stars; });
        show(<LessonPageContent slug="b" initial={null} />);
        fireEvent.click(await screen.findByRole('button', { name: '4 sao' }));
        await waitFor(() => expect(api.detail).toHaveBeenCalledTimes(2)); // the new figures
        await waitFor(() => expect(screen.getByRole('button', { name: '4 sao' })).toBeEnabled());
        expect(api.rate).toHaveBeenCalledWith('b', 4);
        expect(screen.getByRole('button', { name: '4 sao' })).toHaveAttribute('aria-pressed', 'true');
    });
});

it('keeps the comments of a lesson hidden until asked for', () => {
    mockUser = null;
    show(<LessonPageContent slug="b" initial={{ ...lesson, signed_in: false }} />);
    expect(screen.queryByText('comments of l:12')).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Xem bình luận (3)' }));
    expect(screen.getByText('comments of l:12')).toBeInTheDocument();
    fireEvent.click(screen.getByRole('button', { name: 'Ẩn bình luận' }));
    expect(screen.queryByText('comments of l:12')).toBeNull();
});

describe('learning tracks', () => {
    const lessons = [item('a', 1, 3, 3), item('b', 2, 1, 3), item('c', 3, 0, 0), item('d', 4, 0, 2)];
    const trackPath: LearnPath = { ...path, stages: [{ ...path.stages[0], lessons }] };
    const tracks: LessonTracks = {
        tracks: [
            { slug: 'start', course: 'cp', title: 'Mới', summary: '', note: '', kind: 'exam', after: null, items: [{ slug: 'a', level: 1 }] },
            { slug: 'hsg', course: 'cp', title: 'HSG', summary: 'Tóm tắt', note: 'Vì sao', kind: 'exam', after: 'a',
                items: [{ slug: 'b', level: 1 }, { slug: 'd', level: 1 }, { slug: 'c', level: 2 }] },
        ],
        requires: { d: ['c'] },
    };
    const showTrack = () => show(<TrackPageContent slug="hsg" initialPath={{ ...trackPath, signed_in: false, enrolled: false }} initialTracks={tracks} />);

    it('lists tracks on the course page only when there are any', () => {
        mockUser = null;
        const { rerender } = show(<CoursePageContent slug="cp" initial={guestPath} tracks={[]} />);
        expect(screen.queryByText('Bạn đang chuẩn bị cho điều gì?')).toBeNull();
        rerender(<CoursePageContent slug="cp" initial={guestPath} tracks={tracks.tracks} />);
        expect(screen.getByRole('link', { name: 'HSG' })).toHaveAttribute('href', '/learn/lo-trinh/hsg');
        expect(screen.queryByText('Theo chủ đề')).toBeNull();
    });

    it('shows a guest the chart, the missing base and the way back to the start, without progress', () => {
        mockUser = null;
        showTrack();
        expect(screen.getByRole('link', { name: 'Chưa tới đó? Xem “Mới”' })).toHaveAttribute('href', '/learn/lo-trinh/start');
        expect(screen.getByRole('link', { name: '4 D' })).toHaveAttribute('href', '/learn/d?lt=hsg&muc=1');
        expect(screen.getByRole('link', { name: 'C' })).toHaveAttribute('href', '/learn/c');
        expect(screen.getByRole('link', { name: 'Cốt lõi: 2 bài' })).toHaveAttribute('aria-current', 'true');
        expect(screen.queryByText('Học tiếp')).toBeNull();
        noProgress();
    });

    it('is not found once its course is hidden', async () => {
        api.path.mockRejectedValue({ response: { status: 404 } });
        showTrack();
        expect(await screen.findByText('Không tìm thấy lộ trình.')).toBeInTheDocument();
        expect(screen.queryByRole('heading', { name: 'HSG' })).toBeNull();
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('marks the next lesson and counts only lessons with exercises', async () => {
        mockSearch = 'muc=2';
        api.path.mockResolvedValue({ data: trackPath });
        showTrack();
        expect(await screen.findByText('Đã hoàn thành 0/2 bài')).toBeInTheDocument();
        expect(screen.getByText('Học tiếp').closest('a')).toHaveAttribute('href', '/learn/b?lt=hsg&muc=2');
        expect(screen.queryByText('Cần học trước:')).toBeNull();
    });

    it('lights every lesson to learn first, however far up, and what builds on the one pointed at', () => {
        mockUser = null;
        const chain = { ...tracks, tracks: [{ ...tracks.tracks[1], after: null, items: ['a', 'b', 'c', 'd'].map((slug) => ({ slug, level: 1 })) }], requires: { b: ['a'], c: ['b'], d: ['a'] } };
        show(<TrackPageContent slug="hsg" initialPath={{ ...trackPath, signed_in: false, enrolled: false }} initialTracks={chain} />);
        const dimmed = () => [...document.querySelectorAll('ol > li')].filter((li) => li.className.includes('opacity-40')).map((li) => li.querySelector('a')!.title);
        const box = (title: string) => document.querySelector(`ol a[title="${title}"]`)!.closest('li')!;
        fireEvent.mouseEnter(box('C'));
        expect(dimmed()).toEqual(['D']);
        expect(screen.getAllByText('Học trước')).toHaveLength(2);
        fireEvent.mouseEnter(box('A'));
        expect(dimmed()).toEqual(['C']);
        expect(screen.getAllByText('Học sau')).toHaveLength(2);
        fireEvent.mouseLeave(document.querySelector('ol')!);
        expect(dimmed()).toEqual([]);
        // The keyboard's lesson comes back when the pointer leaves.
        const link = box('C').querySelector('a')!;
        const matches = jest.spyOn(link, 'matches').mockReturnValue(true);
        fireEvent.focus(link);
        fireEvent.mouseEnter(box('A'));
        fireEvent.mouseLeave(document.querySelector('ol')!);
        expect(dimmed()).toEqual(['D']);
        matches.mockRestore();
    });

    it('points to the next lesson when it is beyond the level shown', async () => {
        const done = trackPath.stages[0].lessons.map((l) => l.slug === 'c' ? { ...l, required_total: 1 } : { ...l, is_complete: true });
        api.path.mockResolvedValue({ data: { ...trackPath, stages: [{ ...trackPath.stages[0], lessons: done }] } });
        showTrack();
        expect(await screen.findByRole('link', { name: 'Tiếp tục: Bài 3 · C' })).toHaveAttribute('href', '/learn/c?lt=hsg&muc=2');
    });

    it('follows and leaves a track', async () => {
        api.path.mockResolvedValueOnce({ data: { ...trackPath, enrolled: false } }).mockResolvedValue({ data: { ...trackPath, following: { slug: 'hsg', title: 'HSG' } } });
        api.follow.mockResolvedValue({});
        api.unfollow.mockResolvedValue({});
        showTrack();
        fireEvent.click(await screen.findByRole('button', { name: 'Theo lộ trình này' }));
        expect(await screen.findByText('Đang theo lộ trình này')).toBeInTheDocument();
        expect(api.follow).toHaveBeenCalledWith('hsg');
        fireEvent.click(screen.getByRole('button', { name: 'Bỏ theo' }));
        await waitFor(() => expect(api.unfollow).toHaveBeenCalledWith('cp'));
        expect(screen.getByRole('link', { name: '← Khóa học Lập trình thi đấu' })).toHaveAttribute('href', '/learn/khoa/cp');
    });

    it('names the track being left, and asks a guest to sign in', async () => {
        api.path.mockResolvedValue({ data: { ...trackPath, following: { slug: 'start', title: 'Mới' } } });
        showTrack();
        expect(await screen.findByText(/Bạn đang theo “Mới”/)).toBeInTheDocument();
        mockUser = null;
        showTrack();
        expect(screen.getByRole('link', { name: 'Đăng nhập để theo lộ trình này' })).toHaveAttribute('href', '/login');
    });

    it('leads a follower through the core first, then the rest, on the course page', async () => {
        const at = (done: string[]) => ({ ...trackPath, following: { slug: 'hsg', title: 'HSG' }, stages: [{ ...trackPath.stages[0],
            lessons: ['a', 'b', 'c', 'd'].map((slug, i) => item(slug, i + 1, done.includes(slug) ? 1 : 0, 1)) }] });
        api.tracks.mockResolvedValue({ data: tracks });
        api.path.mockResolvedValue({ data: at(['b']) });
        const first = show(<CoursePageContent slug="cp" initial={null} tracks={tracks.tracks} />);
        expect(await screen.findByRole('link', { name: /Tiếp tục: Bài 4 · D/ })).toHaveAttribute('href', '/learn/d?lt=hsg&muc=1');
        expect(screen.getByRole('progressbar', { name: 'Cốt lõi' })).toHaveAttribute('aria-valuetext', '1/2 bài');
        expect(screen.getByRole('progressbar', { name: 'Cả lộ trình' })).toHaveAttribute('aria-valuetext', '1/3 bài');
        first.rerender(<div />);
        api.path.mockResolvedValue({ data: at(['b', 'd']) });
        show(<CoursePageContent slug="cp" initial={null} tracks={tracks.tracks} />);
        expect(await screen.findByRole('link', { name: /Tiếp tục: Bài 3 · C/ })).toHaveAttribute('href', '/learn/c?lt=hsg&muc=2');
    });

    it('takes a lesson opened from a track on to the next lesson of that track', async () => {
        mockUser = null;
        mockSearch = 'lt=hsg&muc=1';
        api.tracks.mockResolvedValue({ data: tracks });
        api.path.mockResolvedValue({ data: trackPath });
        show(<LessonPageContent slug="b" initial={{ ...lesson, next: { slug: 'c', title: 'C' } }} />);
        expect(await screen.findByRole('link', { name: /Bài tiếp theo/ })).toHaveAttribute('href', '/learn/d?lt=hsg&muc=1');
        expect(screen.queryByRole('link', { name: /Bài trước/ })).toBeNull();
        expect(screen.getByRole('link', { name: /Về sơ đồ “HSG”/ })).toHaveAttribute('href', '/learn/lo-trinh/hsg?muc=1');
    });

    it('offers only the way back when the track cannot be loaded', async () => {
        mockUser = null;
        mockSearch = 'lt=hsg&muc=2';
        api.tracks.mockRejectedValue(new Error('down'));
        api.path.mockResolvedValue({ data: trackPath });
        show(<LessonPageContent slug="b" initial={{ ...lesson, next: { slug: 'c', title: 'C' } }} />);
        await waitFor(() => expect(document.querySelector('a[href="/learn/lo-trinh/hsg?muc=2"]')).toBeInTheDocument());
        expect(screen.queryByRole('link', { name: /Bài tiếp theo/ })).not.toBeInTheDocument();
    });

    it.each(['lt=gone', 'lt=start'])('keeps the course order for ?%s', async (search) => {
        mockUser = null;
        mockSearch = search;
        api.tracks.mockResolvedValue({ data: tracks });
        api.path.mockResolvedValue({ data: trackPath });
        show(<LessonPageContent slug="b" initial={lesson} />);
        expect(await screen.findByRole('link', { name: /Bài trước/ })).toHaveAttribute('href', '/learn/a');
        expect(screen.getByRole('link', { name: '← Khóa học Lập trình thi đấu' })).toHaveAttribute('href', '/learn/khoa/cp');
        expect(api.path).toHaveBeenCalledTimes(search === 'lt=gone' ? 0 : 1);
    });
});
