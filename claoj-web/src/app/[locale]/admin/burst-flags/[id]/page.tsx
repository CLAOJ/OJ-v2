'use client';

import { useState } from 'react';
import { useParams } from 'next/navigation';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useLocale, useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { ArrowLeft, Archive, Eye, ShieldAlert } from 'lucide-react';
import { Link } from '@/navigation';
import { adminBurstApi, adminErrorMessage } from '@/lib/adminApi';
import { formatScore, signalRows, type BurstFlagDetail, type BurstReferenceReport } from '@/lib/burstFlag';
import { RestrictionsSection } from '@/components/admin/UserEditorModal';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Skeleton } from '@/components/ui/Skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/Table';

type ApiError = { response?: { data?: { error?: string } } };

export default function BurstFlagAdminPage() {
    const params = useParams<{ id: string }>();
    const id = Number(params.id);
    const t = useTranslations('Admin.burst');
    const tr = useTranslations('Restriction');
    const locale = useLocale();
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const [note, setNote] = useState('');
    const [unselected, setUnselected] = useState<Set<number>>(new Set());
    const [noLLM, setNoLLM] = useState(false);

    const { data: flag, isLoading } = useQuery({
        queryKey: ['admin-burst-flag', id],
        queryFn: async () => (await adminBurstApi.detail(id)).data,
    });

    const refresh = () => {
        queryClient.invalidateQueries({ queryKey: ['admin-burst-flag', id] });
        queryClient.invalidateQueries({ queryKey: ['admin-burst-flags'] });
    };
    const fail = (error: unknown) => toast.error(adminErrorMessage(error, t('actionError')));

    const dismiss = useMutation({
        mutationFn: () => adminBurstApi.decide(id, { status: 'dismissed', note: note.trim() }),
        onSuccess: () => { toast.success(t('dismissedToast')); refresh(); },
        onError: fail,
    });
    const actioned = useMutation({
        mutationFn: () => adminBurstApi.decide(id, { status: 'actioned', note: note.trim() || 'restricted' }),
        onSuccess: () => { toast.success(t('restrictedToast')); refresh(); },
        onError: fail,
    });
    const archive = useMutation({
        mutationFn: () => adminBurstApi.archive(id),
        onSuccess: () => { toast.success(t('archivedToast')); refresh(); },
        onError: fail,
    });
    const reference = useMutation({
        mutationFn: (problemIds: number[]) => adminBurstApi.referenceCheck(id, problemIds),
        onSuccess: () => { toast.success(t('referenceStarted')); refresh(); },
        onError: (error) => {
            if ((error as ApiError)?.response?.data?.error === 'llm_not_configured') {
                setNoLLM(true);
                return;
            }
            fail(error);
        },
    });

    if (isLoading || !flag) return <Skeleton className="h-60 w-full" />;

    const fmt = (iso: string) =>
        new Date(iso).toLocaleString(locale, { dateStyle: 'short', timeStyle: 'short' });
    const report = Array.isArray(flag.reference_report) ? flag.reference_report : (flag.reference_report?.rows ?? []);
    const reportError = !Array.isArray(flag.reference_report) ? flag.reference_report?.error : undefined;

    return (
        <div className="space-y-6">
            <div>
                <Link href="/admin/burst-flags" className="inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground">
                    <ArrowLeft size={14} /> {t('back')}
                </Link>
                <div className="mt-2 flex flex-wrap items-center gap-3">
                    <h1 className="text-lg font-semibold">{flag.username}</h1>
                    <span className="text-xs px-2 py-0.5 rounded bg-muted">{t(flag.status)}</span>
                    <span className="text-sm text-muted-foreground">
                        {t('score')}: <span className="font-medium text-foreground tabular-nums">{formatScore(flag.score)}</span>
                    </span>
                    <span className="text-sm text-muted-foreground">{fmt(flag.window_start)} – {fmt(flag.window_end)}</span>
                </div>
                {flag.decision_note && (
                    <p className="mt-1 text-sm text-muted-foreground">{t('decisionNote')}: {flag.decision_note}</p>
                )}
            </div>

            <section className="rounded-md border p-4">
                <h2 className="mb-2 text-sm font-semibold">{t('signalsTitle')}</h2>
                <dl className="grid grid-cols-2 gap-2 md:grid-cols-3">
                    {signalRows(flag.signals, t).map(row => (
                        <div key={row.key}>
                            <dt className="text-xs text-muted-foreground">{row.label}</dt>
                            <dd className="text-sm font-medium tabular-nums">{row.value}</dd>
                        </div>
                    ))}
                </dl>
            </section>

            <section className="rounded-md border p-4">
                <h2 className="mb-2 text-sm font-semibold">{t('submissions')}</h2>
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('colProblem')}</TableHead>
                            <TableHead>{t('colTime')}</TableHead>
                            <TableHead>{t('colVerdict')}</TableHead>
                            <TableHead>{t('colLanguage')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {flag.submissions.map(s => (
                            <TableRow key={s.id}>
                                <TableCell>
                                    <Link href={`/submission/${s.id}`} className="text-accent hover:underline">
                                        {s.problem}
                                    </Link>
                                    <span className="ml-2 text-muted-foreground">{s.problem_name}</span>
                                    {s.source && (
                                        <details className="mt-1">
                                            <summary className="cursor-pointer text-xs text-muted-foreground">{t('source')}</summary>
                                            <pre className="mt-1 max-h-80 overflow-auto rounded bg-muted p-2 text-xs">{s.source}</pre>
                                        </details>
                                    )}
                                </TableCell>
                                <TableCell className="whitespace-nowrap text-muted-foreground">{fmt(s.time)}</TableCell>
                                <TableCell>{s.verdict || '-'}</TableCell>
                                <TableCell>{s.language || '-'}</TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </section>

            <section className="rounded-md border p-4">
                <h2 className="mb-2 text-sm font-semibold">{t('restrictions')}</h2>
                {flag.restrictions.length === 0 ? (
                    <p className="text-sm text-muted-foreground">{t('noRestrictions')}</p>
                ) : (
                    <ul className="space-y-1 text-sm">
                        {flag.restrictions.map(r => (
                            <li key={r.id} className="flex flex-wrap gap-2">
                                <span className="font-medium">{tr(`kinds.${r.kind}`)}</span>
                                <span>{r.reason}</span>
                                <span className="text-muted-foreground">
                                    {r.ends_at ? fmt(r.ends_at) : t('forever')}
                                </span>
                                <span className="text-muted-foreground">{r.active ? t('active') : t('ended')}</span>
                            </li>
                        ))}
                    </ul>
                )}
            </section>

            {flag.status === 'open' && (
                <section className="space-y-4 rounded-md border p-4">
                    <h2 className="text-sm font-semibold">{t('actions')}</h2>

                    <div className="flex flex-wrap items-end gap-2">
                        <label className="text-sm">
                            <span className="mb-1 block text-xs text-muted-foreground">{t('dismissNote')}</span>
                            <Input value={note} onChange={(e) => setNote(e.target.value)} placeholder={t('dismissNotePlaceholder')} />
                        </label>
                        <Button variant="outline" onClick={() => dismiss.mutate()} loading={dismiss.isPending} disabled={!note.trim()}>
                            {t('dismiss')}
                        </Button>
                    </div>

                    <details className="rounded-md border p-3">
                        <summary className="cursor-pointer text-sm font-medium">{t('restrict')}</summary>
                        <div className="mt-3">
                            <RestrictionsSection
                                userId={flag.user_id}
                                source={`burst_flag:${flag.id}`}
                                onCreated={() => actioned.mutate()}
                            />
                        </div>
                    </details>

                    <div className="flex flex-wrap gap-2">
                        <Button
                            variant="outline"
                            onClick={async () => {
                                if (await confirm(t('archiveConfirm'), { variant: 'danger' })) archive.mutate();
                            }}
                            loading={archive.isPending}
                        >
                            <Archive size={14} /> {t('archive')}
                        </Button>
                    </div>
                </section>
            )}

            <section className="space-y-3 rounded-md border p-4">
                <h2 className="flex items-center gap-2 text-sm font-semibold">
                    <Eye size={14} /> {t('reference')}
                </h2>
                <ReferenceCheck
                    flag={flag}
                    report={report}
                    unselected={unselected}
                    onToggle={(pid) => setUnselected(prev => {
                        const next = new Set(prev);
                        if (next.has(pid)) next.delete(pid); else next.add(pid);
                        return next;
                    })}
                    noLLM={noLLM}
                    errorText={reportError}
                    canRun={flag.status === 'open'}
                    onRun={(problemIds) => reference.mutate(problemIds)}
                    running={reference.isPending || flag.reference_status === 'running'}
                />
            </section>
        </div>
    );
}

function ReferenceCheck({ flag, report, unselected, onToggle, noLLM, errorText, canRun, onRun, running }: {
    flag: BurstFlagDetail;
    report: BurstReferenceReport[];
    unselected: Set<number>;
    onToggle: (problemId: number) => void;
    noLLM: boolean;
    errorText?: string;
    canRun: boolean;
    onRun: (problemIds: number[]) => void;
    running: boolean;
}) {
    const t = useTranslations('Admin.burst');
    const problems: number[] = [];
    for (const entry of flag.reference_plan) {
        if (!problems.includes(entry.problem_id)) problems.push(entry.problem_id);
    }
    const selected = problems.filter(id => !unselected.has(id));
    const selectedEntries = flag.reference_plan.filter(e => selected.includes(e.problem_id));
    const cached = selectedEntries.filter(e => e.cached).length;
    const calls = selectedEntries.filter(e => !e.cached).length * 2;

    if (noLLM && canRun) {
        return (
            <p className="flex items-center gap-2 text-sm text-muted-foreground">
                <ShieldAlert size={14} /> {t('referenceNoLLM')}
            </p>
        );
    }

    return (
        <>
            {flag.reference_status === 'failed' && (
                <p className="flex items-center gap-2 text-sm text-destructive">
                    <ShieldAlert size={14} /> {errorText || t('referenceFailed')}
                </p>
            )}
            {canRun && (problems.length === 0 ? (
                <p className="text-sm text-muted-foreground">{t('referenceNoProblems')}</p>
            ) : (
                <>
                    <ul className="space-y-1 text-sm">
                        {problems.map(pid => {
                            const entry = flag.reference_plan.find(e => e.problem_id === pid)!;
                            return (
                                <li key={pid} className="flex items-center gap-2">
                                    <input
                                        type="checkbox"
                                        checked={!unselected.has(pid)}
                                        onChange={() => onToggle(pid)}
                                        aria-label={entry.problem}
                                    />
                                    <span className="font-mono">{entry.problem}</span>
                                    <span className="text-muted-foreground">{entry.name}</span>
                                    <span className="text-xs text-muted-foreground">
                                        {entry.cached ? t('cached') : t('uncached')}
                                    </span>
                                </li>
                            );
                        })}
                    </ul>
                    <p className="text-sm text-muted-foreground">
                        {t('referenceCached', { cached, total: selectedEntries.length })} {t('referenceCalls', { calls })}
                    </p>
                    <Button
                        size="sm"
                        disabled={running || selected.length === 0}
                        loading={running}
                        onClick={() => onRun(selected)}
                    >
                        {running ? t('referenceRunning') : t('reference')}
                    </Button>
                </>
            ))}

            {report.length > 0 && (
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('colProblem')}</TableHead>
                            <TableHead>{t('colLanguage')}</TableHead>
                            <TableHead>{t('generated')}</TableHead>
                            <TableHead>{t('adminRef')}</TableHead>
                            <TableHead>{t('matched')}</TableHead>
                            <TableHead>{t('report')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {report.map((r, i) => (
                            <TableRow key={`${r.problem}-${r.language}-${i}`}>
                                <TableCell className="font-mono">{r.problem}</TableCell>
                                <TableCell>{r.language}</TableCell>
                                <TableCell className="tabular-nums">{r.generated}</TableCell>
                                <TableCell className="tabular-nums">{r.admin}</TableCell>
                                <TableCell className="tabular-nums">{r.match_pct}%</TableCell>
                                <TableCell className="text-muted-foreground">
                                    {r.report_path ? (
                                        <a
                                            className="text-accent hover:underline"
                                            href={adminBurstApi.reportUrl(flag.id, r.report_path)}
                                            target="_blank"
                                            rel="noopener noreferrer"
                                        >
                                            {t('openReport')}
                                        </a>
                                    ) : '-'}
                                    {r.note && <span className="mt-1 block text-xs">{r.note}</span>}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </>
    );
}