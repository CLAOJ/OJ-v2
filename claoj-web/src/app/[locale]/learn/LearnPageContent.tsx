'use client';

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useLocale, useTranslations } from 'next-intl';
import { ArrowRight, CheckCircle2, ChevronDown, Circle, CircleDot, Star, Users } from 'lucide-react';
import { toast } from 'sonner';
import { Link, usePathname } from '@/navigation';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import LessonContent from '@/components/lessons/LessonContent';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { Card } from '@/components/ui/Card';
import { ErrorState } from '@/components/ui/ErrorState';
import { useFollowedTrack } from '@/hooks/useFollowedTrack';
import { formatStars, lessonApi, useLessonQuery, type CourseStats, type LearnPath, type LessonItem, type LessonStage } from '@/lib/lessons';
import type { LessonTrack } from '@/lib/lessonTrack';
import { rememberLoginRedirect } from '@/lib/loginRedirect';

export default function LearnPageContent({ initial, tracks = [], stats }: { initial: LearnPath | null; tracks?: LessonTrack[]; stats?: CourseStats | null }) {
    const t = useTranslations('Learn');
    const locale = useLocale();
    const pathname = usePathname();
    const { data, personal: signedIn, guest, error, retry } = useLessonQuery('path', lessonApi.path, initial);
    const queryClient = useQueryClient();
    const enrollment = useMutation({
        mutationFn: (join: boolean) => join ? lessonApi.enroll() : lessonApi.unenroll(),
        onSuccess: () => queryClient.invalidateQueries({ queryKey: ['lessons'] }),
        onError: () => toast.error(t('enrollError')),
    });

    // Until they join, a signed-in reader sees the path as a guest does.
    const personal = signedIn && !!data?.enrolled;
    const { loading: trackLoading, followed } = useFollowedTrack(personal ? data : null);
    // The way on: along the followed track until it is finished, then the course.
    const next = trackLoading ? null : followed?.next ?? (data?.next && { ...data.next, href: `/learn/${data.next.slug}` });
    // The one stage to open: where the reader is, or the first.
    const currentSlug = personal ? (followed?.next ?? data?.next)?.slug : data?.stages.find((s) => s.lessons.length > 0)?.lessons[0].slug;

    return (
        <div className="mx-auto max-w-3xl space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h1 className="text-3xl font-bold">{t('title')}</h1>
                {personal && (
                    <Button variant="outline" size="sm" onClick={() => enrollment.mutate(false)} loading={enrollment.isPending}>{t('unenroll')}</Button>
                )}
            </div>
            {stats && stats.enrolled > 0 && (
                <p className="flex flex-wrap gap-x-4 gap-y-1 text-sm text-muted-foreground">
                    <span className="flex items-center gap-1.5"><Users size={16} aria-hidden />{t('enrolledCount', { count: stats.enrolled })}</span>
                    {stats.rating.average !== null && (
                        <span className="flex items-center gap-1.5">
                            <Star size={16} className="fill-current text-primary" aria-hidden />
                            {t('ratingAverage', { average: formatStars(stats.rating.average, locale), count: stats.rating.count })}
                        </span>
                    )}
                </p>
            )}
            {personal && data.total > 0 && <Progress label={t('progress')} done={data.completed} total={data.total} />}

            {error && <ErrorState onRetry={retry} />}
            {!data && !error && <LoadingSpinner />}

            {data && data.stages.length === 0 && (
                <Card className="p-6 text-center text-muted-foreground">{t('empty')}</Card>
            )}

            {data && data.stages.length > 0 && (
                <>
                    {guest && (
                        <Card className="flex flex-wrap items-center justify-between gap-2 p-4 text-sm">
                            <span>{t('signInPrompt')}</span>
                            <Link href="/login" onClick={() => rememberLoginRedirect(pathname)} className="font-medium text-primary hover:underline">
                                {t('signIn')}
                            </Link>
                        </Card>
                    )}
                    {signedIn && !data.enrolled && (
                        <Card className="flex flex-wrap items-center justify-between gap-3 p-4 text-sm">
                            <span className="min-w-0 flex-1 basis-60">{t('enrollPrompt')}</span>
                            <Button onClick={() => enrollment.mutate(true)} loading={enrollment.isPending}>{t('enroll')}</Button>
                        </Card>
                    )}
                    {followed && (
                        <Card className="space-y-3 p-4">
                            <h2 className="text-lg font-semibold">
                                <Link href={followed.href} className="hover:text-primary hover:underline">{t('trackLabel', { title: followed.title })}</Link>
                            </h2>
                            {followed.core.total > 0 && <Progress label={t('trackCore')} done={followed.core.done} total={followed.core.total} />}
                            {followed.all.total > followed.core.total && <Progress label={t('trackWhole')} done={followed.all.done} total={followed.all.total} />}
                            {!followed.next && followed.all.total > 0 && <p className="font-medium">{t('trackFinished')}</p>}
                        </Card>
                    )}
                    {personal && next && (
                        <Link
                            href={next.href}
                            className="flex items-center justify-between gap-3 rounded-lg bg-primary px-4 py-3 font-medium text-primary-foreground hover:bg-primary/90"
                        >
                            <span>{t('continue', { number: next.number, title: next.title })}</span>
                            <ArrowRight size={18} className="shrink-0" aria-hidden />
                        </Link>
                    )}
                    {personal && !data.next && data.total > 0 && (
                        <Card className="flex items-center gap-2 p-4 font-medium">
                            <CheckCircle2 size={18} className="shrink-0 text-success" aria-hidden />
                            {t('finished')}
                        </Card>
                    )}
                    {tracks.length > 0 && <Tracks tracks={tracks} following={followed?.slug} />}
                    {data.stages.map((stage, i) => (
                        <Stage
                            key={stage.id}
                            stage={stage}
                            number={i + 1}
                            personal={personal}
                            current={stage.lessons.some((l) => l.slug === currentSlug)}
                        />
                    ))}
                    {stats?.histogram && <Histogram counts={stats.histogram} />}
                </>
            )}
        </div>
    );
}

function Histogram({ counts }: { counts: number[] }) {
    const t = useTranslations('Learn');
    const most = Math.max(...counts, 1);
    const labels = ['0%', '1–24%', '25–49%', '50–74%', '75–99%', '100%'];
    return (
        <Card className="space-y-3 p-4">
            <div>
                <h2 className="text-lg font-semibold">{t('histogramTitle')}</h2>
                <p className="text-sm text-muted-foreground">{t('histogramHint')}</p>
            </div>
            <dl className="space-y-2 text-sm tabular-nums">
                {counts.map((count, i) => (
                    <div key={labels[i]} className="flex items-center gap-3">
                        <dt className="w-16 shrink-0 text-muted-foreground">{labels[i]}</dt>
                        <dd className="flex min-w-0 flex-1 items-center gap-2">
                            <span className="min-w-0 flex-1" aria-hidden>
                                <span className="block h-4 rounded-r bg-primary" style={{ width: `${(count * 100) / most}%` }} />
                            </span>
                            <span className="w-20 shrink-0 text-right">{t('people', { count })}</span>
                        </dd>
                    </div>
                ))}
            </dl>
        </Card>
    );
}

function Tracks({ tracks, following }: { tracks: LessonTrack[]; following?: string }) {
    const t = useTranslations('Learn');
    return (
        <Card className="space-y-3 p-4">
            <h2 className="text-lg font-semibold">{t('tracksTitle')}</h2>
            {(['exam', 'topic'] as const).map((kind) => {
                const own = tracks.filter((track) => track.kind === kind);
                return own.length > 0 && (
                    <div key={kind} className="space-y-2">
                        <h3 className="text-sm text-muted-foreground">{t(kind === 'exam' ? 'tracksExam' : 'tracksTopic')}</h3>
                        <ul className="flex flex-wrap gap-2">
                            {own.map((track) => (
                                <li key={track.slug}>
                                    <Link href={`/learn/lo-trinh/${track.slug}`} className="inline-flex min-h-11 items-center gap-1.5 rounded-lg border px-3 py-1.5 text-sm font-medium hover:border-primary hover:text-primary sm:min-h-9">
                                        {track.slug === following && <CheckCircle2 size={16} className="text-success" role="img" aria-label={t('trackFollowing')} />}
                                        {track.title}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </div>
                );
            })}
        </Card>
    );
}

function Progress({ label, done, total }: { label: string; done: number; total: number }) {
    const t = useTranslations('Learn');
    // Rounded down, so 100% always means every lesson.
    const percent = Math.floor((done * 100) / total);
    const count = t('lessonsDone', { done, total });
    return (
        <div className="space-y-2">
            <div className="flex items-baseline justify-between gap-3 tabular-nums">
                <span className="font-medium">{label}</span>
                <span className="text-sm text-muted-foreground"><span>{count}</span> · <b className="font-semibold text-foreground">{percent}%</b></span>
            </div>
            <div
                className="h-2.5 overflow-hidden rounded-full bg-muted"
                role="progressbar"
                aria-label={label}
                aria-valuenow={percent}
                aria-valuemin={0}
                aria-valuemax={100}
                aria-valuetext={count}
            >
                <div className="h-full rounded-full bg-success" style={{ width: `${percent}%` }} />
            </div>
        </div>
    );
}

function Stage({ stage, number, personal, current }: { stage: LessonStage; number: number; personal: boolean; current: boolean }) {
    const t = useTranslations('Learn');
    const heading = <h2 className="min-w-0 flex-1 text-lg font-semibold">{t('stage', { number, title: stage.title })}</h2>;
    const summary = stage.summary && (
        <div className="text-muted-foreground">
            <LessonContent content={stage.summary} />
        </div>
    );

    if (stage.lessons.length === 0) {
        return (
            <Card className="space-y-2 p-4">
                <div className="flex items-center gap-3">
                    {heading}
                    <Badge variant="secondary" className="shrink-0">{t('comingSoon')}</Badge>
                </div>
                {summary}
            </Card>
        );
    }

    // Like the totals, a lesson with nothing to solve is not counted.
    const countable = stage.lessons.filter((l) => l.required_total > 0);
    const done = countable.filter((l) => l.is_complete).length;
    const complete = personal && countable.length > 0 && done === countable.length;

    return (
        <Card>
            <details open={current} className="group">
                <summary className="flex cursor-pointer list-none items-center gap-3 p-4 [&::-webkit-details-marker]:hidden">
                    <ChevronDown size={18} className="shrink-0 -rotate-90 text-muted-foreground group-open:rotate-0" aria-hidden />
                    {heading}
                    {complete && <CheckCircle2 size={18} className="shrink-0 text-success" role="img" aria-label={t('complete')} />}
                    <span className="shrink-0 text-sm text-muted-foreground">
                        {personal
                            ? t('lessonsDone', { done, total: countable.length })
                            : t('lessonCount', { count: stage.lessons.length })}
                    </span>
                </summary>
                <div className="space-y-2 border-t p-4">
                    {summary}
                    <ul className="divide-y">
                        {stage.lessons.map((lesson) => (
                            <LessonRow key={lesson.slug} lesson={lesson} personal={personal} />
                        ))}
                    </ul>
                </div>
            </details>
        </Card>
    );
}

function LessonRow({ lesson, personal }: { lesson: LessonItem; personal: boolean }) {
    const t = useTranslations('Learn');
    const { required_total: total, required_solved: solved } = lesson;
    const [Icon, label, color] = lesson.is_complete
        ? [CheckCircle2, t('complete'), 'text-success'] as const
        : solved > 0
            ? [CircleDot, t('inProgress'), 'text-primary'] as const
            : [Circle, t('notStarted'), 'text-muted-foreground'] as const;

    return (
        <li>
            <Link href={`/learn/${lesson.slug}`} className="flex items-start gap-3 rounded py-3 hover:bg-muted/50">
                {personal && total > 0 && <Icon size={18} className={`mt-0.5 shrink-0 ${color}`} role="img" aria-label={label} />}
                <span className="min-w-0 flex-1">
                    <span className="block font-medium">{t('lessonTitle', { number: lesson.number, title: lesson.title })}</span>
                    {lesson.summary && <span className="block text-sm text-muted-foreground">{lesson.summary}</span>}
                </span>
                {total > 0 && (
                    <span className="shrink-0 text-sm text-muted-foreground">
                        {personal ? t('exerciseProgress', { done: solved, total }) : t('exerciseCount', { count: total })}
                    </span>
                )}
            </Link>
        </li>
    );
}
