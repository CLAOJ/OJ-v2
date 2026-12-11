'use client';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { adminContestApi } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/apiError';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { cn } from '@/lib/utils';

// Global rating decay switch. Hidden for admins without the misc-config
// permission (the GET answers 403 and the query errors).
export function RatingDecaySwitch() {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const queryClient = useQueryClient();

    const { data } = useQuery({
        queryKey: ['admin-rating-decay'],
        queryFn: async () => (await adminContestApi.ratingDecay()).data,
        retry: false,
    });

    const mutation = useMutation({
        mutationFn: (enabled: boolean) => adminContestApi.setRatingDecay(enabled),
        onSuccess: (res) => queryClient.setQueryData(['admin-rating-decay'], res.data),
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('contests.ratingDecayFailed'))),
    });

    if (!data) return null;
    const on = data.enabled;

    const toggle = async () => {
        const msg = on ? t('contests.ratingDecayOffConfirm') : t('contests.ratingDecayOnConfirm');
        if (await confirm(msg, { variant: on ? 'warning' : 'danger' })) mutation.mutate(!on);
    };

    return (
        <div className="mt-3 flex items-center gap-3" title={t('contests.ratingDecayHint')}>
            <button
                type="button"
                role="switch"
                aria-checked={on}
                aria-label={t('contests.ratingDecay')}
                disabled={mutation.isPending}
                onClick={toggle}
                className={cn(
                    'relative w-11 h-6 rounded-full transition-colors disabled:opacity-50',
                    on ? 'bg-primary' : 'bg-muted border'
                )}
            >
                <span
                    className={cn(
                        'absolute top-1 w-4 h-4 rounded-full bg-background shadow transition-transform',
                        on ? 'left-6' : 'left-1'
                    )}
                />
            </button>
            <span className="text-sm font-medium">{t('contests.ratingDecay')}</span>
            <span className="text-xs text-muted-foreground hidden md:inline">{t('contests.ratingDecayHint')}</span>
        </div>
    );
}
