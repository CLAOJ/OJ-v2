'use client';

import { useTranslations } from 'next-intl';
import { Loader2 } from 'lucide-react';
import { cn, formatMemoryLimit, getStatusColor } from '@/lib/utils';
import { statusKey } from '@/lib/submissionStatus';
import { seconds, type ProblemSolution } from '@/lib/problemSolutions';

/** What the last run of a code came to, in one line, and the results of its tests. */
export function RunResult({ solution }: { solution: ProblemSolution }) {
    const t = useTranslations('Admin.problemSample');
    const tStatus = useTranslations('Submissions.status');
    const { run, state } = solution;
    if (!run) return <p role="status" className="text-sm text-muted-foreground">{t('notRun')}</p>;

    const running = !run.finished_at;
    const judged = run.status === 'D' && run.total > 0;
    const facts = judged ? [
        t('slowest', { seconds: seconds(run.slowest), test: run.slowest_case }),
        t('limit', { seconds: solution.time_limit }),
        t('memory', { used: formatMemoryLimit(Math.round(run.memory)), limit: formatMemoryLimit(solution.memory_limit) }),
    ] : [];
    const batches = run.cases.some(c => c.batch);
    return (
        <div className="space-y-3">
            <div role="status" className="text-sm">
                {running ? (
                    <p className="flex items-center gap-2"><Loader2 size={16} aria-hidden className="animate-spin text-primary" />{run.status === 'G' ? t('running', { count: run.total }) : t('waiting')}</p>
                ) : (
                    <>
                        <p className="flex flex-wrap gap-x-4 gap-y-1">
                            <strong className={getStatusColor(run.result)}>
                                {judged ? t(run.first_failed ? 'failed' : 'passed', { passed: run.passed, total: run.total, test: run.first_failed }) : t(`ended.${run.status === 'CE' || run.status === 'AB' ? run.status : 'IE'}`)}
                            </strong>
                            {facts.map(fact => <span key={fact} className="tabular-nums text-muted-foreground">{fact}</span>)}
                        </p>
                        {(state === 'outdated' || state === 'language') && <p className="mt-1 text-muted-foreground">{t('old')}</p>}
                    </>
                )}
            </div>
            {run.error && <pre className="max-h-40 overflow-auto whitespace-pre-wrap rounded-md border bg-muted/40 p-3 font-mono text-xs [overflow-wrap:anywhere]">{run.error}</pre>}
            {run.cases.length > 0 && (
                <details>
                    <summary className="cursor-pointer py-2.5 text-sm font-medium text-primary">{t('eachTest')}</summary>
                    <div className="max-h-80 overflow-y-auto rounded-md border" tabIndex={0} role="region" aria-label={t('eachTest')}>
                        <table className="w-full text-sm">
                            <thead className="sticky top-0 bg-muted text-left">
                                <tr>
                                    <th className="px-3 py-2 font-medium">{t('test')}</th>
                                    {batches && <th className="px-3 py-2 font-medium max-sm:hidden">{t('subtask')}</th>}
                                    <th className="px-3 py-2 font-medium">{t('result')}</th>
                                    <th className="px-3 py-2 text-right font-medium">{t('time')}</th>
                                    <th className="px-3 py-2 text-right font-medium">{t('memoryUsed')}</th>
                                </tr>
                            </thead>
                            <tbody>
                                {run.cases.map(c => (
                                    <tr key={c.case} className="border-t">
                                        <td className="px-3 py-1.5 tabular-nums">{c.case}</td>
                                        {batches && <td className="px-3 py-1.5 tabular-nums max-sm:hidden">{c.batch ?? ''}</td>}
                                        <td className={cn('px-3 py-1.5 font-medium', getStatusColor(c.status))}>
                                            <span className="sm:hidden">{c.status}</span>
                                            <span className="max-sm:hidden">{tStatus(statusKey(c.status))}</span>
                                            {c.feedback && <span className="ml-2 font-normal text-muted-foreground max-sm:hidden">{c.feedback}</span>}
                                        </td>
                                        <td className="px-3 py-1.5 text-right tabular-nums">{seconds(c.time)} s</td>
                                        <td className="px-3 py-1.5 text-right tabular-nums">{formatMemoryLimit(Math.round(c.memory))}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </details>
            )}
        </div>
    );
}
