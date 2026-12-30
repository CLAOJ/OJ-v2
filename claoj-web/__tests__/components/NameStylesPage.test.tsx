import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import NameStylesPage from '@/app/[locale]/admin/name-styles/page';
import api from '@/lib/api';
import { adminGroupsApi } from '@/lib/adminApi';

jest.mock('next-intl', () => {
    // eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON, loaded lazily inside the mock factory
    const messages = require('../../src/i18n/en.json');
    const get = (path: string) => path.split('.').reduce((n: any, k) => n?.[k], messages);
    return {
        useLocale: () => 'en',
        useTranslations: (ns: string) => (key: string, values: Record<string, unknown> = {}) =>
            String(get(`${ns}.${key}`) ?? `${ns}.${key}`)
                .replace(/\{(\w+), plural.*\}\}/g, (_, k) => `${values[k]} people`).replace(/\{(\w+)\}/g, (_, k) => String(values[k])),
    };
});
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), put: jest.fn() }, apiErrorMessage: (_e: unknown, f: string) => f }));
jest.mock('@/lib/adminApi', () => ({ adminGroupsApi: { list: jest.fn(), setStyleGroups: jest.fn() }, adminUserApi: {} }));
jest.mock('@/hooks/useLeaveGuard', () => ({ useLeaveGuard: jest.fn() }));
let mockSuperuser = true;
let mockPerms: string[] = [];
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { is_admin: mockSuperuser, is_superuser: mockSuperuser, permissions: mockPerms } }) }));
const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
const look = { color: '', bold: true, strike: false, prefix: '' };
const mockData = {
    styles: { admin: look, banned: look, restricted: look, staff: look, teacher: look },
    users: { ann: 'staff', ben: 'staff' }, ratings: {}, version: 'v1',
};
jest.mock('@/components/providers/NameStyles', () => ({ useNameStyles: () => ({ data: mockData, isFetchedAfterMount: true, refetch: jest.fn() }) }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const put = api.put as jest.Mock;
const setGroups = adminGroupsApi.setStyleGroups as jest.Mock;
const group = (id: number, name: string, name_style: string) => ({ id, name, name_style, user_count: 1, permission_count: 1, needs_admin: false });

const open = async () => {
    render(<QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}><NameStylesPage /></QueryClientProvider>);
    if (mockSuperuser) await screen.findAllByLabelText('Belongs to groups');
};
const row = (key: string) => within(screen.getByText(key, { selector: 'code' }).closest('li')!);
const save = () => fireEvent.click(screen.getByRole('button', { name: 'Save' }));

beforeEach(() => {
    jest.clearAllMocks();
    mockSuperuser = true;
    mockConfirm.mockResolvedValue(true);
    mockPerms = [];
    put.mockResolvedValue({ data: { version: 'v2' } });
    setGroups.mockResolvedValue({});
    (adminGroupsApi.list as jest.Mock).mockResolvedValue({ data: { data: [group(1, 'Mods', 'staff'), group(2, 'Setters', '')] } });
});

it('protects built-in styles and gives them no groups', async () => {
    await open();
    for (const key of ['admin', 'banned', 'restricted']) {
        expect(row(key).queryByRole('button', { name: /Remove/ })).toBeNull();
        expect(row(key).queryByRole('combobox')).toBeNull();
    }
    expect(row('staff').getByRole('combobox')).toBeInTheDocument();
});

it('asks before it removes a style, and keeps the draft when the answer is no', async () => {
    mockConfirm.mockResolvedValueOnce(false);
    await open();
    fireEvent.click(row('staff').getAllByRole('button').find(b => b.getAttribute('aria-label')?.includes('staff'))!);
    expect(screen.queryByText('staff', { selector: 'code' })).toBeNull();
    save();
    await waitFor(() => expect(mockConfirm).toHaveBeenCalledWith(expect.stringMatching(/staff.*2|2.*staff/), expect.anything()));
    expect(put).not.toHaveBeenCalled();
    save();
    await waitFor(() => expect(put).toHaveBeenCalled());
    expect(Object.keys(put.mock.calls[0][1]).sort()).toEqual(['admin', 'banned', 'restricted', 'teacher']);
});

it('refuses a built-in style without any mark', async () => {
    await open();
    fireEvent.click(row('banned').getByRole('checkbox', { name: 'Bold' }));
    save();
    expect(await screen.findByRole('alert')).toHaveTextContent('banned');
    expect(put).not.toHaveBeenCalled();
});

it('ties a group at once, and asks before it takes the group from another style', async () => {
    await open();
    fireEvent.change(row('teacher').getByRole('combobox'), { target: { value: '2' } });
    await waitFor(() => expect(setGroups).toHaveBeenCalledWith('teacher', [2]));
    expect(mockConfirm).not.toHaveBeenCalled();

    mockConfirm.mockResolvedValueOnce(false);
    fireEvent.change(row('teacher').getByRole('combobox'), { target: { value: '1' } });
    await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
    expect(setGroups).toHaveBeenCalledTimes(1);
});

it('names the people who would lose the style, and goes on only after a yes', async () => {
    setGroups.mockRejectedValueOnce({ response: { status: 409, data: { code: 'style_in_use', count: 1, usernames: ['cat'] } } });
    await open();
    fireEvent.change(row('teacher').getByRole('combobox'), { target: { value: '2' } });
    await waitFor(() => expect(mockConfirm).toHaveBeenCalledWith(expect.stringContaining('cat')));
    await waitFor(() => expect(setGroups).toHaveBeenLastCalledWith('teacher', [2], true));
});

it('asks before it overwrites styles that somebody else changed', async () => {
    put.mockRejectedValueOnce({ response: { status: 409, data: { code: 'changed' } } });
    await open();
    fireEvent.click(row('staff').getByRole('checkbox', { name: 'Italic' }));
    save();
    await waitFor(() => expect(put).toHaveBeenCalledTimes(2));
    expect(put.mock.calls.map(c => c[2].params.version)).toEqual(['v1', undefined]);
    // The next save starts from the new version.
    await waitFor(() => expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled());
    fireEvent.click(row('staff').getByRole('checkbox', { name: 'Italic' }));
    save();
    await waitFor(() => expect(put.mock.calls[2][2].params.version).toBe('v2'));
});

it('offers no change to somebody who may not make any', async () => {
    mockSuperuser = false;
    await open();
    expect(row('staff').getByRole('checkbox', { name: 'Bold' })).toBeDisabled();
    expect(screen.queryByRole('button')).toBeNull();
});

it('shows staff the looks without the groups', async () => {
    mockSuperuser = false;
    mockPerms = ['judge.change_miscconfig'];
    await open();
    expect(row('staff').getByRole('checkbox', { name: 'Bold' })).toBeEnabled();
    expect(row('staff').queryByRole('combobox')).toBeNull();
    expect(adminGroupsApi.list).not.toHaveBeenCalled();
});
