'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { Organization } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { Link } from '@/navigation';
import { useState } from 'react';
import { useDebounce } from '@/hooks/useDebounce';
import {
    Users,
    Search,
    Building2,
    RotateCcw,
    SlidersHorizontal,
    TrendingUp
} from 'lucide-react';
import { plainText } from '@/lib/plainText';
import { formatPoints } from '@/lib/organizationView';
import { PaginationBar, PAGE_SIZE_OPTIONS } from '@/components/ui/PaginationBar';
import { SuggestEntry } from '@/components/common/SuggestEntry';
import { useAuth } from '@/components/providers/AuthProvider';
import { EarlierOrganizationRequests, PendingOrganizations } from '@/components/organization/PendingOrganizations';
import { RoleBadge } from '@/components/organization/RoleBadge';
import { CountBadge } from '@/components/ui/CountBadge';
import { useBadges, waitingIn } from '@/lib/badges';

const ROLES = ['admin', 'deputy', 'member'];

export default function OrganizationsListPage() {
    const t = useTranslations('Organizations');
    const tCommon = useTranslations('Common');
    const { user } = useAuth();
    const [page, setPage] = useState(1);
    const [pageSize, setPageSize] = useState(PAGE_SIZE_OPTIONS[1]);
    const [search, setSearch] = useState('');
    const debouncedSearch = useDebounce(search, 300);

    const { data, isLoading } = useQuery({
        queryKey: ['organizations', page, pageSize, debouncedSearch],
        queryFn: async () => {
            const params = new URLSearchParams({
                page: page.toString(),
                page_size: pageSize.toString(),
                search: debouncedSearch,
            });
            const res = await api.get<{ data: Organization[]; total: number }>(`/organizations?${params.toString()}`);
            return res.data;
        }
    });

    const organizations = data?.data || [];
    const mine = [...(user?.organizations ?? [])].sort((a, b) => ROLES.indexOf(a.role) - ROLES.indexOf(b.role) || a.name.localeCompare(b.name));
    const badges = useBadges();

    return (
        <div className="max-w-7xl mx-auto space-y-4 lg:mt-4 pb-20">
            <div className="flex flex-col md:flex-row justify-between md:items-end gap-3 md:gap-6">
                <header className="space-y-2">
                    <h1 className="text-2xl md:text-5xl font-semibold tracking-tight md:tracking-tighter flex items-center gap-2.5 md:gap-4">
                        <Building2 className="text-primary size-7 md:size-12" />
                        {t('title') || 'Organizations'}
                    </h1>
                    <p className="text-muted-foreground font-medium opacity-80">{t('subtitle')}</p>
                </header>

                <SuggestEntry kind="organization" popover />
            </div>

            {user && (
                <section id="mine" aria-labelledby="mine-title" className="scroll-mt-20 space-y-3 rounded-md border bg-card p-4 shadow-sm md:p-6">
                    <h2 id="mine-title" className="font-semibold">{t('yourOrganizations')}</h2>
                    <PendingOrganizations />
                    {mine.length === 0 ? <p className="text-sm text-muted-foreground">{t('yoursEmpty')}</p> : (
                        <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
                            {mine.map(org => {
                                const count = waitingIn(badges?.organizations.find(o => o.id === org.id));
                                return (
                                    <li key={org.id}>
                                        {/* Whoever runs it comes for what waits. */}
                                        <Link
                                            href={`/organization/${org.id}-${org.slug}${count > 0 ? '/manage' : ''}`}
                                            className="flex min-h-11 items-center gap-2 rounded-md border bg-muted/30 px-4 py-2 text-sm font-medium transition-colors hover:border-primary/30 hover:text-primary"
                                        >
                                            <Building2 size={16} className="shrink-0" aria-hidden />
                                            <span className="min-w-0 flex-1 [overflow-wrap:anywhere]">{org.name}</span>
                                            <RoleBadge role={org.role} />
                                            <CountBadge count={count} label={t('waiting', { count })} />
                                        </Link>
                                    </li>
                                );
                            })}
                        </ul>
                    )}
                    <EarlierOrganizationRequests />
                </section>
            )}

            {/* Search Bar */}
            <div className="grid grid-cols-1 gap-4 p-6 rounded-md bg-card border shadow-sm">
                <div className="col-span-full flex items-center justify-between gap-3">
                    <div className="flex items-center gap-3">
                        <SlidersHorizontal size={20} className="text-muted-foreground" />
                        <h2 className="text-xs font-semibold text-primary">{tCommon('filters')}</h2>
                    </div>
                    <button
                        type="button"
                        onClick={() => {
                            setSearch('');
                            setPage(1);
                        }}
                        className="h-8 px-4 rounded-md bg-muted/30 border hover:bg-muted font-medium text-xs flex items-center gap-2 transition-colors"
                    >
                        <RotateCcw size={14} /> {tCommon('reset')}
                    </button>
                </div>
                <div className="space-y-2">
                    <label htmlFor="organizations-search" className="text-xs font-medium text-muted-foreground ml-1">{tCommon('search')}</label>
                    <div className="relative">
                        <Search className="absolute left-4 top-1/2 -translate-y-1/2 text-muted-foreground/40" size={16} />
                        <input
                            id="organizations-search"
                            type="text"
                            placeholder={t('searchPlaceholder')}
                            className="w-full h-11 sm:h-9 bg-muted/30 border border-transparent rounded-md pl-12 pr-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none"
                            value={search}
                            onChange={(e) => { setSearch(e.target.value); setPage(1); }}
                        />
                    </div>
                </div>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
                {isLoading ? (
                    Array.from({ length: 6 }).map((_, i) => (
                        <Skeleton key={i} className="h-48 rounded-md" />
                    ))
                ) : (
                    organizations.map((org) => (
                        <Link
                            key={org.id}
                            href={`/organization/${org.id}-${org.slug}`}
                            className="group block"
                        >
                            <div className="bg-card border rounded-md p-4 shadow-sm hover:border-primary/30 transition-all h-full flex flex-col">
                                <div className="flex items-start justify-between mb-6">
                                    {org.logo_override_image ? (
                                        <img src={org.logo_override_image} alt="" className="w-16 h-16 rounded-md object-cover bg-muted" />
                                    ) : (
                                        <div className="w-16 h-16 rounded-md bg-muted flex items-center justify-center text-primary font-semibold text-2xl">
                                            {org.name[0]?.toUpperCase()}
                                        </div>
                                    )}
                                    <div className="flex gap-2">
                                        {org.is_open && (
                                            <div className="px-3 py-1.5 rounded-xl bg-success/10 text-success border border-success/20">
                                                <span className="text-xs font-medium ">{t('open')}</span>
                                            </div>
                                        )}
                                        {org.is_unlisted && (
                                            <div className="px-3 py-1.5 rounded-xl bg-muted text-muted-foreground border border-transparent">
                                                <span className="text-xs font-medium ">{t('unlisted')}</span>
                                            </div>
                                        )}
                                    </div>
                                </div>

                                <div className="flex-1">
                                    <h3 className="text-xl font-semibold tracking-tight group-hover:text-primary transition-colors mb-2">
                                        {org.name}
                                    </h3>
                                    {org.short_name && (
                                        <p className="text-xs font-mono text-muted-foreground mb-4">
                                            {org.short_name}
                                        </p>
                                    )}
                                    {org.about && (
                                        <p className="text-sm text-muted-foreground line-clamp-2">
                                            {/* Two lines show; the text itself has no limit. */}
                                            {plainText(org.about.slice(0, 1000))}
                                        </p>
                                    )}
                                </div>

                                <div className="flex items-center gap-4 mt-6 pt-6 border-t border-muted/50">
                                    <div className="flex items-center gap-2 text-muted-foreground">
                                        <Users size={16} />
                                        <span className="text-sm font-medium">{org.member_count}</span>
                                        <span className="text-xs font-medium">{t('members')}</span>
                                    </div>
                                    <div className="flex items-center gap-2 text-muted-foreground" title={t('performancePoints')}>
                                        <TrendingUp size={16} />
                                        <span className="text-sm font-medium">{formatPoints(org.performance_points)}</span>
                                        <span className="text-xs font-medium">{t('pp')}</span>
                                    </div>
                                </div>
                            </div>
                        </Link>
                    ))
                )}
            </div>

            {!isLoading && organizations.length === 0 && (
                <div className="text-center py-20">
                    <Building2 size={64} className="mx-auto text-muted-foreground opacity-20 mb-4" />
                    <p className="text-muted-foreground font-medium">{t('noneFound')}</p>
                </div>
            )}

            <PaginationBar
                page={page}
                onPageChange={setPage}
                total={data?.total}
                pageSize={pageSize}
                onPageSizeChange={size => { setPageSize(size); setPage(1); }}
            />
        </div>
    );
}
