import { render, screen, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api_ from '@/lib/api';
import { lessonApi, type Course } from '@/lib/lessons';
import LearnCard from '@/components/lessons/LearnCard';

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
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
let mockAuth: { user: { username: string } | null; loading: boolean };
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => mockAuth }));
jest.mock('@/lib/lessons', () => ({
    ...jest.requireActual('@/lib/lessons'),
    lessonApi: { courses: jest.fn(), path: jest.fn(), tracks: jest.fn() },
}));

const me = api_.get as jest.Mock;
const fetchCourses = lessonApi.courses as jest.Mock;

const first = { slug: 'nhap-xuat', title: 'Nhập xuất', number: 1 };
const course = (slug: string, extra: Partial<Course> = {}): Course => ({
    slug, title: slug, summary: '', lessons: 31, first, enrolled_at: null, following: false, total: 31, completed: 0, next: first, ...extra,
});
const joined = (slug: string, day: number, extra: Partial<Course> = {}) => course(slug, {
    enrolled_at: `2026-12-0${day}T00:00:00Z`, completed: 12, next: { slug: 'vong-lap', title: 'Vòng lặp', number: 2 }, ...extra,
});
const answer = (courses: Course[], signed_in = true) => fetchCourses.mockResolvedValue({ data: { signed_in, courses } });
const signedIn = { user: { username: 'student' }, loading: false };

const show = (start: React.ComponentProps<typeof LearnCard>['start'] = { lesson: first }) => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const view = render(<QueryClientProvider client={client}><LearnCard start={start} /></QueryClientProvider>);
    return { container: view.container, client };
};
const settled = (client: QueryClient) => waitFor(() => {
    expect(fetchCourses).toHaveBeenCalled();
    expect(client.isFetching()).toBe(0);
});

beforeEach(() => {
    jest.resetAllMocks();
    mockAuth = signedIn;
});

it('only keeps its place while the session is loading', () => {
    mockAuth = { user: null, loading: true };
    expect(show().container.firstChild).toHaveClass('invisible');
    expect(fetchCourses).not.toHaveBeenCalled();
});

it('sends a guest to the first lesson, or to the courses when there are several, without a request', () => {
    mockAuth = { user: null, loading: false };
    show();
    expect(screen.getByRole('link', { name: /Bắt đầu từ Bài 1 · Nhập xuất/ })).toHaveAttribute('href', '/learn/nhap-xuat');
    show('choose');
    expect(screen.getByRole('link', { name: 'Mới học lập trình? Chọn khóa học' })).toHaveAttribute('href', '/learn');
    expect(fetchCourses).not.toHaveBeenCalled();
});

it('sends a reader who has not joined to the first lesson', async () => {
    answer([course('cp')]);
    const view = show();
    expect(view.container.firstChild).toHaveClass('invisible');
    await settled(view.client);
    expect(view.container.firstChild).not.toHaveClass('invisible');
    expect(screen.getByRole('link', { name: /Bắt đầu từ Bài 1 · Nhập xuất/ })).toHaveAttribute('href', '/learn/nhap-xuat');
});

it('continues the course joined last that is not finished', async () => {
    answer([joined('cp', 1), joined('cpp', 2, { next: { slug: 'cpp-ham', title: 'Hàm', number: 5 } }), joined('py', 3, { next: null })]);
    show('choose');
    expect(await screen.findByRole('link', { name: 'Tiếp tục: Bài 5 · Hàm' })).toHaveAttribute('href', '/learn/cpp-ham');
});

it('follows the chosen track, and falls back to the course when it cannot be loaded', async () => {
    const lesson = (slug: string, number: number) => ({ slug, title: slug, summary: '', number, required_total: 1, required_solved: 0, is_complete: false });
    answer([joined('cp', 1, { following: true })]);
    const fetchPath = lessonApi.path as jest.Mock;
    fetchPath.mockResolvedValue({ data: {
        signed_in: true, enrolled: true, following: { slug: 'voi', title: 'VOI' }, stages: [{ id: 1, title: '', summary: '', lessons: [lesson('vong-lap', 2), lesson('hld', 71)] }],
    } });
    const fetchTracks = lessonApi.tracks as jest.Mock;
    fetchTracks.mockResolvedValue({ data: { requires: {}, tracks: [{ slug: 'voi', course: 'cp', title: 'VOI', summary: '', note: '', kind: 'exam', after: null, items: [{ slug: 'hld', level: 1 }] }] } });
    show();
    expect(await screen.findByRole('link', { name: /Bài 71 · hld.*VOI/ })).toHaveAttribute('href', '/learn/hld?lt=voi&muc=1');
    expect(fetchPath).toHaveBeenCalledWith('cp');
    fetchTracks.mockRejectedValue(new Error('500'));
    show();
    expect(await screen.findByRole('link', { name: 'Tiếp tục: Bài 2 · Vòng lặp' })).toBeInTheDocument();
    fetchPath.mockRejectedValue(new Error('500'));
    show();
    await waitFor(() => expect(screen.getAllByRole('link', { name: 'Tiếp tục: Bài 2 · Vòng lặp' })).toHaveLength(2));
});

it.each([
    ['courses without lessons', [course('cp', { lessons: 0, first: null, next: null })], true],
    ['an expired session answered as a guest', [course('cp')], false],
    ['a reader who has finished', [joined('cp', 1, { next: null }), course('cpp')], true],
])('renders nothing for %s', async (_, courses, personal) => {
    me.mockRejectedValue(new Error('401'));
    answer(courses, personal);
    const view = show();
    await settled(view.client);
    expect(view.container).toBeEmptyDOMElement();
});

it('renders nothing when the request fails', async () => {
    fetchCourses.mockRejectedValue(new Error('500'));
    const view = show();
    await settled(view.client);
    expect(view.container).toBeEmptyDOMElement();
});
