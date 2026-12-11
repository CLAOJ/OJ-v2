'use client';

import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';
import { useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { motion } from 'framer-motion';
import { Loader2, Lock, CheckCircle, XCircle } from 'lucide-react';
import { cn } from '@/lib/utils';
import api from '@/lib/api';
import { Link } from '@/navigation';
import type { ApiError } from '@/lib/api';

/**
 * Target of the password-reset email (backend builds
 * SITE_FULL_URL + /reset-password?token=...). This page was missing, so every
 * emailed link 404'd.
 */
export default function ResetPasswordPage() {
    const t = useTranslations('Auth');
    const token = useSearchParams().get('token');
    const [isLoading, setIsLoading] = useState(false);
    const [success, setSuccess] = useState(false);
    const [error, setError] = useState<string | null>(token ? null : t('resetLinkInvalid'));

    const schema = z.object({
        password: z.string().min(6, t('passwordMinLength')),
        confirm: z.string().min(1, t('confirmPasswordRequired')),
    }).refine(d => d.password === d.confirm, { message: t('passwordsDontMatch'), path: ['confirm'] });

    type Values = z.infer<typeof schema>;
    const { register, handleSubmit, formState: { errors } } = useForm<Values>({ resolver: zodResolver(schema) });

    const onSubmit = async (data: Values) => {
        setIsLoading(true);
        setError(null);
        try {
            await api.post('/auth/password/reset/confirm', { token, password: data.password });
            setSuccess(true);
        } catch (caught) {
            const err = caught as ApiError;
            const msg = err.response?.data?.error;
            setError(msg === 'invalid or expired token' ? t('resetLinkInvalid') : msg || t('resetPasswordErrorDefault'));
        } finally {
            setIsLoading(false);
        }
    };

    const inputClass = "flex h-12 w-full rounded-xl border border-input bg-background px-10 py-2 text-base sm:text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/20 transition-all";

    if (success) {
        return (
            <div className="flex items-center justify-center min-h-[calc(100vh-12rem)] px-4">
                <motion.div
                    initial={{ opacity: 0, y: 20 }}
                    animate={{ opacity: 1, y: 0 }}
                    className="w-full max-w-md space-y-4 p-5 rounded-md border bg-card text-center"
                >
                    <div className="mx-auto w-20 h-20 rounded-full bg-emerald-500/10 flex items-center justify-center">
                        <CheckCircle size={40} className="text-emerald-500" />
                    </div>
                    <h2 className="text-2xl font-semibold">{t('passwordResetDoneTitle')}</h2>
                    <p className="text-muted-foreground">{t('passwordResetDoneDesc')}</p>
                    <Link
                        href="/login"
                        className="inline-block px-8 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 transition-all"
                    >
                        {t('goToLogin')}
                    </Link>
                </motion.div>
            </div>
        );
    }

    return (
        <div className="flex items-center justify-center min-h-[calc(100vh-12rem)] px-4">
            <motion.div
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                className="w-full max-w-md space-y-4 p-5 rounded-md border bg-card"
            >
                <div className="text-center space-y-2">
                    <div className="mx-auto w-16 h-16 rounded-full bg-primary/10 flex items-center justify-center mb-4">
                        {token ? <Lock size={32} className="text-primary" /> : <XCircle size={32} className="text-destructive" />}
                    </div>
                    <h2 className="text-2xl font-semibold">{t('setNewPasswordTitle')}</h2>
                    <p className="text-muted-foreground">{t('setNewPasswordDesc')}</p>
                </div>

                {error && (
                    <div role="alert" className="p-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-sm space-y-2">
                        <p>{error}</p>
                        <Link href="/forgot-password" className="font-medium underline">{t('requestNewLink')}</Link>
                    </div>
                )}

                {token && (
                    <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
                        <div className="space-y-2">
                            <label htmlFor="password" className="text-sm font-medium">{t('newPassword')}</label>
                            <div className="relative">
                                <Lock className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                                <input
                                    id="password"
                                    {...register('password')}
                                    type="password"
                                    autoComplete="new-password"
                                    className={cn(inputClass, errors.password && "border-destructive focus-visible:ring-destructive/20")}
                                />
                            </div>
                            {errors.password && <p className="text-xs text-destructive">{errors.password.message}</p>}
                        </div>

                        <div className="space-y-2">
                            <label htmlFor="confirm" className="text-sm font-medium">{t('confirmPassword')}</label>
                            <div className="relative">
                                <Lock className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                                <input
                                    id="confirm"
                                    {...register('confirm')}
                                    type="password"
                                    autoComplete="new-password"
                                    className={cn(inputClass, errors.confirm && "border-destructive focus-visible:ring-destructive/20")}
                                />
                            </div>
                            {errors.confirm && <p className="text-xs text-destructive">{errors.confirm.message}</p>}
                        </div>

                        <button
                            type="submit"
                            disabled={isLoading}
                            className="w-full h-12 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 disabled:opacity-50 transition-all flex items-center justify-center gap-2"
                        >
                            {isLoading && <Loader2 size={18} className="animate-spin" />}
                            {t('resetPassword')}
                        </button>
                    </form>
                )}
            </motion.div>
        </div>
    );
}
