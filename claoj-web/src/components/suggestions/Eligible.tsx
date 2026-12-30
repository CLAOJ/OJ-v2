'use client';

import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { CheckCircle2, X } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { Skeleton } from '@/components/ui/Skeleton';
import { suggestionApi, type Eligibility, type OfferedKind } from '@/lib/suggestions';
import { Link } from '@/navigation';

/** Shows the form to who may use it, and the requirement to everyone else. */
export function Eligible({ kind, next, children }: {
    kind: OfferedKind;
    /** Where to come back to after signing in. */
    next: string;
    children: (eligibility: Eligibility, user: string) => React.ReactNode;
}) {
    const t = useTranslations('Suggest');
    const tEntry = useTranslations('SuggestEntry');
    const { user, loading } = useAuth();
    const { data, error, refetch } = useQuery({ queryKey: ['suggestion-eligibility'], queryFn: suggestionApi.eligibility, enabled: !loading, staleTime: 60_000 });
    if (error && !data) return <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />;
    if (loading || !data || (user && !data.signed_in)) return <div role="status" aria-label={t('loading')}><Skeleton className="h-96 w-full" /></div>;
    const mine = data[kind];
    const rating = kind === 'organization' ? data.rules.organization_rating : data.rules.min_rating;
    if (user && (mine.ok || !['not_eligible', 'restricted', 'admin_limit'].includes(mine.reason))) return children(data, user.username);
    return (
        <div className="space-y-3 rounded-md border bg-card p-6 text-sm">
            <p className="text-base font-medium">{mine.reason === 'restricted' || mine.reason === 'admin_limit' ? tEntry(mine.reason) : tEntry(`needs.${kind}`, { rating })}</p>
            {user ? mine.reason === 'not_eligible' && (
                <>
                    <p className="text-muted-foreground">
                        {data.rating == null ? tEntry('unrated') : data.rating < rating ? tEntry('youHave', { rating: data.rating, missing: rating - data.rating }) : tEntry('noContest')}
                    </p>
                    <Link href="/contests" className="inline-flex min-h-11 items-center font-medium text-primary underline underline-offset-4 sm:min-h-0">{t('toContests')}</Link>
                </>
            ) : (
                <Link href={`/login?next=${encodeURIComponent(next)}`} className="inline-flex min-h-11 items-center rounded-md bg-primary px-4 font-medium text-primary-foreground hover:bg-primary/90 sm:min-h-9">
                    {tEntry('signIn')}
                </Link>
            )}
        </div>
    );
}

export function SentNote({ id, onClose }: { id: number; onClose: () => void }) {
    const t = useTranslations('Suggest');
    return (
        <div role="status" className="flex items-start gap-3 rounded-md border border-success/40 bg-success/10 px-4 py-3 text-sm">
            <CheckCircle2 size={18} aria-hidden className="mt-0.5 shrink-0 text-success" />
            <p className="flex-1">{t('sent')} <Link href={`/suggest/${id}`} className="font-medium text-primary underline underline-offset-4">{t('viewSent')}</Link> · <Link href="/suggest/mine" className="font-medium text-primary underline underline-offset-4">{t('mine')}</Link></p>
            <Button type="button" variant="ghost" size="icon" className="-my-2 -mr-2" aria-label={t('close')} onClick={onClose}><X size={16} /></Button>
        </div>
    );
}
