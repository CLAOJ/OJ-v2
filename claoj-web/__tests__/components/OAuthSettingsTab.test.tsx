/**
 * Settings → connected accounts: what is linked, connecting what is not, and
 * the one refusal that needs its own explanation (the last way to sign in).
 */
import { screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, it, expect, beforeEach, jest } from '@jest/globals';
import { renderWithProviders } from '../test-utils';

// jest.Mock from @jest/globals defaults to UnknownFunction, whose arguments are `unknown`.
type AnyMock = jest.Mock<(...args: any[]) => any>;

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

jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), post: jest.fn(), delete: jest.fn() },
}));

const providers: string[] = [];
jest.mock('@/hooks/useOAuthProviders', () => ({
    useOAuthProviders: () => providers,
}));

const mockConfirm = jest.fn<(...args: any[]) => Promise<boolean>>();
jest.mock('@/components/providers/ConfirmProvider', () => ({ useConfirm: () => mockConfirm }));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

import api from '@/lib/api';
import { toast } from 'sonner';
import OAuthSettingsTab from '@/components/settings/OAuthSettingsTab';

const get = api.get as unknown as AnyMock;
const del = api.delete as unknown as AnyMock;
const toastSuccess = toast.success as unknown as AnyMock;

// eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON fixture for the expected copy
const en = require('../../src/i18n/en.json') as {
    Settings: Record<string, string>;
};

function failure(status: number, data: Record<string, unknown>) {
    return { response: { status, data } };
}

beforeEach(() => {
    jest.clearAllMocks();
    providers.length = 0;
    mockConfirm.mockResolvedValue(true);
    get.mockResolvedValue({
        data: { links: [{ provider: 'google', email: 'alice@gmail.com', created_at: '2026-01-01T00:00:00Z' }] },
    });
    del.mockResolvedValue({ status: 204, data: null });
});

describe('OAuthSettingsTab', () => {
    it('shows a connected provider and offers the unlinked one', async () => {
        providers.push('google', 'discord');

        renderWithProviders(<OAuthSettingsTab />);

        expect(await screen.findByText('alice@gmail.com')).toBeInTheDocument();
        expect(screen.getByText(en.Settings.connected)).toBeInTheDocument();
        // Discord is enabled but not linked, so it must offer Connect, not Unlink.
        expect(screen.getByRole('button', { name: en.Settings.connect })).toBeInTheDocument();
        expect(screen.getByRole('button', { name: en.Settings.unlink })).toBeInTheDocument();
        // GitHub is neither enabled nor linked.
        expect(screen.queryByText('GitHub')).toBeNull();
    });

    it('unlinks after the confirmation is accepted', async () => {
        providers.push('google');

        renderWithProviders(<OAuthSettingsTab />);

        fireEvent.click(await screen.findByRole('button', { name: en.Settings.unlink }));

        await waitFor(() => expect(del).toHaveBeenCalledWith('/auth/oauth/links/google'));
        expect(mockConfirm).toHaveBeenCalled();
        // Literal, not en.Settings.unlinkSuccess: the value once shipped as the
        // key itself, and comparing against the same JSON would not notice.
        await waitFor(() => expect(toastSuccess).toHaveBeenCalledWith('Unlinked Google.'));
    });

    it('does not unlink when the confirmation is dismissed', async () => {
        providers.push('google');
        mockConfirm.mockResolvedValue(false);

        renderWithProviders(<OAuthSettingsTab />);

        fireEvent.click(await screen.findByRole('button', { name: en.Settings.unlink }));

        await waitFor(() => expect(mockConfirm).toHaveBeenCalled());
        expect(del).not.toHaveBeenCalled();
    });

    it('explains that the last sign-in method cannot be removed', async () => {
        providers.push('google');
        del.mockRejectedValue(failure(409, { error: 'last_login_method' }));

        renderWithProviders(<OAuthSettingsTab />);

        fireEvent.click(await screen.findByRole('button', { name: en.Settings.unlink }));

        expect(await screen.findByText(en.Settings.unlinkLastLoginMethod)).toBeInTheDocument();
    });

    it('renders nothing for providers that are neither enabled nor linked', async () => {
        get.mockResolvedValue({ data: { links: [] } });

        renderWithProviders(<OAuthSettingsTab />);

        // The account query settles before the empty state can render, so wait
        // for it instead of asserting on the loading frame.
        await waitFor(() => expect(get).toHaveBeenCalledWith('/auth/oauth/links'));
        expect(screen.queryByRole('button', { name: en.Settings.connect })).toBeNull();
        expect(await screen.findByText(en.Settings.noConnectedAccounts)).toBeInTheDocument();
    });
});