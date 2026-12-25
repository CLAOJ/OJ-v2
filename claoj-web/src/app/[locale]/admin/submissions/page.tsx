'use client';

import { useEffect, useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { adminSubmissionApi, adminErrorMessage } from '@/lib/adminApi';
import { ConfirmDialog } from '@/components/ui/ConfirmDialog';
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { Badge } from '@/components/ui/Badge';
import { Skeleton } from '@/components/ui/Skeleton';
import { Link } from '@/navigation';
import { adminHref } from '@/lib/adminLinks';
import { toast } from 'sonner';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { useListParams } from '@/hooks/useListParams';
import { useDebounce } from '@/hooks/useDebounce';
import {
    BrainCircuit,
    User,
    Hash,
    RefreshCw,
    StopCircle,
    Trash2,
    Calculator,
    AlertTriangle
} from 'lucide-react';
import { getStatusVariant, cn } from '@/lib/utils';
import { formatMemoryMb } from '@/lib/submissionDetail';
import { VERDICT_CODES } from '@/lib/submissionStatus';
import { apiErrorMessage } from '@/lib/api';

const FILTER_KEYS = ['user', 'problem', 'result', 'status', 'language'] as const;
const PAGE_SIZE = 50;
const STATUS_CODES = ['QU', 'P', 'G'];

export default function AdminSubmissionPage() {
    const t = useTranslations('Admin');
    const tSub = useTranslations('Submissions');
    const confirm = useConfirm();
    const [showBatchModal, setShowBatchModal] = useState(false);
    const [batchPreview, setBatchPreview] = useState<{ count: number; message: string } | null>(null);
    const [isExecutingBatch, setIsExecutingBatch] = useState(false);
    const [deleteTarget, setDeleteTarget] = useState<number | null>(null);
    const [selected, setSelected] = useState<number[]>([]);
    const [showBulkDelete, setShowBulkDelete] = useState(false);
    const queryClient = useQueryClient();

    const { page, filters, setFilters, setPage, reset } = useListParams(FILTER_KEYS);
    const debounced = useDebounce(filters, 300);

    const { data, isLoading, refetch } = useQuery({
        queryKey: ['admin-submissions', page, debounced],
        queryFn: async () => (await adminSubmissionApi.list(page, PAGE_SIZE, debounced)).data,
    });
    const userFilter = filters.user ?? '';
    const problemFilter = filters.problem ?? '';
    const langFilter = filters.language ?? '';

    const rejudgeMutation = useMutation({
        mutationFn: (id: number) => adminSubmissionApi.rejudge(id),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-submissions'] });
        },
        onError: (err) => toast.error(adminErrorMessage(err, t('submissions.rejudgeError'))),
    });

    const abortMutation = useMutation({
        mutationFn: (id: number) => adminSubmissionApi.abort(id),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-submissions'] });
        },
        onError: (err) => toast.error(adminErrorMessage(err, t('submissions.abortError'))),
    });

    const deleteMutation = useMutation({
        mutationFn: (id: number) => adminSubmissionApi.delete(id),
        onSuccess: () => {
            toast.success(t('submissions.deleteSuccess'));
            queryClient.invalidateQueries({ queryKey: ['admin-submissions'] });
        },
        onError: (err) => toast.error(adminErrorMessage(err, t('submissions.deleteError'))),
        onSettled: () => setDeleteTarget(null),
    });

    const rescoreMutation = useMutation({
        mutationFn: (id: number) => adminSubmissionApi.rescore(id),
        onSuccess: () => {
            toast.success(t('submissions.rescoreSuccess'));
            queryClient.invalidateQueries({ queryKey: ['admin-submissions'] });
        },
        onError: (err) => toast.error(apiErrorMessage(err, t('submissions.rescoreError'))),
    });

    // Recomputes scores from stored per-case results (e.g. after changing
    // point values) without sending anything back to the judges.
    const rescoreAllMutation = useMutation({
        mutationFn: (code: string) => adminSubmissionApi.rescoreAll(code),
        onSuccess: (res) => {
            toast.success(t('submissions.rescoreAllSuccess', { count: res.data.rescored, total: res.data.total }));
            queryClient.invalidateQueries({ queryKey: ['admin-submissions'] });
        },
        onError: (err) => toast.error(apiErrorMessage(err, t('submissions.rescoreError'))),
    });

    const submissions = data?.data || [];

    // A filtered or paged list invalidates the previous selection.
    useEffect(() => {
        setSelected([]);
    }, [page, debounced]);

    const bulkDeleteMutation = useMutation({
        mutationFn: (ids: number[]) => adminSubmissionApi.bulkDelete(ids),
        onSuccess: (res) => {
            toast.success(t('submissions.bulkDeleteSuccess', { count: res.data.deleted }));
            setSelected([]);
            setShowBulkDelete(false);
            queryClient.invalidateQueries({ queryKey: ['admin-submissions'] });
        },
        onError: (err) => toast.error(adminErrorMessage(err, t('submissions.bulkDeleteError'))),
    });

    const deletable = submissions.filter(s => !STATUS_CODES.includes(s.status));
    const allSelected = deletable.length > 0 && selected.length === deletable.length;
    const toggleSelected = (id: number) =>
        setSelected(ids => (ids.includes(id) ? ids.filter(x => x !== id) : [...ids, id]));

    const results = VERDICT_CODES;
    const statuses = ['QU', 'P', 'G', 'D', 'IE', 'CE', 'AB', 'SB'];

    // Batch rejudge preview
    const handleBatchPreview = async () => {
        setIsExecutingBatch(false);
        const batch: Record<string, string> = {};

        // For text-based filters (username, problem code), we need to resolve to IDs first
        // For now, pass them as string filters and let backend handle resolution
        if (userFilter) batch.username = userFilter;
        if (problemFilter) batch.problem_code = problemFilter;
        if (filters.result) batch.result = filters.result;
        if (filters.status) batch.status = filters.status;
        if (langFilter) batch.language = langFilter;

        try {
            const res = await adminSubmissionApi.batchRejudge({
                filters: batch,
                dry_run: true
            });
            setBatchPreview({ count: res.data.count, message: res.data.message });
        } catch (err) {
            setBatchPreview({ count: 0, message: adminErrorMessage(err, t('submissions.previewError')) });
        }
    };

    // Execute batch rejudge
    const handleBatchExecute = async () => {
        if (!batchPreview || batchPreview.count === 0) return;
        if (!(await confirm(t('submissions.batchRejudgeConfirm', { count: batchPreview.count })))) return;

        setIsExecutingBatch(true);
        const batch: Record<string, string> = {};
        if (userFilter) batch.username = userFilter;
        if (problemFilter) batch.problem_code = problemFilter;
        if (filters.result) batch.result = filters.result;
        if (filters.status) batch.status = filters.status;
        if (langFilter) batch.language = langFilter;

        try {
            await adminSubmissionApi.batchRejudge({
                filters: batch,
                dry_run: false
            });
            alert(t('submissions.batchRejudgeSuccess', { count: batchPreview.count }));
            setShowBatchModal(false);
            setBatchPreview(null);
            refetch();
        } catch (err) {
            alert(`${t('submissions.errorPrefix')}${adminErrorMessage(err, t('submissions.batchRejudgeError'))}`);
        } finally {
            setIsExecutingBatch(false);
        }
    };

    return (
        <div className="space-y-6">
            <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
                <div>
                    <h1 className="text-3xl font-semibold flex items-center gap-3">
                        <BrainCircuit className="text-primary" size={32} />
                        {t('submissions.title')}
                    </h1>
                    <p className="text-muted-foreground mt-1">{t('submissions.subtitle')}</p>
                </div>

                <div className="flex flex-wrap items-center gap-2">
                    <button
                        onClick={async () => {
                            if (await confirm(t('submissions.rescoreAllConfirm', { problem: problemFilter }))) {
                                rescoreAllMutation.mutate(problemFilter);
                            }
                        }}
                        disabled={!problemFilter || rescoreAllMutation.isPending}
                        title={problemFilter ? undefined : t('submissions.rescoreAllHint')}
                        className="px-4 py-2 rounded-xl border bg-card hover:bg-muted transition-colors text-sm font-medium flex items-center gap-2 disabled:opacity-50"
                    >
                        <Calculator size={18} /> {t('submissions.rescoreAllButton')}
                    </button>
                    <button
                        onClick={() => setShowBatchModal(true)}
                        className="px-4 py-2 rounded-xl bg-primary/10 text-primary hover:bg-primary/20 transition-colors text-sm font-medium flex items-center gap-2"
                    >
                        <RefreshCw size={18} /> {t('submissions.batchRejudgeButton')}
                    </button>
                    <button
                        onClick={() => setShowBulkDelete(true)}
                        disabled={selected.length === 0}
                        className="px-4 py-2 rounded-xl bg-destructive/10 text-destructive hover:bg-destructive/20 transition-colors text-sm font-medium flex items-center gap-2 disabled:opacity-50"
                    >
                        <Trash2 size={18} /> {t('submissions.bulkDeleteButton', { count: selected.length })}
                    </button>
                    <button
                        onClick={() => reset()}
                        className="px-3 py-2 rounded-xl bg-muted/50 hover:bg-muted transition-colors text-sm font-medium flex items-center gap-2"
                    >
                        <RefreshCw size={16} /> {t('submissions.resetFiltersButton')}
                    </button>
                </div>
            </div>

            {/* Batch Rejudge Modal */}
            <Dialog
                open={showBatchModal}
                onOpenChange={(open) => {
                    if (!open) {
                        setShowBatchModal(false);
                        setBatchPreview(null);
                    }
                }}
                className="max-w-md"
            >
                <DialogHeader>
                    <DialogTitle className="flex items-center gap-2">
                        <RefreshCw className={cn(isExecutingBatch ? 'animate-spin' : '')} size={24} />
                        {t('submissions.batchRejudgeButton')}
                    </DialogTitle>
                    <DialogClose ariaLabel={t('common.close')} />
                </DialogHeader>

                <DialogContent className="space-y-4">
                    <p className="text-muted-foreground text-sm">
                        {t('submissions.batchRejudgeDesc')}
                    </p>

                    {batchPreview && (
                        <div className={cn(
                            "p-4 rounded-xl flex items-center gap-3",
                            batchPreview.count > 0 ? "bg-warning/10 text-warning" : "bg-muted"
                        )}>
                            <AlertTriangle size={20} />
                            <div>
                                <div className="font-medium">{t('submissions.countSubmissions', { count: batchPreview.count })}</div>
                                <div className="text-sm opacity-75">{batchPreview.message}</div>
                            </div>
                        </div>
                    )}
                </DialogContent>

                <DialogFooter>
                    <button
                        type="button"
                        onClick={handleBatchPreview}
                        disabled={isExecutingBatch}
                        className="px-4 py-2 max-sm:min-h-10 rounded-xl bg-primary text-primary-foreground font-medium disabled:opacity-50 sm:flex-1"
                    >
                        {batchPreview ? t('submissions.refreshPreviewButton') : t('submissions.previewButton')}
                    </button>
                    {batchPreview && batchPreview.count > 0 && (
                        <button
                            type="button"
                            onClick={handleBatchExecute}
                            disabled={isExecutingBatch}
                            className="px-4 py-2 max-sm:min-h-10 rounded-xl bg-destructive text-destructive-foreground font-medium disabled:opacity-50 sm:flex-1"
                        >
                            {isExecutingBatch ? t('submissions.executingButton') : t('submissions.executeButton')}
                        </button>
                    )}
                    <button
                        type="button"
                        onClick={() => {
                            setShowBatchModal(false);
                            setBatchPreview(null);
                        }}
                        className="px-4 py-2 max-sm:min-h-10 rounded-xl bg-muted font-medium"
                    >
                        {t('common.cancel')}
                    </button>
                </DialogFooter>
            </Dialog>

            {/* Filters */}
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5 gap-4 p-6 rounded-md bg-card border">
                <div className="space-y-2">
                    <label htmlFor="admin-sub-user" className="text-xs font-medium text-muted-foreground ml-1">{t('submissions.usernameLabel')}</label>
                    <div className="relative">
                        <User className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={16} />
                        <input
                            id="admin-sub-user"
                            type="text"
                            placeholder={t('submissions.searchUserPlaceholder')}
                            aria-label={t('submissions.searchUserPlaceholder')}
                            className="w-full h-10 pl-10 rounded-xl bg-muted/30 border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                            value={userFilter}
                            onChange={(e) => setFilters({ user: e.target.value })}
                        />
                    </div>
                </div>

                <div className="space-y-2">
                    <label htmlFor="admin-sub-problem" className="text-xs font-medium text-muted-foreground ml-1">{t('submissions.problemCodeLabel')}</label>
                    <div className="relative">
                        <Hash className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={16} />
                        <input
                            id="admin-sub-problem"
                            type="text"
                            placeholder={t('submissions.problemCodePlaceholder')}
                            className="w-full h-10 pl-10 rounded-xl bg-muted/30 border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                            value={problemFilter}
                            onChange={(e) => setFilters({ problem: e.target.value })}
                        />
                    </div>
                </div>

                <div className="space-y-2">
                    <label htmlFor="admin-sub-status" className="text-xs font-medium text-muted-foreground ml-1">{t('submissions.statusLabel')}</label>
                    <select
                        id="admin-sub-status"
                        className="w-full h-10 px-3 rounded-xl bg-muted/30 border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                        value={filters.status ?? ''}
                        onChange={(e) => setFilters({ status: e.target.value })}
                    >
                        <option value="">{t('submissions.allStatusesOption')}</option>
                        {statuses.map(s => <option key={s} value={s}>{s}</option>)}
                    </select>
                </div>

                <div className="space-y-2">
                    <label htmlFor="admin-sub-result" className="text-xs font-medium text-muted-foreground ml-1">{t('submissions.resultLabel')}</label>
                    <select
                        id="admin-sub-result"
                        className="w-full h-10 px-3 rounded-xl bg-muted/30 border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                        value={filters.result ?? ''}
                        onChange={(e) => setFilters({ result: e.target.value })}
                    >
                        <option value="">{t('submissions.allResultsOption')}</option>
                        {results.map(r => <option key={r} value={r}>{r}</option>)}
                    </select>
                </div>

                <div className="space-y-2">
                    <label htmlFor="admin-sub-language" className="text-xs font-medium text-muted-foreground ml-1">{t('submissions.languageLabel')}</label>
                    <input
                        id="admin-sub-language"
                        type="text"
                        placeholder={t('submissions.languageFilterPlaceholder')}
                        className="w-full h-10 px-3 rounded-xl bg-muted/30 border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                        value={langFilter}
                        onChange={(e) => setFilters({ language: e.target.value })}
                    />
                </div>
            </div>

            {/* Submission Table */}
            <div className="bg-card rounded-md border overflow-hidden">
                <div className="overflow-x-auto">
                    <table className="w-full text-left text-sm tabular-nums">
                        <thead>
                            <tr className="bg-muted/30 border-b">
                                <th className="px-3 py-2 w-10">
                                    <label className="flex min-h-10 items-center justify-center sm:min-h-0">
                                        <input
                                            type="checkbox"
                                            aria-label={t('submissions.selectAll')}
                                            checked={allSelected}
                                            disabled={deletable.length === 0}
                                            onChange={(e) => setSelected(e.target.checked ? deletable.map(s => s.id) : [])}
                                        />
                                    </label>
                                </th>
                                <th className="px-3 py-2 text-xs font-medium text-muted-foreground w-20">{t('submissions.colId')}</th>
                                <th className="px-3 py-2 text-xs font-medium text-muted-foreground w-40">{t('submissions.colUser')}</th>
                                <th className="px-3 py-2 text-xs font-medium text-muted-foreground">{t('submissions.colProblem')}</th>
                                <th className="px-3 py-2 text-xs font-medium text-muted-foreground">{t('submissions.languageLabel')}</th>
                                <th className="px-3 py-2 text-xs font-medium text-muted-foreground text-center w-32">{t('submissions.colStatus')}</th>
                                <th className="px-3 py-2 text-xs font-medium text-muted-foreground text-center">{t('submissions.colScore')}</th>
                                <th className="px-3 py-2 text-xs font-medium text-muted-foreground text-center w-24">{t('submissions.colTime')}</th>
                                <th className="px-3 py-2 text-xs font-medium text-muted-foreground text-center w-24">{t('submissions.colMemory')}</th>
                                <th className="px-3 py-2 text-xs font-medium text-muted-foreground text-right md:sticky md:right-0 bg-card-muted border-l">{t('common.actions')}</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-muted/50">
                            {isLoading ? (
                                Array.from({ length: 15 }).map((_, i) => (
                                    <tr key={i}>
                                        <td colSpan={10} className="px-3 py-2"><Skeleton className="h-5 w-full rounded" /></td>
                                    </tr>
                                ))
                            ) : (
                                submissions.map((s) => (
                                    <tr key={s.id} className="group h-10 hover:bg-muted/40 transition-colors">
                                        <td className="px-3 py-2">
                                            <label className="flex min-h-10 items-center justify-center sm:min-h-0">
                                                <input
                                                    type="checkbox"
                                                    aria-label={t('submissions.selectRow', { id: s.id })}
                                                    checked={selected.includes(s.id)}
                                                    disabled={STATUS_CODES.includes(s.status)}
                                                    onChange={() => toggleSelected(s.id)}
                                                />
                                            </label>
                                        </td>
                                        <td className="px-3 py-2 font-mono text-xs text-muted-foreground">
                                            <Link href={`/admin/submissions/${s.id}`} className="hover:text-primary hover:underline outline-none">#{s.id}</Link>
                                        </td>
                                        <td className="px-3 py-2">
                                            <Link href={adminHref.user(s.user)} className="font-medium whitespace-nowrap hover:text-primary hover:underline underline-offset-4">{s.user}</Link>
                                        </td>
                                        <td className="px-3 py-2">
                                            <Link href={adminHref.problem(s.problem)} className="block max-w-[12rem] sm:max-w-[16rem] xl:max-w-[22rem] truncate hover:text-primary hover:underline underline-offset-4" title={s.problem_name || s.problem}>
                                                <span className="font-mono text-xs text-muted-foreground">{s.problem}</span> {s.problem_name}
                                            </Link>
                                        </td>
                                        <td className="px-3 py-2 font-mono text-xs">{s.language}</td>
                                        <td className="px-3 py-2 text-center">
                                            <Badge variant={getStatusVariant(s.result || s.status)} className="min-w-10 justify-center px-1.5 py-0.5 rounded text-xs font-semibold">
                                                {s.status === 'SB' ? tSub('status.SB') : s.result || s.status}
                                            </Badge>
                                        </td>
                                        <td className="px-3 py-2 text-center">
                                            {s.score !== null ? +s.score.toFixed(2) : '-'}
                                        </td>
                                        <td className="px-3 py-2 text-center">
                                            {s.time !== null ? (
                                                <span className="text-xs font-mono">{(s.time * 1000).toFixed(0)}ms</span>
                                            ) : (
                                                <span className="text-xs text-muted-foreground">-</span>
                                            )}
                                        </td>
                                        <td className="px-3 py-2 text-center text-xs font-mono">
                                            {formatMemoryMb(s.memory)}
                                        </td>
                                        <td className="px-3 py-2 text-right md:sticky md:right-0 bg-card border-l group-hover:bg-card-muted-40 transition-colors">
                                            <div className="flex justify-end gap-1 xl:gap-2">
                                                <button
                                                    onClick={async () => {
                                                        if (await confirm(t('submissions.rejudgeConfirm'))) {
                                                            rejudgeMutation.mutate(s.id);
                                                        }
                                                    }}
                                                    aria-label={t('submissions.rejudgeButton')}
                                                    title={t('submissions.rejudgeButton')}
                                                    disabled={rejudgeMutation.isPending}
                                                    className="max-sm:min-h-10 max-sm:min-w-10 justify-center px-2 xl:px-3 py-1.5 rounded-lg bg-primary/10 text-primary hover:bg-primary/20 transition-colors text-xs font-medium flex items-center gap-1"
                                                >
                                                    <RefreshCw size={14} className={rejudgeMutation.isPending && rejudgeMutation.variables === s.id ? 'animate-spin' : ''} />
                                                    <span className="max-xl:hidden">{t('submissions.rejudgeButton')}</span>
                                                </button>
                                                <button
                                                    onClick={async () => {
                                                        if (await confirm(t('submissions.rescoreConfirm'))) {
                                                            rescoreMutation.mutate(s.id);
                                                        }
                                                    }}
                                                    aria-label={t('submissions.rescoreButton')}
                                                    disabled={rescoreMutation.isPending && rescoreMutation.variables === s.id}
                                                    title={t('submissions.rescoreHint')}
                                                    className="max-sm:min-h-10 max-sm:min-w-10 justify-center px-2 xl:px-3 py-1.5 rounded-lg border hover:bg-muted transition-colors text-xs font-medium flex items-center gap-1 disabled:opacity-50"
                                                >
                                                    <Calculator size={14} />
                                                    <span className="max-xl:hidden">{t('submissions.rescoreButton')}</span>
                                                </button>
                                                {(s.status === 'QU' || s.status === 'P' || s.status === 'G') && (
                                                    <button
                                                        onClick={async () => {
                                                            if (await confirm(t('submissions.abortConfirm'))) {
                                                                abortMutation.mutate(s.id);
                                                            }
                                                        }}
                                                        aria-label={t('submissions.abortButton')}
                                                        title={t('submissions.abortButton')}
                                                        disabled={abortMutation.isPending}
                                                        className="max-sm:min-h-10 max-sm:min-w-10 justify-center px-2 xl:px-3 py-1.5 rounded-lg bg-destructive/10 text-destructive hover:bg-destructive/20 transition-colors text-xs font-medium flex items-center gap-1"
                                                    >
                                                        <StopCircle size={14} className={abortMutation.isPending ? 'animate-spin' : ''} />
                                                        <span className="max-xl:hidden">{t('submissions.abortButton')}</span>
                                                    </button>
                                                )}
                                                <button
                                                    onClick={() => setDeleteTarget(s.id)}
                                                    aria-label={t('submissions.deleteButton')}
                                                    title={t('submissions.deleteButton')}
                                                    disabled={deleteMutation.isPending || STATUS_CODES.includes(s.status)}
                                                    className="max-sm:min-h-10 max-sm:min-w-10 justify-center px-2 xl:px-3 py-1.5 rounded-lg bg-destructive/10 text-destructive hover:bg-destructive/20 transition-colors text-xs font-medium flex items-center gap-1"
                                                >
                                                    <Trash2 size={14} />
                                                    <span className="max-xl:hidden">{t('submissions.deleteButton')}</span>
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>

            </div>

            <PaginationBar page={page} onPageChange={setPage} total={data?.total} pageSize={50} />

            <ConfirmDialog
                isOpen={deleteTarget !== null}
                onClose={() => setDeleteTarget(null)}
                onConfirm={() => deleteTarget !== null && deleteMutation.mutate(deleteTarget)}
                title={t('submissions.deleteTitle')}
                description={t('submissions.deleteConfirm')}
                confirmText={t('common.delete')}
                cancelText={t('common.cancel')}
                isLoading={deleteMutation.isPending}
            />

            <ConfirmDialog
                isOpen={showBulkDelete}
                onClose={() => setShowBulkDelete(false)}
                onConfirm={() => bulkDeleteMutation.mutate(selected)}
                title={t('submissions.bulkDeleteTitle')}
                description={t('submissions.bulkDeleteConfirm', { count: selected.length })}
                confirmText={t('common.delete')}
                cancelText={t('common.cancel')}
                isLoading={bulkDeleteMutation.isPending}
            />
        </div>
    );
}
