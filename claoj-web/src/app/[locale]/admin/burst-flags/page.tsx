'use client';

import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useLocale, useTranslations } from 'next-intl';
import { Link } from '@/navigation';
import { adminBurstApi, adminErrorMessage } from '@/lib/adminApi';
import { formatScore, type BurstFlagStatus } from '@/lib/burstFlag';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/Table';
import { Skeleton } from '@/components/ui/Skeleton';
import { ErrorState } from '@/components/ui/ErrorState';
import { cn } from '@/lib/utils';

const STATUSES: BurstFlagStatus[] = ['open', 'dismissed', 'actioned'];

export default function BurstFlagsAdminPage() {
    const t = useTranslations('Admin.burst');
    const locale = useLocale();
    const [status, setStatus] = useState<BurstFlagStatus>('open');
    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['admin-burst-flags', status],
        queryFn: async () => (await adminBurstApi.list(status)).data,
    });

    const fmt = (iso: string) =>
        new Date(iso).toLocaleString(locale, { dateStyle: 'short', timeStyle: 'short' });

    return (
        <div className="space-y-4">
            <div>
                <h1 className="text-lg font-semibold">{t('title')}</h1>
                <p className="text-sm text-muted-foreground">{t('subtitle')}</p>
            </div>

            <div className="flex gap-1" role="tablist">
                {STATUSES.map(s => (
                    <button
                        key={s}
                        role="tab"
                        aria-selected={status === s}
                        onClick={() => setStatus(s)}
                        className={cn(
                            'px-3 py-1.5 text-sm rounded-md',
                            status === s ? 'bg-primary/10 text-primary font-medium' : 'hover:bg-muted'
                        )}
                    >
                        {t(s)}
                        {s === 'open' && data?.open_count ? ` (${data.open_count})` : ''}
                    </button>
                ))}
            </div>

            {isError && !data ? (
                <ErrorState
                    message={adminErrorMessage(error, t('loadFailed'))}
                    onRetry={() => refetch()}
                />
            ) : isLoading ? (
                <Skeleton className="h-40 w-full" />
            ) : !data?.data.length ? (
                <p className="text-sm text-muted-foreground">{t('empty')}</p>
            ) : (
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('colUser')}</TableHead>
                            <TableHead>{t('colProblems')}</TableHead>
                            <TableHead>{t('colWindow')}</TableHead>
                            <TableHead>{t('colScore')}</TableHead>
                            <TableHead>{t('colStatus')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {data.data.map(row => (
                            <TableRow key={row.id}>
                                <TableCell>
                                    <Link href={`/admin/burst-flags/${row.id}`} className="inline-flex min-h-10 items-center sm:min-h-0 text-accent hover:underline">
                                        {row.username}
                                    </Link>
                                </TableCell>
                                <TableCell className="tabular-nums">{row.problems}</TableCell>
                                <TableCell className="whitespace-nowrap text-muted-foreground">
                                    {fmt(row.window_start)} – {fmt(row.window_end)}
                                </TableCell>
                                <TableCell className="tabular-nums font-medium">{formatScore(row.score)}</TableCell>
                                <TableCell>{t(row.status)}</TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            )}
        </div>
    );
}