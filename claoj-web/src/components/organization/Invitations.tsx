'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Send } from 'lucide-react';
import { toast } from 'sonner';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Skeleton } from '@/components/ui/Skeleton';
import { Textarea } from '@/components/ui/Textarea';
import { formatDate } from '@/lib/date';
import { MAX_INVITED, organizationApi, organizationError, usernamesIn, type InviteResult, type Invitation } from '@/lib/organizations';

const VARIANTS = { waiting: 'warning', accepted: 'success', declined: 'secondary', withdrawn: 'secondary', expired: 'secondary' } as const;

/** Invites people by username and lists the invitations. */
export function Invitations({ organizationId }: { organizationId: number }) {
    const t = useTranslations('Organization');
    const queryClient = useQueryClient();
    const [text, setText] = useState('');
    const [result, setResult] = useState<InviteResult | null>(null);
    const names = usernamesIn(text);
    const key = ['organization-invitations', organizationId];
    const { data, isError, refetch } = useQuery({ queryKey: key, queryFn: () => organizationApi.invitations(organizationId), staleTime: 0 });
    const changed = () => {
        queryClient.invalidateQueries({ queryKey: key });
        queryClient.invalidateQueries({ queryKey: ['organization'] });
    };
    const invite = useMutation({
        mutationFn: () => organizationApi.invite(organizationId, names),
        onSuccess: r => {
            setResult(r);
            // What was refused stays, to be corrected.
            setText(r.refused.filter(x => x.code === 'unknown').map(x => x.username).join('\n'));
            changed();
            if (r.joined.length > 0) {
                queryClient.invalidateQueries({ queryKey: ['organization-requests'] });
                queryClient.invalidateQueries({ queryKey: ['me-badges'] });
            }
        },
        onError: error => toast.error(organizationError(error, t, t('invite.failed'))),
    });
    const withdraw = useMutation({
        mutationFn: (i: Invitation) => organizationApi.withdrawInvitation(organizationId, i.id),
        onError: error => toast.error(organizationError(error, t, t('invite.withdrawFailed'))),
        onSettled: changed,
    });
    return (
        <div className="space-y-4">
            <form className="space-y-3 rounded-xl border bg-card p-4" onSubmit={e => { e.preventDefault(); if (names.length > 0 && names.length <= MAX_INVITED) invite.mutate(); }}>
                <label htmlFor="invite-names" className="block font-medium">{t('invite.label')}</label>
                <Textarea id="invite-names" rows={3} value={text} onChange={e => { setText(e.target.value); setResult(null); }} autoCapitalize="none" spellCheck={false}
                    placeholder={t('invite.placeholder')} aria-describedby="invite-hint" />
                <p id="invite-hint" className="text-sm text-muted-foreground">{t('invite.hint')}</p>
                <div className="flex flex-wrap items-center gap-3">
                    <Button type="submit" loading={invite.isPending} disabled={names.length === 0 || names.length > MAX_INVITED}>
                        {!invite.isPending && <Send size={16} aria-hidden />}{t('invite.send', { count: names.length })}
                    </Button>
                    {names.length > MAX_INVITED && <p role="alert" className="text-sm text-destructive">{t('invite.tooMany', { max: MAX_INVITED })}</p>}
                </div>
                <div role="status" className="space-y-1 text-sm">
                    {result && result.invited.length > 0 && <p className="text-success">{t('invite.sent', { names: result.invited.join(', ') })}</p>}
                    {result && result.joined.length > 0 && <p className="text-success">{t('invite.joined', { names: result.joined.join(', ') })}</p>}
                    {result?.refused.map(r => <p key={r.username} className="text-destructive [overflow-wrap:anywhere]"><b>{r.username}</b>: {t(`invite.refused.${r.code}`)}</p>)}
                </div>
            </form>
            {isError ? <ErrorState message={t('invite.loadFailed')} onRetry={() => refetch()} />
                : !data ? <Skeleton className="h-24 w-full" />
                    : data.length === 0 ? <p className="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground">{t('invite.none')}</p>
                        : (
                            <ul className="divide-y rounded-xl border bg-card">
                                {data.map(i => (
                                    <li key={i.id} className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-3">
                                        <div className="min-w-0 flex-1 basis-48">
                                            <p className="font-medium [overflow-wrap:anywhere]">{i.username}</p>
                                            <p className="text-sm text-muted-foreground">
                                                {t('invite.by', { user: i.invited_by, date: formatDate(i.sent_at) })}
                                                {i.state === 'waiting' && ` · ${t('invite.until', { date: formatDate(i.expires_at, 'short') })}`}
                                            </p>
                                        </div>
                                        <Badge variant={VARIANTS[i.state]}>{t(`invite.states.${i.state}`)}</Badge>
                                        {i.state === 'waiting' && <Button type="button" variant="outline" className="min-h-10" disabled={withdraw.isPending} onClick={() => withdraw.mutate(i)}>{t('invite.withdraw')}</Button>}
                                    </li>
                                ))}
                            </ul>
                        )}
        </div>
    );
}
