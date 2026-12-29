'use client';

import { useTranslations } from 'next-intl';
import { ArrowRight, BookOpen } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { Link } from '@/navigation';
import { useFollowedTrack } from '@/hooks/useFollowedTrack';
import { lessonApi, useLessonQuery } from '@/lib/lessons';

// Home page pointer to the next lesson, or to the first one for a newcomer.
export default function LearnCard() {
    const { loading } = useAuth();
    return loading ? null : <NextLesson />;
}

function NextLesson() {
    const t = useTranslations('Learn');
    const { data, personal } = useLessonQuery('path', lessonApi.path, null);

    const { user } = useAuth();
    const { loading, followed } = useFollowedTrack(personal && data?.enrolled ? data : null);
    const next = followed?.next ?? (data?.next && { ...data.next, href: `/learn/${data.next.slug}` });

    const first = data?.stages.flatMap(stage => stage.lessons)[0];
    // A signed-in reader's own state comes a moment after the public path.
    if (data && !data.enrolled && first && (personal || !user)) {
        return <LessonLink href={`/learn/${first.slug}`} title={t('startPrompt', { number: first.number, title: first.title })} />;
    }
    if (!personal || !data?.enrolled || loading || !next) return null;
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
