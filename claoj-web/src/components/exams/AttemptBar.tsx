'use client';

import { useEffect, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';
import { apiErrorMessage } from '@/lib/apiError';
import { CURRENT_ATTEMPT, examAttemptApi, MIN_COUNTED_MINUTES, minutesSpent, useRunningAttempt } from '@/lib/examAttempts';
import { cn } from '@/lib/utils';
import { Link, useRouter } from '@/navigation';
import { TimeLeft } from './TimeLeft';

/**
 * The running mock exam: time left, its problems, and the way to finish. Says so
 * when it ends while the page is open; nothing for everyone else.
 */
export function AttemptBar({ current, className }: { /** Code of the problem on the page. */ current?: string; className?: string }) {
    const t = useTranslations('ExamAttempts');
    const confirm = useConfirm();
    const router = useRouter();
    const queryClient = useQueryClient();
    const attempt = useRunningAttempt();
    const { user } = useAuth();
    const [finishing, setFinishing] = useState(false);
    const [endedId, setEndedId] = useState<number | null>(null);
    const seen = useRef<number | null>(null);

    const id = attempt?.id;
    const localEnd = attempt?.localEnd;
    useEffect(() => {
        if (attempt === undefined) return;
        if (attempt) {
            seen.current = attempt.id;
            setEndedId(null);
        } else if (seen.current !== null) {
            const ended = seen.current;
            seen.current = null;
            if (!user) return; // logged out: it still runs
            // Everything that the attempt had closed is open again.
            setEndedId(ended);
            queryClient.invalidateQueries({ predicate: q => q.queryKey[0] !== CURRENT_ATTEMPT[0] });
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps -- only when another attempt, or none, is running
    }, [id, attempt === undefined]);

    // Ask the server when the time is up; it decides.
    useEffect(() => {
        if (localEnd === undefined) return;
        const ask = () => queryClient.invalidateQueries({ queryKey: CURRENT_ATTEMPT });
        const timer = setTimeout(ask, Math.max(1000, localEnd - Date.now() + 500));
        return () => clearTimeout(timer);
    }, [localEnd, queryClient]);

    const box = cn('flex flex-wrap items-center gap-x-4 gap-y-1 rounded-md border bg-card px-4 py-2 text-sm shadow-sm', className);
    const link = 'inline-flex min-h-10 items-center font-medium text-primary underline-offset-4 hover:underline sm:min-h-8';

    if (!attempt) {
        if (endedId === null) return null;
        return (
            <div role="status" className={box}>
                {t('ended')}
                {!window.location.pathname.endsWith(`/exam-attempts/${endedId}`) && (
                    <Link href={`/exam-attempts/${endedId}`} className={link}>{t('seeResult')}</Link>
                )}
            </div>
        );
    }

    const finish = async () => {
        const spent = minutesSpent(attempt);
        const text = spent < MIN_COUNTED_MINUTES
            ? `${t('finishConfirm')} ${t('finishTooShort', { spent, min: MIN_COUNTED_MINUTES })}` : t('finishConfirm');
        if (!(await confirm(text, { title: t('finishTitle'), confirmText: t('finish') }))) return;
        setFinishing(true);
        try {
            await examAttemptApi.finish(attempt.id);
            seen.current = null;
            await queryClient.invalidateQueries();
            router.push(`/exam-attempts/${attempt.id}`);
        } catch (err) {
            toast.error(apiErrorMessage(err, t('finishError')));
        }
        setFinishing(false);
    };

    return (
        <section aria-label={t('running')} className={cn(box, 'border-primary/40')}>
            <TimeLeft end={attempt.localEnd} announce />
            <span className="min-w-0 flex-1 [overflow-wrap:anywhere] max-sm:order-last max-sm:basis-full">
                {attempt.exam.slug
                    ? <Link href={`/exams/${attempt.exam.slug}`} prefetch={false} className={link}>{attempt.exam.name}</Link>
                    : <span className="font-medium">{attempt.exam.name}</span>}
                <span className="text-muted-foreground">
                    {attempt.day > 0 && ` · ${t('day', { day: attempt.day })}`} · {t(`mode.${attempt.mode}`)}
                </span>
            </span>
            <Button size="sm" variant="outline" className="max-sm:ml-auto" loading={finishing} disabled={finishing} onClick={finish}>
                {t('finish')}
            </Button>
            {current !== undefined && (
                <ol aria-label={t('problems')} className="order-last flex basis-full flex-wrap gap-x-4">
                    {attempt.problems.map(p => (
                        <li key={p.code}>
                            {p.code === current
                                ? <span aria-current="page" className="inline-flex min-h-10 items-center font-semibold sm:min-h-8">{p.name}</span>
                                : <Link href={`/problem/${p.code}`} prefetch={false} className={link}>{p.name}</Link>}
                            {p.submissions > 0 && <span className="text-xs text-muted-foreground"> ({t('submissions', { count: p.submissions })})</span>}
                        </li>
                    ))}
                </ol>
            )}
        </section>
    );
}
