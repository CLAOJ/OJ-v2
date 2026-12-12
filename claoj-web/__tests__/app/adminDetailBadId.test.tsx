/**
 * Detail pages reachable with a non-numeric route id (`/admin/judges/abc`)
 * must show the "not found" view instead of asking the API for a 400 and
 * offering a Retry that can never succeed.
 */
import { createElement } from 'react';
import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import JudgeDetailPage from '@/app/[locale]/admin/judges/[id]/page';
import TicketDetailPage from '@/app/[locale]/admin/tickets/[id]/page';
import { adminJudgeApi, adminTicketApi } from '@/lib/adminApi';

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
    useRouter: () => ({ push: jest.fn(), replace: jest.fn(), back: jest.fn() }),
}));
jest.mock('next/navigation', () => ({
    useParams: () => ({ id: 'abc' }),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn(), back: jest.fn() }),
}));
// jsdom never finishes the exit animation, so a dialog would stay in the tree.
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
    adminJudgeApi: {
        detail: jest.fn(),
        block: jest.fn(),
        unblock: jest.fn(),
        enable: jest.fn(),
        disable: jest.fn(),
        update: jest.fn(),
    },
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
// Both pages reach useConfirm: the judge page through useConfirm directly, the
// ticket page through useGuardedClose, which the locale layout normally provides.
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const judgeApi = adminJudgeApi as jest.Mocked<typeof adminJudgeApi>;
const ticketApi = adminTicketApi as jest.Mocked<typeof adminTicketApi>;

function renderPage(element: React.ReactElement) {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}>{element}</QueryClientProvider>);
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
});

describe('admin detail pages with a non-numeric id', () => {
    it('judge page: shows not found for a non-numeric id and never calls the API', () => {
        renderPage(<JudgeDetailPage />);

        expect(screen.getByText('Judge not found')).toBeInTheDocument();
        expect(judgeApi.detail).not.toHaveBeenCalled();
    });

    it('ticket page: shows not found for a non-numeric id and never calls the API', () => {
        renderPage(<TicketDetailPage />);

        expect(screen.getByText('Ticket Not Found')).toBeInTheDocument();
        expect(ticketApi.detail).not.toHaveBeenCalled();
    });
});