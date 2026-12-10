'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useSearchParams } from 'next/navigation';
import api from '@/lib/api';
import { UserListItem, PaginatedList } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { Link } from '@/navigation';
import { useState } from 'react';
import {
    Users,
    Search,
    Trophy,
    TrendingUp,
    ThumbsUp,
    RotateCcw,
    SlidersHorizontal,
    Building2
} from 'lucide-react';
import { cn, getRankColor } from '@/lib/utils';
import { formatPoints } from '@/lib/organizationView';
import { RatingCircle } from '@/components/ui/RatingCircle';
import { PaginationBar, PAGE_SIZE_OPTIONS } from '@/components/ui/PaginationBar';
import { useDebounce } from '@/hooks/useDebounce';

type RankBy = 'points' | 'rating' | 'contribution';

const RANKINGS: { key: RankBy; icon: typeof Trophy; labelKey: 'points' | 'rating' | 'contributors' }[] = [
    { key: 'rating', icon: TrendingUp, labelKey: 'rating' },
    { key: 'points', icon: Trophy, labelKey: 'points' },
    { key: 'contribution', icon: ThumbsUp, labelKey: 'contributors' },
];

/** `?sort=` values the ranking bar knows; anything else is the fallback ranking. */
function rankFromUrl(value: string | null, fallback: RankBy): RankBy {
    return value === 'rating' || value === 'contribution' ? value : value === 'points' ? 'points' : fallback;
}

/**
 * The leaderboard. `/contributors` renders the same table with the contribution
 * ranking preselected (v1 had Leaderboard | Contributors tabs over one list).
 */
export default function UsersListPage({ initialRank = 'rating' }: { initialRank?: RankBy } = {}) {
    const t = useTranslations('Users');
    const tCommon = useTranslations('Common');
    const searchParams = useSearchParams();
    const [page, setPage] = useState(1);
    const [pageSize, setPageSize] = useState(PAGE_SIZE_OPTIONS[1]);
    const [search, setSearch] = useState(searchParams.get('search') ?? '');
    // v1 /users/find: a username search can be linked directly (?search=), and
    // the API filters server-side so a match outside the current page is found.
    const urlSearch = searchParams.get('search') ?? '';
    const [seenUrlSearch, setSeenUrlSearch] = useState(urlSearch);
    const debouncedSearch = useDebounce(search, 300);
    if (urlSearch !== seenUrlSearch) {
        setSeenUrlSearch(urlSearch);
        setSearch(urlSearch);
        setPage(1);
    }
    // Home's "view all" links deep-link the ranking (?sort=rating). Follow the
    // URL when it changes, not only on mount: navigating between ranking links
    // while this page is mounted must reseed the sort. The adjustment runs
    // during render (React's documented pattern) so the first query already
    // uses the new value.
    const urlSort = searchParams.get('sort');
    const [rankBy, setRankBy] = useState<RankBy>(rankFromUrl(urlSort, initialRank));
    const [seenUrlSort, setSeenUrlSort] = useState(urlSort);
    if (urlSort !== seenUrlSort) {
        setSeenUrlSort(urlSort);
        setRankBy(rankFromUrl(urlSort, initialRank));
        setPage(1);
    }

    // Rankings are always highest-first server-side; the search itself is applied
    // by the API (it matches username and display name across all pages).
    const { data, isLoading } = useQuery({
        queryKey: ['users', page, pageSize, rankBy, debouncedSearch],
        queryFn: async () => {
            const params = new URLSearchParams({
                page: page.toString(),
                page_size: pageSize.toString(),
                sort: rankBy,
            });
            if (debouncedSearch) params.set('search', debouncedSearch);
            const res = await api.get<PaginatedList<UserListItem>>(`/users?${params.toString()}`);
            return res.data;
        }
    });

    const fetchedUsers = data?.data || [];
    // Keep the server-assigned rank even when the search box narrows the list.
    const users = fetchedUsers.map((user, index) => ({ user, rank: (page - 1) * pageSize + index + 1 }));

    const changeRanking = (key: RankBy) => {
        setRankBy(key);
        setPage(1);
    };

    return (
        <div className="max-w-7xl mx-auto space-y-4 mt-4 pb-20">
            <div className="flex flex-col md:flex-row justify-between items-end gap-6">
                <header className="space-y-2">
                    <h1 className="text-4xl md:text-5xl font-semibold tracking-tighter flex items-center gap-4">
                        <Users className="text-primary" size={48} />
                        {initialRank === 'contribution' ? t('contributors') : (t('title') || 'Users')}
                    </h1>
                </header>

                <div className="flex flex-wrap items-center gap-3">
                    <Link
                        href={initialRank === 'contribution' ? '/users' : '/contributors'}
                        className="h-9 px-6 rounded-md bg-muted/30 border hover:bg-muted font-medium text-xs flex items-center gap-2"
                    >
                        <ThumbsUp size={14} />
                        {initialRank === 'contribution' ? t('leaderboard') : t('contributors')}
                    </Link>
                </div>
            </div>

            {/* Search and Ranking Bar */}
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4 p-6 rounded-md bg-card border shadow-sm">
                <div className="col-span-full flex items-center justify-between gap-3">
                    <div className="flex items-center gap-3">
                        <SlidersHorizontal size={20} className="text-muted-foreground" />
                        <h2 className="text-xs font-semibold text-primary">{tCommon('filters')}</h2>
                    </div>
                    <button
                        type="button"
                        onClick={() => {
                            setSearch('');
                            setRankBy(initialRank);
                            setPage(1);
                        }}
                        className="h-8 px-4 rounded-md bg-muted/30 border hover:bg-muted font-medium text-xs flex items-center gap-2 transition-colors"
                    >
                        <RotateCcw size={14} /> {tCommon('reset')}
                    </button>
                </div>
                <div className="space-y-2">
                    <label className="text-xs font-medium text-muted-foreground ml-1">{tCommon('search')}</label>
                    <div className="relative">
                        <Search className="absolute left-4 top-1/2 -translate-y-1/2 text-muted-foreground/40" size={16} />
                        <input
                            type="text"
                            placeholder={t('searchPlaceholder')}
                            className="w-full h-9 bg-muted/30 border border-transparent rounded-md pl-12 pr-4 text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none"
                            value={search}
                            onChange={(e) => { setSearch(e.target.value); setPage(1); }}
                        />
                    </div>
                </div>

                <div className="space-y-2">
                    <label className="text-xs font-medium text-muted-foreground ml-1">{t('rankBy')}</label>
                    <div className="flex gap-2">
                        {RANKINGS.map(({ key, icon: Icon, labelKey }) => (
                            <button
                                key={key}
                                onClick={() => changeRanking(key)}
                                className={cn(
                                    "flex-1 h-9 rounded-md text-xs font-medium border transition-all flex items-center justify-center gap-2",
                                    rankBy === key
                                        ? "bg-primary text-primary-foreground border-primary "
                                        : "bg-muted/30 hover:bg-muted border-transparent"
                                )}
                            >
                                <Icon size={14} /> {t(labelKey)}
                            </button>
                        ))}
                    </div>
                </div>
            </div>

            <div className="bg-card border rounded-md overflow-hidden">
                <div className="overflow-x-auto">
                    <table className="w-full text-left border-collapse">
                        <thead>
                            <tr className="bg-muted/30 border-b">
                                <th className="px-10 py-6 text-xs font-medium text-muted-foreground w-20 text-center">{t('rank')}</th>
                                <th className="px-6 py-6 text-xs font-medium text-muted-foreground">{t('user')}</th>
                                <th className="px-6 py-6 text-xs font-medium text-muted-foreground text-center w-28">{t('solved')}</th>
                                <th className="px-10 py-6 text-xs font-medium text-muted-foreground text-center">
                                    {rankBy === 'points' ? t('points') : rankBy === 'rating' ? t('rating') : t('contribution')}
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-muted/50">
                            {isLoading ? (
                                Array.from({ length: 15 }).map((_, i) => (
                                    <tr key={i}>
                                        <td colSpan={4} className="px-10 py-6"><Skeleton className="h-16 w-full rounded-md" /></td>
                                    </tr>
                                ))
                            ) : (
                                users.map(({ user, rank }) => (
                                    <tr key={user.username} className="hover:bg-muted/10 transition-colors group">
                                        <td className="px-10 py-8 text-center">
                                            <div className="inline-flex items-center justify-center w-10 h-10 rounded-xl bg-muted font-medium text-sm text-muted-foreground">
                                                {debouncedSearch ? '-' : rank}
                                            </div>
                                        </td>
                                        <td className="px-6 py-8">
                                            <Link href={`/user/${user.username}`} className="flex items-center gap-3 group/user outline-none">
                                                {user.avatar_url ? (
                                                    <img src={user.avatar_url} alt="" className="w-12 h-12 rounded-xl bg-muted object-cover shrink-0" />
                                                ) : (
                                                    <div className="w-12 h-12 rounded-xl bg-muted flex items-center justify-center text-primary font-semibold text-lg shrink-0">
                                                        {user.display_name?.[0]?.toUpperCase() || user.username[0]?.toUpperCase()}
                                                    </div>
                                                )}
                                                <div className="flex flex-col gap-1">
                                                    <span data-name className={cn("font-semibold text-lg group-hover/user:underline", getRankColor(user.rating))}>
                                                        {user.display_name || user.username}
                                                    </span>
                                                    <span className="text-xs font-mono text-muted-foreground">@{user.username}</span>
                                                    {user.organizations && user.organizations.length > 0 && (
                                                        <span className="inline-flex items-center gap-1 text-xs text-muted-foreground">
                                                            <Building2 size={12} />
                                                            {user.organizations.map(o => o.short_name).join(', ')}
                                                        </span>
                                                    )}
                                                </div>
                                            </Link>
                                        </td>
                                        <td className="px-6 py-8 text-center">
                                            <span className="font-medium text-sm text-muted-foreground">{user.problem_count}</span>
                                        </td>
                                        <td className="px-10 py-8 text-center">
                                            {rankBy === 'points' && (
                                                <div className="inline-flex items-center justify-center px-4 py-2 rounded-xl bg-amber-500/10 text-amber-500 border border-amber-500/20 shadow-sm">
                                                    <Trophy size={14} className="mr-2" />
                                                    <span className="font-medium">{formatPoints(user.performance_points)}</span>
                                                </div>
                                            )}
                                            {rankBy === 'rating' && (
                                                user.rating ? (
                                                    <span className={cn("inline-flex items-center gap-1.5 font-semibold tabular-nums", getRankColor(user.rating))}>
                                                        <RatingCircle rating={user.rating} />
                                                        {Math.round(user.rating)}
                                                    </span>
                                                ) : (
                                                    <span className="text-muted-foreground text-xs font-medium">-</span>
                                                )
                                            )}
                                            {rankBy === 'contribution' && (
                                                <div className="inline-flex items-center gap-2 justify-center px-4 py-2 rounded-xl bg-primary/5 text-primary border border-primary/10">
                                                    <ThumbsUp size={14} />
                                                    <span className="font-medium">{user.contribution_points}</span>
                                                </div>
                                            )}
                                        </td>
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
                total={data?.total}
                pageSize={pageSize}
                onPageSizeChange={size => { setPageSize(size); setPage(1); }}
            />
        </div>
    );
}
