'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ChevronRight } from 'lucide-react';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { SuggestionItem } from '@/components/suggestions/SuggestionItem';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { formatDate } from '@/lib/date';
import { organizationApi, organizationError, PENDING_KEY, type PendingOrganization } from '@/lib/organizations';
import { cn } from '@/lib/utils';
import { Link } from '@/navigation';
import { InvitationAnswer } from './InvitationAnswer';

function usePending() {
    const { user } = useAuth();
    return useQuery({ queryKey: PENDING_KEY, queryFn: organizationApi.pending, enabled: !!user, staleTime: 0 });
}

const Name = ({ organization: o }: { organization: PendingOrganization & { reachable?: boolean } }) => (o.reachable === false
    ? <span className="font-medium [overflow-wrap:anywhere]">{o.name}</span>
    : <Link href={`/organization/${o.id}-${o.slug}`} className="font-medium [overflow-wrap:anywhere] hover:text-primary hover:underline">{o.name}</Link>
);

/** Invitations and requests that are under way between the reader and organizations. Nothing if there are none. */
export function PendingOrganizations() {
    const t = useTranslations('Organizations.pending');
    const tOrg = useTranslations('Organization');
    const { refresh } = useAuth();
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const { data, isError, refetch } = usePending();
    const withdraw = useMutation({
        mutationFn: (o: PendingOrganization) => organizationApi.withdrawRequest(o.id),
        onSuccess: () => toast.success(t('withdrawn')),
        onError: error => {
            toast.error(organizationError(error, tOrg, tOrg('withdrawFailed')));
            // It may have been accepted meanwhile.
            void refresh();
        },
        onSettled: () => {
            for (const key of [PENDING_KEY, ['organization']]) queryClient.invalidateQueries({ queryKey: key });
        },
    });
    if (!data) return isError ? <ErrorState message={t('loadFailed')} onRetry={() => refetch()} /> : null;
    if (data.invitations.length + data.requests.length + data.join_requests.length === 0) return null;
    return (
        <section aria-labelledby="pending-organizations" className="space-y-2">
            <h3 id="pending-organizations" className="text-sm font-medium">{t('title')}</h3>
            <ul className="divide-y rounded-md border">
                {data.invitations.map(i => (
                    <li key={`invitation-${i.organization.id}`} className="flex flex-wrap items-center gap-x-4 gap-y-3 bg-primary/5 px-4 py-3">
                        <div className="min-w-0 flex-1 basis-56">
                            <Name organization={i.organization} />
                            <p className="text-xs text-muted-foreground">{t('invited', { user: i.invited_by, date: formatDate(i.expires_at, 'short') })}</p>
                        </div>
                        <InvitationAnswer organizationId={i.organization.id} />
                    </li>
                ))}
                {data.requests.map(r => <SuggestionItem key={`request-${r.id}`} row={r} kind={t(r.kind === 'org_problems' ? 'right' : 'creation')} />)}
                {data.join_requests.map(r => (
                    <li key={`join-${r.organization.id}`} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
                        <div className="min-w-0 flex-1 basis-56">
                            <Name organization={r.organization} />
                            <p className="text-xs text-muted-foreground">{t('joining', { date: formatDate(r.sent_at) })}</p>
                        </div>
                        <Button type="button" variant="outline" className="min-h-10" disabled={withdraw.isPending} onClick={async () => {
                            if (await confirm(t('withdrawConfirm', { name: r.organization.name }), { variant: 'warning', confirmText: tOrg('withdrawRequest') })) withdraw.mutate(r.organization);
                        }}>{tOrg('withdrawRequest')}</Button>
                    </li>
                ))}
            </ul>
        </section>
    );
}

/** The reader's requests that are over, on demand. */
export function EarlierOrganizationRequests() {
    const t = useTranslations('Organizations.pending');
    const [open, setOpen] = useState(false);
    const rows = usePending().data?.earlier ?? [];
    if (rows.length === 0) return null;
    return (
        <div className="space-y-2">
            <button type="button" aria-expanded={open} onClick={() => setOpen(!open)}
                className="inline-flex min-h-10 items-center gap-1 text-sm text-muted-foreground transition-colors hover:text-foreground">
                <ChevronRight size={16} aria-hidden className={cn('transition-transform', open && 'rotate-90')} />{t('earlier', { count: rows.length })}
            </button>
            {open && (
                <ul className="divide-y rounded-md border">
                    {rows.map(r => <SuggestionItem key={r.id} row={r} kind={t(r.kind === 'org_problems' ? 'right' : 'creation')} />)}
                </ul>
            )}
        </div>
    );
}
