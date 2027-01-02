'use client';

import { useEffect, useRef, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { AlertTriangle, Check, Loader2, Pencil, Play, Plus, Trash2 } from 'lucide-react';
import { apiErrorMessage } from '@/lib/apiError';
import type { Part } from '@/lib/problemSteps';
import { MAX_CHECKS, problemSolutionsApi, seconds, type ProblemSolution, type ProblemSolutions } from '@/lib/problemSolutions';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { ErrorState } from '@/components/ui/ErrorState';
import type { AdminProblemDetail } from '@/types';
import { Fold, PartHead } from './Fold';
import { RunResult } from './RunResult';
import { SolutionForm } from './SolutionForm';

/** The sample code of a problem and the check codes, with what the judges made of them. */
export function SamplePart({ problem, onPart }: { problem: AdminProblemDetail; onPart: (part: Part) => void }) {
    const t = useTranslations('Admin.problemSample');
    const tSteps = useTranslations('Admin.problemSteps');
    const code = problem.code;
    const queryClient = useQueryClient();
    // Below the key of the problem: whatever makes that old makes the runs old too.
    const key = ['admin-problem-detail', code, 'solutions'];
    const { data, isError, refetch } = useQuery({
        queryKey: key,
        queryFn: () => problemSolutionsApi.list(code),
        refetchInterval: query => query.state.data?.data.some(s => s.state === 'running') ? 1500 : false,
    });
    const store = (all: ProblemSolutions) => queryClient.setQueryData(key, all);
    const sample = data?.data.find(s => s.is_main);

    // The bar above shows the state of the sample code as the problem has it.
    const state = data && (sample?.state ?? 'none');
    useEffect(() => {
        if (state && state !== problem.sample) void queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', code], exact: true });
        // eslint-disable-next-line react-hooks/exhaustive-deps -- only when the code changes its state
    }, [state]);

    if (isError && !data) return <ErrorState message={t('loadFailed')} onRetry={() => void refetch()} />;
    return (
        <>
            <PartHead title={tSteps('parts.sample')} purpose={tSteps('purpose.sample')} />
            {!data ? <div aria-busy="true" className="h-96 animate-pulse rounded-md border bg-card" /> : data.languages.length === 0 && !sample ? (
                <p className="flex flex-wrap items-center gap-x-4 rounded-md border bg-card p-4 text-sm">
                    {t('noLanguages')}
                    <button type="button" onClick={() => onPart('settings')} className="min-h-10 font-medium text-primary underline underline-offset-4">{tSteps('nextDo.settings')}</button>
                </p>
            ) : (
                <>
                    <section className="rounded-md border bg-card p-4 sm:p-6">
                        <SolutionForm code={code} main solution={sample} languages={data.languages} canRun={!problem.missing?.includes('tests')} onChange={store}>
                            {sample && <RunResult solution={sample} />}
                        </SolutionForm>
                    </section>
                    <Checks code={code} all={data} canRun={!problem.missing?.includes('tests')} onChange={store} />
                </>
            )}
        </>
    );
}

/** Codes that should fail, or pass in another language: they show whether the tests tell right from wrong. */
function Checks({ code, all, canRun, onChange }: { code: string; all: ProblemSolutions; canRun: boolean; onChange: (all: ProblemSolutions) => void }) {
    const t = useTranslations('Admin.problemSample');
    const tRestriction = useTranslations('Restriction');
    const confirm = useConfirm();
    const [open, setOpen] = useState<number | 'new' | null>(null);
    const typed = useRef(false);
    const show = async (next: typeof open) => {
        if (open !== null && typed.current && !(await confirm(t('closeUnsaved')))) return;
        typed.current = false;
        setOpen(next);
    };
    const checks = all.data.filter(s => !s.is_main);
    const failed = (error: unknown) => { toast.error(apiErrorMessage(error, t('tryAgain'), tRestriction)); };
    const runAll = useMutation({ mutationFn: () => problemSolutionsApi.run(code), onSuccess: onChange, onError: failed });
    const remove = useMutation({ mutationFn: (id: number) => problemSolutionsApi.remove(code, id), onSuccess: onChange, onError: failed });
    const askRemove = async (s: ProblemSolution) => { if (await confirm(t('removeConfirm', { name: s.name }))) remove.mutate(s.id); };
    const form = (solution?: ProblemSolution) => (
        <div className="mt-3 rounded-md border p-4">
            <SolutionForm code={code} solution={solution} languages={all.languages} canRun={canRun} onChange={onChange} onDone={() => setOpen(null)} onClose={() => void show(null)} onDirty={dirty => { typed.current = dirty; }}>
                {solution && <RunResult solution={solution} />}
            </SolutionForm>
        </div>
    );

    return (
        <Fold title={t('checks')} set={checks.length > 0 ? t('checksSet', { count: checks.length, wrong: checks.filter(s => s.state === 'failed').length }) : undefined}>
            <p className="text-sm text-muted-foreground">{t('checksHint')}</p>
            {checks.length > 0 && (
                <ul className="divide-y rounded-md border">
                    {all.data.map(s => (
                        <li key={s.id} className="px-4 py-3">
                            <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
                                <div className="min-w-0 flex-1 basis-44">
                                    <p className="font-medium [overflow-wrap:anywhere]">{s.is_main ? t('sample') : s.name}</p>
                                    <p className="text-sm text-muted-foreground">{s.language.name} · {t('expects', { what: t(`expect.${s.expected}`) })}</p>
                                </div>
                                <Outcome solution={s} />
                                {s.is_main ? <span className="w-20 max-sm:hidden" /> : (
                                    <div className="flex">
                                        <button type="button" aria-label={t('edit', { name: s.name })} aria-expanded={open === s.id} onClick={() => void show(open === s.id ? null : s.id)} className="inline-flex h-10 w-10 items-center justify-center rounded-lg hover:bg-muted"><Pencil size={16} aria-hidden /></button>
                                        <button type="button" aria-label={t('remove', { name: s.name })} disabled={remove.isPending} onClick={() => void askRemove(s)} className="inline-flex h-10 w-10 items-center justify-center rounded-lg text-destructive hover:bg-destructive/10"><Trash2 size={16} aria-hidden /></button>
                                    </div>
                                )}
                            </div>
                            {!s.is_main && s.state === 'failed' && <p className="mt-1 text-sm">{t(`advice.${s.run?.status === 'D' ? s.expected : 'broken'}`)}</p>}
                            {open === s.id && form(s)}
                        </li>
                    ))}
                </ul>
            )}
            {open === 'new' && form()}
            <div className="flex flex-wrap gap-2">
                {open !== 'new' && checks.length < MAX_CHECKS && (
                    <button type="button" onClick={() => void show('new')} className="inline-flex min-h-10 items-center gap-2 rounded-lg border px-4 text-sm font-medium hover:bg-muted"><Plus size={16} aria-hidden />{t('add')}</button>
                )}
                {checks.length > 0 && canRun && (
                    <button type="button" onClick={() => runAll.mutate()} disabled={runAll.isPending} className="inline-flex min-h-10 items-center gap-2 rounded-lg border px-4 text-sm font-medium hover:bg-muted disabled:opacity-50">
                        {runAll.isPending ? <Loader2 size={16} aria-hidden className="animate-spin" /> : <Play size={16} aria-hidden />}{t('runAll')}
                    </button>
                )}
            </div>
        </Fold>
    );
}

/** The result of a code in a list: whether it did what was expected, and how slow it was. */
function Outcome({ solution: { state, run } }: { solution: ProblemSolution }) {
    const t = useTranslations('Admin.problemSample');
    const tSteps = useTranslations('Admin.problemSteps.states');
    const told = run?.finished_at && (state === 'ok' || state === 'failed');
    return (
        <p role="status" className="flex items-center gap-2 text-sm sm:w-64">
            {state === 'running' ? <Loader2 size={16} aria-hidden className="animate-spin text-primary" /> : state === 'ok' ? <Check size={16} aria-hidden className="text-success" /> : <AlertTriangle size={16} aria-hidden className={state === 'failed' ? 'text-destructive' : 'text-warning'} />}
            {told ? (run.result === 'AC' ? t('all') : run.status === 'D' ? t('resultAt', { result: run.result, test: run.first_failed }) : t(`ended.${run.status === 'CE' || run.status === 'AB' ? run.status : 'IE'}`)) : tSteps(`sample_${state}`)}
            {told && run.status === 'D' && <span className="tabular-nums text-muted-foreground">{seconds(run.slowest)} s</span>}
        </p>
    );
}
