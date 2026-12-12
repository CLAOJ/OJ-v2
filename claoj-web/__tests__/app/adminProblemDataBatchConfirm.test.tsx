import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import ProblemDataPage from '@/app/[locale]/admin/problems/[code]/data/page';
import { adminProblemDataApi, adminProblemApi } from '@/lib/adminApi';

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
jest.mock('next/navigation', () => ({ useParams: () => ({ code: 'aplusb' }), useRouter: () => ({ push: jest.fn() }) }));
jest.mock('@/lib/adminApi', () => ({
    adminProblemDataApi: {
        detail: jest.fn(),
        getTestCaseContent: jest.fn(),
        updateTestCase: jest.fn(),
        upload: jest.fn(),
    },
    adminProblemApi: { detail: jest.fn() },
}));
jest.mock('@/components/admin/problem-data', () => ({ FilesTab: () => null, ConfigTab: () => null, PdfTab: () => null }));
jest.mock('@/components/admin/CloneProblemModal', () => ({ CloneProblemButton: () => null }));
jest.mock('sonner', () => ({
    toast: { success: jest.fn(), error: jest.fn(), loading: jest.fn(), dismiss: jest.fn() },
}));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const api = adminProblemDataApi as jest.Mocked<typeof adminProblemDataApi>;

const testCases = [
    { id: 5, order: 1, input_file: '1.in', output_file: '1.out', type: 'C' },
    { id: 6, order: 2, input_file: '2.in', output_file: '2.out', type: 'C' },
];

function renderPage() {
    api.detail.mockResolvedValue({ data: { test_cases: testCases } } as any);
    (adminProblemApi.detail as jest.Mock).mockResolvedValue({ data: { code: 'aplusb', name: 'A+B' } });
    api.upload.mockResolvedValue({ data: { success: true } } as any);
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}><ProblemDataPage /></QueryClientProvider>);
}

// jsdom keeps `value` empty once `files` is faked, so a setter records the reset.
function fileInput() {
    const input = document.getElementById('batch-upload') as HTMLInputElement;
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