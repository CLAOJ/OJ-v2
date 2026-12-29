'use client';

import { useEffect, useState, useSyncExternalStore } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useLocale, useTranslations } from 'next-intl';
import { BookOpen, CheckCircle2, CircleDot } from 'lucide-react';
import { AttemptBar } from '@/components/exams/AttemptBar';
import { CutoffList } from '@/components/exams/Cutoffs';
import { MyAttempts } from '@/components/exams/MyAttempts';
import { StartExam } from '@/components/exams/StartExam';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import Markdown from '@/components/common/Markdown';
import { Card } from '@/components/ui/Card';
import { ErrorState } from '@/components/ui/ErrorState';
import { useRunningAttempt } from '@/lib/examAttempts';
import { useLock } from '@/lib/examLock';
import { examApi, formatExamDate, groupByDay, lastExamList, type ExamDetail, type ExamProblem, type ExamTopics } from '@/lib/exams';
import { usePersonalQuery } from '@/lib/personalQuery';
import { saveTrail } from '@/lib/problemTrail';
import { useTopicName } from '@/lib/topicName';
import { formatPts } from '@/lib/utils';
import { Link } from '@/navigation';

const noSubscription = () => () => {};

export default function ExamPageContent({ slug, initial }: { slug: string; initial: ExamDetail | null }) {
    const t = useTranslations('Exams');
    const locale = useLocale();
    const { data: exam, personal, error, retry } = usePersonalQuery(['exam', slug], () => examApi.detail(slug), initial);
    // All of these hint at the problems, so they start hidden on every visit.
    const [showAcRate, setShowAcRate] = useState(false);
    const [showPoints, setShowPoints] = useState(false);
    const [showEditorials, setShowEditorials] = useState(false);
    const [showTopics, setShowTopics] = useState(false);
    const [showCutoffs, setShowCutoffs] = useState(false);
    const topics = useQuery({
        queryKey: ['exam-topics', slug],
        queryFn: async () => (await examApi.topics(slug)).data.data,
        enabled: showTopics,
    });

    // The API gives no topics during a mock exam, so there is nothing to ask for.
    const attempt = useRunningAttempt();
    const sitting = attempt?.exam.slug === slug;
    const lock = useLock();
    // In a mock exam what counts is what was sent in it, not what was solved before.
    const sent = sitting ? new Map(attempt.problems.map(p => [p.code, p.submissions])) : undefined;

    useEffect(() => {
        if (exam) saveTrail({ name: exam.name, items: exam.problems.map(p => ({ code: p.code, name: p.name, solved: p.is_solved })) });
    }, [exam]);

    const listHref = useSyncExternalStore(noSubscription, lastExamList, () => '/exams');
    // During an attempt the list leads straight back here.
    const back = !attempt && (
        <Link href={listHref} className="inline-flex min-h-10 items-center text-primary underline-offset-4 hover:underline sm:min-h-0">
            &larr; {t('back')}
        </Link>
    );

    // Unpublished since the server read it, or never there: not a failure to retry.
    if ((error as { response?: { status?: number } } | null)?.response?.status === 404) {
        return (
            <Card className="mx-auto max-w-4xl space-y-2 p-6 text-center">
                <h1 className="text-lg font-semibold">{t('notFound')}</h1>
                {back}
            </Card>
        );
    }
    if (!exam) {
        return (
            <div className="mx-auto max-w-4xl space-y-4">
                {back}
                {error ? <ErrorState message={t('loadError')} onRetry={retry} /> : <LoadingSpinner />}
            </div>
        );
    }

    const days = groupByDay(exam.problems);
    const partial = exam.original_count !== null && exam.original_count > exam.problem_count;
    const filterLink = (name: string, value: string | number, label: string | number) => attempt ? label : (
        <Link href={`/exams?${name}=${value}`} className="text-primary underline-offset-4 hover:underline">{label}</Link>
    );
    const facts: [string, React.ReactNode][] = [
        [t('category'), filterLink('category', exam.category.slug, exam.category.name)],
        [t('year'), filterLink('year', exam.year, exam.year)],
    ];
    if (exam.place) facts.push([t('place'), filterLink('place', exam.place.code, exam.place.name)]);
    else if (exam.scope) facts.push([t('scopeLabel'), t(`scope.${exam.scope}`)]);
    if (exam.date) facts.push([t('date'), formatExamDate(exam.date, locale)]);
    if (exam.duration) facts.push([t('duration'), t(days.length > 1 ? 'minutesEachDay' : 'minutes', { count: exam.duration })]);
    if (exam.source) facts.push([t('source'), exam.source]);

    const option = (label: string, checked: boolean, set: (on: boolean) => void, describedBy?: string) => (
        <label className="flex min-h-11 cursor-pointer items-center gap-2 text-sm sm:min-h-0">
            <input type="checkbox" className="h-4 w-4 accent-primary" checked={checked} aria-describedby={describedBy}
                onChange={e => set(e.target.checked)} />
            {label}
        </label>
    );

    return (
        <article className="mx-auto max-w-4xl space-y-6">
            <header className="space-y-3">
                {back}
                <h1 className="text-3xl font-bold [overflow-wrap:anywhere]">{exam.name}</h1>
                <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-4 gap-y-1 text-sm">
                    {facts.map(([label, value]) => (
                        <div key={label} className="contents">
                            <dt className="text-muted-foreground">{label}</dt>
                            <dd className="[overflow-wrap:anywhere]">{value}</dd>
                        </div>
                    ))}
                </dl>
                <StartExam exam={exam} />
            </header>
            <AttemptBar />

            {error && <ErrorState message={t('loadError')} onRetry={retry} />}
            {exam.note && <Markdown content={exam.note} />}

            <section className="space-y-3">
                <div className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                    <h2 className="text-xl font-semibold">{t('problems')}</h2>
                    <p className="text-sm text-muted-foreground">
                        {partial ? t('partialLong', { count: exam.problem_count, total: exam.original_count! }) : t('problemCount', { count: exam.problem_count })}
                        {personal && !sitting && ` · ${t('solvedOf', { solved: exam.solved_count, total: exam.problem_count })}`}
                    </p>
                </div>
                <div className="flex flex-wrap items-center gap-x-6 gap-y-1">
                    {option(t('showAcRate'), showAcRate, setShowAcRate)}
                    {!sitting && option(t('showPoints'), showPoints, setShowPoints)}
                    {!lock && exam.problems.some(p => p.has_editorial) && option(t('showEditorials'), showEditorials, setShowEditorials)}
                    {!sitting && option(t('showTopics'), showTopics, setShowTopics, 'topics-warning')}
                    {!sitting && <span id="topics-warning" className="text-xs text-muted-foreground">{t('topicsWarning')}</span>}
                </div>
                {showTopics && topics.error && <ErrorState message={t('topicsError')} onRetry={() => topics.refetch()} />}

                {days.map(({ day, problems }) => (
                    <div key={day} className="space-y-2">
                        {day > 0 && <h3 className="font-semibold">{t('day', { day })}</h3>}
                        <ol className="divide-y rounded-md border bg-card">
                            {problems.map(p => (
                                <ProblemRow key={p.code} problem={p} personal={personal} sitting={sitting} sent={sent?.get(p.code)} closed={!!lock && !lock.problems.includes(p.code)}
                                    showAcRate={showAcRate} showPoints={showPoints}
                                    showEditorial={showEditorials && !lock}
                                    topics={showTopics ? topics.data : undefined} />
                            ))}
                        </ol>
                    </div>
                ))}
            </section>

            {exam.cutoffs.length > 0 && (
                <section className="space-y-2">
                    {option(t('showCutoffs'), showCutoffs, setShowCutoffs)}
                    {showCutoffs && <CutoffList cutoffs={exam.cutoffs} />}
                </section>
            )}
            {!lock && <MyAttempts slug={exam.slug} dayCount={exam.problems[0]?.day ? days.length : 0} />}
        </article>
    );
}

function ProblemRow({ problem: p, personal, sitting, sent, closed, showAcRate, showPoints, showEditorial, topics }: {
    problem: ExamProblem; personal: boolean; /** In a mock exam: only what the problem is worth there. */ sitting: boolean;
    /** Submissions made in it; undefined for a problem of another day. */ sent?: number;
    /** Of another day, while exam mode closes everything else. */ closed: boolean;
    showAcRate: boolean; showPoints: boolean; showEditorial: boolean; topics?: ExamTopics;
}) {
    const t = useTranslations('Exams');
    const tAttempt = useTranslations('ExamAttempts');
    const topicName = useTopicName();
    const names = topics?.[p.code]?.map(topicName).join(', ');
    const facts = [
        showAcRate && t('acRate', { rate: Math.round(p.ac_rate) }),
        showAcRate && t('solvers', { count: p.user_count }),
        !sitting && showPoints && t('points', { points: formatPts(p.points) }),
        sitting ? t('maxScore', { points: formatPts(p.max_score ?? 100) })
            : showPoints && p.max_score !== null && t('maxScore', { points: formatPts(p.max_score) }),
        names,
        sent !== undefined && (sent > 0 ? tAttempt('submissions', { count: sent }) : tAttempt('nothingSubmitted')),
    ].filter(Boolean).join(' · ');
    return (
        <li className="flex items-center gap-3 px-4 py-2">
            {personal && !sitting && (
                <span className="w-4 shrink-0">
                    {p.is_solved ? <CheckCircle2 size={16} className="text-success" role="img" aria-label={t('solved')} />
                        : p.is_attempted ? <CircleDot size={16} className="text-warning" role="img" aria-label={t('attempted')} />
                            : <span className="sr-only">{t('notTried')}</span>}
                </span>
            )}
            <div className="min-w-0 flex-1">
                {closed ? <span className="inline-flex min-h-10 items-center text-muted-foreground [overflow-wrap:anywhere] sm:min-h-0">{p.name}</span> : (
                    <Link href={`/problem/${p.code}`} prefetch={false}
                        className="inline-flex min-h-10 items-center font-medium underline-offset-4 [overflow-wrap:anywhere] hover:text-primary hover:underline sm:min-h-0">
                        {p.name}
                    </Link>
                )}
                {facts && <p className="text-xs text-muted-foreground">{facts}</p>}
            </div>
            {showEditorial && p.has_editorial && (
                <Link href={`/problem/${p.code}/editorial`} prefetch={false} aria-label={t('editorialOf', { name: p.name })}
                    className="inline-flex min-h-10 shrink-0 items-center gap-1.5 text-sm text-primary underline-offset-4 hover:underline">
                    <BookOpen size={16} aria-hidden />
                    <span className="max-sm:sr-only">{t('editorial')}</span>
                </Link>
            )}
        </li>
    );
}
