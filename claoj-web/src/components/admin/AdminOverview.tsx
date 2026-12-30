'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { TrendTiles } from '@/components/overview/TrendTiles';
import { Waiting } from '@/components/overview/Waiting';
import { ErrorState } from '@/components/ui/ErrorState';
import { Skeleton } from '@/components/ui/Skeleton';
import { formatDate } from '@/lib/date';
import { overviewApi } from '@/lib/overview';
import { Link } from '@/navigation';

/** What waits for the viewer, and how much the site is used. */
export function AdminOverview() {
    const t = useTranslations('Overview');
    const [days, setDays] = useState(7);
    const { data, error, refetch, isPlaceholderData } = useQuery({
        queryKey: ['admin-overview', days],
        queryFn: () => overviewApi.admin(days),
        placeholderData: keepPreviousData,
        refetchInterval: 60_000,
    });
    if (error && !data) return <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />;
    if (!data) return <div role="status" aria-label={t('loading')} className="grid gap-3 md:grid-cols-3">{[0, 1, 2].map(i => <Skeleton key={i} className="h-36" />)}</div>;
    const failed = data.failed_notices ?? [];
    return (
        <div className="space-y-6">
            <section aria-labelledby="waiting" className="space-y-3">
                <h2 id="waiting" className="font-semibold">{t('waiting')}</h2>
                <Waiting groups={[...data.waiting, ...(data.reminders ?? [])]} />
            </section>
            {data.trends && <TrendTiles trends={data.trends} days={days} onDays={setDays} busy={isPlaceholderData} />}
            {failed.length > 0 && (
                <details className="rounded-md border border-warning/50 bg-warning/10 px-4 py-2 text-sm">
                    <summary className="flex min-h-10 cursor-pointer items-center font-medium">{t('failedNotices', { count: failed.length })}</summary>
                    <ul className="space-y-2 pb-2">
                        {failed.map((n, i) => (
                            <li key={i} className="[overflow-wrap:anywhere]">
                                <Link href={n.link} className="underline underline-offset-4">{n.title}</Link>
                                <span className="text-muted-foreground"> · {formatDate(n.created_at)} · {n.error}</span>
                            </li>
                        ))}
                    </ul>
                </details>
            )}
        </div>
    );
}
