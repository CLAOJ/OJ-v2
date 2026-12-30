'use client';

import { useTranslations } from 'next-intl';
import type { ExamComparison, ExamCutoff } from '@/lib/examAttempts';
import { formatPts } from '@/lib/utils';

export function CutoffList({ cutoffs, reached }: { cutoffs: ExamCutoff[]; reached?: string | null }) {
    return (
        <dl className="grid w-fit grid-cols-[auto_auto] gap-x-6 gap-y-1 text-sm tabular-nums">
            {cutoffs.map(c => (
                <div key={c.name} className={c.name === reached ? 'contents font-semibold text-success' : 'contents'}>
                    <dt className="[overflow-wrap:anywhere]">{c.name}</dt>
                    <dd className="text-right">{formatPts(c.score)}</dd>
                </div>
            ))}
        </dl>
    );
}

/** The cutoffs, and which one the student's score would have reached. */
export function Comparison({ comparison: c }: { comparison: ExamComparison }) {
    const t = useTranslations('ExamAttempts');
    const lowest = c.cutoffs[c.cutoffs.length - 1];
    const verdict = !c.comparable ? t('notComparable')
        : c.score === null ? (c.missing_days.some(d => d > 0) ? t('missingDays', { days: c.missing_days.join(', ') }) : null)
            : c.reached ? t('reached', { score: formatPts(c.score), name: c.reached })
                : t('notReached', { score: formatPts(c.score), missing: formatPts(lowest.score - c.score), name: lowest.name });
    return (
        <section className="space-y-2">
            <h2 className="text-lg font-semibold">{t('cutoffs')}</h2>
            {verdict && <p className="text-sm">{verdict}</p>}
            <CutoffList cutoffs={c.cutoffs} reached={c.reached} />
        </section>
    );
}
