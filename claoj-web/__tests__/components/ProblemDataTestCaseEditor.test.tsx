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
    adminProblemDataApi: { detail: jest.fn(), getTestCaseContent: jest.fn(), updateTestCase: jest.fn() },
    adminProblemApi: { detail: jest.fn() },
}));
jest.mock('@/components/admin/problem-data', () => ({ FilesTab: () => null, ConfigTab: () => null, PdfTab: () => null }));
jest.mock('@/components/admin/CloneProblemModal', () => ({ CloneProblemButton: () => null }));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const api = adminProblemDataApi as jest.Mocked<typeof adminProblemDataApi>;

function renderPage(content: Record<string, unknown>) {
    api.detail.mockResolvedValue({ data: { test_cases: [{ id: 5, order: 1, input_file: '1.in', output_file: '1.out', type: 'C' }] } } as any);
    (adminProblemApi.detail as jest.Mock).mockResolvedValue({ data: { code: 'aplusb', name: 'A+B' } });
    api.getTestCaseContent.mockResolvedValue({ data: { id: 5, order: 1, input_data: '1 2', output_data: '3', encoding: 'utf-8', ...content } } as any);
    api.updateTestCase.mockResolvedValue({ data: { success: true } } as any);
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(<QueryClientProvider client={qc}><ProblemDataPage /></QueryClientProvider>);
}

async function openInput() {
    fireEvent.click(await screen.findByRole('button', { name: /View\/Edit Input.* 1$/i }));
    return (await screen.findByRole('textbox', { name: /Test Case #1/ })) as HTMLTextAreaElement;
}

describe('admin test-case content editor', () => {
    beforeEach(() => jest.clearAllMocks());

    it('shows typed text and saves exactly that', async () => {
        renderPage({});
        const box = await openInput();
        expect(box.value).toBe('1 2');
        const save = screen.getByRole('button', { name: /Save/ });
        expect(save).toBeDisabled(); // nothing to save before an edit
        fireEvent.change(box, { target: { value: '1 2\n' } });
        expect(box.value).toBe('1 2\n');
        fireEvent.change(box, { target: { value: '4 5' } });
        expect(box.value).toBe('4 5');
        fireEvent.click(save);
        await waitFor(() => expect(api.updateTestCase).toHaveBeenCalledWith('aplusb', 5, { input_data: '4 5' }));
    });

    it('keeps a truncated preview read-only so it cannot overwrite the file', async () => {
        renderPage({ truncated: true });
        const box = await openInput();
        expect(box).toHaveAttribute('readonly');
        expect(screen.getByText(/longer than the preview/)).toBeInTheDocument();
        expect(screen.getByRole('button', { name: /Save/ })).toBeDisabled();
    });
});
