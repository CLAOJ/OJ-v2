import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { adminLessonApi, type AdminLesson, type AdminLessonStage } from '@/lib/lessons';
import LessonListPage from '../../app/[locale]/admin/lessons/page';
import LessonStatsPage from '../../app/[locale]/admin/lessons/stats/page';
import CreateLessonPage from '../../app/[locale]/admin/lessons/create/page';
import TrackListPage from '../../app/[locale]/admin/lessons/tracks/page';
import EditTrackPage from '../../app/[locale]/admin/lessons/tracks/[id]/page';
import EditLessonPage from '../../app/[locale]/admin/lessons/[id]/edit/page';

jest.mock('next-intl', () => {
    const en = jest.requireActual('@/i18n/en.json');
    return {
        useTranslations: (ns: string) => (key: string, values: Record<string, unknown> = {}) => {
            const s = `${ns}.${key}`.split('.').reduce((node, k) => node?.[k], en);
            return String(s ?? key).replace(/\{(\w+)\}/g, (_, name) => String(values[name]));
        },
    };
});
const mockReplace = jest.fn();
let mockId = '7';
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...props }: { href: string; children: React.ReactNode }) => <a href={href} {...props}>{children}</a>,
    useRouter: () => ({ push: jest.fn(), replace: mockReplace }),
    usePathname: () => '/admin/lessons',
}));
let mockSearch = '';
jest.mock('next/navigation', () => ({ useParams: () => ({ id: mockId }), useSearchParams: () => new URLSearchParams(mockSearch) }));
let mockPerms: string[] = [];
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({ user: { username: 'teacher', permissions: mockPerms }, loading: false }),
}));
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
jest.mock('@/components/lessons/LessonContent', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => <div data-testid="lesson-content">{content}</div>,
}));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: () => null }));
jest.mock('@/lib/lessons', () => ({
    ...jest.requireActual('@/lib/lessons'),
    adminLessonApi: {
        courses: jest.fn(), createCourse: jest.fn(), updateCourse: jest.fn(), removeCourse: jest.fn(),
        list: jest.fn(), detail: jest.fn(), create: jest.fn(), update: jest.fn(), publish: jest.fn(),
        unpublish: jest.fn(), remove: jest.fn(), createStage: jest.fn(), updateStage: jest.fn(),
        removeStage: jest.fn(), reorder: jest.fn(), stats: jest.fn(),
        tracks: jest.fn(), createTrack: jest.fn(), updateTrack: jest.fn(), removeTrack: jest.fn(),
    },
}));

jest.mock('@/lib/publicSearch', () => ({
    searchPublicUsers: jest.fn(async () => []),
    searchPublicProblems: jest.fn(async () => [{ id: 11, label: 'sumk', detail: 'Sum of K' }]),
}));

const api = adminLessonApi as unknown as Record<keyof typeof adminLessonApi, jest.Mock>;

const row = (id: number, title: string, is_public = false) => ({
    id, slug: title.toLowerCase(), title, is_public, author: null, problem_count: 1, updated_at: '2026-12-24T00:00:00Z',
});
const stages: AdminLessonStage[] = [
    { id: 1, title: 'Basics', summary: '', lessons: [row(7, 'Loops'), row(8, 'Arrays', true)] },
    { id: 2, title: 'Later', summary: '', lessons: [] },
];
const lesson: AdminLesson = {
    id: 7, course_id: 1, stage_id: 1, slug: 'loops', title: 'Loops', summary: '', content: 'Body', author_id: null, author: null,
    problems: [
        { problem_id: 3, code: 'aplusb', name: 'A + B', is_required: true },
        { problem_id: 9, code: '', name: '', is_required: false },
    ],
    requires: [], is_public: false, published_at: null, version: 4,
};

const courses = [
    { id: 1, slug: 'cp', title: 'Contests', summary: 'S', position: 1, is_public: true },
    { id: 2, slug: 'cpp', title: 'C++', summary: '', position: 2, is_public: false },
];

// Five minutes, as in QueryProvider.
const newClient = () => new QueryClient({ defaultOptions: { queries: { retry: false, staleTime: 5 * 60 * 1000 } } });
const show = (page: React.ReactNode, client = newClient()) => {
    return render(<QueryClientProvider client={client}>{page}</QueryClientProvider>);
};
const refusal = (status: number, error: string) => ({ response: { status, data: { error } } });

const loopsBelowArrays = [{ ...stages[0], lessons: [row(8, 'Arrays', true), row(7, 'Loops')] }, stages[1]];
const button = (name: string) => screen.getByRole('button', { name });

beforeEach(() => {
    jest.clearAllMocks();
    mockPerms = ['judge.edit_lesson', 'judge.publish_lesson'];
    mockSearch = '';
    api.courses.mockResolvedValue({ data: { courses } });
    api.list.mockResolvedValue({ data: { stages } });
    api.detail.mockResolvedValue({ data: lesson });
    mockId = '7';
});

describe('lesson list', () => {
    it('gives an author no publish, delete, stage or reorder controls, nor a live lesson to edit', async () => {
        mockPerms = ['judge.edit_lesson'];
        show(<LessonListPage />);

        await screen.findByText('Loops');
        expect(screen.queryByRole('button', { name: /publish|delete|move|stage/i })).toBeNull();
        expect(screen.getAllByRole('combobox')).toEqual([screen.getByRole('combobox', { name: 'Course' })]);
        expect(screen.queryByRole('button', { name: /course/i })).toBeNull();
        expect(screen.getByRole('link', { name: 'Edit “Loops”' })).toHaveAttribute('href', '/admin/lessons/7/edit');
        expect(screen.queryByRole('link', { name: 'Edit “Arrays”' })).toBeNull();
    });

    it('sends the whole order after a move, keeps focus, and reloads on a conflict', async () => {
        api.reorder.mockRejectedValue(refusal(409, 'the lesson list changed; reload it before reordering'));
        api.list.mockResolvedValueOnce({ data: { stages } }).mockResolvedValue({ data: { stages: loopsBelowArrays } });
        show(<LessonListPage />);
        const down = await screen.findByRole('button', { name: 'Move “Loops” down' });

        await userEvent.click(down);

        expect(api.reorder).toHaveBeenCalledWith(1, [{ id: 1, lessons: [8, 7] }, { id: 2, lessons: [] }]);
        await waitFor(() => expect(api.list).toHaveBeenCalledTimes(2));
        await waitFor(() => expect(screen.getByRole('button', { name: 'Move “Loops” down' })).toHaveFocus());
    });

    it('moves a lesson to another stage and puts the focus back on its stage picker', async () => {
        api.reorder.mockResolvedValue({});
        api.list.mockResolvedValueOnce({ data: { stages } }).mockResolvedValue({
            data: { stages: [{ ...stages[0], lessons: [row(8, 'Arrays', true)] }, { ...stages[1], lessons: [row(7, 'Loops')] }] },
        });
        show(<LessonListPage />);

        await userEvent.selectOptions(await screen.findByRole('combobox', { name: 'Stage of “Loops”' }), '2');

        expect(api.reorder).toHaveBeenCalledWith(1, [{ id: 1, lessons: [8] }, { id: 2, lessons: [7] }]);
        await waitFor(() => expect(screen.getByRole('combobox', { name: 'Stage of “Loops”' })).toHaveFocus());
    });

    it('blocks reordering after a failed reload until Retry succeeds', async () => {
        api.reorder.mockResolvedValue({});
        api.list.mockResolvedValueOnce({ data: { stages } }).mockRejectedValueOnce(new Error('offline'))
            .mockResolvedValue({ data: { stages: loopsBelowArrays } });
        show(<LessonListPage />);
        await userEvent.click(await screen.findByRole('button', { name: 'Move “Loops” down' }));

        expect(await screen.findByRole('alert')).toHaveTextContent('Could not load the lessons.');
        expect(button('Move “Loops” down')).toHaveAttribute('aria-disabled', 'true');
        await userEvent.click(button('Move “Loops” down'));
        await userEvent.selectOptions(screen.getByRole('combobox', { name: 'Stage of “Loops”' }), '2');
        expect(api.reorder).toHaveBeenCalledTimes(1);

        await userEvent.click(button('Retry'));
        await waitFor(() => expect(screen.queryByRole('alert')).toBeNull());
        await userEvent.click(button('Move “Loops” up'));
        expect(api.reorder).toHaveBeenLastCalledWith(1, [{ id: 1, lessons: [7, 8] }, { id: 2, lessons: [] }]);
    });

    it('does not reorder a cached list before the fetch on opening has finished', async () => {
        const client = newClient();
        const first = show(<LessonListPage />, client);
        await screen.findByText('Loops');
        first.unmount();
        let arrive!: (value: unknown) => void;
        api.list.mockReturnValue(new Promise(resolve => { arrive = resolve; }));
        api.reorder.mockResolvedValue({});

        show(<LessonListPage />, client);
        await userEvent.click(button('Move “Loops” down'));
        expect(api.reorder).not.toHaveBeenCalled();

        arrive({ data: { stages: loopsBelowArrays } });
        await waitFor(() => expect(button('Move “Loops” up')).toHaveAttribute('aria-disabled', 'false'));
        await userEvent.click(button('Move “Loops” up'));
        expect(api.reorder).toHaveBeenCalledWith(1, [{ id: 1, lessons: [7, 8] }, { id: 2, lessons: [] }]);
    });

    it('leaves the focus where the user put it during the reload', async () => {
        api.reorder.mockResolvedValue({});
        let arrive!: (value: unknown) => void;
        api.list.mockResolvedValueOnce({ data: { stages } })
            .mockReturnValue(new Promise(resolve => { arrive = resolve; }));
        show(<LessonListPage />);
        await userEvent.click(await screen.findByRole('button', { name: 'Move “Loops” down' }));
        await userEvent.click(button('New stage'));
        const field = screen.getByLabelText('Stage name');
        field.focus();

        arrive({ data: { stages: loopsBelowArrays } });
        await waitFor(() => expect(api.list).toHaveBeenCalledTimes(2));
        await act(() => new Promise(resolve => setTimeout(resolve, 20)));
        expect(field).toHaveFocus();
    });

    it('publishes a draft, and deletes one only when confirmed', async () => {
        api.publish.mockResolvedValue({});
        api.remove.mockResolvedValue({});
        show(<LessonListPage />);
        await userEvent.click(await screen.findByRole('button', { name: 'Publish “Loops”' }));
        expect(api.publish).toHaveBeenCalledWith(7);

        mockConfirm.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
        await userEvent.click(button('Delete “Loops”'));
        expect(api.remove).not.toHaveBeenCalled();
        api.list.mockResolvedValue({ data: { stages: [{ ...stages[0], lessons: [row(8, 'Arrays', true)] }, stages[1]] } });
        await userEvent.click(button('Delete “Loops”'));
        expect(api.remove).toHaveBeenCalledWith(7);
        // The button went with its row.
        await waitFor(() => expect(screen.getByRole('link', { name: 'New lesson' })).toHaveFocus());
    });

    it('creates, edits and deletes stages', async () => {
        api.createStage.mockResolvedValue({});
        api.updateStage.mockResolvedValue({});
        api.removeStage.mockResolvedValue({});
        mockConfirm.mockResolvedValue(true);
        show(<LessonListPage />);
        await screen.findByText('Loops');

        await userEvent.click(button('New stage'));
        await userEvent.type(screen.getByLabelText('Stage name'), 'Graphs');
        await userEvent.click(button('Save'));
        expect(api.createStage).toHaveBeenCalledWith({ title: 'Graphs', summary: '', course_id: 1 });
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

        await userEvent.click(button('Edit stage “Later”'));
        await userEvent.type(screen.getByLabelText('Short description'), 'Soon');
        await userEvent.click(button('Save'));
        expect(api.updateStage).toHaveBeenCalledWith(2, { title: 'Later', summary: 'Soon' });
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());

        await userEvent.click(button('Delete stage “Later”'));
        expect(api.removeStage).toHaveBeenCalledWith(2);
        await waitFor(() => expect(api.list).toHaveBeenCalledTimes(4));
        await waitFor(() => expect(button('Move “Loops” down')).toHaveAttribute('aria-disabled', 'false'));
    });

    it('offers no new lesson to someone who may not write one', async () => {
        mockPerms = [];
        show(<LessonListPage />);
        await screen.findByText('Loops');
        expect(screen.queryByRole('link', { name: 'New lesson' })).toBeNull();
    });

    it('asks before unpublishing and does nothing when refused', async () => {
        mockConfirm.mockResolvedValue(false);
        show(<LessonListPage />);

        await userEvent.click(await screen.findByRole('button', { name: 'Unpublish “Arrays”' }));

        expect(mockConfirm).toHaveBeenCalled();
        expect(api.unpublish).not.toHaveBeenCalled();
    });
});

describe('courses', () => {
    const picker = () => screen.findByRole('combobox', { name: 'Course' });

    it('loads the lessons of the course in the URL and keeps it on every link', async () => {
        mockSearch = 'khoa=2';
        show(<LessonListPage />);
        await screen.findByText('Loops');
        expect(await picker()).toHaveValue('2');
        expect(api.list.mock.calls).toEqual([[2]]);
        for (const [name, path] of [['Statistics', 'stats'], ['Tracks', 'tracks'], ['New lesson', 'create']]) {
            expect(screen.getByRole('link', { name })).toHaveAttribute('href', `/admin/lessons/${path}?khoa=2`);
        }
        await userEvent.selectOptions(await picker(), '1');
        expect(mockReplace).toHaveBeenCalledWith('/admin/lessons?khoa=1');
    });

    it.each(['khoa=abc', 'khoa=99'])('shows the first course for ?%s', async (search) => {
        mockSearch = search;
        show(<LessonListPage />);
        await screen.findByText('Loops');
        expect(await picker()).toHaveValue('1');
        expect(api.list.mock.calls).toEqual([[1]]);
    });

    it('creates a course hidden, with the slug of its title, and opens it', async () => {
        api.createCourse.mockResolvedValue({ data: { id: 3 } });
        show(<LessonListPage />);
        await userEvent.click(await screen.findByRole('button', { name: 'New course' }));
        expect(screen.getByRole('checkbox', { name: 'Public' })).not.toBeChecked();
        await userEvent.type(screen.getByLabelText('Course name'), 'Nhập môn Python');
        await userEvent.click(button('Save'));
        expect(api.createCourse).toHaveBeenCalledWith({ slug: 'nhap-mon-python', title: 'Nhập môn Python', summary: '', position: 3, is_public: false });
        await waitFor(() => expect(mockReplace).toHaveBeenCalledWith('/admin/lessons?khoa=3'));
        expect(api.courses).toHaveBeenCalledTimes(2);
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    });

    it('knows a saved course even when the list cannot be read again', async () => {
        api.createCourse.mockResolvedValue({ data: { id: 3 } });
        show(<LessonListPage />);
        await userEvent.click(await screen.findByRole('button', { name: 'New course' }));
        await userEvent.type(screen.getByLabelText('Course name'), 'Python');
        api.courses.mockRejectedValue(new Error('offline'));
        await userEvent.click(button('Save'));
        expect(await screen.findByRole('option', { name: /Python/ })).toHaveValue('3');
    });

    it('keeps the course of the URL in the links while the courses load', () => {
        mockSearch = 'khoa=2';
        api.courses.mockReturnValue(new Promise(() => {}));
        show(<LessonListPage />);
        for (const [name, path] of [['Statistics', 'stats'], ['Tracks', 'tracks'], ['New lesson', 'create']]) {
            expect(screen.getByRole('link', { name })).toHaveAttribute('href', `/admin/lessons/${path}?khoa=2`);
        }
    });

    it('links a lesson in the statistics only when readers can open it', async () => {
        const stats = { enrolled: 0, started: 0, completed: 0, total: 0, stages: [{ id: 1, title: 'S', total: 0, completed: 0,
            lessons: [{ slug: 'loops', title: 'Loops', number: 1, required_total: 0, completed: 0 }] }] };
        api.stats.mockResolvedValue({ data: stats });
        const view = show(<LessonStatsPage />);
        expect(await screen.findByRole('link', { name: '1. Loops' })).toHaveAttribute('href', '/learn/loops');
        view.unmount();
        mockSearch = 'khoa=2';
        show(<LessonStatsPage />);
        expect(await screen.findByText('1. Loops')).toBeInTheDocument();
        expect(screen.queryByRole('link', { name: '1. Loops' })).toBeNull();
    });

    it('edits a course without moving its slug, and keeps the dialog when that fails', async () => {
        api.updateCourse.mockRejectedValueOnce(refusal(409, 'this slug is already used')).mockResolvedValue({});
        show(<LessonListPage />);
        await userEvent.click(await screen.findByRole('button', { name: 'Edit course' }));
        await userEvent.type(screen.getByLabelText('Course name'), '!');
        await userEvent.click(button('Save'));
        expect(api.updateCourse).toHaveBeenCalledWith(1, { slug: 'cp', title: 'Contests!', summary: 'S', position: 1, is_public: true });
        await waitFor(() => expect(button('Save')).toBeEnabled());
        await userEvent.click(button('Save'));
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
        expect(mockReplace).not.toHaveBeenCalled();
    });

    it('deletes only a hidden course, when confirmed', async () => {
        const view = show(<LessonListPage />);
        await screen.findByText('Loops');
        expect(screen.queryByRole('button', { name: 'Delete course' })).toBeNull();
        view.unmount();
        mockSearch = 'khoa=2';
        mockConfirm.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
        api.removeCourse.mockResolvedValue({});
        show(<LessonListPage />);
        const remove = await screen.findByRole('button', { name: 'Delete course' });
        await userEvent.click(remove);
        expect(api.removeCourse).not.toHaveBeenCalled();
        await userEvent.click(remove);
        expect(api.removeCourse).toHaveBeenCalledWith(2);
        await waitFor(() => expect(mockReplace).toHaveBeenCalledWith('/admin/lessons'));
    });

    it('offers a retry when the courses cannot be loaded', async () => {
        api.courses.mockRejectedValueOnce(new Error('offline')).mockResolvedValue({ data: { courses } });
        show(<LessonListPage />);
        await userEvent.click(await screen.findByRole('button', { name: 'Retry' }));
        expect(await screen.findByText('Loops')).toBeInTheDocument();
    });

    it('reads statistics and tracks of the chosen course', async () => {
        mockSearch = 'khoa=2';
        api.stats.mockResolvedValue({ data: { enrolled: 0, started: 0, completed: 0, total: 0, stages: [] } });
        api.tracks.mockResolvedValue({ data: { tracks: [], requires: [] } });
        show(<LessonStatsPage />);
        await waitFor(() => expect(api.stats).toHaveBeenCalledWith(2));
        show(<TrackListPage />);
        await waitFor(() => expect(screen.getByRole('link', { name: 'New track' })).toHaveAttribute('href', '/admin/lessons/tracks/new?khoa=2'));
        await waitFor(() => expect(api.tracks).toHaveBeenCalledWith(2));
        for (const link of screen.getAllByRole('link', { name: 'Back to the lessons' })) expect(link).toHaveAttribute('href', '/admin/lessons?khoa=2');
    });

    it('takes the stages of a lesson from its own course, whatever the URL says', async () => {
        api.detail.mockResolvedValue({ data: { ...lesson, course_id: 2 } });
        show(<EditLessonPage />);
        await screen.findByLabelText('Title');
        expect(api.list.mock.calls).toEqual([[2]]);
        expect(screen.getByRole('link', { name: 'Back' })).toHaveAttribute('href', '/admin/lessons?khoa=2');
    });

    it('writes a new lesson into the chosen course', async () => {
        mockSearch = 'khoa=2';
        show(<CreateLessonPage />);
        await screen.findByLabelText('Title');
        expect(api.list).toHaveBeenCalledWith(2);
        expect(screen.getByText('Course: C++')).toBeInTheDocument();
    });

    it('stays in the course it was opened for when another becomes the first', async () => {
        const of = (id: number) => ({ data: { stages: [{ id: id * 10, title: `Stage of ${id}`, summary: '', lessons: [] }] } });
        api.list.mockImplementation(async (id: number) => of(id));
        api.create.mockResolvedValue({ data: { id: 12 } });
        const client = newClient();
        show(<CreateLessonPage />, client);
        await userEvent.type(await screen.findByLabelText('Title'), 'Maps');
        api.courses.mockResolvedValue({ data: { courses: [courses[1], courses[0]] } });
        await act(() => client.invalidateQueries({ queryKey: ['admin-courses'] }));
        await waitFor(() => expect(api.list).toHaveBeenCalledWith(2));
        await act(async () => {});

        expect(screen.getByText('Course: Contests')).toBeInTheDocument();
        await userEvent.click(button('Save'));
        expect(api.create).toHaveBeenCalledWith(expect.objectContaining({ title: 'Maps', stage_id: 10 }));
    });
});

describe('lesson form', () => {
    const title = () => screen.getByLabelText('Title');
    const slug = () => screen.getByLabelText('Slug');
    const save = () => userEvent.click(screen.getByRole('button', { name: 'Save' }));

    it('lets the slug follow the title until the author edits it', async () => {
        show(<CreateLessonPage />);
        await userEvent.type(await screen.findByLabelText('Title'), 'Đồ thị');
        expect(slug()).toHaveValue('do-thi');

        await userEvent.clear(slug());
        await userEvent.type(slug(), 'graphs');
        await userEvent.type(title(), ' cơ bản');

        expect(slug()).toHaveValue('graphs');
    });

    it('creates once and moves to the edit page', async () => {
        api.create.mockResolvedValue({ data: { id: 12 } });
        show(<CreateLessonPage />);
        await userEvent.type(await screen.findByLabelText('Title'), 'Maps');

        await userEvent.dblClick(screen.getByRole('button', { name: 'Save' }));

        expect(api.create).toHaveBeenCalledTimes(1);
        expect(mockReplace).toHaveBeenCalledWith('/admin/lessons/12/edit');
    });

    it('changes the slug of a published lesson only when it is typed', async () => {
        api.detail.mockResolvedValue({ data: { ...lesson, published_at: '2026-12-01T00:00:00Z' } });
        show(<EditLessonPage />);

        const slug = await screen.findByLabelText('Slug');
        await userEvent.type(title(), ' again');
        expect(slug).toHaveValue(lesson.slug);
        await userEvent.type(slug, '-2');
        expect(slug).toHaveValue(`${lesson.slug}-2`);
    });

    it.each([
        ['a conflict', refusal(409, 'this lesson was changed by someone else; reload it before saving'), /changed by someone else/],
        ['a network error', new Error('Network Error'), /Could not save/],
        ['an expired session', refusal(401, 'refresh token not found'), /session has expired/],
    ])('keeps the typed text after %s and says why', async (_, error, message) => {
        api.update.mockRejectedValue(error);
        show(<EditLessonPage />);
        await userEvent.type(await screen.findByLabelText('Title'), ' and more');

        await save();

        expect(await screen.findByRole('alert')).toHaveTextContent(message);
        expect(title()).toHaveValue('Loops and more');
    });

    it('offers the newest version in a new tab after a conflict', async () => {
        api.update.mockRejectedValue(refusal(409, 'changed'));
        api.detail.mockResolvedValueOnce({ data: lesson }).mockResolvedValue({ data: { ...lesson, version: 5 } });
        show(<EditLessonPage />);
        await screen.findByLabelText('Title');

        await save();

        expect(await screen.findByRole('link', { name: /newest version/i })).toHaveAttribute('target', '_blank');
    });

    it('does not offer the newest version when the slug is taken', async () => {
        api.update.mockRejectedValue(refusal(409, 'this slug is already used'));
        show(<EditLessonPage />);
        await screen.findByLabelText('Title');

        await save();

        expect(await screen.findByRole('alert')).toHaveTextContent('this slug is already used');
        expect(screen.queryByRole('link', { name: /newest version/i })).toBeNull();
    });

    it('moves a problem down with the focus, and names each Required box', async () => {
        show(<EditLessonPage />);
        const name = 'Move aplusb — A + B down';
        await screen.findByRole('checkbox', { name: 'Required: aplusb — A + B' });
        expect(screen.getByRole('checkbox', { name: 'Required: Problem #9 (you cannot view it)' })).not.toBeChecked();

        await userEvent.click(button(name));

        expect(button(name)).toHaveFocus();
        expect(screen.getAllByRole('listitem')[1]).toHaveTextContent('aplusb');

        await userEvent.click(button('Remove “aplusb — A + B”'));
        expect(screen.getByRole('combobox', { name: 'Add a public problem' })).toHaveFocus();
    });

    it('asks before an in-app link leaves unsaved changes, and not after saving', async () => {
        api.update.mockResolvedValue({ data: { version: 5 } });
        const ask = jest.spyOn(window, 'confirm').mockReturnValue(false);
        const extra = document.body.appendChild(document.createElement('div'));
        extra.innerHTML = '<a href="/x">in</a><a href="/x" target="_blank">tab</a><a href="/x" download>file</a>'
            + '<a href="#part">anchor</a><a href="https://example.org/">out</a>';
        // jsdom cannot navigate: swallow what the guard lets through.
        const followed: string[] = [];
        const swallow = (e: Event) => {
            followed.push((e.target as HTMLElement).textContent!);
            e.preventDefault();
        };
        extra.addEventListener('click', swallow);
        const link = (name: string) => within(extra).getByText(name);
        show(<EditLessonPage />);
        await screen.findByLabelText('Title');

        fireEvent.click(link('in'));
        expect(ask).not.toHaveBeenCalled();

        await userEvent.type(title(), '!');
        for (const name of ['tab', 'file', 'anchor', 'out']) fireEvent.click(link(name));
        fireEvent.click(link('in'), { ctrlKey: true });
        fireEvent.click(link('in'), { button: 1 });
        expect(ask).not.toHaveBeenCalled();

        followed.length = 0;
        fireEvent.click(link('in'));
        expect(ask).toHaveBeenCalledTimes(1);
        expect(followed).toEqual([]);
        ask.mockReturnValue(true);
        fireEvent.click(link('in'));
        expect(followed).toEqual(['in']);

        ask.mockClear();
        await save();
        await waitFor(() => expect(api.update).toHaveBeenCalled());
        fireEvent.click(link('in'));
        expect(ask).not.toHaveBeenCalled();
        ask.mockRestore();
        extra.remove();
    });

    it('keeps the new lesson form when a reload finds no stages', async () => {
        const client = newClient();
        show(<CreateLessonPage />, client);
        await userEvent.type(await screen.findByLabelText('Title'), 'Maps');
        api.list.mockResolvedValue({ data: { stages: [] } });

        await act(() => client.refetchQueries());

        expect(api.list).toHaveBeenCalledTimes(2);
        expect(title()).toHaveValue('Maps');
    });

    it('waits for fresh stages before showing the stage of a lesson', async () => {
        const client = newClient();
        client.setQueryData(['admin-lessons', 1], [stages[1]]);
        show(<EditLessonPage />, client);

        expect(await screen.findByLabelText('Stage')).toHaveValue('1');
    });

    it('keeps a hidden problem and saves with the version it was given last', async () => {
        api.update.mockResolvedValueOnce({ data: { version: 5 } }).mockResolvedValueOnce({ data: { version: 6 } });
        show(<EditLessonPage />);
        expect(await screen.findByText('Problem #9 (you cannot view it)')).toBeInTheDocument();
        const up = 'Move Problem #9 (you cannot view it) up';

        await userEvent.click(screen.getByRole('button', { name: up }));
        expect(screen.getByRole('button', { name: up })).toHaveFocus();
        await save();
        await save();

        expect(api.update.mock.calls[0]).toEqual([7, expect.objectContaining({
            version: 4, author_id: null,
            problems: [{ problem_id: 9, is_required: false }, { problem_id: 3, is_required: true }],
        })]);
        expect(api.update.mock.calls[1][1].version).toBe(5);
    });

    it('adds a picked problem after the attached ones, as required', async () => {
        api.update.mockResolvedValue({ data: { version: 5 } });
        show(<EditLessonPage />);

        await userEvent.type(await screen.findByRole('combobox', { name: 'Add a public problem' }), 'sum');
        await userEvent.click(await screen.findByRole('option', { name: /sumk/ }));
        await save();

        expect(api.update.mock.calls[0][1].problems).toEqual([
            { problem_id: 3, is_required: true }, { problem_id: 9, is_required: false },
            { problem_id: 11, is_required: true },
        ]);
    });

    it('warns before leaving only while there are unsaved changes', async () => {
        api.update.mockResolvedValue({ data: { version: 5 } });
        show(<EditLessonPage />);
        const leave = () => window.dispatchEvent(new Event('beforeunload', { cancelable: true }));
        await screen.findByLabelText('Title');
        expect(leave()).toBe(true);

        await userEvent.type(title(), '!');
        expect(leave()).toBe(false);

        await save();
        await waitFor(() => expect(leave()).toBe(true));
    });

    it('previews with the renderer students get', async () => {
        show(<EditLessonPage />);
        const body = await screen.findByRole('group', { name: 'Lesson content' });

        await userEvent.click(within(body).getByRole('tab', { name: 'Preview' }));

        expect(within(body).getByTestId('lesson-content')).toHaveTextContent('Body');
    });

    it('explains to an author why a live lesson cannot be edited', async () => {
        mockPerms = ['judge.edit_lesson'];
        api.detail.mockResolvedValue({ data: { ...lesson, is_public: true } });
        show(<EditLessonPage />);

        expect(await screen.findByText(/unpublish it first/i)).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'Save' })).toBeNull();
    });
});

describe('LessonStatsPage', () => {
    const stats = {
        enrolled: 3, started: 2, completed: 0, total: 1,
        stages: [{
            id: 1, title: 'Basics', total: 1, completed: 2, lessons: [
                { slug: 'loops', title: 'Loops', number: 1, required_total: 2, completed: 2 },
                { slug: 'intro', title: 'Intro', number: 2, required_total: 0, completed: 0 },
            ],
        }],
    };

    it('shows each lesson and stage as a share of the people who joined', async () => {
        api.stats.mockResolvedValue({ data: stats });
        show(<LessonStatsPage />);

        expect(await screen.findByRole('progressbar', { name: 'Completed: Loops' })).toHaveAttribute('aria-valuenow', '66');
        expect(screen.getByRole('progressbar', { name: 'Finished the stage: Basics' })).toHaveAttribute('aria-valuenow', '66');
        expect(screen.getAllByText('2 of 3 people')).toHaveLength(2);
        expect(screen.queryByRole('progressbar', { name: 'Completed: Intro' })).toBeNull();
        expect(screen.getByText('No required exercises')).toBeInTheDocument();
    });

    it('says so when nobody has joined, without dividing by zero', async () => {
        api.stats.mockResolvedValue({ data: { ...stats, enrolled: 0, started: 0, stages: [] } });
        show(<LessonStatsPage />);

        expect(await screen.findByText('Nobody has joined the course yet.')).toBeInTheDocument();
        expect(screen.queryByText(/NaN/)).toBeNull();
    });

    it('offers a retry when loading fails', async () => {
        api.stats.mockRejectedValueOnce(refusal(500, 'boom')).mockResolvedValue({ data: stats });
        show(<LessonStatsPage />);

        await userEvent.click(await screen.findByRole('button', { name: /retry|try again/i }));
        expect(await screen.findByRole('progressbar', { name: 'Completed: Loops' })).toBeInTheDocument();
    });
});

describe('tracks', () => {
    const track = {
        id: 7, slug: 'exam', title: 'Exam', summary: '', note: '', kind: 'exam', after_lesson_id: null,
        position: 1, is_public: true, version: 3, items: [{ lesson_id: 8, level: 1 }],
    };
    const live = [{ ...stages[0], lessons: [row(7, 'Loops', true), row(8, 'Arrays', true)] }, stages[1]];
    beforeEach(() => {
        api.list.mockResolvedValue({ data: { stages: live } });
        api.tracks.mockResolvedValue({ data: { tracks: [track], requires: [{ lesson_id: 8, requires_id: 7 }] } });
    });

    it('warns about a missing base until it is added, and saves every field with the version read', async () => {
        api.updateTrack.mockResolvedValue({ data: { version: 4 } });
        show(<EditTrackPage />);
        await screen.findByText('Arrays ← Loops');

        await userEvent.selectOptions(screen.getByRole('combobox', { name: /Loops/ }), '1');
        expect(screen.queryByText('Arrays ← Loops')).toBeNull();
        await userEvent.click(button('Save'));

        const { id: _id, ...fields } = track;
        expect(api.updateTrack).toHaveBeenCalledWith(7, { ...fields, items: [{ lesson_id: 8, level: 1 }, { lesson_id: 7, level: 1 }] });
        await userEvent.click(button('Save'));
        expect(api.updateTrack.mock.lastCall![1].version).toBe(4);
    });

    it('keeps a public track from an author without the publish permission', async () => {
        mockPerms = ['judge.edit_lesson'];
        show(<EditTrackPage />);
        expect(await screen.findByText(/only someone with the publish permission/)).toBeInTheDocument();
        show(<TrackListPage />);
        await screen.findByText('Exam');
        expect(screen.queryByRole('link', { name: 'Edit “Exam”' })).toBeNull();
        expect(screen.queryByRole('button', { name: /Delete/ })).toBeNull();
    });

    it('creates a track hidden and moves on to its edit page', async () => {
        mockId = 'new';
        mockPerms = ['judge.edit_lesson'];
        api.createTrack.mockResolvedValue({ data: { id: 12 } });
        show(<EditTrackPage />);
        await userEvent.type(await screen.findByLabelText('Track name'), 'Đồ thị');
        expect(screen.getByRole('checkbox', { name: 'Public' })).toBeDisabled();
        await userEvent.click(button('Save'));
        expect(api.createTrack).toHaveBeenCalledWith(expect.objectContaining({ course_id: 1, slug: 'do-thi', position: 2, is_public: false, items: [] }));
        await waitFor(() => expect(mockReplace).toHaveBeenCalledWith('/admin/lessons/tracks/12?khoa=1'));
    });

    it('saves the lessons to learn first', async () => {
        api.update.mockResolvedValue({ data: { version: 5 } });
        api.detail.mockResolvedValue({ data: { ...lesson, requires: [8] } });
        show(<EditLessonPage />);
        await userEvent.click(await screen.findByRole('button', { name: 'Remove Arrays' }));
        await userEvent.click(button('Save'));
        expect(api.update.mock.lastCall![1].requires).toEqual([]);
    });
});
