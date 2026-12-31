'use client';

import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import {
    OrganizationDetail,
    OrganizationMember,
    OrganizationProblemRow,
    OrganizationContestRow,
    PaginatedList,
    Submission,
} from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { Badge } from '@/components/ui/Badge';
import Markdown from '@/components/common/Markdown';
import { PaginationBar, PAGE_SIZE_OPTIONS } from '@/components/ui/PaginationBar';
import { SortableHeader } from '@/components/ui/SortableHeader';
import { toggleSort } from '@/lib/listSort';
import {
    DEFAULT_MEMBER_SORT,
    DEFAULT_PROBLEM_SORT,
    formatPoints,
    parseOrgTab,
    type OrgMemberSort,
    type OrgProblemSort,
    type OrgTab,
} from '@/lib/organizationView';
import { Link, useRouter, usePathname } from '@/navigation';
import { useState, use, useEffect } from 'react';
import { useSearchParams } from 'next/navigation';
import { isAxiosError } from 'axios';
import { parseLeadingId } from '@/utils/route';
import {
    Building2,
    Users,
    UserPlus,
    UserCheck,
    Shield,
    Crown,
    TrendingUp,
    Hash,
    ArrowLeft,
    Puzzle,
    Trophy,
    List,
    Lock,
    Settings,
    FilePlus
} from 'lucide-react';
import { cn, getRankColor, getStatusVariant, formatPts } from '@/lib/utils';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import { motion } from 'framer-motion';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { toast } from 'sonner';
import { InvitationAnswer } from '@/components/organization/InvitationAnswer';
import { LeaveButton } from '@/components/organization/LeaveButton';
import { LockedProblemButton } from '@/components/organization/LockedProblemButton';
import { OrganizationPosts } from '@/components/organization/OrganizationPosts';
import { RoleBadge } from '@/components/organization/RoleBadge';
import { CountBadge } from '@/components/ui/CountBadge';
import { useBadges, waitingIn } from '@/lib/badges';
import { formatDate } from '@/lib/date';
import { isUnknown, organizationApi, organizationError } from '@/lib/organizations';

dayjs.extend(relativeTime);

const TAB_PAGE_SIZE = PAGE_SIZE_OPTIONS[1];

/** Empty-list placeholder shared by every organization tab. */
function EmptyState({ icon, text }: { icon: React.ReactNode; text: string }) {
    return (
        <div className="text-center py-20 text-muted-foreground border-2 border-dashed rounded-md">
            <div className="mx-auto mb-4 opacity-10 flex justify-center">{icon}</div>
            <p className="font-medium">{text}</p>
        </div>
    );
}

/** Shown when one of the member-only tabs answers 403. */
function MembersOnly() {
    const t = useTranslations('Organization');
    return (
        <div className="text-center py-20 text-muted-foreground border-2 border-dashed rounded-md">
            <Lock size={48} className="mx-auto mb-4 opacity-10" />
            <p className="font-medium">{t('membersOnly')}</p>
            <p className="text-sm opacity-70 mt-1">{t('membersOnlyHint')}</p>
        </div>
    );
}

interface MemberTableProps {
    members: OrganizationMember[];
    /** The member tab sorts server-side; the admins tab keeps its own order. */
    sort?: { sort: OrgMemberSort; order: 'asc' | 'desc' };
    onSort?: (column: OrgMemberSort) => void;
}

function MemberTable({ members, sort, onSort }: MemberTableProps) {
    const t = useTranslations('Organization');
    const sortable = !!sort && !!onSort;
    const sortProps = (column: OrgMemberSort) => ({
        active: sort?.sort === column,
        order: sort?.order ?? 'desc',
        onClick: () => onSort?.(column),
    });

    return (
        <div className="bg-card border rounded-md overflow-hidden">
            <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-muted/30 border-b">
                            <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground">#</th>
                            <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground">{t('member')}</th>
                            {sortable ? (
                                <>
                                    <SortableHeader label={t('rating')} className="text-center w-32" {...sortProps('rating')} />
                                    <SortableHeader label={t('solved')} className="text-center w-32" {...sortProps('problem_count')} />
                                    <SortableHeader label={t('points')} className="text-center w-32" {...sortProps('points')} />
                                    <SortableHeader label={t('pp')} className="text-center w-32" {...sortProps('performance_points')} />
                                </>
                            ) : (
                                <>
                                    <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center w-32">{t('rating')}</th>
                                    <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center w-32">{t('solved')}</th>
                                    <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center w-32">{t('points')}</th>
                                    <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center w-32">{t('pp')}</th>
                                </>
                            )}
                            <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-right w-32">{t('role')}</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-muted/50">
                        {members.map((member, index) => (
                            <tr key={member.id} className="hover:bg-muted/10 transition-colors">
                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-sm font-mono text-muted-foreground">{index + 1}</td>
                                <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                    <Link href={`/user/${member.username}`} className="flex items-center gap-3 group outline-none">
                                        <div className="w-9 h-9 shrink-0 rounded-xl bg-muted flex items-center justify-center text-primary font-medium text-xs">
                                            {(member.display_name || member.username)[0]?.toUpperCase()}
                                        </div>
                                        <div className="flex flex-col">
                                            <span data-name className="font-medium text-sm group-hover:text-primary transition-colors">
                                                {member.display_name || member.username}
                                            </span>
                                            <span className="text-xs font-mono text-muted-foreground opacity-60">@{member.username}</span>
                                        </div>
                                    </Link>
                                </td>
                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center">
                                    <span className={cn('text-sm font-medium', getRankColor(member.rating))}>
                                        {member.rating ?? '-'}
                                    </span>
                                </td>
                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center text-sm font-medium">{member.problem_count}</td>
                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center text-sm font-medium">{formatPoints(member.points)}</td>
                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center text-sm font-semibold text-primary">{formatPoints(member.performance_points)}</td>
                                <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-right">
                                    {member.role === 'admin' || member.role === 'deputy' ? <RoleBadge role={member.role} />
                                        : <span className="text-xs text-muted-foreground">{t('member')}</span>}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </div>
    );
}

export default function OrganizationPageContent({
    params,
    initial,
    children,
}: {
    params: Promise<{ id: string }>;
    /** Anonymous server fetch; the viewer's own view is refetched on mount. */
    initial?: OrganizationDetail | null;
    /** Server-rendered list of public contests; the contests tab already shows them. */
    children?: React.ReactNode;
}) {
    const { id: idParam } = use(params);
    const id = parseLeadingId(idParam);
    const t = useTranslations('Organization');
    const tCommon = useTranslations('Common');
    const router = useRouter();
    const pathname = usePathname();
    const searchParams = useSearchParams();
    const { user, refresh } = useAuth();
    const badge = useBadges()?.organizations.find(o => o.id === Number(id));
    // Deep-linkable tabs: ?tab=problems etc. Read once on mount, then the URL
    // follows every tab change (same pattern as the contest page).
    const [activeTab, setActiveTab] = useState<OrgTab>(() => parseOrgTab(searchParams.get('tab')));
    const [memberSort, setMemberSort] = useState<{ sort: OrgMemberSort; order: 'asc' | 'desc' }>(DEFAULT_MEMBER_SORT);
    const [problemSort, setProblemSort] = useState<{ sort: OrgProblemSort; order: 'asc' | 'desc' }>(DEFAULT_PROBLEM_SORT);
    const [tabPage, setTabPage] = useState(1);
    const [tabPageSize, setTabPageSize] = useState(TAB_PAGE_SIZE);
    const [showRequestForm, setShowRequestForm] = useState(false);
    const [reason, setReason] = useState('');
    const queryClient = useQueryClient();

    // Back/forward changes the query string without remounting; follow it.
    useEffect(() => {
        setActiveTab(parseOrgTab(searchParams.get('tab')));
    }, [searchParams]);

    const isAuthenticated = !!user;

    const selectTab = (tab: OrgTab) => {
        setActiveTab(tab);
        setTabPage(1);
        const next = new URLSearchParams(searchParams.toString());
        next.set('tab', tab);
        router.replace(`${pathname}?${next.toString()}`, { scroll: false });
    };

    // The server copy is in the default member order only; other sorts are new
    // query keys and must not be seeded with it.
    const defaultSort = memberSort.sort === DEFAULT_MEMBER_SORT.sort && memberSort.order === DEFAULT_MEMBER_SORT.order;
    const { data: org, isLoading: orgLoading, error: orgError } = useQuery({
        queryKey: ['organization', id, memberSort.sort, memberSort.order],
        queryFn: async () => {
            const res = await api.get<OrganizationDetail>(`/organization/${id}`, {
                params: { sort: memberSort.sort, order: memberSort.order },
            });
            return res.data;
        },
        initialData: defaultSort ? initial ?? undefined : undefined,
        initialDataUpdatedAt: 0,
    });
    const introduction = !!org?.viewer_introduction;
    const mayList = !!org && !introduction;

    const problemsQuery = useQuery({
        queryKey: ['organization-problems', id, tabPage, tabPageSize, problemSort.sort, problemSort.order],
        queryFn: async () => {
            const res = await api.get<PaginatedList<OrganizationProblemRow>>(`/organization/${id}/problems`, {
                params: { page: tabPage, page_size: tabPageSize, sort: problemSort.sort, order: problemSort.order },
            });
            return res.data;
        },
        enabled: mayList && activeTab === 'problems',
    });

    const contestsQuery = useQuery({
        queryKey: ['organization-contests', id, tabPage, tabPageSize],
        queryFn: async () => {
            const res = await api.get<PaginatedList<OrganizationContestRow>>(`/organization/${id}/contests`, {
                params: { page: tabPage, page_size: tabPageSize },
            });
            return res.data;
        },
        enabled: mayList && activeTab === 'contests',
    });

    const submissionsQuery = useQuery({
        queryKey: ['organization-submissions', id, tabPage, tabPageSize],
        queryFn: async () => {
            const res = await api.get<PaginatedList<Submission>>(`/organization/${id}/submissions`, {
                params: { page: tabPage, page_size: tabPageSize },
            });
            return res.data;
        },
        enabled: mayList && activeTab === 'submissions',
    });

    const joinMutation = useMutation({
        mutationFn: async () => {
            const res = await api.post(`/organization/${id}/join`);
            return res.data;
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['organization', id] });
            void refresh();
        },
        onError: error => toast.error(organizationError(error, t, t('joinFailed'))),
    });

    const withdrawMutation = useMutation({
        mutationFn: () => organizationApi.withdrawRequest(Number(id)),
        onError: error => toast.error(organizationError(error, t, t('withdrawFailed'))),
        onSettled: () => queryClient.invalidateQueries({ queryKey: ['organization', id] }),
    });

    const requestMutation = useMutation({
        mutationFn: async (reason: string) => {
            const res = await api.post(`/organization/${id}/request`, { reason });
            return res.data as { joined?: boolean };
        },
        onSuccess: ({ joined }) => {
            setShowRequestForm(false);
            setReason('');
            toast.success(t(joined ? 'invitation.accepted' : 'requestSent'));
            queryClient.invalidateQueries({ queryKey: ['organization', id] });
            if (joined) void refresh();
        },
        onError: error => toast.error(organizationError(error, t, t('requestFailed'))),
    });

    // Unlisted members are absent from `members`, so use the viewer flags.
    const isMember = org?.viewer_is_member ?? false;
    const isOrgAdmin = org?.viewer_is_admin ?? false;
    const requestPending = org?.viewer_request?.state === 'P';
    const runsIt = isOrgAdmin || !!org?.viewer_is_deputy;
    const invitation = isMember ? null : org?.viewer_invitation;
    const invited = invitation?.state === 'waiting';
    // For who runs it, managing comes first.
    const joinStyle = runsIt ? 'border hover:bg-muted' : 'bg-primary text-primary-foreground hover:bg-primary/90';

    const canCreateProblem = !!org?.viewer_rights?.problems;
    const canCreateContest = !!org?.viewer_rights?.contests;
    const handleJoin = () => {
        if (!isAuthenticated) {
            router.push('/login');
            return;
        }
        joinMutation.mutate();
    };

    const handleRequest = (e: React.FormEvent) => {
        e.preventDefault();
        if (!reason.trim()) {
            return;
        }
        requestMutation.mutate(reason.trim());
    };

    if (orgLoading) {
        return (
            <div className="max-w-7xl mx-auto space-y-4 lg:mt-4 pb-20">
                <Skeleton className="h-64 rounded-md" />
                <Skeleton className="h-96 rounded-md" />
            </div>
        );
    }

    const currentQuery =
        activeTab === 'problems' ? problemsQuery : activeTab === 'contests' ? contestsQuery : activeTab === 'submissions' ? submissionsQuery : null;
    // The copy from before the viewer lost access is not theirs to see any more.
    if (!org || isUnknown(orgError) || (mayList && isUnknown(currentQuery?.error))) {
        return (
            <div className="max-w-2xl mx-auto text-center py-20">
                <Building2 size={64} className="mx-auto text-muted-foreground opacity-20 mb-4" />
                <h2 className="text-2xl font-semibold mb-2">{t('notFound')}</h2>
                <p className="text-muted-foreground mb-6">{t('notFoundDesc')}</p>
                <Link
                    href="/organizations"
                    className="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors"
                >
                    <ArrowLeft size={18} />
                    {t('backToOrganizations')}
                </Link>
            </div>
        );
    }

    const base = `/organization/${org.id}-${org.slug}`;
    const tabButton = (tab: OrgTab, icon: React.ReactNode, label: string) => (
        <button
            onClick={() => selectTab(tab)}
            className={cn(
                'flex items-center gap-2 px-4 py-3 rounded text-sm font-medium transition-all flex-1 justify-center whitespace-nowrap',
                activeTab === tab ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:bg-muted'
            )}
        >
            {icon}
            {label}
        </button>
    );

    const needsTab = activeTab === 'problems' || activeTab === 'contests' || activeTab === 'submissions';
    const tabForbidden =
        needsTab && isAxiosError(currentQuery?.error) && currentQuery?.error.response?.status === 403;

    return (
        <div className="max-w-7xl mx-auto space-y-8 mt-4 pb-20">
            {/* Back Button */}
            <Link
                href="/organizations"
                className="inline-flex items-center gap-2 text-sm font-medium text-muted-foreground hover:text-primary transition-colors"
            >
                <ArrowLeft size={16} />
                {t('backToOrganizations')}
            </Link>

            {/* Header Card */}
            <div className="bg-card border rounded-md p-4 md:p-6 shadow-sm overflow-hidden relative">
                <div className="absolute top-0 right-0 p-32 opacity-5 pointer-events-none">
                    <Building2 size={300} />
                </div>

                <div className="relative z-10">
                    <div className="flex flex-col md:flex-row items-start md:items-center justify-between gap-4 md:gap-6 mb-4 md:mb-8">
                        <div className="flex items-center gap-4 md:gap-6">
                            {org.logo_override_image ? (
                                <img src={org.logo_override_image} alt="" className="size-16 md:size-24 shrink-0 rounded-md object-cover bg-muted" />
                            ) : (
                                <div className="size-16 md:size-24 shrink-0 rounded-md bg-muted flex items-center justify-center text-primary font-semibold text-3xl md:text-5xl">
                                    {org.name[0]?.toUpperCase()}
                                </div>
                            )}
                            <div>
                                <h1 className="text-2xl md:text-5xl font-semibold tracking-tight md:tracking-tighter mb-1 md:mb-2 [overflow-wrap:anywhere]">{org.name}</h1>
                                {org.is_private && <Badge variant="secondary" className="mb-1 gap-1"><Lock size={12} aria-hidden />{t('privacy.badge')}</Badge>}
                                {org.short_name && (
                                    <p className="text-xs font-mono text-muted-foreground ">
                                        {org.short_name}
                                    </p>
                                )}
                            </div>
                        </div>

                        <div className="flex flex-wrap gap-3">
                            {runsIt && (
                                <Link
                                    href={`${base}/manage`}
                                    className="px-4 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors flex items-center gap-2"
                                >
                                    <Settings size={18} aria-hidden />
                                    {t('manage')}
                                    <CountBadge count={waitingIn(badge)} label={t('waitingCount', { count: waitingIn(badge) })} />
                                </Link>
                            )}
                            {/* v1 organization/home.html "Admin organization" (change_organization; admin panel is staff-only). */}
                            {!!(user?.is_staff || user?.is_admin) && hasPerm(user, 'judge.change_organization') && (
                                <Link
                                    href={`/admin/organizations?search=${encodeURIComponent(org.name)}`}
                                    className="px-4 py-3 rounded-xl border font-medium hover:bg-muted transition-colors flex items-center gap-2"
                                >
                                    <Settings size={18} />
                                    {t('adminOrganization')}
                                </Link>
                            )}
                            {canCreateProblem && (
                                <Link
                                    href={`/organization/${org.id}-${org.slug}/problem/new`}
                                    className="px-4 py-3 rounded-xl border font-medium hover:bg-muted transition-colors flex items-center gap-2"
                                >
                                    <FilePlus size={18} />
                                    {t('newProblem')}
                                </Link>
                            )}
                            {isOrgAdmin && !canCreateProblem && <LockedProblemButton href={`${base}/manage?ask=problems`} waiting={!!org.viewer_rights?.request} />}
                            {canCreateContest && (
                                <Link
                                    href={`/organization/${org.id}-${org.slug}/contest/new`}
                                    className="px-4 py-3 rounded-xl border font-medium hover:bg-muted transition-colors flex items-center gap-2"
                                >
                                    <Trophy size={18} />
                                    {t('newContest')}
                                </Link>
                            )}
                            {isAuthenticated && !isMember && !invited && org.is_open && !org.requests_paused && (
                                <button
                                    onClick={handleJoin}
                                    disabled={joinMutation.isPending}
                                    className={cn('px-6 py-3 rounded-xl font-medium transition-colors flex items-center gap-2 disabled:opacity-50', joinStyle)}
                                >
                                    <UserPlus size={18} />
                                    {t('joinOrganization')}
                                </button>
                            )}
                            {isMember && <LeaveButton organization={org} />}
                            {!org.is_open && !org.requests_paused && !isMember && !invited && !requestPending && isAuthenticated && (
                                <button
                                    onClick={() => setShowRequestForm(open => !open)}
                                    className={cn('px-6 py-3 rounded-xl font-medium transition-colors flex items-center gap-2', joinStyle)}
                                >
                                    <UserPlus size={18} />
                                    {t('requestJoin')}
                                </button>
                            )}
                            {!isMember && !isAuthenticated && !org.requests_paused && (
                                <Link href={`/login?next=${encodeURIComponent(base)}`} className="flex items-center gap-2 rounded-xl bg-primary px-6 py-3 font-medium text-primary-foreground transition-colors hover:bg-primary/90">
                                    <UserPlus size={18} aria-hidden />
                                    {t(org.is_open ? 'signInToJoin' : 'signInToRequest')}
                                </Link>
                            )}
                        </div>
                    </div>

                    {invitation && (
                        <section aria-labelledby="invited" className="mb-6 space-y-3 rounded-md border border-primary/40 bg-primary/5 p-4">
                            <p id="invited" className="font-medium">
                                {t(invited ? 'invitation.text' : 'invitation.expired', { user: invitation.invited_by, date: formatDate(invitation.expires_at, 'short') })}
                            </p>
                            {invited && <InvitationAnswer organizationId={org.id} onDeclined={() => { if (org.is_private) router.push('/organizations'); }} />}
                        </section>
                    )}
                    {org.requests_paused && !isMember && !invited && !requestPending && !runsIt && (
                        <p className="mb-6 rounded-md border bg-muted/30 p-4 text-sm">{t('pausedNotice')}</p>
                    )}
                    {(!org.is_open || org.requests_paused) && !isMember && requestPending && org.viewer_request && (
                        <section aria-label={t('requestPending')} className="mb-6 flex flex-wrap items-center gap-3 rounded-md border bg-muted/30 p-4">
                            <UserCheck size={20} aria-hidden className="shrink-0 text-primary" />
                            <p className="min-w-0 flex-1 basis-56 text-sm">{t('requestWaiting', { time: dayjs(org.viewer_request.time).fromNow() })}</p>
                            <button type="button" onClick={() => withdrawMutation.mutate()} disabled={withdrawMutation.isPending}
                                className="min-h-10 rounded-lg border bg-card px-4 text-sm font-medium transition-colors hover:bg-muted disabled:opacity-50">{t('withdrawRequest')}</button>
                        </section>
                    )}
                    {!org.is_open && !org.requests_paused && !isMember && org.viewer_request?.state === 'R' && !showRequestForm && (
                        <p className="mb-6 rounded-md border bg-muted/30 p-4 text-sm">{t('requestWasRejected')}</p>
                    )}

                    {showRequestForm && !isMember && !org.requests_paused && (
                        <form onSubmit={handleRequest} className="mb-6 rounded-md border border-dashed bg-muted/20 p-4 space-y-3">
                            <label htmlFor="join-reason" className="block text-sm font-medium">
                                {t('requestReason')}
                            </label>
                            <textarea
                                id="join-reason"
                                value={reason}
                                onChange={e => setReason(e.target.value)}
                                required
                                rows={4}
                                placeholder={t('requestReasonPlaceholder')}
                                className="w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                            />
                            <div className="flex justify-end gap-3">
                                <button
                                    type="button"
                                    onClick={() => setShowRequestForm(false)}
                                    className="px-4 py-2 rounded-xl border font-medium hover:bg-muted transition-colors"
                                >
                                    {tCommon('cancel')}
                                </button>
                                <button
                                    type="submit"
                                    disabled={requestMutation.isPending || !reason.trim()}
                                    className="px-4 py-2 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors disabled:opacity-50"
                                >
                                    {t('sendRequest')}
                                </button>
                            </div>
                        </form>
                    )}

                    {org.about && (
                        <div className="prose prose-sm dark:prose-invert max-w-none bg-muted/30 rounded-md p-4 md:p-6 border border-dashed">
                            <Markdown content={org.about} safe className="prose-sm prose-img:my-1 prose-img:inline break-words text-muted-foreground" />
                        </div>
                    )}

                    {introduction && (
                        <p className="mt-4 flex items-center gap-2 text-sm text-muted-foreground"><Users size={16} aria-hidden className="shrink-0" />{t('introduction', { count: org.member_count })}</p>
                    )}
                    {/* Stats */}
                    {!introduction && <div className="grid grid-cols-2 md:grid-cols-5 gap-4 mt-8">
                        <div className="bg-muted/30 rounded-md p-4 border border-dashed">
                            <div className="flex items-center gap-2 text-muted-foreground mb-2">
                                <Users size={16} />
                                <span className="text-xs font-medium ">{t('members')}</span>
                            </div>
                            <div className="text-2xl md:text-3xl font-semibold">{org.member_count}</div>
                        </div>
                        <div className="bg-muted/30 rounded-md p-4 border border-dashed">
                            <div className="flex items-center gap-2 text-muted-foreground mb-2">
                                <Crown size={16} />
                                <span className="text-xs font-medium ">{t('admins')}</span>
                            </div>
                            <div className="text-2xl md:text-3xl font-semibold">{org.admins?.length || 0}</div>
                        </div>
                        <div className="bg-muted/30 rounded-md p-4 border border-dashed">
                            <div className="flex items-center gap-2 text-muted-foreground mb-2">
                                <TrendingUp size={16} />
                                <span className="text-xs font-medium ">{t('pp')}</span>
                            </div>
                            <div className="text-lg font-semibold text-primary">{formatPoints(org.performance_points)}</div>
                        </div>
                        <div className="bg-muted/30 rounded-md p-4 border border-dashed">
                            <div className="flex items-center gap-2 text-muted-foreground mb-2">
                                <Shield size={16} />
                                <span className="text-xs font-medium ">{tCommon('status')}</span>
                            </div>
                            <div className="text-lg font-semibold text-success">{t(org.requests_paused ? 'statePaused' : org.is_open ? 'stateOpen' : 'stateClosed')}</div>
                        </div>
                        <div className="bg-muted/30 rounded-md p-4 border border-dashed">
                            <div className="flex items-center gap-2 text-muted-foreground mb-2">
                                <Hash size={16} />
                                <span className="text-xs font-medium ">{t('idLabel')}</span>
                            </div>
                            <div className="text-lg font-semibold font-mono">{org.id}</div>
                        </div>
                    </div>}
                </div>
            </div>

            {!introduction && <>
            <OrganizationPosts organization={org} base={base} />

            {/* Tabs */}
            <div className="flex bg-card border p-1 rounded-md shadow-sm sticky top-4 z-10 overflow-x-auto">
                {tabButton('members', <Users size={16} />, t('members'))}
                {tabButton('admins', <Crown size={16} />, t('adminsCount', { count: org.admins?.length || 0 }))}
                {tabButton('problems', <Puzzle size={16} />, t('problems'))}
                {tabButton('contests', <Trophy size={16} />, t('contests'))}
                {tabButton('submissions', <List size={16} />, t('submissions'))}
            </div>

            {/* Tab Content */}
            <motion.div
                key={activeTab}
                initial={{ opacity: 0, y: 10 }}
                animate={{ opacity: 1, y: 0 }}
                exit={{ opacity: 0, y: -10 }}
                className="space-y-4"
            >
                {activeTab === 'members' && (
                    org.members && org.members.length > 0
                        ? (
                            <MemberTable
                                members={org.members}
                                sort={memberSort}
                                onSort={column => setMemberSort(toggleSort(memberSort, column, 'desc'))}
                            />
                        )
                        : <EmptyState icon={<Users size={48} />} text={t('noMembers')} />
                )}
                {activeTab === 'admins' && (
                    org.admins && org.admins.length > 0
                        ? <MemberTable members={org.admins} />
                        : <EmptyState icon={<Crown size={48} />} text={t('noAdmins')} />
                )}

                {tabForbidden && <MembersOnly />}

                {activeTab === 'problems' && !tabForbidden && (
                    <>
                        {problemsQuery.isLoading ? (
                            <Skeleton className="h-72 rounded-md" />
                        ) : problemsQuery.data?.data.length ? (
                            <div className="bg-card border rounded-md overflow-hidden">
                                <div className="overflow-x-auto">
                                    <table className="w-full text-left border-collapse">
                                        <thead>
                                            <tr className="bg-muted/30 border-b">
                                                <SortableHeader
                                                    label={t('problem')}
                                                    className="px-3 xl:px-6 py-2.5 xl:py-4"
                                                    active={problemSort.sort === 'name'}
                                                    order={problemSort.order}
                                                    onClick={() => {
                                                        setProblemSort(toggleSort(problemSort, 'name', 'asc'));
                                                        setTabPage(1);
                                                    }}
                                                />
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground">{t('group')}</th>
                                                <SortableHeader
                                                    label={t('points')}
                                                    className="px-3 xl:px-6 py-2.5 xl:py-4 text-center w-28"
                                                    active={problemSort.sort === 'points'}
                                                    order={problemSort.order}
                                                    onClick={() => {
                                                        setProblemSort(toggleSort(problemSort, 'points', 'desc'));
                                                        setTabPage(1);
                                                    }}
                                                />
                                                <SortableHeader
                                                    label={t('solvedBy')}
                                                    className="px-3 xl:px-6 py-2.5 xl:py-4 text-center w-28"
                                                    active={problemSort.sort === 'user_count'}
                                                    order={problemSort.order}
                                                    onClick={() => {
                                                        setProblemSort(toggleSort(problemSort, 'user_count', 'desc'));
                                                        setTabPage(1);
                                                    }}
                                                />
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center w-28">{t('acRate')}</th>
                                            </tr>
                                        </thead>
                                        <tbody className="divide-y divide-muted/50">
                                            {problemsQuery.data.data.map(p => (
                                                <tr key={p.code} className="hover:bg-muted/10 transition-colors">
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                                        <Link href={`/problem/${p.code}`} className="inline-flex flex-col gap-0.5 hover:text-primary transition-colors">
                                                            <span className="font-medium text-sm">{p.name}</span>
                                                            <span className="text-xs uppercase font-mono text-muted-foreground opacity-40">{p.code}</span>
                                                        </Link>
                                                    </td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-sm text-muted-foreground">{p.group}</td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center text-sm font-medium">{formatPts(p.points)}</td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center text-sm">{p.user_count}</td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center">
                                                        <span className={cn('text-sm font-medium', p.is_solved && 'text-success')}>
                                                            {formatPoints(p.ac_rate)}%
                                                        </span>
                                                    </td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            </div>
                        ) : (
                            <EmptyState icon={<Puzzle size={48} />} text={t('noProblems')} />
                        )}
                    </>
                )}

                {activeTab === 'contests' && !tabForbidden && (
                    <>
                        {contestsQuery.isLoading ? (
                            <Skeleton className="h-72 rounded-md" />
                        ) : contestsQuery.data?.data.length ? (
                            <div className="bg-card border rounded-md overflow-hidden">
                                <div className="overflow-x-auto">
                                    <table className="w-full text-left border-collapse">
                                        <thead>
                                            <tr className="bg-muted/30 border-b">
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground">{t('contest')}</th>
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center w-48">{t('startTime')}</th>
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center w-32">{t('duration')}</th>
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center w-28">{t('participants')}</th>
                                            </tr>
                                        </thead>
                                        <tbody className="divide-y divide-muted/50">
                                            {contestsQuery.data.data.map(c => (
                                                <tr key={c.key} className="hover:bg-muted/10 transition-colors">
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                                        <Link href={`/contest/${c.key}`} className="font-medium text-sm hover:text-primary transition-colors">
                                                            {c.name}
                                                        </Link>
                                                    </td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center text-sm text-muted-foreground">
                                                        {dayjs(c.start_time).format('L HH:mm')}
                                                    </td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center text-sm text-muted-foreground">
                                                        {dayjs(c.end_time).diff(dayjs(c.start_time), 'minute')}m
                                                    </td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center text-sm">{c.user_count}</td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            </div>
                        ) : (
                            <EmptyState icon={<Trophy size={48} />} text={t('noContests')} />
                        )}
                    </>
                )}

                {activeTab === 'submissions' && !tabForbidden && (
                    <>
                        {submissionsQuery.isLoading ? (
                            <Skeleton className="h-72 rounded-md" />
                        ) : submissionsQuery.data?.data.length ? (
                            <div className="bg-card border rounded-md overflow-hidden">
                                <div className="overflow-x-auto">
                                    <table className="w-full text-left border-collapse">
                                        <thead>
                                            <tr className="bg-muted/30 border-b">
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground w-28">{tCommon('status')}</th>
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground">{t('problem')}</th>
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground w-40">{t('member')}</th>
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-center w-28">{t('language')}</th>
                                                <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-medium text-muted-foreground text-right w-36">{t('date')}</th>
                                            </tr>
                                        </thead>
                                        <tbody className="divide-y divide-muted/50">
                                            {submissionsQuery.data.data.map(s => (
                                                <tr key={s.id} className="hover:bg-muted/10 transition-colors">
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                                        <Link href={`/submission/${s.id}`} className="outline-none">
                                                            <Badge
                                                                variant={getStatusVariant(s.result || s.status)}
                                                                className="px-3 py-1 rounded text-xs font-medium uppercase"
                                                            >
                                                                {s.result || s.status}
                                                            </Badge>
                                                        </Link>
                                                    </td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                                        <Link href={`/problem/${s.problem}`} className="inline-flex flex-col gap-0.5 hover:text-primary transition-colors">
                                                            <span className="font-medium text-sm">{s.problem_name || s.problem}</span>
                                                            <span className="text-xs uppercase font-mono text-muted-foreground opacity-40">{s.problem}</span>
                                                        </Link>
                                                    </td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                                        <Link href={`/user/${s.user}`} className="text-sm font-medium hover:text-primary transition-colors">
                                                            {s.user}
                                                        </Link>
                                                    </td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-center text-xs font-medium text-muted-foreground">{s.language}</td>
                                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-right text-xs font-medium text-muted-foreground">
                                                        {dayjs(s.date).fromNow()}
                                                    </td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            </div>
                        ) : (
                            <EmptyState icon={<List size={48} />} text={t('noSubmissions')} />
                        )}
                    </>
                )}

                {needsTab && !tabForbidden && currentQuery && (
                    <PaginationBar
                        page={tabPage}
                        onPageChange={setTabPage}
                        total={currentQuery.data?.total}
                        pageSize={tabPageSize}
                        onPageSizeChange={size => { setTabPageSize(size); setTabPage(1); }}
                    />
                )}
            </motion.div>

            {activeTab !== 'contests' && children}
            </>}
        </div>
    );
}
