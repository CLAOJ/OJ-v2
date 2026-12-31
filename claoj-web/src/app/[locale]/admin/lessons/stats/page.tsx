'use client';

import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { ArrowLeft, ChartColumn } from 'lucide-react';
import { CourseBar } from '@/components/admin/CourseBar';
import { ErrorState } from '@/components/ui/ErrorState';
import { apiErrorMessage } from '@/lib/apiError';
import { useAdminCourse } from '@/hooks/useAdminCourse';
import { adminLessonApi } from '@/lib/lessons';
import { Link } from '@/navigation';

// Rounded down, so 100% always means everyone.
const percent = (count: number, total: number) => total > 0 ? Math.floor(count * 100 / total) : 0;

function Share({ label, count, total }: { label: string; count: number; total: number }) {
    const t = useTranslations('Admin');
    const value = percent(count, total);
    return (
        <div className="flex items-center gap-3">
            <div className="h-2 w-24 sm:w-40 shrink-0 overflow-hidden rounded-full bg-muted" role="progressbar"
                aria-label={label} aria-valuenow={value} aria-valuemin={0} aria-valuemax={100}>
                <div className="h-full bg-primary" style={{ width: `${value}%` }} />
            </div>
            <span className="w-10 shrink-0 text-right text-sm font-semibold tabular-nums">{value}%</span>
            <span className="whitespace-nowrap text-sm text-muted-foreground tabular-nums lg:min-w-28 lg:text-right">{t('lessons.statsOf', { count, total })}</span>
        </div>
    );
}

export default function LessonStatsPage() {
    const t = useTranslations('Admin');
    const { course, query } = useAdminCourse();
    const { data, error, refetch } = useQuery({
        queryKey: ['admin-lesson-stats', course?.id],
        queryFn: async () => (await adminLessonApi.stats(course!.id)).data,
        enabled: !!course,
        staleTime: 0,
    });

    return (
        <div className="space-y-6">
            <div>
                <Link href={`/admin/lessons${query}`} className="inline-flex items-center gap-2 py-2 text-sm text-muted-foreground hover:text-foreground">
                    <ArrowLeft className="h-4 w-4" />
                    {t('lessons.statsBack')}
                </Link>
                <h1 className="text-3xl font-bold flex items-center gap-3">
                    <ChartColumn className="text-primary" size={30} />
                    {t('lessons.statsTitle')}
                </h1>
                <p className="text-muted-foreground mt-1">{t('lessons.statsSubtitle')}</p>
            </div>

            <CourseBar />

            {error && <ErrorState message={apiErrorMessage(error, t('lessons.loadError'))} onRetry={() => refetch()} />}
            {!course ? null : !data ? (
                !error && <p className="text-muted-foreground">{t('common.loading')}</p>
            ) : (
                <>
                    <dl className="grid gap-4 sm:grid-cols-3">
                        {([['statsEnrolled', data.enrolled], ['statsStarted', data.started], ['statsCompleted', data.completed]] as const).map(([key, count]) => (
                            <div key={key} className="rounded-lg border bg-card p-4">
                                <dt className="text-sm text-muted-foreground">{t(`lessons.${key}`)}</dt>
                                <dd className="mt-1 text-3xl font-bold tabular-nums">
                                    {count}{' '}
                                    {key !== 'statsEnrolled' && (
                                        <span className="ml-1 text-base font-medium text-muted-foreground">{percent(count, data.enrolled)}%</span>
                                    )}
                                </dd>
                            </div>
                        ))}
                    </dl>
                    {data.enrolled === 0 && <p className="text-muted-foreground">{t('lessons.statsNobody')}</p>}

                    {data.stages.map(stage => (
                        <section key={stage.id} className="rounded-lg border">
                            <div className="flex flex-col gap-2 border-b bg-muted/40 px-4 py-3 lg:flex-row lg:items-center lg:justify-between">
                                <h2 className="text-lg font-semibold">{stage.title}</h2>
                                {stage.total > 0 && (
                                    <Share label={`${t('lessons.statsStageDone')}: ${stage.title}`} count={stage.completed} total={data.enrolled} />
                                )}
                            </div>
                            {stage.lessons.length === 0 ? (
                                <p className="px-4 py-3 text-sm text-muted-foreground">{t('lessons.emptyStage')}</p>
                            ) : (
                                <ol className="divide-y">
                                    {stage.lessons.map(l => (
                                        <li key={l.slug} className="flex flex-col gap-1 px-4 py-2.5 lg:flex-row lg:items-center lg:justify-between lg:gap-4">
                                            {course.is_public
                                                ? <Link href={`/learn/${l.slug}`} className="min-w-0 hover:underline">{`${l.number}. ${l.title}`}</Link>
                                                : <span className="min-w-0">{`${l.number}. ${l.title}`}</span>}
                                            {l.required_total > 0
                                                ? <Share label={`${t('lessons.statsLessonDone')}: ${l.title}`} count={l.completed} total={data.enrolled} />
                                                : <span className="text-sm text-muted-foreground">{t('lessons.statsNoExercises')}</span>}
                                        </li>
                                    ))}
                                </ol>
                            )}
                        </section>
                    ))}
                    <p className="text-sm text-muted-foreground">{t('lessons.statsNote')}</p>
                </>
            )}
        </div>
    );
}
