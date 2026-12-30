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

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn(), patch: jest.fn(), put: jest.fn(), delete: jest.fn() } }));
jest.mock('sonner', () => ({ toast: { error: jest.fn(), success: jest.fn() } }));
jest.mock('next-intl', () => ({ useTranslations: () => Object.assign((key: string) => key, { has: () => true }), useLocale: () => 'vi' }));
let mockQuery = '';
const mockReplace = jest.fn((url: string) => { mockQuery = url.slice(1); });
jest.mock('next/navigation', () => ({
    useParams: () => ({ id: '4-lop' }), usePathname: () => '/organization/4-lop',
    useRouter: () => ({ push: jest.fn(), replace: mockReplace }), useSearchParams: () => new URLSearchParams(mockQuery),
}));
jest.mock('@/navigation', () => ({
    Link: ({ href, children, prefetch: _, ...props }: { href: string; children: React.ReactNode; prefetch?: boolean }) => <a href={href} {...props}>{children}</a>,
    useRouter: () => ({ push: jest.fn(), replace: jest.fn() }), usePathname: () => '/organization/4-lop',
}));
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
const mockConfirm = jest.fn();
const mockRefresh = jest.fn();
let mockUser: { username: string; permissions: string[]; organizations?: object[] } | null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false, refresh: mockRefresh }) }));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: () => null }));
jest.mock('@/components/ui/PaginationBar', () => ({ PAGE_SIZE_OPTIONS: [10, 20], PaginationBar: () => null }));
jest.mock('@/components/common/SuggestEntry', () => ({ SuggestEntry: () => null }));

const get = api.get as jest.Mock;
const patch = api.patch as jest.Mock;
const request = { id: 3, user_id: 9, username: 'chi', time: '2026-12-29T10:00:00Z', reason: 'Lớp 9A', state: 'P' };
let org: OrganizationDetail;
let requests: object[] | null;
let badges: object;
let pending: { invitations: object[]; requests: object[]; join_requests: object[]; earlier: object[] };
const show = (page: React.ReactElement) => render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{page}</QueryClientProvider>,
);

beforeEach(() => {
    jest.clearAllMocks();
    mockQuery = 'tab=requests';
    mockConfirm.mockResolvedValue(true);
    badges = { total: 0, suggestions: 0, invitations: 0, organization_requests: 0, organizations: [], contests: [] };
    mockUser = { username: 'thay', permissions: [] };
    requests = [request];
    pending = { invitations: [], requests: [], join_requests: [], earlier: [] };
    org = {
        id: 4, name: 'Lớp Tin', slug: 'lop', short_name: 'LT', about: '', is_open: false, is_unlisted: true, slots: 0, member_count: 0,
        viewer_rights: { problems: false, contests: true }, viewer_is_admin: true, viewer_is_member: false, viewer_request: null, members: [], admins: [],
    } as unknown as OrganizationDetail;
    get.mockImplementation(async (url: string) => {
        if (url === '/organization/4/requests') return { data: { data: requests, counts: { P: 1, ignored: 2, A: 0, R: 4, log: 4 } } };
        if (url === '/organization/4') return { data: org };
        if (url === '/me/organizations/pending') return { data: pending };
        if (url === '/me/badges') return { data: badges };
        if (url.startsWith('/organization/4/overview')) return { data: { name: 'Lớp Tin', rights: {}, trends: { days: 7, submissions: { now: 0, before: 0 }, active: { now: 0, before: 0 } }, waiting: [] } };
        if (url === '/organization/4/invitations') return { data: { data: [] } };
        if (url === '/organization/4/posting') return { data: { members_post: false, banned: ['quay'] } };
        if (url === '/organization/4/dissolve') return { data: { name: 'Lớp Tin', problems: 3, contests: 2, members: 5, posts: 1, running: 1, last_admin: true } };
        if (url.startsWith('/blogs?')) return { data: { data: [], total: 0 } };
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

    it('opens on the overview, and names what waits on the tabs', async () => {
        mockQuery = '';
        badges = { total: 4, suggestions: 0, contests: [], organizations: [{ id: 4, slug: 'lop', requests: 3, questions: 1, decisions: 0 }] };
        show(<OrganizationManagePage />);
        expect(await screen.findByRole('tab', { name: /overview/ })).toHaveAttribute('aria-selected', 'true');
        await waitFor(() => expect(screen.getByRole('tab', { name: /joinRequests/ })).toHaveTextContent('3'));
        expect(screen.getByRole('tab', { name: /overview/ })).toHaveTextContent('1');
        expect(get).not.toHaveBeenCalledWith('/organization/4/requests', expect.anything());
    });

    it('has the number of each list beside it, also while another one loads', async () => {
        show(<OrganizationManagePage />);
        expect(await screen.findByRole('button', { name: 'requestIgnored (2)' })).toBeInTheDocument();
        expect(screen.getByRole('button', { name: 'requestApproved (0)' })).toBeInTheDocument();
        const answer = get.getMockImplementation()!;
        get.mockImplementation((url: string) => (url === '/organization/4/requests' ? new Promise(() => {}) : answer(url)));
        fireEvent.click(screen.getByRole('button', { name: 'requestIgnored (2)' }));
        await waitFor(() => expect(screen.queryByText('chi')).not.toBeInTheDocument());
        expect(screen.getByRole('button', { name: 'requestPending (1)' })).toBeInTheDocument();
    });

    it('puts a request aside and shows who did it', async () => {
        (api.post as jest.Mock).mockResolvedValue({ data: {} });
        requests = [{ ...request, rejected_before: true }];
        const { unmount } = show(<OrganizationManagePage />);
        expect(await screen.findByText('rejectedBefore')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'ignore' }));
        await waitFor(() => expect(api.post).toHaveBeenCalledWith('/organization/request/3/handle', { action: 'ignore' }));
        unmount();
        mockQuery = 'tab=requests&state=ignored';
        requests = [{ ...request, ignored_by: 'co' }];
        show(<OrganizationManagePage />);
        expect(await screen.findByText('ignoredBy')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'restore' }));
        await waitFor(() => expect(api.post).toHaveBeenLastCalledWith('/organization/request/3/handle', { action: 'restore' }));
    });

    it('lets a deputy in, without the settings', async () => {
        org = { ...org, viewer_is_admin: false, viewer_is_deputy: true };
        mockQuery = 'tab=edit';
        show(<OrganizationManagePage />);
        expect(await screen.findByRole('tab', { name: /members/ })).toBeInTheDocument();
        expect(screen.queryByRole('tab', { name: /settings/ })).toBeNull();
        expect(screen.queryByLabelText('name')).toBeNull();
        expect(screen.queryByText('dissolve.button')).toBeNull();
    });

    it('keeps an ordinary member out', async () => {
        org = { ...org, viewer_is_admin: false, viewer_is_member: true };
        show(<OrganizationManagePage />);
        await waitFor(() => expect(get).toHaveBeenCalledWith('/organization/4'));
        expect(screen.queryByRole('tab')).toBeNull();
        expect(get).not.toHaveBeenCalledWith('/organization/4/requests', expect.anything());
    });

    it.each([
        ['admin', { viewer_is_admin: true }, { co: ['roles.admin', 'roles.member', 'kickFromOrganization'], an: ['roles.admin', 'roles.deputy', 'kickFromOrganization'], thay: ['roles.deputy', 'roles.member'] }],
        ['deputy', { viewer_is_admin: false, viewer_is_deputy: true }, { co: [], an: ['kickFromOrganization'], thay: [] }],
    ])('offers an %s only what they may do to members', async (_, viewer, expected) => {
        mockQuery = 'tab=members';
        org = { ...org, ...viewer, members: [['an', 'member'], ['co', 'deputy'], ['thay', 'admin']].map(([username, role], id) => ({ id, username, role })) } as unknown as OrganizationDetail;
        if (_ === 'deputy') mockUser = { username: 'co', permissions: [] };
        show(<OrganizationManagePage />);
        // Those who run it come first.
        expect((await screen.findAllByRole('link', { name: /^(an|co|thay)$/ })).map(a => a.textContent)).toEqual(['thay', 'co', 'an']);
        for (const [name, items] of Object.entries(expected)) {
            const row = screen.getByRole('link', { name }).closest('li')!;
            const button = within(row).queryByRole('button');
            expect(!!button).toBe(items.length > 0);
            if (!button) continue;
            fireEvent.click(button);
            expect((await screen.findAllByRole('menuitem')).map(i => i.textContent)).toEqual(items);
            fireEvent.keyDown(document.activeElement ?? document.body, { key: 'Escape' });
            fireEvent.click(document.body);
            await waitFor(() => expect(screen.queryByRole('menuitem')).toBeNull());
        }
    });

    it('invites a pasted list and says who could not be invited', async () => {
        mockQuery = 'tab=invite';
        (api.post as jest.Mock).mockResolvedValue({ data: { invited: ['an'], joined: ['binh'], refused: [{ username: 'chii', code: 'unknown' }, { username: 'co', code: 'member' }] } });
        show(<OrganizationManagePage />);
        const field = await screen.findByLabelText('invite.label');
        fireEvent.change(field, { target: { value: '@an, binh\nchii an;co' } });
        fireEvent.click(screen.getByRole('button', { name: 'invite.send' }));
        await waitFor(() => expect(api.post).toHaveBeenCalledWith('/organization/4/invitations', { usernames: ['an', 'binh', 'chii', 'co'] }));
        expect(await screen.findByText(/invite.refused.unknown/)).toHaveTextContent('chii');
        expect(field).toHaveValue('chii');
    });

    it('changes who may post', async () => {
        mockQuery = 'tab=posting';
        patch.mockResolvedValue({ data: { members_post: true, banned: [] } });
        show(<OrganizationManagePage />);
        fireEvent.click(await screen.findByRole('button', { name: 'posting.unban' }));
        await waitFor(() => expect(patch).toHaveBeenCalledWith('/organization/4/posting', { unban: ['quay'] }));
        expect(await screen.findByText('posting.nobody')).toBeInTheDocument();
    });

    it('dissolves only after the exact name', async () => {
        mockQuery = 'tab=edit';
        (api.post as jest.Mock).mockResolvedValue({ data: {} });
        show(<OrganizationManagePage />);
        fireEvent.click(await screen.findByRole('button', { name: 'dissolve.button' }));
        const dialog = await screen.findByRole('dialog');
        const name = await within(dialog).findByLabelText('dissolve.type');
        expect(within(dialog).getByText('dissolve.running')).toBeInTheDocument();
        const button = within(dialog).getByRole('button', { name: 'dissolve.button' });
        fireEvent.change(name, { target: { value: 'lớp tin' } });
        expect(button).toBeDisabled();
        fireEvent.change(name, { target: { value: 'Lớp Tin' } });
        fireEvent.click(button);
        await waitFor(() => expect(api.post).toHaveBeenCalledWith('/organization/4/dissolve', { name: 'Lớp Tin' }));
        await waitFor(() => expect(mockRefresh).toHaveBeenCalled());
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
        mockQuery = 'tab=edit';
        show(<OrganizationManagePage />);
        await screen.findByLabelText('name');
        for (const name of ['name', 'shortName', 'memberSlots']) expect(screen.getByLabelText(name)).toBeDisabled();
        expect(screen.getByText('lockedFields')).toBeInTheDocument();
        fireEvent.click(screen.getByLabelText('openForJoining'));
        fireEvent.click(screen.getByRole('button', { name: 'saveChanges' }));
        await waitFor(() => expect(toast.error).toHaveBeenCalledWith('too long'));
        expect(patch).toHaveBeenCalledWith('/organization/4', expect.objectContaining({ is_open: true, name: 'Lớp Tin' }));
    });

    it('cannot open an organization with a member limit', async () => {
        org = { ...org, slots: 40 };
        mockQuery = 'tab=edit';
        show(<OrganizationManagePage />);
        await screen.findByLabelText('name');
        expect(screen.getByLabelText('openForJoining')).toBeDisabled();
        expect(screen.getByLabelText('unlistedHide')).toBeEnabled();
        expect(screen.getByText('openLocked')).toBeInTheDocument();
    });

    it('locks nothing for site staff', async () => {
        mockUser = { username: 'thay', permissions: ['judge.change_organization'] };
        mockQuery = 'tab=edit';
        show(<OrganizationManagePage />);
        await screen.findByLabelText('name');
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
        mockQuery = 'ask=problems';
        show(<OrganizationManagePage />);
        expect(await screen.findByText(text)).toBeInTheDocument();
        expect(screen.queryAllByRole('link', { name: 'right.view' }).some(a => a.getAttribute('href') === '/suggest/12')).toBe(link);
        expect(screen.queryByRole('button', { name: 'right.ask' })).toBeNull();
    });

    it('is not mentioned once the organization has it', async () => {
        org.viewer_rights = { problems: true, contests: true };
        show(<OrganizationManagePage />);
        await screen.findByRole('link', { name: 'newProblem' });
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
        const locked = screen.getByRole('button', { name: 'newProblem' });
        expect(locked).toHaveAttribute('aria-disabled', 'true');
        const note = screen.getByText('createNeedsPermission').closest('[role=note]')!;
        expect(note).toHaveClass('hidden');
        fireEvent.focus(locked);
        expect(note).not.toHaveClass('hidden');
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

    it('tells the last administrator why they cannot leave, and what to do', async () => {
        org = { ...org, viewer_is_member: true, admins: [{ id: 1, username: 'thay' }] } as unknown as OrganizationDetail;
        await page();
        fireEvent.click(screen.getByRole('button', { name: 'leave' }));
        const dialog = await screen.findByRole('dialog');
        expect(within(dialog).getByRole('button', { name: 'lastAdmin.handOver' })).toBeInTheDocument();
        expect(within(dialog).getByRole('button', { name: 'dissolve.button' })).toBeInTheDocument();
        expect(api.post).not.toHaveBeenCalled();
    });

    it('lets a member leave after confirming', async () => {
        (api.post as jest.Mock).mockResolvedValue({ data: {} });
        org = { ...org, viewer_is_admin: false, viewer_is_member: true };
        await page();
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'leave' })); });
        expect(mockConfirm).toHaveBeenCalledWith('leaveConfirmClosed', expect.anything());
        expect(api.post).toHaveBeenCalledWith('/organization/4/leave');
    });

    it('shows an invitation with both answers, and an expired one without', async () => {
        const viewer_invitation = { id: 8, invited_by: 'co', sent_at: '2026-12-01T00:00:00Z', expires_at: '2026-12-31T00:00:00Z', state: 'waiting' as const };
        (api.post as jest.Mock).mockResolvedValue({ data: {} });
        org = { ...org, viewer_is_admin: false, viewer_invitation };
        await page();
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'invitation.accept' })); });
        expect(api.post).toHaveBeenCalledWith('/organization/4/invitation', { accept: true });
        expect(mockRefresh).toHaveBeenCalled();
        document.body.innerHTML = '';
        org = { ...org, viewer_invitation: { ...viewer_invitation, state: 'expired' } };
        await page();
        expect(screen.getByText('invitation.expired')).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'invitation.accept' })).toBeNull();
    });

    it('lets the sender withdraw a waiting request', async () => {
        (api.delete as jest.Mock).mockResolvedValue({ data: {} });
        org = { ...org, viewer_is_admin: false, viewer_request: { id: 3, state: 'P', time: '2026-12-29T10:00:00Z' } } as unknown as OrganizationDetail;
        await page();
        expect(screen.queryByRole('button', { name: 'requestJoin' })).toBeNull();
        await act(async () => { fireEvent.click(screen.getByRole('button', { name: 'withdrawRequest' })); });
        expect(api.delete).toHaveBeenCalledWith('/organization/4/request');
    });
});

it('lists every organization of the reader, those they run first', async () => {
    mockUser = { username: 'thay', permissions: [], organizations: [{ id: 5, name: 'Trường', slug: 'truong', role: 'member' }, { id: 4, name: 'Lớp Tin', slug: 'lop', role: 'admin' }] };
    badges = { total: 2, suggestions: 0, contests: [], organizations: [{ id: 4, slug: 'lop', requests: 2, questions: 0, decisions: 0 }] };
    show(<OrganizationsListPage />);
    expect(await screen.findByRole('link', { name: /Trường/ })).toHaveAttribute('href', '/organization/5-truong');
    await waitFor(() => expect(screen.getByRole('link', { name: /Lớp Tin/ })).toHaveAttribute('href', '/organization/4-lop/manage'));
    expect(screen.getAllByRole('listitem').map(li => li.textContent)).toEqual([expect.stringContaining('Lớp Tin'), expect.stringContaining('Trường')]);
    expect(screen.getByRole('link', { name: /Lớp Tin/ })).toHaveTextContent('admin');
});

it('explains an empty list of organizations', async () => {
    show(<OrganizationsListPage />);
    expect(await screen.findByText('yoursEmpty')).toBeInTheDocument();
});

describe('what is under way with organizations', () => {
    const at = '2026-12-20T10:00:00Z';
    const of = (id: number, name: string) => ({ id, name, slug: `o${id}` });
    const sent = (id: number, title: string, state: string, more = {}) => ({ id, kind: 'organization', title, state, sent_at: at, decided_at: null, ...more });

    it('is not mentioned when there is nothing', async () => {
        show(<OrganizationsListPage />);
        await waitFor(() => expect(get).toHaveBeenCalledWith('/me/organizations/pending'));
        expect(screen.queryByText('title', { selector: 'h3' })).not.toBeInTheDocument();
        expect(screen.queryByText('earlier')).not.toBeInTheDocument();
    });

    it('shows invitations, own requests and requests to join, in this order', async () => {
        pending = {
            invitations: [{ organization: of(7, 'Đội tuyển'), invited_by: 'lan', sent_at: at, expires_at: at }],
            requests: [sent(3, 'Trường mới', 'changes', { unseen: true })],
            join_requests: [{ organization: of(8, 'CLB Tin'), sent_at: at }],
            earlier: [sent(2, 'Trường cũ', 'declined')],
        };
        show(<OrganizationsListPage />);
        const rows = within((await screen.findByText('Đội tuyển')).closest('ul')!).getAllByRole('listitem');
        expect(rows.map(r => r.textContent)).toEqual([expect.stringContaining('Đội tuyển'), expect.stringContaining('Trường mới'), expect.stringContaining('CLB Tin')]);
        expect(rows[1]).toHaveTextContent('unseen');
        expect(within(rows[1]).getByRole('link')).toHaveAttribute('href', '/suggest/3');
        expect(screen.queryByText('Trường cũ')).not.toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'earlier' }));
        expect(screen.getByText('Trường cũ')).toBeInTheDocument();
    });

    it('accepts an invitation there, and it is gone', async () => {
        pending.invitations = [{ organization: of(7, 'Đội tuyển'), invited_by: 'lan', sent_at: at, expires_at: at }];
        (api.post as jest.Mock).mockImplementation(async () => { pending = { ...pending, invitations: [] }; return { data: {} }; });
        show(<OrganizationsListPage />);
        await act(async () => { fireEvent.click(await screen.findByRole('button', { name: 'invitation.accept' })); });
        expect(api.post).toHaveBeenCalledWith('/organization/7/invitation', { accept: true });
        await waitFor(() => expect(screen.queryByText('Đội tuyển')).not.toBeInTheDocument());
        expect(mockRefresh).toHaveBeenCalled();
        expect(get.mock.calls.filter(([url]) => url === '/me/badges').length).toBeGreaterThan(1);
    });

    it('withdraws a request to join only after a confirmation', async () => {
        pending.join_requests = [{ organization: of(8, 'CLB Tin'), sent_at: at }];
        mockConfirm.mockResolvedValueOnce(false);
        show(<OrganizationsListPage />);
        const button = await screen.findByRole('button', { name: 'withdrawRequest' });
        await act(async () => { fireEvent.click(button); });
        expect(api.delete).not.toHaveBeenCalled();
        (api.delete as jest.Mock).mockImplementation(async () => { pending = { ...pending, join_requests: [] }; });
        await act(async () => { fireEvent.click(button); });
        expect(api.delete).toHaveBeenCalledWith('/organization/8/request');
        await waitFor(() => expect(screen.queryByText('CLB Tin')).not.toBeInTheDocument());
    });

    it('looks for the new organization when a request was accepted before it was withdrawn', async () => {
        pending.join_requests = [{ organization: of(8, 'CLB Tin'), sent_at: at }];
        (api.delete as jest.Mock).mockImplementation(async () => {
            pending = { ...pending, join_requests: [] };
            throw { response: { data: { code: 'no_request' } } };
        });
        show(<OrganizationsListPage />);
        const button = await screen.findByRole('button', { name: 'withdrawRequest' });
        await act(async () => { fireEvent.click(button); });
        expect(mockRefresh).toHaveBeenCalled();
        await waitFor(() => expect(screen.queryByText('CLB Tin')).not.toBeInTheDocument());
    });
});
