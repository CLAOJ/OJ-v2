import { createElement } from 'react';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import GroupsPage from '@/app/[locale]/admin/groups/page';
import UsersPage from '@/app/[locale]/admin/users/page';
import { UserEditorModal } from '@/components/admin/UserEditorModal';
import { toast } from 'sonner';
import en from '@/i18n/en.json';
import { adminGroupsApi, adminUserApi, adminLanguageApi } from '@/lib/adminApi';

jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/en.json');
    const get = (path: string) => path.split('.').reduce((n: any, k) => n?.[k], messages);
    return {
        useLocale: () => 'en',
        useTranslations: (ns: string) => {
            const t = (key: string, values: Record<string, unknown> = {}) =>
                String(get(`${ns}.${key}`) ?? `${ns}.${key}`).replace(/\{(\w+)\}/g, (_, k) => String(values[k]));
            return Object.assign(t, { rich: t, has: (key: string) => get(`${ns}.${key}`) !== undefined });
        },
    };
});
jest.mock('framer-motion', () => {
    const plain = (tag: string) => {
        const Plain = ({ children, className, role, id, 'aria-labelledby': labelledby }: any) =>
            createElement(tag, { className, role, id, 'aria-labelledby': labelledby }, children);
        return Plain;
    };
    return {
        motion: { div: plain('div') }, Reorder: { Group: plain('ul'), Item: plain('li') },
        AnimatePresence: ({ children }: any) => children,
        useReducedMotion: () => true, useDragControls: () => ({ start: jest.fn() }),
    };
});
jest.mock('@/lib/adminApi', () => {
    const fns = (...names: string[]) => Object.fromEntries(names.map(n => [n, jest.fn()]));
    return {
        adminUserApi: fns('list', 'detail', 'update', 'saveAccess'),
        adminGroupsApi: fns('list', 'detail', 'permissions', 'members', 'create', 'update', 'delete', 'deletion', 'reorder', 'fitAccess', 'addMember', 'removeMember'),
        adminLanguageApi: fns('list'),
        adminErrorMessage: (_e: unknown, fallback: string) => fallback,
    };
});
let mockViewer: object;
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: mockViewer }) }));
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
const look = { color: '', bold: true, strike: false, prefix: '' };
jest.mock('@/components/providers/NameStyles', () => ({
    useNameStyles: () => ({ data: { styles: { admin: look, banned: look, restricted: look, staff: look, free: look }, users: {} } }),
}));
jest.mock('@/navigation', () => ({ Link: ({ children, href }: any) => <a href={href}>{children}</a>, useRouter: () => ({}) }));
let mockFilters: Record<string, string> = {};
const mockSetFilters = jest.fn();
jest.mock('@/hooks/useListParams', () => ({
    useListParams: () => ({ page: 1, filters: mockFilters, setFilters: mockSetFilters, setPage: jest.fn() }),
}));
const mockSearch = jest.fn();
jest.mock('@/lib/adminSearch', () => ({ searchUsers: (term: string) => mockSearch(term) }));
jest.mock('@/hooks/useDebounce', () => ({ useDebounce: (v: unknown) => v }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn(), warning: jest.fn() } }));

const groupsApi = adminGroupsApi as unknown as Record<string, jest.Mock>;
const usersApi = adminUserApi as unknown as Record<string, jest.Mock>;

const perm = (id: number, codename: string, object: string, level: number, needs_admin = false) =>
    ({ id, codename: `judge.${codename}`, name: codename, app_label: 'judge', model: 'x', object, level, danger: false, needs_admin });
const permissions = {
    objects: [{ key: 'problems', area: 'content', levels: ['own', 'all'] }, { key: 'tickets', area: 'community', levels: ['view'] }],
    data: [perm(1, 'add_problem', 'problems', 1), perm(2, 'edit_all_problem', 'problems', 2), perm(3, 'delete_problem', 'problems', 0, true),
        perm(4, 'view_ticket', 'tickets', 1, true)],
};
const groups = [
    { id: 1, name: 'Mods', user_count: 1, permission_count: 1, name_style: 'staff', needs_admin: true },
    { id: 2, name: 'Setters', user_count: 0, permission_count: 1, name_style: '', needs_admin: false },
];
const groupDetail = {
    id: 2, name: 'Setters', permission_ids: [1, 99], users: [{ id: 107, username: 'alice' }], name_style: '', needs_admin: false,
    version: 'v1', missing_access: 0, extra_access: 0,
};
const alice = {
    id: 107, username: 'alice', email: 'a@example.com', is_active: true, is_staff: false, is_superuser: false, mute: false, is_unlisted: false,
    group_ids: [], permission_ids: [], groups: [], permissions: [], display_rank: 'user', name_style: 'user', name_style_locked: '',
    name_style_options: ['free'], access_version: 'v1', rating: null, webauthn_credential_count: 0,
};
const conflict = (data: object) => ({ response: { status: 409, data } });

const messages = en.Admin.users.accessFilters;
const newClient = () => new QueryClient({ defaultOptions: { queries: { retry: false, staleTime: 300_000 } } });
const show = (page: React.ReactNode, client = newClient()) => render(<QueryClientProvider client={client}>{page}</QueryClientProvider>);

beforeEach(() => {
    jest.clearAllMocks();
    mockViewer = { username: 'root', is_admin: true, is_superuser: true, permissions: [] };
    mockConfirm.mockResolvedValue(true);
    mockSearch.mockResolvedValue([{ id: 107, label: 'alice' }]);
    groupsApi.list.mockResolvedValue({ data: { data: groups } });
    groupsApi.permissions.mockResolvedValue({ data: permissions });
    groupsApi.detail.mockResolvedValue({ data: groupDetail });
    groupsApi.members.mockResolvedValue({ data: { data: [], total: 0 } });
    groupsApi.create.mockResolvedValue({ data: { id: 5 } });
    for (const name of ['update', 'delete', 'reorder', 'fitAccess', 'addMember', 'removeMember']) groupsApi[name].mockResolvedValue({ data: {} });
    usersApi.list.mockResolvedValue({ data: { data: [], total: 0 } });
    usersApi.detail.mockResolvedValue({ data: alice });
    usersApi.update.mockResolvedValue({});
    usersApi.saveAccess.mockResolvedValue({ data: { version: 'v2' } });
    (adminLanguageApi.list as jest.Mock).mockResolvedValue({ data: { data: [] } });
});

describe('groups on every page', () => {
    const editor = <UserEditorModal userId={107} viewer={{ username: 'root', isSuperuser: true }} onClose={jest.fn()} />;
    const pages: Record<string, [React.ReactNode, () => Promise<unknown>]> = {
        groups: [<GroupsPage key="g" />, () => screen.findByRole('button', { name: 'Setters' })],
        users: [<UsersPage key="u" />, () => screen.findByRole('option', { name: 'Setters' })],
        editor: [editor, async () => { fireEvent.click(await screen.findByRole('tab', { name: 'Groups & Permissions' })); await screen.findByRole('checkbox', { name: 'Setters' }); }],
    };
    const orders = Object.keys(pages).flatMap(a => Object.keys(pages).filter(b => b !== a).map(b => [a, b]));

    it.each(orders)('are there when %s is opened before %s', async (first, second) => {
        const client = newClient();
        const { unmount } = show(pages[first][0], client);
        await pages[first][1]();
        unmount();
        show(pages[second][0], client);
        await pages[second][1]();
        expect(groupsApi.list).toHaveBeenCalledTimes(1);
    });

    it('tells a failed load from an empty list, and tries again', async () => {
        groupsApi.list.mockRejectedValueOnce(new Error('down'));
        show(<GroupsPage />);
        fireEvent.click(within(await screen.findByRole('alert')).getByRole('button'));
        expect(await screen.findByRole('button', { name: 'Setters' })).toBeInTheDocument();
    });
});

describe('members whose access does not fit', () => {
    afterEach(() => { mockFilters = {}; });

    it('are marked, and the filter goes to the server', async () => {
        mockFilters = { access: 'missing' };
        usersApi.list.mockResolvedValue({ data: { data: [{ ...alice, access: 'missing' }, { ...alice, id: 108, username: 'bob', access: '' }], total: 2 } });
        show(<UsersPage />);
        const marked = (await screen.findAllByRole('row')).filter(r => within(r).queryByTitle(messages.missing));
        expect(marked).toHaveLength(1);
        expect(marked[0]).toHaveTextContent('alice');
        expect(usersApi.list.mock.calls[0]).toEqual(expect.arrayContaining([expect.objectContaining({ access: 'missing' })]));
        fireEvent.change(screen.getByDisplayValue(messages.missing), { target: { value: 'extra' } });
        expect(mockSetFilters).toHaveBeenCalledWith({ access: 'extra' });
    });
});

describe('group editor', () => {
    const open = async () => {
        show(<GroupsPage />);
        fireEvent.click(await screen.findByRole('button', { name: 'Setters' }));
        await screen.findByRole('radiogroup', { name: 'Level of Problems' });
    };
    const level = (object: string, name: string) =>
        fireEvent.click(within(screen.getByRole('radiogroup', { name: `Level of ${object}` })).getByRole('radio', { name }));
    const save = () => fireEvent.click(screen.getByRole('button', { name: 'Save' }));

    describe('with a new permission', () => {
        beforeEach(() => {
            groupsApi.permissions.mockResolvedValue({ data: { ...permissions, data: [...permissions.data, perm(5, 'pin_problem', 'problems', 1)] } });
            groupsApi.detail.mockResolvedValue({ data: { ...groupDetail, new_permission_ids: [5] } });
        });
        const own = () => within(screen.getByRole('radiogroup', { name: 'Level of Problems' })).getByRole('radio', { name: 'Own' });
        const mark = () => screen.queryByText('New permission');

        it('says so, keeps the name of the level, and grants it with one tap', async () => {
            await open();
            expect(mark()).toBeInTheDocument();
            expect(own()).toBeChecked();
            fireEvent.click(screen.getByRole('button', { name: 'Grant what is new for Problems' }));
            expect(mark()).toBeNull();
            expect(own()).toBeChecked();
            save();
            await waitFor(() => expect(groupsApi.update).toHaveBeenCalled());
            const data = groupsApi.update.mock.calls[0][1];
            expect([...data.permission_ids].sort()).toEqual([1, 5, 99]);
            expect(data.dismiss_permission_ids).toBeUndefined();
        });

        it('dismisses it with one tap, and the group stays as it is', async () => {
            await open();
            fireEvent.click(screen.getByRole('button', { name: 'Dismiss what is new for Problems' }));
            expect(mark()).toBeNull();
            expect(own()).not.toBeChecked();
            save();
            await waitFor(() => expect(groupsApi.update).toHaveBeenCalledWith(2, { version: 'v1', dismiss_permission_ids: [5] }));
        });

        it('is no question any more at another level', async () => {
            await open();
            level('Problems', 'None');
            expect(mark()).toBeNull();
        });

        it('is offered for one person alone too', async () => {
            usersApi.detail.mockResolvedValue({ data: { ...alice, permission_ids: [1], new_permission_ids: [5] } });
            show(<UserEditorModal userId={107} viewer={{ username: 'root', isSuperuser: true }} onClose={jest.fn()} />);
            fireEvent.click(await screen.findByRole('tab', { name: 'Groups & Permissions' }));
            fireEvent.click(await screen.findByRole('button', { name: 'Dismiss what is new for Problems' }));
            fireEvent.click(screen.getByRole('button', { name: 'Save Changes' }));
            await waitFor(() => expect(usersApi.saveAccess).toHaveBeenCalledWith(107, { version: 'v1', dismiss_permission_ids: [5] }));
        });
    });

    it('shows on the list which groups have something to decide', async () => {
        groupsApi.list.mockResolvedValue({ data: { data: [groups[0], { ...groups[1], new_permissions: 1 }] } });
        show(<GroupsPage />);
        await screen.findByRole('button', { name: 'Setters' });
        expect(screen.getAllByText(/new permission/)).toHaveLength(1);
    });

    it('saves name, style and permissions together and keeps hidden ones', async () => {
        await open();
        level('Problems', 'All');
        fireEvent.change(screen.getByLabelText('Name style'), { target: { value: 'free' } });
        save();
        await waitFor(() => expect(groupsApi.update).toHaveBeenCalled());
        const [id, data] = groupsApi.update.mock.calls[0];
        expect(id).toBe(2);
        expect(data).toMatchObject({ version: 'v1', name_style: 'free' });
        expect([...data.permission_ids].sort()).toEqual([1, 2, 99]);
        expect(groupsApi.fitAccess).not.toHaveBeenCalled();
    });

    it('proposes access for members when the group starts to need the admin area', async () => {
        await open();
        expect(screen.queryByRole('checkbox', { name: /now needs the admin area/ })).toBeNull();
        level('Tickets', 'View');
        expect(screen.getByRole('checkbox', { name: /now needs the admin area/ })).toBeChecked();
        save();
        await waitFor(() => expect(groupsApi.fitAccess).toHaveBeenCalledWith(2, true));
    });

    it('asks before it overwrites, and keeps the input when the answer is no', async () => {
        groupsApi.update.mockRejectedValueOnce(conflict({ code: 'changed' }));
        mockConfirm.mockResolvedValueOnce(false);
        await open();
        level('Problems', 'All');
        save();
        await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
        expect(groupsApi.update).toHaveBeenCalledTimes(1);
        expect(within(screen.getByRole('radiogroup', { name: 'Level of Problems' })).getByRole('radio', { name: 'All' })).toBeChecked();

        groupsApi.update.mockRejectedValueOnce(conflict({ code: 'changed' }));
        await waitFor(() => expect(screen.getByRole('button', { name: 'Save' })).toBeEnabled());
        save();
        await waitFor(() => expect(groupsApi.update).toHaveBeenCalledTimes(3));
        expect(groupsApi.update.mock.calls[2][1].version).toBeUndefined();
    });

    it('starts from a copy of another group', async () => {
        show(<GroupsPage />);
        fireEvent.click(await screen.findByRole('button', { name: 'Create group' }));
        fireEvent.change(await screen.findByLabelText('Start with the permissions of'), { target: { value: '2' } });
        fireEvent.change(screen.getByLabelText('Group name'), { target: { value: 'New' } });
        await waitFor(() => expect(within(screen.getByRole('radiogroup', { name: 'Level of Problems' })).getByRole('radio', { name: 'Own' })).toBeChecked());
        fireEvent.click(screen.getByRole('button', { name: 'Create' }));
        await waitFor(() => expect(groupsApi.create).toHaveBeenCalledWith({ name: 'New', permission_ids: [1, 99] }));
    });

    it('asks about access before somebody joins a group that needs it', async () => {
        groupsApi.detail.mockResolvedValue({ data: { ...groupDetail, id: 1, name: 'Mods', needs_admin: true } });
        show(<GroupsPage />);
        fireEvent.click(await screen.findByRole('button', { name: 'Mods' }));
        fireEvent.change(await screen.findByLabelText('Add member'), { target: { value: 'ali' } });
        fireEvent.click(await screen.findByRole('button', { name: 'alice' }));
        fireEvent.click(await screen.findByRole('button', { name: 'Add and give access' }));
        await waitFor(() => expect(groupsApi.addMember).toHaveBeenCalledWith(1, 107, true));
        expect(groupsApi.addMember).toHaveBeenCalledTimes(1);
    });

    it('shows special permissions only in the opened row, and finds them by name', async () => {
        await open();
        expect(screen.queryByRole('checkbox', { name: /Delete problems/ })).toBeNull();
        fireEvent.change(screen.getByRole('searchbox'), { target: { value: 'delete prob' } });
        fireEvent.click(await screen.findByRole('checkbox', { name: /Delete problems/ }));
        fireEvent.change(screen.getByRole('searchbox'), { target: { value: '' } });
        expect(screen.getByText('Special ones that are on: Delete problems')).toBeInTheDocument();
        // A level leaves it alone.
        level('Problems', 'None');
        expect(screen.getByText('Special ones that are on: Delete problems')).toBeInTheDocument();
    });
});

describe('access tab', () => {
    const openTab = async (isSuperuser = true) => {
        show(<UserEditorModal userId={107} viewer={{ username: 'root', isSuperuser }} onClose={jest.fn()} />);
        fireEvent.click(await screen.findByRole('tab', { name: 'Groups & Permissions' }));
        await screen.findByRole('radio', { name: /Automatic/ });
    };
    /** Ticks or unticks it. */
    const toggleMods = () => fireEvent.click(screen.getByRole('checkbox', { name: 'Mods' }));
    const staff = () => screen.getByRole('switch', { name: 'Admin area access' });
    const save = () => fireEvent.click(screen.getByRole('button', { name: /Save/ }));

    it('switches access on with a group that needs it, says why, and saves both at once', async () => {
        await openTab();
        toggleMods();
        expect(staff()).toBeChecked();
        expect(screen.getByText(/needed for: Mods/)).toBeInTheDocument();
        save();
        await waitFor(() => expect(usersApi.saveAccess).toHaveBeenCalledWith(107, { group_ids: [1], is_staff: true, version: 'v1' }));
        expect(usersApi.update).not.toHaveBeenCalled();
    });

    it('leaves the decision to the superuser and offers one tap to correct', async () => {
        await openTab();
        toggleMods();
        fireEvent.click(staff());
        expect(staff()).not.toBeChecked();
        fireEvent.click(screen.getByRole('button', { name: 'Switch on' }));
        expect(staff()).toBeChecked();
        toggleMods();
        expect(staff()).not.toBeChecked();
    });

    it('locks access on for a superuser, after a confirmation', async () => {
        mockConfirm.mockResolvedValueOnce(false);
        await openTab();
        const role = screen.getByRole('switch', { name: 'Superuser' });
        fireEvent.click(role);
        await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
        expect(role).not.toBeChecked();
        fireEvent.click(role);
        await waitFor(() => expect(role).toBeChecked());
        expect(staff()).toBeChecked();
        expect(staff()).toBeDisabled();
    });

    it('offers the style of a group only with the group, and takes it back', async () => {
        await openTab();
        expect(screen.queryByRole('radio', { name: /^staff/ })).toBeNull();
        expect(screen.queryByRole('radio', { name: /^(banned|admin)/ })).toBeNull();
        toggleMods();
        fireEvent.click(screen.getByRole('radio', { name: /^staff/ }));
        toggleMods();
        expect(screen.getByRole('radio', { name: /Automatic/ })).toBeChecked();
        expect(screen.getByText(/belongs to a group they left/)).toBeInTheDocument();
    });

    it('keeps the input when saving fails', async () => {
        usersApi.saveAccess.mockRejectedValue(conflict({ code: 'last_superuser' }));
        await openTab();
        toggleMods();
        save();
        await waitFor(() => expect(usersApi.saveAccess).toHaveBeenCalled());
        expect(screen.getByRole('checkbox', { name: 'Mods' })).toBeChecked();
        expect(staff()).toBeChecked();
    });

    it('never undoes what somebody else changed meanwhile', async () => {
        const client = newClient();
        show(<UserEditorModal userId={107} viewer={{ username: 'root', isSuperuser: true }} onClose={jest.fn()} />, client);
        fireEvent.click(await screen.findByRole('tab', { name: 'Profile' }));
        // Somebody gives a group, and the detail loads again by itself.
        usersApi.detail.mockResolvedValue({ data: { ...alice, group_ids: [1], is_staff: true, access_version: 'v9' } });
        await act(() => client.refetchQueries({ queryKey: ['admin-user-detail'] }));
        expect(usersApi.detail).toHaveBeenCalledTimes(2);
        fireEvent.change(screen.getByLabelText('Notes'), { target: { value: 'x' } });
        save();
        await waitFor(() => expect(usersApi.update).toHaveBeenCalledWith(107, { notes: 'x' }));
        expect(usersApi.saveAccess).not.toHaveBeenCalled();
    });

    it('asks before it overwrites the rights that somebody else changed', async () => {
        usersApi.saveAccess.mockRejectedValueOnce(conflict({ code: 'changed' })).mockRejectedValueOnce(conflict({ code: 'changed' }));
        mockConfirm.mockResolvedValueOnce(false);
        await openTab();
        toggleMods();
        save();
        await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
        expect(usersApi.saveAccess).toHaveBeenCalledTimes(1);
        await waitFor(() => expect(screen.getByRole('button', { name: /Save/ })).toBeEnabled());
        save();
        await waitFor(() => expect(usersApi.saveAccess).toHaveBeenCalledTimes(3));
        expect(usersApi.saveAccess.mock.calls[2][1].version).toBeUndefined();
    });

    it('says that the rights are saved when the rest fails, and does not send them again', async () => {
        usersApi.update.mockRejectedValueOnce(conflict({}));
        await openTab();
        toggleMods();
        fireEvent.click(screen.getByRole('tab', { name: 'Profile' }));
        fireEvent.change(screen.getByLabelText('Notes'), { target: { value: 'x' } });
        save();
        await waitFor(() => expect(toast.warning).toHaveBeenCalledWith(en.Admin.users.access.onlyAccessSaved));
        await waitFor(() => expect(screen.getByRole('button', { name: /Save/ })).toBeEnabled());
        save();
        await waitFor(() => expect(usersApi.update).toHaveBeenCalledTimes(2));
        expect(usersApi.saveAccess).toHaveBeenCalledTimes(1);
    });

    it('asks before it drops changes', async () => {
        const onClose = jest.fn();
        mockConfirm.mockResolvedValueOnce(false);
        show(<UserEditorModal userId={107} viewer={{ username: 'root', isSuperuser: true }} onClose={onClose} />);
        fireEvent.click(await screen.findByRole('tab', { name: 'Groups & Permissions' }));
        fireEvent.click(await screen.findByRole('checkbox', { name: 'Mods' }));
        fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
        await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
        expect(onClose).not.toHaveBeenCalled();
        toggleMods();
        fireEvent.click(screen.getByRole('button', { name: 'Cancel' }));
        await waitFor(() => expect(onClose).toHaveBeenCalled());
        expect(mockConfirm).toHaveBeenCalledTimes(1);
    });

    it('gives others only the name style, which goes with the profile', async () => {
        await openTab(false);
        expect(screen.queryByRole('switch')).toBeNull();
        fireEvent.click(screen.getByRole('radio', { name: /^free/ }));
        save();
        await waitFor(() => expect(usersApi.update).toHaveBeenCalledWith(107, { display_rank: 'free' }));
        expect(usersApi.saveAccess).not.toHaveBeenCalled();
        expect(groupsApi.list).not.toHaveBeenCalled();
    });

    it('shows a locked style while somebody is banned', async () => {
        usersApi.detail.mockResolvedValue({ data: { ...alice, name_style: 'user', name_style_locked: 'banned' } });
        show(<UserEditorModal userId={107} viewer={{ username: 'root', isSuperuser: true }} onClose={jest.fn()} />);
        fireEvent.click(await screen.findByRole('tab', { name: 'Groups & Permissions' }));
        expect(await screen.findByText(/Shown while they are banned/)).toBeInTheDocument();
        expect(screen.queryByRole('radio')).toBeNull();
    });
});
