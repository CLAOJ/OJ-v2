'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSearchParams } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { CheckCircle2 } from 'lucide-react';
import { toast } from 'sonner';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import LessonContent from '@/components/lessons/LessonContent';
import TrackChart from '@/components/lessons/TrackChart';
import { Button } from '@/components/ui/Button';
import { Card } from '@/components/ui/Card';
import { ErrorState } from '@/components/ui/ErrorState';
import { lessonApi, useLessonQuery, type LearnPath } from '@/lib/lessons';
import { LEVEL_LABELS, trackCount, trackLessonHref, trackLevel, trackNext, type LessonTrack, type LessonTracks } from '@/lib/lessonTrack';
import { rememberLoginRedirect } from '@/lib/loginRedirect';
import { cn } from '@/lib/utils';
import { Link, usePathname } from '@/navigation';

export default function TrackPageContent({ slug, initialPath, initialTracks }: {
    slug: string;
    initialPath: LearnPath | null;
    initialTracks: LessonTracks | null;
}) {
    const t = useTranslations('Learn');
    const tracks = useQuery({
        queryKey: ['lesson-tracks'],
        queryFn: async () => (await lessonApi.tracks()).data,
        initialData: initialTracks ?? undefined,
    });
    const track = tracks.data?.tracks.find((x) => x.slug === slug);
    if (track) return <Track key={slug} track={track} tracks={tracks.data!} initialPath={initialPath} />;

    return (
        <div className="mx-auto max-w-5xl space-y-4">
            <BackLink href="/learn">{t('title')}</BackLink>
            {tracks.data ? <Card className="p-6 text-center font-semibold">{t('trackNotFound')}</Card>
                : tracks.error ? <ErrorState onRetry={() => tracks.refetch()} />
                    : <LoadingSpinner />}
        </div>
    );
}

function BackLink({ href, children }: { href: string; children: React.ReactNode }) {
    return (
        <Link href={href} className="inline-block text-primary underline-offset-4 hover:underline">
            &larr; {children}
        </Link>
    );
}

function Track({ track, tracks: { tracks, requires }, initialPath }: { track: LessonTrack; tracks: LessonTracks; initialPath: LearnPath | null }) {
    const t = useTranslations('Learn');
    const { slug, course } = track;
    const level = trackLevel(useSearchParams().get('muc'));
    const path = useLessonQuery(`path:${course}`, () => lessonApi.path(course), initialPath);
    const pathname = usePathname();
    const queryClient = useQueryClient();
    const follow = useMutation({
        mutationFn: (on: boolean) => on ? lessonApi.follow(slug) : lessonApi.unfollow(course),
        onSuccess: () => queryClient.invalidateQueries({ queryKey: ['lessons'] }),
        onError: () => toast.error(t('enrollError')),
    });
    const back = (
        <BackLink href={`/learn/khoa/${course}`}>
            {path.data ? t('courseTitle', { title: path.data.course.title }) : t('title')}
        </BackLink>
    );

    // Its course was hidden since the tracks were read: not a failure to retry.
    if ((path.error as { response?: { status?: number } } | null)?.response?.status === 404) {
        return (
            <div className="mx-auto max-w-5xl space-y-4">
                <BackLink href="/learn">{t('title')}</BackLink>
                <Card className="p-6 text-center font-semibold">{t('trackNotFound')}</Card>
            </div>
        );
    }

    if (!path.data) {
        return (
            <div className="mx-auto max-w-5xl space-y-4">
                {back}
                {path.error ? <ErrorState onRetry={path.retry} /> : <LoadingSpinner />}
            </div>
        );
    }

    const personal = path.personal && path.data.enrolled;
    const lessons = path.data.stages.flatMap((s) => s.lessons);
    const after = lessons.find((l) => l.slug === track.after);
    const beginner = tracks.find((x) => x.course === course && x.kind === 'exam' && x.after === null);
    const following = personal && path.data.following?.slug === slug;
    const count = trackCount(track, lessons, level);
    const next = personal ? trackNext(track, lessons, requires) : null;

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
                {path.guest && (
                    <Link
                        href="/login"
                        onClick={() => rememberLoginRedirect(pathname + window.location.search)}
                        className="inline-block font-medium text-primary underline underline-offset-4"
                    >
                        {t('trackFollowSignIn')}
                    </Link>
                )}
                {path.personal && (following ? (
                    <div className="flex flex-wrap items-center gap-3">
                        <span className="inline-flex items-center gap-1.5 font-medium">
                            <CheckCircle2 size={18} className="shrink-0 text-success" aria-hidden />
                            {t('trackFollowing')}
                        </span>
                        <Button variant="outline" size="sm" onClick={() => follow.mutate(false)} loading={follow.isPending}>{t('trackUnfollow')}</Button>
                    </div>
                ) : (
                    <div className="flex flex-wrap items-center gap-3">
                        <Button onClick={() => follow.mutate(true)} loading={follow.isPending}>{t('trackFollow')}</Button>
                        {personal && path.data.following && (
                            <span className="text-sm text-muted-foreground">{t('trackFollowInstead', { title: path.data.following.title })}</span>
                        )}
                    </div>
                ))}
            </header>

            {path.error && <ErrorState onRetry={path.retry} />}

            <div className="flex flex-wrap items-center justify-between gap-3">
                <nav aria-label={t('trackLevels')} className="flex flex-wrap gap-2">
                    {LEVEL_LABELS.map((label, i) => (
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
                            {t(label)}: {t('lessonCount', { count: track.items.filter((it) => it.level <= i + 1).length })}
                        </Link>
                    ))}
                </nav>
                {personal && (
                    <span className="text-sm text-muted-foreground tabular-nums">
                        {t('complete')} {t('lessonsDone', count)}
                    </span>
                )}
            </div>
            <p className="text-sm text-muted-foreground">
                {t('trackOrder')} <span className="hidden md:inline">{t('trackHover')}</span>
            </p>

            {next && next.level > level && (
                <Link href={trackLessonHref(next.lesson.slug, slug, next.level)} className="inline-block font-medium text-primary underline underline-offset-4">
                    {t('continue', { number: next.lesson.number, title: next.lesson.title })}
                </Link>
            )}
            <TrackChart track={track} lessons={lessons} requires={requires} level={level} personal={personal} />

            {track.note && <div className="pt-4"><LessonContent content={track.note} /></div>}
        </article>
    );
}
