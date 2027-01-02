'use client';

import { useParams } from 'next/navigation';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { adminContestApi } from '@/lib/adminApi';
import { organizationError } from '@/lib/organizations';
import { contestToFormData, contestFormToUpdate } from '@/lib/adminForms';
import { type ContestFormData } from '@/components/admin/ContestForm';
import ContestForm from '@/components/admin/ContestForm';
import { CloneContestButton } from '@/components/admin/CloneContestModal';
import { AlertTriangle, Trophy, ArrowLeft, Lock, Unlock, Users, Megaphone, TrendingUp } from 'lucide-react';
import { Link, useRouter } from '@/navigation';
import { Button } from '@/components/ui/Button';
import { useState } from 'react';
import { useTranslations } from 'next-intl';
import dayjs from 'dayjs';
import { apiErrorMessage } from '@/lib/apiError';
import { ErrorState } from '@/components/ui/ErrorState';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { searchOrganizationContestProblems, searchPublicOrganizations, searchPublicUsers } from '@/lib/publicSearch';

export default function EditContestPage() {
    const t = useTranslations('Admin');
    const tOrg = useTranslations('Organization');
    const params = useParams();
    const router = useRouter();
    const key = params.key as string;
    const queryClient = useQueryClient();
    const [lockTime, setLockTime] = useState('');
    const { user } = useAuth();
    const isStaff = !!(user?.is_staff || user?.is_admin);
    const opensUsers = !!user?.admin_pages?.includes('users');
    const opensOrganizations = !!user?.admin_pages?.includes('organizations');

    const { data: contestData, isLoading: isLoadingContest, error: contestErrorObj, refetch: refetchContest } = useQuery({
        queryKey: ['admin-contest-detail', key],
        queryFn: async () => {
            const res = await adminContestApi.detail(key);
            return res.data;
        }
    });

    const updateMutation = useMutation({
        mutationFn: (data: ContestFormData) =>
            adminContestApi.update(key, contestFormToUpdate(data, contestData)),
        onSuccess: (_res, data) => {
            toast.success(t('contests.saved'));
            if (data.key !== key) {
                router.replace(`/admin/contests/${data.key}/edit`);
                return;
            }
            queryClient.invalidateQueries({ queryKey: ['admin-contest-detail', key] });
        },
        onError: (err: unknown) => {
            const msg = (err as { response?: { data?: { error?: string } } })?.response?.data?.error ?? String(err);
            toast.error(organizationError(err, tOrg, apiErrorMessage(err, t('contests.saveFailed', { error: msg }))));
        },
    });

    const lockMutation = useMutation({
        mutationFn: async (lockedAfter: string | null) => {
            const res = await adminContestApi.lock(key, lockedAfter);
            return res.data;
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-contest-detail', key] });
        }
    });

    const rateMutation = useMutation({
        mutationFn: async () => {
            const res = await adminContestApi.rate(key);
            return res.data;
        },
        onSuccess: () => {
            toast.success(t('contests.rateQueued'));
            queryClient.invalidateQueries({ queryKey: ['admin-contest-detail', key] });
        },
        onError: (err: unknown) => {
            toast.error(apiErrorMessage(err, t('contests.saveFailed', { error: String(err) })));
        }
    });

    const handleRate = () => {
        if (window.confirm(t('contests.rateConfirm'))) {
            rateMutation.mutate();
        }
    };

    const handleSubmit = async (data: ContestFormData) => {
        await updateMutation.mutateAsync(data);
    };

    const handleLock = async () => {
        if (!lockTime) return;
        const isoTime = new Date(lockTime).toISOString();
        await lockMutation.mutateAsync(isoTime);
        setLockTime('');
    };

    const handleUnlock = async () => {
        await lockMutation.mutateAsync(null);
    };

    const isLocked = contestData?.locked_after != null;
    const lockedAfter = contestData?.locked_after ? new Date(contestData.locked_after) : null;

    if (isLoadingContest) {
        return (
            <div className="flex items-center justify-center py-12">
                <div className="text-muted-foreground">{t('contests.loadingContest')}</div>
            </div>
        );
    }

    if (!contestData) {
        return (
            <ErrorState
                message={apiErrorMessage(contestErrorObj, t('contests.loadFailed'))}
                onRetry={() => refetchContest()}
            />
        );
    }

    const ofOrganization = contestData.organization_only ? contestData.organizations[0]?.id : undefined;
    const lockedProblems = contestData.problems.filter(p => p.locked);
    const initialData = contestToFormData(contestData);
    const initialOptions = {
        problems: contestData.problems.map(p => ({ id: p.problem_id, label: p.code, detail: p.name })),
        author_ids: contestData.authors.map(u => ({ id: u.id, label: u.username })),
        curator_ids: contestData.curators.map(u => ({ id: u.id, label: u.username })),
        tester_ids: contestData.testers.map(u => ({ id: u.id, label: u.username })),
        organization_ids: contestData.organizations.map(o => ({ id: o.id, label: o.name })),
        banned_user_ids: contestData.banned_users.map(u => ({ id: u.id, label: u.username })),
        private_contestant_ids: contestData.private_contestants.map(u => ({ id: u.id, label: u.username })),
        view_scoreboard_user_ids: contestData.view_scoreboard_users.map(u => ({ id: u.id, label: u.username })),
        join_organization_ids: contestData.join_organizations.map(o => ({ id: o.id, label: o.name })),
        class_ids: contestData.classes.map(c => ({ id: c.id, label: c.name })),
    };

    return (
        <div className="space-y-6">
            {/* Header */}
            <div className="flex flex-wrap items-center gap-4">
                <Link
                    href={isStaff ? '/admin/contests' : `/contest/${key}`}
                    aria-label={t('common.back')}
                    className="p-2 hover:bg-muted rounded-xl transition-colors max-sm:inline-flex max-sm:min-h-10 max-sm:min-w-10 max-sm:items-center max-sm:justify-center"
                >
                    <ArrowLeft size={20} />
                </Link>
                <div>
                    <h1 className="text-3xl font-semibold flex items-center gap-3">
                        <Trophy className="text-primary" size={32} />
                        {t('contests.editContestTitle')}
                    </h1>
                    <p className="text-muted-foreground mt-1">
                        {contestData.name} ({key})
                    </p>
                </div>
                <div className="ml-auto flex flex-wrap items-center gap-2">
                    <Link
                        href={`/admin/contests/${key}/participations`}
                        className="px-4 py-2 rounded-xl bg-muted hover:bg-muted/80 transition-colors flex items-center gap-2 font-medium"
                    >
                        <Users size={18} />
                        {t('contests.participationsLink')}
                    </Link>
                    <Link
                        href={`/admin/contests/${key}/announcements`}
                        className="px-4 py-2 rounded-xl bg-muted hover:bg-muted/80 transition-colors flex items-center gap-2 font-medium"
                    >
                        <Megaphone size={18} />
                        {t('contests.announcementsLink')}
                    </Link>
                    {hasPerm(user, 'judge.clone_contest') && <CloneContestButton contestKey={key} contestName={contestData.name} />}
                    {contestData.is_rated && hasPerm(user, 'judge.contest_rating') && (
                        <Button
                            onClick={handleRate}
                            disabled={rateMutation.isPending}
                            loading={rateMutation.isPending}
                            variant="outline"
                        >
                            <TrendingUp size={16} />
                            {contestData.rated ? t('contests.rerateButton') : t('contests.rateButton')}
                        </Button>
                    )}
                </div>
            </div>

            {/* Submission Lock Section */}
            {isStaff && hasPerm(user, 'judge.lock_contest') && <div className="p-6 rounded-md border bg-card">
                <div className="flex items-center gap-3 mb-4">
                    {isLocked ? (
                        <Lock className="text-warning" size={24} />
                    ) : (
                        <Unlock className="text-success" size={24} />
                    )}
                    <h2 className="text-xl font-semibold">{t('contests.submissionLockTitle')}</h2>
                </div>
                <p className="text-sm text-muted-foreground mb-4">
                    {t('contests.submissionLockDesc')}
                </p>
                {isLocked && lockedAfter && (
                    <div className="p-3 rounded-xl bg-warning/10 border border-warning/20 text-warning text-sm mb-4">
                        <p className="font-medium">{t('contests.currentlyLockedMsg')}</p>
                        <p>{t('contests.lockedAfterMsg', { time: dayjs(lockedAfter).format('L HH:mm') })}</p>
                    </div>
                )}
                <div className="flex gap-3 items-end">
                    <div className="flex-1 space-y-2">
                        <label htmlFor="contest-lock-after" className="text-sm font-medium">{t('contests.lockAfterLabel')}</label>
                        <input
                            id="contest-lock-after"
                            type="datetime-local"
                            value={lockTime}
                            onChange={(e) => setLockTime(e.target.value)}
                            className="flex h-11 sm:h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-base sm:text-sm ring-offset-background file:border-0 file:bg-transparent file:text-sm file:font-medium placeholder:text-muted-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-50"
                        />
                    </div>
                    <Button
                        onClick={handleLock}
                        disabled={!lockTime || lockMutation.isPending}
                        loading={lockMutation.isPending}
                        variant="warning"
                    >
                        <Lock size={16} />
                        {t('contests.lockSubmissionsButton')}
                    </Button>
                    {isLocked && (
                        <Button
                            onClick={handleUnlock}
                            disabled={lockMutation.isPending}
                            loading={lockMutation.isPending}
                            variant="outline"
                        >
                            <Unlock size={16} />
                            {t('contests.unlockButton')}
                        </Button>
                    )}
                </div>
            </div>}

            {lockedProblems.length > 0 && (
                <section className="rounded-md border border-destructive/40 bg-destructive/10 px-4 py-3 text-sm">
                    <h2 className="flex items-center gap-2 font-medium"><AlertTriangle size={16} aria-hidden className="text-destructive" />{t('contests.lockedProblems', { count: lockedProblems.length })}</h2>
                    <ul className="mt-1">
                        {lockedProblems.map(p => (
                            <li key={p.problem_id} className="py-1 [overflow-wrap:anywhere]">
                                <Link href={`/problem/${p.code}`} className="font-medium text-primary hover:underline">{p.name}</Link>: {t(`problemSteps.states.lacks_${p.locked!}`)}
                            </li>
                        ))}
                    </ul>
                </section>
            )}

            {/* Form */}
            <ContestForm
                initialData={initialData}
                initialOptions={initialOptions}
                // Whoever may not open the admin list of people or organizations searches the public one.
                search={opensUsers && opensOrganizations && !ofOrganization ? undefined : {
                    problems: ofOrganization ? searchOrganizationContestProblems(ofOrganization) : undefined,
                    users: opensUsers && !ofOrganization ? undefined : searchPublicUsers,
                    organizations: opensOrganizations && !ofOrganization ? undefined : searchPublicOrganizations,
                    key: ofOrganization ? `org-${ofOrganization}` : 'public-',
                }}
                organizationOnly={!!ofOrganization}
                unrated={!!ofOrganization}
                onSubmit={handleSubmit}
                isLoading={updateMutation.isPending}
            />
        </div>
    );
}
