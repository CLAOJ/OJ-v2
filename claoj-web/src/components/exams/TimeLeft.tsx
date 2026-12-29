'use client';

import { useTranslations } from 'next-intl';
import { Timer } from 'lucide-react';
import { formatCountdown } from '@/lib/countdown';
import { timeMark, useRunningAttempt, useTimeLeft } from '@/lib/examAttempts';
import { cn } from '@/lib/utils';

/** `announce`: tells screen readers at 15, 5 and 1 minutes; once per page. */
export function TimeLeft({ end, announce = false }: { end: number; announce?: boolean }) {
    const t = useTranslations('ExamAttempts');
    const left = useTimeLeft(end);
    const mark = timeMark(left);
    return (
        <>
            <span role="timer" aria-label={t('timeLeft')}
                className={cn('inline-flex items-center gap-1.5 whitespace-nowrap font-semibold tabular-nums', mark !== null && mark <= 5 && 'text-destructive')}>
                <Timer size={16} className="shrink-0" aria-hidden />
                {formatCountdown(left)}
            </span>
            {announce && <span role="status" className="sr-only">{mark && left > 0 ? t('minutesLeft', { count: mark }) : ''}</span>}
        </>
    );
}

/** The clock beside the submit button; nothing without an attempt that has this problem. */
export function ProblemTimeLeft({ code }: { code: string }) {
    const attempt = useRunningAttempt();
    if (!attempt?.problems.some(p => p.code === code)) return null;
    return <TimeLeft end={attempt.localEnd} />;
}
