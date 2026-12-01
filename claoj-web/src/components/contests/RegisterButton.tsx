'use client';

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { CalendarCheck, CalendarPlus } from 'lucide-react';
import api from '@/lib/api';
import { apiErrorMessage } from '@/lib/apiError';
import { useRequireAuth } from '@/hooks/useRequireAuth';
import { cn } from '@/lib/utils';

/**
 * Register / cancel for an upcoming contest. Registration is optional: it
 * approves being entered when the contest starts (or a reminder, when the
 * contest needs an access code or has a personal time limit).
 */
export function RegisterButton({ contestKey, registered, size = 'md' }: {
    contestKey: string;
    registered: boolean;
    size?: 'sm' | 'md';
}) {
    const t = useTranslations('Contest');
    const tAuth = useTranslations('Auth');
    const { requireAuth } = useRequireAuth();
    const queryClient = useQueryClient();

    const mutation = useMutation({
        mutationFn: () => registered
            ? api.delete(`/contest/${contestKey}/register`)
            : api.post(`/contest/${contestKey}/register`),
        onSuccess: () => {
            toast.success(registered ? t('unregistered') : t('registeredToast'));
            queryClient.invalidateQueries({ queryKey: ['contest', contestKey] });
            queryClient.invalidateQueries({ queryKey: ['contests'] });
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('registerFailed'))),
    });

    const sm = size === 'sm';
    return (
        <button
            type="button"
            onClick={() => requireAuth(() => mutation.mutate(), tAuth('loginToJoinContest'))}
            disabled={mutation.isPending}
            title={registered ? t('cancelRegistration') : t('registerHint')}
            className={cn(
                'flex items-center font-medium transition-all disabled:opacity-50',
                sm ? 'gap-1 px-4 py-1.5 rounded-lg text-xs' : 'gap-3 px-4 h-10 rounded-md',
                registered
                    ? 'border border-emerald-500/40 text-emerald-600 dark:text-emerald-400 hover:bg-emerald-500/10'
                    : 'bg-primary text-primary-foreground hover:bg-primary/90 shadow-sm'
            )}
        >
            {registered ? <CalendarCheck size={sm ? 14 : 18} /> : <CalendarPlus size={sm ? 14 : 18} />}
            {registered ? t('registered') : t('register')}
        </button>
    );
}
