import { act, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import LicenseAdminPage from '@/app/[locale]/admin/licenses/page';
import { adminLicenseApi } from '@/lib/adminApi';

// Resolve keys from the real en.json, so the assertions check the words staff see.
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: () => ({ user: { is_superuser: true } }) }));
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
    adminLicenseApi: { list: jest.fn(), detail: jest.fn(), create: jest.fn(), update: jest.fn(), delete: jest.fn() },
    adminMediaApi: { upload: jest.fn() },
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

// The real hook needs 300 ms of quiet typing before a search fires. This test
// drives two searches by hand, so the debounce is a pass-through and each change
// sends exactly one request; the responses are then resolved out of order below.
jest.mock('@/hooks/useDebounce', () => ({ useDebounce: (value: unknown) => value }));

const licenseApi = adminLicenseApi as unknown as { list: jest.Mock };

/** Every request parks here until the test resolves it, so arrival order is the test's choice. */
let pending: Array<{ resolve: (response: unknown) => void }> = [];

async function resolveRequest(index: number, rows: unknown[], total: number) {
    await act(async () => {
        pending[index].resolve({ data: { data: rows, total } });
    });
}

beforeEach(() => {
    jest.clearAllMocks();
    pending = [];
    licenseApi.list.mockImplementation(
        () =>
            new Promise((resolve) => {
                pending.push({ resolve });
            }),
    );
});

describe('admin license search', () => {
    it('shows the newest search results when the older response lands last', async () => {
        render(<LicenseAdminPage />);

        // The mount load (no search) is request #1; settle it so the table is not left loading.
        expect(licenseApi.list).toHaveBeenCalledTimes(1);
        expect(licenseApi.list).toHaveBeenCalledWith(1, 20, undefined);
        await resolveRequest(0, [], 0);

        const search = screen.getByLabelText('Search licenses...');
        await userEvent.type(search, 'a');
        await userEvent.type(search, 'b');

        // 'a' was sent before 'ab'; both answers are still outstanding.
        expect(licenseApi.list).toHaveBeenCalledTimes(3);
        expect(licenseApi.list).toHaveBeenCalledWith(1, 20, 'a');
        expect(licenseApi.list).toHaveBeenCalledWith(1, 20, 'ab');

        // The newer search answers first...
        await resolveRequest(2, [{ id: 2, key: 'MIT', name: 'MIT License', display: 'Permissive', link: '' }], 1);
        await waitFor(() => expect(screen.getByText('MIT License')).toBeInTheDocument());

        // ...then the older one arrives late and must not overwrite it.
        await resolveRequest(1, [{ id: 1, key: 'GPL-3.0', name: 'GNU GPL v3', display: 'Copyleft', link: '' }], 40);

        expect(screen.getByText('MIT License')).toBeInTheDocument();
        expect(screen.queryByText('GNU GPL v3')).not.toBeInTheDocument();
        // The stale response must not drag the total back either.
        expect(screen.getByText('Showing 1 to 1 of 1')).toBeInTheDocument();
        expect(screen.queryByText('Showing 1 to 20 of 40')).not.toBeInTheDocument();
    });
});