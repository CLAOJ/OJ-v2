import { Suspense } from 'react';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { toast } from 'sonner';
import '@/lib/date';
import api from '@/lib/api';
import vi from '@/i18n/vi.json';
import OrganizationManagePage from '@/app/[locale]/organization/[id]/manage/page';
import OrganizationPageContent from '@/app/[locale]/organization/[id]/OrganizationPageContent';
import OrganizationEditModal from '@/components/admin/OrganizationEditModal';
import { PendingOrganizations } from '@/components/organization/PendingOrganizations';
import type { OrganizationPrivacy } from '@/lib/organizations';
import type { OrganizationDetail } from '@/types';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn(), patch: jest.fn(), put: jest.fn(), delete: jest.fn() } }));
jest.mock('sonner', () => ({ toast: { error: jest.fn(), success: jest.fn() } }));
// The real texts, so that their placeholders are tested too. Vietnamese plurals have one form.
jest.mock('next-intl', () => {
    const messages = jest.requireActual('@/i18n/vi.json');
    const find = (path: string) => path.split('.').reduce((o, k) => o?.[k], messages);
    const translators: Record<string, unknown> = {};
    return {
        useLocale: () => 'vi',
        useTranslations: (ns: string) => (translators[ns] ??= Object.assign(
            (key: string, values: Record<string, unknown> = {}) => (find(`${ns}.${key}`) as string ?? `missing ${ns}.${key}`)
                .replace(/\{(\w+), plural,.*?other \{([^}]*)\}\}/g, (_, name, text) => text.replace('#', values[name]))
                .replace(/\{(\w+)\}/g, (_, name) => String(values[name])),
            { has: (key: string) => find(`${ns}.${key}`) !== undefined },
        )),
    };
});
let mockQuery = '';
const mockPush = jest.fn();
jest.mock('next/navigation', () => ({
    useParams: () => ({ id: '4-lop' }), usePathname: () => '/organization/4-lop',
    useRouter: () => ({ push: mockPush, replace: (url: string) => { mockQuery = url.slice(1); } }), useSearchParams: () => new URLSearchParams(mockQuery),
}));
jest.mock('@/navigation', () => ({
    Link: ({ href, children, prefetch: _, ...props }: { href: string; children: React.ReactNode; prefetch?: boolean }) => <a href={href} {...props}>{children}</a>,
    useRouter: () => ({ push: mockPush, replace: jest.fn() }), usePathname: () => '/organization/4-lop',
}));
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
let mockUser: { username: string; permissions: string[]; can_organization_admin?: boolean } | null;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockUser, loading: false, refresh: jest.fn() }) }));
jest.mock('@/components/common/Markdown', () => ({ __esModule: true, default: ({ content }: { content: string }) => <p>{content}</p> }));
jest.mock('@/components/ui/PaginationBar', () => ({ PAGE_SIZE_OPTIONS: [10, 20], PaginationBar: () => null }));

const t = vi.Organization;
const get = api.get as jest.Mock;
const patch = api.patch as jest.Mock;
let org: OrganizationDetail;
let privacy: OrganizationPrivacy;
let answers: Record<string, () => unknown>;
const refused = (status: number, data: object = {}) => ({ isAxiosError: true, response: { status, data } });
let client: QueryClient;
const show = (page: React.ReactElement) => {
    client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(<QueryClientProvider client={client}>{page}</QueryClientProvider>);
};
const showPage = async () => {
    const params = Promise.resolve({ id: '4-lop' });
    await act(async () => { show(<Suspense><OrganizationPageContent params={params} /></Suspense>); });
};

beforeEach(() => {
    jest.clearAllMocks();
    mockQuery = '';
    mockConfirm.mockResolvedValue(true);
    mockUser = { username: 'thay', permissions: [] };
    org = {
        id: 4, name: 'Lớp Tin', slug: 'lop', short_name: 'LT', about: 'Lớp của cô Hoa', is_open: false, is_unlisted: true, is_private: false, requests_paused: false, member_count: 12,
        viewer_rights: { problems: false, contests: false }, viewer_is_admin: false, viewer_is_member: false, viewer_request: null, members: [], admins: [],
    } as unknown as OrganizationDetail;
    privacy = {
        is_private: false, requests_paused: false, is_open: true, is_unlisted: false, waiting: 2,
        closing: { problems: [{ code: 'lop_1', name: 'Tổng hai số' }], contests: [{ key: 'lop_thi', name: 'Thi thử' }], virtual_runs: 1, confirm: 'abc' },
        blocked: [], reopening: { problems: 0, contests: 0 },
    };
    answers = {
        '/organization/4': () => org,
        '/organization/4/privacy': () => privacy,
        '/organization/4/requests': () => ({ data: [], counts: { P: 0, ignored: 0, A: 0, R: 0, log: 0 }, paused: org.requests_paused }),
        '/organization/4/problems': () => ({ data: [], total: 0 }),
        '/me/badges': () => ({ total: 0, organizations: [], contests: [] }),
        '/admin/organization/4': () => ({ ...org, access_code: '', creation_date: '2026-01-01T00:00:00Z', performance_points: 0, can_create_problems: false }),
    };
    get.mockImplementation(async (url: string) => {
        if (url.startsWith('/blogs?')) return { data: { data: [], total: 0 } };
        if (!answers[url]) throw new Error(url);
        return { data: answers[url]() };
    });
});

describe('the settings', () => {
    beforeEach(() => { mockQuery = 'tab=edit'; org.viewer_is_admin = true; });

    it('warns with the list before the organization becomes private', async () => {
        show(<OrganizationManagePage />);
        const box = await screen.findByRole('switch', { name: t.privacy.private });
        expect(box).toHaveAccessibleDescription(t.privacy.privateHint);
        expect(screen.getByRole('switch', { name: t.privacy.paused })).toHaveAccessibleDescription(/2 yêu cầu đang chờ sẽ không còn được nhắc/);
        fireEvent.click(box);
        const dialog = await screen.findByRole('dialog', { name: 'Chuyển Lớp Tin thành nhóm riêng tư?' });
        for (const text of ['1 bài tập', 'Tổng hai số', '1 kỳ thi', 'Thi thử', '1 người ngoài đang thi ảo sẽ bị dừng.', t.privacy.kept]) expect(within(dialog).getByText(text)).toBeInTheDocument();
        expect(patch).not.toHaveBeenCalled();

        // Another problem was made public meanwhile.
        const now = { ...privacy, closing: { ...privacy.closing, problems: [...privacy.closing.problems, { code: 'lop_2', name: 'Bài mới' }], confirm: 'def' } };
        patch.mockRejectedValueOnce(refused(409, { code: 'confirm', state: now }));
        const confirm = within(dialog).getByRole('button', { name: t.privacy.turnOn });
        await waitFor(() => expect(confirm).toBeEnabled());
        fireEvent.click(confirm);
        expect(await within(dialog).findByText('Bài mới')).toBeInTheDocument();
        expect(within(dialog).getByRole('alert')).toHaveTextContent(t.errors.confirm);

        patch.mockImplementation(async () => { privacy = { ...now, is_private: true }; org = { ...org, is_private: true, requests_paused: true }; return { data: privacy }; });
        fireEvent.click(within(dialog).getByRole('button', { name: t.privacy.turnOn }));
        await waitFor(() => expect(screen.queryByRole('dialog')).not.toBeInTheDocument());
        expect(patch.mock.calls).toEqual([['/organization/4/privacy', { is_private: true, confirm: 'abc' }], ['/organization/4/privacy', { is_private: true, confirm: 'def' }]]);
        expect(toast.success).toHaveBeenCalledWith(t.privacy.nowPrivate);

        // What follows from it is locked and not sent; it returns with the setting.
        expect(screen.getByRole('switch', { name: t.privacy.paused })).toBeDisabled();
        expect(screen.getByRole('switch', { name: t.privacy.paused })).toBeChecked();
        await waitFor(() => expect(screen.getByRole('checkbox', { name: t.openForJoining })).toBeDisabled());
        expect(screen.getByRole('checkbox', { name: t.openForJoining })).not.toBeChecked();
        expect(screen.getByRole('checkbox', { name: t.unlistedHide })).toBeChecked();
        patch.mockResolvedValue({ data: {} });
        fireEvent.click(screen.getByRole('button', { name: vi.Common.saveChanges }));
        await waitFor(() => expect(patch).toHaveBeenCalledWith('/organization/4', { name: 'Lớp Tin', short_name: 'LT', about: 'Lớp của cô Hoa', slots: 0 }));
    });

    it('names the contests that hold it up', async () => {
        privacy.blocked = [
            { key: 'thi', name: 'Thi tháng', start_time: '2026-12-30T01:00:00Z', end_time: '2026-12-30T03:00:00Z', running: true },
            { key: 'sau', name: 'Thi sau', start_time: '2026-12-31T01:00:00Z', end_time: '2026-12-31T03:00:00Z', running: false },
        ];
        show(<OrganizationManagePage />);
        fireEvent.click(await screen.findByRole('switch', { name: t.privacy.private }));
        const dialog = await screen.findByRole('dialog', { name: 'Chưa chuyển Lớp Tin thành riêng tư được' });
        expect(within(dialog).getByRole('link', { name: 'Thi tháng' })).toHaveAttribute('href', '/contest/thi');
        expect(within(dialog).getByText(/^Đang diễn ra, kết thúc .*30/)).toBeInTheDocument();
        expect(within(dialog).getByText(/^Bắt đầu .*31.*, kết thúc .*31/)).toBeInTheDocument();
        expect(within(dialog).queryByRole('button', { name: t.privacy.turnOn })).not.toBeInTheDocument();
    });

    it('says what turning it off opens, and then has the earlier values', async () => {
        org = { ...org, is_private: true, requests_paused: true };
        privacy = { ...privacy, is_private: true, reopening: { problems: 3, contests: 1 } };
        show(<OrganizationManagePage />);
        mockConfirm.mockResolvedValueOnce(false);
        fireEvent.click(await screen.findByRole('switch', { name: t.privacy.private }));
        await waitFor(() => expect(mockConfirm).toHaveBeenCalledWith(expect.stringContaining('3 bài tập, 1 kỳ thi công khai trở lại'), expect.anything()));
        expect(patch).not.toHaveBeenCalled();
        patch.mockImplementation(async () => { privacy = { ...privacy, is_private: false }; org = { ...org, is_private: false, requests_paused: false, is_open: true, is_unlisted: false }; return { data: privacy }; });
        fireEvent.click(screen.getByRole('switch', { name: t.privacy.private }));
        await waitFor(() => expect(screen.getByRole('checkbox', { name: t.openForJoining })).toBeChecked());
        expect(screen.getByRole('checkbox', { name: t.unlistedHide })).not.toBeChecked();
        expect(patch).toHaveBeenCalledWith('/organization/4/privacy', { is_private: false });
    });

    it('pauses requests at once, and says so above the list', async () => {
        patch.mockImplementation(async () => { privacy = { ...privacy, requests_paused: true }; org = { ...org, requests_paused: true }; return { data: privacy }; });
        const { unmount } = show(<OrganizationManagePage />);
        const box = await screen.findByRole('switch', { name: t.privacy.paused });
        fireEvent.click(box);
        await waitFor(() => expect(box).toBeChecked());
        expect(patch).toHaveBeenCalledWith('/organization/4/privacy', { requests_paused: true });
        expect(box).toHaveAccessibleDescription(/2 yêu cầu đang chờ không được nhắc nữa/);
        unmount();
        mockQuery = 'tab=requests';
        show(<OrganizationManagePage />);
        expect(await screen.findByText(/Tổ chức đang không nhận yêu cầu tham gia, nên các yêu cầu đang chờ/)).toBeInTheDocument();
        expect(screen.queryByLabelText(t.inviteTitle)).not.toBeInTheDocument();
        expect(screen.getByText(t.privacy.inviteByName)).toBeInTheDocument();
    });

    it('is there for site staff, who cannot change what follows from it', async () => {
        org = { ...org, is_private: true, requests_paused: true };
        privacy = { ...privacy, is_private: true };
        mockUser = { username: 'admin', permissions: [], can_organization_admin: true };
        show(<OrganizationEditModal organizationId={4} onClose={jest.fn()} />);
        expect(await screen.findByRole('switch', { name: t.privacy.private })).toBeChecked();
        expect(screen.getByRole('checkbox', { name: vi.Admin.organizations.openLabel })).toBeDisabled();
        expect(screen.getByRole('checkbox', { name: vi.Admin.organizations.unlistedLabel })).toBeDisabled();
    });
});

describe('the page', () => {
    it('shows an invited person the introduction only', async () => {
        org = { ...org, is_private: true, requests_paused: true, viewer_introduction: true, viewer_invitation: { id: 1, invited_by: 'co_hoa', sent_at: '2026-12-29T00:00:00Z', expires_at: '2027-01-20T00:00:00Z', state: 'waiting' } };
        mockQuery = 'tab=problems';
        await showPage();
        expect(await screen.findByRole('heading', { name: 'Lớp Tin' })).toBeInTheDocument();
        expect(screen.getByText('Lớp của cô Hoa')).toBeInTheDocument();
        expect(screen.getByText(/^12 thành viên/)).toBeInTheDocument();
        expect(screen.queryByRole('button', { name: t.problems })).not.toBeInTheDocument();
        expect(get).not.toHaveBeenCalledWith('/organization/4/problems', expect.anything());
        (api.post as jest.Mock).mockResolvedValue({ data: {} });
        fireEvent.click(screen.getByRole('button', { name: t.invitation.decline }));
        await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/organizations'));
    });

    it.each([[true], [false]])('offers no way to ask while requests are paused (signed in: %s)', async signedIn => {
        if (!signedIn) mockUser = null;
        org = { ...org, requests_paused: true, is_open: true };
        await showPage();
        expect(await screen.findByText(t.pausedNotice)).toBeInTheDocument();
        for (const name of [t.joinOrganization, t.requestJoin]) expect(screen.queryByRole('button', { name })).not.toBeInTheDocument();
        expect(screen.queryByRole('link', { name: t.signInToJoin })).not.toBeInTheDocument();
        expect(screen.getByText(t.statePaused)).toBeInTheDocument();
    });

    it('still shows a request from before, which can be withdrawn', async () => {
        org = { ...org, requests_paused: true, is_open: true, viewer_request: { id: 3, user_id: 1, username: 'thay', time: '2026-12-29T00:00:00Z', reason: 'x', state: 'P' } as OrganizationDetail['viewer_request'] };
        await showPage();
        expect(await screen.findByRole('button', { name: t.withdrawRequest })).toBeInTheDocument();
        expect(screen.queryByText(t.pausedNotice)).not.toBeInTheDocument();
    });

    it.each(['/organization/4', '/organization/4/problems'])('is gone for a removed member once %s answers 404', async path => {
        org = { ...org, is_private: true, requests_paused: true, viewer_is_member: true };
        mockQuery = 'tab=problems';
        await showPage();
        expect(await screen.findByText(t.privacy.badge)).toBeInTheDocument();
        answers[path] = () => { throw refused(404); };
        await act(async () => { await client.invalidateQueries({ queryKey: [path.endsWith('problems') ? 'organization-problems' : 'organization'] }); });
        expect(await screen.findByText(t.notFound)).toBeInTheDocument();
        expect(screen.queryByText('Lớp Tin')).not.toBeInTheDocument();
    });

    it('tells a member that leaving is for good unless invited, and leads away', async () => {
        org = { ...org, is_private: true, requests_paused: true, viewer_is_member: true };
        await showPage();
        (api.post as jest.Mock).mockResolvedValue({ data: {} });
        fireEvent.click(await screen.findByRole('button', { name: t.leave }));
        await waitFor(() => expect(mockPush).toHaveBeenCalledWith('/organizations'));
        expect(mockConfirm).toHaveBeenCalledWith(t.leaveConfirmPaused.replace('{name}', 'Lớp Tin'), expect.anything());
    });
});

it('names an organization that became private among the own requests, without a link', async () => {
    const join = (id: number, name: string, reachable: boolean) => ({ organization: { id, name, slug: 'x', reachable }, sent_at: '2026-12-29T00:00:00Z' });
    answers['/me/organizations/pending'] = () => ({ invitations: [], requests: [], earlier: [], join_requests: [join(4, 'Lớp Tin', false), join(5, 'Đội tuyển', true)] });
    show(<PendingOrganizations />);
    expect(await screen.findByText('Lớp Tin')).toBeInTheDocument();
    expect(screen.queryByRole('link', { name: 'Lớp Tin' })).not.toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Đội tuyển' })).toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: t.withdrawRequest })).toHaveLength(2);
});
