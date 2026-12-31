'use client';

import { useRouter } from 'next/navigation';
import { useMutation } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { adminContestApi, adminErrorMessage } from '@/lib/adminApi';
import { organizationError } from '@/lib/organizations';
import { contestFormToCreate } from '@/lib/adminForms';
import { type ContestFormData } from '@/components/admin/ContestForm';
import ContestForm from '@/components/admin/ContestForm';
import { Trophy, ArrowLeft } from 'lucide-react';
import { Link } from '@/navigation';

export default function CreateContestPage() {
    const t = useTranslations('Admin');
    const tOrg = useTranslations('Organization');
    const router = useRouter();

    const createMutation = useMutation({
        mutationFn: (data: ContestFormData) => adminContestApi.create(contestFormToCreate(data)),
        onSuccess: (response, sent) => {
            if (response.data.contest?.key) {
                toast.success(t(sent.is_visible ? 'contests.createdVisible' : 'contests.createdNext'));
                router.push(`/contest/${response.data.contest.key}`);
            }
        },
        onError: (error) => toast.error(organizationError(error, tOrg, adminErrorMessage(error, t('contests.createFailed')))),
    });

    const handleSubmit = async (data: ContestFormData) => {
        await createMutation.mutateAsync(data);
    };

    return (
        <div className="space-y-6">
            {/* Header */}
            <div className="flex flex-wrap items-center gap-4">
                <Link
                    href="/admin/contests"
                    aria-label={t('common.back')}
                    className="p-2 hover:bg-muted rounded-xl transition-colors max-sm:inline-flex max-sm:min-h-10 max-sm:min-w-10 max-sm:items-center max-sm:justify-center"
                >
                    <ArrowLeft size={20} />
                </Link>
                <div>
                    <h1 className="text-3xl font-bold flex items-center gap-3">
                        <Trophy className="text-primary" size={32} />
                        {t('contests.createTitle')}
                    </h1>
                    <p className="text-muted-foreground mt-1">
                        {t('contests.createSubtitle')}
                    </p>
                </div>
            </div>

            {/* Form */}
            <ContestForm
                onSubmit={handleSubmit}
                isLoading={createMutation.isPending}
            />
        </div>
    );
}
