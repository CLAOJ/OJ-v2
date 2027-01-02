'use client';

import { useState } from 'react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { Check, CircleAlert, Loader2 } from 'lucide-react';
import { REMARK_PART, problemCheckApi, type CheckRemark, type ProblemCheck } from '@/lib/problemCheck';
import { seconds } from '@/lib/problemSolutions';
import { problemChanged } from '@/components/admin/problem-steps/useProblemSolutions';
import type { Part } from '@/lib/problemSteps';
import { Select } from '@/components/ui/Select';
import { RejudgeButton } from './RejudgeButton';

const linkClass = 'min-h-10 font-medium text-primary underline underline-offset-4 disabled:opacity-50 sm:min-h-8';
/** So many of one kind are listed; the rest is counted. */
const SHOWN = 3;

/** What the check found besides what must be fixed, each with the way to fix it, and what it found in order. */
export function Remarks({ code, check, examples, ownLimits, canRun, onPart, onTimeLimit }: {
    code: string;
    check: ProblemCheck;
    examples: { input: string; output: string }[] | null;
    /** Whether the limits of single languages are open to this person. */
    ownLimits: boolean;
    /** Without tests nothing can be judged. */
    canRun: boolean;
    onPart: (part: Part) => void;
    /** Fills in a time limit, of a language or of the problem, without saving it. */
    onTimeLimit: (seconds: number, language?: number) => void;
}) {
    const t = useTranslations('Admin.problemCheck');
    const tSteps = useTranslations('Admin.problemSteps');
    const tSample = useTranslations('Admin.problemSample');

    const same = check.remarks.filter(r => r.code === 'same_input');
    const remarks = check.remarks.filter(r => r.code !== 'same_input' || same.indexOf(r) < SHOWN);
    // One press judges all codes, so it stands once.
    const firstOld = remarks.findIndex(r => (r.code === 'sample' || r.code === 'check_code') && (r.state === 'outdated' || r.state === 'new'));
    const names = (list: (string | number)[]) =>
        list.length > 6 ? t('andMore', { list: list.slice(0, 5).join(', '), count: list.length - 5 }) : list.join(', ');

    const words = (r: CheckRemark): string => {
        switch (r.code) {
            case 'sample': return tSteps(`next.sample_${r.state}`);
            case 'check_code':
                if (r.state) return t('checkCodeOld', { name: r.name });
                return t('checkCode', {
                    name: r.name,
                    expected: tSample(`expect.${r.expected ?? 'AC'}`),
                    result: r.result === 'AC' || r.result === 'WA' || r.result === 'TLE' ? tSample(`expect.${r.result}`) : r.result ?? '',
                });
            case 'time_limit': return t('timeLimit', { slowest: seconds(r.slowest), limit: seconds(r.limit) });
            case 'examples': return t('examples', { list: names(r.examples), count: r.examples.length });
            case 'same_input': return t('sameInput', { list: names(r.tests) });
            case 'empty_tests': return t('emptyTests', { list: names(r.tests) });
            case 'points': return t('points', { points: r.points ?? 0 });
        }
    };
    const list = (codes: CheckRemark['code'][]) => codes.map(c => t(`names.${c}`)).join(', ');

    return (
        <section className="rounded-md border bg-card p-4">
            {remarks.length > 0 && (
                <>
                    <h3 className="flex items-center gap-2 font-medium"><CircleAlert size={18} aria-hidden className="text-warning" />{t('title', { count: check.remarks.length })}</h3>
                    <p className="mt-0.5 text-sm text-muted-foreground">{t('optional')}</p>
                    <ul className="mt-2 divide-y text-sm">
                        {remarks.map((r, i) => (
                            <li key={i} className="flex flex-wrap items-center gap-x-4 py-1">
                                <span className="min-w-0 flex-1 basis-60 py-1.5 [overflow-wrap:anywhere]">{words(r)}</span>
                                {(r.code === 'sample' || r.code === 'check_code') && (r.state === 'outdated' || r.state === 'new') && canRun && i === firstOld && <RejudgeButton code={code} />}
                                {r.code === 'time_limit' && r.propose && (ownLimits || !r.language) ? (
                                    <button type="button" className={linkClass} onClick={() => onTimeLimit(r.propose!, r.language)}>{t('setLimit', { seconds: r.propose })}</button>
                                ) : r.code === 'examples' && examples ? (
                                    <AddExamples code={code} examples={examples} />
                                ) : (
                                    <button type="button" className={linkClass} onClick={() => onPart(REMARK_PART[r.code])}>{t(`open.${REMARK_PART[r.code]}`)}</button>
                                )}
                            </li>
                        ))}
                        {same.length > SHOWN && <li className="py-2.5 text-muted-foreground">{t('moreSame', { count: same.length - SHOWN })}</li>}
                    </ul>
                </>
            )}
            {check.checked.length > 0 && (
                <p className={`flex gap-2 text-sm text-muted-foreground ${remarks.length > 0 ? 'mt-2 border-t pt-3' : ''}`}>
                    <Check size={16} aria-hidden className="mt-0.5 shrink-0 text-success" />{t('checked', { list: list(check.checked) })}
                </p>
            )}
            {check.skipped.length > 0 && <p className="mt-1 pl-6 text-sm text-muted-foreground">{t('skipped', { list: list(check.skipped) })}</p>}
        </section>
    );
}

/** One press; only when every test is in a subtask it asks which one. */
function AddExamples({ code, examples }: { code: string; examples: { input: string; output: string }[] }) {
    const t = useTranslations('Admin.problemCheck');
    const queryClient = useQueryClient();
    const [subtasks, setSubtasks] = useState(0);
    const [subtask, setSubtask] = useState(1);
    const add = useMutation({
        mutationFn: () => problemCheckApi.addExamples(code, examples, subtasks ? subtask : undefined),
        onSuccess: ({ added, judge_synced }) => {
            if (judge_synced) toast.success(t('added', { count: added }));
            else toast.error(t('addedNotSynced'));
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            problemChanged(queryClient, code);
        },
        onError: error => {
            const data = (error as { response?: { data?: { code?: string; subtasks?: number } } }).response?.data;
            if (data?.code === 'subtask_needed' && data.subtasks) { setSubtasks(data.subtasks); setSubtask(1); return; }
            toast.error(t('notAdded'));
        },
    });
    return (
        <span className="flex flex-wrap items-center gap-x-3 gap-y-1">
            {subtasks > 0 && (
                <label className="flex items-center gap-2">
                    {t('intoSubtask')}
                    <Select value={subtask} onChange={e => setSubtask(Number(e.target.value))} className="w-20">
                        {Array.from({ length: subtasks }, (_, i) => <option key={i} value={i + 1}>{i + 1}</option>)}
                    </Select>
                </label>
            )}
            <button type="button" className={`inline-flex items-center gap-1.5 ${linkClass}`} disabled={add.isPending} onClick={() => add.mutate()}>
                {add.isPending && <Loader2 size={14} aria-hidden className="animate-spin" />}{t('addExamples')}
            </button>
        </span>
    );
}
