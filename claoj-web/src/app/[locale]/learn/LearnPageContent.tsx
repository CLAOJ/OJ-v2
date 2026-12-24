'use client';

import { useTranslations } from 'next-intl';
import { ArrowRight, CheckCircle2, ChevronDown, Circle, CircleDot } from 'lucide-react';
import { Link, usePathname } from '@/navigation';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import LessonContent from '@/components/lessons/LessonContent';
import { Badge } from '@/components/ui/Badge';
import { Card } from '@/components/ui/Card';
import { ErrorState } from '@/components/ui/ErrorState';
import { lessonApi, useLessonQuery, type LearnPath, type LessonItem, type LessonStage } from '@/lib/lessons';
import { rememberLoginRedirect } from '@/lib/loginRedirect';

export default function LearnPageContent({ initial }: { initial: LearnPath | null }) {
    const t = useTranslations('Learn');
    const pathname = usePathname();
    const { data, personal, guest, error, retry } = useLessonQuery('path', lessonApi.path, initial);

    return (
        <div className="mx-auto max-w-3xl space-y-4">
            <div className="flex flex-wrap items-baseline justify-between gap-2">
                <h1 className="text-3xl font-bold">{t('title')}</h1>
                {personal && data && data.total > 0 && (
                    <p className="text-muted-foreground">{t('lessonsDone', { done: data.completed, total: data.total })}</p>
                )}
            </div>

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
                    {personal && data.next && (
                        <Link
                            href={`/learn/${data.next.slug}`}
                            className="flex items-center justify-between gap-3 rounded-lg bg-primary px-4 py-3 font-medium text-primary-foreground hover:bg-primary/90"
                        >
                            <span>{t('continue', { number: data.next.number, title: data.next.title })}</span>
                            <ArrowRight size={18} className="shrink-0" aria-hidden />
                        </Link>
                    )}
                    {personal && !data.next && data.total > 0 && (
                        <Card className="flex items-center gap-2 p-4 font-medium">
                            <CheckCircle2 size={18} className="shrink-0 text-success" aria-hidden />
                            {t('finished')}
                        </Card>
                    )}
                    {data.stages.map((stage, i) => (
                        <Stage
                            key={stage.id}
                            stage={stage}
                            number={i + 1}
                            personal={personal}
                            // Only the stage to study now; a guest's next lesson is the first one.
                            current={stage.lessons.some((l) => l.slug === data.next?.slug)}
                        />
                    ))}
                </>
            )}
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
