import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { adminLessonApi, type AdminLesson, type AdminLessonStage } from '@/lib/lessons';
import LessonListPage from '../../app/[locale]/admin/lessons/page';
import CreateLessonPage from '../../app/[locale]/admin/lessons/create/page';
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
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...props }: { href: string; children: React.ReactNode }) => <a href={href} {...props}>{children}</a>,
    useRouter: () => ({ push: jest.fn(), replace: mockReplace }),
}));
jest.mock('next/navigation', () => ({ useParams: () => ({ id: '7' }) }));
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
        list: jest.fn(), detail: jest.fn(), create: jest.fn(), update: jest.fn(), publish: jest.fn(),
        unpublish: jest.fn(), remove: jest.fn(), createStage: jest.fn(), updateStage: jest.fn(),
        removeStage: jest.fn(), reorder: jest.fn(),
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
    id: 7, stage_id: 1, slug: 'loops', title: 'Loops', summary: '', content: 'Body', author_id: null, author: null,
    problems: [
        { problem_id: 3, code: 'aplusb', name: 'A + B', is_required: true },
        { problem_id: 9, code: '', name: '', is_required: false },
    ],
    is_public: false, published_at: null, version: 4,
};

const show = (page: React.ReactNode) => {
    const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={client}>{page}</QueryClientProvider>);
};
const refusal = (status: number, error: string) => ({ response: { status, data: { error } } });

beforeEach(() => {
    jest.clearAllMocks();
    mockPerms = ['judge.edit_lesson', 'judge.publish_lesson'];
    api.list.mockResolvedValue({ data: { stages } });
    api.detail.mockResolvedValue({ data: lesson });
});

describe('lesson list', () => {
    it('gives an author no publish, delete, stage or reorder controls, nor a live lesson to edit', async () => {
        mockPerms = ['judge.edit_lesson'];
        show(<LessonListPage />);

        await screen.findByText('Loops');
        expect(screen.queryByRole('button', { name: /publish|delete|move|stage/i })).toBeNull();
        expect(screen.queryByRole('combobox')).toBeNull();
        expect(screen.getByRole('link', { name: 'Edit “Loops”' })).toHaveAttribute('href', '/admin/lessons/7/edit');
        expect(screen.queryByRole('link', { name: 'Edit “Arrays”' })).toBeNull();
    });

    it('sends the whole order after a move, keeps focus, and reloads on a conflict', async () => {
        api.reorder.mockRejectedValue(refusal(409, 'the lesson list changed; reload it before reordering'));
        show(<LessonListPage />);
        const down = await screen.findByRole('button', { name: 'Move “Loops” down' });

        await userEvent.click(down);

        expect(api.reorder).toHaveBeenCalledWith([{ id: 1, lessons: [8, 7] }, { id: 2, lessons: [] }]);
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

        expect(api.reorder).toHaveBeenCalledWith([{ id: 1, lessons: [8] }, { id: 2, lessons: [7] }]);
        await waitFor(() => expect(screen.getByRole('combobox', { name: 'Stage of “Loops”' })).toHaveFocus());
    });

    it('asks before unpublishing and does nothing when refused', async () => {
        mockConfirm.mockResolvedValue(false);
        show(<LessonListPage />);

        await userEvent.click(await screen.findByRole('button', { name: 'Unpublish “Arrays”' }));

        expect(mockConfirm).toHaveBeenCalled();
        expect(api.unpublish).not.toHaveBeenCalled();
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

    it('makes the slug read-only once the lesson has been published', async () => {
        api.detail.mockResolvedValue({ data: { ...lesson, published_at: '2026-12-01T00:00:00Z' } });
        show(<EditLessonPage />);

        expect(await screen.findByLabelText('Slug')).toHaveAttribute('readonly');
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
        show(<EditLessonPage />);
        await screen.findByLabelText('Title');

        await save();

        expect(await screen.findByRole('link', { name: /newest version/i })).toHaveAttribute('target', '_blank');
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
