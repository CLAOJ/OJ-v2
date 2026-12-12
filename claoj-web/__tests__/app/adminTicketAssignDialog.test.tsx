import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import TicketDetailPage from '@/app/[locale]/admin/tickets/[id]/page';
import { adminTicketApi } from '@/lib/adminApi';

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
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('next/navigation', () => ({ useParams: () => ({ id: '1' }), useRouter: () => ({ push: jest.fn() }) }));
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
    adminTicketApi: {
        detail: jest.fn(),
        assign: jest.fn(),
        toggleOpen: jest.fn(),
        setContributive: jest.fn(),
        updateNotes: jest.fn(),
        update: jest.fn(),
        updateMessage: jest.fn(),
        deleteMessage: jest.fn(),
        delete: jest.fn(),
    },
    adminUserApi: { list: jest.fn() },
    adminErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/adminSearch', () => ({
    searchUsers: jest.fn(async () => []),
    searchProblems: jest.fn(async () => []),
    searchContests: jest.fn(async () => []),
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
// The page guards the assign dialog with useConfirm, which the app provides in
// the locale layout; the closes here are all clean or post-save.
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const ticketApi = adminTicketApi as jest.Mocked<typeof adminTicketApi>;

const ticketDetail = {
    id: 1,
    title: 'Broken sample',
    creator: 'carol',
    creator_id: 5,
    is_open: true,
    is_contributive: false,
    notes: '',
    created: '2026-01-01T00:00:00Z',
    assignees: ['carol', 'dave'],
    assignee_ids: [7, 8],
    messages: [],
    linked_type: '' as const,
    linked_id: 0,
    linked_label: '',
    linked_path: '',
};

function renderPage() {
    ticketApi.detail.mockResolvedValue({ data: ticketDetail } as any);
    ticketApi.assign.mockResolvedValue({ data: { success: true } } as any);
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}><TicketDetailPage /></QueryClientProvider>);
}

async function openAssignDialog() {
    fireEvent.click(await screen.findByRole('button', { name: /Manage Assignees/ }));
    return screen.findByRole('dialog', { name: 'Assign Ticket' });
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
});

describe('ticket assign modal is a real dialog', () => {
    it('is named by its heading, keeps the seeded assignees, and closes on Escape', async () => {
        renderPage();
        await openAssignDialog();

        expect(screen.getByRole('button', { name: 'Remove carol' })).toHaveClass('max-sm:min-h-10', 'max-sm:min-w-10');
        // The search box is the first thing to type in, so it takes the focus.
        expect(screen.getByPlaceholderText('Search users...')).toHaveAttribute('data-dialog-initial-focus');

        fireEvent.keyDown(document, { key: 'Escape' });

        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(ticketApi.assign).not.toHaveBeenCalled();
    });

    it('assigns from inside the dialog', async () => {
        renderPage();
        await openAssignDialog();

        fireEvent.click(screen.getByRole('button', { name: 'Remove dave' }));
        fireEvent.click(screen.getByRole('button', { name: 'Assign' }));

        await waitFor(() => expect(ticketApi.assign).toHaveBeenCalledWith(1, [7]));
        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
    });

    it('asks before discarding a changed assignee list', async () => {
        mockConfirm.mockResolvedValue(false);
        renderPage();
        await openAssignDialog();

        fireEvent.click(screen.getByRole('button', { name: 'Remove dave' }));
        fireEvent.keyDown(document, { key: 'Escape' });

        await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
        expect(screen.getByRole('dialog', { name: 'Assign Ticket' })).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Remove carol' })).toBeInTheDocument();
        expect(ticketApi.assign).not.toHaveBeenCalled();
    });
});