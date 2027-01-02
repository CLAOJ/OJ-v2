'use client';

import { useMemo } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { AlertTriangle, Eye, EyeOff, Loader2 } from 'lucide-react';
import { adminProblemApi } from '@/lib/adminApi';
import { examplesOf, problemCheckApi } from '@/lib/problemCheck';
import { PART_OF, type Part } from '@/lib/problemSteps';
import { problemRefusal } from '@/lib/problemRefusal';
import { useProblemSolutions } from '@/components/admin/problem-steps/useProblemSolutions';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import type { AdminProblemDetail } from '@/types';
import { PartHead } from './Fold';
import { Remarks } from './Remarks';

/** Whether the problem is ready, who sees it, and the button that decides. */
export function PublishPart({ problem, dirty, onPart, onSave, onTimeLimit }: {
    problem: AdminProblemDetail;
    dirty: boolean;
    onPart: (part: Part) => void;
    /** Saves what was typed in the other parts; false when that failed. */
    onSave: () => Promise<boolean>;
    onTimeLimit: (seconds: number, language?: number) => void;
}) {
    const t = useTranslations('Admin.problemSteps');
    const tForm = useTranslations('Admin.problemForm');
    const confirm = useConfirm();
    const queryClient = useQueryClient();

    const { code, points, time_limit, sample, is_public, failed_checks } = problem;
    useProblemSolutions(problem);
    const examples = useMemo(() => examplesOf(problem), [problem]);
    const { data: check, isPending, isError, refetch } = useQuery({
        queryKey: ['problem-check', code, { examples, points, time_limit, sample, failed_checks, is_public, lacks: problem.missing }],
        queryFn: () => problemCheckApi.check(code, examples),
        gcTime: 0, // tests and codes change in the other parts
    });
    const missing = check?.missing ?? problem.missing ?? [];

    const publish = useMutation({
        mutationFn: async (is_public: boolean) => {
            if (is_public && dirty && !(await onSave())) return false; // the form says why
            await adminProblemApi.update(code, { is_public });
            return true;
        },
        onSuccess: (done, is_public) => { if (done) toast.success(t(is_public ? 'published' : 'hiddenNow')); },
        onError: error => { toast.error(problemRefusal(error, tForm, tForm('notSaved')).message); },
        // Also after a refusal: it says that something changed meanwhile.
        onSettled: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', problem.code] });
            queryClient.invalidateQueries({ queryKey: ['admin-problems'] });
        },
    });
    const decide = async () => {
        if (problem.is_public && !(await confirm(t(problem.can_publish ? 'hideConfirm' : 'hideConfirmFinal')))) return;
        const why = sample && sample !== 'ok' ? t(`next.sample_${sample}`)
            : failed_checks?.length ? t('next.checks', { names: failed_checks.join(', '), count: failed_checks.length }) : '';
        if (!problem.is_public && why && !(await confirm(t('publishUnproven', { why })))) return;
        publish.mutate(!problem.is_public);
    };

    const audience = problem.is_organization_private ? 'organization' : 'everyone';
    return (
        <>
            <PartHead title={t('parts.publish')} purpose={t('purpose.publish')} />
            {missing.length > 0 && (
                <section className="rounded-md border border-destructive/40 bg-destructive/10 p-4">
                    <h3 className="flex items-center gap-2 font-medium"><AlertTriangle size={18} aria-hidden className="text-destructive" />{t('mustFix', { count: missing.length })}</h3>
                    <ul className="mt-1 text-sm">
                        {missing.map(what => (
                            <li key={what} className="flex flex-wrap items-center gap-x-4">
                                <span className="py-1.5">{t(`next.lacks_${what}`)}</span>
                                <button type="button" onClick={() => onPart(PART_OF[what])} className="min-h-10 font-medium text-primary underline underline-offset-4 sm:min-h-8">{t(`nextDo.${PART_OF[what]}`)}</button>
                            </li>
                        ))}
                    </ul>
                </section>
            )}
            {check && (check.remarks.length > 0 || check.checked.length > 0) && <Remarks code={code} check={check} examples={examples} canRun={!missing.includes('tests')} ownLimits={!problem.draft_only && !problem.organization_only} onPart={onPart} onTimeLimit={onTimeLimit} />}
            {isPending && <p role="status" className="flex items-center gap-2 px-1 text-sm text-muted-foreground"><Loader2 size={16} aria-hidden className="animate-spin" />{t('checking')}</p>}
            {isError && (
                <p role="alert" className="flex flex-wrap items-center gap-x-4 px-1 text-sm">
                    {t('checkFailed')}
                    <button type="button" onClick={() => void refetch()} className="min-h-10 font-medium text-primary underline underline-offset-4">{t('checkAgain')}</button>
                </p>
            )}
            <section className="flex flex-wrap items-center gap-x-6 gap-y-3 rounded-md border bg-card p-4 sm:p-6">
                <div className="min-w-0 flex-1 basis-60 text-sm">
                    <p className="font-medium">{t(problem.is_public ? `seenBy.${audience}` : `willSee.${audience}`)}</p>
                    {!(problem.is_public ? problem.can_hide : problem.can_publish) && <p className="mt-1 text-muted-foreground">{t(problem.draft_only ? 'staffDecides' : problem.is_public ? 'noRightToHide' : 'noRight')}</p>}
                </div>
                {(problem.is_public ? problem.can_hide : problem.can_publish) && !problem.draft_only && (
                    <button
                        type="button"
                        onClick={() => void decide()}
                        disabled={publish.isPending || (!problem.is_public && missing.length > 0)}
                        className={`inline-flex min-h-11 items-center gap-2 rounded-lg px-6 font-medium transition-colors disabled:opacity-50 ${problem.is_public ? 'border hover:bg-muted' : 'bg-primary text-primary-foreground hover:bg-primary/90'}`}
                    >
                        {publish.isPending ? <Loader2 size={18} aria-hidden className="animate-spin" /> : problem.is_public ? <EyeOff size={18} aria-hidden /> : <Eye size={18} aria-hidden />}
                        {t(problem.is_public ? 'hide' : dirty ? 'savePublish' : 'publish')}
                    </button>
                )}
            </section>
        </>
    );
}
