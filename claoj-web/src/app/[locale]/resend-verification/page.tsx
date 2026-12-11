'use client';

import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';
import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { motion } from 'framer-motion';
import { Loader2, Mail, ArrowLeft, CheckCircle } from 'lucide-react';
import { cn } from '@/lib/utils';
import api from '@/lib/api';
import { Link } from '@/navigation';
import type { ApiError } from '@/lib/api';

export default function ResendVerificationPage() {
    const t = useTranslations('Auth');
    const [isLoading, setIsLoading] = useState(false);
    const [success, setSuccess] = useState(false);
    const [error, setError] = useState<string | null>(null);

    const resendSchema = z.object({
        email: z.string().email(t('invalidEmailError')),
    });

    type ResendFormValues = z.infer<typeof resendSchema>;

    const {
        register,
        handleSubmit,
        formState: { errors },
    } = useForm<ResendFormValues>({
        resolver: zodResolver(resendSchema),
    });

    const onSubmit = async (data: ResendFormValues) => {
        setIsLoading(true);
        setError(null);
        try {
            await api.post('/auth/resend-verification', { email: data.email });
            setSuccess(true);
        } catch (caught) {
            const err = caught as ApiError;
            setError(err.response?.data?.error || t('resendVerificationErrorDefault'));
        } finally {
            setIsLoading(false);
        }
    };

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
                    <h2 className="text-2xl font-semibold">{t('resendEmailSentTitle')}</h2>
                    <p className="text-muted-foreground">
                        {t('resendEmailSentDesc')}
                    </p>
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
                        <Mail size={32} className="text-primary" />
                    </div>
                    <h2 className="text-2xl font-semibold">{t('resendVerificationTitle')}</h2>
                    <p className="text-muted-foreground">
                        {t('resendVerificationDesc')}
                    </p>
                </div>

                <form onSubmit={handleSubmit(onSubmit)} className="space-y-6">
                    {error && (
                        <motion.div
                            initial={{ opacity: 0 }}
                            animate={{ opacity: 1 }}
                            className="p-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-sm"
                        >
                            {error}
                        </motion.div>
                    )}

                    <div className="space-y-2">
                        <label htmlFor="resend-verification-email" className="text-sm font-medium">{t('email')}</label>
                        <div className="relative">
                            <Mail className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                            <input
                                {...register('email')}
                                id="resend-verification-email"
                                autoComplete="email"
                                type="email"
                                placeholder={t('emailPlaceholder')}
                                className={cn(
                                    "flex h-12 w-full rounded-xl border border-input bg-background px-10 py-2 text-base sm:text-sm ring-offset-background placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/20 transition-all",
                                    errors.email && "border-destructive focus-visible:ring-destructive/20"
                                )}
                            />
                        </div>
                        {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
                    </div>

                    <button
                        type="submit"
                        disabled={isLoading}
                        className="w-full h-12 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 disabled:opacity-50 transition-all flex items-center justify-center gap-2"
                    >
                        {isLoading && <Loader2 size={18} className="animate-spin" />}
                        {t('sendVerificationEmail')}
                    </button>
                </form>

                <Link
                    href="/login"
                    className="flex items-center justify-center gap-2 text-sm text-muted-foreground hover:text-primary transition-colors"
                >
                    <ArrowLeft size={16} />
                    {t('backToLogin')}
                </Link>
            </motion.div>
        </div>
    );
}
