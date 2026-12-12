/**
 * The OAuth callback page: it exchanges the provider's `code`/`state` for a
 * session, and every answer the API can give has to end somewhere sensible
 * (redirect, TOTP step, or a translated explanation with a way out).
 */
import { StrictMode, createElement } from 'react';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { describe, it, expect, beforeEach, jest } from '@jest/globals';

// jest.Mock from @jest/globals defaults to UnknownFunction, whose arguments are `unknown`.
type AnyMock = jest.Mock<(...args: any[]) => any>;

// The English copy is what the assertions below look for, so this file reads the
// real messages instead of the key-echoing mock in __tests__/setup.ts.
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

const mockReplace = jest.fn<(href: string) => void>();
jest.mock('@/navigation', () => ({
    Link: ({ href, children, ...rest }: any) => createElement('a', { href, ...rest }, children),
    useRouter: () => ({ push: jest.fn(), replace: mockReplace, prefetch: jest.fn() }),
}));
jest.mock('next/navigation', () => ({ useParams: () => ({ provider: 'discord' }) }));
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: { get: jest.fn(), post: jest.fn(), delete: jest.fn() },
}));

type AuthUser = { id: number; username: string; is_staff: boolean; is_admin: boolean };

const mockRefresh = jest.fn<(...args: any[]) => Promise<AuthUser | null>>();
const mockSeedTotpToken = jest.fn<(token: string | null) => void>();
const mockLoginTotp = jest.fn<(...args: any[]) => Promise<AuthUser>>();
jest.mock('@/components/providers/AuthProvider', () => ({
    useAuth: () => ({
        user: null,
        loading: false,
        refresh: mockRefresh,
        seedTotpToken: mockSeedTotpToken,
        loginTotp: mockLoginTotp,
    }),
}));
jest.mock('sonner', () => ({ toast: { success: jest.fn(), error: jest.fn() } }));

import api from '@/lib/api';
import OAuthCallbackPage from '@/app/[locale]/oauth/callback/[provider]/page';

const post = api.post as unknown as AnyMock;

// eslint-disable-next-line @typescript-eslint/no-require-imports -- JSON fixture for the expected copy
const en = require('../../src/i18n/en.json') as {
    Auth: Record<string, string>;
};

const USER: AuthUser = { id: 7, username: 'alice', is_staff: false, is_admin: false };

function setUrl(search: string) {
    window.history.replaceState({}, '', `/oauth/callback/discord${search}`);
}

function failure(status: number, data: Record<string, unknown>) {
    // Shape of an axios rejection: the page reads response.status/.data.error
    return { response: { status, data } };
}

beforeEach(() => {
    jest.clearAllMocks();
    mockRefresh.mockResolvedValue(USER);
    setUrl('?code=abc&state=st');
});

describe('OAuth callback page', () => {
    it('exchanges the code once, reloads the session and redirects', async () => {
        post.mockResolvedValue({ data: { access_token: 'a', refresh_token: 'r', user: USER } });

        render(<OAuthCallbackPage />);

        await waitFor(() => expect(mockReplace).toHaveBeenCalledWith('/'));
        expect(post).toHaveBeenCalledTimes(1);
        expect(post).toHaveBeenCalledWith('/auth/oauth/discord/callback', { code: 'abc', state: 'st' });
        expect(window.location.search).toBe('');
        expect(mockRefresh).toHaveBeenCalled();
        expect(screen.queryByRole('alert')).toBeNull();
    });

    it('sends staff to the admin area', async () => {
        const staff = { ...USER, is_staff: true };
        post.mockResolvedValue({ data: { access_token: 'a', refresh_token: 'r', user: staff } });
        mockRefresh.mockResolvedValue(staff);

        render(<OAuthCallbackPage />);

        await waitFor(() => expect(mockReplace).toHaveBeenCalledWith('/admin'));
    });

    it('returns to the connected-accounts tab after linking', async () => {
        post.mockResolvedValue({ data: { linked: true, provider: 'discord' } });

        render(<OAuthCallbackPage />);

        await waitFor(() => expect(mockReplace).toHaveBeenCalledWith('/settings?tab=oauth'));
    });

    it('carries a 2FA challenge into the shared TOTP step', async () => {
        post.mockResolvedValue({
            data: { requires_totp: true, totp_token: 'tt', username: 'alice', message: 'Please enter your TOTP code' },
        });
        mockLoginTotp.mockResolvedValue(USER);

        render(<OAuthCallbackPage />);

        // The exchange replaces the password step, so its token has to be
        // handed to the provider before loginTotp can post it.
        await waitFor(() => expect(mockSeedTotpToken).toHaveBeenCalledWith('tt'));

        fireEvent.change(screen.getByPlaceholderText('000000'), { target: { value: '123456' } });
        fireEvent.click(screen.getByRole('button', { name: en.Auth.verify }));

        await waitFor(() => expect(mockReplace).toHaveBeenCalledWith('/'));
        expect(mockLoginTotp).toHaveBeenCalledWith('alice', '123456');
    });

    it('explains a conflicting email and points at the password login', async () => {
        post.mockRejectedValue(failure(409, { error: 'account_exists', email: 'alice@example.com' }));

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackAccountExists)).toBeInTheDocument();
        expect(screen.getByRole('link', { name: en.Auth.oauthCallbackBackToLogin })).toHaveAttribute('href', '/login');
        expect(mockReplace).not.toHaveBeenCalled();
    });

    it('shows the unverified-email message', async () => {
        post.mockRejectedValue(failure(400, { error: 'email_not_verified' }));

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackEmailNotVerified)).toBeInTheDocument();
    });

    it('explains a provider account that belongs to another CLAOJ account', async () => {
        post.mockRejectedValue(failure(409, { error: 'provider_account_in_use' }));

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackProviderAccountInUse)).toBeInTheDocument();
    });

    it('explains that the provider account is already linked', async () => {
        post.mockRejectedValue(failure(409, { error: 'already_linked' }));

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackAlreadyLinked)).toBeInTheDocument();
    });

    it('explains a link that was started as a different account', async () => {
        post.mockRejectedValue(failure(403, { error: 'link_session_mismatch' }));

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackLinkSessionMismatch)).toBeInTheDocument();
    });

    it('explains a banned account instead of blaming two-factor authentication', async () => {
        // RejectInactive sends 403 for bans too, with this body.
        post.mockRejectedValue(failure(403, {
            error: 'account_banned',
            message: 'Your account has been banned.',
            ban_reason: 'spam',
            ban_ends_at: null,
        }));

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackAccountBanned)).toBeInTheDocument();
        expect(screen.queryByText(en.Auth.oauthCallbackAdminNeedsTotp)).toBeNull();
    });

    it('explains an unverified CLAOJ email instead of blaming two-factor authentication', async () => {
        post.mockRejectedValue(failure(403, {
            error: 'email not verified',
            message: 'Please verify your email address before logging in.',
            requires_email_verification: true,
        }));

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackAccountEmailNotVerified)).toBeInTheDocument();
        expect(screen.queryByText(en.Auth.oauthCallbackAdminNeedsTotp)).toBeNull();
    });

    it('tells an admin to enable two-factor authentication', async () => {
        post.mockRejectedValue(failure(403, {
            error: 'TOTP required for admin accounts',
            message: 'Administrator accounts must enable two-factor authentication.',
        }));

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackAdminNeedsTotp)).toBeInTheDocument();
    });

    it('falls back to the generic message for an unrecognised 403', async () => {
        post.mockRejectedValue(failure(403, { error: 'something_new' }));

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackGeneric)).toBeInTheDocument();
        expect(screen.queryByText(en.Auth.oauthCallbackAdminNeedsTotp)).toBeNull();
    });

    it('strips the spent code and state from the URL after a failure', async () => {
        post.mockRejectedValue(failure(400, { error: 'email_not_verified' }));

        render(<OAuthCallbackPage />);

        await screen.findByText(en.Auth.oauthCallbackEmailNotVerified);
        expect(window.location.pathname).toBe('/oauth/callback/discord');
        expect(window.location.search).toBe('');
    });

    it('reports a cancelled provider sign-in without calling the API', async () => {
        setUrl('?error=access_denied');

        render(<OAuthCallbackPage />);

        expect(await screen.findByText(en.Auth.oauthCallbackAccessDenied)).toBeInTheDocument();
        expect(post).not.toHaveBeenCalled();
    });

    it('posts exactly once under React strict mode', async () => {
        post.mockResolvedValue({ data: { access_token: 'a', refresh_token: 'r', user: USER } });

        render(
            <StrictMode>
                <OAuthCallbackPage />
            </StrictMode>
        );

        await waitFor(() => expect(mockReplace).toHaveBeenCalled());
        expect(post).toHaveBeenCalledTimes(1);
    });
});