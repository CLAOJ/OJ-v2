import { Suspense } from 'react';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import '@/lib/date';
import api from '@/lib/api';
import OrganizationManagePage from '@/app/[locale]/organization/[id]/manage/page';
import OrganizationPageContent from '@/app/[locale]/organization/[id]/OrganizationPageContent';
import OrganizationsListPage from '@/app/[locale]/organizations/page';
import type { OrganizationDetail } from '@/types';
import { toast } from 'sonner';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn(), patch: jest.fn() } }));
jest.mock('sonner', () => ({ toast: { error: jest.fn(), success: jest.fn() } }));
jest.mock('next-intl', () => ({ useTranslations: () => Object.assign((key: string) => key, { has: () => true }), useLocale: () => 'vi' }));
let mockQuery = '';
jest.mock('next/navigation', () => ({
    useParams: () => ({ id: '4-lop' }), usePathname: () => '/organization/4-lop',
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }), useSearchParams: () => new URLSearchParams(mockQuery),
}));
jest.mock('@/navigation', () => ({
    Link: ({ href, children, prefetch: _, ...props }: { href: string; children: React.ReactNode; prefetch?: boolean }) => <a href={href} {...props}>{children}</a>,
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }), usePathname: () => '/organization/4-lop',
}));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => jest.fn() }));
let mockUser: { username: string; permissions: string[]; admin_of?: object[] } | null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false }) }));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/ui/PaginationBar', () => ({ PAGE_SIZE_OPTIONS: [10, 20], PaginationBar: () => null }));
jest.mock('@/components/common/SuggestEntry', () => ({ SuggestEntry: () => null }));

const get = api.get as jest.Mock;
const patch = api.patch as jest.Mock;
const request = { id: 3, user_id: 9, username: 'chi', time: '2026-12-29T10:00:00Z', reason: 'Lớp 9A', state: 'P' };
let org: OrganizationDetail;
let requests: object[] | null;
const show = (page: React.ReactElement) => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{page}</QueryClientProvider>,
);

beforeEach(() => {
    jest.clearAllMocks();
    mockQuery = '';
    mockUser = { username: 'thay', permissions: [] };
    requests = [request];
    org = {
        id: 4, name: 'Lớp Tin', slug: 'lop', short_name: 'LT', about: '', is_open: false, is_unlisted: true, slots: 0, member_count: 0,
        viewer_rights: { problems: false, contests: true }, viewer_is_admin: true, viewer_is_member: false, viewer_request: null, members: [], admins: [],
    } as unknown as OrganizationDetail;
    get.mockImplementation(async (url: string) => {
        if (url === '/organization/4/requests') return { data: { data: requests } };
        if (url === '/organization/4') return { data: org };
        if (url === '/user/thay') return { data: { organizations: [{ id: 4, name: 'Lớp Tin' }, { id: 5, name: 'Trường' }] } };
        if (url.startsWith('/organizations?')) return { data: { data: [], total: 0 } };
        throw new Error(url);
    });
});

describe('managing an organization', () => {
    it('shows an empty list for null, and how to invite', async () => {
        requests = null;
        show(<OrganizationManagePage />);
        expect(await screen.findByText('noRequests')).toBeInTheDocument();
        expect(screen.getByLabelText('inviteTitle')).toHaveValue('http://localhost/organization/4-lop');
        expect(screen.getByText('inviteClosed')).toBeInTheDocument();
    });

    it('shows the reason and accepts with a named button', async () => {
        (api.post as jest.Mock).mockResolvedValue({ data: {} });
        show(<OrganizationManagePage />);
        expect(await screen.findByText('Lớp 9A')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'approve' }));
        await waitFor(() => expect(api.post).toHaveBeenCalledWith('/organization/request/3/handle', { action: 'approve' }));
        expect(screen.queryByRole('dialog')).toBeNull();
    });

    it('opens the request that a link names, once', async () => {
        mockQuery = 'request=3';
        show(<OrganizationManagePage />);
        const dialog = await screen.findByRole('dialog');
        expect(within(dialog).getByText('Lớp 9A')).toBeInTheDocument();
        fireEvent.keyDown(dialog, { key: 'Escape' });
        await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    });

    it('copies the address, and says when the browser refuses', async () => {
        const writeText = jest.fn().mockRejectedValueOnce(new Error('denied')).mockResolvedValue(undefined);
        Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } });
        show(<OrganizationManagePage />);
        const copy = await screen.findByRole('button', { name: 'copyAddress' });
        await act(async () => { fireEvent.click(copy); });
        expect(toast.error).toHaveBeenCalledWith('copyFailed');
        expect(copy).toHaveTextContent('copyAddress');
        await act(async () => { fireEvent.click(copy); });
        expect(writeText).toHaveBeenLastCalledWith('http://localhost/organization/4-lop');
        expect(copy).toHaveTextContent('copied');
    });

    it('locks what only staff may change, and says why saving failed', async () => {
        patch.mockRejectedValue({ response: { data: { error: 'too long' } } });
        show(<OrganizationManagePage />);
        fireEvent.click(await screen.findByRole('button', { name: 'edit' }));
        for (const name of ['name', 'shortName', 'memberSlots']) expect(screen.getByLabelText(name)).toBeDisabled();
        expect(screen.getByText('lockedFields')).toBeInTheDocument();
        fireEvent.click(screen.getByLabelText('openForJoining'));
        fireEvent.click(screen.getByRole('button', { name: 'saveChanges' }));
        await waitFor(() => expect(toast.error).toHaveBeenCalledWith('too long'));
        expect(patch).toHaveBeenCalledWith('/organization/4', expect.objectContaining({ is_open: true, name: 'Lớp Tin' }));
    });

    it('cannot open an organization with a member limit', async () => {
        org = { ...org, slots: 40 };
        show(<OrganizationManagePage />);
        fireEvent.click(await screen.findByRole('button', { name: 'edit' }));
        expect(screen.getByLabelText('openForJoining')).toBeDisabled();
        expect(screen.getByLabelText('unlistedHide')).toBeEnabled();
        expect(screen.getByText('openLocked')).toBeInTheDocument();
    });

    it('locks nothing for site staff', async () => {
        mockUser = { username: 'thay', permissions: ['judge.change_organization'] };
        show(<OrganizationManagePage />);
        fireEvent.click(await screen.findByRole('button', { name: 'edit' }));
        expect(screen.getByLabelText('name')).toBeEnabled();
        expect(screen.queryByText('lockedFields')).toBeNull();
    });
});

describe('the right to create problems', () => {
    it('is asked for with a reason', async () => {
        mockQuery = 'ask=problems';
        (api.post as jest.Mock).mockResolvedValue({ data: { id: 12 } });
        show(<OrganizationManagePage />);
        fireEvent.change(await screen.findByLabelText('fields.reason'), { target: { value: 'Ra đề riêng cho lớp' } });
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'sendRequest' })); });
        expect(api.post).toHaveBeenCalledWith('/suggestions', { kind: 'org_problems', content: { right: { organization_id: 4, reason: 'Ra đề riêng cho lớp' } }, contacts: [] });
        expect(toast.success).toHaveBeenCalledWith('right.sent');
        expect(screen.queryByLabelText('fields.reason')).toBeNull();
    });

    it.each([
        [{ request: 12, request_mine: true }, 'right.waiting', true],
        [{ request: 12, request_mine: false }, 'right.waiting', false],
        [{ again: '2027-01-05T00:00:00Z' }, 'right.again', false],
    ])('says how far the request is: %j', async (state, text, link) => {
        org.viewer_rights = { problems: false, contests: true, ...state };
        show(<OrganizationManagePage />);
        expect(await screen.findByText(text)).toBeInTheDocument();
        expect(!!screen.queryByRole('link', { name: 'right.view' })).toBe(link);
        expect(screen.queryByRole('button', { name: 'right.ask' })).toBeNull();
    });

    it('is not mentioned once the organization has it', async () => {
        org.viewer_rights = { problems: true, contests: true };
        show(<OrganizationManagePage />);
        await screen.findByText('Lớp 9A');
        expect(screen.queryByText('right.title')).toBeNull();
    });
});

describe('the page of an organization', () => {
    const page = async () => {
        const params = Promise.resolve({ id: '4-lop' });
        await act(async () => { show(<Suspense><OrganizationPageContent params={params} initial={org} /></Suspense>); });
    };

    it('puts managing first for its administrator, who may still join', async () => {
        await page();
        expect(screen.getByRole('link', { name: 'manage' })).toHaveClass('bg-primary');
        expect(screen.getByRole('button', { name: 'requestJoin' })).not.toHaveClass('bg-primary');
        expect(screen.getByRole('link', { name: 'newContest' })).toBeInTheDocument();
        expect(screen.queryByRole('link', { name: 'newProblem' })).toBeNull();
        expect(screen.getByText('createNeedsPermission')).toBeInTheDocument();
        expect(screen.getByRole('link', { name: 'right.ask' })).toHaveAttribute('href', '/organization/4-lop/manage?ask=problems');
    });

    it('says nothing about permission to who may create', async () => {
        org.viewer_rights = { problems: true, contests: true };
        await page();
        expect(screen.getByRole('link', { name: 'newProblem' })).toBeInTheDocument();
        expect(screen.queryByText('createNeedsPermission')).toBeNull();
    });

    it.each([[true, 'joinOrganization'], [false, 'requestJoin']])('offers a visitor to join (open: %s)', async (is_open, name) => {
        org = { ...org, is_open, viewer_is_admin: false, viewer_rights: { problems: false, contests: false } };
        await page();
        expect(screen.getByRole('button', { name })).toHaveClass('bg-primary');
        expect(screen.queryByRole('link', { name: 'manage' })).toBeNull();
        expect(screen.queryByText('createNeedsPermission')).toBeNull();
    });
});

it('lists the organizations that one runs or is in, each once', async () => {
    mockUser = { username: 'thay', permissions: [], admin_of: [{ id: 4, name: 'Lớp Tin', slug: 'lop' }] };
    show(<OrganizationsListPage />);
    expect(await screen.findByRole('link', { name: 'Trường' })).toHaveAttribute('href', '/organization/5');
    expect(screen.getAllByRole('link', { name: 'Lớp Tin' })).toHaveLength(1);
});
