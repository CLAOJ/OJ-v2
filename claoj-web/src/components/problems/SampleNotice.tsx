'use client';

import { AlertTriangle } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/navigation';
import type { ProblemDetail } from '@/types';

/** Tells the editors of a problem that its tests are not proven by a sample code. The server tells nobody else. */
export function SampleNotice({ problem }: { problem: Pick<ProblemDetail, 'code' | 'locked' | 'can_edit' | 'sample'> }) {
    const t = useTranslations('Problems.sample');
    if (!problem.can_edit || problem.locked || !problem.sample || problem.sample === 'ok') return null;
    return (
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md border border-warning/40 bg-warning/10 px-4 py-2.5 text-sm">
            <AlertTriangle size={16} className="shrink-0 text-warning" aria-hidden />
            <p className="min-w-0 flex-1 basis-60">{t(problem.sample)} {t('onlyEditors')}</p>
            <Link href={`/admin/problems/${problem.code}/edit?part=sample`} className="font-medium text-primary underline underline-offset-4 max-sm:py-2">{t('open')}</Link>
        </div>
    );
}
