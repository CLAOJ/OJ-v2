'use client';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import api from '@/lib/api';
import { Badge } from '@/components/ui/Badge';
import { AttemptBar } from '@/components/exams/AttemptBar';
import { ContestBar } from '@/components/contests/ContestBar';
import { buttonVariants } from '@/components/ui/Button';
import { afterSolving, readTrail } from '@/lib/problemTrail';
import { Skeleton } from '@/components/ui/Skeleton';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { AcceptedLabel } from '@/components/submission/AcceptedLabel';
import SubmissionSource from '@/components/submission/SubmissionSource';
import TestCaseResults from '@/components/submission/TestCaseResults';
import { use, useState, useEffect, useSyncExternalStore } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { motion } from 'framer-motion';
import {
    ChevronRight,
    Clock,
    HardDrive,
    User,
    Calendar,
    Cpu,
    FileCode,
    AlertCircle,
    CheckCircle2,
    XCircle,
    Timer,
    MemoryStick,
    Award,
    RefreshCw,
    Loader2,
    ArrowLeft,
    ArrowRight,
    GitCompare,
    Server
} from 'lucide-react';
import { cn, getStatusColor, getStatusVariant, formatTestPts } from '@/lib/utils';
import { useRunningAttempt } from '@/lib/examAttempts';
import { useLeaveFor, useLock } from '@/lib/examLock';
import type { SeasonGreeting } from '@/lib/season';
import { statusKey } from '@/lib/submissionStatus';
import { formatMemoryMb, summarizeTestScore } from '@/lib/submissionDetail';
import { problemResubmitPath } from '@/lib/submissionFile';
import dayjs from 'dayjs';
import { useWebSocketContext, useEventChannel } from '@/contexts/WebSocketContext';
import type { ApiError } from '@/lib/api';

interface TestCase {
    case: number;
    status: string;
    time: number | null;
    memory: number | null;
    points: number | null;
    total: number | null;
    feedback: string;
    extended_feedback?: string;
    input?: string;
    answer?: string;
    output?: string;
}

export interface SubmissionDetail {
    id: number;
    event_channel?: string;
    problem: string;
    problem_name?: string;
    problem_points?: number;
    user: string;
    date: string;
    language: string;
    language_name?: string;
    judged_on?: string;
    /** Judged on the pretests only. */
    is_pretested?: boolean;
    status: string;
    result: string | null;
    points: number | null;
    time: number | null;
    memory: number | null;
    source: string;
    case_points: number;
    case_total: number;
    test_cases: TestCase[];
    error?: string;
    /** The result waits for the end of a mock exam or a contest. */
    held?: boolean;
    held_for?: 'exam' | 'contest' | null;
    /** Contest it was made in; null outside one or when the viewer may not open it. */
    contest_key?: string | null;
}

// Compiler logs carry ANSI colour/erase codes (ESC[01;31m, ESC[K).
const stripAnsi = (s: string) => s.replace(/\x1b\[[0-9;]*[A-Za-z]/g, '');

const STATUS_INFO: Record<string, { color: string; icon: React.ReactNode }> = {
    'AC': {
        color: 'text-emerald-500',
        icon: <CheckCircle2 size={20} />
    },
    'WA': {
        color: 'text-red-500',
        icon: <XCircle size={20} />
    },
    'TLE': {
        color: 'text-yellow-600 dark:text-yellow-400',
        icon: <Timer size={20} />
    },
    'MLE': {
        color: 'text-amber-500',
        icon: <MemoryStick size={20} />
    },
    'OLE': {
        color: 'text-amber-500',
        icon: <AlertCircle size={20} />
    },
    'RTE': {
        color: 'text-purple-500',
        icon: <AlertCircle size={20} />
    },
    'CE': {
        color: 'text-purple-500',
        icon: <FileCode size={20} />
    },
    'IE': {
        color: 'text-zinc-500',
        icon: <AlertCircle size={20} />
    },
    'QU': {
        color: 'text-zinc-400',
        icon: <Clock size={20} />
    },
    'P': {
        color: 'text-blue-400',
        icon: <Loader2 size={20} className="animate-spin" />
    },
    'G': {
        color: 'text-blue-400',
        icon: <Loader2 size={20} className="animate-spin" />
    },
    'D': {
        color: 'text-emerald-500',
        icon: <CheckCircle2 size={20} />
    },
};

const noSubscription = () => () => {};

interface SubmissionPageContentProps {
    params: Promise<{ id: string }>;
    initial?: SubmissionDetail;
    /** Of the theme that shows, for an accepted result. */
    greeting?: SeasonGreeting | null;
}

export default function SubmissionPageContent({ params, initial, greeting = null }: SubmissionPageContentProps) {
    const resolvedParams = use(params);
    const id = resolvedParams.id;
    const t = useTranslations('Submissions');
    const confirm = useConfirm();
    const router = useRouter();
    const { user } = useAuth();
    const queryClient = useQueryClient();
    const { status: wsStatus } = useWebSocketContext();
    const [isRejudging, setIsRejudging] = useState(false);
    const [rejudgeError, setRejudgeError] = useState<string | null>(null);
    const [isAborting, setIsAborting] = useState(false);
    const [abortError, setAbortError] = useState<string | null>(null);
    const [lastUpdated, setLastUpdated] = useState<Date | null>(null);
    const [compareId, setCompareId] = useState<string>('');

    const { data: sub, isLoading, error: loadError } = useQuery({
        queryKey: ['submission', id],
        initialData: initial,
        // 403 = not allowed to see it (v1 can_see_detail); retrying will not help.
        retry: (count, err) => (err as ApiError).response?.status !== 403 && count < 3,
        queryFn: async () => {
            const res = await api.get<SubmissionDetail>(`/submission/${id}`);
            return res.data;
        },
        // Poll for updates when submission is being graded
        refetchInterval: (query) => {
            const submission = query.state.data;
            // A failed load (403 when logged out / not allowed, 404) is final:
            // polling it every second looped forever.
            if (!submission) return query.state.status === 'error' ? false : 1000;
            // While grading: live events drive refetches; polling is the fallback.
            if (['QU', 'P', 'G'].includes(submission.status)) {
                return wsStatus === 'connected' ? 15000 : 2000;
            }
            // The release sends an event too; polling is the fallback again.
            if (submission.held) return wsStatus === 'connected' ? 60000 : 10000;
            return false;
        }
    });

    // Exam mode and strict contests keep only what the student submitted in them open.
    const lock = useLock();
    const closed = !!lock && !!sub && !(sub.user === user?.username && lock.problems.includes(sub.problem)
        && Date.parse(sub.date) >= Date.parse(lock.startedAt));
    useLeaveFor(closed ? lock.home : null, closed ? lock.kind : null);

    // Live grading progress (bridge publishes to the submission's secret channel).
    useEventChannel(sub?.event_channel, () => {
        queryClient.invalidateQueries({ queryKey: ['submission', id] });
    });

    // Track last update time
    useEffect(() => {
        if (sub) {
            setLastUpdated(new Date());
        }
    }, [sub]);

    const handleRejudge = async () => {
        if (!(await confirm(t('rejudgeConfirm')))) return;

        setIsRejudging(true);
        setRejudgeError(null);
        try {
            await api.post(`/admin/submission/${id}/rejudge`);
            // Refresh submission data
            queryClient.invalidateQueries({ queryKey: ['submission', id] });
        } catch (caught) {
            const err = caught as ApiError;
            setRejudgeError(err.response?.data?.error || t('rejudgeError'));
        } finally {
            setIsRejudging(false);
        }
    };

    const isAdmin = hasPerm(user, 'judge.rejudge_submission');
    // v1 /submission/<id>/abort: the owner may abort their own queued/running
    // submission; staff use the admin abort path.
    const isOwner = !!user && !!sub && user.username === sub.user;
    const canAbort = isOwner && !!sub && ['QU', 'P', 'G'].includes(sub.status);
    // v1 /problem/<p>/resubmit/<submission> prefills from your own submission;
    // judge.resubmit_other may copy anyone's (the API enforces both).
    const canResubmit = !!sub && (isOwner || !!user?.permissions?.includes('judge.resubmit_other'));

    // The way on after the reader's own solution; not where a contest or an exam leads.
    // A mock exam that locks nothing counts too, and so does not knowing yet.
    const attempt = useRunningAttempt();
    const solved = isOwner && !lock && attempt === null && !sub?.contest_key && !sub?.held && sub?.result === 'AC';
    const failed = isOwner && !!sub?.result && sub.result !== 'AC' && sub.status !== 'IE';
    const trail = useSyncExternalStore(noSubscription, readTrail, () => null);
    const after = solved ? afterSolving(trail, sub.problem) : null;

    const handleAbort = async () => {
        if (!(await confirm(t('abortConfirm')))) return;
        setIsAborting(true);
        setAbortError(null);
        try {
            await api.post(`/submission/${id}/abort`);
            queryClient.invalidateQueries({ queryKey: ['submission', id] });
        } catch (err: unknown) {
            const message = (err as { response?: { data?: { error?: string } } }).response?.data?.error;
            setAbortError(message || t('abortError'));
        } finally {
            setIsAborting(false);
        }
    };

    // The greeting moves once when the result comes in on the open page.
    const grading = !!sub && ['QU', 'P', 'G'].includes(sub.status);
    const [sawGrading, setSawGrading] = useState(grading);
    if (grading && !sawGrading) setSawGrading(true);
    // Not for a result that is held back or stands for the pretests only.
    const shownGreeting = sub?.held || sub?.is_pretested ? null : greeting;

    const resultInfo = sub?.result ? STATUS_INFO[sub.result] : null;
    const statusInfo = sub?.status ? STATUS_INFO[sub.status] || { color: 'text-zinc-500', icon: <AlertCircle size={20} /> } : null;
    const testScore = summarizeTestScore(sub?.test_cases ?? []);

    if (isLoading) {
        return (
            <div className="max-w-7xl mx-auto space-y-4 lg:p-4">
                <Skeleton className="h-32 w-full" />
                <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
                    <Skeleton className="h-[60vh] lg:col-span-2" />
                    <Skeleton className="h-[60vh]" />
                </div>
            </div>
        );
    }

    if (closed) return null;

    const forbidden = (loadError as ApiError | null)?.response?.status === 403;
    if (!sub) return (
        <div className="flex items-center justify-center min-h-[60vh]">
            <div className="text-center space-y-4 max-w-md">
                <AlertCircle size={48} className="mx-auto text-muted-foreground" />
                <h2 className="text-2xl font-semibold">{t(forbidden ? 'noPermission' : 'notFound')}</h2>
                <p className="text-muted-foreground">{t(forbidden ? 'noPermissionDesc' : 'notFoundDesc')}</p>
                <Link
                    href={lock ? lock.mine : '/submissions'}
                    className="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:opacity-90 transition-opacity"
                >
                    <ArrowLeft size={18} />
                    {t('backToSubmissions')}
                </Link>
            </div>
        </div>
    );

    return (
        <div className="max-w-7xl mx-auto space-y-4 pb-20 lg:p-4">
            <ContestBar contestKey={sub.contest_key} problem={sub.problem} />
            <AttemptBar current={sub.problem} onlyIfPart />
            {/* Breadcrumb */}
            <nav className="flex items-center gap-2 text-sm text-muted-foreground">
                <Link href={lock ? lock.mine : '/submissions'} className="hover:text-foreground transition-colors">
                    {t('title')}
                </Link>
                <ChevronRight size={14} />
                <span className="font-medium text-foreground">#{id}</span>
            </nav>

            {/* Header Card */}
            <motion.header
                initial={{ opacity: 0, y: 20 }}
                animate={{ opacity: 1, y: 0 }}
                className="bg-card border rounded-md p-4 lg:p-6 shadow-sm"
            >
                <div className="flex flex-col lg:flex-row justify-between gap-4 lg:gap-6">
                    {/* Left: Title & Info */}
                    <div className="space-y-3 lg:space-y-4 min-w-0">
                        <h1 className="text-xl sm:text-3xl font-semibold tracking-tight [overflow-wrap:anywhere]">
                            <Link
                                href={`/problem/${sub.problem}${sub.contest_key ? `?contest=${sub.contest_key}` : ''}`}
                                className="underline-offset-4 hover:text-primary hover:underline transition-colors"
                            >
                                {sub.problem_name || sub.problem}
                            </Link>
                            {sub.problem_name && (
                                <span className="ml-2 font-mono text-sm sm:text-base font-normal tracking-normal text-muted-foreground">{sub.problem}</span>
                            )}
                        </h1>
                        <div className="flex items-center gap-2 sm:gap-3 flex-wrap">
                            <span className="font-medium text-muted-foreground">{t('submissionNumber')}{id}</span>
                            {sub.result && (
                                <Badge
                                    variant={getStatusVariant(sub.result)}
                                    className={cn('text-sm px-2.5 py-1 sm:px-4 sm:py-1.5 font-medium', sub.result === 'AC' && shownGreeting && sawGrading && 'greeting-arrives')}
                                    onAnimationEnd={() => setSawGrading(false)}
                                >
                                    {sub.result === 'AC' ? <AcceptedLabel greeting={shownGreeting} /> : (
                                        <span className="flex items-center gap-1.5">
                                            {resultInfo?.icon}
                                            {t(`status.${statusKey(sub.result)}`)}
                                        </span>
                                    )}
                                </Badge>
                            )}
                            {sub.status === 'SB' && (
                                <Badge variant="outline" className="text-sm px-2.5 py-1 sm:px-4 sm:py-1.5 font-medium">{t('status.SB')}</Badge>
                            )}
                            {/* Live indicator for grading submissions */}
                            {['QU', 'P', 'G'].includes(sub.status || '') && (
                                <span className="flex items-center gap-2 px-3 py-1.5 rounded bg-success/10 text-success text-xs font-medium animate-pulse">
                                    <span className="w-2 h-2 rounded-full bg-success" />
                                    {t('liveUpdates')}
                                </span>
                            )}
                        </div>

                        <div className="flex flex-wrap gap-x-4 sm:gap-x-6 gap-y-1.5 sm:gap-y-2 text-sm">
                            <Link
                                href={`/user/${sub.user}`}
                                className="flex items-center gap-1.5 text-muted-foreground hover:text-primary transition-colors"
                            >
                                <User size={16} />
                                <span data-name className="font-medium">@{sub.user}</span>
                            </Link>
                            <span className="flex items-center gap-1.5 text-muted-foreground">
                                <Calendar size={16} />
                                {dayjs(sub.date).format('ll HH:mm:ss')}
                            </span>
                            {sub.judged_on && (
                                <span className="flex items-center gap-1.5 text-muted-foreground">
                                    <Server size={16} />
                                    <span className="font-medium">{sub.judged_on}</span>
                                </span>
                            )}
                            <span className="flex items-center gap-1.5 text-muted-foreground">
                                <FileCode size={16} />
                                <span className="font-mono uppercase">{sub.language}</span>
                            </span>
                        </div>

                        {(sub.status === 'SB' || (sub.is_pretested && sub.status === 'D')) && (
                            <p className="text-sm text-muted-foreground">{t(sub.held ? (sub.held_for === 'contest' ? 'heldNoteContest' : 'heldNote') : sub.status === 'SB' ? 'submittedNote' : 'pretestNote')}</p>
                        )}

                        {rejudgeError && (
                            <div className="p-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-sm">
                                {rejudgeError}
                            </div>
                        )}

                        {abortError && (
                            <div className="p-4 rounded-xl bg-destructive/10 border border-destructive/20 text-destructive text-sm">
                                {abortError}
                            </div>
                        )}
                    </div>

                    {/* Right: Stats. Phones keep the three side by side. */}
                    <div className="grid grid-cols-3 gap-2 lg:flex lg:gap-3 lg:flex-wrap">
                        <div className="px-2 py-3 lg:px-6 lg:py-4 rounded-md bg-primary/5 border border-primary/10 text-center min-w-0 lg:min-w-[140px]">
                            <span className="text-xs text-muted-foreground block mb-1">{t(testScore ? 'testsPassed' : 'score')}</span>
                            <div className="text-xl lg:text-2xl font-semibold text-primary">
                                {testScore ? `${testScore.passed}/${testScore.total}` : (sub.points !== null ? +sub.points.toFixed(2) : '-')}
                                {testScore ? (
                                    <span className="text-xs lg:text-sm text-muted-foreground font-medium block tabular-nums">
                                        {/* Problem points (1.5/1.5) as in v1; test-case point sums only when the API predates problem_points. */}
                                        {sub.points !== null && sub.problem_points != null
                                            ? `${+sub.points.toFixed(2)}/${+sub.problem_points.toFixed(2)}`
                                            : `${formatTestPts(testScore.points)}/${formatTestPts(testScore.maxPoints)}`} {t('points')}
                                    </span>
                                ) : (
                                    sub.case_total > 0 && (
                                        <span className="text-sm text-muted-foreground font-medium">/{formatTestPts(sub.case_total)}</span>
                                    )
                                )}
                            </div>
                        </div>
                        <div className="px-2 py-3 lg:px-6 lg:py-4 rounded-md bg-card border text-center min-w-0 lg:min-w-[100px]">
                            <span className="text-xs text-muted-foreground block mb-1">{t('time')}</span>
                            <span className="text-xl lg:text-2xl font-semibold">
                                {sub.time !== null ? `${sub.time.toFixed(2)}s` : '-'}
                            </span>
                        </div>
                        <div className="px-2 py-3 lg:px-6 lg:py-4 rounded-md bg-card border text-center min-w-0 lg:min-w-[100px]">
                            <span className="text-xs text-muted-foreground block mb-1">{t('memory')}</span>
                            <span className="text-xl lg:text-2xl font-semibold whitespace-nowrap">
                                {formatMemoryMb(sub.memory)}
                            </span>
                        </div>
                    </div>
                </div>

                {/* Admin Actions */}
                {isAdmin && (
                    <div className="mt-4 pt-4 lg:mt-6 lg:pt-6 border-t flex items-center gap-3 flex-wrap">
                        <span className="text-sm text-muted-foreground font-medium">{t('adminActions')}:</span>
                        <button
                            onClick={handleRejudge}
                            disabled={isRejudging}
                            className="flex items-center gap-2 px-4 py-2 rounded-xl bg-warning/10 text-amber-600 dark:text-amber-400 hover:bg-warning/20 font-medium text-sm transition-colors disabled:opacity-50"
                        >
                            {isRejudging ? (
                                <Loader2 size={16} className="animate-spin" />
                            ) : (
                                <RefreshCw size={16} />
                            )}
                            {t('rejudge')}
                        </button>
                    </div>
                )}

                {/* What to do next, for the verdict at hand. Resubmit refills the form
                    on the problem page (v1 /problem/<p>/resubmit/<submission>);
                    Abort stops the submitter's own queued or running submission. */}
                {(canAbort || canResubmit) && (
                    <div className="mt-4 pt-4 lg:mt-6 lg:pt-6 border-t flex items-center gap-3 flex-wrap max-sm:flex-col max-sm:items-stretch">
                        {after?.done && <p className="w-full text-sm font-medium text-success">{t('listDone')}</p>}
                        {solved && after?.next && (
                            <Link href={`/problem/${after.next.code}`} className={cn(buttonVariants(), 'h-auto min-h-11 whitespace-normal sm:min-h-10')}>
                                {t('nextProblem', { name: after.next.name })}
                                <ArrowRight size={16} className="shrink-0" aria-hidden />
                            </Link>
                        )}
                        {solved && (
                            <Link href={after?.href ?? '/problems'} className={cn(buttonVariants({ variant: after?.next ? 'outline' : 'default' }), 'h-auto min-h-11 whitespace-normal sm:min-h-10')}>
                                {after?.name ? t('backToList', { name: after.name }) : t('backToProblems')}
                            </Link>
                        )}
                        {canResubmit && (
                            <Link
                                href={problemResubmitPath(sub.problem, sub.id, sub.contest_key)}
                                className={cn(buttonVariants({ variant: failed ? 'default' : 'outline' }), 'h-11 sm:h-10')}
                            >
                                <RefreshCw size={16} aria-hidden />
                                {t(failed ? 'fixAndResubmit' : 'resubmit')}
                            </Link>
                        )}
                        {canAbort && (
                            <button
                                onClick={handleAbort}
                                disabled={isAborting}
                                className="flex h-11 sm:h-10 items-center justify-center gap-2 px-4 rounded-md bg-destructive/10 text-destructive hover:bg-destructive/20 font-medium text-sm transition-colors disabled:opacity-50"
                            >
                                {isAborting ? <Loader2 size={16} className="animate-spin" /> : <XCircle size={16} />}
                                {t('abort')}
                            </button>
                        )}
                    </div>
                )}

                {!lock && (
                    <details className="mt-3 text-sm">
                        <summary className="w-fit cursor-pointer py-2.5 text-muted-foreground hover:text-foreground">{t('compareWith')}</summary>
                        <form
                            className="mt-1 flex items-center gap-2"
                            onSubmit={e => { e.preventDefault(); if (compareId) router.push(`/submissions/diff/${id}?compare=${encodeURIComponent(compareId)}`); }}
                        >
                            <input
                                type="text"
                                inputMode="numeric"
                                value={compareId}
                                onChange={(e) => setCompareId(e.target.value.trim())}
                                placeholder={t('submissionIdPlaceholder')}
                                aria-label={t('submissionIdPlaceholder')}
                                className="h-11 sm:h-10 w-36 px-3 rounded-md bg-muted border border-muted-foreground/20 text-base sm:text-sm font-medium outline-none focus:ring-2 focus:ring-primary/20"
                            />
                            <button type="submit" disabled={!compareId} className={cn(buttonVariants({ variant: 'outline' }), 'h-11 sm:h-10')}>
                                <GitCompare size={16} aria-hidden />
                                {t('compare')}
                            </button>
                        </form>
                    </details>
                )}
            </motion.header>

            {/* Main Content */}
            <div className="grid grid-cols-1 xl:grid-cols-5 gap-4">
                {/* Source Code */}
                <motion.div
                    initial={{ opacity: 0, y: 20 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ delay: 0.1 }}
                    className="xl:col-span-3 space-y-3 lg:space-y-4"
                >
                    <div className="flex items-center justify-between">
                        <h2 className="text-lg lg:text-xl font-semibold flex items-center gap-2">
                            <FileCode size={20} className="text-muted-foreground" />
                            {t('sourceCode')}
                        </h2>
                    </div>
                    <SubmissionSource
                        source={sub.source}
                        language={sub.language}
                    />
                </motion.div>

                {/* Test Cases */}
                <motion.div
                    initial={{ opacity: 0, y: 20 }}
                    animate={{ opacity: 1, y: 0 }}
                    transition={{ delay: 0.2 }}
                    // The verdict per test is what a phone user came for: it goes
                    // above the source there. Desktop keeps the source first.
                    className="max-lg:order-first xl:col-span-2 space-y-3 lg:space-y-4"
                >
                    <div className="flex items-center justify-between">
                        <h2 className="text-lg lg:text-xl font-semibold flex items-center gap-2">
                            <Cpu size={20} className="text-muted-foreground" />
                            {t('testCaseResults')}
                        </h2>
                        {sub.test_cases.length > 0 && (
                            <span className="text-sm text-muted-foreground">
                                {sub.test_cases.filter(tc => tc.status === 'AC').length}/{sub.test_cases.length} {t('passed')}
                            </span>
                        )}
                    </div>

                    {sub.error && (
                        <div className={cn(
                            'rounded-md border text-sm',
                            sub.status === 'CE'
                                ? 'bg-destructive/10 border-destructive/20 text-destructive'
                                : 'bg-warning/10 border-warning/20 text-amber-600 dark:text-amber-400'
                        )}>
                            <div className="flex items-center gap-2 px-4 pt-3 font-semibold">
                                <AlertCircle size={16} className="shrink-0" />
                                {sub.status === 'CE' ? t('compilationError') : t('compilationWarnings')}
                            </div>
                            {/* No wrapping: gcc's ^~~~ markers must stay under the code line. */}
                            <pre className="overflow-x-auto max-h-[32rem] px-4 pb-3 pt-2 font-mono text-xs leading-relaxed whitespace-pre">
                                {stripAnsi(sub.error)}
                            </pre>
                        </div>
                    )}

                    {sub.test_cases.length > 0 ? (
                        <TestCaseResults testCases={sub.test_cases} />
                    ) : sub.status === 'CE' && sub.error ? null : (
                        <div className="p-4 rounded-md border bg-card text-center">
                            <Cpu size={40} className="mx-auto text-muted-foreground mb-4" />
                            <p className="text-muted-foreground font-medium">{t('noTestCaseResults')}</p>
                            <p className="text-sm text-muted-foreground/70 mt-1">
                                {sub.status === 'CE'
                                    ? t('compilationFailedMsg')
                                    : t('judgingPendingMsg')}
                            </p>
                        </div>
                    )}
                </motion.div>
            </div>
        </div>
    );
}
