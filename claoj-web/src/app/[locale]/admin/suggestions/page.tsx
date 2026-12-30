'use client';

import { useTranslations } from 'next-intl';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useAuth } from '@/components/providers/AuthProvider';
import { StateBadge } from '@/components/suggestions/StateBadge';
import { ErrorState } from '@/components/ui/ErrorState';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { Select } from '@/components/ui/Select';
import { Skeleton } from '@/components/ui/Skeleton';
import { useListParams } from '@/hooks/useListParams';
import api from '@/lib/api';
import { formatDate } from '@/lib/date';
import { buildListQuery } from '@/lib/listQuery';
import { hasPerm } from '@/lib/permissions';
import { reviewApi, type SuggestionKind } from '@/lib/suggestions';
import type { PaginatedList, SuggestedProblem } from '@/types';
import { Link } from '@/navigation';

const FILTERS = ['kind', 'state'] as const;
const PAGE_SIZE = 20;
const STATES = ['waiting', 'changes', 'accepted', 'declined', 'withdrawn'];
const KINDS: SuggestionKind[] = ['problem', 'exam', 'organization', 'org_problems'];

export default function AdminSuggestionsPage() {
    const t = useTranslations('Suggest');
    const { user } = useAuth();
    const { page, filters, setFilters, setPage } = useListParams(FILTERS);
    const query = buildListQuery(page, filters);
    const { data, error, refetch, isPlaceholderData } = useQuery({
        queryKey: ['admin-suggestions', query],
        queryFn: () => reviewApi.list(query),
        placeholderData: keepPreviousData,
    });
    const kinds = KINDS.filter(k => data?.waiting[k] !== undefined);

    return (
        <div className="space-y-5">
            <header className="space-y-1">
                <h1 className="text-2xl font-bold">{t('review.title')}</h1>
                <p className="text-sm text-muted-foreground">{t('review.subtitle')}</p>
            </header>
            <div className="grid gap-3 sm:grid-cols-[minmax(0,16rem)_minmax(0,16rem)]">
                <Select aria-label={t('review.kind')} value={filters.kind ?? ''} onChange={e => setFilters({ kind: e.target.value })}>
                    <option value="">{t('review.allKinds')}</option>
                    {kinds.map(k => <option key={k} value={k}>{t('review.kindCount', { kind: t(`kinds.${k}`), count: data!.waiting[k]! })}</option>)}
                </Select>
                <Select aria-label={t('review.state')} value={filters.state || 'waiting'} onChange={e => setFilters({ state: e.target.value === 'waiting' ? '' : e.target.value })}>
                    {STATES.map(s => <option key={s} value={s}>{t(`states.${s}`)}</option>)}
                </Select>
            </div>
            {error && !data ? <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />
                : !data ? <div role="status" aria-label={t('loading')} className="space-y-2">{[0, 1, 2].map(i => <Skeleton key={i} className="h-16 w-full" />)}</div>
                    : data.total === 0 ? <p className="rounded-md border border-dashed px-4 py-10 text-center text-sm text-muted-foreground">{t(filters.state ? 'review.none' : 'review.noneWaiting')}</p>
                        : (
                            <div className="space-y-4" aria-busy={isPlaceholderData}>
                                <ul className="divide-y rounded-md border bg-card">
                                    {data.data.map(s => (
                                        <li key={s.id} className="relative flex items-center gap-3 px-4 py-3 transition-colors hover:bg-muted/40">
                                            <div className="min-w-0 flex-1">
                                                <Link href={`/admin/suggestions/${s.id}`} className="font-medium [overflow-wrap:anywhere] after:absolute after:inset-0 after:content-['']">{s.title}</Link>
                                                <p className="text-sm text-muted-foreground">{t(`kinds.${s.kind}`)} · {s.author} · <span title={formatDate(s.sent_at, 'long')}>{formatDate(s.sent_at)}</span></p>
                                            </div>
                                            <StateBadge row={s} />
                                        </li>
                                    ))}
                                </ul>
                                {data.total > PAGE_SIZE && <PaginationBar page={page} total={data.total} pageSize={PAGE_SIZE} onPageChange={setPage} />}
                            </div>
                        )}
            {hasPerm(user, 'judge.manage_suggestions') && !filters.state && (!filters.kind || filters.kind === 'problem') && page === 1 && <OldSuggestions />}
        </div>
    );
}

/** Hidden problems suggested before suggestions had a page of their own. */
function OldSuggestions() {
    const t = useTranslations('Suggest.review');
    const { data } = useQuery({
        queryKey: ['suggested-problems'],
        queryFn: async () => (await api.get<PaginatedList<SuggestedProblem>>('/problems/suggest?page=1&page_size=100')).data,
    });
    if (!data?.data.length) return null;
    return (
        <section aria-labelledby="old-suggestions" className="space-y-2">
            <h2 id="old-suggestions" className="font-semibold">{t('old')}</h2>
            <p className="text-sm text-muted-foreground">{t('oldHint')}</p>
            <ul className="divide-y rounded-md border bg-card">
                {data.data.map(p => (
                    <li key={p.code} className="relative px-4 py-3 transition-colors hover:bg-muted/40">
                        <Link href={`/admin/problems/${p.code}/edit`} className="font-medium [overflow-wrap:anywhere] after:absolute after:inset-0 after:content-['']">{p.code} — {p.name}</Link>
                        <p className="text-sm text-muted-foreground">{p.suggester}</p>
                    </li>
                ))}
            </ul>
        </section>
    );
}
