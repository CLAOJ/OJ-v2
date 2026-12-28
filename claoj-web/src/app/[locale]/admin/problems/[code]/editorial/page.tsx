'use client';

import { useParams, useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useQuery, useMutation } from '@tanstack/react-query';
import api from '@/lib/api';
import { toast } from 'sonner';
import { adminSolutionApi } from '@/lib/adminApi';
import type { AdminProblemDetail, SolutionCreateRequest, SolutionUpdateRequest } from '@/types';
import Link from 'next/link';
import Markdown from '@/components/common/Markdown';
import { MarkdownEditor } from '@/components/common/MarkdownEditor';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import { toLocalInput } from '@/lib/adminForms';
import { adminHref } from '@/lib/adminLinks';
import { useSeededDraft } from '@/hooks/useSeededDraft';

interface EditorialDraft {
    content: string;
    summary: string;
    isPublic: boolean;
    isOfficial: boolean;
    // `datetime-local` values, empty when unset.
    publishOn: string;
    validUntil: string;
    language: string;
}

const emptyDraft: EditorialDraft = {
    content: '',
    summary: '',
    isPublic: false,
    isOfficial: false,
    publishOn: '',
    validUntil: '',
    language: 'en',
};

export default function AdminSolutionEditorPage() {
    const params = useParams();
    const router = useRouter();
    // The route is /admin/problems/<code>/editorial: the page edits that
    // problem's editorial, or creates it when the problem has none yet.
    const code = params.code as string;
    const t = useTranslations();
    const confirm = useConfirm();

    const {
        data: problem,
        isLoading: loadingProblem,
        isError: problemFailed,
        refetch: refetchProblem,
    } = useQuery({
        queryKey: ['admin-problem', code],
        queryFn: async () => (await api.get<AdminProblemDetail>(`/admin/problem/${code}`)).data,
    });
    const {
        data: existingId,
        isLoading: loadingLookup,
        isError: lookupFailed,
        refetch: refetchLookup,
    } = useQuery({
        queryKey: ['admin-solution-for', code],
        queryFn: async () => (await adminSolutionApi.forProblem(code)).data.data[0]?.id ?? null,
    });
    const id = existingId ?? null;
    const isEdit = id !== null;
    const {
        data: solution,
        isLoading: loadingDetail,
        isError: detailFailed,
        refetch: refetchDetail,
    } = useQuery({
        queryKey: ['admin-solution', id],
        queryFn: () => adminSolutionApi.detail(id as number),
        enabled: isEdit,
    });
    const loadingSolution = loadingProblem || loadingLookup || (isEdit && loadingDetail);
    // Until the problem and the editorial lookup (and the editorial itself,
    // when one exists) resolved, the form would be a blank create form. A
    // failed read is an error, not "this problem has no editorial yet".
    const loadFailed = problemFailed || lookupFailed || (isEdit && detailFailed);

    // The form is a draft: one seed per editorial, so a background refetch of
    // the same editorial (new object identity) cannot replace what is typed.
    const serverDraft: EditorialDraft | undefined = solution?.data
        ? {
            content: solution.data.content,
            summary: solution.data.summary,
            isPublic: solution.data.is_public,
            isOfficial: solution.data.is_official,
            publishOn: solution.data.publish_on ? toLocalInput(solution.data.publish_on) : '',
            validUntil: solution.data.valid_until ? toLocalInput(solution.data.valid_until) : '',
            language: solution.data.language,
        }
        : undefined;
    const draft = useSeededDraft<EditorialDraft>(isEdit ? `solution-${id}` : null, serverDraft);
    const form = draft.value ?? emptyDraft;
    const setField = (patch: Partial<EditorialDraft>) => draft.setValue({ ...form, ...patch });

    const createMutation = useMutation({
        mutationFn: (data: SolutionCreateRequest) =>
            adminSolutionApi.create(data),
        onSuccess: () => {
            toast.success(t('admin.solution_created'));
            router.push('/admin/problems');
        },
        onError: (err: { response?: { data?: { error?: string } } }) => {
            toast.error(err.response?.data?.error || t('admin.error_creating_solution'));
        }
    });

    const updateMutation = useMutation({
        mutationFn: (data: SolutionUpdateRequest) =>
            adminSolutionApi.update(id as number, data),
        onSuccess: () => {
            toast.success(t('admin.solution_updated'));
        },
        onError: (err: { response?: { data?: { error?: string } } }) => {
            toast.error(err.response?.data?.error || t('admin.error_updating_solution'));
        }
    });

    const deleteMutation = useMutation({
        mutationFn: () => adminSolutionApi.delete(id as number),
        // The question is asked before deleting (below); it used to be asked
        // only after the editorial was already gone.
        onSuccess: () => router.push('/admin/problems'),
    });

    const handleSubmit = () => {
        const problemId = solution?.data?.problem_id || problem?.id || 0;
        if (!problemId && !isEdit) {
            toast.error(t('admin.problem_required'));
            return;
        }

        // PATCH: an emptied date field must mean "clear it", which only an
        // explicit null can express; omitting the key keeps the stored value.
        const data: SolutionUpdateRequest = {
            content: form.content,
            summary: form.summary,
            is_public: form.isPublic,
            is_official: form.isOfficial,
            publish_on: form.publishOn ? new Date(form.publishOn).toISOString() : null,
            valid_until: form.validUntil ? new Date(form.validUntil).toISOString() : null,
            language: form.language
        };

        if (isEdit) {
            // The draft is not re-seeded from later refetches (one seed per
            // editorial), so nothing here needs to mark it pristine; any typing
            // that happened during the save simply stays in the form.
            updateMutation.mutate(data);
        } else {
            // Creating has nothing to clear, so empty dates stay omitted.
            createMutation.mutate({
                problem_id: problemId,
                content: form.content,
                summary: form.summary,
                is_public: form.isPublic,
                is_official: form.isOfficial,
                publish_on: form.publishOn ? new Date(form.publishOn).toISOString() : undefined,
                valid_until: form.validUntil ? new Date(form.validUntil).toISOString() : undefined,
                language: form.language,
            });
        }
    };

    if (loadFailed) {
        return (
            <div className="container mx-auto py-8 max-w-2xl">
                <div className="rounded-lg border border-destructive/30 bg-destructive/5 p-6 space-y-3">
                    <h1 className="text-xl font-bold">{t('admin.editorial_load_failed_title')}</h1>
                    <p className="text-sm text-muted-foreground">
                        {t('admin.editorial_load_failed', { code })}
                    </p>
                    <button
                        onClick={() => {
                            refetchProblem();
                            refetchLookup();
                            if (isEdit) refetchDetail();
                        }}
                        className="px-4 py-2 min-h-10 max-sm:min-h-11 max-sm:text-base border rounded-lg bg-card hover:bg-muted transition-colors"
                    >
                        {t('Common.retry')}
                    </button>
                </div>
            </div>
        );
    }

    if (loadingSolution) {
        return (
            <div className="container mx-auto py-8">
                <LoadingSpinner />
            </div>
        );
    }

    return (
        <div className="container mx-auto py-8">
            <div className="mb-6">
                <Link href="/admin/problems" className="text-sm text-muted-foreground hover:text-foreground hover:underline underline-offset-4">
                    &larr; {t('admin.back_to_problems')}
                </Link>
                <h1 className="text-3xl font-bold mt-2">
                    {isEdit ? t('admin.edit_solution') : t('admin.create_solution')}
                </h1>
            </div>

            <div className="space-y-6">
                {/* Problem Info */}
                {problem && (
                    <p className="text-sm text-muted-foreground">
                        {t('admin.problem')}:{' '}
                        <Link href={adminHref.problem(problem.code)} className="font-medium text-foreground hover:text-primary hover:underline underline-offset-4">
                            {problem.code} – {problem.name}
                        </Link>
                    </p>
                )}

                {/* Summary */}
                <div>
                    <label htmlFor="editorial-summary" className="block text-sm font-medium mb-2">{t('admin.summary')}</label>
                    <textarea
                        id="editorial-summary"
                        value={form.summary}
                        onChange={(e) => setField({ summary: e.target.value })}
                        className="w-full p-3 border rounded-lg bg-card max-sm:text-base"
                        rows={2}
                        placeholder={t('admin.solution_summary_placeholder')}
                    />
                </div>

                {/* Content */}
                <div>
                    <span className="block text-sm font-medium mb-2">{t('admin.content')}</span>
                    <MarkdownEditor
                        value={form.content}
                        onChange={(content) => setField({ content })}
                        rows={24}
                        // The same renderer as the public editorial page.
                        renderPreview={(content) => <Markdown content={content} />}
                    />
                    <p className="text-sm text-muted-foreground mt-2">
                        {t('admin.solution_content_help')}
                    </p>
                </div>

                {/* Settings */}
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                    <div>
                        <label className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={form.isPublic}
                                onChange={(e) => setField({ isPublic: e.target.checked })}
                                className="w-4 h-4"
                            />
                            <span>{t('admin.is_public')}</span>
                        </label>
                    </div>
                    <div>
                        <label className="flex items-center gap-2">
                            <input
                                type="checkbox"
                                checked={form.isOfficial}
                                onChange={(e) => setField({ isOfficial: e.target.checked })}
                                className="w-4 h-4"
                            />
                            <span>{t('admin.is_official')}</span>
                        </label>
                    </div>
                    <div>
                        <label htmlFor="editorial-publish-on" className="block text-sm font-medium mb-1">{t('admin.publish_on')}</label>
                        <input
                            id="editorial-publish-on"
                            type="datetime-local"
                            value={form.publishOn}
                            onChange={(e) => setField({ publishOn: e.target.value })}
                            className="w-full p-2 border rounded-lg bg-card max-sm:text-base"
                        />
                    </div>
                    <div>
                        <label htmlFor="editorial-valid-until" className="block text-sm font-medium mb-1">{t('admin.valid_until')}</label>
                        <input
                            id="editorial-valid-until"
                            type="datetime-local"
                            value={form.validUntil}
                            onChange={(e) => setField({ validUntil: e.target.value })}
                            className="w-full p-2 border rounded-lg bg-card max-sm:text-base"
                        />
                    </div>
                    <div>
                        <label htmlFor="editorial-language" className="block text-sm font-medium mb-1">{t('admin.language')}</label>
                        <select
                            id="editorial-language"
                            value={form.language}
                            onChange={(e) => setField({ language: e.target.value })}
                            className="w-full p-2 border rounded-lg bg-card max-sm:text-base"
                        >
                            <option value="en">{t('admin.translation_language_en')}</option>
                            <option value="vi">{t('admin.translation_language_vi')}</option>
                        </select>
                    </div>
                </div>

                {/* Actions */}
                <div className="flex gap-4 pt-4 border-t">
                    <button
                        onClick={handleSubmit}
                        disabled={createMutation.isPending || updateMutation.isPending}
                        className="px-6 py-2 bg-primary text-primary-foreground rounded-lg hover:opacity-90 disabled:opacity-50"
                    >
                        {isEdit ? t('admin.save') : t('admin.create')}
                    </button>
                    {isEdit && (
                        <button
                            onClick={async () => {
                                if (await confirm(t('admin.confirm_delete'), { variant: 'danger' })) deleteMutation.mutate();
                            }}
                            className="px-6 py-2 bg-destructive text-destructive-foreground rounded-lg hover:bg-destructive/90"
                        >
                            {t('admin.delete')}
                        </button>
                    )}
                </div>
            </div>
        </div>
    );
}
