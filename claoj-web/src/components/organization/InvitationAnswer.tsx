'use client';

import { useTranslations } from 'next-intl';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Check, X } from 'lucide-react';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { Button } from '@/components/ui/Button';
import { organizationApi, organizationError } from '@/lib/organizations';

/** Accept or decline one's invitation, on the organization's page and in the notification. */
export function InvitationAnswer({ organizationId, onRefused }: { organizationId: number; /** It is no longer open. */ onRefused?: () => void }) {
    const t = useTranslations('Organization');
    const queryClient = useQueryClient();
    const { refresh } = useAuth();
    const answer = useMutation({
        mutationFn: (accept: boolean) => organizationApi.answer(organizationId, accept),
        onSuccess: (_, accept) => {
            toast.success(t(accept ? 'invitation.accepted' : 'invitation.declined'));
            if (accept) void refresh();
        },
        onError: error => {
            toast.error(organizationError(error, t, t('invitation.failed')));
            if ((error as { response?: { data?: { code?: string } } }).response?.data?.code) onRefused?.();
        },
        // Also after a refusal: it was withdrawn or has expired meanwhile.
        onSettled: () => {
            queryClient.invalidateQueries({ queryKey: ['organization'] });
            queryClient.invalidateQueries({ queryKey: ['notifications'] });
        },
    });
    return (
        <div className="flex flex-wrap gap-2">
            <Button type="button" className="min-h-10" disabled={answer.isPending} onClick={() => answer.mutate(true)}><Check size={16} aria-hidden />{t('invitation.accept')}</Button>
            <Button type="button" variant="outline" className="min-h-10 bg-transparent" disabled={answer.isPending} onClick={() => answer.mutate(false)}><X size={16} aria-hidden />{t('invitation.decline')}</Button>
        </div>
    );
}

/** The organization of an invitation that a notification is about, if it is one. */
export const invitedBy = (n: { title: string; link: string; read: boolean }) =>
    (n.title === '@organizationInvited' && !n.read ? Number(/^\/organization\/(\d+)/.exec(n.link)?.[1]) || null : null);
