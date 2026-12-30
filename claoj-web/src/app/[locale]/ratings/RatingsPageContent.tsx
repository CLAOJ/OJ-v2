'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { RatingLeaderboardResponse, StreakLeaderboardResponse } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { Badge } from '@/components/ui/Badge';
import { useState } from 'react';
import { useDebounce } from '@/hooks/useDebounce';
import { Trophy, Search, TrendingUp, Users } from 'lucide-react';
import { cn } from '@/lib/utils';
import { getRankBadgeColor, getRankTitle } from '@/lib/utils';
import { PaginationBar, PAGE_SIZE_OPTIONS } from '@/components/ui/PaginationBar';
import { Link } from '@/navigation';

export default function RatingsPageContent() {
    const t = useTranslations('Ratings');
    const [tab, setTab] = useState<'rating' | 'streak'>('rating');
    const [page, setPage] = useState(1);
    const [search, setSearch] = useState('');
    const debouncedSearch = useDebounce(search, 300);
    const [limit, setLimit] = useState(PAGE_SIZE_OPTIONS[1]);

    const { data, isLoading } = useQuery({
        queryKey: ['ratings-leaderboard', page, limit, debouncedSearch],
        queryFn: async () => {
            const params = new URLSearchParams({
                page: page.toString(),
                limit: limit.toString(),
                ...(debouncedSearch && { search: debouncedSearch })
            });
            const res = await api.get<RatingLeaderboardResponse>(`/ratings/leaderboard?${params}`);
            return res.data;
        },
        enabled: tab === 'rating',
    });

    const { data: streakData, isLoading: streakLoading } = useQuery({
        queryKey: ['streak-leaderboard', page, limit],
        queryFn: async () => {
            const res = await api.get<StreakLeaderboardResponse>(`/streaks/leaderboard?page=${page}&limit=${limit}`);
            return res.data;
        },
        enabled: tab === 'streak',
    });

    const rankBadge = (rank: number) => (
        <div className="flex items-center justify-center gap-2">
            {rank === 1 && <Trophy size={16} className="text-amber-500" />}
            <span className={cn(
                "inline-flex items-center justify-center w-8 h-8 rounded-xl font-medium text-sm",
                rank === 1 ? "bg-amber-700 text-white" :
                    rank === 2 ? "bg-zinc-400 text-white" :
                        rank === 3 ? "bg-orange-600 text-white" :
                            "bg-muted text-muted-foreground"
            )}>
                {rank}
            </span>
        </div>
    );

    return (
        <div className="max-w-7xl mx-auto space-y-4 pb-20 lg:mt-4">
            {/* Header */}
            <div className="relative overflow-hidden rounded-md border bg-card">
                <div className="absolute top-0 right-0 p-16 opacity-5 pointer-events-none rotate-12">
                    <Trophy size={240} className="text-primary" />
                </div>

                <div className="p-4 md:p-6 space-y-3 md:space-y-6 relative">
                    <div className="space-y-2 md:space-y-4">
                        <h1 className="text-2xl sm:text-4xl md:text-6xl font-semibold tracking-tight md:tracking-tighter leading-tight md:leading-none">
                            {t('title')}
                        </h1>
                        <p className="text-sm md:text-lg font-medium text-muted-foreground max-w-2xl">
                            {t('description')}
                        </p>
                        {data?.decay_enabled && (
                            <p className="text-xs md:text-sm text-muted-foreground max-w-2xl">
                                {t('decayExplainer')}
                            </p>
                        )}
                    </div>

                    {/* Stats */}
                    <div className="flex flex-wrap gap-4 md:pt-4">
                        <div className="flex items-center gap-3 px-3 py-2 md:px-6 md:py-3 rounded-md bg-primary/5 border border-primary/20">
                            <Users size={20} className="text-primary" />
                            <span className="text-sm font-medium">
                                {tab === 'rating' ? data?.total ?? 0 : streakData?.total ?? 0}{' '}
                                {tab === 'rating' ? t('ratedUsers') : t('tabStreak')}
                            </span>
                        </div>
                    </div>
                </div>
            </div>

            {/* Tabs */}
            <div className="flex bg-card border p-1 rounded-md shadow-sm w-fit">
                {(['rating', 'streak'] as const).map((id) => (
                    <button
                        key={id}
                        onClick={() => {
                            setTab(id);
                            setPage(1);
                        }}
                        className={cn(
                            "px-6 py-2 rounded text-sm font-medium transition-all",
                            tab === id
                                ? "bg-primary text-primary-foreground"
                                : "text-muted-foreground hover:bg-muted"
                        )}
                    >
                        {id === 'rating' ? t('tabRating') : t('tabStreak')}
                    </button>
                ))}
            </div>

            {/* Search Bar */}
            {tab === 'rating' && (
                <div className="flex gap-4">
                    <div className="relative flex-1">
                        <Search className="absolute left-4 top-1/2 -translate-y-1/2 text-muted-foreground" size={20} />
                        <input
                            type="text"
                            placeholder={t('searchPlaceholder')}
                            value={search}
                            onChange={(e) => {
                                setSearch(e.target.value);
                                setPage(1);
                            }}
                            className="w-full pl-12 pr-4 py-2.5 md:py-4 rounded-md border bg-card focus:outline-none focus:ring-2 focus:ring-primary/50 font-medium max-sm:text-base"
                        />
                    </div>
                </div>
            )}

            {/* Leaderboard Table */}
            <div className="rounded-md border bg-card overflow-hidden">
                {tab === 'rating' ? (
                    <div className="overflow-x-auto custom-scrollbar">
                        <table className="w-full text-left border-collapse">
                            <thead>
                                <tr className="bg-muted/30 border-b">
                                    <th className="px-2 py-2.5 xl:px-10 xl:py-6 text-xs font-medium text-muted-foreground w-20 text-center">
                                        {t('rank')}
                                    </th>
                                    <th className="px-2 py-2.5 xl:px-8 xl:py-6 text-xs font-medium text-muted-foreground">
                                        {t('user')}
                                    </th>
                                    <th className="px-2 py-2.5 xl:px-8 xl:py-6 text-xs font-medium text-muted-foreground text-center">
                                        {t('rating')}
                                    </th>
                                    <th className="hidden sm:table-cell px-2 py-2.5 xl:px-8 xl:py-6 text-xs font-medium text-muted-foreground text-center w-32">
                                        {t('contests')}
                                    </th>
                                    <th className="hidden sm:table-cell px-2 py-2.5 xl:px-8 xl:py-6 text-xs font-medium text-muted-foreground text-center w-32">
                                        {t('highest')}
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-muted/50">
                                {data?.data.map((entry) => (
                                    <tr key={entry.username} className="hover:bg-muted/5 transition-colors">
                                        <td className="px-2 py-2.5 xl:px-10 xl:py-6 text-center">{rankBadge(entry.rank)}</td>
                                        <td className="px-2 py-2.5 xl:px-8 xl:py-6">
                                            <Link href={`/user/${entry.username}`} className="flex items-center gap-3">
                                                <img
                                                    src={entry.avatar_url}
                                                    alt={entry.username}
                                                    className="size-8 md:size-10 rounded-full border-2 border-muted"
                                                />
                                                <span data-name className="font-medium text-sm md:text-base hover:text-primary transition-colors">
                                                    {entry.username}
                                                </span>
                                            </Link>
                                        </td>
                                        <td className="px-2 py-2.5 xl:px-8 xl:py-6 text-center">
                                            <div className="flex flex-col items-center gap-1">
                                                <span className={cn(
                                                    "text-xs font-medium px-3 py-1 rounded-md",
                                                    getRankBadgeColor(entry.rating),
                                                    "text-white"
                                                )}>
                                                    {entry.rating}
                                                </span>
                                                <span className="text-xs text-muted-foreground font-medium ">
                                                    {getRankTitle(entry.rating)}
                                                </span>
                                            </div>
                                        </td>
                                        <td className="hidden sm:table-cell px-2 py-2.5 xl:px-8 xl:py-6 text-center">
                                            <div className="flex items-center justify-center gap-2 text-sm font-medium">
                                                <TrendingUp size={14} className="text-muted-foreground" />
                                                {entry.contests_attended}
                                            </div>
                                        </td>
                                        <td className="hidden sm:table-cell px-2 py-2.5 xl:px-8 xl:py-6 text-center">
                                            <span className={cn(
                                                "text-xs font-medium px-2 py-0.5 rounded-md",
                                                getRankBadgeColor(entry.highest_rating),
                                                "text-white"
                                            )}>
                                                {entry.highest_rating}
                                            </span>
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                ) : (
                    <div className="overflow-x-auto custom-scrollbar">
                        <table className="w-full text-left border-collapse">
                            <thead>
                                <tr className="bg-muted/30 border-b">
                                    <th className="px-2 py-2.5 xl:px-10 xl:py-6 text-xs font-medium text-muted-foreground w-20 text-center">
                                        {t('rank')}
                                    </th>
                                    <th className="px-2 py-2.5 xl:px-8 xl:py-6 text-xs font-medium text-muted-foreground">
                                        {t('user')}
                                    </th>
                                    <th className="px-2 py-2.5 xl:px-8 xl:py-6 text-xs font-medium text-muted-foreground text-center w-32">
                                        {t('currentStreak')}
                                    </th>
                                    <th className="px-2 py-2.5 xl:px-8 xl:py-6 text-xs font-medium text-muted-foreground text-center w-32">
                                        {t('bestStreak')}
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-muted/50">
                                {streakData?.data.map((entry) => (
                                    <tr key={entry.username} className="hover:bg-muted/5 transition-colors">
                                        <td className="px-2 py-2.5 xl:px-10 xl:py-6 text-center">{rankBadge(entry.rank)}</td>
                                        <td className="px-2 py-2.5 xl:px-8 xl:py-6">
                                            <Link href={`/user/${entry.username}`} data-name className="font-medium text-base hover:text-primary transition-colors">
                                                {entry.username}
                                            </Link>
                                        </td>
                                        <td className="px-2 py-2.5 xl:px-8 xl:py-6 text-center font-medium">🔥 {entry.current}</td>
                                        <td className="px-2 py-2.5 xl:px-8 xl:py-6 text-center font-medium">{entry.longest}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}

                {((tab === 'rating' ? isLoading : streakLoading)) && (
                    <div className="p-24 space-y-4">
                        <Skeleton className="h-20 w-full rounded-md" />
                        <Skeleton className="h-20 w-full rounded-md opacity-60" />
                        <Skeleton className="h-20 w-full rounded-md opacity-30" />
                    </div>
                )}

                {!isLoading && !streakLoading && (tab === 'rating' ? data?.data.length === 0 : streakData?.data.length === 0) && (
                    <div className="p-24 text-center text-muted-foreground">
                        <p className="text-lg font-semibold">{t('noResults')}</p>
                    </div>
                )}
            </div>

            <PaginationBar
                page={page}
                onPageChange={setPage}
                total={tab === 'rating' ? data?.total : streakData?.total}
                pageSize={limit}
                onPageSizeChange={size => { setLimit(size); setPage(1); }}
            />
        </div>
    );
}