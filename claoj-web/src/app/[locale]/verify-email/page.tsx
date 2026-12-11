'use client';

import { useEffect, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { useRouter } from '@/navigation';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { motion } from 'framer-motion';
import { CheckCircle, XCircle, Loader2, Mail } from 'lucide-react';
import { Link } from '@/navigation';
import type { ApiError } from '@/lib/api';

export default function VerifyEmailPage() {
    const searchParams = useSearchParams();
    const router = useRouter();
    const t = useTranslations('Auth');
    const token = searchParams.get('token');
    const [status, setStatus] = useState<'loading' | 'success' | 'error'>('loading');
    const [message, setMessage] = useState('');

    useEffect(() => {
        if (!token) {
            setStatus('error');
            setMessage(t('noTokenError'));
            return;
        }

        const verifyEmail = async () => {
            try {
                const res = await api.post('/auth/verify-email', { token });
                setStatus('success');
                setMessage(res.data.message || t('verifiedSuccessDefault'));
                // Redirect to login after 3 seconds
                setTimeout(() => {
                    router.push('/login');
                }, 3000);
            } catch (caught) {
                const err = caught as ApiError;
                setStatus('error');
                setMessage(err.response?.data?.error || t('verifyEmailErrorDefault'));
            }
        };

        verifyEmail();
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [token, router]);

    return (
        <div className="flex items-center justify-center min-h-[calc(100vh-12rem)] px-4">
            <motion.div
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                className="w-full max-w-md space-y-4 p-5 rounded-md border bg-card"
            >
                <div className="text-center space-y-4">
                    {status === 'loading' && (
                        <>
                            <div className="mx-auto w-20 h-20 rounded-full bg-primary/10 flex items-center justify-center">
                                <Loader2 size={40} className="text-primary animate-spin" />
                            </div>
                            <h2 className="text-2xl font-semibold">{t('verifyingTitle')}</h2>
                            <p className="text-muted-foreground">{t('verifyingDesc')}</p>
                        </>
                    )}

                    {status === 'success' && (
                        <>
                            <div className="mx-auto w-20 h-20 rounded-full bg-emerald-500/10 flex items-center justify-center">
                                <CheckCircle size={40} className="text-emerald-500" />
                            </div>
                            <h2 className="text-2xl font-semibold text-emerald-500">{t('emailVerifiedTitle')}</h2>
                            <p className="text-muted-foreground">{message}</p>
                            <p className="text-sm text-muted-foreground">{t('redirectingToLogin')}</p>
                        </>
                    )}

                    {status === 'error' && (
                        <>
                            <div className="mx-auto w-20 h-20 rounded-full bg-destructive/10 flex items-center justify-center">
                                <XCircle size={40} className="text-destructive" />
                            </div>
                            <h2 className="text-2xl font-semibold text-destructive">{t('verificationFailedTitle')}</h2>
                            <p className="text-muted-foreground">{message}</p>
                            <div className="pt-4 space-y-3">
                                <Link
                                    href="/login"
                                    className="inline-block px-6 py-2 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 transition-all"
                                >
                                    {t('goToLogin')}
                                </Link>
                            </div>
                        </>
                    )}
                </div>
            </motion.div>
        </div>
    );
}
