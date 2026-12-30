'use client';

import { useQuery } from '@tanstack/react-query';
import { useLocale, useTranslations } from 'next-intl';
import api, { ppBreakdownApi } from '@/lib/api';
import { UserDetail, SolvedProblem, RatingHistoryEntry, APIResponse, PPBreakdown, BlogPost, PaginatedList, UserAnalytics, UserStreak, UserSolvedStats, UserAchievementsResponse } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { AchievementGrid } from '@/components/achievements/AchievementGrid';
import { FeaturedBadges } from '@/components/achievements/FeaturedBadges';
import { useAuth } from '@/components/providers/AuthProvider';
import { Badge } from '@/components/ui/Badge';
import Markdown from '@/components/common/Markdown';
import { PaginationBar } from '@/components/ui/PaginationBar';
import ContributionBreakdown from '@/components/profile/ContributionBreakdown';
import SolvedBreakdown, { TopicStrengths } from '@/components/profile/SolvedBreakdown';
import { buildHeatmapWeeks } from '@/lib/heatmap';
import { Fragment, use, useEffect, useMemo, useState } from 'react';
import { useMarkAchievementsSeen, useNewAchievements } from '@/hooks/useNewAchievements';
import { useSearchParams } from 'next/navigation';
import {
    User as UserIcon,
    MapPin,
    Calendar,
    Trophy,
    Zap,
    Activity,
    BookOpen,
    ArrowUpRight,
    Shield,
    Clock,
    Award,
    Hash,
    TrendingUp,
    Info,
    CheckCircle2,
    ChevronDown,
    ChevronUp,
    BarChart3,
    Newspaper
} from 'lucide-react';
import { cn, getRankColor, getRankBadgeColor, getRankTitle, ratingBands, formatPts } from '@/lib/utils';
import { formatPoints } from '@/lib/organizationView';
import { RatingCircle } from '@/components/ui/RatingCircle';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import { motion, AnimatePresence } from 'framer-motion';
import {
    LineChart,
    Line,
    XAxis,
    YAxis,
    CartesianGrid,
    Tooltip,
    ResponsiveContainer,
    Area,
    AreaChart,
    ReferenceArea,
    ReferenceLine
} from 'recharts';
import { Link } from '@/navigation';

dayjs.extend(relativeTime);

const RatingTooltip = ({ active, payload }: { active?: boolean; payload?: { payload: { date: string; rating: number; contest: string } }[] }) => {
    if (active && payload && payload.length) {
        const data = payload[0].payload;
        return (
            <div className="bg-card border p-4 rounded-xl shadow-xl space-y-1">
                <p className="text-xs font-medium text-muted-foreground ">{dayjs(data.date).format('ll')}</p>
                <p className="text-lg font-semibold">{data.rating}</p>
                <p className="text-xs font-medium text-primary max-w-[200px] truncate">{data.contest}</p>
            </div>
        );
    }
    return null;
};
export default function UserProfilePageContent({ params, initial }: { params: Promise<{ username: string }>; initial?: UserDetail | null }) {
    const { username } = use(params);
    const t = useTranslations('Users');
    const pt = useTranslations('Problems');
    const locale = useLocale();
    const { user: viewer } = useAuth();
    const searchParams = useSearchParams();
    const [activeTab, setActiveTab] = useState<'solved' | 'rating' | 'about' | 'organizations' | 'blogs' | 'achievements'>(
        // Deep link from an unlock notification: /user/NAME?tab=achievements.
        searchParams.get('tab') === 'achievements' ? 'achievements' : 'about'
    );
    const [ratingView, setRatingView] = useState<'chart' | 'table'>('chart');
    const [ppBreakdownOpen, setPpBreakdownOpen] = useState(false);
    const [blogPage, setBlogPage] = useState(1);
    const BLOG_PAGE_SIZE = 5;

    const { data: user, isLoading: userLoading } = useQuery({
        queryKey: ['user', username],
        initialData: initial ?? undefined,
        initialDataUpdatedAt: 0,
        queryFn: async () => {
            const res = await api.get<UserDetail>(`/user/${username}`);
            return res.data;
        }
    });

    // Topic and difficulty counts: the sidebar's strongest topics need them on
    // every tab, the Solved tab draws them.
    const { data: solvedStats } = useQuery({
        queryKey: ['user', username, 'solved-stats'],
        queryFn: async () => {
            const res = await api.get<UserSolvedStats>(`/user/${username}/solved-stats`);
            return res.data;
        },
    });

    const { data: solvedData, isLoading: solvedLoading } = useQuery({
        queryKey: ['user', username, 'solved'],
        queryFn: async () => {
            const res = await api.get<APIResponse<SolvedProblem[]>>(`/user/${username}/solved`);
            return res.data.data;
        }
    });

    // The API sends every solved problem at once, newest first. Show the most
    // valuable first; the Points and Date headers re-sort it. Ties go to the
    // most recent solve, then the problem code.
    const [solvedSort, setSolvedSort] = useState<{ key: 'points' | 'date'; dir: 'asc' | 'desc' }>({ key: 'points', dir: 'desc' });
    const sortedSolved = useMemo(() => {
        const sign = solvedSort.dir === 'asc' ? 1 : -1;
        return [...(solvedData ?? [])].sort((a, b) => {
            const primary = solvedSort.key === 'points'
                ? a.points - b.points
                : Date.parse(a.date) - Date.parse(b.date);
            return sign * primary || Date.parse(b.date) - Date.parse(a.date) || a.code.localeCompare(b.code);
        });
    }, [solvedData, solvedSort]);
    // A new column starts highest/newest first; the active one flips.
    const toggleSolvedSort = (key: 'points' | 'date') =>
        setSolvedSort(s => (s.key === key ? { key, dir: s.dir === 'desc' ? 'asc' : 'desc' } : { key, dir: 'desc' }));
    const solvedSortHeader = (key: 'points' | 'date', label: string, alignRight = false) => (
        <th
            className={cn('px-4 py-3 text-xs font-medium text-muted-foreground', alignRight && 'text-right')}
            aria-sort={solvedSort.key === key ? (solvedSort.dir === 'asc' ? 'ascending' : 'descending') : 'none'}
        >
            <button
                type="button"
                onClick={() => toggleSolvedSort(key)}
                className="inline-flex items-center gap-1 hover:text-foreground transition-colors"
            >
                {label}
                {solvedSort.key === key && (solvedSort.dir === 'asc' ? <ChevronUp size={14} /> : <ChevronDown size={14} />)}
            </button>
        </th>
    );

    const { data: analytics, isLoading: analyticsLoading, isError: analyticsError } = useQuery({
        queryKey: ['user', username, 'analytics'],
        queryFn: async () => {
            const res = await api.get<UserAnalytics>(`/user/${username}/analytics`);
            return res.data;
        },
        enabled: activeTab === 'about',
    });

    const { data: blogData, isLoading: blogsLoading } = useQuery({
        queryKey: ['user', username, 'blogs', blogPage],
        queryFn: async () => {
            const res = await api.get<PaginatedList<BlogPost>>('/blogs', {
                params: { author: username, page: blogPage, page_size: BLOG_PAGE_SIZE },
            });
            return res.data;
        },
        enabled: activeTab === 'blogs',
    });

    const { data: ratingData, isLoading: ratingLoading } = useQuery({
        queryKey: ['user', username, 'rating'],
        queryFn: async () => {
            const res = await api.get<APIResponse<RatingHistoryEntry[]>>(`/user/${username}/rating`);
            return res.data.data;
        }
    });

    const { data: ppBreakdown, isLoading: ppBreakdownLoading } = useQuery({
        queryKey: ['user', username, 'pp-breakdown'],
        queryFn: async () => {
            const res = await ppBreakdownApi.getPPBreakdown(username);
            return res.data;
        },
        enabled: ppBreakdownOpen,
    });

    const { data: streak } = useQuery({
        queryKey: ['user', username, 'streak'],
        queryFn: async () => {
            const res = await api.get<UserStreak>(`/user/${username}/streak`);
            return res.data;
        }
    });

    // The menu links here with ?tab=achievements even from this same page.
    const tabParam = searchParams.get('tab');
    const [lastTabParam, setLastTabParam] = useState(tabParam);
    if (tabParam !== lastTabParam) {
        setLastTabParam(tabParam);
        if (tabParam === 'achievements') setActiveTab('achievements');
    }

    // Opening one's own Achievements tab claims what is new; the keys are kept
    // so those badges stay highlighted for this visit.
    const isOwner = !!viewer && !!user && viewer.username === user.username;
    const { data: newAchievements } = useNewAchievements(isOwner);
    const markSeen = useMarkAchievementsSeen();
    useEffect(() => {
        if (!isOwner || activeTab !== 'achievements' || !newAchievements?.count || markSeen.isPending) return;
        markSeen.mutate(newAchievements.keys);
    }, [isOwner, activeTab, newAchievements, markSeen]);
    const claimedKeys = markSeen.variables ?? [];

    const { data: achievements, isLoading: achievementsLoading } = useQuery({
        queryKey: ['user', username, 'achievements'],
        queryFn: async () => {
            const res = await api.get<UserAchievementsResponse>(`/user/${username}/achievements`);
            return res.data;
        }
    });

    const heatmapWeeks = useMemo(
        () => buildHeatmapWeeks(analytics?.activity_year ?? [], 5, streak?.frozen_days ?? []),
        [analytics, streak]
    );
    const activityTotal = useMemo(
        () => (analytics?.activity_year ?? []).reduce((sum, d) => sum + d.count, 0),
        [analytics]
    );
    // Locale-aware weekday initials and day labels. timeZone:'UTC' keeps the
    // calendar day of a `YYYY-MM-DD` key in every viewer timezone (2023-01-01
    // was a Sunday).
    const weekdayLabels = useMemo(() => {
        const format = new Intl.DateTimeFormat(locale, { weekday: 'short', timeZone: 'UTC' });
        return Array.from({ length: 7 }, (_, i) => format.format(new Date(Date.UTC(2023, 0, 1 + i))));
    }, [locale]);
    const dayLabel = useMemo(
        () => new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric', year: 'numeric', timeZone: 'UTC' }),
        [locale]
    );

    if (userLoading) return (
        <div className="flex flex-col lg:flex-row gap-8 max-w-7xl mx-auto p-8 animate-pulse">
            <div className="w-full lg:w-72 space-y-6">
                <Skeleton className="h-48 w-48 rounded-md mx-auto" />
                <Skeleton className="h-8 w-full" />
                <Skeleton className="h-32 w-full" />
            </div>
            <div className="flex-1 space-y-6">
                <Skeleton className="h-12 w-full" />
                <Skeleton className="h-[50vh] w-full rounded-md" />
            </div>
        </div>
    );

    if (!user) return <div className="p-20 text-center text-muted-foreground">{t('userNotFound')}</div>;

    const stats = [
        { label: t('rank'), value: user.rank ? `#${user.rank}` : '-', icon: Hash, color: 'text-muted-foreground' },
        { label: t('points'), value: formatPoints(user.points), icon: Award, color: 'text-muted-foreground' },
        { label: t('pp'), value: user.performance_points.toFixed(2), icon: Zap, color: 'text-muted-foreground' },
        { label: t('contributionShort'), value: user.contribution_points, icon: Activity, color: 'text-muted-foreground' },
    ];


    return (
        <div className="max-w-7xl mx-auto flex flex-col lg:flex-row gap-4 pb-20 mt-4">
            {/* Left Sidebar. Below `lg` the aside dissolves (`contents`) so its cards become
                flex items of this container and the profile details can be ordered around the
                tab content; from `lg` up it is today's 18rem column. */}
            <aside className="w-full max-lg:contents lg:flex lg:w-72 lg:flex-col lg:gap-6">
                {/* Avatar Card */}
                <div className="bg-card border rounded-md overflow-hidden shadow-sm flex flex-col items-center p-4 space-y-4 max-lg:order-1">
                    <div className="relative group">
                        <img
                            // The API sends avatar_url, not email_hash; the old URL asked
                            // Gravatar for "undefined", so every profile got the same image.
                            src={user.avatar_url.replace(/([?&])s=\d+/, '$1s=200')}
                            alt={user.username}
                            className="size-28 md:size-40 rounded-md border"
                        />
                    </div>

                    <div className="text-center space-y-1">
                        <h1 className="text-2xl font-semibold tracking-tight">
                            {/* A link to itself so the rank name style (applied to /user/NAME links) shows here too. */}
                            <Link href={`/user/${user.username}`} className={getRankColor(user.rating)}>{user.display_name || user.username}</Link>
                        </h1>
                        <p className="text-sm font-mono text-muted-foreground">@{user.username}</p>
                        {user.full_name && <p className="text-sm font-medium">{user.full_name}</p>}
                        {user.rating != null && (
                            <p className={cn("mt-2 inline-flex items-center gap-1.5 text-sm font-semibold tabular-nums", getRankColor(user.rating))}>
                                <RatingCircle rating={user.rating} />
                                {user.rating} · {getRankTitle(user.rating)}
                            </p>
                        )}
                        {streak && (
                            <div className="mt-2 space-y-1" title={t('streakRule')}>
                                <p className="text-sm font-semibold tabular-nums">
                                    🔥 <span>{t('streak', { n: streak.current })}</span>
                                    {' · '}
                                    {t('streakBest', { n: streak.longest })}
                                    {' · ❄ '}
                                    {t('streakFreezes', { n: streak.freezes })}
                                </p>
                                {streak.state === 'paused' && (
                                    <p className="text-xs font-medium text-muted-foreground">{t('streakPaused')}</p>
                                )}
                                {streak.state === 'grace' && streak.grace_until && (
                                    <p className="text-xs font-medium text-muted-foreground">
                                        {t('streakGrace', { date: streak.grace_until })}
                                    </p>
                                )}
                            </div>
                        )}
                        {solvedStats && <TopicStrengths topics={solvedStats.topics} />}
                        {achievements && (
                            <div className="pt-2">
                                <FeaturedBadges
                                    username={user.username}
                                    items={achievements.items}
                                    featured={achievements.featured}
                                    isOwner={viewer?.username === user.username}
                                />
                            </div>
                        )}
                    </div>
                </div>

                {/* Points Card */}
                <div className="bg-card border rounded-md p-4 md:p-6 shadow-sm space-y-4 md:space-y-6 max-lg:order-2">
                    <div className="grid grid-cols-2 gap-4">
                        {stats.map((s) => (
                            <div key={s.label} className="space-y-1 group">
                                <div className="flex items-center gap-1.5 text-muted-foreground">
                                    <s.icon size={14} className={cn(s.color, "transition-transform ")} />
                                    <span className="text-xs font-medium ">{s.label}</span>
                                </div>
                                <div className="text-xl font-semibold tracking-tighter">{s.value}</div>
                            </div>
                        ))}
                    </div>

                    <div className="pt-4 border-t space-y-3">
                        <div className="flex justify-between items-center">
                            <span className="text-xs font-medium text-muted-foreground">{t('solvedCount')}</span>
                            <span className="text-sm font-medium">{user.problem_count}</span>
                        </div>
                        <div className="flex justify-between items-center">
                            <span className="text-xs font-medium text-muted-foreground">{t('ratingRank')}</span>
                            <span className="text-sm font-medium">{user.rating_rank ? `#${user.rating_rank}` : '-'}</span>
                        </div>
                        <Link
                            href={`/submissions?user=${encodeURIComponent(user.username)}`}
                            className="flex items-center justify-between text-sm font-medium text-muted-foreground hover:text-primary transition-colors group/sub"
                        >
                            {t('viewSubmissions')}
                            <ArrowUpRight size={16} className="group-hover/sub:text-primary transition-colors" />
                        </Link>
                    </div>
                </div>

                {/* Additional Info */}
                <div className="bg-muted/30 border border-dashed rounded-md p-4 md:p-6 space-y-4 text-sm max-lg:order-4">
                    <div className="flex items-center gap-3 text-muted-foreground">
                        <Calendar size={16} />
                        <span>{t('joinedOn', { date: dayjs(user.date_joined).format('L') })}</span>
                    </div>
                    <div className="flex items-center gap-3 text-muted-foreground">
                        <Clock size={16} />
                        <span>{t('seenAt', { time: dayjs(user.last_access).fromNow() })}</span>
                    </div>
                    {user.organizations.length > 0 && (
                        // Every organization, by name (v1's "From A, B").
                        <div className="flex items-start gap-3 text-muted-foreground">
                            <MapPin size={16} className="mt-0.5 shrink-0" />
                            <span>
                                {user.organizations.map((org, i) => (
                                    <Fragment key={org.id}>
                                        {i > 0 && ', '}
                                        <Link href={`/organization/${org.id}`} className="hover:text-primary hover:underline">
                                            {org.name}
                                        </Link>
                                    </Fragment>
                                ))}
                            </span>
                        </div>
                    )}
                </div>
            </aside>

            {/* Right Content Area; min-w-0 so the nowrap tab bar can't widen it past the page */}
            <div className="flex-1 min-w-0 space-y-6 max-lg:order-3">
                {/* Tabs Navigation. Phones get a wrapping strip so every tab is visible at
                    once; from `sm` up it stays one nowrap, horizontally scrollable row.
                    The strip pins from `sm` up: two or three wrapped rows (~110px) would
                    otherwise sit over the content on a phone. */}
                <div className="flex flex-wrap sm:flex-nowrap bg-card border p-1 rounded-md shadow-sm sticky top-4 z-10 max-sm:static overflow-x-auto no-scrollbar whitespace-nowrap">
                    {[
                        { id: 'about', label: t('about'), icon: Info },
                        { id: 'solved', label: t('solvedProblems'), icon: CheckCircle2 },
                        { id: 'rating', label: t('ratingHistory'), icon: TrendingUp },
                        { id: 'achievements', label: t('achievements'), icon: Award },
                        { id: 'blogs', label: t('blogs'), icon: Newspaper },
                        { id: 'organizations', label: t('organizations'), icon: Shield },
                    ].map((tab) => (
                        <button
                            key={tab.id}
                            onClick={() => setActiveTab(tab.id as typeof activeTab)}
                            className={cn(
                                // Different property from `py-2`, so the 40px phone target
                                // cannot be overridden by the padding rule.
                                "flex items-center gap-2 px-4 sm:px-6 py-2 max-sm:min-h-10 rounded text-sm font-medium transition-all",
                                activeTab === tab.id
                                    ? "bg-primary text-primary-foreground"
                                    : "text-muted-foreground hover:bg-muted"
                            )}
                        >
                            <tab.icon size={16} />
                            {tab.label}
                        </button>
                    ))}
                </div>

                {/* PP Breakdown Section */}
                <div className="bg-card border rounded-md p-4 md:p-6 shadow-sm">
                    <button
                        onClick={() => setPpBreakdownOpen(!ppBreakdownOpen)}
                        className="w-full flex items-center justify-between"
                    >
                        <div className="flex items-center gap-3">
                            <div className="p-2 rounded-xl bg-primary/10">
                                <BarChart3 size={20} className="text-primary" />
                            </div>
                            <div className="text-left">
                                <h3 className="text-lg font-semibold tracking-tight">{t('ppBreakdownTitle')}</h3>
                                <p className="text-xs text-muted-foreground">{t('ppBreakdownSubtitle')}</p>
                            </div>
                        </div>
                        <div className="flex items-center gap-2">
                            {/* Same precision as the breakdown panel below. */}
                            <span className="text-2xl font-semibold text-primary">{user.performance_points.toFixed(2)}</span>
                            {ppBreakdownOpen ? <ChevronUp size={20} className="text-muted-foreground" /> : <ChevronDown size={20} className="text-muted-foreground" />}
                        </div>
                    </button>

                    <AnimatePresence>
                        {ppBreakdownOpen && (
                            <motion.div
                                initial={{ height: 0, opacity: 0 }}
                                animate={{ height: 'auto', opacity: 1 }}
                                exit={{ height: 0, opacity: 0 }}
                                transition={{ duration: 0.3 }}
                                className="overflow-hidden"
                            >
                                <div className="pt-6 space-y-6">
                                    {ppBreakdownLoading ? (
                                        <div className="space-y-4">
                                            <Skeleton className="h-24 w-full rounded-md" />
                                            <Skeleton className="h-64 w-full rounded-md" />
                                        </div>
                                    ) : ppBreakdown ? (
                                        <>
                                            {/* Summary Cards */}
                                            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                                                <div className="bg-muted/30 rounded-md p-4 border text-center">
                                                    <p className="text-xs font-medium text-muted-foreground">{t('weightedSum')}</p>
                                                    <p className="text-2xl font-semibold text-primary">{ppBreakdown.weighted_sum.toFixed(2)}</p>
                                                </div>
                                                <div className="bg-muted/30 rounded-md p-4 border text-center">
                                                    <p className="text-xs font-medium text-muted-foreground">{t('bonusPoints')}</p>
                                                    <p className="text-2xl font-semibold text-success">{ppBreakdown.bonus.bonus_points.toFixed(2)}</p>
                                                    <p className="text-xs text-muted-foreground mt-1">{t('problemsSolvedCount', { count: ppBreakdown.bonus.solved_count })}</p>
                                                </div>
                                                <div className="bg-primary/10 rounded-md p-4 border border-primary/20 text-center">
                                                    <p className="text-xs font-medium text-muted-foreground">{t('totalPP')}</p>
                                                    <p className="text-2xl font-semibold text-primary">{ppBreakdown.total.toFixed(2)}</p>
                                                </div>
                                            </div>

                                            {/* Problems Table */}
                                            <div className="overflow-x-auto custom-scrollbar">
                                                <table className="w-full text-left border-collapse">
                                                    <thead>
                                                        <tr className="bg-muted/30 border-b">
                                                            <th className="px-4 py-3 text-xs font-medium text-muted-foreground">#</th>
                                                            <th className="px-4 py-3 text-xs font-medium text-muted-foreground">{t('problem')}</th>
                                                            <th className="px-4 py-3 text-xs font-medium text-muted-foreground text-right">{t('points')}</th>
                                                            <th className="px-4 py-3 text-xs font-medium text-muted-foreground text-right">{t('weight')}</th>
                                                            <th className="px-4 py-3 text-xs font-medium text-muted-foreground text-right">{t('contribution')}</th>
                                                        </tr>
                                                    </thead>
                                                    <tbody className="divide-y divide-muted/50">
                                                        {ppBreakdown.problems.slice(0, 100).map((p, idx) => (
                                                            <tr key={idx} className="hover:bg-muted/5 transition-colors">
                                                                <td className="px-4 py-3 text-sm font-medium text-muted-foreground">{idx + 1}</td>
                                                                <td className="px-4 py-3">
                                                                    {p.code ? (
                                                                        <Link
                                                                            href={`/problem/${p.code}`}
                                                                            className="text-sm font-medium hover:text-primary transition-colors"
                                                                        >
                                                                            {p.code}
                                                                        </Link>
                                                                    ) : <span className="text-sm text-muted-foreground">{t('membersOnlyProblem')}</span>}
                                                                    <p className="text-xs text-muted-foreground truncate max-w-[200px]">{p.name}</p>
                                                                </td>
                                                                <td className="px-4 py-3 text-right text-sm font-medium">{p.points.toFixed(2)}</td>
                                                                <td className="px-4 py-3 text-right">
                                                                    <span className="text-xs font-medium text-muted-foreground">{p.weight.toFixed(4)}</span>
                                                                </td>
                                                                <td className="px-4 py-3 text-right">
                                                                    <span className="text-sm font-medium text-primary">{p.contribution.toFixed(2)}</span>
                                                                </td>
                                                            </tr>
                                                        ))}
                                                    </tbody>
                                                </table>
                                            </div>

                                            {/* Formula Info */}
                                            <div className="bg-muted/20 rounded-xl p-4 border border-dashed">
                                                <p className="text-xs font-medium text-muted-foreground mb-2">{t('ppFormula')}</p>
                                                <code className="text-xs font-mono text-muted-foreground block">
                                                    {t('ppFormulaExpression')}
                                                </code>
                                            </div>
                                        </>
                                    ) : (
                                        <p className="text-center text-muted-foreground italic py-12">{t('noPPBreakdown')}</p>
                                    )}
                                </div>
                            </motion.div>
                        )}
                    </AnimatePresence>
                </div>

                {user.contribution_breakdown && (
                    <ContributionBreakdown breakdown={user.contribution_breakdown} total={user.contribution_points} />
                )}

                {/* Tab Content */}
                <div className="min-h-[60vh] relative">
                    <AnimatePresence mode="wait">
                        {activeTab === 'solved' && (
                            <motion.div
                                key="solved"
                                initial={{ opacity: 0, y: 10 }}
                                animate={{ opacity: 1, y: 0 }}
                                exit={{ opacity: 0, y: -10 }}
                                className="space-y-6"
                            >
                                {solvedStats && solvedStats.difficulty.length > 0 && <SolvedBreakdown stats={solvedStats} />}
                                <div className="bg-card border rounded-md p-4 shadow-sm">
                                    <h3 className="text-xl font-semibold tracking-tight mb-6 flex items-center gap-2">
                                        {t('solvedProblems')}
                                        <Badge variant="secondary" className="font-medium">{user.problem_count}</Badge>
                                    </h3>
                                    {solvedLoading ? (
                                        <div className="space-y-3">
                                            {Array.from({ length: 8 }).map((_, i) => <Skeleton key={i} className="h-12 w-full rounded-lg" />)}
                                        </div>
                                    ) : solvedData && solvedData.length > 0 ? (
                                        <div className="overflow-x-auto custom-scrollbar">
                                            <table className="w-full text-left border-collapse">
                                                <thead>
                                                    <tr className="bg-muted/30 border-b">
                                                        <th className="px-4 py-3 text-xs font-medium text-muted-foreground">{t('problem')}</th>
                                                        {solvedSortHeader('date', t('date'))}
                                                        <th className="px-4 py-3 text-xs font-medium text-muted-foreground">{t('language')}</th>
                                                        <th className="px-4 py-3 text-xs font-medium text-muted-foreground text-right">{t('tests')}</th>
                                                        {solvedSortHeader('points', t('points'), true)}
                                                    </tr>
                                                </thead>
                                                <tbody className="divide-y divide-muted/50">
                                                    {sortedSolved.map((p) => (
                                                        <tr key={p.code} className="hover:bg-muted/5 transition-colors">
                                                            <td className="px-4 py-3">
                                                                <Link href={`/problem/${p.code}`} className="text-sm font-medium hover:text-primary transition-colors">
                                                                    {p.code}
                                                                </Link>
                                                                <p className="text-xs text-muted-foreground truncate max-w-[260px]">{p.name}</p>
                                                            </td>
                                                            <td className="px-4 py-3 text-sm text-muted-foreground whitespace-nowrap">
                                                                {dayjs(p.date).format('ll')}
                                                            </td>
                                                            <td className="px-4 py-3 text-sm font-mono text-muted-foreground">{p.language}</td>
                                                            <td className="px-4 py-3 text-right text-sm text-muted-foreground whitespace-nowrap">
                                                                {formatPts(p.case_points)} / {formatPts(p.case_total)}
                                                            </td>
                                                            <td className="px-4 py-3 text-right text-sm font-medium">{p.points.toFixed(2)}</td>
                                                        </tr>
                                                    ))}
                                                </tbody>
                                            </table>
                                        </div>
                                    ) : (
                                        <p className="text-center text-muted-foreground italic py-12 border border-dashed rounded-md bg-muted/20">{t('noProblemsSolved')}</p>
                                    )}
                                </div>
                            </motion.div>
                        )}

                        {activeTab === 'achievements' && (
                            <motion.div
                                key="achievements"
                                initial={{ opacity: 0, y: 10 }}
                                animate={{ opacity: 1, y: 0 }}
                                exit={{ opacity: 0, y: -10 }}
                                className="space-y-6"
                            >
                                <div className="bg-card border rounded-md p-4 shadow-sm">
                                    <h3 className="text-xl font-semibold tracking-tight mb-6 flex items-center gap-2">
                                        {t('achievements')}
                                        {achievements && (
                                            <Badge variant="secondary" className="font-medium">
                                                {achievements.items.filter((item) => item.level > 0).length}
                                            </Badge>
                                        )}
                                    </h3>
                                    {claimedKeys.length > 0 && (
                                        <p className="mb-4 rounded-md border border-warning/40 bg-warning/10 px-3 py-2 text-sm font-medium text-amber-700 dark:text-amber-300">
                                            {t('newAchievementsBanner', { n: claimedKeys.length })}
                                        </p>
                                    )}
                                    {achievementsLoading ? (
                                        <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-3">
                                            {Array.from({ length: 6 }).map((_, i) => <Skeleton key={i} className="h-24 w-full rounded-md" />)}
                                        </div>
                                    ) : achievements ? (
                                        <AchievementGrid items={achievements.items} hiddenRemaining={achievements.hidden_remaining} newKeys={claimedKeys} isOwner={isOwner} />
                                    ) : (
                                        <p className="text-center text-muted-foreground italic py-12">{t('noProblemsSolved')}</p>
                                    )}
                                </div>
                            </motion.div>
                        )}

                        {activeTab === 'blogs' && (
                            <motion.div
                                key="blogs"
                                initial={{ opacity: 0, y: 10 }}
                                animate={{ opacity: 1, y: 0 }}
                                exit={{ opacity: 0, y: -10 }}
                                className="space-y-6"
                            >
                                <div className="bg-card border rounded-md p-4 shadow-sm">
                                    <div className="flex items-center justify-between gap-2 mb-6">
                                        <h3 className="text-xl font-semibold tracking-tight flex items-center gap-2">
                                            {t('blogs')}
                                            {typeof blogData?.total === 'number' && (
                                                <Badge variant="secondary" className="font-medium">{blogData.total}</Badge>
                                            )}
                                        </h3>
                                        <Link
                                            href={`/user/${user.username}/blog`}
                                            className="text-sm font-medium text-muted-foreground hover:text-primary transition-colors flex items-center gap-1"
                                        >
                                            {t('viewAllBlogs')}
                                            <ArrowUpRight size={14} />
                                        </Link>
                                    </div>
                                    {blogsLoading ? (
                                        <div className="space-y-3">
                                            {Array.from({ length: 4 }).map((_, i) => <Skeleton key={i} className="h-14 w-full rounded-lg" />)}
                                        </div>
                                    ) : blogData && blogData.data.length > 0 ? (
                                        <div className="divide-y divide-muted/50">
                                            {blogData.data.map((post) => (
                                                <Link
                                                    key={post.id}
                                                    href={`/post/${post.id}-${post.slug}`}
                                                    className="flex items-center justify-between gap-4 py-4 group/post"
                                                >
                                                    <div className="min-w-0">
                                                        <p className="text-sm font-medium truncate group-hover/post:text-primary transition-colors">{post.title}</p>
                                                        <p className="text-xs text-muted-foreground mt-1">
                                                            {dayjs(post.publish_on).format('ll')}
                                                        </p>
                                                    </div>
                                                    <ArrowUpRight size={18} className="text-muted-foreground shrink-0" />
                                                </Link>
                                            ))}
                                        </div>
                                    ) : (
                                        <p className="text-center text-muted-foreground italic py-12 border border-dashed rounded-md bg-muted/20">{t('noBlogs')}</p>
                                    )}
                                </div>
                                {blogData && (blogData.total ?? 0) > BLOG_PAGE_SIZE && (
                                    <PaginationBar
                                        page={blogPage}
                                        onPageChange={setBlogPage}
                                        total={blogData.total}
                                        pageSize={BLOG_PAGE_SIZE}
                                    />
                                )}
                            </motion.div>
                        )}

                        {activeTab === 'rating' && (
                            <motion.div
                                key="rating"
                                initial={{ opacity: 0, y: 10 }}
                                animate={{ opacity: 1, y: 0 }}
                                exit={{ opacity: 0, y: -10 }}
                                className="space-y-6"
                            >
                                <div className="bg-card border rounded-md p-4 shadow-sm">
                                    <div className="flex items-center justify-between mb-8">
                                        <h3 className="text-xl font-semibold tracking-tight">{t('performanceAndRating')}</h3>
                                        <div className="flex bg-muted/30 p-1 rounded-xl">
                                            <button
                                                onClick={() => setRatingView('chart')}
                                                className={cn(
                                                    "px-4 py-2 rounded-lg text-xs font-medium transition-all",
                                                    ratingView === 'chart' ? "bg-primary text-primary-foreground shadow-sm" : "text-muted-foreground hover:bg-muted"
                                                )}
                                            >
                                                {t('chartView')}
                                            </button>
                                            <button
                                                onClick={() => setRatingView('table')}
                                                className={cn(
                                                    "px-4 py-2 rounded-lg text-xs font-medium transition-all",
                                                    ratingView === 'table' ? "bg-primary text-primary-foreground shadow-sm" : "text-muted-foreground hover:bg-muted"
                                                )}
                                            >
                                                {t('tableView')}
                                            </button>
                                        </div>
                                    </div>

                                    {ratingView === 'chart' ? (
                                        <div className="h-[240px] sm:h-[400px] w-full">
                                            {ratingLoading ? (
                                                <Skeleton className="h-full w-full rounded-md" />
                                            ) : ratingData && ratingData.length > 0 ? (
                                                <ResponsiveContainer width="100%" height="100%">
                                                    <AreaChart data={ratingData} margin={{ top: 10, right: 30, left: 0, bottom: 0 }}>
                                                        <defs>
                                                            <linearGradient id="colorRating" x1="0" y1="0" x2="0" y2="1">
                                                                <stop offset="5%" stopColor="hsl(var(--primary))" stopOpacity={0.3} />
                                                                <stop offset="95%" stopColor="hsl(var(--primary))" stopOpacity={0} />
                                                            </linearGradient>
                                                        </defs>
                                                        <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="hsl(var(--muted-foreground))" opacity={0.1} />
                                                        <XAxis
                                                            dataKey="date"
                                                            axisLine={false}
                                                            tickLine={false}
                                                            tick={{ fontSize: 10, fontWeight: 700, fill: 'hsl(var(--muted-foreground))' }}
                                                            tickFormatter={(str) => dayjs(str).format('MMM YYYY')}
                                                            minTickGap={30}
                                                        />
                                                        <YAxis
                                                            axisLine={false}
                                                            tickLine={false}
                                                            tick={{ fontSize: 10, fontWeight: 700, fill: 'hsl(var(--muted-foreground))' }}
                                                            domain={['auto', 'auto']}
                                                        />
                                                        <Tooltip content={<RatingTooltip />} />
                                                        {ratingBands().map((band) => (
                                                            <ReferenceArea
                                                                key={band.title}
                                                                y1={band.from}
                                                                y2={band.to ?? 4000}
                                                                fill={band.fill}
                                                                fillOpacity={0.12}
                                                                ifOverflow="hidden"
                                                            />
                                                        ))}
                                                        <ReferenceLine
                                                            y={1900}
                                                            strokeDasharray="4 4"
                                                            stroke="hsl(var(--muted-foreground))"
                                                        />
                                                        <Area
                                                            type="monotone"
                                                            dataKey="rating"
                                                            stroke="hsl(var(--primary))"
                                                            strokeWidth={3}
                                                            fillOpacity={1}
                                                            fill="url(#colorRating)"
                                                            animationDuration={1500}
                                                        />
                                                    </AreaChart>
                                                </ResponsiveContainer>
                                            ) : (
                                                <div className="h-full border-2 border-dashed rounded-md flex flex-col items-center justify-center text-muted-foreground gap-4">
                                                    <TrendingUp size={48} className="opacity-10" />
                                                    <p className="font-medium">{t('noRatedContests')}</p>
                                                </div>
                                            )}
                                        </div>
                                    ) : (
                                        <div className="overflow-x-auto custom-scrollbar">
                                            <table className="w-full text-left border-collapse">
                                                <thead>
                                                    <tr className="bg-muted/30 border-b">
                                                        <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground">{t('date')}</th>
                                                        <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground">{t('contest')}</th>
                                                        <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center">{t('rank')}</th>
                                                        <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center">{t('rating')}</th>
                                                        <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center">{t('rankTitle')}</th>
                                                    </tr>
                                                </thead>
                                                <tbody className="divide-y divide-muted/50">
                                                    {ratingLoading ? (
                                                        Array.from({ length: 5 }).map((_, i) => (
                                                            <tr key={i}>
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4"><Skeleton className="h-4 w-24" /></td>
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4"><Skeleton className="h-4 w-40" /></td>
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4"><Skeleton className="h-4 w-12 mx-auto" /></td>
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4"><Skeleton className="h-4 w-16 mx-auto" /></td>
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4"><Skeleton className="h-4 w-20 mx-auto" /></td>
                                                            </tr>
                                                        ))
                                                    ) : ratingData && ratingData.length > 0 ? (
                                                        ratingData.slice().reverse().map((entry, idx) => (
                                                            <tr key={idx} className="hover:bg-muted/5 transition-colors">
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-sm font-medium">
                                                                    {dayjs(entry.date).format('ll')}
                                                                </td>
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                                                    {entry.kind === 'decay' ? (
                                                                        <span className="text-sm font-medium text-rose-500">
                                                                            {t('missedContest', { contest: entry.contest })} −{entry.amount}
                                                                        </span>
                                                                    ) : (
                                                                        <Link href={`/contest/${entry.contest_key}`} className="text-sm font-medium hover:text-primary transition-colors">
                                                                            {entry.contest}
                                                                        </Link>
                                                                    )}
                                                                </td>
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center">
                                                                    <span className="text-sm font-medium">
                                                                        {entry.kind === 'decay' ? '-' : entry.rank}
                                                                    </span>
                                                                </td>
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center">
                                                                    <span className={cn(
                                                                        "text-xs font-medium px-2 py-1 rounded-md",
                                                                        getRankBadgeColor(entry.rating),
                                                                        "text-white"
                                                                    )}>
                                                                        {entry.rating}
                                                                    </span>
                                                                </td>
                                                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center">
                                                                    <span className={cn("text-xs font-medium", getRankColor(entry.rating))}>
                                                                        {getRankTitle(entry.rating)}
                                                                    </span>
                                                                </td>
                                                            </tr>
                                                        ))
                                                    ) : (
                                                        <tr>
                                                            <td colSpan={5} className="px-6 py-12 text-center text-muted-foreground">
                                                                {t('noRatingHistory')}
                                                            </td>
                                                        </tr>
                                                    )}
                                                </tbody>
                                            </table>
                                        </div>
                                    )}
                                </div>
                            </motion.div>
                        )}

                        {activeTab === 'organizations' && (
                            <motion.div
                                key="organizations"
                                initial={{ opacity: 0, y: 10 }}
                                animate={{ opacity: 1, y: 0 }}
                                exit={{ opacity: 0, y: -10 }}
                                className="grid grid-cols-1 md:grid-cols-2 gap-4"
                            >
                                {user.organizations.map((org) => (
                                    <div key={org.id} className="bg-card border rounded-md p-4 md:p-6 flex justify-between items-center group hover:border-primary/50 transition-colors shadow-sm">
                                        <div className="flex items-center gap-4">
                                            <div className="w-12 h-12 rounded-md bg-muted flex items-center justify-center font-semibold text-lg">
                                                {org.name[0]}
                                            </div>
                                            <div className="space-y-1">
                                                <h4 className="font-medium tracking-tight group-hover:text-primary transition-colors">{org.name}</h4>
                                                <p className="text-xs font-medium text-muted-foreground ">{t('activeMember')}</p>
                                            </div>
                                        </div>
                                        <ArrowUpRight size={20} className="text-muted-foreground group-hover:text-primary transition-colors" />
                                    </div>
                                ))}
                                {user.organizations.length === 0 && (
                                    <div className="col-span-full py-20 text-center text-muted-foreground border-2 border-dashed rounded-md">
                                        <Shield size={48} className="mx-auto mb-4 opacity-10" />
                                        <p className="font-medium italic">{t('noOrganizations')}</p>
                                    </div>
                                )}
                            </motion.div>
                        )}

                        {activeTab === 'about' && (
                            <motion.div
                                key="about"
                                initial={{ opacity: 0, y: 10 }}
                                animate={{ opacity: 1, y: 0 }}
                                exit={{ opacity: 0, y: -10 }}
                                className="space-y-6"
                            >
                                <div className="bg-card border rounded-md p-4 shadow-sm space-y-4">
                                    <div className="flex flex-wrap items-center justify-between gap-2">
                                        <h3 className="text-xl font-semibold tracking-tight">{t('submissionActivity')}</h3>
                                        {analyticsError ? (
                                            <span className="text-xs font-medium text-destructive">{t('activityError')}</span>
                                        ) : !analyticsLoading && (
                                            <span className="text-xs font-medium text-muted-foreground">
                                                {t('activitySummary', { count: activityTotal })}
                                            </span>
                                        )}
                                    </div>
                                    {analyticsLoading ? (
                                        <Skeleton className="h-28 w-full rounded-md" />
                                    ) : heatmapWeeks.length === 0 ? (
                                        <p className="text-sm text-muted-foreground italic py-8 text-center border border-dashed rounded-md bg-muted/20">
                                            {t('noActivity')}
                                        </p>
                                    ) : (
                                        // Scrolls sideways on narrow screens only. The grid is a block
                                        // (w-max), not inline-flex: an inline box sits on a text line
                                        // whose descender space made it taller than this box, and with
                                        // overflow-x set that showed a vertical scrollbar.
                                        <div className="overflow-x-auto overflow-y-hidden custom-scrollbar">
                                            {/* One summary label for the grid; the 365 cells are
                                                decorative and would only add noise to a screen
                                                reader (the title attribute still serves hover). */}
                                            <div
                                                className="flex w-max gap-2"
                                                role="img"
                                                aria-label={t('activitySummary', { count: activityTotal })}
                                            >
                                                <div className="flex flex-col gap-1 pr-1 text-xs font-medium text-muted-foreground">
                                                    {weekdayLabels.map((label, i) => (
                                                        <span key={i} className="h-3 leading-3">{label}</span>
                                                    ))}
                                                </div>
                                                <div className="flex gap-1">
                                                    {heatmapWeeks.map((week, wi) => (
                                                        <div key={wi} className="flex flex-col gap-1">
                                                            {week.map((cell, di) => cell === null ? (
                                                                <div key={di} className="w-3 h-3" />
                                                            ) : (
                                                                <div
                                                                    key={cell.date}
                                                                    aria-hidden="true"
                                                                    title={t('activityDay', { count: cell.count, date: dayLabel.format(new Date(`${cell.date}T00:00:00Z`)) })}
                                                                    className={cn(
                                                                        'w-3 h-3 rounded-sm',
                                                                        cell.frozen ? 'bg-sky-300 dark:bg-sky-700' :
                                                                            cell.level === 0 ? 'bg-muted' :
                                                                                cell.level === 1 ? 'bg-primary/35' :
                                                                                    cell.level === 2 ? 'bg-primary/55' :
                                                                                        cell.level === 3 ? 'bg-primary/75' :
                                                                                            'bg-primary'
                                                                    )}
                                                                />
                                                            ))}
                                                        </div>
                                                    ))}
                                                </div>
                                            </div>
                                        </div>
                                    )}
                                    <div className="flex flex-wrap items-center gap-2 text-xs font-medium text-muted-foreground">
                                        {!analyticsLoading && heatmapWeeks.length > 0 && (
                                            <>
                                                <span>{t('less')}</span>
                                                {[0, 1, 2, 3, 4].map((level) => (
                                                    <span
                                                        key={level}
                                                        className={cn(
                                                            'w-3 h-3 rounded-sm',
                                                            level === 0 && 'bg-muted',
                                                            level === 1 && 'bg-primary/35',
                                                            level === 2 && 'bg-primary/55',
                                                            level === 3 && 'bg-primary/75',
                                                            level === 4 && 'bg-primary'
                                                        )}
                                                    />
                                                ))}
                                                <span>{t('more')}</span>
                                                <span className="w-3 h-3 rounded-sm bg-sky-300 dark:bg-sky-700 ml-2" />
                                                <span>{t('heatmapFrozen')}</span>
                                            </>
                                        )}
                                        <Link
                                            href={`/submissions?user=${encodeURIComponent(user.username)}`}
                                            className="ml-auto inline-flex items-center gap-1 rounded-md border px-2.5 py-1 hover:text-primary hover:border-primary transition-colors"
                                        >
                                            {t('viewSubmissions')}
                                            <ArrowUpRight size={14} />
                                        </Link>
                                    </div>
                                </div>

                                <div className="bg-card border rounded-md p-4 shadow-sm prose prose-sm dark:prose-invert max-w-none min-h-[40vh]">
                                    <h3 className="text-xl font-semibold tracking-tight mb-6">{t('aboutUser', { username: user.username })}</h3>
                                    {user.about ? (
                                        <Markdown content={user.about} safe className="prose-sm prose-img:my-1 prose-img:inline break-words leading-relaxed text-muted-foreground" />
                                    ) : (
                                        <p className="italic text-muted-foreground/50">{t('noAboutInfo')}</p>
                                    )}
                                </div>
                            </motion.div>
                        )}
                    </AnimatePresence>
                </div>
            </div>
        </div>
    );
}
