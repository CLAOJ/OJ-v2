'use client';

import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowLeft, Pencil } from 'lucide-react';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { History } from '@/components/suggestions/History';
import { OrganizationForm } from '@/components/suggestions/OrganizationForm';
import { RightForm } from '@/components/suggestions/RightForm';
import { StateBadge } from '@/components/suggestions/StateBadge';
import { SuggestForm } from '@/components/suggestions/SuggestForm';
import { SuggestionContent } from '@/components/suggestions/SuggestionContent';
import { useErrorText } from '@/components/suggestions/form';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Skeleton } from '@/components/ui/Skeleton';
import { formatDate } from '@/lib/date';
import { resultHref, suggestionApi, suggestionError } from '@/lib/suggestions';
import { Link } from '@/navigation';

/** One suggestion, for its author. */
export default function SuggestionPageContent({ id }: { id: string }) {
    const t = useTranslations('Suggest');
    const text = useErrorText();
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const { user } = useAuth();
    const [editing, setEditing] = useState(false);
    const [withdrawing, setWithdrawing] = useState(false);
    const { data, error, refetch } = useQuery({ queryKey: ['suggestion', id], queryFn: () => suggestionApi.detail(id), retry: false });
    const mine = !!data?.mine;
    // Opening it marked its notifications as read.
    useEffect(() => {
        if (mine) for (const key of ['me-badges', 'notifications']) void queryClient.invalidateQueries({ queryKey: [key] });
    }, [mine, queryClient]);
    const { data: eligibility } = useQuery({ queryKey: ['suggestion-eligibility'], queryFn: suggestionApi.eligibility, enabled: !!user, staleTime: 60_000 });

    const ofOrganization = data?.suggestion.kind === 'organization' || data?.suggestion.kind === 'org_problems';
    const back = (
        <Link href={ofOrganization ? '/organizations#mine' : '/suggest/mine'} className="inline-flex min-h-11 items-center gap-2 text-sm text-muted-foreground hover:text-foreground sm:min-h-0">
            <ArrowLeft size={16} aria-hidden />{t(ofOrganization ? 'backOrganizations' : 'back')}
        </Link>
    );
    const frame = (content: React.ReactNode) => <div className="mx-auto max-w-3xl space-y-5 pb-20 lg:mt-4">{back}{content}</div>;

    if (!data) {
        const missing = (error as { response?: { status?: number } } | null)?.response?.status === 404;
        return frame(missing ? <p className="rounded-md border bg-card p-6">{t('notFound')}</p>
            : error ? <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />
                : <div role="status" aria-label={t('loading')}><Skeleton className="h-96 w-full" /></div>);
    }

    const s = data.suggestion;
    const open = data.mine && (s.state === 'waiting' || s.state === 'changes');
    const saved = () => {
        setEditing(false);
        queryClient.invalidateQueries({ queryKey: ['suggestion', id] });
        toast.success(t('saved'));
        window.scrollTo({ top: 0 });
    };
    const withdraw = async () => {
        if (!(await confirm(t('withdrawConfirm'), { variant: 'warning', confirmText: t('withdraw') }))) return;
        setWithdrawing(true);
        try {
            await suggestionApi.withdraw(s.id);
            queryClient.invalidateQueries({ queryKey: ['my-suggestions'] });
            queryClient.invalidateQueries({ queryKey: ['suggestion-eligibility'] });
        } catch (err) {
            toast.error(text(suggestionError(err)));
        } finally {
            await refetch();
            setWithdrawing(false);
        }
    };

    return frame(
        <>
            <header className="space-y-1">
                <div className="flex flex-wrap items-start gap-x-3 gap-y-1">
                    <h1 className="text-2xl font-semibold tracking-tight [overflow-wrap:anywhere]">{s.title}</h1>
                    <span className="mt-1.5"><StateBadge row={s} /></span>
                </div>
                <p className="text-sm text-muted-foreground">{t(`kinds.${s.kind}`)} · {t('sentAt', { date: formatDate(s.sent_at, 'long') })}</p>
            </header>

            {s.comment && (
                <div className="rounded-md border border-warning/50 bg-warning/10 px-4 py-3 text-sm">
                    <p className="font-medium">{t('reviewerSays')}</p>
                    <p className="mt-1 whitespace-pre-wrap [overflow-wrap:anywhere]">{s.comment}</p>
                </div>
            )}
            {s.state === 'accepted' && (
                <div className="rounded-md border border-success/40 bg-success/10 px-4 py-3 text-sm">
                    <p>{t(s.kind === 'organization' && s.public ? 'acceptedOrganization' : s.kind === 'org_problems' && s.public ? 'acceptedRight' : s.editable ? 'acceptedDraft' : s.public ? 'acceptedPublic' : 'acceptedHidden')}</p>
                    {(s.editable || s.public) && <Link href={resultHref(s, s.editable)} className="mt-1 inline-flex min-h-11 items-center font-medium text-primary underline underline-offset-4 sm:min-h-0">
                        {t(s.editable ? 'openDraft' : 'openResult')}
                    </Link>}
                </div>
            )}
            {open && !editing && (
                <div className="flex flex-wrap gap-2">
                    <Button type="button" onClick={() => setEditing(true)}><Pencil size={16} aria-hidden />{t('edit')}</Button>
                    <Button type="button" variant="outline" loading={withdrawing} disabled={withdrawing} onClick={withdraw}>{t('withdraw')}</Button>
                </div>
            )}
            {!data.mine && data.reviewer && <Link href={`/admin/suggestions/${s.id}`} className="font-medium text-primary underline underline-offset-4">{t('toReview')}</Link>}

            {editing && user ? (
                <>
                    {s.kind === 'org_problems'
                        ? <div className="rounded-md border bg-card p-4 sm:p-6"><RightForm key={data.version} organizationId={data.content.right?.organization_id ?? 0} sent={data} onSent={saved} /></div>
                        : s.kind === 'organization'
                        ? <OrganizationForm key={data.version} user={user.username} eligibility={eligibility} sent={data} onSent={saved} />
                        : <SuggestForm key={data.version} kind={s.kind} user={user.username} sent={data} onSent={saved} />}
                    <Button type="button" variant="ghost" onClick={() => setEditing(false)}>{t('cancelEdit')}</Button>
                </>
            ) : (
                <section className="rounded-md border bg-card p-4 sm:p-6"><SuggestionContent detail={data} /></section>
            )}
            <History events={data.events} />
        </>,
    );
}
