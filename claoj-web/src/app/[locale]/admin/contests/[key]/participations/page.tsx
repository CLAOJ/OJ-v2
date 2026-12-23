'use client';

import { useParams } from 'next/navigation';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { adminContestApi } from '@/lib/adminApi';
import { RankingResponse } from '@/types';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { Skeleton } from '@/components/ui/Skeleton';
import { ErrorState } from '@/components/ui/ErrorState';
import { Link } from '@/navigation';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { adminHref } from '@/lib/adminLinks';
import {
    Trophy,
    Users,
    ShieldAlert,
    CheckCircle,
    XCircle,
    ArrowLeft
} from 'lucide-react';
import { cn, formatPts } from '@/lib/utils';
import type { ApiError } from '@/lib/api';
import { apiErrorMessage } from '@/lib/apiError';

export default function ContestParticipationsPage() {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const params = useParams();
    const key = params.key as string;
    const queryClient = useQueryClient();

    const { data: ranking, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['contest-ranking', key],
        queryFn: async () => {
            const res = await api.get<RankingResponse>(`/contest/${key}/ranking`);
            return res.data;
        }
    });

    const disqualifyMutation = useMutation({
        mutationFn: (participationId: number) =>
            adminContestApi.disqualifyParticipation(key, participationId),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['contest-ranking', key] });
        },
        onError: (err: ApiError) => {
            alert(err.response?.data?.error || t('contests.disqualifyError'));
        }
    });

    const undisqualifyMutation = useMutation({
        mutationFn: (participationId: number) =>
            adminContestApi.undisqualifyParticipation(key, participationId),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['contest-ranking', key] });
        },
        onError: (err: ApiError) => {
            alert(err.response?.data?.error || t('contests.undisqualifyError'));
        }
    });

    return (
        <div className="container mx-auto py-8">
            <div className="flex items-center justify-between mb-8">
                <div className="flex flex-wrap items-center gap-4">
                    <Link
                        href={`/admin/contests/${key}/edit`}
                        aria-label={t('common.back')}
                        className="p-2 hover:bg-muted rounded-xl transition-colors max-sm:inline-flex max-sm:min-h-10 max-sm:min-w-10 max-sm:items-center max-sm:justify-center"
                    >
                        <ArrowLeft size={20} />
                    </Link>
                    <div>
                        <h1 className="text-3xl font-semibold flex items-center gap-3">
                            <Users className="text-primary" size={32} />
                            {t('contests.participationsTitle')}
                        </h1>
                        <p className="text-muted-foreground mt-1">
                            {t('contests.participationsSubtitle', { key })}
                        </p>
                    </div>
                </div>
            </div>

            {isError && !ranking ? (
                <ErrorState
                    message={apiErrorMessage(error, t('contests.participationsLoadFailed'))}
                    onRetry={() => refetch()}
                />
            ) : isLoading ? (
                <div className="space-y-4">
                    {[1, 2, 3, 4, 5].map((i) => (
                        <Skeleton key={i} className="h-16 rounded-xl" />
                    ))}
                </div>
            ) : !ranking?.rankings || ranking.rankings.length === 0 ? (
                <div className="bg-card border rounded-md p-12 text-center">
                    <Users className="w-16 h-16 text-muted-foreground mx-auto mb-4" />
                    <p className="text-lg font-medium">{t('contests.noParticipations')}</p>
                    <p className="text-sm text-muted-foreground mt-1">
                        {t('contests.noParticipationsDesc')}
                    </p>
                </div>
            ) : (
                <div className="bg-card border rounded-md overflow-x-auto">
                    <table className="w-full text-left">
                        <thead className="bg-muted/50 border-b">
                            <tr>
                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium uppercase text-muted-foreground">{t('contests.colRank')}</th>
                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium uppercase text-muted-foreground">{t('contests.colUser')}</th>
                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium uppercase text-muted-foreground">{t('contests.colScore')}</th>
                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium uppercase text-muted-foreground">{t('contests.colTime')}</th>
                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium uppercase text-muted-foreground">{t('contests.colStatus')}</th>
                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium uppercase text-muted-foreground text-right">{t('common.actions')}</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-muted/50">
                            {ranking.rankings.map((row) => (
                                <tr
                                    key={row.username}
                                    className={cn(
                                        "hover:bg-muted/5 transition-colors",
                                        row.is_disqualified && "bg-destructive/10"
                                    )}
                                >
                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center">
                                        <span className={cn(
                                            "inline-flex items-center justify-center w-8 h-8 rounded-lg font-medium text-xs",
                                            row.rank === 1 ? "bg-warning text-black" :
                                            row.rank === 2 ? "bg-zinc-400 text-white" :
                                            row.rank === 3 ? "bg-warning/50 text-foreground" :
                                            "bg-muted text-muted-foreground"
                                        )}>
                                            {row.rank}
                                        </span>
                                    </td>
                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                        <Link
                                            href={adminHref.user(row.username)}
                                            className={cn(
                                                "font-medium text-sm hover:text-primary transition-colors",
                                                row.is_disqualified && "line-through text-muted-foreground"
                                            )}
                                        >
                                            {row.username}
                                        </Link>
                                    </td>
                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                        <span className={cn(
                                            "font-medium text-primary",
                                            row.is_disqualified && "text-muted-foreground line-through"
                                        )}>
                                            {formatPts(row.score)}
                                        </span>
                                    </td>
                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-sm text-muted-foreground">
                                        {Math.floor(row.cumtime / 60)}m {row.cumtime % 60}s
                                    </td>
                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                        {row.is_disqualified ? (
                                            <Badge variant="destructive" className="gap-1">
                                                <XCircle size={12} />
                                                {t('contests.disqualified')}
                                            </Badge>
                                        ) : (
                                            <Badge variant="success" className="gap-1">
                                                <CheckCircle size={12} />
                                                {t('contests.active')}
                                            </Badge>
                                        )}
                                    </td>
                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-right">
                                        {row.is_disqualified ? (
                                            <Button
                                                size="sm"
                                                variant="outline"
                                                onClick={async () => {
                                                    if (await confirm(t('contests.confirmUndisqualify', { username: row.username }), { variant: 'danger' })) {
                                                        undisqualifyMutation.mutate(row.participation_id!);
                                                    }
                                                }}
                                                disabled={undisqualifyMutation.isPending}
                                            >
                                                <CheckCircle size={16} className="mr-1" />
                                                {t('contests.undisqualifyButton')}
                                            </Button>
                                        ) : (
                                            <Button
                                                size="sm"
                                                variant="destructive"
                                                onClick={async () => {
                                                    if (await confirm(t('contests.confirmDisqualify', { username: row.username }), { variant: 'danger' })) {
                                                        disqualifyMutation.mutate(row.participation_id!);
                                                    }
                                                }}
                                                disabled={disqualifyMutation.isPending}
                                            >
                                                <ShieldAlert size={16} className="mr-1" />
                                                {t('contests.disqualifyButton')}
                                            </Button>
                                        )}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </div>
    );
}
