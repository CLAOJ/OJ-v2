'use client';

import { useTranslations } from 'next-intl';
import { ArrowRight, BookOpen } from 'lucide-react';
import { Link } from '@/navigation';
import { lessonApi, useLessonQuery } from '@/lib/lessons';

// From this many solved problems on, a reader is no longer new.
const NEW_STUDENT_SOLVED_LIMIT = 50;

// Home page pointer to the learning path. `/` is HTML shared by everyone, so it
// only ever appears after a fetch in the browser.
export default function LearnCard() {
    const t = useTranslations('Learn');
    const { data, personal, guest } = useLessonQuery('path', lessonApi.path, null);

    if (!data || data.total === 0 || !data.next) return null;
    // Not `personal` means a guest's zeros, which would look like a new student.
    if (!guest && !(personal && data.solved_count < NEW_STUDENT_SOLVED_LIMIT)) return null;

    return (
        <Link
            href={guest ? '/learn' : `/learn/${data.next.slug}`}
            className="flex items-center gap-3 rounded-lg border bg-card px-4 py-2.5 text-sm transition-colors hover:border-primary/50"
        >
            <BookOpen size={16} className="shrink-0 text-primary" aria-hidden />
            <span className="min-w-0 flex-1">
                {guest ? (
                    <>
                        <span className="font-semibold">{t('cardGuestTitle')}</span>{' '}
                        <span className="text-muted-foreground">{t('cardGuestText')}</span>
                    </>
                ) : (
                    <span className="font-semibold">{t('continue', { number: data.next.number, title: data.next.title })}</span>
                )}
            </span>
            <ArrowRight size={16} className="shrink-0 text-muted-foreground" aria-hidden />
        </Link>
    );
}
