import { createElement } from 'react';
import { render, screen, fireEvent, act, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import LanguagesPage from '@/app/[locale]/admin/languages/page';
import LicensesPage from '@/app/[locale]/admin/licenses/page';
import NavigationBarsPage from '@/app/[locale]/admin/navigation-bars/page';
import TicketsPage from '@/app/[locale]/admin/tickets/page';
import TicketDetailPage from '@/app/[locale]/admin/tickets/[id]/page';
import api from '@/lib/api';
import {
    adminLanguageApi,
    adminLicenseApi,
    adminNavigationBarApi,
    adminTicketApi,
    adminUserApi,
} from '@/lib/adminApi';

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
jest.mock('next/navigation', () => ({
    useParams: () => ({ id: '1' }),
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }),
}));
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({ user: { is_superuser: true, is_staff: true, permissions: [] } }),
}));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), post: jest.fn(), patch: jest.fn(), delete: jest.fn() },
    apiErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/adminApi', () => ({
    adminLanguageApi: { list: jest.fn(), detail: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn() },
    adminLicenseApi: { list: jest.fn(), detail: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn() },
    adminNavigationBarApi: { list: jest.fn(), detail: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn() },
    adminTicketApi: {
        list: jest.fn(),
        detail: jest.fn(),
        assign: jest.fn(),
        toggleOpen: jest.fn(),
        setContributive: jest.fn(),
        setStatus: jest.fn(),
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
    searchLanguages: jest.fn(async () => []),
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));
// The ticket detail page guards its assign dialog with useConfirm, which the app
// supplies from the locale layout.
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn(async () => false) }));

const languageApi = adminLanguageApi as jest.Mocked<typeof adminLanguageApi>;
const licenseApi = adminLicenseApi as jest.Mocked<typeof adminLicenseApi>;
const navApi = adminNavigationBarApi as jest.Mocked<typeof adminNavigationBarApi>;
const ticketApi = adminTicketApi as jest.Mocked<typeof adminTicketApi>;
const userApi = adminUserApi as jest.Mocked<typeof adminUserApi>;
const apiGet = api.get as jest.Mock;

function renderWithClient(element: React.ReactElement) {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={qc}>{element}</QueryClientProvider>);
}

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

beforeEach(() => {
    jest.clearAllMocks();
    // A second page exists, so the page-1 reset is observable.
    languageApi.list.mockResolvedValue({ data: { data: [], total: 60 } } as any);
    licenseApi.list.mockResolvedValue({ data: { data: [], total: 60 } } as any);
    navApi.list.mockResolvedValue({ data: { data: [], total: 160 } } as any);
    ticketApi.list.mockResolvedValue({
        data: {
            // The list page only offers "Next" on a full page of 50.
            items: Array.from({ length: 50 }, (_, i) => ({
                id: i + 1,
                title: `Ticket ${i + 1}`,
                is_open: true,
                is_contributive: false,
                created: '2026-01-01T00:00:00Z',
                user: 'carol',
                assignees: [],
                notes: '',
            })),
            total: 60,
        },
    } as any);
    ticketApi.detail.mockResolvedValue({ data: ticketDetail } as any);
    userApi.list.mockResolvedValue({ data: { data: [], total: 0 } } as any);
    apiGet.mockResolvedValue({ data: {} });
});

// Typing goes through a 300 ms debounce and the list then refetches, so each
// step lets the timers and the resolved request run inside act().
async function settle() {
    await act(async () => {
        await new Promise(resolve => setTimeout(resolve, 350));
    });
}

async function typeInSearch(placeholder: string, term: string) {
    fireEvent.change(screen.getByPlaceholderText(placeholder), { target: { value: term } });
    await settle();
}

describe('admin search boxes', () => {
    it('searches languages and jumps back to page 1', async () => {
        renderWithClient(<LanguagesPage />);
        await settle();
        expect(languageApi.list).toHaveBeenCalledWith(1, 20, undefined);

        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await settle();
        expect(languageApi.list).toHaveBeenCalledWith(2, 20, undefined);

        await typeInSearch('Search languages...', 'pyt');
        expect(languageApi.list).toHaveBeenLastCalledWith(1, 20, 'pyt');
        expect(screen.getByText('No languages found')).toBeInTheDocument();
    });

    it('searches licenses and jumps back to page 1', async () => {
        renderWithClient(<LicensesPage />);
        await settle();
        expect(licenseApi.list).toHaveBeenCalledWith(1, 20, undefined);

        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await settle();
        expect(licenseApi.list).toHaveBeenCalledWith(2, 20, undefined);

        await typeInSearch('Search licenses...', 'mit');
        expect(licenseApi.list).toHaveBeenLastCalledWith(1, 20, 'mit');
        expect(screen.getByText('No licenses found')).toBeInTheDocument();
    });

    it('searches navigation bars and jumps back to page 1', async () => {
        renderWithClient(<NavigationBarsPage />);
        await settle();
        expect(navApi.list).toHaveBeenCalledWith(1, 100, undefined);

        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await settle();
        expect(navApi.list).toHaveBeenCalledWith(2, 100, undefined);

        await typeInSearch('Search navigation bars...', 'blog');
        expect(navApi.list).toHaveBeenLastCalledWith(1, 100, 'blog');
        expect(screen.getByText('No navigation bars found')).toBeInTheDocument();
    });

    it('sends the ticket search term to the API on page 1', async () => {
        renderWithClient(<TicketsPage />);
        await settle();
        expect(ticketApi.list).toHaveBeenCalledWith(1, 50, expect.objectContaining({}));

        fireEvent.click(screen.getByRole('button', { name: 'Next' }));
        await settle();
        expect(ticketApi.list).toHaveBeenCalledWith(2, 50, expect.objectContaining({}));

        await typeInSearch('Search tickets...', 'bug');
        expect(ticketApi.list).toHaveBeenLastCalledWith(1, 50, expect.objectContaining({ search: 'bug' }));
        expect(await screen.findByText('Ticket 1')).toBeInTheDocument();
    });

    it('opens the assign dialog with the current assignees already selected', async () => {
        renderWithClient(<TicketDetailPage />);

        fireEvent.click(await screen.findByRole('button', { name: /Manage Assignees/ }));

        // Seeded from assignee_ids, labelled with the ticket's assignee names.
        const removeCarol = screen.getByRole('button', { name: 'Remove carol' });
        expect(removeCarol).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Remove dave' })).toBeInTheDocument();
        // Phones get a >=40 px hit area (desktop keeps the compact chip).
        expect(removeCarol).toHaveClass('max-sm:min-h-10', 'max-sm:min-w-10');
        expect(removeCarol).not.toHaveClass('min-h-10');

        await typeInSearch('Search users...', 'dav');
        expect(userApi.list).toHaveBeenCalledWith(1, 20, { search: 'dav' });

        fireEvent.click(screen.getByRole('button', { name: 'Remove dave' }));
        expect(screen.queryByRole('button', { name: 'Remove dave' })).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: /^Assign$/ }));
        await settle();
        expect(ticketApi.assign).toHaveBeenCalledWith(1, [7]);
    });

    it('keeps an unsaved notes draft when the ticket is refetched', async () => {
        ticketApi.setStatus.mockResolvedValue({ data: { message: 'ticket status updated', status: 'closed', is_open: false, is_contributive: false } } as any);
        renderWithClient(<TicketDetailPage />);

        const notes = await screen.findByPlaceholderText('Add internal notes (only visible to staff)...');
        fireEvent.change(notes, { target: { value: 'draft the admin is typing' } });

        // Closing the ticket invalidates the ticket query; the refetch returns
        // the stored (empty) notes and used to wipe the draft.
        fireEvent.click(screen.getByRole('button', { name: 'Closed' }));
        await settle();

        expect(ticketApi.setStatus).toHaveBeenCalledWith(1, 'closed');
        expect(ticketApi.detail.mock.calls.length).toBeGreaterThan(1);
        expect(screen.getByPlaceholderText('Add internal notes (only visible to staff)...'))
            .toHaveValue('draft the admin is typing');
        expect(ticketApi.updateNotes).not.toHaveBeenCalled();
    });

    it('does not write back an untouched draft that a refetch made stale', async () => {
        ticketApi.setStatus.mockResolvedValue({ data: { message: 'ticket status updated', status: 'closed', is_open: false, is_contributive: false } } as any);
        ticketApi.detail
            .mockResolvedValueOnce({ data: { ...ticketDetail, notes: 'old note' } } as any)
            // Another admin saves new notes; the refetch carries them.
            .mockResolvedValue({ data: { ...ticketDetail, notes: 'written by someone else' } } as any);

        renderWithClient(<TicketDetailPage />);
        const notes = await screen.findByPlaceholderText('Add internal notes (only visible to staff)...');
        await waitFor(() => expect(notes).toHaveValue('old note'));

        fireEvent.click(screen.getByRole('button', { name: 'Closed' }));
        await settle();
        expect(ticketApi.detail.mock.calls.length).toBeGreaterThan(1);

        // Focus and leave without typing: the stale draft must not be saved
        // over the other admin's notes.
        fireEvent.blur(screen.getByPlaceholderText('Add internal notes (only visible to staff)...'));
        await settle();
        expect(ticketApi.updateNotes).not.toHaveBeenCalled();
    });

    it('saves a notes draft the admin edited, then treats it as clean', async () => {
        ticketApi.updateNotes.mockResolvedValue({ data: { message: 'ok' } } as any);
        renderWithClient(<TicketDetailPage />);

        const notes = await screen.findByPlaceholderText('Add internal notes (only visible to staff)...');
        fireEvent.change(notes, { target: { value: 'my own note' } });
        fireEvent.blur(notes);

        await waitFor(() => expect(ticketApi.updateNotes).toHaveBeenCalledWith(1, 'my own note'));

        // Saved value is the new baseline: blurring again writes nothing.
        fireEvent.blur(screen.getByPlaceholderText('Add internal notes (only visible to staff)...'));
        await settle();
        expect(ticketApi.updateNotes).toHaveBeenCalledTimes(1);
    });

    it('keeps the name on a chip after the search that found it changes', async () => {
        const resultsByTerm: Record<string, { id: number; username: string; is_staff: boolean }[]> = {
            ali: [{ id: 9, username: 'alice', is_staff: false }],
            bob: [{ id: 11, username: 'bob', is_staff: false }],
        };
        userApi.list.mockImplementation(async (_page, _pageSize, filters) => ({
            data: { data: resultsByTerm[(filters as { search?: string })?.search ?? ''] ?? [], total: 1 },
        }) as any);

        renderWithClient(<TicketDetailPage />);
        fireEvent.click(await screen.findByRole('button', { name: /Manage Assignees/ }));

        await typeInSearch('Search users...', 'ali');
        fireEvent.click(await screen.findByRole('checkbox', { name: /alice/ }));
        expect(screen.getByRole('button', { name: 'Remove alice' })).toBeInTheDocument();

        // alice drops out of the results, but her chip still names her.
        await typeInSearch('Search users...', 'bob');
        expect(await screen.findByRole('checkbox', { name: /bob/ })).toBeInTheDocument();
        expect(screen.queryByRole('checkbox', { name: /alice/ })).not.toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'Remove alice' })).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: /#9/ })).not.toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: /^Assign$/ }));
        await settle();
        expect(ticketApi.assign).toHaveBeenCalledWith(1, [7, 8, 9]);
    });
});