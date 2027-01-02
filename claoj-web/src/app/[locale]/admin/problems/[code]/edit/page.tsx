'use client';

import { useParams } from 'next/navigation';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { adminOrganizationApi, adminProblemApi, adminUserApi } from '@/lib/adminApi';
import { problemFormToUpdate, problemToFormData } from '@/lib/adminForms';
import { type ProblemFormData } from '@/components/admin/ProblemForm';
import { ProblemFrame } from '@/components/admin/problem-steps/ProblemFrame';
import { useRouter } from '@/navigation';
import { apiErrorMessage } from '@/lib/apiError';
import { ErrorState } from '@/components/ui/ErrorState';
import { organizationOf } from '@/lib/publicSearch';

export default function EditProblemPage() {
    const t = useTranslations('Admin');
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
                router.replace(`/admin/problems/${data.code}/edit${window.location.search}`);
                return;
            }
            // Until it is there, the frame would still say what was missing before.
            return queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', code] });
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
        <ProblemFrame
            key={problemData.code}
            problem={problemData}
            initialData={problemToFormData(problemData)}
            initialAuthors={initialAuthors}
            initialOptions={initialOptions}
            onSubmit={handleSubmit}
            isLoading={updateMutation.isPending}
        />
    );
}
