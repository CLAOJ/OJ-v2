'use client';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import api from '@/lib/api';
import { useSpreadRefetch } from '@/hooks/useSpreadRefetch';
import { useCommentHash } from '@/hooks/useCommentHash';
import { useJoinContest } from '@/hooks/useJoinContest';
import { fetchContest, useAskAtEnd } from '@/lib/activeContest';
import { contestSubmissions, useLock } from '@/lib/examLock';
import { ContestClarificationList } from '@/components/contests/ClarificationList';
import { AccessIcons } from '@/components/contests/AccessIcons';
import { ModeBadges } from '@/components/contests/ModeBadges';
import { RegisterButton } from '@/components/contests/RegisterButton';
import { ContestDetail, RankingResponse, ContestParticipation } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { HiddenNotice } from '@/components/common/HiddenNotice';
import { Badge } from '@/components/ui/Badge';
import { PaginationBar } from '@/components/ui/PaginationBar';
import {
    buildScoreboardCsv,
    contestTimeLimitSeconds,
    countTotalAc,
    formatClock,
    formatCountdown,
    parseContestTab,
    type ContestTab, serverNow,
} from '@/lib/contestView';
import { useState, useEffect, use } from 'react';
import { useSearchParams } from 'next/navigation';
import { useRouter, usePathname } from '@/navigation';
import {
    Trophy,
    Clock,
    LayoutDashboard,
    ListOrdered,
    BarChart3,
    Lock,
    Play,
    CheckCircle2,
    Info,
    Activity,
    Wifi,
    Megaphone,
    MessageCircleQuestion,
    Users,
    Download,
    FileText,
    LogOut,
    Pencil
} from 'lucide-react';
import { cn, getRankColor, getRankBadgeColor, getRatingChangeColor, formatRatingChange, contestFormatLabel, formatPts } from '@/lib/utils';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import { motion, AnimatePresence } from 'framer-motion';
import { Link } from '@/navigation';
import Comments from '@/components/common/Comments';
import MathRenderer from '@/components/ui/MathRenderer';
import { useWebSocketContext, useEventChannel } from '@/contexts/WebSocketContext';
import { useRequireAuth } from '@/hooks/useRequireAuth';
import { toast } from 'sonner';

dayjs.extend(relativeTime);

const PARTICIPATION_PAGE_SIZE = 50;
const CONTEST_QUERIES = ['contest'];

export default function ContestPageContent({ params, initial }: { params: Promise<{ key: string }>; initial?: ContestDetail | null }) {
    const { key } = use(params);
    const t = useTranslations('Contest');
    const confirm = useConfirm();
    const tAuth = useTranslations('Auth');
    const tCommon = useTranslations('Common');
    const { requireAuth } = useRequireAuth();
    const searchParams = useSearchParams();
    const router = useRouter();
    const pathname = usePathname();
    // Deep-linkable tabs: ?tab=participation etc. The URL follows every tab
    // change, and the tab a link to this page that is opened from it (the bell).
    const urlTab = searchParams.get('tab');
    const [activeTab, setActiveTab] = useState<ContestTab>(() => parseContestTab(urlTab));
    const [seenUrlTab, setSeenUrlTab] = useState(urlTab);
    if (urlTab !== seenUrlTab) {
        setSeenUrlTab(urlTab);
        setActiveTab(parseContestTab(urlTab));
    }
    // A notification leads to one comment, and those are on the first tab.
    const commentTarget = useCommentHash();
    const [seenCommentTarget, setSeenCommentTarget] = useState(commentTarget);
    if (commentTarget !== seenCommentTarget) {
        setSeenCommentTarget(commentTarget);
        if (commentTarget.id) setActiveTab('dashboard');
    }
    useEffect(() => {
        if (!commentTarget.id) return;
        const next = new URLSearchParams(window.location.search);
        if (!next.has('tab')) return;
        next.delete('tab');
        // Not the router: it would drop the hash or scroll.
        window.history.replaceState(null, '', `${window.location.pathname}${next.size ? `?${next}` : ''}${window.location.hash}`);
    }, [commentTarget]);
    const [timeLeft, setTimeLeft] = useState<string>('');
    const [includeVirtual, setIncludeVirtual] = useState(false);
    const [showNames, setShowNames] = useState(true);
    const [showOrgs, setShowOrgs] = useState(true);
    const [participationPage, setParticipationPage] = useState(1);
    // v1 /contest/<c>/participations/<user>: ?user= narrows the participation
    // tab to one competitor. Follow the URL so the view is linkable.
    const urlUser = searchParams.get('user') || '';
    const [participationUser, setParticipationUser] = useState(urlUser);
    const [seenUrlUser, setSeenUrlUser] = useState(urlUser);
    if (urlUser !== seenUrlUser) {
        setSeenUrlUser(urlUser);
        setParticipationUser(urlUser);
        setParticipationPage(1);
    }
    const queryClient = useQueryClient();
    const { status } = useWebSocketContext();

    const selectTab = (tab: ContestTab) => {
        setActiveTab(tab);
        // Keep any other query params (e.g. a future ?from= link) intact.
        const next = new URLSearchParams(searchParams.toString());
        next.set('tab', tab);
        router.replace(`${pathname}?${next.toString()}`, { scroll: false });
    };

    const { data: contest, isLoading: isFetching } = useQuery({
        queryKey: ['contest', key],
        initialData: initial ?? undefined,
        initialDataUpdatedAt: 0,
        queryFn: () => fetchContest(key),
    });

    const { data: ranking, isLoading: isRankingFetching, dataUpdatedAt: rankingUpdatedAt } = useQuery({
        queryKey: ['contest-ranking', key, includeVirtual],
        queryFn: async () => {
            const res = await api.get<RankingResponse>(`/contest/${key}/ranking`, {
                params: includeVirtual ? { include_virtual: 'true' } : {}
            });
            return res.data;
        },
        enabled: activeTab === 'scoreboard',
        refetchInterval: (query) => {
            if (activeTab !== 'scoreboard') return false;
            const contestData = queryClient.getQueryData<ContestDetail>(['contest', key]);
            if (!contestData) return false;
            const now = serverNow(contestData.clock);
            const isRunning = now.isAfter(contestData.start_time) && now.isBefore(contestData.end_time);
            return isRunning || query.state.data?.results_pending ? 10000 : false;
        }
    });

    const { data: participations, isLoading: isParticipationsFetching } = useQuery({
        queryKey: ['contest-participations', key, includeVirtual, participationUser, participationPage],
        queryFn: async () => {
            const res = await api.get<{ results: ContestParticipation[]; total: number; scoreboard_hidden?: boolean }>(
                `/contest/${key}/participations`,
                {
                    params: {
                        page: participationPage,
                        page_size: PARTICIPATION_PAGE_SIZE,
                        ...(includeVirtual ? { include_virtual: 'true' } : {}),
                        ...(participationUser ? { user: participationUser } : {})
                    }
                }
            );
            return res.data;
        },
        enabled: activeTab === 'participation'
    });

    const clearParticipationUser = () => {
        setParticipationUser('');
        const next = new URLSearchParams(searchParams.toString());
        next.delete('user');
        const query = next.toString();
        router.replace(query ? `${pathname}?${query}` : pathname, { scroll: false });
    };

    const { join, isJoining, dialog } = useJoinContest();
    const lock = useLock();
    // What the contest closed, and the way back in, change when the time is up.
    useAskAtEnd(contest?.participation_end && serverNow(contest.clock).isBefore(contest.participation_end)
        ? Date.parse(contest.participation_end) - (contest.clock ?? 0) : undefined, CONTEST_QUERIES);

    // The scoreboard row stays, so a later join resumes the same participation,
    // except in a strict contest and in a virtual run, which end here.
    const { mutate: leaveContest, isPending: isLeaving } = useMutation({
        mutationFn: async () => {
            await api.post(`/contest/${key}/leave`);
        },
        onSuccess: () => {
            // A strict contest had closed much of what was loaded.
            queryClient.invalidateQueries();
        },
        onError: (err: unknown) => {
            const message = (err as { response?: { data?: { error?: string } } }).response?.data?.error;
            toast.error(message || t('leaveFailed'));
        }
    });

    useEffect(() => {
        if (!contest) return;

        let interval: ReturnType<typeof setInterval> | undefined;
        // In the contest, count the viewer's own window: a virtual run (or a
        // time-limited one) starts at join, not at the contest's start.
        const start = dayjs(contest.participation_start ?? contest.start_time);
        // Their own time may be over while the contest still runs.
        const own = contest.participation_end && serverNow(contest.clock).isBefore(contest.participation_end);
        const end = dayjs(own ? contest.participation_end : contest.end_time);
        const tick = () => {
            const now = serverNow(contest.clock);

            if (now.isBefore(start)) {
                setTimeLeft(`${t('startIn')} ${formatCountdown(start.diff(now))}`);
            } else if (now.isBefore(end)) {
                setTimeLeft(`${t('endsIn')} ${formatCountdown(end.diff(now))}`);
            } else {
                setTimeLeft(t('ended'));
                clearInterval(interval);
            }
        };
        // Fill the badge right away; it used to stay empty for the first second.
        tick();
        if (serverNow(contest.clock).isBefore(end)) interval = setInterval(tick, 1000);

        return () => clearInterval(interval);
    }, [contest, t]);

    // A graded contest submission changed someone's score.
    const refetchStandings = useSpreadRefetch(() => {
        queryClient.invalidateQueries({ queryKey: ['contest-ranking', key] });
        queryClient.invalidateQueries({ queryKey: ['contest-participations', key] });
    });
    useEventChannel(key ? `contest_${key}` : null, (data) => {
        if ((data as { type?: string } | null)?.type === 'update') refetchStandings();
    });

    // "Updated N ago" only means something while the live socket is feeding the board.
    const lastLiveUpdate = activeTab === 'scoreboard' && status === 'connected' && rankingUpdatedAt ? new Date(rankingUpdatedAt) : null;

    if (isFetching) return <div className="p-8 max-w-7xl mx-auto"><Skeleton className="h-[60vh] w-full rounded-md" /></div>;
    if (!contest) return <div className="p-8 text-center text-muted-foreground">{t('notFound')}</div>;

    const now = serverNow(contest.clock);
    const isRunning = now.isAfter(contest.start_time) && now.isBefore(contest.end_time);
    const isPast = now.isAfter(contest.end_time);
    // Also between the end on this page's clock and the server's answer.
    const timeUp = isRunning && !!(contest.time_up || (contest.participation_end && now.isAfter(contest.participation_end)));
    // The pointer may stay on a participation whose time is over.
    const inRun = !!contest.is_in_contest && !(contest.participation_end && now.isAfter(contest.participation_end));
    const leaveText = contest.is_virtual ? 'leaveConfirmVirtual' : contest.strict_run ? 'leaveConfirmStrict' : 'leaveConfirm';
    const limitSeconds = contestTimeLimitSeconds(contest.time_limit);
    const totalAc = ranking ? countTotalAc(ranking.rankings.filter(r => !r.is_disqualified), ranking.problems) : [];

    const downloadScoreboardCsv = () => {
        if (!ranking) return;
        const csv = buildScoreboardCsv({
            problems: ranking.problems,
            rows: ranking.rankings,
            includeName: showNames,
            includeOrg: showOrgs,
        });
        // BOM so Excel opens the UTF-8 usernames correctly.
        const blob = new Blob(['\uFEFF' + csv], { type: 'text/csv;charset=utf-8' });
        const url = URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = url;
        link.download = `ranking_${key}.csv`;
        link.click();
        // Revoking synchronously can cancel the download in some browsers.
        setTimeout(() => URL.revokeObjectURL(url), 0);
    };

    return (
        <div className="max-w-7xl mx-auto space-y-4 pb-20 mt-4">
            {dialog}
            <HiddenNotice kind="contest" canEdit={contest.can_edit} visible={contest.is_visible} editHref={`/admin/contests/${key}/edit`} />
            {/* Contest Header */}
            <div className="relative overflow-hidden rounded-md border bg-card">
                <div className="absolute top-0 right-0 p-16 opacity-5 pointer-events-none rotate-12">
                    <Trophy size={240} className="text-primary" />
                </div>

                <div className="p-4 md:p-6 md:pb-4 space-y-4 relative">
                    <div className="space-y-4">
                        <div className="flex flex-wrap items-center gap-2 md:gap-4">
                            <Badge variant="outline" className="px-2.5 py-1 md:px-4 md:py-1.5 rounded border-primary/20 bg-primary/5 text-primary text-xs md:text-sm font-medium shadow-sm">
                                {!contest.format || contest.format === 'default'
                                    ? t('formatBadgeDefault')
                                    : t('formatBadge', { format: contestFormatLabel(contest.format, t('formatDefault')) })}
                            </Badge>
                            <div className="flex items-center gap-2 text-xs md:text-sm font-medium text-muted-foreground bg-muted/30 px-2.5 py-1 md:px-4 md:py-1.5 rounded border border-dashed">
                                <Clock size={14} className="text-primary" />
                                {timeLeft}
                            </div>
                            {inRun && contest.is_virtual && <Badge variant="secondary">{t('bar.virtual')}</Badge>}
                            <ModeBadges contest={contest} />
                            <AccessIcons contest={contest} size={18} />
                        </div>
                        <h1 className="text-2xl sm:text-4xl md:text-6xl font-semibold tracking-tight md:tracking-tighter leading-tight md:leading-none">
                            {contest.name}
                        </h1>
                    </div>

                    <div className="flex flex-wrap items-center gap-2 md:gap-4 md:pt-4">
                        {inRun ? (
                            <button
                                onClick={() => requireAuth(async () => {
                                    if (await confirm(t(leaveText), { title: t('leaveContest'), confirmText: t('leaveContest') })) leaveContest();
                                }, tAuth('loginToJoinContest'))}
                                disabled={isLeaving}
                                className="px-4 h-10 rounded-md font-medium transition-all flex items-center gap-3 bg-muted/40 border hover:bg-muted disabled:opacity-50"
                            >
                                <LogOut size={18} />
                                {t('leaveContest')}
                            </button>
                        ) : now.isBefore(contest.start_time) ? (
                            <>
                                <RegisterButton contest={contest} registered={!!contest.is_registered} />
                                {!!contest.registered_count && (
                                    <span className="flex items-center gap-2 text-sm text-muted-foreground">
                                        <Users size={16} />
                                        {t('registeredCount', { count: contest.registered_count })}
                                    </span>
                                )}
                            </>
                        ) : contest.left ? (
                            <p className="text-sm text-muted-foreground">{t('leftNote')}</p>
                        ) : timeUp ? (
                            <>
                                <p className="w-full text-sm text-muted-foreground">{t('timeUpNote')}</p>
                                <button
                                    onClick={() => join({ ...contest, strict: false })}
                                    disabled={isJoining}
                                    className="px-4 h-10 rounded-md border bg-muted/40 font-medium transition-colors hover:bg-muted disabled:opacity-50"
                                >
                                    {t('spectate')}
                                </button>
                            </>
                        ) : (isRunning || isPast) && (
                            <button
                                onClick={() => join(contest)}
                                disabled={isJoining}
                                className="px-4 h-10 rounded-md font-medium transition-all flex items-center gap-3 bg-primary text-primary-foreground"
                            >
                                <Play size={20} fill="currentColor" />
                                {isPast ? t('virtualJoin') : t('joinContest')}
                            </button>
                        )}
                        <div className="flex items-center gap-2 px-3 md:px-6 h-10 rounded-md bg-card border font-medium text-sm shadow-sm group">
                            <BarChart3 size={18} className="text-muted-foreground" />
                            {contest.is_rated ? t('rated') : t('unrated')}
                        </div>
                        {/* v1 contest-tabs.html "Edit" tab, for Contest.is_editable_by. */}
                        {contest.can_edit && (
                            <Link
                                href={`/admin/contests/${key}/edit`}
                                className="flex items-center gap-2 px-4 h-10 rounded-md bg-card border font-medium text-sm shadow-sm hover:bg-muted transition-colors"
                            >
                                <Pencil size={16} className="text-muted-foreground" />
                                {t('editContest')}
                            </Link>
                        )}
                    </div>
                </div>

                {contest.results_at && (
                    <p className="px-4 pb-4 text-sm text-muted-foreground md:px-6">
                        {t('resultsAt', { time: dayjs(contest.results_at).format('ll HH:mm') })} {t(`notice.counted.${contest.counted ?? 'last'}`)}
                    </p>
                )}

                {/* Navigation Tabs */}
                <div className="relative px-4 md:px-6 border-t bg-muted/10">
                    <div className="flex gap-6 md:gap-10 overflow-x-auto no-scrollbar whitespace-nowrap">
                        {[
                            { id: 'dashboard', label: t('dashboard'), icon: LayoutDashboard, href: null },
                            { id: 'problems', label: t('problems'), icon: ListOrdered, href: null },
                            { id: 'scoreboard', label: t('scoreboard'), icon: BarChart3, href: null },
                            { id: 'participation', label: t('participation'), icon: Users, href: null },
                            ...(contest.use_clarifications ? [{ id: 'clarifications', label: t('qa.title'), icon: MessageCircleQuestion, href: null }] : []),
                            { id: 'submissions', label: t('submissions'), icon: FileText, href: contestSubmissions(key, lock), external: true },
                            { id: 'stats', label: t('statistics'), icon: Activity, href: `/contest/${key}/stats`, external: true }
                        ].map((tab) => (
                            <button
                                key={tab.id}
                                onClick={() => tab.href ? window.location.href = tab.href : selectTab(tab.id as ContestTab)}
                                className={cn(
                                    "relative py-3.5 md:py-6 text-xs md:text-sm font-medium flex items-center gap-2 md:gap-3 transition-all cursor-pointer",
                                    activeTab === tab.id ? "text-primary" : "text-muted-foreground hover:text-foreground"
                                )}
                            >
                                <tab.icon size={16} />
                                {tab.label}
                                {activeTab === tab.id && !tab.href && (
                                    <motion.div layoutId="tab-underline-contest" className="absolute bottom-0 left-0 right-0 h-1.5 bg-primary rounded-t-full" />
                                )}
                            </button>
                        ))}
                    </div>
                    {/* Scroll cue: the strip overflows on phones (6 tabs), so the right
                        edge fades below sm only. The fade is a sibling of the scrolling
                        row so it stays pinned while the tabs slide under it. */}
                    <div aria-hidden className="pointer-events-none hidden max-sm:block absolute inset-y-0 right-0 w-8 bg-gradient-to-l from-muted/60 to-transparent" />
                </div>
            </div>

            {/* Main Content */}
            <AnimatePresence mode="wait">
                {activeTab === 'dashboard' && (
                    <motion.div
                        key="dashboard"
                        initial={{ opacity: 0, scale: 0.98 }}
                        animate={{ opacity: 1, scale: 1 }}
                        exit={{ opacity: 0, scale: 0.98 }}
                        className="grid grid-cols-1 lg:grid-cols-3 gap-4"
                    >
                        <div className="lg:col-span-2 space-y-4">
                            {contest.announcements && contest.announcements.length > 0 && (
                                <section className="p-4 rounded-md border bg-card shadow-sm space-y-4">
                                    <div className="flex items-center gap-3">
                                        <Megaphone size={18} className="text-primary" />
                                        <h2 className="text-xl font-semibold tracking-tight">{t('announcements')}</h2>
                                    </div>
                                    <div className="space-y-4">
                                        {contest.announcements.map((announcement) => (
                                            <article key={announcement.id} className="border-l-2 border-primary/40 pl-4 space-y-1">
                                                <div className="flex flex-wrap items-baseline justify-between gap-2">
                                                    <h3 className="text-sm font-semibold">{announcement.title}</h3>
                                                    <time className="text-xs text-muted-foreground">
                                                        {dayjs(announcement.date).format('ll HH:mm')}
                                                    </time>
                                                </div>
                                                <div className="prose prose-zinc dark:prose-invert max-w-none text-sm leading-relaxed">
                                                    <MathRenderer content={announcement.description} />
                                                </div>
                                            </article>
                                        ))}
                                    </div>
                                </section>
                            )}

                            <section className="p-4 rounded-md border bg-card shadow-sm space-y-4 md:min-h-[40vh]">
                                <div className="space-y-2 md:space-y-4">
                                    <h2 className="text-xl md:text-3xl font-semibold tracking-tight">{t('dashboard')}</h2>
                                    <div className="h-1 md:h-1.5 w-12 md:w-20 bg-primary rounded-full" />
                                </div>

                                {contest.summary && (
                                    <div className="bg-muted/30 border border-dashed rounded-md p-4 text-sm font-medium leading-relaxed italic text-muted-foreground">
                                        {contest.summary}
                                    </div>
                                )}

                                {contest.description?.trim() && (
                                    <div className="prose prose-zinc dark:prose-invert max-w-none leading-relaxed">
                                        <MathRenderer content={contest.description} />
                                    </div>
                                )}

                                {/* v1 shows the problem list on the contest page itself;
                                    a placeholder sentence used to stand in for it. */}
                                {contest.problems.length > 0 && (
                                    <ol className="divide-y border rounded-md">
                                        {contest.problems.map((prob, idx) => (
                                            <li key={prob.code}>
                                                <Link
                                                    href={`/problem/${prob.code}?contest=${key}`}
                                                    className="flex items-center gap-3 px-4 py-2.5 hover:bg-muted/40 transition-colors"
                                                >
                                                    <span className="w-6 font-mono text-sm text-muted-foreground">{prob.label ?? idx + 1}</span>
                                                    <span className="flex-1 font-medium">{prob.name}</span>
                                                    {prob.is_solved && <CheckCircle2 size={16} className="text-success" aria-label={t('solved')} />}
                                                    <span className="text-sm tabular-nums text-muted-foreground">{formatPts(prob.points)}</span>
                                                </Link>
                                            </li>
                                        ))}
                                    </ol>
                                )}
                            </section>

                            <section className="pt-4">
                                <Comments page={`c:${key}`} closed={contest.comments_locked && (isRunning || inRun) ? t('commentsClosed') : undefined} />
                            </section>
                        </div>

                        <div className="space-y-6">
                            <section className="p-4 rounded-md border bg-card shadow-sm space-y-4">
                                <h3 className="text-sm font-semibold text-primary flex items-center gap-3">
                                    <Info size={16} />
                                    {t('rulesAndFormat')}
                                </h3>
                                <div className="space-y-4">
                                    <div className="space-y-1.5">
                                        <p className="text-sm font-medium text-muted-foreground">{t('contestSystem')}</p>
                                        <p className="text-sm font-medium">{contestFormatLabel(contest.format, t('formatDefault'))}</p>
                                    </div>
                                    <div className="space-y-1.5">
                                        <p className="text-sm font-medium text-muted-foreground">{t('timeConstraint')}</p>
                                        <p className="text-sm font-medium">
                                            {limitSeconds > 0
                                                ? t('fixedWindow', { duration: formatClock(limitSeconds) })
                                                : t('infiniteWindow')}
                                        </p>
                                    </div>
                                    <div className="pt-4 border-t space-y-4">
                                        <div className="flex items-center justify-between gap-3 text-sm font-medium">
                                            <span className="text-muted-foreground">{t('scoreboard')}</span>
                                            {isPast || (contest.scoreboard_visibility ?? 'V') === 'V'
                                                ? <span className="text-success">{tCommon('public')}</span>
                                                : <span className="text-right">{t(contest.scoreboard_visibility === 'P' ? 'scoreboardHiddenP' : 'scoreboardHiddenC')}</span>}
                                        </div>
                                        <div className="flex items-center justify-between text-sm font-medium">
                                            <span className="text-muted-foreground">{t('clars')}</span>
                                            <span className={contest.use_clarifications ? 'text-primary' : 'text-muted-foreground'}>{tCommon(contest.use_clarifications ? 'enabled' : 'disabled')}</span>
                                        </div>
                                    </div>
                                </div>
                            </section>

                            <section className="p-4 rounded-md bg-zinc-900 text-zinc-100 border border-zinc-800 space-y-4">
                                <h3 className="text-sm font-semibold text-zinc-100 flex items-center gap-3">
                                    <Clock size={16} />
                                    {t('timeline')}
                                </h3>
                                <div className="space-y-6 relative pl-4 border-l border-zinc-700">
                                    <div className="relative">
                                        <div className="absolute -left-[21px] top-1 w-2.5 h-2.5 rounded-full bg-emerald-500" />
                                        <p className="text-sm font-medium text-zinc-200">{t('startTime')}</p>
                                        <p className="text-sm font-medium">{dayjs(contest.start_time).format('ll HH:mm')}</p>
                                    </div>
                                    <div className="relative">
                                        <div className="absolute -left-[21px] top-1 w-2.5 h-2.5 rounded-full bg-rose-500" />
                                        <p className="text-sm font-medium text-zinc-200">{t('endTime')}</p>
                                        <p className="text-sm font-medium">{dayjs(contest.end_time).format('ll HH:mm')}</p>
                                    </div>
                                </div>
                            </section>
                        </div>
                    </motion.div>
                )}

                {activeTab === 'problems' && (
                    <motion.div
                        key="problems"
                        initial={{ opacity: 0, y: 30 }}
                        animate={{ opacity: 1, y: 0 }}
                        exit={{ opacity: 0, y: -30 }}
                        className="space-y-4"
                    >
                        {contest.problems.length > 0 ? (
                            <div className="bg-card border rounded-md overflow-x-auto shadow-sm">
                                <table className="w-full text-left border-collapse">
                                    <thead>
                                        <tr className="bg-muted/30 border-b">
                                            <th className="px-2 py-2.5 xl:px-10 xl:py-6 text-xs font-medium text-muted-foreground w-12 md:w-24 text-center">#</th>
                                            <th className="px-2 py-2.5 xl:px-6 xl:py-6 text-xs font-medium text-muted-foreground">{t('problem')}</th>
                                            <th className="px-1 py-2.5 xl:px-6 xl:py-6 text-xs font-medium text-muted-foreground text-center w-10 md:w-32"><span className="sr-only md:not-sr-only">{tCommon('status')}</span></th>
                                            <th className="px-2 py-2.5 xl:px-6 xl:py-6 text-xs font-medium text-muted-foreground text-center w-14 md:w-32">{t('points')}</th>
                                            <th className="hidden sm:table-cell px-3 xl:px-10 py-2.5 xl:py-6 text-xs font-medium text-muted-foreground text-center w-32">{t('acRate')}</th>
                                        </tr>
                                    </thead>
                                    <tbody className="divide-y">
                                        {contest.problems.map((prob, idx) => (
                                            <tr key={prob.code} className="group hover:bg-muted/10 transition-colors">
                                                <td className="px-2 py-2.5 xl:px-10 xl:py-6 text-center">
                                                    <div className="mx-auto size-8 md:size-10 rounded-lg md:rounded-xl bg-primary/5 flex items-center justify-center font-medium text-sm text-primary group-hover:bg-primary group-hover:text-primary-foreground transition-all">
                                                        {prob.label ?? idx + 1}
                                                    </div>
                                                </td>
                                                <td className="px-2 py-2.5 xl:px-6 xl:py-6">
                                                    <Link
                                                        href={`/problem/${prob.code}?contest=${key}`}
                                                        className="block space-y-1 outline-none"
                                                    >
                                                        <h4 className="text-[15px] md:text-lg font-semibold group-hover:text-primary transition-colors">{prob.name}</h4>
                                                        <div className="text-xs font-mono font-medium text-muted-foreground opacity-50">{prob.code}</div>
                                                    </Link>
                                                </td>
                                                <td className="px-1 py-2.5 xl:px-6 xl:py-6 text-center">
                                                    {prob.is_solved && (
                                                        <div className="inline-flex items-center justify-center p-1 md:p-2 rounded-full bg-success/10 text-success">
                                                            <CheckCircle2 className="size-[18px] md:size-6" />
                                                        </div>
                                                    )}
                                                </td>
                                                <td className="px-2 py-2.5 xl:px-6 xl:py-6 text-center">
                                                    <span className="text-sm font-medium">{formatPts(prob.points)}</span>
                                                </td>
                                                <td className="hidden sm:table-cell px-3 xl:px-10 py-2.5 xl:py-6 text-center">
                                                    <div className="flex flex-col items-center gap-1.5">
                                                        <span className="text-xs font-medium">{Math.round(prob.ac_rate)}%</span>
                                                        <div className="w-16 h-1 bg-muted rounded-full overflow-hidden">
                                                            <div className="h-full bg-primary" style={{ width: `${prob.ac_rate}%` }} />
                                                        </div>
                                                    </div>
                                                </td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        ) : (
                            <div className="p-24 text-center rounded-md border border-dashed bg-card flex flex-col items-center gap-4">
                                <Lock size={64} className="text-primary opacity-10 animate-pulse" />
                                <div className="space-y-1">
                                    <p className="text-lg font-semibold tracking-tight">{t('accessRestricted')}</p>
                                    <p className="text-sm font-medium text-muted-foreground">
                                        {contest.is_active
                                            ? t('problemsJoinToSee', { count: contest.problem_count ?? 0 })
                                            : t('problemsVisibleAfterStart')}
                                    </p>
                                </div>
                            </div>
                        )}
                    </motion.div>
                )}

                {activeTab === 'scoreboard' && (
                    <motion.div
                        key="ranking"
                        initial={{ opacity: 0, scale: 0.95 }}
                        animate={{ opacity: 1, scale: 1 }}
                        exit={{ opacity: 0, scale: 0.95 }}
                        className="rounded-md border bg-card overflow-hidden"
                    >
                        {/* Scoreboard Header with Live Indicator */}
                        <div className="flex flex-wrap items-center justify-between gap-3 px-2 py-2.5 md:px-4 md:py-4 border-b bg-muted/30">
                            <div className="flex items-center gap-3">
                                <BarChart3 size={20} className="text-primary" />
                                <h3 className="text-sm font-semibold ">{t('scoreboard')}</h3>
                            </div>
                            <div className="flex flex-wrap items-center gap-3">
                                <label className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground cursor-pointer">
                                    <input
                                        type="checkbox"
                                        checked={showNames}
                                        onChange={(e) => setShowNames(e.target.checked)}
                                        className="accent-primary"
                                    />
                                    {t('showNames')}
                                </label>
                                <label className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground cursor-pointer">
                                    <input
                                        type="checkbox"
                                        checked={showOrgs}
                                        onChange={(e) => setShowOrgs(e.target.checked)}
                                        className="accent-primary"
                                    />
                                    {t('showOrganizations')}
                                </label>
                                <label className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground cursor-pointer">
                                    <input
                                        type="checkbox"
                                        checked={includeVirtual}
                                        onChange={(e) => setIncludeVirtual(e.target.checked)}
                                        className="accent-primary"
                                    />
                                    {t('showVirtual')}
                                </label>
                                <button
                                    onClick={downloadScoreboardCsv}
                                    disabled={!ranking || ranking.results_hidden}
                                    className="flex items-center gap-1.5 rounded-md border px-3 py-1.5 text-xs font-medium transition-colors hover:bg-muted disabled:opacity-40"
                                >
                                    <Download size={14} />
                                    {t('exportCsv')}
                                </button>
                                {isRunning && status === 'connected' && (
                                    <span className="flex items-center gap-2 px-3 py-1.5 rounded bg-success/10 text-success text-xs font-medium animate-pulse">
                                        <span className="w-2 h-2 rounded-full bg-success" />
                                        <Wifi size={14} />
                                        <span className="hidden sm:inline">{t('live')}</span>
                                    </span>
                                )}
                                {lastLiveUpdate && (
                                    <span className="text-xs text-muted-foreground font-medium">
                                        {t('updatedAgo', { time: dayjs(lastLiveUpdate).fromNow() })}
                                    </span>
                                )}
                            </div>
                        </div>
                        {(ranking?.results_hidden || ranking?.results_pending) && (
                            <p role="status" className="border-b bg-muted/30 px-4 py-3 text-sm md:px-6">
                                {ranking.results_hidden ? t('resultsHidden', { time: dayjs(contest.end_time).format('ll HH:mm') }) : t('resultsPending')}
                            </p>
                        )}
                        <div className="overflow-x-auto custom-scrollbar">
                            <table className="w-full text-left border-collapse">
                                <thead>
                                    <tr className="bg-muted/30 border-b">
                                        <th className="px-2 py-2.5 xl:px-10 xl:py-6 text-xs font-medium text-muted-foreground w-20 text-center">{t('rank')}</th>
                                        <th className="px-2 py-2.5 xl:px-8 xl:py-6 text-xs font-medium text-muted-foreground">{t('competitor')}</th>
                                        <th className="px-2 py-2.5 xl:px-6 xl:py-6 text-xs font-medium text-muted-foreground text-center w-24">{t('rating')}</th>
                                        <th className="px-2 py-2.5 xl:px-8 xl:py-6 text-xs font-medium text-muted-foreground text-center">{t('total')}</th>
                                        {ranking?.problems.map((p, i) => (
                                            <th key={i} className="px-2 py-2.5 xl:px-4 xl:py-6 text-xs font-medium text-muted-foreground text-center w-28">
                                                {p.code ? (
                                                    <Link
                                                        href={`/contest/${key}/rank/${p.code}`}
                                                        title={t('bestSolutionsFor', { label: p.label })}
                                                        className="hover:text-primary transition-colors"
                                                    >
                                                        {p.label}
                                                    </Link>
                                                ) : p.label}
                                                <div className="mt-0.5 text-[11px] font-normal tabular-nums opacity-70">{formatPts(p.points)}</div>
                                                {p.is_pretested && (
                                                    <div className="mt-1 inline-block rounded bg-pretest px-1.5 py-0.5 text-[11px] font-medium text-pretest-foreground">{t('pretest')}</div>
                                                )}
                                            </th>
                                        ))}
                                        <th className="px-2 py-2.5 xl:px-10 xl:py-6 text-xs font-medium text-muted-foreground text-center">{t('window')}</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-muted/50">
                                    {ranking?.rankings.map((row, rowIndex) => (
                                        <tr key={row.participation_id ?? `${row.username}-${rowIndex}`} className={cn("hover:bg-muted/5 transition-colors", row.is_disqualified && "bg-destructive/5 opacity-70")}>
                                            <td className="px-2 py-2.5 xl:px-10 xl:py-8 text-center">
                                                <span className={cn(
                                                    "inline-flex items-center justify-center w-9 h-9 rounded-xl font-medium text-sm",
                                                    row.is_disqualified || ranking.results_hidden ? "bg-muted text-muted-foreground" :
                                                    row.rank === 1 ? "bg-amber-700 text-white" :
                                                        row.rank === 2 ? "bg-zinc-400 text-white" :
                                                            row.rank === 3 ? "bg-orange-600 text-white" :
                                                                "bg-muted text-muted-foreground"
                                                )}>
                                                    {(!ranking.results_hidden && row.rank) || '?'}
                                                </span>
                                            </td>
                                            <td className="px-2 py-2.5 xl:px-8 xl:py-8">
                                                <div className="flex flex-col gap-0.5">
                                                    <div className="flex items-center gap-2 min-w-0">
                                                        <Link href={`/user/${row.username}`} className={cn("font-medium text-base hover:underline truncate min-w-0", getRankColor(row.rating), row.is_disqualified && "line-through")}>
                                                            {row.username}
                                                        </Link>
                                                        {row.is_virtual && (
                                                            <Badge variant="outline" className="text-xs h-4 shrink-0 whitespace-nowrap">{t('virtual')}</Badge>
                                                        )}
                                                        {row.is_disqualified && (
                                                            <Badge variant="destructive" className="text-xs h-4 shrink-0 whitespace-nowrap">{t('disqualified')}</Badge>
                                                        )}
                                                    </div>
                                                    {showNames && row.display_name && row.display_name !== row.username && (
                                                        <span className="text-xs text-muted-foreground">{row.display_name}</span>
                                                    )}
                                                    {showOrgs && row.organization && (
                                                        <span className="text-xs text-muted-foreground">{row.organization.short_name}</span>
                                                    )}
                                                </div>
                                            </td>
                                            <td className="px-2 py-2.5 xl:px-6 xl:py-8 text-center">
                                                <div className="flex flex-col items-center gap-1">
                                                    {row.rating ? (
                                                        <>
                                                            <span className={cn(
                                                                "text-xs font-medium px-2 py-0.5 rounded-md",
                                                                getRankBadgeColor(row.rating),
                                                                "text-white"
                                                            )}>
                                                                {row.rating}
                                                            </span>
                                                            {row.rating_change !== undefined && row.rating_change !== null && (
                                                                <span className={cn(
                                                                    "text-xs font-medium",
                                                                    getRatingChangeColor(row.rating_change)
                                                                )}>
                                                                    {formatRatingChange(row.rating_change)}
                                                                </span>
                                                            )}
                                                        </>
                                                    ) : (
                                                        <span className="text-xs text-muted-foreground font-medium">{tCommon('notAvailable')}</span>
                                                    )}
                                                </div>
                                            </td>
                                            <td className={cn("px-2 py-2.5 xl:px-8 xl:py-8 text-center font-semibold text-xl tracking-tighter", row.is_disqualified ? "text-muted-foreground line-through" : "text-primary")}>
                                                {ranking.results_hidden ? '-' : formatPts(row.score)}
                                            </td>
                                            {row.breakdown.map((b, i) => {
                                            const problemCode = ranking?.problems[i]?.code;
                                            const maxPoints = ranking?.problems[i]?.points ?? 0;
                                            // v1 full-score vs partial-score cells: full AC green, partial amber.
                                            const isFull = !!b && maxPoints > 0 && b.points >= maxPoints;
                                            const isPartial = !!b && b.points > 0 && !isFull;
                                            const scoreClass = cn(
                                                "text-sm font-medium px-2 py-1 rounded-lg inline-block min-w-[50px] shadow-sm",
                                                // v1 pretest-* cells: these scores are not final, so they get their own colour.
                                                ranking?.problems[i]?.is_pretested ? cn("bg-pretest text-pretest-foreground hover:bg-pretest/90", isFull && "font-bold", !isFull && !isPartial && !b?.submitted && "text-red-300")
                                                    : isFull ? "bg-success hover:bg-success/90 text-success-foreground"
                                                    : isPartial ? "bg-warning hover:bg-warning/90 text-warning-foreground"
                                                        : "bg-zinc-200 text-zinc-500 dark:bg-zinc-800"
                                            );
                                            return (
                                                <td key={i} className="px-2 py-2.5 xl:px-4 xl:py-8 text-center">
                                                    {b ? (
                                                        <div className="space-y-1.5">
                                                            {problemCode ? (
                                                                <Link
                                                                    href={`/contest/${key}/rank/${problemCode}`}
                                                                    className={scoreClass}
                                                                >
                                                                    {b.submitted ? t('submitted') : formatPts(b.points)}
                                                                </Link>
                                                            ) : (
                                                                <div className={scoreClass}>{b.submitted ? t('submitted') : formatPts(b.points)}</div>
                                                            )}
                                                            <div className="text-xs text-muted-foreground font-medium opacity-50">
                                                                {b.time ? formatClock(b.time) : '-'}{b.bonus ? <span title={t('bonus')}> +{formatPts(b.bonus)}</span> : null}
                                                            </div>
                                                        </div>
                                                    ) : <span className="text-muted-foreground/30 text-lg">·</span>}
                                                </td>
                                            );
                                        })}
                                            <td className="px-2 py-2.5 xl:px-10 xl:py-8 text-center font-medium font-mono text-xs text-muted-foreground">
                                                {row.cumtime ? formatClock(row.cumtime) : '-'}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                                {ranking && ranking.rankings.length > 0 && (
                                    <tfoot>
                                        <tr className="border-t bg-muted/20">
                                            <td colSpan={2} className="px-8 py-3 text-xs font-semibold text-muted-foreground">
                                                {t('totalAc')}
                                            </td>
                                            <td colSpan={2} />
                                            {totalAc.map((count, i) => (
                                                <td key={i} className="px-4 py-3 text-center text-xs font-semibold">
                                                    {count}
                                                </td>
                                            ))}
                                            <td />
                                        </tr>
                                    </tfoot>
                                )}
                            </table>
                            {ranking?.scoreboard_hidden && (
                                <p className="p-12 text-center text-sm text-muted-foreground">{t('scoreboardHidden')}</p>
                            )}
                            {isRankingFetching && (
                                <div className="p-24 space-y-4">
                                    <Skeleton className="h-16 w-full rounded-md" />
                                    <Skeleton className="h-16 w-full rounded-md opacity-60" />
                                    <Skeleton className="h-16 w-full rounded-md opacity-30" />
                                </div>
                            )}
                        </div>
                    </motion.div>
                )}
                {activeTab === 'clarifications' && (
                    <motion.div key="clarifications" initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }}>
                        <ContestClarificationList contestKey={key} canCreate={inRun && isRunning && !!contest.use_clarifications} live={isRunning} />
                    </motion.div>
                )}
            {activeTab === 'participation' && (
                    <motion.div
                        key="participation"
                        initial={{ opacity: 0, scale: 0.95 }}
                        animate={{ opacity: 1, scale: 1 }}
                        exit={{ opacity: 0, scale: 0.95 }}
                        className="rounded-md border bg-card overflow-hidden"
                    >
                        <div className="flex flex-wrap items-center justify-between gap-3 px-4 py-4 border-b bg-muted/30">
                            <div className="flex items-center gap-3">
                                <Users size={20} className="text-primary" />
                                <h3 className="text-sm font-semibold ">{t('participation')}</h3>
                                {participationUser && (
                                    <>
                                        <Badge variant="secondary" className="text-xs">
                                            {t('participationUserFilter', { user: participationUser })}
                                        </Badge>
                                        <button
                                            onClick={clearParticipationUser}
                                            className="text-xs font-medium text-muted-foreground hover:text-primary transition-colors"
                                        >
                                            {t('clearUserFilter')}
                                        </button>
                                    </>
                                )}
                            </div>
                            <label className="flex items-center gap-1.5 text-xs font-medium text-muted-foreground cursor-pointer">
                                <input
                                    type="checkbox"
                                    checked={includeVirtual}
                                    onChange={(e) => { setIncludeVirtual(e.target.checked); setParticipationPage(1); }}
                                    className="accent-primary"
                                />
                                {t('showVirtual')}
                            </label>
                        </div>
                        <div className="overflow-x-auto custom-scrollbar">
                            <table className="w-full text-left border-collapse">
                                <thead>
                                    <tr className="bg-muted/30 border-b">
                                        <th className="px-2 py-2.5 xl:px-8 xl:py-4 text-xs font-medium text-muted-foreground w-16 text-center">#</th>
                                        <th className="px-2 py-2.5 xl:px-8 xl:py-4 text-xs font-medium text-muted-foreground">{t('competitor')}</th>
                                        <th className="px-2 py-2.5 xl:px-6 xl:py-4 text-xs font-medium text-muted-foreground text-center w-28">{t('score')}</th>
                                        <th className="hidden sm:table-cell px-2 py-2.5 xl:px-6 xl:py-4 text-xs font-medium text-muted-foreground text-center w-32">{t('time')}</th>
                                        <th className="px-2 py-2.5 xl:px-8 xl:py-4 text-xs font-medium text-muted-foreground text-center w-32">{tCommon('status')}</th>
                                    </tr>
                                </thead>
                                <tbody className="divide-y divide-muted/50">
                                    {participations?.results.map((row, index) => (
                                        <tr key={`${row.user}-${index}`} className={cn("hover:bg-muted/5 transition-colors", row.is_disqualified && "bg-destructive/5 opacity-70")}>
                                            <td className="px-2 py-2.5 xl:px-8 xl:py-4 text-center text-xs font-medium text-muted-foreground">
                                                {(participationPage - 1) * PARTICIPATION_PAGE_SIZE + index + 1}
                                            </td>
                                            <td className="px-2 py-2.5 xl:px-8 xl:py-4">
                                                <div className="flex flex-col gap-0.5">
                                                    <div className="flex items-center gap-2">
                                                        <Link href={`/user/${row.user}`} className="font-medium hover:text-primary transition-colors">
                                                            {row.user}
                                                        </Link>
                                                        {row.is_virtual && (
                                                            <Badge variant="outline" className="text-xs h-4">{t('virtual')}</Badge>
                                                        )}
                                                    </div>
                                                    {row.display_name && row.display_name !== row.user && (
                                                        <span className="text-xs text-muted-foreground">{row.display_name}</span>
                                                    )}
                                                </div>
                                            </td>
                                            <td className="px-2 py-2.5 xl:px-6 xl:py-4 text-center font-semibold text-primary">
                                                {contest.results_at && !row.is_virtual ? '-' : formatPts(row.score)}
                                            </td>
                                            <td className="hidden sm:table-cell px-2 py-2.5 xl:px-6 xl:py-4 text-center font-mono text-xs text-muted-foreground">
                                                {row.cumtime ? formatClock(row.cumtime) : '-'}
                                            </td>
                                            <td className="px-2 py-2.5 xl:px-8 xl:py-4 text-center">
                                                {row.is_disqualified ? (
                                                    <Badge variant="destructive" className="text-xs">{t('disqualified')}</Badge>
                                                ) : (
                                                    <span className="text-xs text-muted-foreground">-</span>
                                                )}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                            {isParticipationsFetching && (
                                <div className="p-12 space-y-4">
                                    <Skeleton className="h-12 w-full rounded-md" />
                                    <Skeleton className="h-12 w-full rounded-md opacity-60" />
                                </div>
                            )}
                            {participations && participations.results.length === 0 && !isParticipationsFetching && (
                                <p className="p-12 text-center text-sm text-muted-foreground">
                                    {participations.scoreboard_hidden ? t('scoreboardHidden') : t('noParticipants')}
                                </p>
                            )}
                        </div>
                        {participations && !participations.scoreboard_hidden && (
                            <PaginationBar
                                page={participationPage}
                                onPageChange={setParticipationPage}
                                total={participations.total}
                                pageSize={PARTICIPATION_PAGE_SIZE}
                                className="rounded-none border-0 border-t"
                            />
                        )}
                    </motion.div>
                )}
            </AnimatePresence>
        </div>
    );
}
