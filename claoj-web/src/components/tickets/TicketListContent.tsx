'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { Ticket } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { Badge } from '@/components/ui/Badge';
import { Link } from '@/navigation';
import { useEffect, useState } from 'react';
import {
    Ticket as TicketIcon,
    Plus,
    Search,
    Clock,
    RefreshCw,
    AlertCircle,
    CheckCircle2,
    XCircle,
    ArrowLeft
} from 'lucide-react';
import { cn } from '@/lib/utils';
import { ticketStatus } from '@/lib/ticketStatus';
import { PaginationBar, PAGE_SIZE_OPTIONS } from '@/components/ui/PaginationBar';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import { useAuth } from '@/components/providers/AuthProvider';
import { useRouter } from '@/navigation';

dayjs.extend(relativeTime);

/**
 * The ticket list. `/tickets` shows the caller's tickets; the problem page's
 * `/problem/<code>/tickets` (v1 ProblemTicketListView) sets `problem` to show
 * that problem's tickets, which the API gates per viewer.
 */
export default function TicketListContent({ problem }: { problem?: string } = {}) {
    const t = useTranslations('Ticket');
    const router = useRouter();
    const { user, loading } = useAuth();
    const [page, setPage] = useState(1);
    const [pageSize, setPageSize] = useState(PAGE_SIZE_OPTIONS[1]);
    const [search, setSearch] = useState('');
    const [statusFilter, setStatusFilter] = useState<'all' | 'open' | 'closed'>('all');

    const isAuthenticated = !!user;

    const { data, isLoading } = useQuery({
        queryKey: ['tickets', problem, page, pageSize, search, statusFilter],
        queryFn: async () => {
            const params = new URLSearchParams({
                page: page.toString(),
                page_size: pageSize.toString(),
                search,
                status: statusFilter !== 'all' ? statusFilter : '',
                ...(problem ? { problem } : {}),
            });
            const res = await api.get<{ items: Ticket[]; total: number }>(`/tickets?${params.toString()}`);
            return res.data;
        },
        enabled: isAuthenticated
    });

    const tickets = data?.items || [];

    // The session is restored asynchronously: redirecting on the first render
    // bounced signed-in users to /login before `user` arrived.
    useEffect(() => {
        if (!loading && !user) router.push('/login');
    }, [loading, user, router]);

    if (loading || !isAuthenticated) {
        return (
            <div className="max-w-5xl mx-auto space-y-6 mt-4 pb-20">
                <Skeleton className="h-12 w-64 rounded-xl" />
                <Skeleton className="h-24 rounded-md" />
                <Skeleton className="h-96 rounded-md" />
            </div>
        );
    }

    const newTicketHref = problem
        ? `/ticket/create?problem=${encodeURIComponent(problem)}`
        : '/ticket/create';

    return (
        <div className="max-w-5xl mx-auto space-y-8 mt-4 pb-20">
            <div className="flex flex-col md:flex-row justify-between md:items-end gap-3 md:gap-6">
                <header className="space-y-2">
                    {problem && (
                        <Link
                            href={`/problem/${problem}`}
                            className="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-primary transition-colors"
                        >
                            <ArrowLeft size={14} />
                            {t('backToProblem')}
                        </Link>
                    )}
                    <h1 className="text-2xl md:text-5xl font-semibold tracking-tight md:tracking-tighter flex items-center gap-2.5 md:gap-4">
                        <TicketIcon className="text-primary size-7 md:size-12" />
                        {problem ? t('problemTicketsTitle', { code: problem }) : (t('title') || 'Support Tickets')}
                    </h1>
                    <p className="text-muted-foreground font-medium opacity-80">{t('subtitle')}</p>
                </header>

                <Link
                    href={newTicketHref}
                    className="px-6 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors flex items-center gap-2 "
                >
                    <Plus size={18} />
                    {t('new')}
                </Link>
            </div>

            {/* Filters */}
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4 p-6 rounded-md bg-card border shadow-sm">
                <div className="space-y-2">
                    <label htmlFor="ticket-list-search" className="text-xs font-medium text-muted-foreground ml-1">{t('search')}</label>
                    <div className="relative">
                        <Search className="absolute left-4 top-1/2 -translate-y-1/2 text-muted-foreground/40" size={16} />
                        <input
                            id="ticket-list-search"
                            type="text"
                            placeholder={t('searchPlaceholder')}
                            className="w-full h-12 bg-muted/30 border border-transparent rounded-md pl-12 pr-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:bg-background focus:border-muted-foreground/10 transition-all outline-none"
                            value={search}
                            onChange={(e) => { setSearch(e.target.value); setPage(1); }}
                        />
                    </div>
                </div>

                <div className="space-y-2">
                    <span id="ticket-list-status-group" className="text-xs font-medium text-muted-foreground ml-1">{t('status')}</span>
                    <div role="group" aria-labelledby="ticket-list-status-group" className="flex gap-2">
                        <button
                            onClick={() => setStatusFilter('all')}
                            className={cn(
                                "flex-1 h-12 rounded-md text-xs font-medium border transition-all",
                                statusFilter === 'all'
                                    ? "bg-primary text-primary-foreground border-primary "
                                    : "bg-muted/30 hover:bg-muted border-transparent"
                            )}
                        >
                            {t('allOption')}
                        </button>
                        <button
                            onClick={() => setStatusFilter('open')}
                            className={cn(
                                "flex-1 h-12 rounded-md text-xs font-medium border transition-all",
                                statusFilter === 'open'
                                    ? "bg-primary text-primary-foreground border-primary "
                                    : "bg-muted/30 hover:bg-muted border-transparent"
                            )}
                        >
                            {t('open')}
                        </button>
                        <button
                            onClick={() => setStatusFilter('closed')}
                            className={cn(
                                "flex-1 h-12 rounded-md text-xs font-medium border transition-all",
                                statusFilter === 'closed'
                                    ? "bg-primary text-primary-foreground border-primary "
                                    : "bg-muted/30 hover:bg-muted border-transparent"
                            )}
                        >
                            {t('closed')}
                        </button>
                    </div>
                </div>

                <div className="flex items-end">
                    <button
                        onClick={() => {
                            setSearch('');
                            setStatusFilter('all');
                            setPage(1);
                        }}
                        className="w-full h-12 rounded-md bg-muted/50 hover:bg-muted font-medium text-xs flex items-center justify-center gap-2 transition-all"
                    >
                        <RefreshCw size={14} /> {t('resetButton')}
                    </button>
                </div>
            </div>

            {/* Ticket List */}
            <div className="space-y-4">
                {isLoading ? (
                    Array.from({ length: 5 }).map((_, i) => (
                        <Skeleton key={i} className="h-32 rounded-md" />
                    ))
                ) : (
                    tickets.map((ticket) => {
                        const status = ticketStatus(ticket);
                        return (
                        <Link
                            key={ticket.id}
                            href={`/ticket/${ticket.id}`}
                            className="group block bg-card border rounded-md p-6 hover:border-primary/30 transition-all"
                        >
                            <div className="flex items-start justify-between gap-4">
                                <div className="flex-1">
                                    <div className="flex items-center gap-3 mb-2">
                                        {status === 'open' ? (
                                            <AlertCircle size={20} className="text-warning flex-shrink-0" />
                                        ) : status === 'resolved' ? (
                                            <CheckCircle2 size={20} className="text-success flex-shrink-0" />
                                        ) : (
                                            <XCircle size={20} className="text-muted-foreground flex-shrink-0" />
                                        )}
                                        <h3 className="text-xl font-semibold tracking-tight group-hover:text-primary transition-colors">
                                            {ticket.title}
                                        </h3>
                                    </div>
                                    <div className="flex flex-wrap items-center gap-4 mt-4">
                                        <div className="flex items-center gap-2 text-muted-foreground">
                                            <Clock size={14} />
                                            <span className="text-xs font-medium ">{t('createdLabel', { time: dayjs(ticket.created).fromNow() })}</span>
                                        </div>
                                    </div>
                                </div>
                                <div className="flex-shrink-0">
                                    {status === 'resolved' ? (
                                        <Badge className="text-xs font-medium bg-success/10 text-success border-success/20">
                                            <CheckCircle2 size={12} className="inline mr-1" /> {t('resolved')}
                                        </Badge>
                                    ) : status === 'open' ? (
                                        <Badge className="text-xs font-medium bg-warning/10 text-amber-500 border-warning/20">
                                            {t('open')}
                                        </Badge>
                                    ) : (
                                        <Badge variant="secondary" className="text-xs font-medium ">
                                            {t('closed')}
                                        </Badge>
                                    )}
                                </div>
                            </div>
                        </Link>
                        );
                    })
                )}
            </div>

            {!isLoading && tickets.length === 0 && (
                <div className="text-center py-20 border-2 border-dashed rounded-md">
                    <TicketIcon size={64} className="mx-auto text-muted-foreground opacity-20 mb-4" />
                    <h3 className="text-xl font-semibold mb-2">{t('noTicketsFound')}</h3>
                    <p className="text-muted-foreground mb-6">{t('noTicketsDescription')}</p>
                    <Link
                        href={newTicketHref}
                        className="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors"
                    >
                        <Plus size={18} />
                        {t('create')}
                    </Link>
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