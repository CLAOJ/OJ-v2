'use client';

import { useState } from 'react';
import { useCommentHash } from '@/hooks/useCommentHash';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useSearchParams } from 'next/navigation';
import { useLocale, useTranslations } from 'next-intl';
import { BookOpen, CheckCircle2, Circle, MessageSquare, Star } from 'lucide-react';
import { toast } from 'sonner';
import { Link, usePathname } from '@/navigation';
import Comments from '@/components/common/Comments';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import LessonContent from '@/components/lessons/LessonContent';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { Card } from '@/components/ui/Card';
import { ErrorState } from '@/components/ui/ErrorState';
import { formatStars, lessonApi, useLessonQuery, type LessonDetail, type LessonLink, type LessonProblem } from '@/lib/lessons';
import { buildTrack, trackLessonHref, trackLevel } from '@/lib/lessonTrack';
import { rememberLoginRedirect } from '@/lib/loginRedirect';

/** The neighbours of a lesson along the track in the URL (`?lt=<slug>&muc=<level>`), if it is on one. */
function useTrackNav(slug: string) {
    const params = useSearchParams();
    const name = params.get('lt');
    const level = trackLevel(params.get('muc'));
    const { data, isLoading, isError } = useQuery({
        queryKey: ['lesson-tracks', 'nav', name],
        queryFn: async () => {
            const { tracks, requires } = (await lessonApi.tracks()).data;
            const track = tracks.find((x) => x.slug === name);
            const path = track && (await lessonApi.path(track.course)).data;
            return { track, requires, lessons: path?.stages.flatMap((s) => s.lessons) ?? [] };
        },
        enabled: !!name,
        staleTime: 5 * 60 * 1000,
    });
    // Course order would lead off the track, so a failed load offers only the way back to it.
    if (isError) return { loading: true, nav: null, back: `/learn/lo-trinh/${name}?muc=${level}` };
    const track = data?.track;
    const nodes = data && track ? buildTrack(track, data.lessons, data.requires, level).nodes : [];
    const at = nodes.findIndex((n) => n.lesson.slug === slug);
    if (!track || at < 0) return { loading: isLoading, nav: null };
    const link = (i: number) => nodes[i] && {
        title: nodes[i].lesson.title,
        href: trackLessonHref(nodes[i].lesson.slug, track.slug, level),
    };
    return {
        loading: false,
        nav: { title: track.title, href: `/learn/lo-trinh/${track.slug}?muc=${level}`, prev: link(at - 1), next: link(at + 1) },
    };
}

export default function LessonPageContent({ slug, initial }: { slug: string; initial: LessonDetail | null }) {
    const t = useTranslations('Learn');
    const pathname = usePathname();
    const { data: lesson, personal, guest, error, retry } = useLessonQuery(
        `lesson:${slug}`,
        () => lessonApi.detail(slug),
        initial,
    );
    const track = useTrackNav(slug);
    const back = (
        <Link href={track.nav?.href ?? track.back ?? (lesson ? `/learn/khoa/${lesson.course.slug}` : '/learn')} className="inline-block text-primary underline-offset-4 hover:underline">
            &larr; {track.nav ? t('trackBack', { title: track.nav.title }) : lesson ? t('courseTitle', { title: lesson.course.title }) : t('title')}
        </Link>
    );

    // Unpublished since the server read it, or never there: not a failure to retry.
    if ((error as { response?: { status?: number } } | null)?.response?.status === 404) {
        return (
            <Card className="mx-auto max-w-3xl space-y-2 p-6 text-center">
                <h1 className="text-lg font-semibold">{t('notFound')}</h1>
                {back}
            </Card>
        );
    }

    if (!lesson) {
        return (
            <div className="mx-auto max-w-3xl space-y-4">
                {back}
                {error ? <ErrorState onRetry={retry} /> : <LoadingSpinner />}
            </div>
        );
    }

    const required = lesson.problems.filter((p) => p.is_required);
    const optional = lesson.problems.filter((p) => !p.is_required);
    const course = (l: LessonLink | null) => l && { title: l.title, href: `/learn/${l.slug}` };
    const { prev, next } = track.nav ?? { prev: course(lesson.prev), next: course(lesson.next) };
    const list = (problems: LessonProblem[]) => (
        <ul className="divide-y">
            {problems.map((p) => <ProblemRow key={p.code} problem={p} personal={personal} />)}
        </ul>
    );

    return (
        <article className="mx-auto max-w-3xl space-y-6">
            <header className="space-y-2">
                {back}
                <p className="text-sm text-muted-foreground">{lesson.stage.title}</p>
                <h1 className="text-3xl font-bold">{t('lessonTitle', { number: lesson.number, title: lesson.title })}</h1>
                {lesson.summary && <p className="text-muted-foreground">{lesson.summary}</p>}
                <div className="flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
                    {lesson.author && (
                        <span>
                            {t('author')}: <Link href={`/user/${lesson.author}`} className="text-primary hover:underline">{lesson.author}</Link>
                        </span>
                    )}
                    {personal && lesson.is_complete && <Badge variant="success">{t('complete')}</Badge>}
                </div>
            </header>

            {error && <ErrorState onRetry={retry} />}

            <LessonContent content={lesson.content} />

            {lesson.problems.length > 0 && (
                <Card className="space-y-3 p-4">
                    <h2 className="text-xl font-semibold">{t('practice')}</h2>
                    {guest && (
                        <p className="text-sm text-muted-foreground">
                            {t('signInPrompt')}{' '}
                            <Link href="/login" onClick={() => rememberLoginRedirect(pathname + window.location.search)} className="font-medium text-primary hover:underline">
                                {t('signIn')}
                            </Link>
                        </p>
                    )}
                    {required.length > 0 && list(required)}
                    {optional.length > 0 && (
                        <>
                            <h3 className="pt-2 font-semibold">{t('optional')}</h3>
                            {list(optional)}
                        </>
                    )}
                </Card>
            )}

            <Rating key={slug} lesson={lesson} personal={personal} guest={guest} />

            {/* Not shown until it is known which way "next" goes. */}
            {!track.loading && <nav className="flex flex-col gap-3 sm:flex-row sm:justify-between">
                {prev && (
                    <Link href={prev.href} className="rounded-lg border bg-card px-4 py-3 hover:bg-muted/50">
                        <span className="block text-sm text-muted-foreground">&larr; {t('previous')}</span>
                        <span className="font-medium">{prev.title}</span>
                    </Link>
                )}
                {next && (
                    <Link href={next.href} className="rounded-lg border bg-card px-4 py-3 hover:bg-muted/50 sm:ml-auto sm:text-right">
                        <span className="block text-sm text-muted-foreground">{t('nextLesson')} &rarr;</span>
                        <span className="font-medium">{next.title}</span>
                    </Link>
                )}
            </nav>}

            <LessonComments key={`comments-${slug}`} lesson={lesson} />
        </article>
    );
}

function Rating({ lesson, personal, guest }: { lesson: LessonDetail; personal: boolean; guest: boolean }) {
    const t = useTranslations('Learn');
    const locale = useLocale();
    const pathname = usePathname();
    const queryClient = useQueryClient();
    const [hover, setHover] = useState(0);
    const rate = useMutation({
        mutationFn: (stars: number) => lessonApi.rate(lesson.slug, stars),
        // Pending until the new figures are here, so the stars do not jump back.
        onSuccess: () => queryClient.invalidateQueries({ queryKey: ['lessons'] }),
        onError: () => toast.error(t('enrollError')),
    });
    const mine = rate.isPending ? rate.variables : lesson.rating.mine ?? 0;
    const { average, count } = lesson.rating;

    return (
        <Card className="flex flex-wrap items-center justify-between gap-x-4 gap-y-2 p-4">
            <div>
                <h2 id="rate-lesson" className="font-semibold">{t('rateTitle')}</h2>
                <p className="text-sm text-muted-foreground">
                    {average !== null ? t('ratingAverage', { average: formatStars(average, locale), count }) : t('ratingFew')}
                </p>
            </div>
            {personal && (
                <div role="group" aria-labelledby="rate-lesson" className="flex" onMouseLeave={() => setHover(0)}>
                    {[1, 2, 3, 4, 5].map((n) => (
                        <button
                            key={n}
                            type="button"
                            aria-label={t('rateStars', { count: n })}
                            aria-pressed={mine === n}
                            disabled={rate.isPending}
                            onMouseEnter={() => setHover(n)}
                            onClick={() => rate.mutate(n)}
                            className="flex size-11 items-center justify-center rounded text-primary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
                        >
                            <Star size={26} className={n <= (hover || mine) ? 'fill-current' : ''} aria-hidden />
                        </button>
                    ))}
                </div>
            )}
            {guest && (
                <Link href="/login" onClick={() => rememberLoginRedirect(pathname + window.location.search)} className="text-sm font-medium text-primary hover:underline">
                    {t('rateSignIn')}
                </Link>
            )}
        </Card>
    );
}

/** Hidden until asked for: comments may give a problem away. */
function LessonComments({ lesson }: { lesson: LessonDetail }) {
    const t = useTranslations('Learn');
    const queryClient = useQueryClient();
    const [open, setOpen] = useState(false);
    const target = useCommentHash();
    const [seenTarget, setSeenTarget] = useState(target);
    if (target !== seenTarget) {
        setSeenTarget(target);
        if (target.id) setOpen(true);
    }

    return (
        <section className="space-y-6">
            <Button
                variant="outline"
                aria-expanded={open}
                onClick={() => {
                    // The count on the button may be old by now.
                    if (open) queryClient.invalidateQueries({ queryKey: ['lessons'] });
                    setOpen(!open);
                }}
            >
                <MessageSquare size={18} aria-hidden />
                {open ? t('hideComments') : t('showComments', { count: lesson.comments })}
            </Button>
            {open && <Comments page={`l:${lesson.id}`} />}
        </section>
    );
}

function ProblemRow({ problem, personal }: { problem: LessonProblem; personal: boolean }) {
    const t = useTranslations('Learn');
    const solved = personal && problem.is_solved;

    return (
        <li className="flex flex-wrap items-center gap-x-3 gap-y-1 py-3">
            {personal && (
                <span className={`flex shrink-0 items-center gap-1 text-sm ${solved ? 'text-success' : 'text-muted-foreground'}`}>
                    {solved ? <CheckCircle2 size={18} aria-hidden /> : <Circle size={18} aria-hidden />}
                    {solved ? t('solved') : t('unsolved')}
                </span>
            )}
            <Link href={`/problem/${problem.code}`} className="min-w-0 flex-1 font-medium hover:text-primary hover:underline">
                {problem.name}
            </Link>
            <span className="shrink-0 text-sm text-muted-foreground">{t('points', { points: problem.points })}</span>
            {problem.has_editorial && (
                <Link href={`/problem/${problem.code}/editorial`} className="flex shrink-0 items-center gap-1 text-sm text-primary hover:underline">
                    <BookOpen size={14} aria-hidden />
                    {t('editorial')}
                </Link>
            )}
        </li>
    );
}
