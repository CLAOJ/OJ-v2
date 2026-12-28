'use client';

import { useTranslations } from 'next-intl';
import { ArrowRight, BookOpen } from 'lucide-react';
import { useAuth } from '@/components/providers/AuthProvider';
import { Link } from '@/navigation';
import { useFollowedTrack } from '@/hooks/useFollowedTrack';
import { lessonApi, useLessonQuery } from '@/lib/lessons';

// Home page pointer to the next lesson, only for readers who joined the path.
export default function LearnCard() {
    const { user } = useAuth();
    return user ? <NextLesson /> : null;
}

function NextLesson() {
    const t = useTranslations('Learn');
    const { data, personal } = useLessonQuery('path', lessonApi.path, null);

    const { loading, followed } = useFollowedTrack(personal && data?.enrolled ? data : null);
    const next = followed?.next ?? (data?.next && { ...data.next, href: `/learn/${data.next.slug}` });

    if (!personal || !data?.enrolled || loading || !next) return null;

    return (
        <Link
            href={next.href}
            className="flex items-center gap-3 rounded-lg border bg-card px-4 py-2.5 text-sm transition-colors hover:border-primary/50"
        >
            <BookOpen size={16} className="shrink-0 text-primary" aria-hidden />
            <span className="min-w-0 flex-1">
                <span className="block font-semibold">{t('continue', { number: next.number, title: next.title })}</span>
                {followed?.next && <span className="block text-muted-foreground">{t('trackLabel', { title: followed.title })}</span>}
            </span>
            <ArrowRight size={16} className="shrink-0 text-muted-foreground" aria-hidden />
        </Link>
    );
}
