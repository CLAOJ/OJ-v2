'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Badge } from '@/components/ui/Badge';
import { ErrorState } from '@/components/ui/ErrorState';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { Skeleton } from '@/components/ui/Skeleton';
import { formatDate } from '@/lib/date';
import { suggestionApi } from '@/lib/suggestions';
import { Link } from '@/navigation';
import { StateBadge } from './StateBadge';

const PAGE_SIZE = 10;

/** What the reader suggested, newest first. */
export function MySuggestions() {
    const t = useTranslations('Suggest');
    const [page, setPage] = useState(1);
    const { data, error, refetch } = useQuery({
        queryKey: ['my-suggestions', page],
        queryFn: () => suggestionApi.mine(page),
        placeholderData: keepPreviousData,
        // An answer may have been looked at since.
        staleTime: 0,
    });
    return (
        <section aria-labelledby="my-suggestions" className="space-y-3">
            <h2 id="my-suggestions" className="text-lg font-semibold">{t('mine')}</h2>
            {error && !data ? <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />
                : !data ? <div role="status" aria-label={t('loading')} className="space-y-2">{[0, 1].map(i => <Skeleton key={i} className="h-14 w-full" />)}</div>
                    : data.total === 0 ? <p className="rounded-md border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">{t('mineEmpty')}</p>
                        : (
                            <>
                                <ul className="divide-y rounded-md border bg-card">
                                    {data.data.map(s => (
                                        <li key={s.id} className="relative flex items-center gap-3 px-4 py-3 transition-colors hover:bg-muted/40">
                                            <div className="min-w-0 flex-1">
                                                <Link href={`/suggest/${s.id}`} prefetch={false} className="font-medium [overflow-wrap:anywhere] after:absolute after:inset-0 after:content-['']">{s.title}</Link>
                                                <p className="text-xs text-muted-foreground">{t(`kinds.${s.kind}`)} · {formatDate(s.sent_at)}</p>
                                            </div>
                                            {s.unseen && <Badge variant="destructive" className="shrink-0">{t('unseen')}</Badge>}
                                            <StateBadge row={s} />
                                        </li>
                                    ))}
                                </ul>
                                {data.total > PAGE_SIZE && <PaginationBar page={page} total={data.total} pageSize={PAGE_SIZE} onPageChange={setPage} />}
                            </>
                        )}
        </section>
    );
}
