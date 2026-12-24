'use client';

import { useTranslations } from 'next-intl';
import { BookOpen, CheckCircle2, Circle } from 'lucide-react';
import { Link, usePathname } from '@/navigation';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import LessonContent from '@/components/lessons/LessonContent';
import { Badge } from '@/components/ui/Badge';
import { Card } from '@/components/ui/Card';
import { ErrorState } from '@/components/ui/ErrorState';
import { lessonApi, useLessonQuery, type LessonDetail, type LessonProblem } from '@/lib/lessons';
import { rememberLoginRedirect } from '@/lib/loginRedirect';

export default function LessonPageContent({ slug, initial }: { slug: string; initial: LessonDetail | null }) {
    const t = useTranslations('Learn');
    const pathname = usePathname();
    const { data: lesson, personal, guest, error, retry } = useLessonQuery(
        `lesson:${slug}`,
        () => lessonApi.detail(slug),
        initial,
    );
    const back = (
        <Link href="/learn" className="inline-block text-primary underline-offset-4 hover:underline">
            &larr; {t('title')}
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
                            <Link href="/login" onClick={() => rememberLoginRedirect(pathname)} className="font-medium text-primary hover:underline">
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

            <nav className="flex flex-col gap-3 sm:flex-row sm:justify-between">
                {lesson.prev && (
                    <Link href={`/learn/${lesson.prev.slug}`} className="rounded-lg border bg-card px-4 py-3 hover:bg-muted/50">
                        <span className="block text-sm text-muted-foreground">&larr; {t('previous')}</span>
                        <span className="font-medium">{lesson.prev.title}</span>
                    </Link>
                )}
                {lesson.next && (
                    <Link href={`/learn/${lesson.next.slug}`} className="rounded-lg border bg-card px-4 py-3 hover:bg-muted/50 sm:ml-auto sm:text-right">
                        <span className="block text-sm text-muted-foreground">{t('nextLesson')} &rarr;</span>
                        <span className="font-medium">{lesson.next.title}</span>
                    </Link>
                )}
            </nav>
        </article>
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
