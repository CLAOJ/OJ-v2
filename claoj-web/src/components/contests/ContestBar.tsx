'use client';

import { useEffect, useRef, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { BarChart3, FileText, ListOrdered, MessageCircleQuestion, Trophy } from 'lucide-react';
import { TimeLeft } from '@/components/exams/TimeLeft';
import { CURRENT_CONTEST, fetchContest, useActiveContest } from '@/lib/activeContest';
import { contestSubmissions, useLock } from '@/lib/examLock';
import { cn } from '@/lib/utils';
import { Link } from '@/navigation';

const box = 'mb-4 flex flex-wrap items-center gap-x-5 rounded-md border bg-card px-4 py-1 text-sm shadow-sm';
const link = 'inline-flex min-h-10 sm:min-h-8 items-center gap-1.5 font-medium text-muted-foreground hover:text-primary transition-colors';

/**
 * The way back to a contest, with the time left when it is the active one. The
 * active contest comes first if it has `problem`, else `contestKey` is shown; with
 * neither, any active contest. Says so when the time ends while the page is open.
 */
export function ContestBar({ contestKey, problem, current }: {
    contestKey?: string | null;
    problem?: string;
    /** The link of the bar that leads to this very page. */
    current?: 'submissions';
}) {
    const t = useTranslations('Contest');
    const queryClient = useQueryClient();
    const active = useActiveContest();
    const lock = useLock();
    const here = active && (problem !== undefined ? active.problems.includes(problem) || active.key === contestKey
        : !contestKey || active.key === contestKey) ? active : null;
    const key = here?.key ?? contestKey;
    const [ended, setEnded] = useState<{ key: string; name: string } | null>(null);
    const seen = useRef<typeof here>(null);

    // The name of a contest that they are not in.
    const { data: contest, isError } = useQuery({
        queryKey: ['contest', key],
        queryFn: () => fetchContest(key!),
        enabled: !!key && active !== undefined && !here,
    });

    useEffect(() => {
        if (active === undefined) return;
        if (here) {
            seen.current = here;
        } else if (seen.current && !active) {
            const last = seen.current;
            seen.current = null;
            // Else they left it on another device.
            // eslint-disable-next-line react-hooks/set-state-in-effect -- what is over is known only from what was seen before
            setEnded(Date.now() >= last.localEnd - 1000 ? { key: last.key, name: last.name } : null);
            // Everything that the contest had closed is open again.
            queryClient.invalidateQueries({ predicate: q => q.queryKey[0] !== CURRENT_CONTEST[0] });
        }
    }, [here, active, queryClient]);

    if (ended && !active) {
        return (
            <div role="status" className={cn(box, 'gap-y-1 py-2')}>
                {t('bar.ended', { name: ended.name })}
                <Link href={`/contest/${ended.key}`} className="inline-flex min-h-10 items-center font-medium text-primary underline-offset-4 hover:underline sm:min-h-8">
                    {t('bar.open')}
                </Link>
            </div>
        );
    }
    if (!key || (isError && !here)) return null;
    const base = `/contest/${key}`;

    return (
        <nav aria-label={t('title')} className={cn(box, here && 'border-primary/40')}>
            {here && <TimeLeft end={here.localEnd} announce />}
            <Link href={base} className={cn('inline-flex min-h-10 sm:min-h-8 min-w-0 items-center gap-2 font-semibold hover:text-primary transition-colors', !here && 'max-sm:w-full')}>
                <Trophy size={16} className="shrink-0 text-primary" aria-hidden />
                <span className="truncate">{here?.name ?? contest?.name ?? key}</span>
            </Link>
            {here && (here.virtual || here.spectating) && (
                <span className="rounded bg-muted px-2 py-0.5 text-xs font-medium text-muted-foreground">
                    {t(here.virtual ? 'bar.virtual' : 'bar.spectating')}
                </span>
            )}
            <Link href={`${base}?tab=problems`} className={link}><ListOrdered size={16} aria-hidden />{t('problems')}</Link>
            <Link href={`${base}?tab=scoreboard`} className={link}><BarChart3 size={16} aria-hidden />{t('scoreboard')}</Link>
            <Link href={contestSubmissions(key, lock)} aria-current={current === 'submissions' ? 'page' : undefined} className={cn(link, 'aria-[current=page]:text-primary')}>
                <FileText size={16} aria-hidden />{t('submissions')}
            </Link>
            {(here ?? contest)?.use_clarifications && (
                <Link href={`${base}?tab=clarifications`} className={link}><MessageCircleQuestion size={16} aria-hidden />{t('qa.title')}</Link>
            )}
        </nav>
    );
}
