'use client';

import { useId, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { ErrorState } from '@/components/ui/ErrorState';
import { Skeleton } from '@/components/ui/Skeleton';
import { Switch } from '@/components/ui/Switch';
import { formatDateTime } from '@/lib/date';
import { errorCode, organizationApi, organizationError, type OrganizationPrivacy } from '@/lib/organizations';
import { Link } from '@/navigation';

/** "Private group" and "Do not accept requests to join". Each change is saved at once. */
export function PrivacySettings({ organizationId, name, onSaved }: { organizationId: number; name: string; onSaved?: (state: OrganizationPrivacy) => void }) {
    const t = useTranslations('Organization');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [warning, setWarning] = useState(false);
    const ids = useId();
    const key = ['organization-privacy', organizationId];
    const { data, isError, refetch, isFetching } = useQuery({ queryKey: key, queryFn: () => organizationApi.privacy(organizationId), staleTime: 0 });
    const change = useMutation({
        mutationFn: (c: Parameters<typeof organizationApi.setPrivacy>[1]) => organizationApi.setPrivacy(organizationId, c),
        onSuccess: (state, c) => {
            queryClient.setQueryData(key, state);
            for (const k of ['organization', 'organizations', 'organization-requests', 'organization-overview', 'organization-problems', 'organization-contests', 'me-badges', 'admin-organizations', 'admin-organization']) {
                queryClient.invalidateQueries({ queryKey: [k] });
            }
            setWarning(false);
            toast.success(t(c.is_private === undefined ? 'saved' : c.is_private ? 'privacy.nowPrivate' : 'privacy.noLongerPrivate'));
            onSaved?.(state);
        },
        onError: error => {
            // The refusal of the warning brings the list as it is now, and the dialog stays.
            const state = (error as { response?: { data?: { state?: OrganizationPrivacy } } }).response?.data?.state;
            if (state) queryClient.setQueryData(key, state);
            else toast.error(organizationError(error, t, t('saveFailed')));
        },
    });
    if (!data) return isError ? <ErrorState message={t('privacy.loadFailed')} onRetry={() => refetch()} /> : <Skeleton className="h-40 w-full" />;

    const togglePrivate = async (on: boolean) => {
        if (on) {
            change.reset();
            void refetch(); // what would be closed now, not when the page was opened
            setWarning(true);
            return;
        }
        const { problems, contests } = data.reopening;
        const text = problems + contests > 0 ? t('privacy.offReopens', { name, problems, contests }) : t('privacy.offConfirm', { name });
        if (await confirm(text, { variant: 'warning', confirmText: t('privacy.turnOff') })) change.mutate({ is_private: false });
    };
    const paused = data.is_private || data.requests_paused;
    const { closing, blocked } = data;
    const refusal = errorCode(change.error);
    return (
        <section aria-labelledby={`${ids}-title`} className="rounded-md border bg-card">
            <h3 id={`${ids}-title`} className="px-4 pt-4 text-lg font-semibold sm:px-6">{t('privacy.title')}</h3>
            <div className="divide-y">
                <div className="flex items-start gap-4 px-4 py-4 sm:px-6">
                    <div className="min-w-0 flex-1">
                        <label htmlFor={`${ids}-private`} className="font-medium">{t('privacy.private')}</label>
                        <p id={`${ids}-private-hint`} className="text-sm text-muted-foreground">{t('privacy.privateHint')}</p>
                    </div>
                    <Switch id={`${ids}-private`} aria-describedby={`${ids}-private-hint`} checked={data.is_private} disabled={change.isPending} onCheckedChange={togglePrivate} />
                </div>
                <div className="flex items-start gap-4 px-4 py-4 sm:px-6">
                    <div className="min-w-0 flex-1">
                        <label htmlFor={`${ids}-paused`} className="font-medium">{t('privacy.paused')}</label>
                        <p id={`${ids}-paused-hint`} className="text-sm text-muted-foreground">
                            {t(data.is_private ? 'privacy.pausedByPrivate' : 'privacy.pausedHint')}
                            {data.waiting > 0 && ` ${t(paused ? 'privacy.waitingKept' : 'privacy.waitingWould', { count: data.waiting })}`}
                        </p>
                    </div>
                    <Switch id={`${ids}-paused`} aria-describedby={`${ids}-paused-hint`} checked={paused} disabled={data.is_private || change.isPending} onCheckedChange={requests_paused => change.mutate({ requests_paused })} />
                </div>
            </div>
            <Dialog open={warning} onOpenChange={open => { if (!open) setWarning(false); }}>
                <DialogContent className="max-w-lg">
                    <DialogHeader className="flex-col items-start justify-start gap-1">
                        <DialogTitle>{t(blocked.length > 0 ? 'privacy.blockedTitle' : 'privacy.warnTitle', { name })}</DialogTitle>
                        <DialogDescription>{t(blocked.length > 0 ? 'privacy.blockedText' : 'privacy.warnText')}</DialogDescription>
                    </DialogHeader>
                    {blocked.length > 0 ? (
                        <ul className="max-h-[40vh] divide-y overflow-y-auto rounded-md border">
                            {blocked.map(c => (
                                <li key={c.key} className="px-3 py-2">
                                    <Link href={`/contest/${c.key}`} className="font-medium text-primary underline underline-offset-4 [overflow-wrap:anywhere]">{c.name}</Link>
                                    <p className="text-sm text-muted-foreground">
                                        {c.running ? t('privacy.running', { end: formatDateTime(c.end_time) })
                                            : t('privacy.coming', { start: formatDateTime(c.start_time), end: formatDateTime(c.end_time) })}
                                    </p>
                                </li>
                            ))}
                        </ul>
                    ) : (
                        <div className="max-h-[50vh] space-y-3 overflow-y-auto text-sm">
                            <p className="font-medium">{t(closing.problems.length + closing.contests.length > 0 ? 'privacy.closes' : 'privacy.closesNothing')}</p>
                            <Closing title={t('privacy.problems', { count: closing.problems.length })} names={closing.problems.map(p => [p.code, p.name])} />
                            <Closing title={t('privacy.contests', { count: closing.contests.length })} names={closing.contests.map(c => [c.key, c.name])} />
                            {closing.virtual_runs > 0 && <p>{t('privacy.virtualRuns', { count: closing.virtual_runs })}</p>}
                            <p className="text-muted-foreground">{t('privacy.kept')}</p>
                        </div>
                    )}
                    {refusal === 'confirm' && <p role="alert" className="text-sm text-destructive">{t('errors.confirm')}</p>}
                    <DialogFooter>
                        <Button type="button" variant="outline" onClick={() => setWarning(false)}>{t(blocked.length > 0 ? 'privacy.close' : 'privacy.cancel')}</Button>
                        {blocked.length === 0 && (
                            <Button type="button" loading={change.isPending} disabled={isFetching} onClick={() => change.mutate({ is_private: true, confirm: closing.confirm })}>{t('privacy.turnOn')}</Button>
                        )}
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </section>
    );
}

function Closing({ title, names }: { title: string; names: [string, string][] }) {
    if (names.length === 0) return null;
    return (
        <div>
            <p>{title}</p>
            <ul className="mt-1 list-disc space-y-0.5 pl-5 text-muted-foreground">
                {names.map(([key, name]) => <li key={key} className="[overflow-wrap:anywhere]">{name}</li>)}
            </ul>
        </div>
    );
}
