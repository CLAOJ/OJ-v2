'use client';

import { useTranslations } from 'next-intl';
import { AlertTriangle, Check, Circle, CircleAlert, Loader2 } from 'lucide-react';
import { cn } from '@/lib/utils';
import { PART_OF, partsOf, partState, type Part } from '@/lib/problemSteps';
import type { AdminProblemDetail } from '@/types';
import { Select } from '@/components/ui/Select';
import { useProblemSolutions } from '@/components/admin/problem-steps/useProblemSolutions';
import { RejudgeButton } from './RejudgeButton';

const ICONS = { done: Check, missing: AlertTriangle, look: CircleAlert, plain: Circle };
const COLOURS = { done: 'text-success', missing: 'text-destructive', look: 'text-warning', plain: 'text-muted-foreground' };

/** The parts of a problem, each with its state in words: a row on a computer, a list to choose from on a phone. */
export function PartBar({ problem, part, onPart }: { problem: AdminProblemDetail; part: Part; onPart: (part: Part) => void }) {
    const t = useTranslations('Admin.problemSteps');
    const parts = partsOf(problem);
    return (
        <nav aria-label={t('label')}>
            <Select
                aria-label={t('label')}
                value={part}
                onChange={e => onPart(e.target.value as Part)}
                className="h-12 font-medium md:hidden"
            >
                {parts.map((p, i) => (
                    <option key={p} value={p}>{`${i + 1}/${parts.length} ${t(`parts.${p}`)} · ${t(`states.${partState(p, problem).words}`)}`}</option>
                ))}
            </Select>
            <ol className="hidden overflow-hidden rounded-lg border bg-card md:flex">
                {parts.map((p, i) => {
                    const { words, kind } = partState(p, problem);
                    const Icon = ICONS[kind];
                    return (
                        <li key={p} className="min-w-0 flex-1 border-l first:border-l-0">
                            <button
                                type="button"
                                aria-current={p === part ? 'step' : undefined}
                                onClick={() => onPart(p)}
                                className={cn('flex h-full w-full flex-col gap-1 border-b-2 px-3 py-2.5 text-left transition-colors hover:bg-muted/60',
                                    p === part ? 'border-primary bg-primary/5' : 'border-transparent')}
                            >
                                <span className={cn('text-sm font-medium', p === part && 'text-primary')}>{i + 1}. {t(`parts.${p}`)}</span>
                                <span className={cn('mt-auto flex items-center gap-1 text-xs', COLOURS[kind])}>
                                    <Icon size={13} aria-hidden className="shrink-0" />{t(`states.${words}`)}
                                </span>
                            </button>
                        </li>
                    );
                })}
            </ol>
        </nav>
    );
}

/** One line on what to do next: first what keeps the problem from being solved, then its sample code, then its check codes. */
export function NextStep({ problem, part, onPart }: { problem: AdminProblemDetail; part: Part; onPart: (part: Part) => void }) {
    const t = useTranslations('Admin.problemSteps');
    useProblemSolutions(problem);
    const lacks = problem.missing?.[0];
    const sample = problem.sample && problem.sample !== 'ok' ? problem.sample : undefined;
    const checks = problem.failed_checks ?? [];
    if (!lacks && !sample && checks.length === 0) return null;
    const words = lacks ? t(`next.lacks_${lacks}`) : sample ? t(`next.sample_${sample}`) : t('next.checks', { names: checks.join(', '), count: checks.length });
    const where: Part = lacks ? PART_OF[lacks] : 'sample';
    return (
        <div role="status" className={cn('flex flex-wrap items-center gap-x-4 gap-y-1 rounded-md border px-4 py-2.5 text-sm',
            lacks ? 'border-destructive/40 bg-destructive/10' : 'border-warning/40 bg-warning/10')}>
            {!lacks && sample === 'running' ? <Loader2 size={16} aria-hidden className="shrink-0 animate-spin text-warning" />
                : <AlertTriangle size={16} aria-hidden className={cn('shrink-0', lacks ? 'text-destructive' : 'text-warning')} />}
            <p className="min-w-0 flex-1 basis-60 [overflow-wrap:anywhere]">{words}{lacks && problem.is_public && ` ${t('next.locked')}`}</p>
            {where !== part && (
                <>
                    {!lacks && (sample === 'outdated' || sample === 'new') && <RejudgeButton code={problem.code} />}
                    <button type="button" onClick={() => onPart(where)} className="font-medium text-primary underline underline-offset-4 max-sm:min-h-10">
                        {t(`nextDo.${where}`)}
                    </button>
                </>
            )}
        </div>
    );
}
