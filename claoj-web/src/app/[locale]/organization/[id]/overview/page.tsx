'use client';

import { useState } from 'react';
import { useParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { ArrowLeft, Code2, Globe, Settings } from 'lucide-react';
import { TrendTiles } from '@/components/overview/TrendTiles';
import { Waiting } from '@/components/overview/Waiting';
import { useAuth } from '@/components/providers/AuthProvider';
import { ErrorState } from '@/components/ui/ErrorState';
import { Skeleton } from '@/components/ui/Skeleton';
import { overviewApi } from '@/lib/overview';
import { hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';
import { parseLeadingId } from '@/utils/route';

/** Whether the members are active and what they ask, for the organization's administrators. */
export default function OrganizationOverviewPage() {
    const t = useTranslations('Overview');
    const { id: segment } = useParams<{ id: string }>();
    const id = Number(parseLeadingId(segment));
    const { user } = useAuth();
    const [days, setDays] = useState(7);
    const { data, error, refetch, isPlaceholderData } = useQuery({
        queryKey: ['organization-overview', id, days],
        queryFn: () => overviewApi.organization(id, days),
        placeholderData: keepPreviousData,
        retry: false,
    });
    const status = (error as { response?: { status?: number } } | null)?.response?.status;
    const shortcuts = [
        { href: `/organization/${segment}/problem/new`, label: t('newProblem'), icon: Code2, show: hasPerm(user, 'judge.create_organization_problem') },
        { href: `/organization/${segment}/contest/new`, label: t('newContest'), icon: Globe, show: hasPerm(user, 'judge.create_private_contest') },
        { href: `/organization/${segment}/manage`, label: t('manage'), icon: Settings, show: true },
    ].filter(s => s.show);
    return (
        <div className="mx-auto max-w-5xl space-y-6 pb-20 lg:mt-4">
            <Link href={`/organization/${segment}`} className="inline-flex min-h-11 items-center gap-2 text-sm text-muted-foreground hover:text-foreground sm:min-h-0">
                <ArrowLeft size={16} aria-hidden />{t('backToOrganization')}
            </Link>
            {error && !data ? (status === 403 || status === 404 || status === 401
                ? <p className="rounded-md border bg-card p-6">{t('notAllowed')}</p>
                : <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />
            ) : !data ? <div role="status" aria-label={t('loading')} className="space-y-3"><Skeleton className="h-10 w-72" /><Skeleton className="h-40 w-full" /></div> : (
                <>
                    <header className="flex flex-wrap items-end justify-between gap-3">
                        <h1 className="text-2xl font-semibold tracking-tight [overflow-wrap:anywhere]">{t('ofOrganization', { name: data.name })}</h1>
                        <div className="flex flex-wrap gap-2">
                            {shortcuts.map(s => (
                                <Link key={s.href} href={s.href} className="inline-flex h-11 items-center gap-1.5 rounded-md border bg-card px-3 text-sm font-medium hover:bg-muted sm:h-9"><s.icon size={16} aria-hidden />{s.label}</Link>
                            ))}
                        </div>
                    </header>
                    <section aria-labelledby="waiting" className="space-y-3">
                        <h2 id="waiting" className="font-semibold">{t('waiting')}</h2>
                        <Waiting groups={data.waiting} className="md:grid-cols-1 xl:grid-cols-1" />
                    </section>
                    <TrendTiles trends={data.trends} days={days} onDays={setDays} busy={isPlaceholderData} />
                </>
            )}
        </div>
    );
}
