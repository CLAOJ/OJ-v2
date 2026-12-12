'use client';

import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';
import { useTranslations } from 'next-intl';
import { useAuth } from '@/components/providers/AuthProvider';
import { Link, useRouter } from '@/navigation';
import { consumeLoginRedirect, hasStoredLoginRedirect, rememberLoginRedirect } from '@/lib/loginRedirect';
import { useState, useEffect } from 'react';
import { motion } from 'framer-motion';
import { Loader2, Mail, Lock, User as UserIcon, AlertCircle, Shield, Key } from 'lucide-react';
import { cn } from '@/lib/utils';
import { Input } from '@/components/ui/Input';
import { Button } from '@/components/ui/Button';
import type { ApiError } from '@/lib/api';
import BrandLogo from '@/components/common/BrandLogo';
import { useOAuthProviders } from '@/hooks/useOAuthProviders';

type LoginFormValues = {
    username: string;
    password: string;
    rememberMe?: boolean;
};

export default function LoginPage() {
    const t = useTranslations('Auth');

    // Built inside the component so the messages can go through t(); at module
    // scope they were unavoidably English and surfaced verbatim to the user.
    const loginSchema = z.object({
        username: z.string().min(1, t('usernameRequired')),
        password: z.string().min(1, t('passwordRequired')),
        rememberMe: z.boolean().optional(),
    });
    const { user, loading, login, loginTotp, loginWebAuthn } = useAuth();
    const router = useRouter();
    const [error, setError] = useState<string | null>(null);
    const [isLoading, setIsLoading] = useState(false);
    const [requiresTotp, setRequiresTotp] = useState(false);
    const [totpUsername, setTotpUsername] = useState('');
    const [webAuthnUsername, setWebAuthnUsername] = useState('');
    const [showWebAuthnForm, setShowWebAuthnForm] = useState(false);

    // Capture referrer on mount for redirect after login. Only fills the gap
    // when the caller didn't stash a destination itself (e.g. the user typed
    // /login directly after following a link); rememberLoginRedirect filters
    // out the credential pages, so arriving from /register can't make /register
    // the post-login destination.
    useEffect(() => {
        // proxy.ts sends guests here as /login?next=<page>; rememberLoginRedirect
        // only accepts same-origin paths, so this can't become an open redirect.
        const next = new URLSearchParams(window.location.search).get('next');
        if (next) {
            rememberLoginRedirect(next);
            return;
        }
        if (!document.referrer) return;
        try {
            const referrerPath = new URL(document.referrer).pathname;
            if (!hasStoredLoginRedirect()) {
                rememberLoginRedirect(referrerPath);
            }
        } catch {
            // Invalid referrer URL, ignore
        }
    }, []);

    // Helper function to get redirect URL after login
    // Staff follow ?next= too (a link to a private submission must land on
    // it); only with nowhere to return to do they default to /admin.
    const getRedirectUrl = (isStaff: boolean): string => {
        const path = consumeLoginRedirect();
        return isStaff && path === '/' ? '/admin' : path;
    };

    // Already logged in: leave the login page. Keyed on the initial auth check
    // only (loading flips once), so a fresh login's own redirect isn't raced.
    useEffect(() => {
        if (!loading && user) router.replace(getRedirectUrl(user.is_staff || !!user.is_admin));
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [loading]);

    const {
        register,
        handleSubmit,
        formState: { errors },
    } = useForm<LoginFormValues>({
        resolver: zodResolver(loginSchema),
    });

    const onSubmit = async (data: LoginFormValues) => {
        setIsLoading(true);
        setError(null);
        try {
            const result = await login(data.username, data.password, data.rememberMe);
            if (result.requiresTotp) {
                setRequiresTotp(true);
                setTotpUsername(result.username || data.username);
            } else if (result.user) {
                // Redirect based on user type: admin -> /admin, normal -> previous page or home
                router.push(getRedirectUrl(result.user.is_staff || !!result.user.is_admin));
            }
        } catch (caught) {
            const err = caught as ApiError;
            setError(err.response?.data?.error || t('invalidCredentials'));
        } finally {
            setIsLoading(false);
        }
    };

    const handleTotpSubmit = async (code: string) => {
        setIsLoading(true);
        setError(null);
        try {
            const user = await loginTotp(totpUsername, code);
            // Redirect based on user type: admin -> /admin, normal -> previous page or home
            router.push(getRedirectUrl(user.is_staff || !!user.is_admin));
        } catch (caught) {
            const err = caught as ApiError;
            const msg = err.response?.data?.error;
            setError(!msg || msg === 'invalid TOTP code' ? t('invalidTotpCode') : msg);
        } finally {
            setIsLoading(false);
        }
    };

    const handleWebAuthnSubmit = async () => {
        if (!webAuthnUsername) {
            setError(t('enterUsernameError'));
            return;
        }
        setIsLoading(true);
        setError(null);
        try {
            const user = await loginWebAuthn(webAuthnUsername);
            // Redirect based on user type: admin -> /admin, normal -> previous page or home
            router.push(getRedirectUrl(user.is_staff || !!user.is_admin));
        } catch (caught) {
            const err = caught as ApiError;
            // navigator.credentials.get rejects with a DOMException (NotAllowedError
            // = cancelled / no matching passkey on this device, SecurityError = RP
            // ID mismatch); surface its name instead of a bare "failed".
            const browserErr = caught instanceof DOMException ? ` (${caught.name})` : '';
            setError(err.response?.data?.error || t('webAuthnLoginFailed') + browserErr);
        } finally {
            setIsLoading(false);
        }
    };

    const oauthProviders = useOAuthProviders();

    const handleOAuthLogin = (provider: string) => {
        window.location.href = `${process.env.NEXT_PUBLIC_API_URL || `${window.location.origin}/api`}/auth/oauth/${provider}`;
    };

    return (
        <div className="flex items-center justify-center min-h-[calc(100vh-12rem)] px-4">
            <motion.div
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                className="w-full max-w-md space-y-4 p-5 rounded-md border bg-card"
            >
                <div className="text-center space-y-2">
                    <h1><BrandLogo /></h1>
                    {requiresTotp ? (
                        <>
                            <h2 className="text-2xl font-semibold">{t('totpTitle')}</h2>
                            <p className="text-muted-foreground">{t('totpDesc')}</p>
                        </>
                    ) : showWebAuthnForm ? (
                        <>
                            <h2 className="text-2xl font-semibold">{t('passkeyTitle')}</h2>
                            <p className="text-muted-foreground">{t('passkeyDesc')}</p>
                        </>
                    ) : (
                        <>
                            <h2 className="text-2xl font-semibold">{t('loginTitle')}</h2>
                            <p className="text-muted-foreground">{t('loginDesc')}</p>
                        </>
                    )}
                </div>

                {requiresTotp ? (
                    <TotpForm
                        username={totpUsername}
                        onSubmit={handleTotpSubmit}
                        onCancel={() => {
                            setRequiresTotp(false);
                            setTotpUsername('');
                            setError(null);
                        }}
                        error={error}
                        isLoading={isLoading}
                    />
                ) : showWebAuthnForm ? (
                    <div className="space-y-6">
                        {error && (
                            <motion.div
                                initial={{ opacity: 0, scale: 0.95 }}
                                animate={{ opacity: 1, scale: 1 }}
                                className="p-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-sm flex items-center gap-3"
                            >
                                <AlertCircle size={18} />
                                {error}
                            </motion.div>
                        )}

                        <div className="space-y-4">
                            <div className="space-y-2">
                                <label htmlFor="login-webauthn-username" className="text-sm font-medium leading-none">{t('username')}</label>
                                <div className="relative">
                                    <UserIcon className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                                    <Input
                                        id="login-webauthn-username"
                                        value={webAuthnUsername}
                                        onChange={(e) => setWebAuthnUsername(e.target.value)}
                                        placeholder={t('usernamePlaceholder')}
                                        className="pl-10"
                                    />
                                </div>
                            </div>
                        </div>

                        {/* Stacked on phones: the nowrap passkey label overflows half a row. */}
                        <div className="flex flex-col-reverse sm:flex-row gap-3">
                            <Button
                                variant="outline"
                                onClick={() => setShowWebAuthnForm(false)}
                                className="flex-1"
                            >
                                {t('back')}
                            </Button>
                            <Button
                                onClick={handleWebAuthnSubmit}
                                disabled={isLoading || !webAuthnUsername}
                                className="flex-1"
                            >
                                {isLoading && <Loader2 size={18} className="animate-spin" />}
                                <Key size={18} className="mr-2" />
                                {t('signInWithPasskey')}
                            </Button>
                        </div>
                    </div>
                ) : (
                    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
                        {error && (
                            <motion.div
                                initial={{ opacity: 0, scale: 0.95 }}
                                animate={{ opacity: 1, scale: 1 }}
                                className="p-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-sm flex items-center gap-3"
                            >
                                <AlertCircle size={18} />
                                {error}
                            </motion.div>
                        )}

                        <div className="space-y-4">
                            <div className="space-y-2">
                                <label htmlFor="login-username" className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70">
                                    {t('username')}
                                </label>
                                <div className="relative">
                                    <UserIcon className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                                    <input
                                        {...register('username')}
                                        id="login-username"
                                        autoComplete="username"
                                        type="text"
                                        className={cn(
                                            "flex h-12 w-full rounded-xl border border-input bg-background px-10 py-2 text-base sm:text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/20 focus-visible:ring-offset-0 disabled:cursor-not-allowed disabled:opacity-50 transition-all",
                                            errors.username && "border-destructive focus-visible:ring-destructive/20"
                                        )}
                                    />
                                </div>
                                {errors.username && <p className="text-xs text-destructive">{errors.username.message}</p>}
                            </div>

                            <div className="space-y-2">
                                <label htmlFor="login-password" className="text-sm font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70">
                                    {t('password')}
                                </label>
                                <div className="relative">
                                    <Lock className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                                    <input
                                        {...register('password')}
                                        id="login-password"
                                        autoComplete="current-password"
                                        type="password"
                                        className={cn(
                                            "flex h-12 w-full rounded-xl border border-input bg-background px-10 py-2 text-base sm:text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/20 focus-visible:ring-offset-0 disabled:cursor-not-allowed disabled:opacity-50 transition-all",
                                            errors.password && "border-destructive focus-visible:ring-destructive/20"
                                        )}
                                    />
                                </div>
                                {errors.password && <p className="text-xs text-destructive">{errors.password.message}</p>}
                                <div className="flex justify-between items-center">
                                    <label className="flex items-center gap-2 cursor-pointer">
                                        <input
                                            type="checkbox"
                                            {...register('rememberMe')}
                                            className="w-4 h-4 rounded border-input bg-background text-primary focus:ring-primary"
                                        />
                                        <span className="text-xs text-muted-foreground">{t('rememberMe')}</span>
                                    </label>
                                    <Link
                                        href="/forgot-password"
                                        className="text-xs font-medium text-primary hover:underline underline-offset-4 transition-all"
                                    >
                                        {t('forgotPassword')}
                                    </Link>
                                </div>
                            </div>
                        </div>

                        <button
                            type="submit"
                            disabled={isLoading}
                            className="w-full h-12 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 disabled:opacity-50 transition-all flex items-center justify-center gap-2"
                        >
                            {isLoading && <Loader2 size={18} className="animate-spin" />}
                            {t('signIn')}
                        </button>
                    </form>
                )}

                {!requiresTotp && !showWebAuthnForm && (
                    <>
                        <div className="relative" hidden={oauthProviders.length === 0}>
                            <div className="absolute inset-0 flex items-center">
                                <div className="w-full border-t border-muted-foreground/20"></div>
                            </div>
                            <div className="relative flex justify-center text-xs">
                                <span className="bg-card px-4 text-muted-foreground font-medium ">{t('orContinueWith')}</span>
                            </div>
                        </div>

                        <div className={cn('grid gap-3', oauthProviders.length > 1 && 'grid-cols-2')} hidden={oauthProviders.length === 0}>
                            <button
                                onClick={() => handleOAuthLogin('google')}
                                hidden={!oauthProviders.includes('google')}
                                className="flex items-center justify-center gap-2 h-12 rounded-xl border bg-card hover:bg-muted/50 transition-colors font-medium text-sm"
                            >
                                <svg className="h-5 w-5" viewBox="0 0 24 24">
                                    <path fill="#4285F4" d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z"/>
                                    <path fill="#34A853" d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z"/>
                                    <path fill="#FBBC05" d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z"/>
                                    <path fill="#EA4335" d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z"/>
                                </svg>
                                Google
                            </button>
                            <button
                                onClick={() => handleOAuthLogin('github')}
                                hidden={!oauthProviders.includes('github')}
                                className="flex items-center justify-center gap-2 h-12 rounded-xl border bg-card hover:bg-muted/50 transition-colors font-medium text-sm"
                            >
                                <svg className="h-5 w-5" fill="currentColor" viewBox="0 0 24 24">
                                    <path fillRule="evenodd" d="M12 2C6.477 2 2 6.484 2 12.017c0 4.425 2.865 8.18 6.839 9.504.5.092.682-.217.682-.483 0-.237-.008-.868-.013-1.703-2.782.605-3.369-1.343-3.369-1.343-.454-1.158-1.11-1.466-1.11-1.466-.908-.62.069-.608.069-.608 1.003.07 1.531 1.032 1.531 1.032.892 1.53 2.341 1.088 2.91.832.092-.647.35-1.088.636-1.338-2.22-.253-4.555-1.113-4.555-4.951 0-1.093.39-1.988 1.029-2.688-.103-.253-.446-1.272.098-2.65 0 0 .84-.27 2.75 1.026A9.564 9.564 0 0112 6.844c.85.004 1.705.115 2.504.337 1.909-1.296 2.747-1.027 2.747-1.027.546 1.379.202 2.398.1 2.651.64.7 1.028 1.595 1.028 2.688 0 3.848-2.339 4.695-4.566 4.943.359.309.678.92.678 1.855 0 1.338-.012 2.419-.012 2.747 0 .268.18.58.688.482A10.019 10.019 0 0022 12.017C22 6.484 17.522 2 12 2z" clipRule="evenodd"/>
                                </svg>
                                GitHub
                            </button>
                        </div>

                        <div className="space-y-3">
                            <div className="relative">
                                <div className="absolute inset-0 flex items-center">
                                    <div className="w-full border-t border-muted-foreground/20"></div>
                                </div>
                            </div>
                            <Button
                                variant="outline"
                                onClick={() => setShowWebAuthnForm(true)}
                                className="w-full h-12 sm:h-12"
                            >
                                <Key className="h-5 w-5 mr-2" />
                                {t('signInWithPasskey')}
                            </Button>
                        </div>

                        <div className="text-center text-sm text-muted-foreground">
                            {t('noAccount')}{' '}
                            <Link href="/register" className="font-medium text-primary hover:underline underline-offset-4">
                                {t('signUp')}
                            </Link>
                        </div>
                    </>
                )}
            </motion.div>
        </div>
    );
}

interface TotpFormProps {
    username: string;
    onSubmit: (code: string) => Promise<void>;
    onCancel: () => void;
    error: string | null;
    isLoading: boolean;
}

function TotpForm({ username, onSubmit, onCancel, error, isLoading }: TotpFormProps) {
    const t = useTranslations('Auth');
    const [code, setCode] = useState('');

    const handleSubmit = async (e: React.FormEvent) => {
        e.preventDefault();
        if (code.length !== 6) return;
        await onSubmit(code);
    };

    return (
        <form onSubmit={handleSubmit} className="space-y-6">
            {error && (
                <motion.div
                    initial={{ opacity: 0, scale: 0.95 }}
                    animate={{ opacity: 1, scale: 1 }}
                    className="p-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-sm flex items-center gap-3"
                >
                    <AlertCircle size={18} />
                    {error}
                </motion.div>
            )}

            <div className="flex justify-center mb-6">
                <div className="w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center">
                    <Shield className="w-8 h-8 text-primary" />
                </div>
            </div>

            <div className="space-y-2">
                <label htmlFor="login-totp-code" className="text-sm font-medium leading-none">
                    {t('totpCodeLabel')}
                </label>
                <div className="relative">
                    <input
                        id="login-totp-code"
                        type="text"
                        value={code}
                        onChange={(e) => setCode(e.target.value.replace(/\D/g, '').slice(0, 6))}
                        placeholder="000000"
                        className="flex h-14 w-full rounded-xl border border-input bg-background px-4 py-2 text-center text-2xl font-mono ring-offset-background focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/20 focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50 transition-all"
                        autoFocus
                    />
                </div>
                <p className="text-xs text-muted-foreground text-center">
                    {t('totpInstructions')}
                </p>
            </div>

            <div className="flex gap-3">
                <button
                    type="button"
                    onClick={onCancel}
                    disabled={isLoading}
                    className="flex-1 h-12 rounded-xl border border-input bg-background hover:bg-muted/50 font-medium transition-all"
                >
                    {t('back')}
                </button>
                <button
                    type="submit"
                    disabled={isLoading || code.length !== 6}
                    className="flex-1 h-12 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 disabled:opacity-50 transition-all flex items-center justify-center gap-2"
                >
                    {isLoading && <Loader2 size={18} className="animate-spin" />}
                    {t('verify')}
                </button>
            </div>
        </form>
    );
}
