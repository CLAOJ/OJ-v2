'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { Problem, PaginatedList, ProblemTaxonomy } from '@/types';
import { useAuth } from '@/components/providers/AuthProvider';
import { StreakCalendar } from '@/components/streak/StreakCalendar';
import { hasPerm } from '@/lib/permissions';
import { buildProblemListParams, addProblemType, removeProblemType, defaultProblemListParams, DEFAULT_PROBLEM_PAGE_SIZE, TRENDING_LIMIT, POINTS_MAX, countActiveProblemFilters, shouldOpenFilterPanel } from '@/lib/problemFilters';
import { Skeleton } from '@/components/ui/Skeleton';
import { Link } from '@/navigation';
import { useState } from 'react';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { useDebounce } from '@/hooks/useDebounce';
import {
    Search,
    ChevronUp,
    ChevronDown,
    Flame,
    CheckCircle2,
    Gamepad2,
    RefreshCw,
    SlidersHorizontal,
    Lightbulb,
    X
} from 'lucide-react';
import { cn, formatPts } from '@/lib/utils';
import { PaginationBar } from '@/components/ui/PaginationBar';

/** Server-rendered first view (see page.tsx); any field may be missing if its fetch failed. */
export interface ProblemsInitialData {
    problems?: PaginatedList<Problem>;
    groups?: ProblemTaxonomy[];
    types?: ProblemTaxonomy[];
    hot?: Problem[];
}

export default function ProblemsPageContent({ initial = {} }: { initial?: ProblemsInitialData }) {
    const t = useTranslations('Problems');
    const tCommon = useTranslations('Common');
    const { user } = useAuth();
    const [search, setSearch] = useState('');
    const [status, setStatus] = useState<string>('all');
    const [group, setGroup] = useState<string>('');
    const [problemTypes, setProblemTypes] = useState<number[]>([]);
    const [hasEditorial, setHasEditorial] = useState(false);
    const [pointsMin, setPointsMin] = useState<number>(0);
    const [pointsMax, setPointsMax] = useState<number>(POINTS_MAX);
    const [sort, setSort] = useState<string>('date');
    const [order, setOrder] = useState<'asc' | 'desc'>('desc');
    const [page, setPage] = useState(1);
    const [pageSize, setPageSize] = useState<number>(DEFAULT_PROBLEM_PAGE_SIZE);
    // Typing and slider drags fire per step; query once the input settles.
    const debouncedSearch = useDebounce(search, 300);
    const debouncedPointsMax = useDebounce(pointsMax, 300);

    const listParams = buildProblemListParams({
        search: debouncedSearch,
        status: status !== 'all' ? status : '',
        group,
        types: problemTypes,
        hasEditorial,
        pointsMin,
        pointsMax: debouncedPointsMax >= POINTS_MAX ? null : debouncedPointsMax,
        sort,
        order,
        page,
        pageSize,
    }).toString();
    const isDefaultView = listParams === defaultProblemListParams().toString();
    const activeFilterCount = countActiveProblemFilters({
        search,
        status,
        group,
        types: problemTypes,
        hasEditorial,
        pointsMin,
        pointsMax,
    });

    // The server cannot know the viewport, so an unknown one counts as wide:
    // the panel ships open and a wide screen never moves. A narrow screen folds
    // once the media query answers, right after hydration. After that only
    // opening is automatic and only closing is the user's - a tap on the summary
    // is what writes `filtersOpenedByUser`, which keeps the panel open when the
    // last filter is cleared, while a panel that same tap closed still re-opens
    // for the next filter through the rule below.
    const isWideViewport = useMediaQuery('(min-width: 1024px)', true);
    const [filtersOpenedByUser, setFiltersOpenedByUser] = useState(false);
    const filtersOpen =
        filtersOpenedByUser || shouldOpenFilterPanel(isWideViewport, activeFilterCount > 0);

    const { data: problemData, isLoading } = useQuery({
        queryKey: ['problems', debouncedSearch, status, group, problemTypes, hasEditorial, pointsMin, debouncedPointsMax, sort, order, page, pageSize],
        queryFn: async () => {
            const res = await api.get<PaginatedList<Problem>>(`/problems?${listParams}`);
            return res.data;
        },
        // Server copy shows instantly; marked stale so per-user `is_solved`
        // is re-checked in the background with the browser's own session.
        initialData: isDefaultView ? initial.problems : undefined,
        initialDataUpdatedAt: 0,
    });

    // Filter vocabulary: v1 derives both selects from the full group/type tables.
    const { data: groups } = useQuery({
        // Distinct from the admin lists' ['problem-groups'] cache entry: this
        // one holds the public taxonomy array, not the admin paged response.
        queryKey: ['public-problem-groups'],
        queryFn: async () => {
            const res = await api.get<PaginatedList<ProblemTaxonomy>>('/problem-groups');
            return res.data.data;
        },
        initialData: initial.groups,
    });
    const { data: types } = useQuery({
        queryKey: ['public-problem-types'],
        queryFn: async () => {
            const res = await api.get<PaginatedList<ProblemTaxonomy>>('/problem-types');
            return res.data.data;
        },
        initialData: initial.types,
    });

    const { data: hotProblems } = useQuery({
        queryKey: ['hot-problems'],
        queryFn: async () => {
            const res = await api.get<PaginatedList<Problem>>(
                '/problems/trending'
            );
            return res.data.data.slice(0, TRENDING_LIMIT);
        },
        initialData: initial.hot,
    });

    const resetFilters = () => {
        setSearch('');
        setStatus('all');
        setGroup('');
        setProblemTypes([]);
        setHasEditorial(false);
        setPointsMin(0);
        setPointsMax(POINTS_MAX);
        setPage(1);
    };

    const toggleSort = (field: string) => {
        if (sort === field) {
            setOrder(order === 'asc' ? 'desc' : 'asc');
        } else {
            setSort(field);
            setOrder('asc');
        }
    };

    return (
        <div className="flex flex-col lg:flex-row gap-4 min-h-[calc(100vh-12rem)] mt-4">
            {/* Sidebar: calendar, actions, trending. Follows the scroll below the
                sticky navbar (h-16); scrolls inside itself on short viewports.
                On phones the list comes first, so this sits after it. */}
            <aside className="order-2 lg:order-none w-full lg:w-80 flex flex-col gap-4 shrink-0 lg:sticky lg:top-20 lg:self-start lg:max-h-[calc(100vh-6rem)] lg:overflow-y-auto">
                {user && <StreakCalendar username={user.username} />}

                {/* Random Problem Action */}
                <div className="space-y-2">
                    <Link
                        href="/problems/random"
                        className="w-full py-2 rounded-md border bg-card hover:bg-muted text-sm font-medium flex flex-col items-center justify-center transition-colors"
                    >
                        <span className="flex items-center gap-2">
                            <Gamepad2 size={16} />
                            {t('surpriseMe')}
                        </span>
                        <span className="text-xs font-normal text-muted-foreground">{t('surpriseMeHint')}</span>
                    </Link>
                    {/* v1 shows a "Suggest" tab in the problem list header
                        for holders of judge.suggest_new_problem. */}
                    {hasPerm(user, 'judge.suggest_new_problem') && (
                        <Link
                            href="/problems/suggest"
                            className="w-full py-2 rounded-md bg-muted/50 hover:bg-muted border border-dashed text-sm font-medium flex flex-col items-center justify-center transition-all"
                        >
                            <span className="flex items-center gap-2">
                                <Lightbulb size={16} />
                                {t('suggestions')}
                            </span>
                            <span className="text-xs font-normal text-muted-foreground">{t('suggestionsHint')}</span>
                        </Link>
                    )}
                </div>

                {/* Hot Problems */}
                <div className="rounded-md bg-card border">
                    <h3 className="px-4 py-3 border-b text-xs font-semibold text-muted-foreground flex items-center gap-2">
                        <Flame size={14} />
                        {t('trendingNow')}
                    </h3>
                    {/* A plain ranked list: one line per problem, its solver count on the right. */}
                    <ol className="divide-y text-sm">
                        {hotProblems?.map(hp => (
                            <li key={hp.code}>
                                <Link
                                    href={`/problem/${hp.code}`}
                                    prefetch={false}
                                    className="flex items-center gap-3 px-4 py-2 hover:bg-muted/50 transition-colors"
                                    title={`${hp.code} · ${t('acPercent', { rate: Math.round(hp.ac_rate) })}`}
                                >
                                    <span className="min-w-0 flex-1 truncate font-medium hover:text-primary">{hp.name}</span>
                                    <span className="shrink-0 text-xs text-muted-foreground tabular-nums">{t('usersSolved', { count: hp.user_count })}</span>
                                </Link>
                            </li>
                        ))}
                    </ol>
                </div>
            </aside>

            {/* Main Content: Problems Table */}
            <div className="order-1 lg:order-none flex-grow flex flex-col gap-6 min-w-0">
                {/* Advanced filters. On phones the panel folds behind a "Filters"
                    summary carrying the count of applied filters; from lg up the
                    summary is hidden and the panel is always open, as before. */}
                <details
                    open={filtersOpen}
                    onToggle={(e) => setFiltersOpenedByUser(e.currentTarget.open)}
                    className="group p-4 rounded-md bg-card border shadow-sm"
                >
                    <summary className="flex min-h-11 mb-4 cursor-pointer list-none items-center justify-between gap-3 lg:hidden [&::-webkit-details-marker]:hidden">
                        <span className="flex min-w-0 items-center gap-3">
                            <SlidersHorizontal size={20} className="shrink-0 text-muted-foreground" />
                            <span className="text-sm font-semibold text-primary">{t('filters')}</span>
                            {activeFilterCount > 0 && (
                                <span className="rounded-full bg-primary/15 px-2 py-0.5 text-xs font-semibold text-primary tabular-nums">
                                    {t('filtersActive', { count: activeFilterCount })}
                                </span>
                            )}
                        </span>
                        <ChevronDown
                            size={18}
                            className="shrink-0 text-muted-foreground transition-transform group-open:rotate-180 motion-reduce:transition-none"
                        />
                    </summary>
                {/* Reset row and filter grid stay 16px apart. */}
                <div className="space-y-4">
                        <div className="flex items-center justify-between gap-3">
                            <div className="hidden lg:flex items-center gap-3">
                                <SlidersHorizontal size={20} className="text-muted-foreground" />
                                <h3 className="text-xs font-semibold text-primary">{t('advancedFilters')}</h3>
                            </div>
                            <button
                                onClick={resetFilters}
                                className="ml-auto h-10 px-4 sm:h-8 rounded-md bg-muted/30 border hover:bg-muted font-medium text-xs flex items-center gap-2 transition-colors"
                            >
                                <RefreshCw size={14} /> {t('resetFilters')}
                            </button>
                        </div>

                        <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-4">
                            {/* Search */}
                            <div className="space-y-2">
                                <label htmlFor="problems-search" className="text-xs font-medium text-muted-foreground ml-1">{t('search')}</label>
                                <div className="relative">
                                    <Search className="absolute left-4 top-1/2 -translate-y-1/2 text-muted-foreground/50" size={16} />
                                    <input
                                        id="problems-search"
                                        type="text"
                                        placeholder={t('searchPlaceholder')}
                                        className="w-full h-12 bg-muted/30 border border-muted-foreground/10 rounded-md pl-12 pr-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none"
                                        value={search}
                                        onChange={(e) => setSearch(e.target.value)}
                                    />
                                </div>
                            </div>

                            {/* Status */}
                            <div className="space-y-2">
                                <span id="problems-status-group" className="text-xs font-medium text-muted-foreground ml-1">{t('solvedStatus')}</span>
                                <div role="group" aria-labelledby="problems-status-group" className="grid grid-cols-3 gap-2">
                                    {['all', 'unsolved', 'solved'].map((s) => (
                                        <button
                                            key={s}
                                            onClick={() => setStatus(s)}
                                            className={cn(
                                                "h-12 text-xs font-medium rounded-md border transition-all",
                                                status === s
                                                    ? "bg-primary text-primary-foreground border-primary"
                                                    : "bg-muted/30 hover:bg-muted/50 border-transparent text-muted-foreground"
                                            )}
                                        >
                                            {s === 'all' ? t('statusAll') : s === 'solved' ? t('solved') : t('unsolved')}
                                        </button>
                                    ))}
                                </div>
                            </div>

                            {/* Group */}
                            <div className="space-y-2">
                                <label htmlFor="problems-group" className="text-xs font-medium text-muted-foreground ml-1">{t('problemGroup')}</label>
                                <select
                                    id="problems-group"
                                    className="w-full h-12 bg-muted/30 border border-transparent rounded-md px-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none cursor-pointer"
                                    value={group}
                                    onChange={(e) => { setGroup(e.target.value); setPage(1); }}
                                >
                                    <option value="">{t('allGroups')}</option>
                                    {groups?.map(g => <option key={g.id} value={g.id}>{g.full_name}</option>)}
                                </select>
                            </div>

                            {/* Types: v1's multi-select - chosen types as removable
                                tags above a closed "add" select, so the panel stays
                                short instead of listing every taxonomy chip. */}
                            {types && types.length > 0 && (
                                <div className="space-y-2">
                                    <label htmlFor="problem-types" className="text-xs font-medium text-muted-foreground ml-1">{t('problemTypes')}</label>
                                    {problemTypes.length > 0 && (
                                        <div className="flex flex-wrap gap-1.5">
                                            {problemTypes.map(id => {
                                                const pt = types.find(x => x.id === id);
                                                if (!pt) return null;
                                                return (
                                                    <span
                                                        key={id}
                                                        className="inline-flex items-center gap-1 pl-2.5 pr-1 h-7 rounded-md bg-primary/15 text-primary text-xs font-medium"
                                                    >
                                                        {pt.full_name}
                                                        <button
                                                            type="button"
                                                            aria-label={t('removeType', { name: pt.full_name })}
                                                            onClick={() => { setProblemTypes(removeProblemType(problemTypes, id)); setPage(1); }}
                                                            className="p-0.5 rounded hover:bg-primary/20 transition-colors"
                                                        >
                                                            <X size={12} />
                                                        </button>
                                                    </span>
                                                );
                                            })}
                                        </div>
                                    )}
                                    <select
                                        id="problem-types"
                                        value=""
                                        onChange={(e) => {
                                            const id = Number(e.target.value);
                                            if (!id) return;
                                            setProblemTypes(addProblemType(problemTypes, id));
                                            setPage(1);
                                        }}
                                        className="w-full h-12 bg-muted/30 border border-transparent rounded-md px-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none cursor-pointer"
                                    >
                                        <option value="">{t('addTypePlaceholder')}</option>
                                        {types.filter(pt => !problemTypes.includes(pt.id)).map(pt => (
                                            <option key={pt.id} value={pt.id}>{pt.full_name}</option>
                                        ))}
                                    </select>
                                </div>
                            )}

                            {/* Editorial */}
                            <label className="flex items-center gap-3 ml-1 h-12 self-end cursor-pointer">
                                <input
                                    type="checkbox"
                                    className="h-4 w-4 accent-primary cursor-pointer"
                                    checked={hasEditorial}
                                    onChange={(e) => { setHasEditorial(e.target.checked); setPage(1); }}
                                />
                                <span className="text-xs font-medium text-muted-foreground">{t('hasEditorial')}</span>
                            </label>

                            {/* Point Range */}
                            <div className="space-y-2">
                                <div className="flex justify-between items-center ml-1">
                                    <label htmlFor="problems-points" className="text-xs font-medium text-muted-foreground">{t('points')}</label>
                                    <span className="text-xs font-medium text-primary">{pointsMin} - {pointsMax}</span>
                                </div>
                                <div className="h-12 flex items-center">
                                    <input
                                        id="problems-points"
                                        type="range"
                                        min="0"
                                        max={POINTS_MAX}
                                        step="1"
                                        value={pointsMax}
                                        onChange={(e) => setPointsMax(parseInt(e.target.value))}
                                        className="w-full accent-primary h-1.5 bg-muted rounded-full cursor-pointer"
                                    />
                                </div>
                            </div>
                        </div>
                </div>
                </details>

                <div className="bg-card border rounded-md overflow-hidden shadow-sm">
                    <div className="overflow-x-auto selection:bg-primary/10">
                        <table className="w-full text-left border-collapse text-sm tabular-nums">
                            <thead>
                                <tr className="bg-muted/30 border-b text-xs font-medium text-muted-foreground">
                                    <th className="w-10 px-3 py-2 text-center"><span className="sr-only">{tCommon('status')}</span></th>
                                    <th className="hidden sm:table-cell px-3 py-2 cursor-pointer whitespace-nowrap" onClick={() => toggleSort('code')}>
                                        <span className="inline-flex items-center gap-1">
                                            {t('code')} {sort === 'code' && (order === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                                        </span>
                                    </th>
                                    <th className="px-3 py-2 cursor-pointer" onClick={() => toggleSort('name')}>
                                        <span className="inline-flex items-center gap-1">
                                            {t('name')} {sort === 'name' && (order === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                                        </span>
                                    </th>
                                    <th className="hidden md:table-cell px-3 py-2">{t('problemGroup')}</th>
                                    <th className="px-3 py-2 text-right cursor-pointer whitespace-nowrap" onClick={() => toggleSort('points')}>
                                        <span className="inline-flex items-center gap-1">
                                            {t('points')} {sort === 'points' && (order === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                                        </span>
                                    </th>
                                    <th className="hidden sm:table-cell px-3 py-2 text-right cursor-pointer whitespace-nowrap" onClick={() => toggleSort('ac_rate')}>
                                        <span className="inline-flex items-center gap-1">
                                            {t('acRate')} {sort === 'ac_rate' && (order === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                                        </span>
                                    </th>
                                    <th className="hidden sm:table-cell px-3 py-2 text-right cursor-pointer whitespace-nowrap" onClick={() => toggleSort('user_count')}>
                                        <span className="inline-flex items-center gap-1">
                                            {t('acCount')} {sort === 'user_count' && (order === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                                        </span>
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-border">
                                {isLoading ? (
                                    Array.from({ length: Math.min(pageSize, 10) }).map((_, i) => (
                                        <tr key={i}><td colSpan={7} className="px-3 py-2"><Skeleton className="h-5 w-full rounded" /></td></tr>
                                    ))
                                ) : (
                                    problemData?.data.map(p => (
                                        <tr key={p.code} className="h-10 hover:bg-muted/40 transition-colors">
                                            <td className="px-3 text-center">
                                                {p.is_solved && (
                                                    <CheckCircle2 size={16} className="inline text-success" aria-label={t('solved')} />
                                                )}
                                            </td>
                                            <td className="hidden sm:table-cell px-3 font-mono text-xs text-muted-foreground whitespace-nowrap">{p.code}</td>
                                            {/* The title cell is relative so its link can
                                                stretch over it on phones, where this is
                                                nearly the whole row and a row-sized tap
                                                target beats a text-only one. Desktop
                                                keeps the plain text link. */}
                                            <td className="max-lg:relative px-3 max-w-0 w-full">
                                                {/* No viewport prefetch: 50 rows meant 50 server renders per page view. */}
                                                <Link href={`/problem/${p.code}`} prefetch={false} className="block truncate font-medium hover:text-primary hover:underline underline-offset-4 max-lg:after:absolute max-lg:after:inset-0 max-lg:after:content-['']">
                                                    {p.name}
                                                </Link>
                                            </td>
                                            <td className="hidden md:table-cell px-3 text-xs text-muted-foreground whitespace-nowrap">{p.group}</td>
                                            <td className="px-3 text-right font-medium">{formatPts(p.points)}</td>
                                            <td className="hidden sm:table-cell px-3 text-right text-muted-foreground">{Math.round(p.ac_rate)}%</td>
                                            <td className="hidden sm:table-cell px-3 text-right text-muted-foreground">{p.user_count}</td>
                                        </tr>
                                    ))
                                )}
                            </tbody>
                        </table>
                    </div>
                </div>

                <PaginationBar
                    page={page}
                    onPageChange={setPage}
                    total={problemData?.total}
                    pageSize={pageSize}
                    onPageSizeChange={size => { setPageSize(size); setPage(1); }}
                />

                <div className="pb-8" />
            </div>
        </div>
    );
}
