import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import AdminSubmissionPage from '@/app/[locale]/admin/submissions/page';
import { adminSubmissionApi } from '@/lib/adminApi';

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
        // PaginationBar renders its range summary with t.rich; drop the tags.
        t.rich = (key: string, values?: Record<string, unknown>) => {
            const s = (get(full(key)) ?? full(key)).replace(/<\w+>(.*?)<\/\w+>/g, '$1');
            return values ? s.replace(/\{(\w+)\}/g, (_, k) => String(values[k] ?? `{${k}}`)) : s;
        };
        return t;
    };
    return { useTranslations, useLocale: () => 'en', NextIntlClientProvider: ({ children }: any) => children };
});
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
jest.mock('next/navigation', () => ({
    useParams: () => ({}),
    usePathname: () => '/admin/submissions',
    useSearchParams: () => new URLSearchParams(''),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
// jsdom never finishes the exit animation, so the dialog would stay in the tree.
jest.mock('framer-motion', () => {
    const ANIMATION_PROPS = new Set(['initial', 'animate', 'exit', 'transition', 'variants', 'whileHover', 'whileTap']);
    const htmlProps = (props: Record<string, unknown>) =>
        Object.fromEntries(Object.entries(props).filter(([key]) => !ANIMATION_PROPS.has(key)));
    return {
        motion: {
            div: ({ children, ...props }: any) => createElement('div', htmlProps(props), children),
        },
        AnimatePresence: ({ children }: any) => children,
        useReducedMotion: () => false,
    };
});
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), post: jest.fn() },
    apiErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/adminApi', () => ({
    adminSubmissionApi: {
        list: jest.fn(),
        rejudge: jest.fn(),
        rescore: jest.fn(),
        abort: jest.fn(),
        delete: jest.fn(),
        batchRejudge: jest.fn(),
        rescoreAll: jest.fn(),
        bulkDelete: jest.fn(),
    },
    adminErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const subApi = adminSubmissionApi as jest.Mocked<typeof adminSubmissionApi>;

const submission = {
    id: 42,
    user: 'bob',
    problem: 'aplusb',
    problem_name: 'A+B',
    language: 'PY3',
    status: 'D',
    result: 'AC',
    score: 100,
    time: 0.123,
    memory: 1024,
    date: '2026-01-01T00:00:00Z',
    is_pretested: false,
};

function renderPage() {
    subApi.list.mockResolvedValue({ data: { data: [submission], total: 1, page: 1, page_size: 50 } } as any);
    subApi.batchRejudge.mockResolvedValue({ data: { count: 7, message: 'ok' } } as any);
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}><AdminSubmissionPage /></QueryClientProvider>);
}

async function openBatchDialog() {
    fireEvent.click(await screen.findByRole('button', { name: /Batch Rejudge/ }));
    return screen.findByRole('dialog', { name: 'Batch Rejudge' });
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
    window.alert = jest.fn();
});

describe('batch rejudge modal is a real dialog', () => {
    it('is named by its heading and closes on Escape without rejudging', async () => {
        renderPage();
        await openBatchDialog();
        expect(screen.getByText('Rejudge all submissions matching current filters')).toBeInTheDocument();

        fireEvent.keyDown(document, { key: 'Escape' });

        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(subApi.batchRejudge).not.toHaveBeenCalled();
    });

    it('still previews and then executes the batch from inside the dialog', async () => {
        renderPage();
        await openBatchDialog();

        fireEvent.click(screen.getByRole('button', { name: 'Preview' }));
        await waitFor(() => expect(subApi.batchRejudge).toHaveBeenCalledWith({ filters: {}, dry_run: true }));
        expect(await screen.findByText('7 submissions')).toBeInTheDocument();

        mockConfirm.mockResolvedValue(true);
        fireEvent.click(screen.getByRole('button', { name: 'Execute' }));
        await waitFor(() => expect(subApi.batchRejudge).toHaveBeenCalledWith({ filters: {}, dry_run: false }));
        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    });

    it('reopens with an empty preview after being dismissed', async () => {
        renderPage();
        await openBatchDialog();
        fireEvent.click(screen.getByRole('button', { name: 'Preview' }));
        await screen.findByText('7 submissions');

        fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());

        await openBatchDialog();
        expect(screen.getByRole('button', { name: 'Preview' })).toBeInTheDocument();
        expect(screen.queryByText('7 submissions')).not.toBeInTheDocument();
    });
});