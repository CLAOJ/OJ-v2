import { createElement } from 'react';
import fs from 'fs';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import api from '@/lib/api';
import { adminProblemDataApi } from '@/lib/adminApi';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';
import { PolygonImport } from '@/components/admin/problem-steps/PolygonImport';
import CreateProblemPage from '../../app/[locale]/admin/problems/create/page';
import SubmissionListPage from '../../app/[locale]/submissions/page';
import AdminShell from '../../app/[locale]/admin/AdminShell';

const mockPush = jest.fn();
let mockUser: Record<string, unknown>;
const mockPathname = '/admin/problems/import';

// next-intl ships ESM only, so its own ICU formatter is loaded from the browser
// build: the texts hold {x, select, ...}, which a plain replace cannot check.
const { IntlMessageFormat } = new Function(
    `${fs.readFileSync('node_modules/intl-messageformat/intl-messageformat.iife.js', 'utf8')};return IntlMessageFormat`)();
const mockFormat = (message: string, locale: string, values?: Record<string, unknown>): string =>
    new IntlMessageFormat(message, locale).format(values);
const mockLookup = (key: string) =>
    key.split('.').reduce<unknown>((node, part) => (node as Record<string, unknown> | undefined)?.[part], en);

jest.mock('next-intl', () => ({
    useTranslations: (ns: string) => Object.assign(
        (key: string, values?: Record<string, unknown>) => mockFormat(mockLookup(`${ns}.${key}`) as string ?? `${ns}.${key}`, 'en', values),
        { has: (key: string) => typeof mockLookup(`${ns}.${key}`) === 'string' },
    ),
    useLocale: () => 'en',
}));
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: { href: string; children?: React.ReactNode }) => createElement('a', { href, ...rest }, children),
    useRouter: () => ({ push: mockPush }),
    usePathname: () => mockPathname,
}));
jest.mock('next/navigation', () => ({
    usePathname: () => '/admin/problems',
    useSearchParams: () => new URLSearchParams(),
    useRouter: () => ({ push: mockPush }),
}));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false, recheck: jest.fn() }) }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn(), delete: jest.fn() } }));

jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('@/contexts/WebSocketContext', () => ({ useEventChannel: jest.fn() }));
jest.mock('@/components/ui/MathRenderer', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/submissions/ResultChart', () => ({ __esModule: true, default: () => null }));

const BASE = '/admin/problems/import-polygon';
const UPLOAD = { upload_id: '0123456789abcdef0123456789abcdef', chunks: 1 };
const get = api.get as jest.Mock;
const post = api.post as jest.Mock;
const texts = en.Admin.polygonImport;

const preview = {
    short_name: 'domino tiling!',
    name: 'Domino tiling',
    time_limit: 1.5,
    memory_limit: 262144,
    tests: 42,
    subtasks: [{ points: 30, tests: 12, needs: [] }, { points: 70, tests: 28, needs: [1] }],
    limits_ok: { time: true, memory: true },
    single_tests: { count: 0, points: 0, each: null },
    choose_scoring: false,
    checker: 'testlib',
    statement: { kind: 'pdf', language: 'english' },
    notes: [{ code: 'zero_points', args: { tests: '1, 2' }, text: 'server text' }],
};
type Answer = () => Promise<unknown>;
let answers: { chunk: Answer; preview: Answer; create: Answer };
const refuse = (status: number, data?: unknown): Answer => () => Promise.reject({ response: { status, data } });
const busy = refuse(503, { error: 'x', code: 'busy', args: {} });
const calls = (path: string) => post.mock.calls.filter(([url]) => url === BASE + path);

const newClient = () => new QueryClient({ defaultOptions: { queries: { retry: false, staleTime: Infinity } } });
const show = (page: React.ReactElement, client = newClient()) => render(
    <QueryClientProvider client={client}>{page}</QueryClientProvider>
);
const fileField = () => screen.getByLabelText(texts.fileLabel);
const choose = (name = 'domino.zip') => fireEvent.change(fileField(), {
    target: { files: [new File(['zip bytes'], name, { type: 'application/zip' })] },
});
const createButton = () => screen.getByRole('button', { name: texts.create });
const codeField = () => screen.getByLabelText(texts.code);
const fill = async () => {
    fireEvent.change(screen.getByLabelText(texts.points), { target: { value: '1.5' } });
    await screen.findByText('Python 3');
    // All are chosen to begin with.
    fireEvent.click(screen.getByRole('button', { name: en.Common.deselectAll }));
    await screen.findByRole('option', { name: 'C++17' });
    fireEvent.change(screen.getByLabelText(texts.languages), { target: { value: '7' } });
};
const openPreview = async (client?: QueryClient) => {
    const view = show(<PolygonImport />, client);
    choose();
    await screen.findByLabelText(texts.code);
    return view;
};

beforeAll(() => {
    // jsdom has no randomUUID.
    Object.defineProperty(globalThis.crypto, 'randomUUID', { configurable: true, value: () => '01234567-89ab-cdef-0123-456789abcdef' });
});

beforeEach(() => {
    jest.clearAllMocks();
    mockUser = { username: 'setter', permissions: ['judge.add_problem', 'judge.edit_own_problem'] };
    answers = {
        chunk: async () => ({ data: { received: 0 } }),
        preview: async () => ({ data: preview }),
        create: async () => ({ data: { success: true, problem: { code: 'domino_tiling_' } } }),
    };
    post.mockImplementation((url: string) =>
        url === `${BASE}/chunk` ? answers.chunk() : url === `${BASE}/preview` ? answers.preview() : answers.create());
    get.mockImplementation(async (url: string) => ({
        data: {
            data: url === '/languages' ? [{ id: 7, name: 'C++17', key: 'CPP17' }, { id: 8, name: 'Python 3', key: 'PY3' }]
                : url === '/problem-groups' ? [{ id: 3, name: 'Graphs' }] : [],
        },
    }));
});

describe('the import page', () => {
    it('uploads the zip and shows what the import would make', async () => {
        await openPreview();
        expect((calls('/chunk')[0][1] as FormData).get('upload_id')).toBe(UPLOAD.upload_id);
        expect(post).toHaveBeenCalledWith(`${BASE}/preview`, UPLOAD);

        expect(screen.getByText('1.5 s')).toBeInTheDocument();
        expect(screen.getByText('256 MB')).toBeInTheDocument();
        expect(screen.getByText('42')).toBeInTheDocument();
        expect(screen.getByText(texts.checkers.testlib)).toBeInTheDocument();
        expect(screen.getByText('PDF, English')).toBeInTheDocument();
        const rows = within(screen.getByRole('table')).getAllByRole('row').map(row => [...row.children].map(cell => cell.textContent));
        expect(rows.slice(1)).toEqual([['1', '30', '12', '-'], ['2', '70', '28', '1']]);
        expect(screen.getByText('Tests worth 0 points, left out: 1, 2.')).toBeInTheDocument();

        expect(codeField()).toHaveValue('domino_tiling_');
        expect(screen.getByLabelText(texts.name)).toHaveValue('Domino tiling');
        expect(screen.getByLabelText(texts.points)).toHaveValue(2);
    });

    it('words a note whose args are null', async () => {
        answers.preview = async () => ({ data: { ...preview, notes: [{ code: 'statement_latex', args: null, text: 'x' }] } });
        await openPreview();
        expect(screen.getByRole('alert')).toHaveTextContent(texts.notes.statement_latex);
    });

    it('sums up the tests outside subtasks, without a table when there are no subtasks', async () => {
        answers.preview = async () => ({ data: { ...preview, subtasks: [], single_tests: { count: 50, points: 100, each: 2 } } });
        await openPreview();
        expect(screen.getByText('50 tests outside subtasks:').closest('p')).toHaveTextContent('2 points each, 100 in all.');
        expect(screen.queryByRole('table')).not.toBeInTheDocument();
        expect(screen.queryByRole('radio')).not.toBeInTheDocument();

        answers.preview = async () => ({ data: { ...preview, single_tests: { count: 1, points: 36.080999999999996, each: null } } });
        choose('other.zip');
        await waitFor(() => expect(screen.getByText('1 test outside subtasks:').closest('p')).toHaveTextContent('36.081 points in all.'));
        expect(screen.getByRole('table')).toBeInTheDocument();
    });

    it('lets the setter choose the scoring of a package without points or groups', async () => {
        answers.preview = async () => ({ data: { ...preview, subtasks: [], single_tests: { count: 2, points: 2, each: 1 }, choose_scoring: true } });
        await openPreview();
        await fill();
        expect(screen.getByLabelText(texts.scoringPartial)).toBeChecked();
        fireEvent.click(screen.getByLabelText(texts.scoringWhole));
        fireEvent.click(createButton());
        await waitFor(() => expect(mockPush).toHaveBeenCalled());
        expect(calls('')[0][1]).toMatchObject({ partial: false });
    });

    it('asks for other limits when the site does not take those of the package', async () => {
        answers.preview = async () => ({ data: { ...preview, time_limit: 90, memory_limit: 512, limits_ok: { time: false, memory: false } } });
        await openPreview();
        await fill();
        expect(screen.getAllByText(texts.limitRefused)).toHaveLength(2);
        const time = screen.getByLabelText(en.Admin.problemForm.timeLimitLabel);
        const memory = screen.getByLabelText(en.Admin.problemForm.memoryLimitLabel);
        expect(time).toHaveAccessibleDescription(en.Admin.problemForm.timeLimitInvalid);
        expect(createButton()).toBeDisabled();
        fireEvent.change(time, { target: { value: '60' } });
        expect(createButton()).toBeDisabled();
        fireEvent.change(memory, { target: { value: '64' } });
        expect(createButton()).toBeEnabled();
        fireEvent.click(createButton());
        await waitFor(() => expect(mockPush).toHaveBeenCalled());
        expect(calls('')[0][1]).toMatchObject({ time_limit: 60, memory_limit: 65536 });
    });

    it('shows progress, takes no other file while it works, and drops the old preview', async () => {
        await openPreview();
        let finish!: (value: unknown) => void;
        answers.preview = () => new Promise(resolve => { finish = resolve; });
        choose('other.zip');
        expect(await screen.findByRole('progressbar')).toHaveAccessibleName();
        await waitFor(() => expect(screen.getByRole('status')).toHaveTextContent(texts.reading));
        expect(screen.getByRole('progressbar')).not.toHaveAttribute('value');
        expect(fileField()).toBeDisabled();
        expect(screen.queryByLabelText(texts.code)).not.toBeInTheDocument();
        await act(async () => finish({ data: { ...preview, name: 'Other' } }));
        expect(await screen.findByLabelText(texts.name)).toHaveValue('Other');
        expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
    });

    it('needs points and a language, sends the chosen values and opens the editor', async () => {
        await openPreview();
        await waitFor(() => expect(createButton()).toBeEnabled());
        fireEvent.click(screen.getByRole('button', { name: en.Common.deselectAll }));
        expect(createButton()).toBeDisabled();
        fireEvent.click(screen.getByRole('button', { name: en.Common.selectAll }));
        await fill();
        expect(createButton()).toBeEnabled();
        fireEvent.change(screen.getByLabelText(texts.points), { target: { value: '0' } });
        expect(createButton()).toBeDisabled();
        fireEvent.change(screen.getByLabelText(texts.points), { target: { value: '1.5' } });
        fireEvent.change(codeField(), { target: { value: 'domino' } });
        fireEvent.change(screen.getByLabelText(texts.group), { target: { value: '3' } });

        let finish!: (value: unknown) => void;
        answers.create = () => new Promise(resolve => { finish = resolve; });
        fireEvent.click(createButton());
        await waitFor(() => expect(createButton()).toBeDisabled());
        expect(fileField()).toBeDisabled();
        expect(calls('')).toEqual([[BASE, {
            ...UPLOAD, code: 'domino', name: 'Domino tiling', points: 1.5, group_id: 3, allowed_lang_ids: [7], time_limit: 1.5,
        }]]);
        await act(async () => finish({ data: { success: true, problem: { code: 'domino' } } }));
        await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/admin/problems/domino/edit'));
    });

    it('shows a refused package in words, beside the file', async () => {
        answers.preview = refuse(400, { error: 'server text', code: 'missing_file', args: { what: 'checker', file: 'files/check.cpp' } });
        show(<PolygonImport />);
        choose();
        expect(await screen.findByRole('alert')).toHaveTextContent(
            'The checker files/check.cpp is not in the package. Download the full package from Polygon, which holds every test file.');
        expect(fileField()).toHaveAccessibleDescription(expect.stringContaining('files/check.cpp'));
        expect(fileField()).toBeEnabled();
        expect(screen.queryByRole('button', { name: en.Admin.common.retry })).not.toBeInTheDocument();
    });

    it('shows the size limit in MB', async () => {
        answers.preview = refuse(400, { error: 'x', code: 'too_big', args: { max: '536870912' } });
        show(<PolygonImport />);
        choose();
        expect(await screen.findByRole('alert')).toHaveTextContent('512 MB');
    });

    it('shows the server text for an unknown code and its own for a server fault', async () => {
        answers.preview = refuse(400, { error: 'something new', code: 'brand_new', args: {} });
        show(<PolygonImport />);
        choose();
        expect(await screen.findByRole('alert')).toHaveTextContent('something new');
        answers.preview = refuse(500, { error: 'raw fault' });
        choose();
        await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent(texts.readFailed));
    });

    it('reads the same upload again when the server was busy', async () => {
        answers.preview = busy;
        show(<PolygonImport />);
        choose();
        expect(await screen.findByRole('alert')).toHaveTextContent(texts.notes.busy);
        answers.preview = async () => ({ data: preview });
        fireEvent.click(screen.getByRole('button', { name: en.Admin.common.retry }));
        expect(await screen.findByLabelText(texts.code)).toHaveValue('domino_tiling_');
        expect(calls('/chunk')).toHaveLength(1);
        expect(calls('/preview').map(([, body]) => body)).toEqual([UPLOAD, UPLOAD]);
    });

    it('offers no second reading when the upload itself failed', async () => {
        answers.chunk = refuse(500, { error: 'disk full' });
        show(<PolygonImport />);
        choose();
        expect(await screen.findByRole('alert')).toHaveTextContent(texts.uploadFailed);
        expect(screen.queryByRole('button', { name: en.Admin.common.retry })).not.toBeInTheDocument();
    });

    it('keeps the preview and the values when the code is taken, and tries again', async () => {
        await openPreview();
        await fill();
        answers.create = refuse(409, { error: 'x', code: 'code_taken', args: {} });
        fireEvent.click(createButton());
        await waitFor(() => expect(codeField()).toHaveAccessibleDescription(expect.stringContaining(texts.notes.code_taken)));
        expect(codeField()).toBeInvalid();
        expect(screen.getByRole('table')).toBeInTheDocument();
        expect(screen.getByLabelText(texts.points)).toHaveValue(1.5);
        expect(mockPush).not.toHaveBeenCalled();

        fireEvent.change(codeField(), { target: { value: 'domino2' } });
        await waitFor(() => expect(codeField()).toBeValid());
        answers.create = async () => ({ data: { success: true, problem: { code: 'domino2' } } });
        fireEvent.click(createButton());
        await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/admin/problems/domino2/edit'));
    });

    it('links a language refusal to the languages', async () => {
        await openPreview();
        await fill();
        answers.create = refuse(400, { error: 'x', code: 'no_language', args: {} });
        fireEvent.click(createButton());
        await waitFor(() => expect(screen.getByLabelText(texts.languages)).toHaveAccessibleDescription(texts.notes.no_language));
    });

    it('takes a busy answer to Create as a refusal', async () => {
        await openPreview();
        await fill();
        answers.create = busy;
        fireEvent.click(createButton());
        expect(await screen.findByText(texts.notes.busy)).toBeInTheDocument();
        expect(screen.queryByText(texts.maybeCreated)).not.toBeInTheDocument();
        expect(screen.getByLabelText(texts.points)).toHaveValue(1.5);
        answers.create = async () => ({ data: { success: true, problem: { code: 'domino_tiling_' } } });
        fireEvent.click(createButton());
        await waitFor(() => expect(mockPush).toHaveBeenCalled());
        expect(calls('/chunk')).toHaveLength(1);
    });

    it.each([
        ['a lost connection', () => Promise.reject(new Error('Network Error'))],
        ['a proxy timeout', refuse(524, '<html>')],
        ['a 503 that is not a refusal', refuse(503, '<html>')],
    ])('says the problem may exist after %s', async (_, answer) => {
        await openPreview();
        await fill();
        answers.create = answer;
        fireEvent.click(createButton());
        const text = await screen.findByText(texts.maybeCreated);
        expect(text.closest('[role="alert"]')).toContainElement(screen.getByRole('link', { name: texts.checkList }));
        expect(createButton()).toBeEnabled();
    });
});

describe('the caches shared with other pages', () => {
    it('opens after the submissions page, and the submissions page after it', async () => {
        const client = newClient();
        const submissions = show(<SubmissionListPage />, client);
        await screen.findByRole('option', { name: /C\+\+17|CPP17/ });
        submissions.unmount();
        const page = await openPreview(client);
        expect(await screen.findByText('Python 3')).toBeInTheDocument();
        page.unmount();
        show(<SubmissionListPage />, client);
        expect(await screen.findByRole('option', { name: /C\+\+17|CPP17/ })).toBeInTheDocument();
    });

    it('refreshes the problem list after a Create that timed out', async () => {
        const client = newClient();
        client.setQueryData(['admin-problems', 1], {});
        await openPreview(client);
        await fill();
        answers.create = refuse(524, '<html>');
        fireEvent.click(createButton());
        await screen.findByText(texts.maybeCreated);
        expect(client.getQueryState(['admin-problems', 1])?.isInvalidated).toBe(true);
    });

    it('refreshes the problem list when the page was left during Create', async () => {
        const client = newClient();
        client.setQueryData(['admin-problems', 1], {});
        const view = await openPreview(client);
        await fill();
        let finish!: (value: unknown) => void;
        answers.create = () => new Promise(resolve => { finish = resolve; });
        fireEvent.click(createButton());
        await waitFor(() => expect(calls('')).toHaveLength(1));
        view.unmount();
        await act(async () => finish({ data: { success: true, problem: { code: 'x' } } }));
        expect(client.getQueryState(['admin-problems', 1])?.isInvalidated).toBe(true);
        expect(mockPush).not.toHaveBeenCalled();
    });
});

describe('the checks before Create', () => {
    it.each(['', 'has space', 'a'.repeat(29), 'đề', 'a/b', 'a.b', 'a-b'])('refuses the code "%s"', async (code) => {
        await openPreview();
        await fill();
        expect(createButton()).toBeEnabled();
        fireEvent.change(codeField(), { target: { value: code } });
        expect(createButton()).toBeDisabled();
        fireEvent.change(codeField(), { target: { value: '1a_B' } });
        expect(createButton()).toBeEnabled();
    });

    it('suggests a code that starts with a letter or digit', async () => {
        answers.preview = async () => ({ data: { ...preview, short_name: '-đồ thị-1' } });
        await openPreview();
        expect(codeField()).toHaveValue('th__1');
    });

    it('says when the languages cannot be loaded, and loads them again', async () => {
        const answer = get.getMockImplementation()!;
        get.mockImplementation((url: string) => url === '/languages' ? Promise.reject(new Error('down')) : answer(url));
        await openPreview();
        expect(await screen.findByText(texts.languagesFailed)).toBeInTheDocument();
        get.mockImplementation(answer);
        fireEvent.click(screen.getByRole('button', { name: en.Common.retry }));
        expect(await screen.findByText('C++17')).toBeInTheDocument();
        expect(screen.queryByText(texts.languagesFailed)).not.toBeInTheDocument();
    });
});

it('still sends a big test data zip in slices', async () => {
    post.mockResolvedValue({ data: {} });
    const form = new FormData();
    form.append('type', 'batch');
    form.append('file', new File([new Uint8Array((4 << 20) + 1)], 'tests.zip'));
    const onProgress = jest.fn();
    await adminProblemDataApi.upload('aplusb', form, onProgress);
    expect(post.mock.calls.map(([url]) => url)).toEqual([
        '/admin/problem/aplusb/data/chunk', '/admin/problem/aplusb/data/chunk', '/admin/problem/aplusb/data',
    ]);
    expect(onProgress.mock.calls).toEqual([[50], [100]]);
    expect(Object.fromEntries(post.mock.calls[2][1])).toEqual({
        type: 'batch', upload_id: UPLOAD.upload_id, chunks: '2', filename: 'tests.zip',
    });
});

describe('every message the API can send', () => {
    // The args as claoj/polygon and polygon_endpoints.go fill them.
    const messages: Record<string, Record<string, string>[]> = {
        bad_package: [{ detail: 'DETAIL' }],
        not_polygon: [{}],
        many_problems: [{ count: '3' }],
        too_big: [{ entries: '20001', max: '20000' }],
        too_big_size: [{ max: '512' }],
        missing_file: [{ what: 'checker', file: 'FILE' }, { what: 'interactor', file: 'FILE' }],
        interactor_not_cpp: [{ file: 'FILE' }],
        checker_by_hand: [{ file: 'FILE' }],
        checker_not_run: [{ file: 'FILE' }],
        missing_header: [{ program: 'files/check.cpp', file: 'FILE' }],
        header_maybe_missing: [{ program: 'files/check.cpp', file: 'FILE' }],
        bad_io_name: [{ file: 'FILE' }],
        io_with_interactor: [{}],
        testsets_unnamed: [{ names: 'pretests, main' }],
        points_shared: [{ points: '33' }],
        split_group: [{ group: 'G1' }],
        checker_points: [{}],
        statement_latex: [{}],
        statement_none: [{}],
        pictures_left_out: [{ files: 'a.eps, b.png' }],
        extra_testset: [{ name: 'pretests' }],
        compiled_with: [{ file: 'FILE' }],
        zero_points: [{ tests: '1, 2' }],
        empty_group: [{ group: 'G1' }],
        no_policy: [{ group: 'G1' }],
        solution_left_out: [{ why: 'none', type: '' }, { why: 'language', type: 'csharp.mono' }, { why: 'source', type: 'cpp.g++17' }],
        points_differ: [{ group: 'G1', points: '30', tests: '28.5', used: 'group' }, { group: 'G1', points: '30', tests: '28.5', used: 'tests' }],
        needs_left_out: [{ group: 'G1', needs: 'G2' }],
        needs_full: [{ tests: '4, 5' }],
        groups_without_points: [{}],
        each_test_without_points: [{ group: 'G1', points: '30' }],
        unknown_policy: [{ group: 'G1', policy: 'POLICY' }],
        unknown_group: [{ group: 'G1', needs: 'G2' }],
        circular: [{ groups: 'G1, G2' }],
        busy: [{}],
        upload_missing: [{}],
        code_taken: [{}],
        files_exist: [{}],
        bad_code: [{}],
        no_language: [{}],
        bad_limits: [{}],
        bad_options: [{}],
    };
    // These args are keys to translate, not text to show.
    const keys = new Set(['what', 'used', 'why', 'type']);

    it.each([['en', en], ['vi', vi]] as const)('is worded in %s', (locale, catalog) => {
        const notes = catalog.Admin.polygonImport.notes as Record<string, string>;
        expect(Object.keys(notes).sort()).toEqual(Object.keys(messages).sort());
        for (const [code, variants] of Object.entries(messages)) {
            const worded = variants.map(args => mockFormat(notes[code], locale, args));
            variants.forEach((args, i) => {
                for (const [arg, value] of Object.entries(args)) if (!keys.has(arg)) expect(worded[i]).toContain(value);
            });
            expect(new Set(worded).size).toBe(variants.length);
        }
    });
});

describe('who reaches the import', () => {
    it.each([
        [['judge.add_problem', 'judge.edit_own_problem'], true],
        [['judge.add_problem', 'judge.edit_all_problem'], true],
        [['judge.add_problem'], false],
        [['judge.edit_own_problem'], false],
    ])('with %j creating offers it: %s', async (permissions, shown) => {
        mockUser = { username: 'setter', permissions, profile: { id: 1 } };
        show(<CreateProblemPage />);
        const link = screen.queryByRole('link', { name: new RegExp(en.Admin.problemSteps.start.polygon) });
        if (shown) expect(link).toHaveAttribute('href', '/admin/problems/create?start=polygon');
        else expect(link).not.toBeInTheDocument();
        await act(async () => {});
    });

    it('keeps a suggester out and lets a setter in', async () => {
        mockUser = { username: 'suggester', permissions: ['judge.suggest_new_problem'] };
        const { unmount } = show(<AdminShell><p>import page</p></AdminShell>);
        await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/'));
        expect(screen.queryByText('import page')).not.toBeInTheDocument();
        unmount();

        mockUser = { username: 'setter', permissions: ['judge.add_problem'] };
        show(<AdminShell><p>import page</p></AdminShell>);
        expect(screen.getByText('import page')).toBeInTheDocument();
    });
});
