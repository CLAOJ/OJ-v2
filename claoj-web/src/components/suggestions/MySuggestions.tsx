'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { Plus } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { ErrorState } from '@/components/ui/ErrorState';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { Skeleton } from '@/components/ui/Skeleton';
import { suggestionApi } from '@/lib/suggestions';
import { Link } from '@/navigation';
import { SuggestionItem } from './SuggestionItem';

const PAGE_SIZE = 10;
const button = 'inline-flex min-h-11 items-center justify-center gap-2 rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/90 sm:min-h-9';

/** The page with the problems and exams that the reader suggested, what they have to change first. */
export function MySuggestions() {
    const t = useTranslations('Suggest');
    const { user, loading } = useAuth();
    const [page, setPage] = useState(1);
    const { data, error, refetch } = useQuery({
        queryKey: ['my-suggestions', page],
        queryFn: () => suggestionApi.mine(page),
        enabled: !!user,
        placeholderData: keepPreviousData,
        // An answer may have been looked at since.
        staleTime: 0,
    });
    const suggest = <Link href="/suggest" className={button}><Plus size={16} aria-hidden />{t('suggestNew')}</Link>;
    const list = () => {
        if (!user && !loading) {
            return (
                <div className="space-y-3 rounded-md border bg-card p-6 text-sm">
                    <p>{t('mineSignIn')}</p>
                    <Link href={`/login?next=${encodeURIComponent('/suggest/mine')}`} className={button}>{t('signIn')}</Link>
                </div>
            );
        }
        if (error && !data) return <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />;
        if (!data) return <div role="status" aria-label={t('loading')} className="space-y-2">{[0, 1, 2].map(i => <Skeleton key={i} className="h-14 w-full" />)}</div>;
        if (data.total === 0) return <div className="space-y-4 rounded-md border border-dashed px-4 py-8 text-center text-sm"><p className="text-muted-foreground">{t('mineEmpty')}</p>{suggest}</div>;
        return (
            <>
                <ul className="divide-y rounded-md border bg-card">
                    {data.data.map(s => <SuggestionItem key={s.id} row={s} kind={t(`kinds.${s.kind}`)} />)}
                </ul>
                {data.total > PAGE_SIZE && <PaginationBar page={page} total={data.total} pageSize={PAGE_SIZE} onPageChange={setPage} />}
            </>
        );
    };
    return (
        <div className="mx-auto max-w-3xl space-y-5 pb-20 lg:mt-4">
            <header className="flex flex-wrap items-center justify-between gap-3">
                <h1 className="text-2xl font-semibold tracking-tight md:text-3xl">{t('mine')}</h1>
                {!!data?.total && suggest}
            </header>
            {list()}
        </div>
    );
}
