'use client';

import { use } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { BookOpen } from 'lucide-react';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import { AttemptBar } from '@/components/exams/AttemptBar';
import { Comparison } from '@/components/exams/Cutoffs';
import { Badge } from '@/components/ui/Badge';
import { Card } from '@/components/ui/Card';
import { ErrorState } from '@/components/ui/ErrorState';
import { formatDateTime, formatDuration } from '@/lib/date';
import { examAttemptApi, type AttemptProblem } from '@/lib/examAttempts';
import { useExamLock } from '@/lib/examLock';
import { formatPts } from '@/lib/utils';
import { Link } from '@/navigation';

const link = 'inline-flex min-h-10 items-center gap-1.5 text-primary underline-offset-4 hover:underline sm:min-h-0';

/** A lower percentage would only discourage. */
const MIN_STANDING = 20;

export default function ExamAttemptPage({ params }: { params: Promise<{ id: string }> }) {
    const { id } = use(params);
    const t = useTranslations('ExamAttempts');
    const { data: attempt, error, refetch } = useQuery({
        queryKey: ['exam-attempts', 'one', id],
        queryFn: async () => (await examAttemptApi.detail(id)).data,
        retry: (count, err) => (err as { response?: { status?: number } }).response?.status !== 404 && count < 3,
        // Completes itself once the judge is done. Slower after half a minute: a
        // whole class may be waiting for its results.
        refetchInterval: query => (query.state.data?.pending && !query.state.data.running
            ? (query.state.dataUpdateCount > 10 ? 10_000 : 3000) : false),
    });
    const lock = useExamLock();
    const back = !lock && <Link href="/exam-attempts" className={link}>&larr; {t('mine')}</Link>;

    if (!attempt) {
        const missing = (error as { response?: { status?: number } } | null)?.response?.status === 404;
        return (
            <div className="mx-auto max-w-4xl space-y-4">
                {back}
                {missing ? <Card className="p-6 text-center"><h1 className="text-lg font-semibold">{t('notFound')}</h1></Card>
                    : error ? <ErrorState message={t('loadError')} onRetry={() => { refetch(); }} /> : <LoadingSpinner />}
            </div>
        );
    }

    return (
        <article className="mx-auto max-w-4xl space-y-6">
            <header className="space-y-2">
                {back}
                <h1 className="text-3xl font-bold [overflow-wrap:anywhere]">{attempt.exam.name}</h1>
                <p className="text-sm text-muted-foreground">
                    {[attempt.day > 0 && t('day', { day: attempt.day }), t(`mode.${attempt.mode}`), formatDateTime(attempt.started_at)].filter(Boolean).join(' · ')}
                </p>
                {attempt.exam.slug && <Link href={`/exams/${attempt.exam.slug}`} className={link}>{t('openExam')}</Link>}
            </header>
            <AttemptBar />

            <Card className="flex flex-wrap gap-x-10 gap-y-3 p-4 sm:p-6">
                <div>
                    <p className="text-sm text-muted-foreground">{t('score')}</p>
                    <p className="text-3xl font-bold tabular-nums">
                        {attempt.score === null ? '–' : formatPts(attempt.score)}
                        <span className="text-lg font-medium text-muted-foreground">/{formatPts(attempt.max_score)}</span>
                    </p>
                </div>
                {!attempt.running && (
                    <div>
                        <p className="text-sm text-muted-foreground">{t('timeSpent')}</p>
                        <p className="text-3xl font-bold tabular-nums">{formatDuration(attempt.seconds * 1000)}</p>
                        <p className="text-xs text-muted-foreground">{t(attempt.own_minutes ? 'ofOwnMinutes' : 'ofMinutes', { count: attempt.minutes })}</p>
                    </div>
                )}
                {attempt.standing && attempt.standing.higher_than >= MIN_STANDING && (
                    <p className="basis-full text-sm">{t('standing', { percent: attempt.standing.higher_than, count: attempt.standing.attempts })}</p>
                )}
                {attempt.pending && (
                    <p role="status" className="basis-full text-sm">{t(attempt.running ? 'pendingRunning' : 'pendingEnded')}</p>
                )}
            </Card>

            <section className="space-y-2">
                <h2 className="text-lg font-semibold">{t('problems')}</h2>
                <ol className="divide-y rounded-md border bg-card">
                    {attempt.problems.map((p, i) => <ProblemRow key={i} problem={p} />)}
                </ol>
                <p className="text-xs text-muted-foreground">{t(`counts.${attempt.mode}`)}</p>
            </section>

            {attempt.comparison && <Comparison comparison={attempt.comparison} />}
        </article>
    );
}

function ProblemRow({ problem: p }: { problem: AttemptProblem }) {
    const t = useTranslations('ExamAttempts');
    return (
        <li className="flex items-start gap-4 px-4 py-2">
            <div className="min-w-0 flex-1">
                <div className="flex flex-wrap items-center gap-x-2">
                    {p.code
                        ? <Link href={`/problem/${p.code}`} prefetch={false} className={`${link} font-medium [overflow-wrap:anywhere]`}>{p.name}</Link>
                        : <span className="text-muted-foreground">{t('hiddenProblem')}</span>}
                    {p.solved_before && <Badge variant="outline">{t('solvedBefore')}</Badge>}
                </div>
                <div className="flex flex-wrap items-center gap-x-4 text-xs text-muted-foreground">
                    <span>{p.submissions === 0 ? t('nothingSubmitted') : t('submissions', { count: p.submissions })}</span>
                    {p.submission_id !== null && p.seconds !== null && (
                        <Link href={`/submission/${p.submission_id}`} prefetch={false} className={link}>
                            {t('countedAt', { time: formatDuration(p.seconds * 1000) })}
                        </Link>
                    )}
                    {p.has_editorial && p.code && (
                        <Link href={`/problem/${p.code}/editorial`} prefetch={false} className={link}><BookOpen size={14} aria-hidden />{t('editorial')}</Link>
                    )}
                </div>
                {p.submission_ids.length > 0 && (
                    <p className="flex flex-wrap items-center gap-x-3 text-xs text-muted-foreground">
                        {t('allSubmissions')}
                        {p.submission_ids.map(id => <Link key={id} href={`/submission/${id}`} prefetch={false} className={link}>#{id}</Link>)}
                    </p>
                )}
            </div>
            <span className="shrink-0 whitespace-nowrap pt-2 font-semibold tabular-nums sm:pt-0">
                {p.score === null ? <span className="text-sm font-normal text-muted-foreground">{t('judging')}</span> : formatPts(p.score)}
                <span className="font-normal text-muted-foreground">/{formatPts(p.max_score)}</span>
            </span>
        </li>
    );
}
