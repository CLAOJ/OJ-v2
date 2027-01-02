'use client';

import { useTranslations } from 'next-intl';
import { AlertTriangle, Loader2 } from 'lucide-react';
import { useRouter } from '@/navigation';
import type { useCreateProblem } from '@/components/admin/problem-steps/useCreateProblem';

/** In place of the form of a new problem, once it is made and only its PDF is not there. */
export function PdfLeft({ left, again, sending }: Pick<ReturnType<typeof useCreateProblem>, 'again' | 'sending'> & { left: NonNullable<ReturnType<typeof useCreateProblem>['left']> }) {
    const t = useTranslations('Admin.problemForm.pdf');
    const router = useRouter();
    return (
        <section role="alert" className="rounded-md border border-warning/40 bg-warning/10 p-4 sm:p-6">
            <h2 className="flex items-center gap-2 text-lg font-semibold"><AlertTriangle size={20} aria-hidden className="shrink-0 text-warning" />{t('leftTitle')}</h2>
            <p className="mt-1 text-sm">{left.why}</p>
            <p className="mt-1 text-sm [overflow-wrap:anywhere]">{t('leftHint', { code: left.code, name: left.file.name })}</p>
            <div className="mt-4 flex flex-wrap gap-2">
                <button type="button" onClick={again} disabled={sending} className="inline-flex min-h-11 items-center gap-2 rounded-lg bg-primary px-5 text-sm font-medium text-primary-foreground hover:bg-primary/90 disabled:opacity-50">
                    {sending && <Loader2 size={16} aria-hidden className="animate-spin" />}{t('again')}
                </button>
                <button type="button" onClick={() => router.push(`/admin/problems/${left.code}/edit?part=statement`)} disabled={sending} className="min-h-11 rounded-lg border bg-card px-5 text-sm font-medium hover:bg-muted disabled:opacity-50">{t('openProblem')}</button>
            </div>
        </section>
    );
}
