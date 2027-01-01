'use client';

import { useParams } from 'next/navigation';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { adminOrganizationApi, adminProblemApi, adminUserApi } from '@/lib/adminApi';
import { organizationError } from '@/lib/organizations';
import { problemFormToUpdate, problemToFormData } from '@/lib/adminForms';
import { type ProblemFormData } from '@/components/admin/ProblemForm';
import ProblemForm from '@/components/admin/ProblemForm';
import { CloneProblemButton } from '@/components/admin/CloneProblemModal';
import { Code2, ArrowLeft, Database, MessageSquare, BookOpen, SlidersHorizontal, Languages } from 'lucide-react';
import { Link, useRouter } from '@/navigation';
import { apiErrorMessage } from '@/lib/apiError';
import { ErrorState } from '@/components/ui/ErrorState';
import { organizationOf } from '@/lib/publicSearch';

export default function EditProblemPage() {
    const t = useTranslations('Admin');
    const tOrg = useTranslations('Organization');
    const params = useParams();
    const router = useRouter();
    const code = params.code as string;

    const { data: problemData, isLoading: isLoadingProblem, error: problemErrorObj, refetch: refetchProblem } = useQuery({
        queryKey: ['admin-problem-detail', code],
        queryFn: async () => {
            const res = await adminProblemApi.detail(code);
            return res.data;
        }
    });

    // Pages that need a permission of site staff are left out.
    const limited = !!(problemData?.draft_only || problemData?.organization_only);

    // The profile only carries relation ids for these two; fetch labels for the chips.
    const suggesterId = problemData?.suggester_id;
    const { data: suggesterUser } = useQuery({
        queryKey: ['admin-user', suggesterId],
        queryFn: async () => (await adminUserApi.detail(suggesterId ?? 0)).data,
        enabled: !!suggesterId && !limited,
    });

    const { data: organizations } = useQuery({
        queryKey: ['admin-organizations-for-problem', problemData?.organization_ids],
        // The administrators of an organization do not read the list for staff.
        queryFn: async () => (problemData?.organization_only
            ? Promise.all(problemData.organization_ids.map(organizationOf))
            : (await adminOrganizationApi.list(1, 500)).data.data),
        enabled: !!problemData?.organization_ids?.length,
    });

    const queryClient = useQueryClient();
    const updateMutation = useMutation({
        mutationFn: ({ code, data, saved }: { code: string; data: ProblemFormData; saved: ProblemFormData }) =>
            adminProblemApi.update(code, problemFormToUpdate(data, saved)),
        onSuccess: (_res, { data }) => {
            toast.success(t('problems.saved'));
            if (data.code !== code) {
                router.replace(`/admin/problems/${data.code}/edit`);
                return;
            }
            queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', code] });
        },
        onError: (err: unknown) => {
            const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error ?? String(err);
            toast.error(organizationError(err, tOrg, apiErrorMessage(err, t('problems.saveFailed', { error: msg }))));
        },
    });

    const handleSubmit = async (data: ProblemFormData, saved: ProblemFormData) => {
        await updateMutation.mutateAsync({ code, data, saved });
    };

    if (isLoadingProblem) {
        return (
            <div className="flex items-center justify-center py-12">
                <div className="text-muted-foreground">{t('problems.loadingProblem')}</div>
            </div>
        );
    }

    // The form owns unsaved edits, so a failed background refetch must not
    // replace it: React Query keeps the cached problem, and only a read with
    // nothing to show becomes the error panel.
    if (!problemData) {
        return (
            <ErrorState
                message={apiErrorMessage(problemErrorObj, t('problems.loadFailed'))}
                onRetry={() => refetchProblem()}
            />
        );
    }

    const initialData = problemData ? problemToFormData(problemData) : undefined;
    const initialAuthors = problemData.authors.map(a => ({ id: a.id, label: a.username }));
    const initialOptions = {
        suggester_id: suggesterUser ? [{ id: suggesterUser.id, label: suggesterUser.username }] : undefined,
        curator_ids: problemData.curators.map(u => ({ id: u.id, label: u.username })),
        tester_ids: problemData.testers.map(u => ({ id: u.id, label: u.username })),
        banned_user_ids: problemData.banned_users.map(u => ({ id: u.id, label: u.username })),
        organization_ids: (organizations ?? [])
            .filter(o => problemData.organization_ids.includes(o.id))
            .map(o => ({ id: o.id, label: o.short_name || o.name, detail: o.name })),
    };

    return (
        <div className="space-y-6">
            {/* Header */}
            <div className="flex flex-wrap items-center gap-x-4 gap-y-3">
                <Link
                    href={problemData.draft_only ? '/suggest/mine' : problemData.organization_only ? `/organization/${problemData.organization_ids[0]}` : '/admin/problems'}
                    aria-label={t('common.back')}
                    className="p-2 hover:bg-muted rounded-xl transition-colors max-sm:inline-flex max-sm:min-h-10 max-sm:min-w-10 max-sm:items-center max-sm:justify-center"
                >
                    <ArrowLeft size={20} />
                </Link>
                <div className="min-w-0 flex-1 basis-60">
                    <h1 className="text-2xl lg:text-3xl font-bold flex items-center gap-3">
                        <Code2 className="text-primary shrink-0" size={28} />
                        {t('problems.editProblemTitle')}
                    </h1>
                    <p className="text-muted-foreground mt-1">
                        {problemData?.name} ({code})
                    </p>
                </div>
                <Link
                    href={`/admin/problems/${code}/data`}
                    className="px-4 py-2 rounded-xl bg-primary text-primary-foreground hover:bg-primary/90 transition-colors flex items-center gap-2 font-medium whitespace-nowrap text-sm"
                >
                    <Database size={18} />
                    {t('problems.manageDataLink')}
                </Link>
                {!limited && <>
                <Link
                    href={`/admin/problems/${code}/clarifications`}
                    className="px-4 py-2 rounded-xl bg-muted hover:bg-muted/80 transition-colors flex items-center gap-2 font-medium whitespace-nowrap text-sm"
                >
                    <MessageSquare size={18} />
                    {t('problems.clarificationsLink')}
                </Link>
                <Link
                    href={`/admin/problems/${code}/editorial`}
                    className="px-4 py-2 rounded-xl bg-muted hover:bg-muted/80 transition-colors flex items-center gap-2 font-medium whitespace-nowrap text-sm"
                >
                    <BookOpen size={18} />
                    {t('problems.editorialLink')}
                </Link>
                <Link
                    href={`/admin/problems/${code}/translations`}
                    className="px-4 py-2 rounded-xl bg-muted hover:bg-muted/80 transition-colors flex items-center gap-2 font-medium whitespace-nowrap text-sm"
                >
                    <Languages size={18} />
                    {t('problems.translationsLink')}
                </Link>
                <Link
                    href={`/admin/language-limits?problem=${encodeURIComponent(code)}`}
                    className="px-4 py-2 rounded-xl bg-muted hover:bg-muted/80 transition-colors flex items-center gap-2 font-medium whitespace-nowrap text-sm"
                >
                    <SlidersHorizontal size={18} />
                    {t('problems.languageLimitsLink')}
                </Link>
                <CloneProblemButton code={code} name={problemData?.name ?? code} />
                </>}
            </div>

            {/* Form */}
            <ProblemForm
                initialData={initialData}
                initialAuthors={initialAuthors}
                initialOptions={initialOptions}
                onSubmit={handleSubmit}
                isLoading={updateMutation.isPending}
                draftOnly={problemData.draft_only}
                organizationOnly={problemData.organization_only}
            />
        </div>
    );
}
