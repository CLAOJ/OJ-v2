'use client';

import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { Link } from '@/navigation';
import { useState } from 'react';
import { motion } from 'framer-motion';
import { Loader2, Mail, Lock, User as UserIcon, AlertCircle } from 'lucide-react';
import { cn } from '@/lib/utils';
import type { ApiError } from '@/lib/api';
import BrandLogo from '@/components/common/BrandLogo';
import { DiscordMark } from '@/components/common/DiscordMark';
import { oauthGridClass, oauthStartUrl } from '@/lib/oauth';
import { useOAuthProviders } from '@/hooks/useOAuthProviders';

type RegisterFormValues = {
    username: string;
    email: string;
    password: string;
    confirmPassword: string;
};

export default function RegisterPage() {
    const t = useTranslations('Auth');

    // Built inside the component so the messages can go through t(); at module
    // scope they were unavoidably English and surfaced verbatim to the user.
    const registerSchema = z.object({
        username: z.string().min(3, t('usernameMinLength')),
        email: z.string().email(t('invalidEmailError')),
        password: z.string().min(6, t('passwordMinLength')),
        confirmPassword: z.string().min(6, t('confirmPasswordRequired')),
    }).refine((data) => data.password === data.confirmPassword, {
        message: t('passwordsDontMatch'),
        path: ["confirmPassword"],
    });
    const [error, setError] = useState<string | null>(null);
    const [isLoading, setIsLoading] = useState(false);
    const [isRegistered, setIsRegistered] = useState(false);
    const [registeredEmail, setRegisteredEmail] = useState('');

    const {
        register,
        handleSubmit,
        formState: { errors },
    } = useForm<RegisterFormValues>({
        resolver: zodResolver(registerSchema),
    });

    const onSubmit = async (data: RegisterFormValues) => {
        setIsLoading(true);
        setError(null);
        try {
            await api.post('/auth/register', {
                username: data.username,
                email: data.email,
                password: data.password,
            });
            setRegisteredEmail(data.email);
            setIsRegistered(true);
        } catch (caught) {
            const err = caught as ApiError;
            setError(err.response?.data?.error || 'Registration failed');
        } finally {
            setIsLoading(false);
        }
    };

    const oauthProviders = useOAuthProviders();

    const handleOAuthLogin = (provider: string) => {
        window.location.href = oauthStartUrl(provider);
    };

    return (
        <div className="flex items-center justify-center min-h-[calc(100vh-12rem)] px-4 py-12">
            <motion.div
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                className="w-full max-w-md space-y-4 p-5 rounded-md border bg-card"
            >
                {isRegistered ? (
                    <div className="text-center space-y-6">
                        <div className="mx-auto w-20 h-20 rounded-full bg-primary/10 flex items-center justify-center">
                            <Mail size={40} className="text-primary" />
                        </div>
                        <div className="space-y-2">
                            <h2 className="text-2xl font-semibold">{t('verifyYourEmail')}</h2>
                            <p className="text-muted-foreground">
                                {t.rich('verificationLinkSent', {
                                    email: registeredEmail,
                                    strong: (chunks) => <strong>{chunks}</strong>
                                })}
                            </p>
                        </div>
                        <div className="space-y-3">
                            <Link
                                href="/login"
                                className="block w-full py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 transition-all"
                            >
                                {t('goToLogin')}
                            </Link>
                            <Link
                                href="/resend-verification"
                                className="block w-full py-3 rounded-xl border font-medium hover:bg-muted/50 transition-all"
                            >
                                {t('resendVerificationTitle')}
                            </Link>
                        </div>
                    </div>
                ) : (
                    <>
                        <div className="text-center space-y-2">
                            <h1><BrandLogo /></h1>
                            <h2 className="text-2xl font-semibold">{t('registerTitle')}</h2>
                            <p className="text-muted-foreground">{t('registerDesc')}</p>
                        </div>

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
                                    <label htmlFor="register-username" className="text-sm font-medium">{t('username')}</label>
                                    <div className="relative">
                                        <UserIcon className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                                        <input
                                            {...register('username')}
                                            id="register-username"
                                            autoComplete="username"
                                            type="text"
                                            className={cn(
                                                "flex h-12 w-full rounded-xl border border-input bg-background px-10 py-2 text-base sm:text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/20 transition-all",
                                                errors.username && "border-destructive focus-visible:ring-destructive/20"
                                            )}
                                        />
                                    </div>
                                    {errors.username && <p className="text-xs text-destructive">{errors.username.message}</p>}
                                </div>

                                <div className="space-y-2">
                                    <label htmlFor="register-email" className="text-sm font-medium">{t('email')}</label>
                                    <div className="relative">
                                        <Mail className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                                        <input
                                            {...register('email')}
                                            id="register-email"
                                            autoComplete="email"
                                            type="email"
                                            className={cn(
                                                "flex h-12 w-full rounded-xl border border-input bg-background px-10 py-2 text-base sm:text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/20 transition-all",
                                                errors.email && "border-destructive focus-visible:ring-destructive/20"
                                            )}
                                        />
                                    </div>
                                    {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
                                </div>

                                <div className="space-y-2">
                                    <label htmlFor="register-password" className="text-sm font-medium">{t('password')}</label>
                                    <div className="relative">
                                        <Lock className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                                        <input
                                            {...register('password')}
                                            id="register-password"
                                            autoComplete="new-password"
                                            type="password"
                                            className={cn(
                                                "flex h-12 w-full rounded-xl border border-input bg-background px-10 py-2 text-base sm:text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/20 transition-all",
                                                errors.password && "border-destructive focus-visible:ring-destructive/20"
                                            )}
                                        />
                                    </div>
                                    {errors.password && <p className="text-xs text-destructive">{errors.password.message}</p>}
                                </div>

                                <div className="space-y-2">
                                    <label htmlFor="register-confirm-password" className="text-sm font-medium">{t('confirmPassword')}</label>
                                    <div className="relative">
                                        <Lock className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                                        <input
                                            {...register('confirmPassword')}
                                            id="register-confirm-password"
                                            autoComplete="new-password"
                                            type="password"
                                            className={cn(
                                                "flex h-12 w-full rounded-xl border border-input bg-background px-10 py-2 text-base sm:text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/20 transition-all",
                                                errors.confirmPassword && "border-destructive focus-visible:ring-destructive/20"
                                            )}
                                        />
                                    </div>
                                    {errors.confirmPassword && <p className="text-xs text-destructive">{errors.confirmPassword.message}</p>}
                                </div>
                            </div>

                            <button
                                type="submit"
                                disabled={isLoading}
                                className="w-full h-12 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 disabled:opacity-50 transition-all flex items-center justify-center gap-2"
                            >
                                {isLoading && <Loader2 size={18} className="animate-spin" />}
                                {t('signUp')}
                            </button>
                        </form>

                        <div className="text-center text-sm text-muted-foreground">
                            {t('hasAccount')}{' '}
                            <Link href="/login" className="font-medium text-primary hover:underline underline-offset-4">
                                {t('signIn')}
                            </Link>
                        </div>

                        {/* OAuth Divider */}
                        <div className="relative" hidden={oauthProviders.length === 0}>
                            <div className="absolute inset-0 flex items-center">
                                <div className="w-full border-t border-muted-foreground/20"></div>
                            </div>
                            <div className="relative flex justify-center text-xs">
                                <span className="bg-card px-4 text-muted-foreground font-medium ">{t('orContinueWith')}</span>
                            </div>
                        </div>

                        {/* OAuth Buttons */}
                        <div className={cn('grid gap-3', oauthGridClass(oauthProviders.length))} hidden={oauthProviders.length === 0}>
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
                            <button
                                onClick={() => handleOAuthLogin('discord')}
                                hidden={!oauthProviders.includes('discord')}
                                className="flex items-center justify-center gap-2 h-12 rounded-xl border bg-card hover:bg-muted/50 transition-colors font-medium text-sm"
                            >
                                <DiscordMark className="h-5 w-5" />
                                Discord
                            </button>
                        </div>
                    </>
                )}
            </motion.div>
        </div>
    );
}
