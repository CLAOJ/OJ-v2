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
    access_denied: 'oauthCallbackAccessDenied',
    generic: 'oauthCallbackGeneric',
};

const KNOWN_ERRORS: FailureKind[] = [
    'account_exists',
    'email_not_verified',
    'invalid_state',
    'provider_account_in_use',
    'already_linked',
    'link_session_mismatch',
];

function failureKind(status: number | undefined, code: string | undefined): FailureKind {
    if (code && (KNOWN_ERRORS as string[]).includes(code)) return code as FailureKind;
    // A 403 that is not one of the codes above is the admin TOTP requirement,
    // which the API sends with its own message.
    if (status === 403) return 'admin_needs_totp';
    return 'generic';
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
            setFailure(providerError === 'access_denied' ? 'access_denied' : 'generic');
            setPhase('error');
            return;
        }

        const code = query.get('code');
        const state = query.get('state');
        if (!code || !state) {
            setFailure('invalid_state');
            setPhase('error');
            return;
        }

        void (async () => {
            try {
                const res = await api.post(`/auth/oauth/${provider}/callback`, { code, state });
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
                const err = caught as ApiError;
                setFailure(failureKind(err.response?.status, err.response?.data?.error));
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