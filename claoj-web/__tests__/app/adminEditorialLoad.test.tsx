import { createElement } from 'react';
import { render, screen, fireEvent, waitFor, act, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import EditorialPage from '@/app/[locale]/admin/problems/[code]/editorial/page';
import api from '@/lib/api';
import { adminSolutionApi } from '@/lib/adminApi';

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
            const s = get(full(key)) ?? key;
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        t.has = (key: string) => get(full(key)) !== undefined;
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('next/navigation', () => ({
    useParams: () => ({ code: 'abc' }),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('next/link', () => ({
    __esModule: true,
    default: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children),
}));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn(async () => true) }));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/common/MarkdownEditor', () => ({
    MarkdownEditor: ({ value, onChange }: any) => createElement('textarea', {
        'data-testid': 'editorial-content',
        value,
        onChange: (e: any) => onChange(e.target.value),
    }),
}));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn() },
}));
jest.mock('@/lib/adminApi', () => ({
    adminSolutionApi: {
        forProblem: jest.fn(),
        detail: jest.fn(),
        create: jest.fn(),
        update: jest.fn(),
        delete: jest.fn(),
    },
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const apiGet = api.get as jest.Mock;
const solutionApi = adminSolutionApi as jest.Mocked<typeof adminSolutionApi>;

const problem = { id: 1, code: 'abc', name: 'Abc Problem' };
const solution = {
    id: 3,
    problem_id: 1,
    content: 'The solution',
    summary: 'Short',
    is_public: true,
    is_official: false,
    publish_on: '2026-01-01T10:00:00Z',
    valid_until: null,
    language: 'en',
};

function renderPage() {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    const utils = render(
        <QueryClientProvider client={qc}>
            <EditorialPage />
        </QueryClientProvider>,
    );
    return { qc, ...utils };
}

beforeEach(() => {
    jest.clearAllMocks();
    apiGet.mockResolvedValue({ data: problem });
    solutionApi.forProblem.mockResolvedValue({ data: { data: [{ id: solution.id }], total: 1 } } as any);
    solutionApi.detail.mockResolvedValue({ data: solution } as any);
    solutionApi.update.mockResolvedValue({ data: { success: true } } as any);
});

describe('editorial editor read failures', () => {
    it('shows an error with Retry instead of a blank create form when the lookup fails', async () => {
        solutionApi.forProblem.mockRejectedValueOnce(new Error('boom'));
        renderPage();

        expect(await screen.findByText('Editorial unavailable')).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Retry' })).toBeInTheDocument();
        // The blank create form must not be offered over an unknown editorial.
        expect(screen.queryByText('Create Solution')).not.toBeInTheDocument();
        expect(document.getElementById('editorial-summary')).toBeNull();
    });

    it('shows an error instead of a blank edit form when the detail fails', async () => {
        solutionApi.detail.mockRejectedValueOnce(new Error('boom'));
        renderPage();

        expect(await screen.findByText('Editorial unavailable')).toBeInTheDocument();
        expect(screen.queryByText('Edit Solution')).not.toBeInTheDocument();
        expect(document.getElementById('editorial-summary')).toBeNull();
    });

    it('retries the failed reads and then shows the form', async () => {
        solutionApi.forProblem.mockRejectedValueOnce(new Error('boom'));
        renderPage();

        fireEvent.click(await screen.findByRole('button', { name: 'Retry' }));

        expect(await screen.findByText('Edit Solution')).toBeInTheDocument();
        expect(document.getElementById('editorial-summary')).not.toBeNull();
    });
});

describe('editorial language field', () => {
    it('labels the language options from the catalog instead of hardcoding them', async () => {
        renderPage();

        const select = await screen.findByLabelText('Language');
        expect(within(select).getAllByRole('option').map(o => o.textContent)).toEqual(['English', 'Vietnamese']);
    });
});

describe('editorial form draft', () => {
    it('keeps what the admin typed when the editorial is refetched', async () => {
        const { qc } = renderPage();

        const summary = await screen.findByLabelText('Summary');
        await waitFor(() => expect(summary).toHaveValue('Short'));
        fireEvent.change(summary, { target: { value: 'my own summary' } });
        fireEvent.change(screen.getByTestId('editorial-content'), { target: { value: 'my own content' } });

        // A background refetch hands back a fresh object with other values.
        solutionApi.detail.mockResolvedValue({
            data: { ...solution, summary: 'changed elsewhere', content: 'changed elsewhere' },
        } as any);
        await act(async () => {
            await qc.refetchQueries({ queryKey: ['admin-solution', 3] });
        });

        expect(screen.getByLabelText('Summary')).toHaveValue('my own summary');
        expect(screen.getByTestId('editorial-content')).toHaveValue('my own content');
    });
});

describe('editorial date fields', () => {
    it('clears the publication date with an explicit null', async () => {
        renderPage();

        const publishOn = await screen.findByLabelText('Publish On');
        // Seeded from the fetched editorial (in the browser's time zone).
        await waitFor(() => expect(publishOn).not.toHaveValue(''));
        fireEvent.change(publishOn, { target: { value: '' } });

        fireEvent.click(screen.getByRole('button', { name: 'Save Changes' }));

        await waitFor(() => expect(solutionApi.update).toHaveBeenCalledWith(3, expect.objectContaining({
            publish_on: null,
            valid_until: null,
        })));
    });
});
