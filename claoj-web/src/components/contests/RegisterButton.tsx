'use client';

import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { CalendarCheck, CalendarPlus } from 'lucide-react';
import api from '@/lib/api';
import { apiErrorMessage } from '@/lib/apiError';
import { useRequireAuth } from '@/hooks/useRequireAuth';
import { joinNotice, type ContestRules, type JoinNotice } from '@/lib/contestJoin';
import { cn } from '@/lib/utils';
import { JoinContestDialog } from './JoinContestDialog';

/**
 * Register / cancel for an upcoming contest. Registration is optional: it
 * approves being entered when the contest starts (or a reminder, when the
 * contest needs an access code or has a personal time limit).
 */
export function RegisterButton({ contest, registered, size = 'md' }: {
    contest: ContestRules & { key: string; name: string };
    registered: boolean;
    size?: 'sm' | 'md';
}) {
    const t = useTranslations('Contest');
    const tAuth = useTranslations('Auth');
    const { requireAuth } = useRequireAuth();
    const queryClient = useQueryClient();
    const contestKey = contest.key;
    // They are entered without another question, so the warning comes now.
    const [notice, setNotice] = useState<JoinNotice | null>(null);
    const press = () => {
        const warning = registered ? null : joinNotice(contest);
        if (warning) setNotice(warning);
        else mutation.mutate();
    };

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
        <>
        <button
            type="button"
            onClick={() => requireAuth(press, tAuth('loginToJoinContest'))}
            disabled={mutation.isPending}
            title={registered ? t('cancelRegistration') : t('registerHint')}
            className={cn(
                'flex items-center font-medium transition-all disabled:opacity-50',
                sm ? 'gap-1 px-4 py-1.5 min-h-10 sm:min-h-0 rounded-lg text-xs' : 'gap-3 px-4 h-10 rounded-md',
                registered
                    ? 'border border-success/40 text-success hover:bg-success/10'
                    : 'bg-primary text-primary-foreground hover:bg-primary/90 shadow-sm'
            )}
        >
            {registered ? <CalendarCheck size={sm ? 14 : 18} /> : <CalendarPlus size={sm ? 14 : 18} />}
            {registered ? t('registered') : t('register')}
        </button>
        {notice && (
            <JoinContestDialog name={contest.name} notice={notice} registering onClose={() => setNotice(null)}
                onConfirm={() => { setNotice(null); mutation.mutate(); }} />
        )}
        </>
    );
}
