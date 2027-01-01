'use client';

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { AlertTriangle, Eye, EyeOff, Loader2 } from 'lucide-react';
import { adminProblemApi } from '@/lib/adminApi';
import { PART_OF, type Part } from '@/lib/problemSteps';
import { problemRefusal } from '@/lib/problemRefusal';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import type { AdminProblemDetail } from '@/types';
import { PartHead } from './Fold';

/** Whether the problem is ready, who sees it, and the button that decides. */
export function PublishPart({ problem, dirty, onPart }: { problem: AdminProblemDetail; dirty: boolean; onPart: (part: Part) => void }) {
    const t = useTranslations('Admin.problemSteps');
    const tForm = useTranslations('Admin.problemForm');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const missing = problem.missing ?? [];

    const publish = useMutation({
        mutationFn: (is_public: boolean) => adminProblemApi.update(problem.code, { is_public }),
        onSuccess: (_, is_public) => { toast.success(t(is_public ? 'published' : 'hiddenNow')); },
        onError: error => { toast.error(problemRefusal(error, tForm, tForm('notSaved')).message); },
        // Also after a refusal: it says that something changed meanwhile.
        onSettled: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', problem.code] });
            queryClient.invalidateQueries({ queryKey: ['admin-problems'] });
        },
    });
    const decide = async () => {
        if (problem.is_public && !(await confirm(t('hideConfirm')))) return;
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
            <section className="flex flex-wrap items-center gap-x-6 gap-y-3 rounded-md border bg-card p-4 sm:p-6">
                <div className="min-w-0 flex-1 basis-60 text-sm">
                    <p className="font-medium">{t(problem.is_public ? `seenBy.${audience}` : `willSee.${audience}`)}</p>
                    {!problem.can_publish && !problem.is_public && <p className="mt-1 text-muted-foreground">{t(problem.draft_only ? 'staffDecides' : 'noRight')}</p>}
                    {problem.can_publish && dirty && <p className="mt-1 text-muted-foreground">{t('saveFirst')}</p>}
                </div>
                {(problem.can_publish || problem.is_public) && !problem.draft_only && (
                    <button
                        type="button"
                        onClick={() => void decide()}
                        disabled={publish.isPending || dirty || (!problem.is_public && missing.length > 0)}
                        className={`inline-flex min-h-11 items-center gap-2 rounded-lg px-6 font-medium transition-colors disabled:opacity-50 ${problem.is_public ? 'border hover:bg-muted' : 'bg-primary text-primary-foreground hover:bg-primary/90'}`}
                    >
                        {publish.isPending ? <Loader2 size={18} aria-hidden className="animate-spin" /> : problem.is_public ? <EyeOff size={18} aria-hidden /> : <Eye size={18} aria-hidden />}
                        {t(problem.is_public ? 'hide' : 'publish')}
                    </button>
                )}
            </section>
        </>
    );
}
