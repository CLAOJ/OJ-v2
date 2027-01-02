import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { TestsPart } from '@/components/admin/problem-steps/TestsPart';
import type { AdminProblemDetail } from '@/types';
import { adminProblemApi, adminProblemDataApi } from '@/lib/adminApi';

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
            const s = get(full(key)) ?? full(key);
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
jest.mock('@/lib/adminApi', () => ({
    adminProblemDataApi: {
        detail: jest.fn(),
        getTestCaseContent: jest.fn(),
        updateTestCase: jest.fn(),
        upload: jest.fn(),
        deleteTestCase: jest.fn(),
        sync: jest.fn(),
        reorder: jest.fn(),
    },
    adminProblemApi: { detail: jest.fn(), update: jest.fn() },
}));
jest.mock('@/components/admin/problem-data', () => ({
    ...jest.requireActual('@/components/admin/problem-data/DropZone'),
    ...jest.requireActual('@/components/admin/problem-data/ReorderTests'),
    FilesTab: () => null, ConfigTab: () => null, PdfTab: () => null,
}));
jest.mock('sonner', () => ({
    toast: { success: jest.fn(), error: jest.fn(), loading: jest.fn(), dismiss: jest.fn() },
}));

const mockConfirm = jest.fn();
const problem = { code: 'aplusb', is_public: false, is_manually_managed: false } as AdminProblemDetail;
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const api = adminProblemDataApi as jest.Mocked<typeof adminProblemDataApi>;

const testCases = [
    { id: 5, order: 1, input_file: '1.in', output_file: '1.out', type: 'C' },
    { id: 6, order: 2, input_file: '2.in', output_file: '2.out', type: 'C' },
];

function renderPage(data: object = { test_cases: testCases }, shown = problem) {
    api.detail.mockResolvedValue({ data } as any);
    api.upload.mockResolvedValue({ data: { success: true } } as any);
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}><TestsPart problem={shown} canManageByHand /></QueryClientProvider>);
}

// jsdom keeps `value` empty once `files` is faked, so a setter records the reset.
function fileInput() {
    const input = document.querySelector('input[type=file]') as HTMLInputElement;
    const file = new File(['1 2'], 'test.zip', { type: 'application/zip' });
    Object.defineProperty(input, 'files', { value: [file], configurable: true });
    const resetValue = jest.fn();
    Object.defineProperty(input, 'value', {
        configurable: true,
        get: () => 'test.zip',
        set: resetValue,
    });
    return { input, resetValue };
}

async function pickBatchFiles() {
    fireEvent.click(await screen.findByRole('button', { name: /Batch Upload/ }));
    return fileInput();
}

describe('admin problem-data batch upload', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockConfirm.mockResolvedValue(false);
    });

    it('asks before replacing every test case, and sends nothing when cancelled', async () => {
        renderPage();
        const { input, resetValue } = await pickBatchFiles();

        fireEvent.change(input);
        await waitFor(() => expect(mockConfirm).toHaveBeenCalled());
        expect(mockConfirm).toHaveBeenCalledWith(
            expect.stringContaining('Replace all 2 test cases of problem aplusb'),
            { variant: 'danger' },
        );
        expect(api.upload).not.toHaveBeenCalled();
        expect(resetValue).toHaveBeenCalledWith('');
    });

    it('uploads exactly once when the confirm is accepted', async () => {
        mockConfirm.mockResolvedValue(true);
        renderPage();
        const { input } = await pickBatchFiles();

        fireEvent.change(input);
        await waitFor(() => expect(api.upload).toHaveBeenCalledTimes(1));
        expect(api.upload.mock.calls[0][0]).toBe('aplusb');
        const formData = api.upload.mock.calls[0][1] as FormData;
        expect(formData.get('type')).toBe('batch');
        expect(formData.get('subtask_points')).toBeNull();
    });

    it.each([
        ['does not ask when the problem has no tests', [], ['tests'], 0],
        ['asks when somebody else added tests meanwhile', testCases, ['tests'], 1],
        ['asks when judges have tests that the list does not show', [], [], 1],
    ])('%s', async (_, now, missing, asked) => {
        renderPage({ test_cases: [] }, { ...problem, missing } as AdminProblemDetail);
        const { input } = await pickBatchFiles();
        api.detail.mockResolvedValue({ data: { test_cases: now } } as any);
        fireEvent.change(input);
        await waitFor(() => expect(asked ? mockConfirm : api.upload).toHaveBeenCalledTimes(1));
        expect(asked ? api.upload : mockConfirm).not.toHaveBeenCalled();
    });

    it('does not ask for a subtask upload (points set), which only appends', async () => {
        renderPage();
        fireEvent.click(await screen.findByRole('button', { name: /Batch Upload/ }));
        fireEvent.change(document.getElementById('subtask-points') as HTMLInputElement, { target: { value: '3' } });

        const { input } = fileInput();
        fireEvent.change(input);

        await waitFor(() => expect(api.upload).toHaveBeenCalledTimes(1));
        expect(mockConfirm).not.toHaveBeenCalled();
        expect((api.upload.mock.calls[0][1] as FormData).get('subtask_points')).toBe('3');
    });
});

describe('tests the judges did not get', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        mockConfirm.mockResolvedValue(true);
    });

    it('stays on the page until a sync works', async () => {
        renderPage();
        api.deleteTestCase.mockResolvedValue({ data: { judge_synced: false, judge_sync_error: 'disk full' } } as any);
        api.sync.mockResolvedValue({ data: { judge_synced: true } } as any);
        fireEvent.click(await screen.findByRole('button', { name: 'Delete 1' }));
        expect(await screen.findByRole('alert')).toHaveTextContent('disk full');

        fireEvent.click(screen.getByRole('button', { name: 'Sync again' }));
        await waitFor(() => expect(screen.queryByRole('alert')).not.toBeInTheDocument());
        expect(api.sync).toHaveBeenCalledWith('aplusb');
    });

    it('deletes a subtask as one, and says so', async () => {
        renderPage({ judge_error: '', test_cases: [
            { id: 1, order: 1, type: 'S', points: 5 }, { id: 2, order: 2, type: 'C' }, { id: 3, order: 3, type: 'C' }, { id: 4, order: 4, type: 'E' },
        ] });
        api.deleteTestCase.mockResolvedValue({ data: { judge_synced: true } } as any);
        fireEvent.click(await screen.findByRole('button', { name: 'Delete subtask 1' }));
        await waitFor(() => expect(api.deleteTestCase).toHaveBeenCalledWith('aplusb', 1));
        expect(mockConfirm).toHaveBeenCalledWith(expect.stringContaining('2 test(s)'), { variant: 'danger' });
        expect(screen.queryByRole('button', { name: 'Delete 4' })).not.toBeInTheDocument();
    });

    it('shows a broken list that was there on opening', async () => {
        renderPage({ judge_error: 'batch 1 is empty', test_cases: testCases });
        expect(await screen.findByRole('alert')).toHaveTextContent('batch 1 is empty');
    });
});

it('counts and numbers tests only, with the points of a single one', async () => {
    renderPage({ test_cases: [
        { id: 1, order: 1, type: 'S', points: 2.5, input_file: '', output_file: '' },
        { id: 2, order: 2, type: 'C', points: null, input_file: 'a.in', output_file: 'a.out' },
        { id: 3, order: 3, type: 'E', input_file: '', output_file: '' },
        { id: 4, order: 4, type: 'C', points: 33.333333, input_file: 'b.in', output_file: 'b.out' },
    ] });
    expect(await screen.findByText('Tests (2)')).toBeInTheDocument();
    expect(screen.getByText(/Subtask 1 .*2\.5 /)).toBeInTheDocument();
    expect(screen.getByText(/^33\.333 /)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Delete 2' })).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Delete 4' })).not.toBeInTheDocument();
});

describe('the order of tests', () => {
    beforeEach(() => jest.clearAllMocks());
    const reverse = async () => {
        renderPage();
        fireEvent.click(await screen.findByRole('button', { name: 'Reorder' }));
        fireEvent.click(screen.getByRole('button', { name: /^Move 1\.in .* down$/ }));
        fireEvent.click(screen.getByRole('button', { name: 'Save order' }));
        await waitFor(() => expect(api.reorder).toHaveBeenCalledWith('aplusb', { test_cases: [{ id: 6, order: 1 }, { id: 5, order: 2 }] }));
    };

    it('is saved as a whole, then the list shows again', async () => {
        api.reorder.mockResolvedValue({ data: { judge_synced: true } } as any);
        await reverse();
        expect(await screen.findByRole('button', { name: 'Reorder' })).toBeInTheDocument();
    });

    it('stays on the page with the reason when it is refused', async () => {
        api.reorder.mockRejectedValue({ response: { data: { code: 'dependency_order', error: 'x' } } });
        await reverse();
        expect(await screen.findByRole('alert')).toHaveTextContent('Move it down');
        expect(screen.getByRole('button', { name: 'Save order' })).toBeEnabled();
        fireEvent.click(screen.getByRole('button', { name: 'Discard' }));
        expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    });

    it('is not offered for a single test', async () => {
        renderPage({ test_cases: testCases.slice(0, 1) });
        await screen.findByRole('button', { name: 'Delete 1' });
        expect(screen.queryByRole('button', { name: 'Reorder' })).not.toBeInTheDocument();
    });
});

describe('the last test', () => {
    const one = { test_cases: [{ id: 5, order: 1, input_file: '1.in', output_file: '1.out', type: 'C' }] };
    it.each([
        ['of a public problem', { is_public: true }, one, 'nobody can submit'],
        ['of a hidden problem', {}, one, 'Delete this test'],
        ['but one of a public problem', { is_public: true }, { test_cases: testCases }, 'Delete this test'],
    ])('%s is asked about in its own words', async (_, more, data, words) => {
        jest.clearAllMocks();
        mockConfirm.mockResolvedValue(false);
        renderPage(data, { ...problem, ...more });
        fireEvent.click(await screen.findByRole('button', { name: 'Delete 1' }));
        await waitFor(() => expect(mockConfirm).toHaveBeenCalledWith(expect.stringContaining(words), { variant: 'danger' }));
        expect(api.deleteTestCase).not.toHaveBeenCalled();
    });
});

it('takes a test with an empty input, but not one without both', async () => {
    jest.clearAllMocks();
    renderPage();
    fireEvent.click(await screen.findByRole('button', { name: /Single/ }));
    const boxes = await screen.findAllByRole('textbox');
    const add = screen.getAllByRole('button', { name: /Upload Test Case/ }).pop()!;
    fireEvent.click(add);
    expect(api.upload).not.toHaveBeenCalled();
    fireEvent.change(boxes[1], { target: { value: '0' } });
    fireEvent.click(add);
    await waitFor(() => expect(api.upload).toHaveBeenCalledTimes(1));
});

it('asks before the end of hand judging locks a public problem', async () => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
    renderPage({ test_cases: [] }, { ...problem, is_public: true, is_manually_managed: true });
    fireEvent.click(await screen.findByText('Manually managed'));
    fireEvent.click(screen.getByRole('checkbox'));
    await waitFor(() => expect(mockConfirm).toHaveBeenCalledWith(expect.stringContaining('nobody can submit'), { variant: 'danger' }));
    expect(adminProblemApi.update).not.toHaveBeenCalled();
});
