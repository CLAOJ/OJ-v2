'use client';

import { useTranslations } from 'next-intl';
import { Badge } from '@/components/ui/Badge';
import { formatDateTime, formatDuration } from '@/lib/date';
import type { AttemptSummary } from '@/lib/examAttempts';
import { formatPts } from '@/lib/utils';
import { Link } from '@/navigation';

/** Ended attempts, newest first. `showExam` for a list across exams. */
export function AttemptTable({ attempts, showExam = false }: { attempts: AttemptSummary[]; showExam?: boolean }) {
    const t = useTranslations('ExamAttempts');
    return (
        <ul className="divide-y rounded-md border bg-card">
            {attempts.map(a => (
                <li key={a.id} className="flex items-center gap-4 px-4 py-2">
                    <div className="min-w-0 flex-1">
                        <Link href={`/exam-attempts/${a.id}`} prefetch={false}
                            className="inline-flex min-h-10 items-center font-medium underline-offset-4 [overflow-wrap:anywhere] hover:text-primary hover:underline sm:min-h-0">
                            {showExam ? a.exam.name : formatDateTime(a.started_at)}
                        </Link>
                        <p className="text-xs text-muted-foreground">
                            {[
                                showExam && a.day > 0 && t('day', { day: a.day }),
                                showExam && formatDateTime(a.started_at),
                                t(`mode.${a.mode}`),
                                formatDuration(a.seconds * 1000),
                            ].filter(Boolean).join(' · ')}
                        </p>
                    </div>
                    {a.best && <Badge variant="success">{t('best')}</Badge>}
                    <span className="shrink-0 whitespace-nowrap text-right font-semibold tabular-nums">
                        {a.score === null ? <span className="text-sm font-normal text-muted-foreground">{t('judging')}</span>
                            : `${formatPts(a.score)}/${formatPts(a.max_score)}`}
                    </span>
                </li>
            ))}
        </ul>
    );
}
