import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { UserEditorModal } from '@/components/admin/UserEditorModal';
import { adminUserApi, adminGroupsApi, adminLanguageApi } from '@/lib/adminApi';
import type { AdminUserDetail } from '@/types';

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
jest.mock('@/lib/adminApi', () => ({
    adminUserApi: { detail: jest.fn(), setSecurity: jest.fn(), update: jest.fn(), setPassword: jest.fn() },
    adminGroupsApi: { list: jest.fn() },
    adminLanguageApi: { list: jest.fn() },
    adminErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn(), put: jest.fn() } }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const userApi = adminUserApi as jest.Mocked<typeof adminUserApi>;

const detail: AdminUserDetail = {
    id: 7,
    username: 'alice',
    email: 'alice@example.com',
    first_name: 'Alice',
    last_name: 'A',
    display_name: '',
    about: '',
    timezone: 'UTC',
    language_id: 3,
    ace_theme: 'auto',
    site_theme: 'auto',
    notes: '',
    user_script: '',
    username_display_override: '',
    points: 10,
    performance_points: 10,
    contribution_points: 0,
    rating: null,
    problem_count: 1,
    display_rank: 'user',
    is_staff: false,
    is_super_user: false,
    is_superuser: false,
    is_active: true,
    is_unlisted: false,
    mute: false,
    is_muted: false,
    ban_reason: null,
    is_totp_enabled: true,
    is_webauthn_enabled: true,
    webauthn_credential_count: 2,
    groups: [],
    group_ids: [],
    permissions: [],
    permission_ids: [],
    organizations: [],
    last_access: '2026-01-01T00:00:00Z',
    last_login: null,
    date_joined: '2025-01-01T00:00:00Z',
};

function renderModal() {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    return render(
        <QueryClientProvider client={qc}>
            <UserEditorModal userId={7} viewer={{ username: 'admin', isSuperuser: true }} onClose={jest.fn()} />
        </QueryClientProvider>,
    );
}

async function openSecurityTab() {
    fireEvent.click(await screen.findByRole('tab', { name: 'Security' }));
    return screen.findAllByRole('button', { name: 'Disable' });
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
    userApi.detail.mockResolvedValue({ data: detail } as any);
    (adminGroupsApi.list as jest.Mock).mockResolvedValue({ data: { data: [] } });
    (adminLanguageApi.list as jest.Mock).mockResolvedValue({ data: { data: [] } });
    userApi.setSecurity.mockResolvedValue({ data: { success: true } } as any);
});

describe('UserEditorModal security rows', () => {
    it('asks before disabling TOTP, naming the user, and sends nothing when cancelled', async () => {
        renderModal();
        const [totpDisable] = await openSecurityTab();

        fireEvent.click(totpDisable);
        await waitFor(() => expect(mockConfirm).toHaveBeenCalled());
        expect(mockConfirm).toHaveBeenCalledWith(
            expect.stringContaining('alice'),
            { variant: 'danger' },
        );
        expect(mockConfirm.mock.calls[0][0]).toMatch(/TOTP/);
        expect(userApi.setSecurity).not.toHaveBeenCalled();
    });

    it('disables TOTP once when the confirm is accepted', async () => {
        mockConfirm.mockResolvedValue(true);
        renderModal();
        const [totpDisable] = await openSecurityTab();

        fireEvent.click(totpDisable);
        await waitFor(() => expect(userApi.setSecurity).toHaveBeenCalledTimes(1));
        expect(userApi.setSecurity).toHaveBeenCalledWith(7, { totp_enabled: false });
    });

    it('asks before removing WebAuthn keys and sends nothing when cancelled', async () => {
        renderModal();
        const [, webauthnDisable] = await openSecurityTab();

        fireEvent.click(webauthnDisable);
        await waitFor(() => expect(mockConfirm).toHaveBeenCalled());
        expect(mockConfirm.mock.calls[0][0]).toContain('alice');
        expect(mockConfirm.mock.calls[0][0]).toMatch(/WebAuthn/);
        expect(userApi.setSecurity).not.toHaveBeenCalled();
    });

    it('removes WebAuthn keys once when the confirm is accepted', async () => {
        mockConfirm.mockResolvedValue(true);
        renderModal();
        const [, webauthnDisable] = await openSecurityTab();

        fireEvent.click(webauthnDisable);
        await waitFor(() => expect(userApi.setSecurity).toHaveBeenCalledTimes(1));
        expect(userApi.setSecurity).toHaveBeenCalledWith(7, { webauthn_enabled: false });
    });
});