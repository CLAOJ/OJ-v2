'use client';

import { useEffect, useState } from 'react';
import { useTranslations } from 'next-intl';
import { CheckCircle2, Search } from 'lucide-react';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { SuggestEntry } from '@/components/common/SuggestEntry';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { Select } from '@/components/ui/Select';
import { Skeleton } from '@/components/ui/Skeleton';
import { useDebounce } from '@/hooks/useDebounce';
import { useListParams } from '@/hooks/useListParams';
import { EXAM_FILTERS, EXAM_PAGE_SIZE, examApi, rememberExamList, type ExamList, type ExamListItem } from '@/lib/exams';
import { buildListQuery } from '@/lib/listQuery';
import { usePersonalQuery } from '@/lib/personalQuery';
import { cn, formatPts } from '@/lib/utils';
import { Link } from '@/navigation';

const years = (first: number, last: number) => (first === last ? `${first}` : `${first}–${last}`);

export default function ExamsPageContent({ initial, initialQuery }: { initial: ExamList | null; initialQuery: string }) {
    const t = useTranslations('Exams');
    const { page, filters, setFilters, setPage, reset } = useListParams(EXAM_FILTERS);
    const query = buildListQuery(page, filters);
    const { data, personal, stale, error, retry } = usePersonalQuery(
        ['exams', query], () => examApi.list(query), query === initialQuery ? initial : null, { keepPrevious: true },
    );
    // Points hint at the difficulty: hidden on every visit, as on the problem list.
    const [showPoints, setShowPoints] = useState(false);

    useEffect(() => rememberExamList(query), [query]);

    // The field answers at once; the address, and with it the list, follows.
    const inAddress = filters.search ?? '';
    const [search, setSearch] = useState(inAddress);
    const [seen, setSeen] = useState(inAddress);
    if (inAddress !== seen) {
        setSeen(inAddress);
        if (inAddress !== search.trim()) setSearch(inAddress);
    }
    const settled = useDebounce(search, 300);
    useEffect(() => {
        // Not while typing, and not when the address was what changed.
        if (settled === search && search.trim() !== inAddress) setFilters({ search: search.trim() });
    }, [settled, search, inAddress, setFilters]);

    const clearSearch = () => { setSearch(''); setFilters({ search: '' }); };
    const clearAll = () => { setSearch(''); reset(); };
    const filtered = !!(filters.category || filters.year || filters.place);
    const allExams = data?.categories.reduce((n, c) => n + c.count, 0);

    const category = (slug: string, name: string, count: number | undefined, detail?: string) => {
        const active = (filters.category ?? '') === slug;
        return (
            <button key={slug} type="button" aria-pressed={active}
                onClick={() => setFilters({ category: active ? '' : slug })}
                className={cn(
                    'flex min-h-11 w-full items-center justify-between gap-2 rounded-md border px-3 py-1.5 text-left text-sm transition-colors lg:border-transparent',
                    active ? 'border-primary bg-primary/10 text-primary lg:border-primary' : 'bg-card hover:bg-muted lg:bg-transparent',
                    // Phones: once a category is chosen the list should come first.
                    filters.category && !active && slug && 'max-lg:hidden',
                )}
            >
                <span className="min-w-0">
                    <span className="block font-medium">{name}</span>
                    {detail && <span className="block text-xs text-muted-foreground tabular-nums">{detail}</span>}
                </span>
                <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{count}</span>
            </button>
        );
    };

    return (
        <div className="space-y-4">
            <header className="flex flex-wrap items-end justify-between gap-3">
                <div className="space-y-1">
                    <h1 className="text-3xl font-bold">{t('title')}</h1>
                    <p className="text-muted-foreground">{t('subtitle')}</p>
                </div>
                <SuggestEntry kind="exam" popover />
            </header>

            <div className="flex flex-col gap-4 lg:flex-row lg:items-start">
                {data && (data.categories.length > 0 || inAddress || filtered) && (
                    <nav aria-label={t('categories')} className="grid shrink-0 grid-cols-2 gap-2 lg:w-60 lg:grid-cols-1 lg:gap-1">
                        {category('', t('allCategories'), allExams)}
                        {data.categories.map(c => category(c.slug, c.name, c.count, c.count ? years(c.first_year, c.last_year) : undefined))}
                    </nav>
                )}

                <div className="min-w-0 flex-1 space-y-4">
                    <div className="grid grid-cols-2 gap-2 md:grid-cols-[minmax(0,1fr)_9rem_13rem]">
                        <div className="relative col-span-2 md:col-span-1">
                            <Search aria-hidden className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={16} />
                            <input type="search" enterKeyHint="search" value={search} onChange={e => setSearch(e.target.value)}
                                placeholder={t('searchPlaceholder')} aria-label={t('search')}
                                className="h-11 w-full rounded-xl border border-input bg-card pl-9 pr-3 text-base outline-none focus:ring-2 focus:ring-ring sm:h-10 sm:text-sm" />
                        </div>
                        <Select aria-label={t('year')} value={filters.year ?? ''} onChange={e => setFilters({ year: e.target.value })}>
                            <option value="">{t('allYears')}</option>
                            {data?.years.map(y => <option key={y.year} value={y.year}>{y.year} ({y.count})</option>)}
                        </Select>
                        <Select aria-label={t('place')} value={filters.place ?? ''} onChange={e => setFilters({ place: e.target.value })}>
                            <option value="">{t('allPlaces')}</option>
                            {data?.places.map(p => (
                                <option key={p.code} value={p.code}>
                                    {p.merged_into ? t('formerPlace', { name: p.name, into: p.merged_into }) : p.name} ({p.count})
                                </option>
                            ))}
                        </Select>
                    </div>

                    <div className="flex flex-wrap items-center justify-between gap-x-4 text-sm text-muted-foreground">
                        <span role="status">{data && t('found', { count: data.total })}</span>
                        <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
                        <label className="flex items-center gap-2">
                            <span className="whitespace-nowrap">{t('sort')}</span>
                            <Select value={filters.sort ?? ''} onChange={e => setFilters({ sort: e.target.value })} className="w-auto">
                                <option value="">{t('sortNewest')}</option>
                                <option value="takers">{t('sortTakers')}</option>
                            </Select>
                        </label>
                        <label className="flex min-h-11 cursor-pointer items-center gap-2 sm:min-h-0">
                            <input type="checkbox" className="h-4 w-4 accent-primary" checked={showPoints} onChange={e => setShowPoints(e.target.checked)} />
                            {t('showPoints')}
                        </label>
                        </div>
                    </div>

                    {error && <ErrorState message={t('loadError')} onRetry={retry} />}
                    {!data ? (
                        !error && (
                            <div role="status" aria-label={t('loading')} className="space-y-2">
                                {Array.from({ length: 6 }, (_, i) => <Skeleton key={i} className="h-16 w-full rounded-md" />)}
                            </div>
                        )
                    ) : data.total === 0 ? (
                        <Card className="space-y-3 p-6 text-center">
                            <p>{t(inAddress || filtered ? 'nothingFound' : 'empty')}</p>
                            <div className="flex flex-wrap justify-center gap-2">
                                {inAddress && filtered && <Button variant="outline" onClick={clearSearch}>{t('clearSearch')}</Button>}
                                {(inAddress || filtered) && <Button variant="outline" onClick={clearAll}>{t(filtered ? 'clearFilters' : 'clearSearch')}</Button>}
                            </div>
                        </Card>
                    ) : (
                        <div className={cn('space-y-4 transition-opacity', stale && 'opacity-60')} aria-busy={stale}>
                            <ul className="divide-y rounded-md border bg-card">
                                {data.data.map(e => <ExamRow key={e.slug} exam={e} personal={personal} showPoints={showPoints} />)}
                            </ul>
                            {(data.total > EXAM_PAGE_SIZE || page > 1) && (
                                <PaginationBar page={page} total={data.total} pageSize={EXAM_PAGE_SIZE}
                                    onPageChange={p => { setPage(p); window.scrollTo({ top: 0 }); }} />
                            )}
                        </div>
                    )}
                </div>
            </div>
        </div>
    );
}

function ExamRow({ exam, personal, showPoints }: { exam: ExamListItem; personal: boolean; showPoints: boolean }) {
    const t = useTranslations('Exams');
    const partial = exam.original_count !== null && exam.original_count > exam.problem_count;
    const done = personal && exam.solved_count === exam.problem_count;
    return (
        <li className="relative flex items-center gap-3 px-4 py-3 transition-colors hover:bg-muted/40">
            <div className="min-w-0 flex-1">
                <Link href={`/exams/${exam.slug}`} prefetch={false}
                    className="font-medium underline-offset-4 after:absolute after:inset-0 after:content-[''] hover:text-primary hover:underline">
                    {exam.name}
                </Link>
                <p className="text-sm text-muted-foreground">
                    {[
                        exam.category.name,
                        exam.place?.name ?? (exam.scope && t(`scope.${exam.scope}`)),
                        exam.year,
                        (partial ? t('partial', { count: exam.problem_count, total: exam.original_count! }) : t('problemCount', { count: exam.problem_count }))
                            .replaceAll(' ', '\u00a0'),
                        !!exam.taker_count && t('takers', { count: exam.taker_count }),
                        showPoints && t('pointsRange', {
                            range: exam.points_min === exam.points_max ? formatPts(exam.points_min) : `${formatPts(exam.points_min)}–${formatPts(exam.points_max)}`,
                        }),
                    ].filter(Boolean).join(' · ')}
                </p>
            </div>
            {personal && (
                <span className={cn('inline-flex shrink-0 items-center gap-1 text-sm tabular-nums', done ? 'font-medium text-success' : 'text-muted-foreground')}
                    title={t('solvedOf', { solved: exam.solved_count, total: exam.problem_count })}>
                    {done && <CheckCircle2 size={16} aria-hidden />}
                    <span aria-hidden>{exam.solved_count}/{exam.problem_count}</span>
                    <span className="sr-only">{t('solvedOf', { solved: exam.solved_count, total: exam.problem_count })}</span>
                </span>
            )}
        </li>
    );
}
