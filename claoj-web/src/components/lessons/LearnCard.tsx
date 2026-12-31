'use client';

import { useTranslations } from 'next-intl';
import { ArrowRight, BookOpen } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { Link } from '@/navigation';
import { useFollowedTrack } from '@/hooks/useFollowedTrack';
import { currentCourse, learnStart, lessonApi, useLessonQuery, type Course } from '@/lib/lessons';

type StartAt = ReturnType<typeof learnStart>;

// Home page pointer to the next lesson, or to where a newcomer starts.
// The server sends the latter, so a guest needs no request.
export default function LearnCard({ start }: { start: StartAt }) {
    const { user, loading } = useAuth();
    if (loading) return <Reserved start={start} />;
    return user ? <NextLesson start={start} /> : <Start start={start} />;
}

function Start({ start }: { start: StartAt }) {
    const t = useTranslations('Learn');
    if (start === 'choose') return <LessonLink href="/learn" title={t('choosePrompt')} />;
    return start && <LessonLink href={`/learn/${start.lesson.slug}`} title={t('startPrompt', { number: start.lesson.number, title: start.lesson.title })} />;
}

/** Keeps the place of the card, so that the feed does not jump when it is known. */
function Reserved({ start }: { start: StartAt }) {
    return start && <div className="invisible" aria-hidden><Start start={start} /></div>;
}

function NextLesson({ start }: { start: StartAt }) {
    const { data, personal, error } = useLessonQuery('courses', lessonApi.courses, null);
    if (!data && !error) return <Reserved start={start} />;
    if (!personal || !data) return null;
    const course = currentCourse(data.courses);
    if (course) return course.following ? <OnTrack course={course} start={start} /> : <Continue course={course} />;
    return data.courses.some((c) => c.enrolled_at) ? null : <Start start={learnStart(data.courses)} />;
}

function OnTrack({ course, start }: { course: Course; start: StartAt }) {
    const t = useTranslations('Learn');
    const { data, error } = useLessonQuery(`path:${course.slug}`, () => lessonApi.path(course.slug), null);
    const { loading, followed } = useFollowedTrack(data);
    if ((!data && !error) || loading) return <Reserved start={start} />;
    // Finished, or it cannot be loaded: on with the course.
    if (!followed?.next) return <Continue course={course} />;
    const { href, number, title } = followed.next;
    return <LessonLink href={href} title={t('continue', { number, title })} note={t('trackLabel', { title: followed.title })} />;
}

function Continue({ course: { next } }: { course: Course }) {
    const t = useTranslations('Learn');
    return next && <LessonLink href={`/learn/${next.slug}`} title={t('continue', { number: next.number, title: next.title })} />;
}

function LessonLink({ href, title, note }: { href: string; title: string; note?: string }) {
    return (
        <Link
            href={href}
            className="flex items-center gap-3 rounded-lg border bg-card px-4 py-2.5 text-sm transition-colors hover:border-primary/50"
        >
            <BookOpen size={16} className="shrink-0 text-primary" aria-hidden />
            <span className="min-w-0 flex-1">
                <span className="block font-semibold">{title}</span>
                {note && <span className="block text-muted-foreground">{note}</span>}
            </span>
            <ArrowRight size={16} className="shrink-0 text-muted-foreground" aria-hidden />
        </Link>
    );
}
