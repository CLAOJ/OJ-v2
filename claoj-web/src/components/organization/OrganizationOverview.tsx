'use client';

import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { keepPreviousData, useQuery, useQueryClient } from '@tanstack/react-query';
import { TrendTiles } from '@/components/overview/TrendTiles';
import { Waiting } from '@/components/overview/Waiting';
import { ErrorState } from '@/components/ui/ErrorState';
import { Skeleton } from '@/components/ui/Skeleton';
import { overviewApi } from '@/lib/overview';

/** What waits in the organization, and whether its members are active. */
export function OrganizationOverview({ organizationId }: { organizationId: number }) {
    const t = useTranslations('Overview');
    const [days, setDays] = useState(7);
    const { data, error, refetch, isPlaceholderData } = useQuery({
        queryKey: ['organization-overview', organizationId, days],
        queryFn: () => overviewApi.organization(organizationId, days),
        placeholderData: keepPreviousData,
        staleTime: 0,
        retry: false,
    });
    const queryClient = useQueryClient();
    const loaded = !!data;
    // Opening it marked the decisions on the right to create problems as read.
    useEffect(() => {
        if (loaded) for (const key of ['me-badges', 'notifications']) void queryClient.invalidateQueries({ queryKey: [key] });
    }, [loaded, queryClient]);
    if (error && !data) return <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />;
    if (!data) return <div role="status" aria-label={t('loading')}><Skeleton className="h-40 w-full" /></div>;
    return (
        <div className="space-y-6">
            <section aria-labelledby="waiting" className="space-y-3">
                <h2 id="waiting" className="font-semibold">{t('waiting')}</h2>
                <Waiting groups={data.waiting} className="md:grid-cols-1 xl:grid-cols-1" />
            </section>
            <TrendTiles trends={data.trends} days={days} onDays={setDays} busy={isPlaceholderData} />
        </div>
    );
}
