'use client';

import { useTranslations } from 'next-intl';
import { ArrowRight, BookOpen } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { Link } from '@/navigation';
import { useFollowedTrack } from '@/hooks/useFollowedTrack';
import { lessonApi, useLessonQuery, type LessonItem } from '@/lib/lessons';

type FirstLesson = Pick<LessonItem, 'slug' | 'title' | 'number'>;

// Home page pointer to the next lesson, or to the first one for a newcomer.
// The server sends the first one, so a guest needs no request.
export default function LearnCard({ first }: { first: FirstLesson | null }) {
    const { user, loading } = useAuth();
    if (loading) return <Reserved first={first} />;
    return user ? <NextLesson first={first} /> : <Start first={first} />;
}

function Start({ first }: { first: FirstLesson | null }) {
    const t = useTranslations('Learn');
    return first && <LessonLink href={`/learn/${first.slug}`} title={t('startPrompt', { number: first.number, title: first.title })} />;
}

/** Keeps the place of the card, so that the feed does not jump when it is known. */
function Reserved({ first }: { first: FirstLesson | null }) {
    return first && <div className="invisible" aria-hidden><Start first={first} /></div>;
}

function NextLesson({ first }: { first: FirstLesson | null }) {
    const t = useTranslations('Learn');
    const { data, personal, error } = useLessonQuery('path', lessonApi.path, null);
    const { loading, followed } = useFollowedTrack(personal && data?.enrolled ? data : null);
    const next = followed?.next ?? (data?.next && { ...data.next, href: `/learn/${data.next.slug}` });

    if (!data && !error) return <Reserved first={first} />;
    if (!personal || !data) return null;
    if (!data.enrolled) return <Start first={data.stages.flatMap(stage => stage.lessons)[0] ?? null} />;
    if (loading) return <Reserved first={first} />;
    if (!next) return null;
    return (
        <LessonLink
            href={next.href}
            title={t('continue', { number: next.number, title: next.title })}
            note={followed?.next && t('trackLabel', { title: followed.title })}
        />
    );
}

function LessonLink({ href, title, note }: { href: string; title: string; note?: string | null }) {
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
