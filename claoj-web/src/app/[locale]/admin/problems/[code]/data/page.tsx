'use client';

import { useParams, useRouter } from 'next/navigation';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { adminProblemDataApi, adminProblemApi } from '@/lib/adminApi';
import { ArrowLeft, Database, Upload, Trash2, Edit2, FileText, Check, X, Loader2, Eye, GitCompare, Download } from 'lucide-react';
import { Link } from '@/navigation';
import { useState, useCallback } from 'react';
import { toast } from 'sonner';
import { apiErrorMessage } from '@/lib/apiError';
import { cn } from '@/lib/utils';
import { motion, AnimatePresence } from 'framer-motion';
import { FilesTab, ConfigTab, PdfTab } from '@/components/admin/problem-data';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { CloneProblemButton } from '@/components/admin/CloneProblemModal';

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

export default function ProblemDataPage() {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const params = useParams();
    const code = params.code as string;
    const queryClient = useQueryClient();

    const [activeTab, setActiveTab] = useState<'testcases' | 'files' | 'pdf' | 'config'>('testcases');
    const [selectedTestCase, setSelectedTestCase] = useState<TestCaseWithContent | null>(null);
    // data is the admin's draft: null until they type, so Save stays off and the
    // textarea shows the fetched content.
    const [viewingContent, setViewingContent] = useState<{ type: 'input' | 'output'; data: string | null } | null>(null);
    const [uploadMode, setUploadMode] = useState<'single' | 'batch'>('single');
    const [newTestCase, setNewTestCase] = useState<NewTestCase>({ input: '', output: '' });

    const { data: problemData, isLoading: isLoadingData } = useQuery<ProblemData>({
        queryKey: ['problem-data', code],
        queryFn: async () => {
            const res = await adminProblemDataApi.detail(code);
            return res.data;
        }
    });

    const { data: problem } = useQuery({
        queryKey: ['admin-problem-detail', code],
        queryFn: async () => {
            const res = await adminProblemApi.detail(code);
            return res.data;
        }
    });

    const deleteMutation = useMutation({
        mutationFn: (testCaseId: number) =>
            adminProblemDataApi.deleteTestCase(code, testCaseId),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
        }
    });

    const deleteAllMutation = useMutation({
        mutationFn: () => adminProblemDataApi.deleteAllTestCases(code),
        onSuccess: (res) => {
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            toast.success(t('problemData.deleteAllSucceeded', { count: res.data.deleted }));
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

    const reorderMutation = useMutation({
        mutationFn: (testCases: { id: number; order: number }[]) =>
            adminProblemDataApi.reorder(code, { test_cases: testCases }),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
        }
    });

    const uploadMutation = useMutation({
        mutationFn: (formData: FormData) =>
            adminProblemDataApi.upload(code, formData, (p) =>
                toast.loading(`${t('problemData.uploading')} ${p}%`, { id: 'testdata-upload' })),
        onSettled: () => toast.dismiss('testdata-upload'),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            setNewTestCase({ input: '', output: '' });
            toast.success(t('problemData.uploadSucceeded'));
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('problemData.uploadFailed')))
    });

    const updateTestCaseMutation = useMutation({
        mutationFn: ({ testCaseId, data }: { testCaseId: number; data: { input_data?: string; output_data?: string } }) =>
            adminProblemDataApi.updateTestCase(code, testCaseId, data),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['problem-data', code] });
            queryClient.invalidateQueries({ queryKey: ['test-case-content', code] });
            setViewingContent(null);
        },
        onError: (err: unknown) => toast.error(apiErrorMessage(err, t('problemData.saveFailed')))
    });

    const { data: selectedTestCaseContent } = useQuery({
        queryKey: ['test-case-content', code, selectedTestCase?.id],
        queryFn: async () => {
            if (!selectedTestCase) return null;
            const res = await adminProblemDataApi.getTestCaseContent(code, selectedTestCase.id);
            return res.data;
        },
        enabled: !!selectedTestCase && !!viewingContent
    });

    const handleDelete = useCallback(async (testCaseId: number) => {
        if (await confirm(t('problemData.deleteConfirm'), { variant: 'danger' })) {
            deleteMutation.mutate(testCaseId);
        }
    }, [confirm, deleteMutation, t]);

    const handleDeleteAll = useCallback(async () => {
        const count = problemData?.test_cases?.length ?? 0;
        if (await confirm(t('problemData.deleteAllConfirm', { count }), { variant: 'danger' })) {
            deleteAllMutation.mutate();
        }
    }, [confirm, deleteAllMutation, problemData?.test_cases?.length, t]);

    const handleReorder = useCallback((newOrder: number[]) => {
        if (!problemData?.test_cases) return;

        const reordered = newOrder.map((id, index) => ({
            id,
            order: index + 1
        }));
        reorderMutation.mutate(reordered);
    }, [problemData?.test_cases, reorderMutation]);

    const handleSingleUpload = useCallback(() => {
        if (!newTestCase.input.trim() || !newTestCase.output.trim()) {
            alert(t('problemData.missingInputOutputAlert'));
            return;
        }

        const formData = new FormData();
        formData.append('input', newTestCase.input);
        formData.append('output', newTestCase.output);
        formData.append('type', 'single');

        uploadMutation.mutate(formData);
    }, [newTestCase, uploadMutation, t]);

    const handleBatchUpload = useCallback(async (e: React.ChangeEvent<HTMLInputElement>, subtaskPoints: string) => {
        const input = e.target;
        const files = input.files;
        if (!files || files.length === 0) return;

        // Empty subtask points means replace-all: the existing test cases are deleted.
        if (!subtaskPoints) {
            const count = problemData?.test_cases?.length ?? 0;
            if (!(await confirm(t('problemData.batchReplaceConfirm', { code, count }), { variant: 'danger' }))) {
                input.value = ''; // let the same files be picked again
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
        input.value = ''; // let the same files be picked again
    }, [confirm, code, problemData?.test_cases?.length, t, uploadMutation]);

    const handleSaveTestCaseContent = useCallback((data: string) => {
        if (!selectedTestCase) return;

        updateTestCaseMutation.mutate({
            testCaseId: selectedTestCase.id,
            data: {
                [viewingContent?.type === 'input' ? 'input_data' : 'output_data']: data
            }
        });
    }, [selectedTestCase, viewingContent, updateTestCaseMutation]);

    if (isLoadingData) {
        return (
            <div className="flex items-center justify-center py-12">
                <Loader2 size={32} className="animate-spin text-muted-foreground" />
            </div>
        );
    }

    const testCases = problemData?.test_cases || [];

    return (
        <div className="space-y-6">
            {/* Header */}
            <div className="flex flex-wrap items-center gap-4">
                <Link
                    href="/admin/problems"
                    className="p-2 hover:bg-muted rounded-xl transition-colors"
                >
                    <ArrowLeft size={20} />
                </Link>
                <div className="flex-1">
                    <h1 className="text-3xl font-semibold flex items-center gap-3">
                        <Database className="text-primary" size={32} />
                        {t('problemData.title')}
                    </h1>
                    <p className="text-muted-foreground mt-1">
                        {problem?.name} ({code})
                    </p>
                </div>
                <Link
                    href={`/admin/problems/${code}/diff`}
                    className="px-4 py-2 rounded-xl border hover:bg-muted transition-colors flex items-center gap-2"
                >
                    <GitCompare size={18} />
                    {t('problems.diffLink')}
                </Link>
                <Link
                    href={`/admin/problems/${code}/edit`}
                    className="px-4 py-2 rounded-xl border hover:bg-muted transition-colors flex items-center gap-2"
                >
                    <Edit2 size={18} />
                    {t('problems.editProblemTitle')}
                </Link>
                <CloneProblemButton code={code} name={problem?.name ?? code} />
            </div>

            {/* Tabs */}
            <div className="flex gap-2 border-b">
                <TabButton
                    active={activeTab === 'testcases'}
                    onClick={() => setActiveTab('testcases')}
                    label={t('problemData.testCasesTab', { count: testCases.length })}
                />
                <TabButton
                    active={activeTab === 'files'}
                    onClick={() => setActiveTab('files')}
                    label={t('problemData.filesTab')}
                />
                <TabButton
                    active={activeTab === 'config'}
                    onClick={() => setActiveTab('config')}
                    label={t('problemData.configTab')}
                />
                <TabButton
                    active={activeTab === 'pdf'}
                    onClick={() => setActiveTab('pdf')}
                    label={t('problemData.pdfTab')}
                />
            </div>

            {/* Test Cases Tab */}
            {activeTab === 'testcases' && (
                <TestCasesTab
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

            {/* Files Tab */}
            {activeTab === 'files' && <FilesTab code={code} />}

            {/* Configuration Tab */}
            {activeTab === 'config' && <ConfigTab code={code} data={problemData} />}

            {/* PDF Statement Tab */}
            {activeTab === 'pdf' && <PdfTab code={code} />}

            {/* View/Edit Content Modal */}
            <AnimatePresence>
                {viewingContent && selectedTestCaseContent && (
                    <motion.div
                        initial={{ opacity: 0 }}
                        animate={{ opacity: 1 }}
                        exit={{ opacity: 0 }}
                        className="fixed inset-0 bg-black/50 z-50 flex items-center justify-center p-4"
                        onClick={() => setViewingContent(null)}
                    >
                        <motion.div
                            initial={{ scale: 0.95, y: 20 }}
                            animate={{ scale: 1, y: 0 }}
                            exit={{ scale: 0.95, y: 20 }}
                            onClick={(e) => e.stopPropagation()}
                            className="bg-card rounded-md shadow-lg w-full max-w-4xl max-h-[80vh] overflow-hidden"
                        >
                            <div className="flex items-center justify-between p-4 border-b">
                                <h3 className="font-semibold text-lg">
                                    {t('problemData.testCaseContentTitle', {
                                        order: selectedTestCase?.order ?? '',
                                        type: viewingContent.type === 'input' ? t('problemData.inputLabel') : t('problemData.outputLabel')
                                    })}
                                </h3>
                                <div className="flex items-center gap-2">
                                    <button
                                        onClick={() => viewingContent.data !== null && handleSaveTestCaseContent(viewingContent.data)}
                                        // A truncated preview is read-only: saving it would cut the file.
                                        disabled={updateTestCaseMutation.isPending || viewingContent.data === null || !!selectedTestCaseContent.truncated}
                                        className="px-4 py-2 bg-primary text-primary-foreground rounded-lg hover:bg-primary/90 transition-colors disabled:opacity-50 flex items-center gap-2"
                                    >
                                        {updateTestCaseMutation.isPending ? (
                                            <Loader2 size={16} className="animate-spin" />
                                        ) : (
                                            <Check size={16} />
                                        )}
                                        {t('common.saveChanges')}
                                    </button>
                                    <button
                                        onClick={() => setViewingContent(null)}
                                        className="p-2 hover:bg-muted rounded-lg transition-colors"
                                    >
                                        <X size={20} />
                                    </button>
                                </div>
                            </div>
                            <div className="p-4 overflow-auto max-h-[60vh]">
                                {selectedTestCaseContent.truncated && (
                                    <p className="mb-3 text-sm text-warning">{t('problemData.truncatedReadOnly')}</p>
                                )}
                                <textarea
                                    aria-label={t('problemData.testCaseContentTitle', {
                                        order: selectedTestCase?.order ?? '',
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
                            </div>
                        </motion.div>
                    </motion.div>
                )}
            </AnimatePresence>
        </div>
    );
}

// Sub-components

interface TabButtonProps {
    active: boolean;
    onClick: () => void;
    label: string;
}

function TabButton({ active, onClick, label }: TabButtonProps) {
    return (
        <button
            onClick={onClick}
            className={cn(
                "px-4 py-2 font-medium transition-colors border-b-2",
                active
                    ? "border-primary text-primary"
                    : "border-transparent text-muted-foreground hover:text-foreground"
            )}
        >
            {label}
        </button>
    );
}

interface TestCasesTabProps {
    uploadMode: 'single' | 'batch';
    setUploadMode: (mode: 'single' | 'batch') => void;
    newTestCase: { input: string; output: string };
    setNewTestCase: (value: { input: string; output: string }) => void;
    testCases: TestCaseWithContent[];
    onSingleUpload: () => void;
    onBatchUpload: (e: React.ChangeEvent<HTMLInputElement>, subtaskPoints: string) => void;
    onDelete: (id: number) => void;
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
    isDeleting
}: TestCasesTabProps) {
    const t = useTranslations('Admin');
    const [subtaskPoints, setSubtaskPoints] = useState('');
    // ids of cases between an S and its E row
    const batched = new Set<number>();
    testCases.reduce((open, tc) => {
        if (tc.type === 'S' || tc.type === 'E') return tc.type === 'S';
        if (open) batched.add(tc.id);
        return open;
    }, false);
    return (
        <div className="space-y-4">
            {/* Upload Section */}
            <div className="p-6 border rounded-xl bg-muted/30">
                <div className="flex items-center gap-2 mb-4">
                    <Upload size={20} className="text-primary" />
                    <h2 className="font-semibold text-lg">{t('problemData.uploadSectionTitle')}</h2>
                </div>

                <div className="flex gap-4 mb-4">
                    <UploadModeButton
                        active={uploadMode === 'single'}
                        onClick={() => setUploadMode('single')}
                        label={t('problemData.singleModeButton')}
                    />
                    <UploadModeButton
                        active={uploadMode === 'batch'}
                        onClick={() => setUploadMode('batch')}
                        label={t('problemData.batchModeButton')}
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
                                min={1}
                                value={subtaskPoints}
                                onChange={(e) => setSubtaskPoints(e.target.value)}
                                className="w-32 p-2 border rounded-lg text-base sm:text-sm bg-background"
                            />
                            <p className="text-xs text-muted-foreground mt-1">{t('problemData.subtaskPointsHint')}</p>
                        </div>
                        <div className="border-2 border-dashed rounded-lg p-8 text-center">
                            <input
                                type="file"
                                multiple
                                accept=".zip,.in,.inp,.out,.ans"
                                onChange={(e) => onBatchUpload(e, subtaskPoints)}
                                className="hidden"
                                id="batch-upload"
                            />
                            <label
                                htmlFor="batch-upload"
                                className="cursor-pointer flex flex-col items-center gap-2"
                            >
                                <Upload size={48} className="text-muted-foreground" />
                                <span className="text-sm text-muted-foreground">
                                    {t('problemData.dragDropHint')}
                                </span>
                            </label>
                        </div>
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
                <div className="bg-muted/30 px-4 py-2 border-b font-medium flex items-center justify-between gap-3">
                    <span className="flex-1">{t('problemData.testCasesTab', { count: testCases.length })}</span>
                    <button
                        type="button"
                        onClick={onDownloadAll}
                        disabled={testCases.length === 0 || isDownloading}
                        className="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg text-sm font-medium border hover:bg-muted disabled:opacity-50 disabled:pointer-events-none transition-colors"
                    >
                        {isDownloading ? <Loader2 size={14} className="animate-spin" /> : <Download size={14} />}
                        {t('problemData.downloadAll')}
                    </button>
                    <button
                        type="button"
                        onClick={onDeleteAll}
                        disabled={testCases.length === 0 || isDeleting}
                        className="inline-flex items-center gap-1.5 h-8 px-3 rounded-lg text-sm font-medium text-destructive border border-destructive/40 hover:bg-destructive/10 disabled:opacity-50 disabled:pointer-events-none transition-colors"
                    >
                        <Trash2 size={14} />
                        {t('problemData.deleteAll')}
                    </button>
                </div>
                <div className="divide-y">
                    {/* One compact line per test: real problems carry ~100 tests. */}
                    {testCases.map((testCase) => {
                        if (testCase.type === 'S' || testCase.type === 'E') {
                            return (
                                <div key={testCase.id} className="flex items-center gap-3 h-9 px-4 text-xs font-medium bg-muted/40">
                                    <span className="w-8 shrink-0 text-right tabular-nums text-muted-foreground">{testCase.order}</span>
                                    <span className="flex-1">
                                        {testCase.type === 'S'
                                            ? t('problemData.subtaskStart', { points: testCase.points ?? 0 })
                                            : t('problemData.subtaskEnd')}
                                    </span>
                                    <button
                                        type="button"
                                        onClick={() => onDelete(testCase.id)}
                                        disabled={isDeleting}
                                        className="p-1.5 hover:bg-destructive/10 rounded transition-colors text-destructive disabled:opacity-50"
                                        title={t('common.delete')}
                                        aria-label={`${t('common.delete')} ${testCase.order}`}
                                    >
                                        <Trash2 size={16} />
                                    </button>
                                </div>
                            );
                        }
                        return (
                        <div key={testCase.id} className={`flex items-center gap-3 h-10 px-4 text-sm hover:bg-muted/30 transition-colors${batched.has(testCase.id) ? ' pl-10' : ''}`}>
                            <span className="w-8 shrink-0 text-right font-medium tabular-nums text-muted-foreground">{testCase.order}</span>
                            <span className="min-w-0 flex-1 truncate font-mono text-xs" title={`${testCase.input_file} → ${testCase.output_file}`}>
                                {testCase.input_file || '—'} <span className="text-muted-foreground">→</span> {testCase.output_file || '—'}
                            </span>
                            <span className="hidden sm:inline text-xs text-muted-foreground tabular-nums">#{testCase.id}</span>
                            <div className="flex items-center">
                                <button
                                    type="button"
                                    onClick={() => onView(testCase, 'input')}
                                    className="p-1.5 hover:bg-muted rounded transition-colors"
                                    title={t('problemData.viewEditInputTitle')}
                                    aria-label={`${t('problemData.viewEditInputTitle')} ${testCase.order}`}
                                >
                                    <Eye size={16} />
                                </button>
                                <button
                                    type="button"
                                    onClick={() => onView(testCase, 'output')}
                                    className="p-1.5 hover:bg-muted rounded transition-colors"
                                    title={t('problemData.viewEditOutputTitle')}
                                    aria-label={`${t('problemData.viewEditOutputTitle')} ${testCase.order}`}
                                >
                                    <FileText size={16} />
                                </button>
                                <button
                                    type="button"
                                    onClick={() => onDelete(testCase.id)}
                                    disabled={isDeleting}
                                    className="p-1.5 hover:bg-destructive/10 rounded transition-colors text-destructive disabled:opacity-50"
                                    title={t('common.delete')}
                                    aria-label={`${t('common.delete')} ${testCase.order}`}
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
                </div>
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
