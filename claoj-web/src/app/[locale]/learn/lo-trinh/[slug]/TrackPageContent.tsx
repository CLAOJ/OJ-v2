'use client';

import { useQuery } from '@tanstack/react-query';
import { useSearchParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import LessonContent from '@/components/lessons/LessonContent';
import TrackChart from '@/components/lessons/TrackChart';
import { Card } from '@/components/ui/Card';
import { ErrorState } from '@/components/ui/ErrorState';
import { lessonApi, useLessonQuery, type LearnPath } from '@/lib/lessons';
import { trackLevel, type LessonTracks } from '@/lib/lessonTrack';
import { cn } from '@/lib/utils';
import { Link } from '@/navigation';

const LEVEL_LABELS = {
    exam: ['trackMonth', 'trackQuarter', 'trackYear'],
    topic: ['trackCore', 'trackMore', 'trackAll'],
} as const;

export default function TrackPageContent({ slug, initialPath, initialTracks }: {
    slug: string;
    initialPath: LearnPath | null;
    initialTracks: LessonTracks | null;
}) {
    const t = useTranslations('Learn');
    const level = trackLevel(useSearchParams().get('muc'));
    const path = useLessonQuery('path', lessonApi.path, initialPath);
    const tracks = useQuery({
        queryKey: ['lesson-tracks'],
        queryFn: async () => (await lessonApi.tracks()).data,
        initialData: initialTracks ?? undefined,
    });
    const back = (
        <Link href="/learn" className="inline-block text-primary underline-offset-4 hover:underline">
            &larr; {t('title')}
        </Link>
    );

    const track = tracks.data?.tracks.find((x) => x.slug === slug);
    if (!path.data || !tracks.data || !track) {
        const failed = (!path.data && path.error) || (!tracks.data && tracks.error);
        return (
            <div className="mx-auto max-w-5xl space-y-4">
                {back}
                {failed ? <ErrorState onRetry={() => { path.retry(); tracks.refetch(); }} />
                    : tracks.data && !track ? <Card className="p-6 text-center font-semibold">{t('trackNotFound')}</Card>
                        : <LoadingSpinner />}
            </div>
        );
    }

    const personal = path.personal && path.data.enrolled;
    const lessons = path.data.stages.flatMap((s) => s.lessons);
    const after = lessons.find((l) => l.slug === track.after);
    const beginner = tracks.data.tracks.find((x) => x.kind === 'exam' && x.after === null);
    const upTo = (n: number) => track.items.filter((it) => it.level <= n);
    // Like the course totals, a lesson with nothing to solve is not counted.
    const counted = lessons.filter((l) => l.required_total > 0 && upTo(level).some((it) => it.slug === l.slug));

    return (
        <article className="mx-auto max-w-5xl space-y-5">
            <header className="space-y-2">
                {back}
                <h1 className="text-3xl font-bold">{track.title}</h1>
                {track.summary && <p className="text-muted-foreground">{track.summary}</p>}
                {after && (
                    <p>
                        {t('trackAfter', { number: after.number, title: after.title })}{' '}
                        {beginner && (
                            <Link href={`/learn/lo-trinh/${beginner.slug}`} className="text-primary underline underline-offset-4">
                                {t('trackStart', { title: beginner.title })}
                            </Link>
                        )}
                    </p>
                )}
            </header>

            {path.error && <ErrorState onRetry={path.retry} />}

            <div className="flex flex-wrap items-center justify-between gap-3">
                <nav aria-label={t('trackLevels')} className="flex flex-wrap gap-2">
                    {LEVEL_LABELS[track.kind].map((label, i) => (
                        <Link
                            key={label}
                            href={`/learn/lo-trinh/${slug}?muc=${i + 1}`}
                            replace
                            scroll={false}
                            aria-current={level === i + 1 ? 'true' : undefined}
                            className={cn(
                                'inline-flex min-h-11 items-center rounded-lg border px-3 py-1.5 text-sm font-medium sm:min-h-9',
                                level === i + 1 ? 'border-primary bg-primary text-primary-foreground' : 'hover:border-primary hover:text-primary',
                            )}
                        >
                            {t(label)}: {t('lessonCount', { count: upTo(i + 1).length })}
                        </Link>
                    ))}
                </nav>
                {personal && (
                    <span className="text-sm text-muted-foreground tabular-nums">
                        {t('complete')} {t('lessonsDone', { done: counted.filter((l) => l.is_complete).length, total: counted.length })}
                    </span>
                )}
            </div>
            <p className="text-sm text-muted-foreground">{t(track.kind === 'exam' ? 'trackPace' : 'trackOrder')}</p>

            <TrackChart track={track} lessons={lessons} requires={tracks.data.requires} level={level} personal={personal} />

            {track.note && <div className="pt-4"><LessonContent content={track.note} /></div>}
        </article>
    );
}
