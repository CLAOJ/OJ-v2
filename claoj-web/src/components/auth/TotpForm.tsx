'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { motion } from 'framer-motion';
import { AlertCircle, Loader2, Shield } from 'lucide-react';

export interface TotpFormProps {
    onSubmit: (code: string) => Promise<void>;
    onCancel: () => void;
    error: string | null;
    isLoading: boolean;
}

/**
 * The second step of a two-factor sign-in. Shared by the password login and the
 * OAuth callback, which reaches the same step with a `totp_token` handed back
 * by the provider exchange.
 */
export function TotpForm({ onSubmit, onCancel, error, isLoading }: TotpFormProps) {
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