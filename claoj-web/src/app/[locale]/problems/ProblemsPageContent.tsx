'use client';

import { useQuery } from '@tanstack/react-query';
import { useLocale, useTranslations } from 'next-intl';
import { Badge } from '@/components/ui/Badge';
import api from '@/lib/api';
import { Problem, PaginatedList, ProblemTaxonomy } from '@/types';
import { useAuth } from '@/components/providers/AuthProvider';
import { StreakCalendar } from '@/components/streak/StreakCalendar';
import { SuggestEntry } from '@/components/common/SuggestEntry';
import { buildProblemListParams, addProblemType, removeProblemType, defaultProblemListParams, filtersFromAddress, filtersToAddress, POINTS_MAX, TRENDING_LIMIT } from '@/lib/problemFilters';
import { saveTrail } from '@/lib/problemTrail';
import { Button } from '@/components/ui/Button';
import { Skeleton } from '@/components/ui/Skeleton';
import { Link } from '@/navigation';
import { useEffect, useRef, useState } from 'react';
import { useSearchParams } from 'next/navigation';
import { topicName } from '@/lib/topicName';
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
    const locale = useLocale();
    const typeNames = (p: Problem) => (p.types ?? [])
        .map(pt => topicName(locale, pt))
        .sort((a, b) => a.localeCompare(b, locale))
        .join(', ');
    const searchParams = useSearchParams();
    const [fromUrl] = useState(() => filtersFromAddress(searchParams));
    const [search, setSearch] = useState(fromUrl.search);
    const [status, setStatus] = useState<string>(fromUrl.status);
    const [group, setGroup] = useState<string>(fromUrl.group);
    const [problemTypes, setProblemTypes] = useState<number[]>(fromUrl.types);
    const [hasEditorial, setHasEditorial] = useState(fromUrl.hasEditorial);
    const [pointsMax, setPointsMax] = useState<number>(fromUrl.pointsMax);
    const [sort, setSort] = useState<string>(fromUrl.sort);
    const [order, setOrder] = useState<'asc' | 'desc'>(fromUrl.order);
    const [page, setPage] = useState(fromUrl.page);
    const [pageSize, setPageSize] = useState<number>(fromUrl.pageSize);
    // Types hint at how to solve a problem, so the column starts hidden on
    // every visit and the choice is never saved.
    const [showTypes, setShowTypes] = useState(false);
    // Points hint at difficulty the same way types hint at the solution:
    // hidden until asked for, on every visit. Never saved.
    const [showPoints, setShowPoints] = useState(false);
    // Phones fold the filters behind a button so the list starts on screen one.
    const [filtersOpen, setFiltersOpen] = useState(false);
    // Typing and slider drags fire per step; query once the input settles.
    // Going to page 1 waits with them, or it would load page 1 of the old filter.
    const [debouncedSearch, debouncedPointsMax, debouncedPage] = JSON.parse(
        useDebounce(JSON.stringify([search, pointsMax, page]), 300)) as [string, number, number];
    const queryPage = debouncedSearch === search && debouncedPointsMax === pointsMax ? page : debouncedPage;

    // The address keeps the filters, so going back from a problem finds the same list.
    const address = filtersToAddress({ search: debouncedSearch, status, group, types: problemTypes, hasEditorial, pointsMax: debouncedPointsMax, sort, order, page: queryPage, pageSize });
    const written = useRef(address);
    useEffect(() => {
        if (written.current === address) return;
        written.current = address;
        window.history.replaceState(null, '', window.location.pathname + (address ? `?${address}` : ''));
    }, [address]);
    // Follow a link that changes the address while the page is open; not our own
    // writes, which arrive late while the reader types on.
    const urlKey = searchParams.toString();
    useEffect(() => {
        if (urlKey !== new URLSearchParams(window.location.search).toString()) return;
        const f = filtersFromAddress(new URLSearchParams(urlKey));
        const wanted = filtersToAddress(f);
        if (wanted === written.current) return;
        written.current = wanted;
        // eslint-disable-next-line react-hooks/set-state-in-effect -- the address is the external system here
        setSearch(f.search);
        setStatus(f.status);
        setGroup(f.group);
        setProblemTypes(f.types);
        setHasEditorial(f.hasEditorial);
        setPointsMax(f.pointsMax);
        setSort(f.sort);
        setOrder(f.order);
        setPage(f.page);
        setPageSize(f.pageSize);
    }, [urlKey]);

    const listParams = buildProblemListParams({
        search: debouncedSearch,
        status: status !== 'all' ? status : '',
        group,
        types: problemTypes,
        hasEditorial,
        pointsMin: 0,
        pointsMax: debouncedPointsMax >= POINTS_MAX ? null : debouncedPointsMax,
        sort,
        order,
        page: queryPage,
        pageSize,
    }).toString();
    const isDefaultView = listParams === defaultProblemListParams().toString();

    const { data: problemData, isLoading } = useQuery({
        queryKey: ['problems', debouncedSearch, status, group, problemTypes, hasEditorial, debouncedPointsMax, sort, order, queryPage, pageSize],
        queryFn: async () => {
            const res = await api.get<PaginatedList<Problem>>(`/problems?${listParams}`);
            return res.data;
        },
        // Server copy shows instantly; marked stale so per-user `is_solved`
        // is re-checked in the background with the browser's own session.
        initialData: isDefaultView ? initial.problems : undefined,
        initialDataUpdatedAt: 0,
    });

    // Solving one of these leads to the next.
    useEffect(() => {
        if (problemData) saveTrail({ items: problemData.data.map(p => ({ code: p.code, name: p.name, solved: !!p.is_solved })) });
    }, [problemData, address]);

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
        setPointsMax(POINTS_MAX);
        setPage(1);
    };

    const activeFilters = (status !== 'all' ? 1 : 0) + (group ? 1 : 0) + problemTypes.length
        + (hasEditorial ? 1 : 0) + (pointsMax < POINTS_MAX ? 1 : 0);

    const searchInput = (
        <div className="relative">
            <Search className="absolute left-3 lg:left-4 top-1/2 -translate-y-1/2 text-muted-foreground/50" size={16} />
            <input
                type="text"
                enterKeyHint="search"
                placeholder={t('searchPlaceholder')}
                aria-label={t('search')}
                className="w-full h-10 lg:h-12 bg-muted/30 border border-muted-foreground/10 rounded-md pl-9 lg:pl-12 pr-3 lg:pr-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none"
                value={search}
                onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
        </div>
    );
    const fieldCls = 'w-full h-10 lg:h-12 bg-muted/30 border border-transparent rounded-md px-3 lg:px-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none cursor-pointer';

    const toggleSort = (field: string) => {
        if (sort === field) {
            setOrder(order === 'asc' ? 'desc' : 'asc');
        } else {
            setSort(field);
            setOrder('asc');
        }
    };

    return (
        <div className="flex flex-col lg:flex-row gap-4 min-h-[calc(100vh-12rem)] lg:mt-4">
            {/* Sidebar: calendar, actions, trending. Follows the scroll below the
                sticky navbar (h-16); scrolls inside itself on short viewports. */}
            {/* On a phone the sidebar goes under the list: the list is why people came. */}
            <aside className="order-last lg:order-none w-full lg:w-80 flex flex-col gap-4 shrink-0 lg:sticky lg:top-20 lg:self-start lg:max-h-[calc(100vh-6rem)] lg:overflow-y-auto">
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

                <SuggestEntry kind="problem" />
            </aside>

            {/* Main Content: Problems Table */}
            <div className="flex-grow flex flex-col gap-3 lg:gap-6 min-w-0">
                {/* Phones: search, a filter toggle and the random pick on one row. */}
                <div className="flex gap-2 lg:hidden">
                    <div className="flex-1 min-w-0">{searchInput}</div>
                    <button
                        type="button"
                        onClick={() => setFiltersOpen(o => !o)}
                        aria-expanded={filtersOpen}
                        aria-controls="problem-filters"
                        // Solid only while open; the count says filters are set
                        // without making a closed panel look open.
                        className={cn(
                            'h-10 shrink-0 inline-flex items-center gap-1.5 rounded-md border px-3 text-sm font-medium transition-colors',
                            filtersOpen ? 'border-primary bg-primary text-primary-foreground' : 'bg-card'
                        )}
                    >
                        <SlidersHorizontal size={16} />
                        {tCommon('filters')}
                        {activeFilters > 0 && (
                            <span className={cn('grid min-w-5 h-5 place-items-center rounded-full px-1 text-[11px] font-semibold', filtersOpen ? 'bg-primary-foreground text-primary' : 'bg-primary text-primary-foreground')}>{activeFilters}</span>
                        )}
                        <ChevronDown size={14} className={cn('transition-transform', filtersOpen && 'rotate-180')} />
                    </button>
                    <Link
                        href="/problems/random"
                        aria-label={t('surpriseMe')}
                        title={t('surpriseMe')}
                        className="size-10 shrink-0 grid place-items-center rounded-md border bg-card text-muted-foreground"
                    >
                        <Gamepad2 size={18} />
                    </Link>
                </div>

                {/* Advanced Filter Card */}
                <div id="problem-filters" className={cn('p-4 rounded-md bg-card border shadow-sm space-y-4', !filtersOpen && 'max-lg:hidden')}>
                    {/* On phones the Filters button above already names this panel. */}
                    <div className="flex items-center justify-end lg:justify-between gap-3">
                        <div className="hidden lg:flex items-center gap-3">
                            <SlidersHorizontal size={20} className="text-muted-foreground" />
                            <h3 className="text-xs font-semibold text-primary whitespace-nowrap">{t('advancedFilters')}</h3>
                        </div>
                        <div className="flex items-center gap-2">
                            <button
                                onClick={resetFilters}
                                className="h-10 sm:h-8 px-3 lg:px-4 rounded-md bg-muted/30 border hover:bg-muted font-medium text-xs whitespace-nowrap flex items-center gap-2 transition-colors"
                            >
                                <RefreshCw size={14} /> {t('resetFilters')}
                            </button>
                            {/* Phones: close from here too, without scrolling back to the toggle. */}
                            <button
                                type="button"
                                onClick={() => setFiltersOpen(false)}
                                aria-controls="problem-filters"
                                className="lg:hidden h-10 sm:h-8 px-3 rounded-md border bg-muted/30 hover:bg-muted font-medium text-xs flex items-center gap-1.5 transition-colors"
                            >
                                <X size={14} /> {tCommon('close')}
                            </button>
                        </div>
                    </div>

                    <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-4">
                        {/* Search (phones keep it above the panel) */}
                        <div className="hidden lg:block space-y-2">
                            <span className="text-xs font-medium text-muted-foreground ml-1">{t('search')}</span>
                            {searchInput}
                        </div>

                        {/* Status */}
                        <div className="space-y-2">
                            <span id="problems-status-group" className="text-xs font-medium text-muted-foreground ml-1">{t('solvedStatus')}</span>
                            <div role="group" aria-labelledby="problems-status-group" className="grid grid-cols-3 gap-2">
                                {['all', 'unsolved', 'solved'].map((s) => (
                                    <button
                                        key={s}
                                        onClick={() => { setStatus(s); setPage(1); }}
                                        className={cn(
                                            "h-10 lg:h-12 text-xs font-medium rounded-md border transition-all",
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
                                className={fieldCls}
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
                                            const label = topicName(locale, { slug: pt.name, name: pt.full_name });
                                            return (
                                                <span
                                                    key={id}
                                                    className="inline-flex items-center gap-1 pl-2.5 pr-1 h-7 rounded-md bg-primary/15 text-primary text-xs font-medium"
                                                >
                                                    {label}
                                                    <button
                                                        type="button"
                                                        aria-label={t('removeType', { name: label })}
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
                                    className={fieldCls}
                                >
                                    <option value="">{t('addTypePlaceholder')}</option>
                                    {types
                                        .filter(pt => !problemTypes.includes(pt.id))
                                        .map(pt => ({ id: pt.id, label: topicName(locale, { slug: pt.name, name: pt.full_name }) }))
                                        .sort((a, b) => a.label.localeCompare(b.label, locale))
                                        .map(pt => (
                                            <option key={pt.id} value={pt.id}>{pt.label}</option>
                                        ))}
                                </select>
                            </div>
                        )}

                        {/* Editorial filter, and the types column toggle */}
                        <div className="flex flex-wrap items-center gap-x-6 gap-y-2 ml-1 min-h-10 lg:min-h-12 self-end">
                            <label className="flex items-center gap-3 cursor-pointer min-h-11 sm:min-h-0">
                                <input
                                    type="checkbox"
                                    className="h-4 w-4 accent-primary cursor-pointer"
                                    checked={hasEditorial}
                                    onChange={(e) => { setHasEditorial(e.target.checked); setPage(1); }}
                                />
                                <span className="text-xs font-medium text-muted-foreground">{t('hasEditorial')}</span>
                            </label>
                            <label className="flex items-center gap-3 cursor-pointer min-h-11 sm:min-h-0">
                                <input
                                    type="checkbox"
                                    className="h-4 w-4 accent-primary cursor-pointer"
                                    checked={showTypes}
                                    onChange={(e) => setShowTypes(e.target.checked)}
                                />
                                <span className="text-xs font-medium text-muted-foreground">{t('showTypes')}</span>
                            </label>
                            <label className="flex items-center gap-3 cursor-pointer min-h-11 sm:min-h-0">
                                <input
                                    type="checkbox"
                                    className="h-4 w-4 accent-primary cursor-pointer"
                                    checked={showPoints}
                                    onChange={(e) => setShowPoints(e.target.checked)}
                                />
                                <span className="text-xs font-medium text-muted-foreground">{t('showPoints')}</span>
                            </label>
                        </div>

                        {/* Point Range */}
                        <div className="space-y-2">
                            <div className="flex justify-between items-center ml-1">
                                <label htmlFor="problems-points" className="text-xs font-medium text-muted-foreground">{t('points')}</label>
                                <span className="text-xs font-medium text-primary">0 - {pointsMax}</span>
                            </div>
                            <div className="h-10 lg:h-12 flex items-center">
                                <input
                                    id="problems-points"
                                    type="range"
                                    min="0"
                                    max={POINTS_MAX}
                                    step="1"
                                    value={pointsMax}
                                    onChange={(e) => { setPointsMax(parseInt(e.target.value)); setPage(1); }}
                                    className={cn(
                                        // Phones: a 40px tall box so the whole row is tappable,
                                        // while the track pseudo-elements keep it as thin as today.
                                        'w-full accent-primary cursor-pointer h-10 sm:h-1.5 sm:bg-muted sm:rounded-full',
                                        '[&::-webkit-slider-runnable-track]:h-1.5 [&::-webkit-slider-runnable-track]:bg-muted [&::-webkit-slider-runnable-track]:rounded-full',
                                        '[&::-moz-range-track]:h-1.5 [&::-moz-range-track]:bg-muted [&::-moz-range-track]:rounded-full',
                                    )}
                                />
                            </div>
                        </div>
                    </div>
                </div>

                <div className="bg-card border rounded-md overflow-hidden shadow-sm">
                    <div className="overflow-x-auto selection:bg-primary/10">
                        <table className="w-full text-left border-collapse text-sm tabular-nums">
                            <thead>
                                <tr className="bg-muted/30 border-b text-xs font-medium text-muted-foreground">
                                    {/* Solved column: sorts the viewer's solved problems first, then last. */}
                                    <th
                                        className={cn('w-7 pl-2 pr-0 sm:w-10 sm:px-3 py-2 text-center', user && 'cursor-pointer')}
                                        onClick={user ? () => toggleSort('solved') : undefined}
                                        title={user ? t('sortSolvedFirst') : undefined}
                                        aria-sort={sort === 'solved' ? (order === 'asc' ? 'ascending' : 'descending') : undefined}
                                    >
                                        <span className="sr-only">{tCommon('status')}</span>
                                        {sort === 'solved' && (order === 'asc' ? <ChevronUp size={14} className="mx-auto" /> : <ChevronDown size={14} className="mx-auto" />)}
                                    </th>
                                    <th className="px-3 py-2 cursor-pointer" onClick={() => toggleSort('name')}>
                                        <span className="inline-flex items-center gap-1">
                                            {t('name')} {sort === 'name' && (order === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                                        </span>
                                    </th>
                                    {showTypes && <th className="px-3 py-2 whitespace-nowrap">{t('problemTypes')}</th>}
                                    <th className="hidden md:table-cell px-3 py-2">{t('problemGroup')}</th>
                                    {showPoints && <th className="px-3 py-2 text-right cursor-pointer whitespace-nowrap" onClick={() => toggleSort('points')}>
                                        <span className="inline-flex items-center gap-1">
                                            {t('points')} {sort === 'points' && (order === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                                        </span>
                                    </th>}
                                    <th className="hidden sm:table-cell px-3 py-2 text-right cursor-pointer whitespace-nowrap" onClick={() => toggleSort('ac_rate')}>
                                        <span className="inline-flex items-center gap-1">
                                            {t('acRate')} {sort === 'ac_rate' && (order === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                                        </span>
                                    </th>
                                    {/* Kept on phones too: name and solver count is the phone row. */}
                                    <th className="px-3 py-2 text-right cursor-pointer whitespace-nowrap" onClick={() => toggleSort('user_count')}>
                                        <span className="inline-flex items-center gap-1">
                                            {t('acCount')} {sort === 'user_count' && (order === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
                                        </span>
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-border">
                                {isLoading ? (
                                    Array.from({ length: Math.min(pageSize, 10) }).map((_, i) => (
                                        <tr key={i}><td colSpan={5 + (showTypes ? 1 : 0) + (showPoints ? 1 : 0)} className="px-3 py-2"><Skeleton className="h-5 w-full rounded" /></td></tr>
                                    ))
                                ) : problemData?.data.length === 0 ? (
                                    <tr>
                                        <td colSpan={5 + (showTypes ? 1 : 0) + (showPoints ? 1 : 0)} className="space-y-3 px-4 py-10 text-center">
                                            <p className="font-medium">{t('noneFound')}</p>
                                            {address !== '' && <Button variant="outline" onClick={resetFilters}>{t('resetFilters')}</Button>}
                                        </td>
                                    </tr>
                                ) : (
                                    problemData?.data.map(p => (
                                        <tr key={p.code} className="h-10 hover:bg-muted/40 transition-colors">
                                            <td className="pl-2 pr-0 sm:px-3 text-center">
                                                {p.is_solved && (
                                                    <CheckCircle2 size={16} className="inline text-success" aria-label={t('solved')} />
                                                )}
                                            </td>
                                            <td className="max-lg:relative px-3 min-w-36 max-w-0 w-full">
                                                {/* No viewport prefetch: 50 rows meant 50 server renders per page view. */}
                                                <div className="flex items-center gap-2">
                                                <Link href={`/problem/${p.code}`} prefetch={false} className="min-w-0 truncate font-medium hover:text-primary hover:underline underline-offset-4 max-lg:after:absolute max-lg:after:inset-0 max-lg:after:content-['']">
                                                    {p.name}
                                                </Link>
                                                {p.is_organization_private && (
                                                    <Badge variant="outline" className="shrink-0 font-medium text-muted-foreground" title={p.organizations?.map(o => o.name).join(', ') || t('orgBadgeHint')}>
                                                        {t('orgBadge')}
                                                    </Badge>
                                                )}
                                                </div>
                                            </td>
                                            {showTypes && (
                                                <td className="px-3 text-xs text-muted-foreground">
                                                    <div className="max-w-32 md:max-w-56 truncate" title={typeNames(p)}>
                                                        {typeNames(p)}
                                                    </div>
                                                </td>
                                            )}
                                            <td className="hidden md:table-cell px-3 text-xs text-muted-foreground whitespace-nowrap">{p.group}</td>
                                            {showPoints && <td className="px-3 text-right font-medium">{formatPts(p.points)}</td>}
                                            <td className="hidden sm:table-cell px-3 text-right text-muted-foreground">{Math.round(p.ac_rate)}%</td>
                                            <td className="px-3 text-right font-medium sm:font-normal sm:text-muted-foreground">{p.user_count}</td>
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
