'use client';

import { useState } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { ErrorState } from '@/components/ui/ErrorState';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { Skeleton } from '@/components/ui/Skeleton';
import { updatesApi, type SiteUpdate } from '@/lib/updates';
import type { PaginatedList } from '@/types';
import { UpdateEntry } from './UpdateEntry';

export const UPDATES_PER_PAGE = 10;

export function UpdateList({ initial }: { initial?: PaginatedList<SiteUpdate> }) {
    const t = useTranslations('Updates');
    const [page, setPage] = useState(1);
    const { data, isLoading, error, refetch } = useQuery({
        queryKey: ['updates', page],
        queryFn: () => updatesApi.list(page, UPDATES_PER_PAGE),
        initialData: page === 1 ? initial : undefined,
        placeholderData: keepPreviousData,
    });
    return (
        <div className="mx-auto max-w-3xl space-y-6">
            <header className="space-y-1">
                <h1 className="text-3xl font-semibold tracking-tight">{t('title')}</h1>
                <p className="text-muted-foreground">{t('subtitle')}</p>
            </header>
            {isLoading ? <Skeleton className="h-40 w-full rounded-md" />
                : error ? <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />
                    : !data?.data.length ? <p className="rounded-md border border-dashed p-8 text-center text-muted-foreground">{t('empty')}</p>
                        : data.data.map(u => <UpdateEntry key={u.id} update={u} linked />)}
            {(data?.total ?? 0) > UPDATES_PER_PAGE && <PaginationBar page={page} onPageChange={setPage} total={data?.total} pageSize={UPDATES_PER_PAGE} />}
        </div>
    );
}
