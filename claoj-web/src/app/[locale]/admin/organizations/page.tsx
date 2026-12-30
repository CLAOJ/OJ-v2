'use client';

import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { adminOrganizationApi } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/apiError';
import { Badge } from '@/components/ui/Badge';
import { Skeleton } from '@/components/ui/Skeleton';
import { ErrorState } from '@/components/ui/ErrorState';
import { Link } from '@/navigation';
import { useListParams } from '@/hooks/useListParams';
import { useDebounce } from '@/hooks/useDebounce';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { DissolvedOrganizations } from '@/components/admin/DissolvedOrganizations';
import OrganizationEditModal from '@/components/admin/OrganizationEditModal';
import { formatPts } from '@/lib/utils';
import {
    Search,
    Database,
    Plus,
    Users,
    Edit,
    ExternalLink
} from 'lucide-react';

const FILTER_KEYS = ['search'] as const;
const PAGE_SIZE = 50;

export default function AdminOrganizationsPage() {
    const t = useTranslations('Admin');
    // undefined = closed, null = create, number = edit that organization.
    const [modalOrgId, setModalOrgId] = useState<number | null | undefined>(undefined);

    const { page, filters, setFilters, setPage } = useListParams(FILTER_KEYS);
    const search = useDebounce(filters.search ?? '', 300);

    const { data, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['admin-organizations', page, search],
        queryFn: async () => (await adminOrganizationApi.list(page, PAGE_SIZE, search)).data,
    });

    const organizations = data?.data || [];

    return (
        <div className="space-y-6">
            <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
                <div>
                    <h1 className="text-3xl font-bold flex items-center gap-3">
                        <Database className="text-primary" size={32} />
                        {t('organizations.title')}
                    </h1>
                    <p className="text-muted-foreground mt-1">{t('organizations.subtitle')}</p>
                </div>

                <div className="flex gap-3">
                    <div className="relative w-full md:w-80">
                        <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                        <input
                            type="text"
                            placeholder={t('organizations.searchPlaceholder')}
                            aria-label={t('organizations.searchPlaceholder')}
                            className="w-full h-10 pl-10 pr-4 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                            value={filters.search ?? ''}
                            onChange={(e) => setFilters({ search: e.target.value })}
                        />
                    </div>
                    <button
                        onClick={() => setModalOrgId(null)}
                        className="px-4 py-2 rounded-xl bg-primary text-primary-foreground hover:bg-primary/90 transition-colors flex items-center gap-2 font-medium"
                    >
                        <Plus size={18} /> {t('common.create')}
                    </button>
                </div>
            </div>

            <DissolvedOrganizations />

            {isError && !data ? (
                <ErrorState
                    message={apiErrorMessage(error, t('organizations.loadListFailed'))}
                    onRetry={() => refetch()}
                />
            ) : isLoading ? (
                <div className="space-y-4">
                    {[1, 2, 3].map(i => <Skeleton key={i} className="h-20 rounded-md" />)}
                </div>
            ) : (
                <div className="grid gap-4">
                    {organizations.length === 0 ? (
                        <div className="text-center py-12 rounded-md border border-dashed bg-muted/30">
                            <Database size={48} className="mx-auto text-muted-foreground opacity-20" />
                            <p className="text-muted-foreground mt-4">{t('organizations.noOrgsFound')}</p>
                        </div>
                    ) : (
                        organizations.map((org) => (
                            <div key={org.id} className="bg-card rounded-md p-4 sm:p-6 border hover:border-primary/30 hover:shadow-lg transition-all">
                                <div className="flex flex-wrap items-center justify-between gap-3">
                                    <button type="button" onClick={() => setModalOrgId(org.id)} className="flex items-center gap-4 min-w-0 flex-1 max-sm:basis-full text-left">
                                        <div className="w-12 h-12 rounded-xl bg-primary/10 flex items-center justify-center text-primary font-bold text-lg overflow-hidden shrink-0">
                                            {org.logo_override_image ? (
                                                <img src={org.logo_override_image} alt="" className="w-full h-full object-cover" />
                                            ) : org.name[0].toUpperCase()}
                                        </div>
                                        <div>
                                            <h3 className="font-bold text-lg hover:text-primary transition-colors">{org.name}</h3>
                                            <div className="text-sm text-muted-foreground mt-1 flex flex-wrap items-center gap-x-3">
                                                <span className="font-mono text-xs">{org.slug}</span>
                                                <span className="max-sm:hidden text-muted-foreground">|</span>
                                                <div className="flex items-center gap-1">
                                                    <Users size={14} />
                                                    {t('organizations.memberCount', { count: org.member_count })}
                                                </div>
                                                <span className="max-sm:hidden text-muted-foreground">|</span>
                                                <span>{t('organizations.pointsShort', { points: formatPts(org.performance_points) })}</span>
                                            </div>
                                        </div>
                                    </button>
                                    <div className="flex items-center gap-2">
                                        {org.is_open && (
                                            <Badge variant="success" className="text-xs">{t('organizations.openBadge')}</Badge>
                                        )}
                                        {org.is_unlisted && (
                                            <Badge variant="secondary" className="text-xs">{t('organizations.unlistedBadge')}</Badge>
                                        )}
                                        <Link
                                            href={`/organization/${org.id}`}
                                            className="p-1.5 min-h-10 min-w-10 sm:min-h-0 sm:min-w-0 max-sm:inline-flex max-sm:items-center max-sm:justify-center hover:bg-primary/10 text-primary rounded-lg transition-colors"
                                            title={t('organizations.viewTitle')}
                                        >
                                            <ExternalLink size={18} />
                                        </Link>
                                        <button
                                            onClick={() => setModalOrgId(org.id)}
                                            className="p-1.5 min-h-10 min-w-10 sm:min-h-0 sm:min-w-0 max-sm:inline-flex max-sm:items-center max-sm:justify-center hover:bg-primary/10 text-primary rounded-lg transition-colors"
                                            title={t('organizations.editTitle')}
                                        >
                                            <Edit size={18} />
                                        </button>
                                    </div>
                                </div>
                            </div>
                        ))
                    )}
                </div>
            )}

            <PaginationBar page={page} onPageChange={setPage} total={data?.total} pageSize={PAGE_SIZE} />

            {modalOrgId !== undefined && (
                <OrganizationEditModal
                    organizationId={modalOrgId}
                    onClose={() => setModalOrgId(undefined)}
                />
            )}
        </div>
    );
}
