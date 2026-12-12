'use client';

import { useCallback, useEffect, useRef, useState } from 'react';
import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { AlertCircle, Loader2 } from 'lucide-react';
import { toast } from 'sonner';
import { Link, useRouter } from '@/navigation';
import api, { type ApiError } from '@/lib/api';
import { useAuth } from '@/components/providers/AuthProvider';
import { TotpForm } from '@/components/auth/TotpForm';
import { consumeLoginRedirect } from '@/lib/loginRedirect';
import { consumeOAuthLinkMode } from '@/lib/oauth';
import BrandLogo from '@/components/common/BrandLogo';
import type { User } from '@/types';

/** Every way the callback can end in something other than a redirect. */
type FailureKind =
    | 'account_exists'
    | 'email_not_verified'
    | 'invalid_state'
    | 'provider_account_in_use'
    | 'already_linked'
    | 'link_session_mismatch'
    | 'admin_needs_totp'
    | 'account_banned'
    | 'account_email_not_verified'
    | 'access_denied'
    | 'generic';

const MESSAGE_KEY: Record<FailureKind, string> = {
    account_exists: 'oauthCallbackAccountExists',
    email_not_verified: 'oauthCallbackEmailNotVerified',
    invalid_state: 'oauthCallbackInvalidState',
    provider_account_in_use: 'oauthCallbackProviderAccountInUse',
    already_linked: 'oauthCallbackAlreadyLinked',
    link_session_mismatch: 'oauthCallbackLinkSessionMismatch',
    admin_needs_totp: 'oauthCallbackAdminNeedsTotp',
    account_banned: 'oauthCallbackAccountBanned',
    account_email_not_verified: 'oauthCallbackAccountEmailNotVerified',
    access_denied: 'oauthCallbackAccessDenied',
    generic: 'oauthCallbackGeneric',
};

/** Codes that double as the failure kind, straight from the API. */
const KNOWN_ERRORS: FailureKind[] = [
    'account_exists',
    'email_not_verified',
    'invalid_state',
    'provider_account_in_use',
    'already_linked',
    'link_session_mismatch',
];

// The 403s RejectInactive/SecondFactorGate send (api/v2/auth/login_gates.go).
// They all share the status, so the message must come from the body: a banned
// account and an unverified CLAOJ email are neither a link problem nor a 2FA one.
const BANNED_ERROR = 'account_banned';
const UNVERIFIED_ACCOUNT_ERROR = 'email not verified';
const ADMIN_TOTP_ERROR = 'TOTP required for admin accounts';

type OAuthErrorBody = {
    error?: string;
    message?: string;
    requires_email_verification?: boolean;
};

function failureKind(body: OAuthErrorBody | undefined): FailureKind {
    const code = body?.error;
    if (code && (KNOWN_ERRORS as string[]).includes(code)) return code as FailureKind;
    if (code === BANNED_ERROR) return 'account_banned';
    if (code === UNVERIFIED_ACCOUNT_ERROR || body?.requires_email_verification) {
        return 'account_email_not_verified';
    }
    // Only this specific gate gets the "admins must enable 2FA" text; any other
    // 403 (or a rewritten message) falls through to the generic one.
    if (code === ADMIN_TOTP_ERROR) return 'admin_needs_totp';
    return 'generic';
}

/**
 * Drop `?code=&state=` from the address bar once the exchange has been issued.
 * The code is single-use and must not be replayed by a reload, a bookmark or a
 * back navigation, and it should not linger in the URL people copy around.
 */
function scrubCallbackQuery(): void {
    if (typeof window === 'undefined') return;
    window.history.replaceState({}, '', window.location.pathname);
}

export default function OAuthCallbackPage() {
    const t = useTranslations('Auth');
    const router = useRouter();
    const params = useParams<{ provider: string }>();
    const provider = typeof params?.provider === 'string' ? params.provider : '';
    const { refresh, loginTotp, seedTotpToken } = useAuth();

    const [phase, setPhase] = useState<'working' | 'totp' | 'error'>('working');
    const [failure, setFailure] = useState<FailureKind>('generic');
    const [linkMode, setLinkMode] = useState(false);
    const [totpUsername, setTotpUsername] = useState('');
    const [error, setError] = useState<string | null>(null);
    const [isLoading, setIsLoading] = useState(false);
    // The exchange is single-use: it burns the state and, in link mode, the
    // link session. React's strict mode runs effects twice in development.
    const started = useRef(false);

    // Same rule as the login page: staff land in /admin when nothing else sent
    // them anywhere, everyone else goes back where they came from.
    const redirectAfterSignIn = useCallback((user: User | null) => {
        const path = consumeLoginRedirect();
        const isStaff = !!(user?.is_staff || user?.is_admin);
        router.replace(isStaff && path === '/' ? '/admin' : path);
    }, [router]);

    const backHref = linkMode ? '/settings?tab=oauth' : '/login';

    useEffect(() => {
        if (started.current) return;
        started.current = true;

        const query = new URLSearchParams(window.location.search);
        const fromSettings = query.get('mode') === 'link' || consumeOAuthLinkMode();
        if (fromSettings) setLinkMode(true);

        // The provider itself can refuse: no code and nothing to exchange.
        const providerError = query.get('error');
        if (providerError) {
            scrubCallbackQuery();
            setFailure(providerError === 'access_denied' ? 'access_denied' : 'generic');
            setPhase('error');
            return;
        }

        const code = query.get('code');
        const state = query.get('state');
        if (!code || !state) {
            scrubCallbackQuery();
            setFailure('invalid_state');
            setPhase('error');
            return;
        }

        void (async () => {
            try {
                // Issue first, then scrub: the code is spent either way, and a
                // failure screen must not leave it in the URL either.
                const exchange = api.post(`/auth/oauth/${provider}/callback`, { code, state });
                scrubCallbackQuery();
                const res = await exchange;
                const data = (res.data ?? {}) as {
                    linked?: boolean;
                    requires_totp?: boolean;
                    totp_token?: string;
                    username?: string;
                    user?: User;
                };

                if (data.linked) {
                    toast.success(t('oauthCallbackLinked'));
                    router.replace('/settings?tab=oauth');
                    return;
                }

                if (data.requires_totp) {
                    // The exchange already proved the provider step; hand the
                    // proof to the shared TOTP form.
                    seedTotpToken(data.totp_token ?? null);
                    setTotpUsername(data.username ?? '');
                    setPhase('totp');
                    return;
                }

                if (data.user) {
                    // The API set the session cookies; read them back the way a
                    // fresh page load would, then leave the callback URL.
                    const user = (await refresh()) ?? data.user;
                    redirectAfterSignIn(user);
                    return;
                }

                setFailure('generic');
                setPhase('error');
            } catch (caught) {
                const response = (caught as { response?: { data?: OAuthErrorBody } }).response;
                setFailure(failureKind(response?.data));
                setPhase('error');
            }
        })();
    }, [provider, redirectAfterSignIn, refresh, router, seedTotpToken, t]);

    const handleTotpSubmit = async (code: string) => {
        setIsLoading(true);
        setError(null);
        try {
            const user = await loginTotp(totpUsername, code);
            redirectAfterSignIn(user);
        } catch (caught) {
            const err = caught as ApiError;
            const message = err.response?.data?.error;
            setError(!message || message === 'invalid TOTP code' ? t('invalidTotpCode') : message);
        } finally {
            setIsLoading(false);
        }
    };

    return (
        <div className="flex items-center justify-center min-h-[calc(100vh-12rem)] px-4">
            <div className="w-full max-w-md space-y-4 p-5 rounded-md border bg-card">
                <div className="text-center space-y-2">
                    <h1><BrandLogo /></h1>
                    <h2 className="text-2xl font-semibold">
                        {phase === 'error'
                            ? t('oauthCallbackErrorTitle')
                            : phase === 'totp'
                                ? t('totpTitle')
                                : t('oauthCallbackTitle')}
                    </h2>
                    <p className="text-muted-foreground">
                        {phase === 'totp' ? t('oauthCallbackTotpDesc') : phase === 'working' ? t('oauthCallbackDesc') : ''}
                    </p>
                </div>

                {phase === 'error' && (
                    <div className="space-y-6">
                        <div role="alert" className="p-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-sm flex items-start gap-3">
                            <AlertCircle size={18} className="shrink-0 mt-0.5" />
                            <span>{t(MESSAGE_KEY[failure])}</span>
                        </div>
                        <Link
                            href={backHref}
                            className="block w-full py-3 text-center rounded-xl border font-medium hover:bg-muted/50 transition-all"
                        >
                            {linkMode ? t('oauthCallbackBackToSettings') : t('oauthCallbackBackToLogin')}
                        </Link>
                    </div>
                )}

                {phase === 'totp' && (
                    <TotpForm
                        onSubmit={handleTotpSubmit}
                        onCancel={() => router.replace(backHref)}
                        error={error}
                        isLoading={isLoading}
                    />
                )}

                {phase === 'working' && (
                    <div className="flex items-center justify-center py-8 text-muted-foreground">
                        <Loader2 size={24} className="animate-spin" />
                    </div>
                )}
            </div>
        </div>
    );
}