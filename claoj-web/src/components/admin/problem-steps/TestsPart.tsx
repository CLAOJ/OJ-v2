'use client';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { adminProblemDataApi, adminProblemApi, type JudgeSync } from '@/lib/adminApi';
import { AlertTriangle, Database, Upload, Trash2, FileText, Check, Loader2, Eye, Download, ArrowUpDown } from 'lucide-react';
import { useState, useCallback } from 'react';
import { toast } from 'sonner';
import { apiErrorMessage } from '@/lib/apiError';
import { cn, formatTestPts } from '@/lib/utils';
import { numbersOf, onlyTests, toBlocks } from '@/lib/testOrder';
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { DropZone, FilesTab, ConfigTab, ReorderTests } from '@/components/admin/problem-data';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useGuardedClose } from '@/hooks/useGuardedClose';
import { problemChanged } from '@/components/admin/problem-steps/useProblemSolutions';
import type { AdminProblemDetail } from '@/types';
import { Fold, PartHead } from './Fold';

interface TestCaseWithContent {
    id: number;
    order: number;
    input_file: string;
    output_file: string;
    type?: 'C' | 'S' | 'E'; // S/E open and close a subtask (batch)
    points?: number | null;
    input_data?: string;
    output_data?: string;
}

interface ProblemData {
    /** Why the judges do not have these tests; empty when they do. */
    judge_error?: string;
    test_cases: TestCaseWithContent[];
    checker?: string;
    has_custom_checker?: boolean;
    grader?: string;
    has_custom_grader?: boolean;
    feedback?: string;
    has_generator_yml?: boolean;
    has_init_yml?: boolean;
}

interface NewTestCase {
    input: string;
    output: string;
}

/** What the problem is judged on. Every change here is stored at once. */
export function TestsPart({ problem, canManageByHand }: { problem: AdminProblemDetail; canManageByHand: boolean }) {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const code = problem.code;
    const queryClient = useQueryClient();

    const [selectedTestCase, setSelectedTestCase] = useState<TestCaseWithContent | null>(null);
    // data is the admin's draft: null until they type, so Save stays off and the
    // textarea shows the fetched content.
    const [viewingContent, setViewingContent] = useState<{ type: 'input' | 'output'; data: string | null } | null>(null);
    const [uploadMode, setUploadMode] = useState<'single' | 'batch'>('batch');
    const [reordering, setReordering] = useState(false);
    const [newTestCase, setNewTestCase] = useState<NewTestCase>({ input: '', output: '' });

    const { data: problemData, isLoading: isLoadingData, refetch } = useQuery<ProblemData>({
        queryKey: ['problem-data', code],
        queryFn: async () => {
            const res = await adminProblemDataApi.detail(code);
            return res.data;
        }
    });

    // The change itself is saved even when the judges could not be given it, so the
    // answer of every change says whether they have it. null: nothing changed here yet.
    const [syncError, setSyncError] = useState<string | null>(null);
    const synced = (res: { data?: JudgeSync }) => {
        // Whether the problem has tests, and whether its sample code is out of date.
        problemChanged(queryClient, code);
        const ok = res.data?.judge_synced !== false;
        setSyncError(ok ? '' : res.data?.judge_sync_error || t('problemData.syncUnknown'));
        if (!ok) toast.error(t('problemData.syncFailedToast'));
        return ok;
    };

    const deleteMutation = useMutation({
        mutationFn: (testCaseId: number) =>
            adminProblemDataApi.deleteTestCase(code, testCaseId),
        onSuccess: (res) => {
            synced(res);
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('problemData.deleteCaseFailed'))),
    });

    const deleteAllMutation = useMutation({
        mutationFn: () => adminProblemDataApi.deleteAllTestCases(code),
        onSuccess: (res) => {
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            if (synced(res)) toast.success(t('problemData.deleteAllSucceeded', { count: res.data.deleted }));
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('problemData.deleteAllFailed')))
    });

    const downloadMutation = useMutation({
        mutationFn: () => adminProblemDataApi.downloadAll(code),
        onSuccess: (res) => {
            const url = URL.createObjectURL(res.data);
            const a = document.createElement('a');
            a.href = url;
            a.download = `${code}.zip`;
            a.click();
            URL.revokeObjectURL(url);
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('problemData.downloadFailed')))
    });

    const resyncMutation = useMutation({
        mutationFn: () => adminProblemDataApi.sync(code),
        onSuccess: (res) => {
            if (synced(res)) toast.success(t('problemData.syncSucceeded'));
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('problemData.syncAgainFailed'))),
    });

    const uploadMutation = useMutation({
        mutationFn: (formData: FormData) =>
            adminProblemDataApi.upload(code, formData, (p) =>
                toast.loading(`${t('problemData.uploading')} ${p}%`, { id: 'testdata-upload' })),
        onSettled: () => toast.dismiss('testdata-upload'),
        onSuccess: (res) => {
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            setNewTestCase({ input: '', output: '' });
            if (synced(res)) toast.success(t('problemData.uploadSucceeded'));
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('problemData.uploadFailed')))
    });

    const updateTestCaseMutation = useMutation({
        mutationFn: ({ testCaseId, data }: { testCaseId: number; data: { input_data?: string; output_data?: string } }) =>
            adminProblemDataApi.updateTestCase(code, testCaseId, data),
        onSuccess: (res) => {
            synced(res);
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            queryClient.invalidateQueries({ queryKey: ['test-case-content', code] });
            setViewingContent(null);
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('problemData.saveFailed')))
    });

    const byHandMutation = useMutation({
        mutationFn: (is_manually_managed: boolean) => adminProblemApi.update(code, { is_manually_managed }),
        onSettled: () => queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', code] }),
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('problemForm.notSaved'))),
    });

    const reorderMutation = useMutation({
        mutationFn: (order: { id: number; order: number }[]) => adminProblemDataApi.reorder(code, { test_cases: order }),
        onSuccess: async (res) => {
            // The old order must not show again for a moment.
            await queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            setReordering(false);
            if (synced(res)) toast.success(t('problemData.reorder.saved'));
        },
    });
    const reorderError = () => {
        if (!reorderMutation.error) return undefined;
        const refusal = (reorderMutation.error as { response?: { data?: { code?: string } } }).response?.data?.code;
        return refusal === 'dependency_order' || refusal === 'tests_changed' || refusal === 'subtask_order'
            ? t(`problemData.reorder.${refusal}`)
            : apiErrorMessage(reorderMutation.error, t('problemData.reorder.failed'));
    };

    const { data: selectedTestCaseContent } = useQuery({
        queryKey: ['test-case-content', code, selectedTestCase?.id],
        queryFn: async () => {
            if (!selectedTestCase) return null;
            const res = await adminProblemDataApi.getTestCaseContent(code, selectedTestCase.id);
            return res.data;
        },
        enabled: !!selectedTestCase && !!viewingContent
    });

    // Without tests nobody can submit: for a public problem that is worth a question of its own.
    const locks = problem.is_public && !problem.is_manually_managed;
    const handleDelete = useCallback(async (testCaseId: number, subtask?: number) => {
        const left = onlyTests(problemData?.test_cases ?? []).length - (subtask ?? 1);
        const question = locks && left <= 0 ? t('problemSteps.lastTest') : subtask !== undefined ? t('problemData.deleteSubtaskConfirm', { count: subtask }) : t('problemData.deleteConfirm');
        if (await confirm(question, { variant: 'danger' })) {
            deleteMutation.mutate(testCaseId);
        }
    }, [confirm, deleteMutation, locks, problemData?.test_cases, t]);

    const handleDeleteAll = useCallback(async () => {
        const count = onlyTests(problemData?.test_cases ?? []).length;
        if (await confirm(t('problemData.deleteAllConfirm', { count }) + (locks ? ` ${t('problemSteps.lastTest')}` : ''), { variant: 'danger' })) {
            deleteAllMutation.mutate();
        }
    }, [confirm, deleteAllMutation, locks, problemData?.test_cases, t]);

    const handleSingleUpload = useCallback(() => {
        if (!newTestCase.input && !newTestCase.output) {
            toast.error(t('problemData.bothEmpty'));
            return;
        }

        const formData = new FormData();
        formData.append('input', newTestCase.input);
        formData.append('output', newTestCase.output);
        formData.append('type', 'single');

        uploadMutation.mutate(formData);
    }, [newTestCase, uploadMutation, t]);

    const handleBatchUpload = useCallback(async (files: File[], subtaskPoints: string) => {
        // Empty subtask points means replace-all: the existing test cases are deleted.
        if (!subtaskPoints) {
            // Asked anew: somebody else may have added tests since.
            const now = await refetch();
            const count = onlyTests(now.data?.test_cases ?? []).length;
            const nothingToLose = now.isSuccess && !now.data.test_cases?.length && problem.missing?.includes('tests');
            if (!nothingToLose && !(await confirm(t('problemData.batchReplaceConfirm', { code, count }), { variant: 'danger' }))) {
                return;
            }
        }

        const formData = new FormData();
        formData.append('type', 'batch');
        // Set: append the files as one subtask; empty: replace all test cases.
        if (subtaskPoints) formData.append('subtask_points', subtaskPoints);

        for (let i = 0; i < files.length; i++) {
            formData.append(`file_${i}`, files[i]);
        }

        uploadMutation.mutate(formData);
    }, [confirm, code, problem.missing, refetch, t, uploadMutation]);

    const handleSaveTestCaseContent = useCallback((data: string) => {
        if (!selectedTestCase) return;

        updateTestCaseMutation.mutate({
            testCaseId: selectedTestCase.id,
            data: {
                [viewingContent?.type === 'input' ? 'input_data' : 'output_data']: data
            }
        });
    }, [selectedTestCase, viewingContent, updateTestCaseMutation]);

    // The draft exists only after the admin typed, so a typed draft is what
    // Escape/backdrop/Cancel would throw away.
    const guardedCloseEditor = useGuardedClose(
        viewingContent !== null && viewingContent.data !== null,
        () => setViewingContent(null),
    );

    if (isLoadingData) {
        return (
            <div className="flex items-center justify-center py-12">
                <Loader2 size={32} className="animate-spin text-muted-foreground" />
            </div>
        );
    }

    const testCases = problemData?.test_cases || [];
    const numbers = numbersOf(testCases);
    const judgeError = syncError || problemData?.judge_error;

    return (
        <div className="space-y-4">
            <PartHead title={t('problemSteps.parts.tests')} purpose={t('problemSteps.purpose.tests')} />

            {judgeError && (
                <div role="alert" className="flex flex-wrap items-center gap-x-4 gap-y-3 rounded-xl border border-destructive/40 bg-destructive/10 p-4">
                    <AlertTriangle size={20} className="shrink-0 text-destructive" />
                    <div className="min-w-0 flex-1 basis-60 text-sm">
                        <p className="font-medium">{t('problemData.syncFailedTitle')}</p>
                        <p className="text-muted-foreground">{t('problemData.syncFailedBody')}</p>
                        <p className="mt-1 font-mono text-xs [overflow-wrap:anywhere]">{judgeError}</p>
                    </div>
                    <button
                        type="button"
                        onClick={() => resyncMutation.mutate()}
                        disabled={resyncMutation.isPending}
                        className="inline-flex min-h-10 items-center gap-2 rounded-lg border bg-background px-4 text-sm font-medium hover:bg-muted disabled:opacity-50"
                    >
                        {resyncMutation.isPending && <Loader2 size={16} className="animate-spin" />}
                        {t('problemData.syncAgain')}
                    </button>
                </div>
            )}

            {problem.is_manually_managed && <p className="rounded-md border bg-muted/40 px-4 py-2.5 text-sm">{t('problemSteps.byHandNote')}</p>}

            {!(problem.is_manually_managed && testCases.length === 0) && (
                <TestCasesTab
                    reorder={{
                        active: reordering,
                        setActive: (active) => {
                            reorderMutation.reset();
                            setReordering(active);
                            // Another setter may have changed the tests: start from what there is now.
                            if (!active) queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
                        },
                        save: (order) => reorderMutation.mutate(order),
                        saving: reorderMutation.isPending,
                        error: reorderError(),
                    }}
                    uploadMode={uploadMode}
                    setUploadMode={setUploadMode}
                    newTestCase={newTestCase}
                    setNewTestCase={setNewTestCase}
                    testCases={testCases}
                    onSingleUpload={handleSingleUpload}
                    onBatchUpload={handleBatchUpload}
                    onDelete={handleDelete}
                    onDeleteAll={handleDeleteAll}
                    onDownloadAll={() => downloadMutation.mutate()}
                    isDownloading={downloadMutation.isPending}
                    onView={(testCase, type) => {
                        setSelectedTestCase(testCase);
                        setViewingContent({ type, data: null });
                    }}
                    isUploading={uploadMutation.isPending}
                    isDeleting={deleteMutation.isPending || deleteAllMutation.isPending}
                />
            )}

            {/* A suggester does not set the checker. */}
            {!problem.draft_only && <ConfigTab code={code} data={problemData} organizationOnly={problem.organization_only} />}

            <Fold title={t('problemSteps.filesFold')}><FilesTab code={code} /></Fold>

            {canManageByHand && (
                <Fold title={t('problemForm.manuallyManagedLabel')} set={problem.is_manually_managed ? t('problemSteps.on') : undefined}>
                    <label className="flex min-h-10 items-start gap-2 cursor-pointer">
                        <input
                            type="checkbox"
                            className="mt-0.5 h-5 w-5 rounded"
                            checked={problem.is_manually_managed}
                            disabled={byHandMutation.isPending}
                            onChange={async e => {
                                const on = e.target.checked;
                                // Without hand judging, a public problem with no tests is locked.
                                if (!on && problem.is_public && testCases.length === 0 && !(await confirm(t('problemSteps.byHandOff'), { variant: 'danger' }))) return;
                                byHandMutation.mutate(on);
                            }}
                        />
                        <span className="text-sm">{t('problemSteps.byHandHint')}</span>
                    </label>
                </Fold>
            )}

            {/* View/Edit Content Modal */}
            {viewingContent && selectedTestCaseContent && (
                <Dialog
                    open
                    onOpenChange={(open) => { if (!open) void guardedCloseEditor(); }}
                    className="max-w-4xl"
                >
                    <DialogHeader>
                        <DialogTitle>
                            {t('problemData.testCaseContentTitle', {
                                order: (selectedTestCase && numbers.get(selectedTestCase.id)) ?? '',
                                type: viewingContent.type === 'input' ? t('problemData.inputLabel') : t('problemData.outputLabel')
                            })}
                        </DialogTitle>
                        <DialogClose ariaLabel={t('common.close')} />
                    </DialogHeader>

                    <DialogContent className="space-y-3">
                        {selectedTestCaseContent.truncated && (
                            <p className="text-sm text-warning">{t('problemData.truncatedReadOnly')}</p>
                        )}
                        <textarea
                            data-dialog-initial-focus
                            aria-label={t('problemData.testCaseContentTitle', {
                                order: (selectedTestCase && numbers.get(selectedTestCase.id)) ?? '',
                                type: viewingContent.type === 'input' ? t('problemData.inputLabel') : t('problemData.outputLabel')
                            })}
                            readOnly={!!selectedTestCaseContent.truncated}
                            value={viewingContent.data ?? (viewingContent.type === 'input'
                                ? selectedTestCaseContent.input_data
                                : selectedTestCaseContent.output_data)}
                            onChange={(e) => setViewingContent(prev =>
                                prev ? { ...prev, data: e.target.value } : null
                            )}
                            className="w-full h-[500px] p-4 border rounded-lg font-mono text-base sm:text-sm bg-background whitespace-pre-wrap break-all"
                        />
                    </DialogContent>

                    <DialogFooter>
                        <button
                            type="button"
                            onClick={() => void guardedCloseEditor()}
                            className="px-4 py-2 max-sm:min-h-10 rounded-xl hover:bg-muted transition-colors font-medium"
                        >
                            {t('common.cancel')}
                        </button>
                        <button
                            type="button"
                            onClick={() => viewingContent.data !== null && handleSaveTestCaseContent(viewingContent.data)}
                            // A truncated preview is read-only: saving it would cut the file.
                            disabled={updateTestCaseMutation.isPending || viewingContent.data === null || !!selectedTestCaseContent.truncated}
                            className="px-4 py-2 max-sm:min-h-10 bg-primary text-primary-foreground rounded-lg hover:bg-primary/90 transition-colors disabled:opacity-50 flex items-center justify-center gap-2 font-medium"
                        >
                            {updateTestCaseMutation.isPending ? (
                                <Loader2 size={16} className="animate-spin" />
                            ) : (
                                <Check size={16} />
                            )}
                            {t('common.saveChanges')}
                        </button>
                    </DialogFooter>
                </Dialog>
            )}
        </div>
    );
}

// Sub-components

interface TestCasesTabProps {
    uploadMode: 'single' | 'batch';
    setUploadMode: (mode: 'single' | 'batch') => void;
    newTestCase: { input: string; output: string };
    setNewTestCase: (value: { input: string; output: string }) => void;
    testCases: TestCaseWithContent[];
    onSingleUpload: () => void;
    onBatchUpload: (files: File[], subtaskPoints: string) => void;
    reorder: {
        active: boolean;
        setActive: (active: boolean) => void;
        save: (order: { id: number; order: number }[]) => void;
        saving: boolean;
        error?: string;
    };
    /** `subtask`: the number of tests, when the whole subtask goes. */
    onDelete: (id: number, subtask?: number) => void;
    onDeleteAll: () => void;
    onDownloadAll: () => void;
    isDownloading: boolean;
    onView: (testCase: TestCaseWithContent, type: 'input' | 'output') => void;
    isUploading: boolean;
    isDeleting: boolean;
}

function TestCasesTab({
    uploadMode,
    setUploadMode,
    newTestCase,
    setNewTestCase,
    testCases,
    onSingleUpload,
    onBatchUpload,
    onDelete,
    onDeleteAll,
    onDownloadAll,
    isDownloading,
    onView,
    isUploading,
    isDeleting,
    reorder
}: TestCasesTabProps) {
    const t = useTranslations('Admin');
    const [subtaskPoints, setSubtaskPoints] = useState('');
    // Every row between an S and its E row, by the id of each -> the tests of that subtask.
    const subtaskOf = new Map<number, number[]>();
    let open: number[] | null = null;
    for (const tc of testCases) {
        if (tc.type === 'S') open = [];
        else if (tc.type !== 'E') open?.push(tc.id);
        if (open) subtaskOf.set(tc.id, open);
        if (tc.type === 'E') open = null;
    }
    // The server deletes the subtask of a start row, and of its only test.
    const goesWith = (tc: TestCaseWithContent) => {
        const tests = subtaskOf.get(tc.id);
        return tests && (tc.type === 'S' || tests.length === 1) ? tests.length : undefined;
    };
    const numbers = numbersOf(testCases);
    const blocks = toBlocks(testCases);
    const canReorder = !!blocks && (blocks.length > 1 || blocks.some(b => b.tests.length > 1));
    return (
        <div className="space-y-4">
            {/* Upload Section */}
            <div className="p-4 sm:p-6 border rounded-xl bg-muted/30">
                <div className="flex items-center gap-2 mb-4">
                    <Upload size={20} className="text-primary" />
                    <h3 className="font-semibold text-lg">{t('problemData.uploadSectionTitle')}</h3>
                </div>

                <div className="flex gap-4 mb-4">
                    <UploadModeButton
                        active={uploadMode === 'batch'}
                        onClick={() => setUploadMode('batch')}
                        label={t('problemData.batchModeButton')}
                    />
                    <UploadModeButton
                        active={uploadMode === 'single'}
                        onClick={() => setUploadMode('single')}
                        label={t('problemData.singleModeButton')}
                    />
                </div>

                {uploadMode === 'single' ? (
                    <div className="space-y-4">
                        <div>
                            <label htmlFor="problem-data-input" className="block text-sm font-medium mb-2">{t('problemData.inputDataLabel')}</label>
                            <textarea
                                id="problem-data-input"
                                value={newTestCase.input}
                                onChange={(e) => setNewTestCase({ ...newTestCase, input: e.target.value })}
                                className="w-full min-h-[150px] p-3 border rounded-lg font-mono text-base sm:text-sm bg-background"
                                placeholder={t('problemData.inputDataPlaceholder')}
                            />
                        </div>
                        <div>
                            <label htmlFor="problem-data-output" className="block text-sm font-medium mb-2">{t('problemData.outputDataLabel')}</label>
                            <textarea
                                id="problem-data-output"
                                value={newTestCase.output}
                                onChange={(e) => setNewTestCase({ ...newTestCase, output: e.target.value })}
                                className="w-full min-h-[150px] p-3 border rounded-lg font-mono text-base sm:text-sm bg-background"
                                placeholder={t('problemData.outputDataPlaceholder')}
                            />
                        </div>
                        <button
                            onClick={onSingleUpload}
                            disabled={isUploading}
                            className="px-4 py-2 bg-primary text-primary-foreground rounded-lg hover:bg-primary/90 transition-colors disabled:opacity-50 flex items-center gap-2"
                        >
                            {isUploading && <Loader2 size={16} className="animate-spin" />}
                            {t('problemData.uploadTestCaseButton')}
                        </button>
                    </div>
                ) : (
                    <div className="space-y-4">
                        <div>
                            <label htmlFor="subtask-points" className="block text-sm font-medium mb-2">{t('problemData.subtaskPointsLabel')}</label>
                            <input
                                id="subtask-points"
                                type="number"
                                min={0}
                                step="any"
                                value={subtaskPoints}
                                onChange={(e) => setSubtaskPoints(e.target.value)}
                                className="w-32 p-2 border rounded-lg text-base sm:text-sm bg-background"
                            />
                            <p className="text-xs text-muted-foreground mt-1">{t('problemData.subtaskPointsHint')}</p>
                        </div>
                        <DropZone disabled={isUploading} onFiles={(files) => onBatchUpload(files, subtaskPoints)} />
                        {isUploading && (
                            <div className="flex items-center gap-2 text-muted-foreground">
                                <Loader2 size={16} className="animate-spin" />
                                {t('problemData.uploadingFilesMsg')}
                            </div>
                        )}
                    </div>
                )}
            </div>

            {/* Test Cases List */}
            <div className="border rounded-xl overflow-hidden">
                <div className="bg-muted/30 px-4 py-2 border-b font-medium flex flex-wrap items-center justify-between gap-x-3 gap-y-2">
                    <span className="flex-1 max-sm:basis-full">{t('problemData.testCasesTab', { count: onlyTests(testCases).length })}</span>
                    {canReorder && !reorder.active && <button
                        type="button"
                        onClick={() => reorder.setActive(true)}
                        disabled={isDeleting || isUploading}
                        className="inline-flex items-center gap-1.5 h-8 max-sm:h-10 px-3 rounded-lg text-sm font-medium border hover:bg-muted disabled:opacity-50 disabled:pointer-events-none transition-colors"
                    >
                        <ArrowUpDown size={14} />
                        {t('problemData.reorder.start')}
                    </button>}
                    <button
                        type="button"
                        onClick={onDownloadAll}
                        disabled={testCases.length === 0 || isDownloading}
                        className="inline-flex items-center gap-1.5 h-8 max-sm:h-10 px-3 rounded-lg text-sm font-medium border hover:bg-muted disabled:opacity-50 disabled:pointer-events-none transition-colors"
                    >
                        {isDownloading ? <Loader2 size={14} className="animate-spin" /> : <Download size={14} />}
                        {t('problemData.downloadAll')}
                    </button>
                    <button
                        type="button"
                        onClick={onDeleteAll}
                        disabled={testCases.length === 0 || isDeleting || reorder.active}
                        className="inline-flex items-center gap-1.5 h-8 max-sm:h-10 px-3 rounded-lg text-sm font-medium text-destructive border border-destructive/40 hover:bg-destructive/10 disabled:opacity-50 disabled:pointer-events-none transition-colors"
                    >
                        <Trash2 size={14} />
                        {t('problemData.deleteAll')}
                    </button>
                </div>
                {reorder.active && blocks ? (
                    <ReorderTests initial={blocks} onSave={reorder.save} onCancel={() => reorder.setActive(false)} saving={reorder.saving} error={reorder.error} />
                ) : <div className={cn('divide-y', testCases.length > 14 && 'max-h-[60vh] overflow-y-auto')}>
                    {/* One compact line per test: real problems carry ~100 tests. */}
                    {testCases.map((testCase) => {
                        if (testCase.type === 'S' || testCase.type === 'E') {
                            return (
                                <div key={testCase.id} className="flex items-center gap-3 max-sm:gap-2 h-9 max-sm:h-10 px-4 max-sm:px-2 text-xs font-medium bg-muted/40">
                                    <span className="flex-1">
                                        {testCase.type === 'S'
                                            ? t('problemData.subtaskStart', { number: numbers.get(testCase.id) ?? '', points: formatTestPts(testCase.points) })
                                            : t('problemData.subtaskEnd')}
                                    </span>
                                    {/* The start row deletes the subtask; an end row has a button only when it is left over. */}
                                    {(testCase.type === 'S' || !subtaskOf.has(testCase.id)) && <button
                                        type="button"
                                        onClick={() => onDelete(testCase.id, goesWith(testCase))}
                                        disabled={isDeleting}
                                        className="p-1.5 max-sm:p-3 hover:bg-destructive/10 rounded transition-colors text-destructive disabled:opacity-50"
                                        title={t(testCase.type === 'S' ? 'problemData.deleteSubtask' : 'common.delete')}
                                        aria-label={`${t(testCase.type === 'S' ? 'problemData.deleteSubtask' : 'common.delete')} ${numbers.get(testCase.id) ?? ''}`.trim()}
                                    >
                                        <Trash2 size={16} />
                                    </button>}
                                </div>
                            );
                        }
                        return (
                        <div key={testCase.id} className={`flex items-center gap-3 max-sm:gap-2 h-10 px-4 max-sm:px-2 text-sm hover:bg-muted/30 transition-colors${subtaskOf.has(testCase.id) ? ' sm:pl-10' : ''}`}>
                            <span className="w-8 shrink-0 text-right font-medium tabular-nums text-muted-foreground">{numbers.get(testCase.id)}</span>
                            <span className="min-w-0 flex-1 truncate font-mono text-xs" title={`${testCase.input_file} → ${testCase.output_file}`}>
                                {testCase.input_file || '—'} <span className="text-muted-foreground">→</span> {testCase.output_file || '—'}
                            </span>
                            {!subtaskOf.has(testCase.id) && testCase.points != null && (
                                <span className="shrink-0 whitespace-nowrap text-xs tabular-nums">{t('problemData.testPoints', { points: formatTestPts(testCase.points) })}</span>
                            )}
                            <span className="hidden sm:inline text-xs text-muted-foreground tabular-nums">#{testCase.id}</span>
                            <div className="flex items-center">
                                <button
                                    type="button"
                                    onClick={() => onView(testCase, 'input')}
                                    className="p-1.5 max-sm:p-3 hover:bg-muted rounded transition-colors"
                                    title={t('problemData.viewEditInputTitle')}
                                    aria-label={`${t('problemData.viewEditInputTitle')} ${numbers.get(testCase.id)}`}
                                >
                                    <Eye size={16} />
                                </button>
                                <button
                                    type="button"
                                    onClick={() => onView(testCase, 'output')}
                                    className="p-1.5 max-sm:p-3 hover:bg-muted rounded transition-colors"
                                    title={t('problemData.viewEditOutputTitle')}
                                    aria-label={`${t('problemData.viewEditOutputTitle')} ${numbers.get(testCase.id)}`}
                                >
                                    <FileText size={16} />
                                </button>
                                <button
                                    type="button"
                                    onClick={() => onDelete(testCase.id, goesWith(testCase))}
                                    disabled={isDeleting}
                                    className="p-1.5 max-sm:p-3 hover:bg-destructive/10 rounded transition-colors text-destructive disabled:opacity-50"
                                    title={t('common.delete')}
                                    aria-label={`${t('common.delete')} ${numbers.get(testCase.id)}`}
                                >
                                    <Trash2 size={16} />
                                </button>
                            </div>
                        </div>
                        );
                    })}
                    {testCases.length === 0 && (
                        <div className="p-8 text-center text-muted-foreground">
                            <Database size={48} className="mx-auto mb-4 opacity-50" />
                            <p className="font-medium">{t('problemData.noTestCases')}</p>
                            <p className="text-sm mt-1">{t('problemData.noTestCasesHint')}</p>
                        </div>
                    )}
                </div>}
            </div>
        </div>
    );
}

interface UploadModeButtonProps {
    active: boolean;
    onClick: () => void;
    label: string;
}

function UploadModeButton({ active, onClick, label }: UploadModeButtonProps) {
    return (
        <button
            onClick={onClick}
            className={cn(
                "px-4 py-2 rounded-lg font-medium transition-colors",
                active
                    ? "bg-primary text-primary-foreground"
                    : "bg-muted hover:bg-muted/70"
            )}
        >
            {label}
        </button>
    );
}
