'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Skeleton } from '@/components/ui/Skeleton';
import { Switch } from '@/components/ui/Switch';
import { organizationApi, organizationError } from '@/lib/organizations';
import type { OrganizationMember } from '@/types';

/** Who may write posts: all members or only those who run the organization, and who may not. */
export function PostingSettings({ organizationId, members }: { organizationId: number; members: OrganizationMember[] }) {
    const t = useTranslations('Organization');
    const queryClient = useQueryClient();
    const [name, setName] = useState('');
    const key = ['organization-posting', organizationId];
    const { data, isError, refetch } = useQuery({ queryKey: key, queryFn: () => organizationApi.posting(organizationId), staleTime: 0 });
    const change = useMutation({
        mutationFn: (c: Parameters<typeof organizationApi.setPosting>[1]) => organizationApi.setPosting(organizationId, c),
        onSuccess: (posting, c) => {
            queryClient.setQueryData(key, posting);
            queryClient.invalidateQueries({ queryKey: ['organization'] });
            if (c.ban) setName('');
        },
        onError: error => toast.error(organizationError(error, t, t('posting.failed'))),
    });
    if (isError) return <ErrorState message={t('posting.loadFailed')} onRetry={() => refetch()} />;
    if (!data) return <Skeleton className="h-40 w-full" />;
    return (
        <div className="space-y-4">
            <div className="flex items-start gap-4 rounded-xl border bg-card p-4">
                <div className="min-w-0 flex-1">
                    <label htmlFor="members-post" className="font-medium">{t('posting.all')}</label>
                    <p id="members-post-hint" className="text-sm text-muted-foreground">{t(data.members_post ? 'posting.allOn' : 'posting.allOff')}</p>
                </div>
                <Switch id="members-post" aria-describedby="members-post-hint" checked={data.members_post} disabled={change.isPending} onCheckedChange={members_post => change.mutate({ members_post })} />
            </div>
            <section aria-labelledby="banned" className="space-y-3 rounded-xl border bg-card p-4">
                <div>
                    <h3 id="banned" className="font-medium">{t('posting.banned')}</h3>
                    <p className="text-sm text-muted-foreground">{t('posting.bannedHint')}</p>
                </div>
                <form className="flex flex-wrap gap-2" onSubmit={e => { e.preventDefault(); if (name.trim()) change.mutate({ ban: [name.trim()] }); }}>
                    <Input list="ordinary-members" value={name} onChange={e => setName(e.target.value)} aria-label={t('posting.banLabel')} placeholder={t('posting.banLabel')}
                        autoCapitalize="none" autoComplete="off" spellCheck={false} className="flex-1 basis-48" />
                    <datalist id="ordinary-members">{members.filter(m => m.role === 'member' && !data.banned.includes(m.username)).map(m => <option key={m.id} value={m.username} />)}</datalist>
                    <Button type="submit" variant="outline" disabled={!name.trim() || change.isPending}>{t('posting.ban')}</Button>
                </form>
                {data.banned.length === 0 ? <p className="text-sm text-muted-foreground">{t('posting.nobody')}</p> : (
                    <ul className="divide-y rounded-md border">
                        {data.banned.map(user => (
                            <li key={user} className="flex items-center justify-between gap-3 px-3 py-2">
                                <span className="min-w-0 [overflow-wrap:anywhere]">{user}</span>
                                <Button type="button" variant="ghost" className="min-h-10" disabled={change.isPending} onClick={() => change.mutate({ unban: [user] })}>{t('posting.unban')}</Button>
                            </li>
                        ))}
                    </ul>
                )}
            </section>
        </div>
    );
}
