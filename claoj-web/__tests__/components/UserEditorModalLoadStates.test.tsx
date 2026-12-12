import { createElement } from 'react';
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
jest.mock('@/lib/adminApi', () => ({
    adminUserApi: { detail: jest.fn(), setSecurity: jest.fn(), update: jest.fn() },
    adminGroupsApi: { list: jest.fn(), permissions: jest.fn() },
    adminLanguageApi: { list: jest.fn() },
    adminErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn(), post: jest.fn() } }));
jest.mock('@/components/providers/NameStyles', () => ({ useNameStyles: () => ({ data: undefined }) }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const userApi = adminUserApi as jest.Mocked<typeof adminUserApi>;

const detail = {
    id: 7,
    username: 'alice',
    email: 'alice@example.com',
    first_name: 'Alice',
    last_name: 'A',
    display_name: '',
    about: '',
    timezone: 'UTC',
    language_id: 0,
    ace_theme: 'auto',
    site_theme: 'auto',
    notes: '',
    user_script: '',
    username_display_override: '',
    points: 0,
    performance_points: 0,
    contribution_points: 0,
    rating: null,
    problem_count: 0,
    display_rank: 'user',
    is_staff: false,
    is_super_user: false,
    is_superuser: false,
    is_active: true,
    is_unlisted: false,
    mute: false,
    is_muted: false,
    ban_reason: null,
    is_totp_enabled: false,
    is_webauthn_enabled: false,
    webauthn_credential_count: 0,
    groups: [],
    group_ids: [],
    permissions: [],
    permission_ids: [],
    organizations: [],
    last_access: null,
    last_login: null,
    date_joined: '2025-01-01T00:00:00Z',
} as unknown as AdminUserDetail;

function renderModal(onClose = jest.fn()) {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
        <QueryClientProvider client={qc}>
            <UserEditorModal userId={7} viewer={{ username: 'admin', isSuperuser: true }} onClose={onClose} />
        </QueryClientProvider>,
    );
    return onClose;
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
    (adminGroupsApi.list as jest.Mock).mockResolvedValue({ data: { data: [] } });
    (adminGroupsApi.permissions as jest.Mock).mockResolvedValue({ data: { data: [] } });
    (adminLanguageApi.list as jest.Mock).mockResolvedValue({ data: { data: [] } });
});

describe('UserEditorModal load states', () => {
    it('keeps the header and its close button while the user loads', async () => {
        userApi.detail.mockReturnValue(new Promise(() => {}) as any);
        const onClose = renderModal();

        await screen.findByRole('dialog', { name: /Edit user/ });
        // The header is pinned above the skeleton, so the modal can always be dismissed.
        fireEvent.click(screen.getByRole('button', { name: 'Close' }));

        expect(onClose).toHaveBeenCalled();
    });

    it('shows the load error with a Retry that refetches, and the form on success', async () => {
        userApi.detail
            .mockRejectedValueOnce(new Error('boom'))
            .mockResolvedValue({ data: detail } as any);
        renderModal();

        await screen.findByRole('dialog', { name: /Edit user/ });
        expect(await screen.findByRole('alert')).toHaveTextContent('Could not load this user. Please try again.');

        fireEvent.click(screen.getByRole('button', { name: 'Retry' }));

        expect(await screen.findByRole('tab', { name: 'Identity' })).toBeInTheDocument();
        await waitFor(() => expect(userApi.detail).toHaveBeenCalledTimes(2));
    });

    it('keeps the tab strip at its desktop height while giving phones 40px', async () => {
        userApi.detail.mockResolvedValue({ data: detail } as any);
        renderModal();

        const tabs = await screen.findAllByRole('tab');
        expect(tabs.length).toBeGreaterThan(0);
        for (const tab of tabs) {
            // Desktop: the original py-2 + text-sm padding is still there, so the
            // strip is as tall as before this task.
            expect(tab.className).toContain('py-2');
            // Phones: a 40px floor on top of that padding.
            expect(tab.className).toContain('max-sm:min-h-10');
            // ...and no unconditional floor, which would grow the desktop strip.
            const classes = tab.className.split(/\s+/);
            expect(classes).not.toContain('min-h-10');
            expect(classes).not.toContain('sm:min-h-0');
        }
    });
});
