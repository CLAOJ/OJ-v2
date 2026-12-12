import { createElement } from 'react';
import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import OrganizationEditModal from '@/components/admin/OrganizationEditModal';
import { adminOrganizationApi } from '@/lib/adminApi';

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
jest.mock('@/navigation', () => ({ Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children) }));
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
    adminOrganizationApi: {
        get: jest.fn(),
        create: jest.fn(),
        update: jest.fn(),
        recalculate: jest.fn(),
        delete: jest.fn(),
    },
    adminErrorMessage: (_err: unknown, fallback: string) => fallback,
}));
jest.mock('@/lib/adminSearch', () => ({ searchUsers: jest.fn(async () => []) }));
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({ user: { can_organization_admin: true } }),
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

const mockConfirm = jest.fn();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));

const orgApi = adminOrganizationApi as jest.Mocked<typeof adminOrganizationApi>;

const detail = {
    id: 4,
    name: 'Free Contest',
    slug: 'free-contest',
    short_name: 'FC',
    about: '',
    is_open: true,
    is_unlisted: false,
    slots: 10,
    access_code: '',
    logo_override_image: '',
    admins: [{ id: 9, username: 'admin' }],
    member_count: 12,
    performance_points: 100,
    creation_date: '2025-01-01T00:00:00Z',
};

function renderModal(organizationId: number | null, onClose = jest.fn()) {
    const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
        <QueryClientProvider client={qc}>
            <OrganizationEditModal organizationId={organizationId} onClose={onClose} />
        </QueryClientProvider>,
    );
    return onClose;
}

beforeEach(() => {
    jest.clearAllMocks();
    mockConfirm.mockResolvedValue(false);
    orgApi.get.mockResolvedValue({ data: detail } as any);
});

describe('organization edit modal is a real dialog', () => {
    it('opens the create form as a named dialog and closes on Escape', async () => {
        const onClose = renderModal(null);

        await screen.findByRole('dialog', { name: 'Create Organization' });
        expect(screen.getByLabelText('Name')).toHaveValue('');

        fireEvent.keyDown(document, { key: 'Escape' });

        // The caller owns `open`: closing only asks it to unmount the modal.
        await waitFor(() => expect(onClose).toHaveBeenCalled());
    });

    it('keeps a header with a close button while the edit form loads', async () => {
        orgApi.get.mockReturnValue(new Promise(() => {}) as any);
        const onClose = renderModal(4);

        await screen.findByRole('dialog', { name: 'Edit Organization' });
        expect(screen.getByRole('status')).toHaveTextContent('Loading');

        fireEvent.click(screen.getByRole('button', { name: 'Close' }));

        expect(onClose).toHaveBeenCalled();
    });

    it('keeps the header and the load error in the dialog when the detail request fails', async () => {
        orgApi.get.mockRejectedValue(new Error('boom'));
        const onClose = renderModal(4);

        await screen.findByRole('dialog', { name: 'Edit Organization' });
        expect(await screen.findByRole('alert')).toHaveTextContent('Could not load the organization.');
        expect(screen.getByRole('button', { name: 'Close' })).toBeInTheDocument();

        fireEvent.keyDown(document, { key: 'Escape' });

        await waitFor(() => expect(onClose).toHaveBeenCalled());
    });

    it('loads the detail into the form fields when editing', async () => {
        renderModal(4);

        await screen.findByRole('dialog', { name: 'Edit Organization' });
        expect(await screen.findByLabelText('Short Name')).toHaveValue('FC');
        expect(orgApi.get).toHaveBeenCalledWith(4);
    });

    it('asks before discarding a typed name when Escape closes the form', async () => {
        // "Keep editing": the draft must survive the Escape.
        mockConfirm.mockResolvedValue(false);
        const onClose = renderModal(4);

        const name = await screen.findByLabelText('Name');
        await waitFor(() => expect(name).toHaveValue('Free Contest'));
        fireEvent.change(name, { target: { value: 'Free Contest 2' } });

        fireEvent.keyDown(document, { key: 'Escape' });

        await waitFor(() => expect(mockConfirm).toHaveBeenCalledTimes(1));
        expect(onClose).not.toHaveBeenCalled();
        expect(screen.getByRole('dialog', { name: 'Edit Organization' })).toBeInTheDocument();
        expect(screen.getByLabelText('Name')).toHaveValue('Free Contest 2');
    });
});