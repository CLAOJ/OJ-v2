'use client';

import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { JoinContestDialog } from '@/components/contests/JoinContestDialog';
import { useRequireAuth } from '@/hooks/useRequireAuth';
import { hasLeftContest, joinConflict, joinContest, joinNotice, type ContestRules, type JoinNotice } from '@/lib/contestJoin';
import { useRouter } from '@/navigation';

type Target = ContestRules & { key: string; name: string };

/**
 * Entering a contest from any page: warns first when it closes other pages,
 * hides results or starts a clock. Render `dialog` once.
 */
export function useJoinContest() {
    const t = useTranslations('Contest');
    const tAuth = useTranslations('Auth');
    const { requireAuth } = useRequireAuth();
    const queryClient = useQueryClient();
    const router = useRouter();
    const [asking, setAsking] = useState<{ contest: Target; notice: JoinNotice } | null>(null);

    const { mutate, isPending } = useMutation({
        mutationFn: ({ key, strict }: { key: string; strict?: boolean }) =>
            joinContest(key, t('accessCodePrompt'), strict ? { strict } : {}),
        onSuccess: (_, { key }) => {
            // A strict contest closes much of what was loaded before.
            queryClient.invalidateQueries();
            router.push(`/contest/${key}`);
        },
        onError: err => {
            const conflict = joinConflict(err);
            if (conflict) {
                toast.error(conflict.name ? t(`conflict.${conflict.kind}`, { name: conflict.name }) : t(`conflict.${conflict.kind}Unnamed`), {
                    action: { label: t('conflict.open'), onClick: () => router.push(conflict.href) },
                });
                return;
            }
            const message = (err as { response?: { data?: { error?: string } } }).response?.data?.error;
            toast.error(hasLeftContest(err) ? t('leftNote') : message || t('joinFailed'));
        },
    });

    return {
        isJoining: isPending,
        join: (contest: Target) => requireAuth(() => {
            const notice = joinNotice(contest, Date.now() + (contest.clock ?? 0));
            if (notice) setAsking({ contest, notice });
            else mutate({ key: contest.key });
        }, tAuth('loginToJoinContest')),
        dialog: asking && (
            <JoinContestDialog
                name={asking.contest.name}
                notice={asking.notice}
                onClose={() => setAsking(null)}
                onConfirm={strict => { setAsking(null); mutate({ key: asking.contest.key, strict }); }}
            />
        ),
    };
}
