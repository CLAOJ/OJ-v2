'use client';

import { useParams, useRouter, useSearchParams } from 'next/navigation';
import { keepPreviousData, useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { OrganizationDetail, OrganizationRequest } from '@/types';
import { Link } from '@/navigation';
import { useEffect, useState } from 'react';
import { parseLeadingId } from '@/utils/route';
import { parseManageTab, parseOrgRequestTab, type ManageTab, type OrgRequestTab } from '@/lib/organizationView';
import {
    Building2,
    ArrowLeft,
    BarChart3,
    Bell,
    Check,
    Copy,
    EyeOff,
    FilePlus,
    Loader2,
    Lock,
    PenLine,
    Settings,
    Shield,
    Trash2,
    Trophy,
    Undo2,
    UserPlus,
    Users,
    X,
} from 'lucide-react';
import { DissolveDialog } from '@/components/organization/DissolveDialog';
import { Invitations } from '@/components/organization/Invitations';
import { LockedProblemButton } from '@/components/organization/LockedProblemButton';
import { MemberList } from '@/components/organization/MemberList';
import { OrganizationOverview } from '@/components/organization/OrganizationOverview';
import { PostingSettings } from '@/components/organization/PostingSettings';
import { PrivacySettings } from '@/components/organization/PrivacySettings';
import { ProblemRight } from '@/components/suggestions/ProblemRight';
import { CountBadge } from '@/components/ui/CountBadge';
import { useBadges } from '@/lib/badges';
import { isUnknown, organizationError } from '@/lib/organizations';
import { cn } from '@/lib/utils';
import { Badge } from '@/components/ui/Badge';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/Dialog';
import { Button } from '@/components/ui/Button';
import { useAuth } from '@/components/providers/AuthProvider';
import { apiErrorMessage } from '@/lib/apiError';
import { hasPerm } from '@/lib/permissions';
import { toast } from 'sonner';
import dayjs from 'dayjs';

export default function OrganizationManagePage() {
    const t = useTranslations('Organization');
    const params = useParams();
    const router = useRouter();
    const searchParams = useSearchParams();
    const idParam = params.id as string;
    const id = parseLeadingId(idParam);
    const queryClient = useQueryClient();
    const activeTab = parseManageTab(searchParams);
    // v1 request tabs: pending / approved / rejected / log (approved+rejected).
    const [requestTab, setRequestTab] = useState<OrgRequestTab>(() => parseOrgRequestTab(searchParams.get('state')));
    const [selectedRequest, setSelectedRequest] = useState<OrganizationRequest | null>(null);

    // Back/forward changes the query string without remounting; follow it.
    useEffect(() => {
        setRequestTab(parseOrgRequestTab(searchParams.get('state')));
    }, [searchParams]);

    const selectTab = (tab: ManageTab) => router.replace(`?tab=${tab}`, { scroll: false });
    const selectRequestTab = (tab: OrgRequestTab) => {
        setRequestTab(tab);
        router.replace(`?tab=requests&state=${tab}`, { scroll: false });
    };
    const badge = useBadges()?.organizations.find(o => o.id === Number(id));

    const { data: org, isLoading: orgLoading, error: orgError } = useQuery({
        queryKey: ['organization', id],
        queryFn: async () => {
            const res = await api.get<OrganizationDetail>(`/organization/${id}`);
            return res.data;
        }
    });

    // On a phone the chosen tab may be out of sight.
    const tabLoaded = !!org;
    useEffect(() => {
        document.getElementById(`tab-${activeTab}`)?.scrollIntoView?.({ inline: 'center', block: 'nearest' });
    }, [activeTab, tabLoaded]);

    const { data: requests, isPending, isPlaceholderData } = useQuery({
        queryKey: ['organization-requests', id, requestTab],
        queryFn: async () => {
            const res = await api.get<{ data: OrganizationRequest[]; counts?: Record<OrgRequestTab, number> }>(`/organization/${id}/requests`, {
                params: { state: requestTab },
            });
            return res.data;
        },
        enabled: activeTab === 'requests' && !!(org?.viewer_is_admin || org?.viewer_is_deputy),
        staleTime: 0,
        // The numbers beside the lists stay while another list loads.
        placeholderData: keepPreviousData,
    });
    const requestsLoading = isPending || isPlaceholderData;

    // The API used to answer null for an empty list.
    const rows = (!isPlaceholderData && requests?.data) || [];
    // A link from the overview opens its request.
    const linked = Number(searchParams.get('request'));
    const [opened, setOpened] = useState(0);
    const target = linked && linked !== opened ? rows.find(r => r.id === linked) : undefined;
    if (target) {
        setOpened(linked);
        setSelectedRequest(target);
    }

    const handleRequestMutation = useMutation({
        mutationFn: async ({ requestId, action }: { requestId: number; action: RequestAction }) => {
            const res = await api.post(`/organization/request/${requestId}/handle`, { action });
            return res.data;
        },
        onSuccess: (_, { action }) => {
            toast.success(t(`requestDone.${action}`));
            setSelectedRequest(null);
        },
        onError: error => toast.error(organizationError(error, t, t('requestHandleFailed'))),
        // Also after a refusal: somebody else may have decided it.
        onSettled: () => {
            for (const key of ['organization-requests', 'organization', 'organization-overview', 'me-badges']) queryClient.invalidateQueries({ queryKey: [key] });
        },
    });

    const handleRequest = (requestId: number, action: RequestAction) => {
        handleRequestMutation.mutate({ requestId, action });
    };

    if (orgLoading) {
        return (
            <div className="flex items-center justify-center py-12">
                <Loader2 size={32} className="animate-spin text-muted-foreground" />
            </div>
        );
    }

    if (!org || isUnknown(orgError)) {
        return (
            <div className="max-w-2xl mx-auto text-center py-20">
                <Building2 size={64} className="mx-auto text-muted-foreground opacity-20 mb-4" />
                <h2 className="text-2xl font-semibold mb-2">{t('notFound')}</h2>
                <Link href="/organizations" className="text-primary hover:underline">
                    {t('backToOrganizations')}
                </Link>
            </div>
        );
    }

    const isAdmin = org.viewer_is_admin ?? false;

    if (!isAdmin && !org.viewer_is_deputy) {
        return (
            <div className="max-w-2xl mx-auto text-center py-20">
                <Shield size={64} className="mx-auto text-muted-foreground opacity-20 mb-4" />
                <h2 className="text-2xl font-semibold mb-2">{t('accessDenied')}</h2>
                <p className="text-muted-foreground">{t('noManagePermission')}</p>
                <Link href={`/organization/${org.id}-${org.slug}`} className="text-primary hover:underline mt-4 block">
                    {t('backToOrganization')}
                </Link>
            </div>
        );
    }

    const base = `/organization/${org.id}-${org.slug}`;
    const shortcut = 'flex min-h-11 items-center gap-2 rounded-xl border px-4 py-3 font-medium transition-colors hover:bg-muted';
    const tabs = ([
        { key: 'overview', label: t('overview'), Icon: BarChart3, count: badge && badge.questions + badge.decisions },
        { key: 'requests', label: t('joinRequests'), Icon: Bell, count: badge?.requests },
        { key: 'members', label: t('members'), Icon: Users },
        { key: 'invite', label: t('invite.tab'), Icon: UserPlus },
        { key: 'posting', label: t('posting.tab'), Icon: PenLine },
        { key: 'edit', label: t('settings'), Icon: Settings },
    ] as { key: ManageTab; label: string; Icon: typeof Bell; count?: number }[]).filter(x => isAdmin || x.key !== 'edit');

    return (
        <div className="max-w-5xl mx-auto space-y-6 py-8">
            {/* Header */}
            <div className="flex items-center gap-4 mb-6">
                <Link
                    href={`/organization/${org.id}-${org.slug}`}
                    className="p-2 hover:bg-muted rounded-xl transition-colors"
                >
                    <ArrowLeft size={20} />
                </Link>
                <div>
                    <h1 className="text-3xl font-semibold flex items-center gap-3">
                        <Settings className="text-primary" size={32} />
                        {t('manage')}
                    </h1>
                    <p className="text-muted-foreground mt-1 [overflow-wrap:anywhere]">
                        {org.name}
                    </p>
                </div>
            </div>

            <div className="flex flex-wrap gap-2">
                {org.viewer_rights?.contests && <Link href={`${base}/contest/new`} className={shortcut}><Trophy size={18} aria-hidden />{t('newContest')}</Link>}
                {org.viewer_rights?.problems ? <Link href={`${base}/problem/new`} className={shortcut}><FilePlus size={18} aria-hidden />{t('newProblem')}</Link>
                    : isAdmin && <LockedProblemButton href={`${base}/manage?ask=problems`} waiting={!!org.viewer_rights?.request} />}
                <Link href={`${base}/blog/new`} className={shortcut}><PenLine size={18} aria-hidden />{t('newBlogPost')}</Link>
            </div>

            {/* Tabs */}
            <div role="tablist" aria-label={t('manage')} className="flex gap-1 overflow-x-auto border-b no-scrollbar">
                {tabs.map(({ key, label, Icon, count }) => (
                    <button key={key} type="button" role="tab" id={`tab-${key}`} aria-selected={activeTab === key} onClick={() => selectTab(key)}
                        className={cn('flex min-h-11 shrink-0 items-center gap-2 whitespace-nowrap border-b-2 px-3 font-medium transition-colors',
                            activeTab === key ? 'border-primary text-primary' : 'border-transparent text-muted-foreground hover:text-foreground')}>
                        <Icon size={18} aria-hidden />{label}
                        <CountBadge count={count ?? 0} label={t('waitingCount', { count: count ?? 0 })} />
                    </button>
                ))}
            </div>

            {activeTab === 'overview' && (
                <div className="space-y-6">
                    {org.member_count <= 1 && <FirstSteps base={base} />}
                    {searchParams.get('ask') === 'problems' && <ProblemRight organization={org} open />}
                    <OrganizationOverview organizationId={org.id} />
                    {searchParams.get('ask') !== 'problems' && <ProblemRight organization={org} />}
                </div>
            )}
            {activeTab === 'members' && <MemberList organization={org} />}
            {activeTab === 'invite' && <div className="space-y-4"><Invitations organizationId={org.id} /><InviteLink organization={org} /></div>}
            {activeTab === 'posting' && <PostingSettings organizationId={org.id} members={org.members} />}

            {/* Requests Tab */}
            {activeTab === 'requests' && (
                <div className="space-y-4">
                    <div className="flex gap-2 overflow-x-auto">
                        {([
                            ['P', t('requestPending')],
                            ['ignored', t('requestIgnored')],
                            ['A', t('requestApproved')],
                            ['R', t('requestRejected')],
                            ['log', t('requestLog')],
                        ] as [OrgRequestTab, string][]).map(([tab, label]) => (
                            <button
                                key={tab}
                                onClick={() => selectRequestTab(tab)}
                                className={cn(
                                    "min-h-10 shrink-0 whitespace-nowrap px-3 py-1.5 rounded-xl text-sm font-medium border transition-colors",
                                    requestTab === tab
                                        ? "bg-primary text-primary-foreground border-primary"
                                        : "border-transparent text-muted-foreground hover:bg-muted"
                                )}
                            >
                                {label}
                                {requests?.counts && <span className="ml-1.5 tabular-nums">({requests.counts[tab]})</span>}
                            </button>
                        ))}
                    </div>
                    {org.requests_paused && (
                        <p className="rounded-xl border bg-muted/30 p-4 text-sm">
                            {t(org.is_private ? 'privacy.listPrivate' : 'privacy.listPaused')}{' '}
                            {isAdmin && <Link href={`${base}/manage?tab=edit`} className="font-medium text-primary underline underline-offset-4">{t('settings')}</Link>}
                        </p>
                    )}
                    {requestTab === 'ignored' && <p className="text-sm text-muted-foreground">{t('ignoredHint')}</p>}
                    {requestsLoading ? (
                        <div className="flex items-center justify-center py-12">
                            <Loader2 size={32} className="animate-spin text-muted-foreground" />
                        </div>
                    ) : rows.length ? (
                        <div className="border rounded-xl overflow-hidden">
                            <div className="bg-muted/30 px-4 py-3 border-b font-medium">
                                {t('requestCount', { count: rows.length })}
                            </div>
                            <div className="divide-y">
                                {rows.map((request) => (
                                    <div
                                        key={request.id}
                                        className="flex flex-wrap items-center gap-x-4 gap-y-3 p-4 hover:bg-muted/20 transition-colors cursor-pointer"
                                        onClick={() => setSelectedRequest(request)}
                                    >
                                        <div className="w-12 h-12 shrink-0 rounded-lg bg-primary/10 flex items-center justify-center text-primary font-semibold">
                                            {request.username[0]?.toUpperCase()}
                                        </div>
                                        <div className="flex-1 min-w-0">
                                            <div className="font-medium flex flex-wrap items-center gap-x-2 break-all">
                                                {request.username}
                                                <RequestStateBadge state={request.state} />
                                            </div>
                                            <div className="text-sm text-muted-foreground">
                                                {t('requestedAt', { time: dayjs(request.time).fromNow() })}
                                            </div>
                                            <RequestNotes request={request} />
                                            {request.reason && <p className="mt-1 line-clamp-2 text-sm [overflow-wrap:anywhere]">{request.reason}</p>}
                                        </div>
                                        {request.state === 'P' && (
                                            <div className="flex flex-wrap items-center gap-2 max-sm:w-full" onClick={e => e.stopPropagation()}>
                                                <button
                                                    onClick={() => handleRequest(request.id, 'approve')}
                                                    disabled={handleRequestMutation.isPending}
                                                    className="inline-flex min-h-10 flex-1 whitespace-nowrap items-center justify-center gap-1.5 rounded-lg bg-primary px-4 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/90 disabled:opacity-50"
                                                >
                                                    <Check size={16} aria-hidden /> {t('approve')}
                                                </button>
                                                <button
                                                    onClick={() => handleRequest(request.id, 'reject')}
                                                    disabled={handleRequestMutation.isPending}
                                                    className="inline-flex min-h-10 flex-1 whitespace-nowrap items-center justify-center gap-1.5 rounded-lg border px-4 text-sm font-medium text-destructive transition-colors hover:bg-destructive/10 disabled:opacity-50"
                                                >
                                                    <X size={16} aria-hidden /> {t('reject')}
                                                </button>
                                                <IgnoreButton request={request} busy={handleRequestMutation.isPending} onAct={handleRequest} />
                                            </div>
                                        )}
                                    </div>
                                ))}
                            </div>
                        </div>
                    ) : (
                        <div className="p-8 text-center text-muted-foreground border rounded-xl">
                            <Bell size={48} className="mx-auto mb-4 opacity-20" />
                            <p className="font-medium">{t('noRequests')}</p>
                        </div>
                    )}
                    {requestTab === 'P' && <InviteLink organization={org} onInvite={() => selectTab('invite')} />}
                </div>
            )}

            {/* Request detail (v1 OrganizationRequestDetail) */}
            <Dialog open={!!selectedRequest} onOpenChange={open => !open && setSelectedRequest(null)}>
                <DialogContent className="max-w-lg">
                    <DialogHeader>
                        <DialogTitle>{t('requestDetail')}</DialogTitle>
                        <DialogDescription>{t('requestDetailDesc')}</DialogDescription>
                    </DialogHeader>
                    {selectedRequest && (
                        <div className="space-y-4">
                            <div className="flex items-center gap-3">
                                <div className="w-12 h-12 shrink-0 rounded-lg bg-primary/10 flex items-center justify-center text-primary font-semibold">
                                    {selectedRequest.username[0]?.toUpperCase()}
                                </div>
                                <div>
                                    <Link
                                        href={`/user/${selectedRequest.username}`}
                                        className="font-medium hover:text-primary transition-colors"
                                    >
                                        {selectedRequest.username}
                                    </Link>
                                    <div className="text-sm text-muted-foreground">
                                        {t('requestedAt', { time: dayjs(selectedRequest.time).fromNow() })}
                                    </div>
                                </div>
                                <div className="ml-auto">
                                    <RequestStateBadge state={selectedRequest.state} />
                                </div>
                            </div>
                            <RequestNotes request={selectedRequest} />
                            <div>
                                <div className="text-sm font-medium mb-1">{t('requestReason')}</div>
                                <p className="whitespace-pre-wrap rounded-md border bg-muted/30 p-3 text-sm text-muted-foreground">
                                    {selectedRequest.reason || t('noReason')}
                                </p>
                            </div>
                            {selectedRequest.state === 'P' && (
                                <div className="flex flex-wrap justify-end gap-3">
                                    <IgnoreButton request={selectedRequest} busy={handleRequestMutation.isPending} onAct={handleRequest} />
                                    <button
                                        onClick={() => handleRequest(selectedRequest.id, 'reject')}
                                        disabled={handleRequestMutation.isPending}
                                        className="min-h-10 px-4 py-2 rounded-xl bg-destructive/10 text-destructive font-medium hover:bg-destructive/20 transition-colors disabled:opacity-50"
                                    >
                                        {t('reject')}
                                    </button>
                                    <button
                                        onClick={() => handleRequest(selectedRequest.id, 'approve')}
                                        disabled={handleRequestMutation.isPending}
                                        className="min-h-10 px-4 py-2 rounded-xl bg-success/10 text-success font-medium hover:bg-success/20 transition-colors disabled:opacity-50"
                                    >
                                        {t('approve')}
                                    </button>
                                </div>
                            )}
                        </div>
                    )}
                </DialogContent>
            </Dialog>

            {/* Edit Tab */}
            {activeTab === 'edit' && isAdmin && (
                <>
                    <EditOrganizationForm organization={org} onSuccess={() => router.push(base)} />
                    <DangerZone organization={org} />
                </>
            )}
        </div>
    );
}

type RequestAction = 'approve' | 'reject' | 'ignore' | 'restore';

/** What a new organization needs next, until its first member. */
function FirstSteps({ base }: { base: string }) {
    const t = useTranslations('Organization');
    const steps = [['invite', `${base}/manage?tab=invite`], ['contest', `${base}/contest/new`], ['about', `${base}/manage?tab=edit`]] as const;
    return (
        <section aria-labelledby="first-steps" className="space-y-3 rounded-xl border border-primary/30 bg-primary/5 p-4">
            <h2 id="first-steps" className="font-semibold">{t('firstSteps.title')}</h2>
            <ol className="list-decimal space-y-1 pl-5 text-sm">
                {steps.map(([key, href]) => (
                    <li key={key}><Link href={href} className="inline-flex min-h-10 items-center font-medium text-primary underline underline-offset-4 sm:min-h-0">{t(`firstSteps.${key}`)}</Link></li>
                ))}
            </ol>
        </section>
    );
}

/** What those who decide should know about a request; the sender never sees it. */
function RequestNotes({ request }: { request: OrganizationRequest }) {
    const t = useTranslations('Organization');
    if (request.state !== 'P' || (!request.rejected_before && !request.ignored_by)) return null;
    return (
        <p className="text-sm text-muted-foreground">
            {[request.rejected_before && t('rejectedBefore'), request.ignored_by && t('ignoredBy', { user: request.ignored_by })].filter(Boolean).join(' · ')}
        </p>
    );
}

/** Puts a request aside, or takes it back into the waiting list. */
function IgnoreButton({ request, busy, onAct }: { request: OrganizationRequest; busy: boolean; onAct: (id: number, action: RequestAction) => void }) {
    const t = useTranslations('Organization');
    const ignored = !!request.ignored_by;
    const Icon = ignored ? Undo2 : EyeOff;
    return (
        <button type="button" onClick={() => onAct(request.id, ignored ? 'restore' : 'ignore')} disabled={busy} title={t(ignored ? 'restoreHint' : 'ignoreHint')}
            className="inline-flex min-h-10 flex-1 items-center justify-center gap-1.5 whitespace-nowrap rounded-lg px-4 text-sm font-medium text-muted-foreground transition-colors hover:bg-muted disabled:opacity-50">
            <Icon size={16} aria-hidden /> {t(ignored ? 'restore' : 'ignore')}
        </button>
    );
}

function DangerZone({ organization }: { organization: OrganizationDetail }) {
    const t = useTranslations('Organization');
    const [open, setOpen] = useState(false);
    return (
        <section aria-labelledby="danger" className="flex flex-wrap items-center justify-between gap-3 rounded-md border border-destructive/40 p-6">
            <div className="min-w-0 flex-1 basis-64">
                <h3 id="danger" className="text-lg font-semibold">{t('dissolve.button')}</h3>
                <p className="text-sm text-muted-foreground">{t('dissolve.hint')}</p>
            </div>
            <Button type="button" variant="destructive" onClick={() => setOpen(true)}><Trash2 size={16} aria-hidden />{t('dissolve.button')}</Button>
            <DissolveDialog id={organization.id} name={organization.name} open={open} onClose={() => setOpen(false)} />
        </section>
    );
}

/** The address that pupils open to join. */
function InviteLink({ organization, onInvite }: { organization: OrganizationDetail; /** Opens the form for names, unless it is shown already. */ onInvite?: () => void }) {
    const t = useTranslations('Organization');
    const tCommon = useTranslations('Common');
    const [copied, setCopied] = useState(false);
    const address = `${window.location.origin}/organization/${organization.id}-${organization.slug}`;
    const copy = async () => {
        try {
            await navigator.clipboard.writeText(address);
            setCopied(true);
        } catch {
            toast.error(t('copyFailed'));
        }
    };
    // Its address leads nobody in meanwhile.
    if (organization.requests_paused) {
        return onInvite ? (
            <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border bg-card p-4">
                <p className="min-w-0 flex-1 basis-56 text-sm">{t('privacy.inviteByName')}</p>
                <Button type="button" variant="outline" className="min-h-10" onClick={onInvite}><UserPlus size={16} aria-hidden />{t('invite.tab')}</Button>
            </div>
        ) : null;
    }
    return (
        <div className="space-y-2 rounded-xl border bg-card p-4">
            <label htmlFor="invite-address" className="block font-medium">{t('inviteTitle')}</label>
            <p className="text-sm text-muted-foreground">{t(organization.is_open ? 'inviteOpen' : 'inviteClosed')}</p>
            <div className="flex flex-wrap gap-2">
                <input
                    id="invite-address"
                    readOnly
                    value={address}
                    onFocus={e => e.currentTarget.select()}
                    className="h-11 min-w-0 flex-1 basis-60 rounded-md border bg-muted/30 px-3 text-base sm:h-10 sm:text-sm"
                />
                <Button type="button" variant="outline" onClick={copy} className="h-11 sm:h-10">
                    {copied ? <Check size={16} aria-hidden /> : <Copy size={16} aria-hidden />}
                    <span aria-live="polite">{copied ? tCommon('copied') : t('copyAddress')}</span>
                </Button>
            </div>
        </div>
    );
}

/** State badge shared by the request list and the detail dialog. */
function RequestStateBadge({ state }: { state: OrganizationRequest['state'] }) {
    const t = useTranslations('Organization');
    const label = state === 'A' ? t('requestApproved') : state === 'R' ? t('requestRejected') : state === 'W' ? t('requestWithdrawn') : t('requestPending');
    const styles = state === 'A'
        ? 'bg-success/10 text-success border-success/20'
        : state === 'R'
            ? 'bg-destructive/10 text-destructive border-destructive/20'
            : 'bg-warning/10 text-amber-500 border-warning/20';
    return <Badge className={cn('text-xs font-medium', styles)}>{label}</Badge>;
}

function EditOrganizationForm({ organization, onSuccess }: { organization: OrganizationDetail; onSuccess: () => void }) {
    const t = useTranslations('Organization');
    const tCommon = useTranslations('Common');
    const queryClient = useQueryClient();
    const { user } = useAuth();
    // The API refuses these from anyone else.
    const locked = !hasPerm(user, 'judge.change_organization');
    // Joining an open organization passes the limit that staff set.
    const openLocked = locked && !organization.is_open && !!organization.slots;
    const [formData, setFormData] = useState({
        name: organization.name,
        short_name: organization.short_name || '',
        about: organization.about || '',
        is_open: organization.is_open,
        is_unlisted: organization.is_unlisted,
        slots: organization.slots || 0,
    });

    const isPrivate = !!organization.is_private;

    const updateMutation = useMutation({
        mutationFn: async ({ is_open, is_unlisted, ...data }: typeof formData) => {
            // While it is private these two follow from it, and the server refuses to change them.
            const res = await api.patch(`/organization/${organization.id}`, isPrivate ? data : { ...data, is_open, is_unlisted });
            return res.data;
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['organization'] });
            toast.success(t('saved'));
            onSuccess();
        },
        onError: error => toast.error(organizationError(error, t, apiErrorMessage(error, t('saveFailed')))),
    });
    const isLoading = updateMutation.isPending;

    const handleSubmit = (e: React.FormEvent) => {
        e.preventDefault();
        updateMutation.mutate(formData);
    };
    const field = 'w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base disabled:bg-muted/50 disabled:text-muted-foreground';

    return (
        <>
        <PrivacySettings organizationId={organization.id} name={organization.name}
            onSaved={({ is_open, is_unlisted }) => setFormData(prev => ({ ...prev, is_open, is_unlisted }))} />
        <form onSubmit={handleSubmit} className="space-y-6">
            <div className="bg-card rounded-md border p-6 space-y-4">
                <h3 className="text-lg font-semibold">{t('basicInformation')}</h3>
                {locked && (
                    <p id="org-locked" className="flex items-start gap-2 text-sm text-muted-foreground">
                        <Lock size={16} aria-hidden className="mt-0.5 shrink-0" />
                        <span>{t('lockedFields')} <Link href="/ticket/create" className="text-primary underline underline-offset-4">{t('askStaff')}</Link></span>
                    </p>
                )}

                <div>
                    <label htmlFor="org-manage-name" className="block text-sm font-medium mb-2">{t('name')}</label>
                    <input
                        id="org-manage-name"
                        type="text"
                        value={formData.name}
                        onChange={(e) => setFormData(prev => ({ ...prev, name: e.target.value }))}
                        className={field}
                        disabled={locked}
                        aria-describedby={locked ? 'org-locked' : undefined}
                        required
                    />
                </div>

                <div>
                    <label htmlFor="org-manage-short-name" className="block text-sm font-medium mb-2">{t('shortName')}</label>
                    <input
                        id="org-manage-short-name"
                        type="text"
                        value={formData.short_name}
                        onChange={(e) => setFormData(prev => ({ ...prev, short_name: e.target.value }))}
                        className={field}
                        disabled={locked}
                        aria-describedby={locked ? 'org-locked' : undefined}
                        placeholder={t('shortNamePlaceholder')}
                    />
                </div>

                <div>
                    <label htmlFor="org-manage-about" className="block text-sm font-medium mb-2">{t('about')}</label>
                    <textarea
                        id="org-manage-about"
                        value={formData.about}
                        onChange={(e) => setFormData(prev => ({ ...prev, about: e.target.value }))}
                        className="w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none min-h-[150px] max-sm:text-base"
                        placeholder={t('aboutPlaceholder')}
                    />
                </div>
            </div>

            <div className="bg-card rounded-md border p-6 space-y-4">
                <h3 className="text-lg font-semibold">{t('settings')}</h3>

                <div className="flex flex-wrap gap-4">
                    <label className="flex items-center gap-2 cursor-pointer">
                        <input
                            type="checkbox"
                            checked={!isPrivate && formData.is_open}
                            onChange={(e) => setFormData(prev => ({ ...prev, is_open: e.target.checked }))}
                            disabled={isPrivate || openLocked}
                            aria-describedby={isPrivate ? 'org-private-locks' : openLocked ? 'org-open-locked' : undefined}
                            className="rounded w-5 h-5"
                        />
                        <span className="text-sm font-medium">{t('openForJoining')}</span>
                    </label>

                    <label className="flex items-center gap-2 cursor-pointer">
                        <input
                            type="checkbox"
                            checked={isPrivate || formData.is_unlisted}
                            disabled={isPrivate}
                            aria-describedby={isPrivate ? 'org-private-locks' : undefined}
                            onChange={(e) => setFormData(prev => ({ ...prev, is_unlisted: e.target.checked }))}
                            className="rounded w-5 h-5"
                        />
                        <span className="text-sm font-medium">{t('unlistedHide')}</span>
                    </label>
                </div>
                {isPrivate && <p id="org-private-locks" className="flex items-start gap-2 text-sm text-muted-foreground"><Lock size={16} aria-hidden className="mt-0.5 shrink-0" />{t('privacy.locks')}</p>}
                {openLocked && !isPrivate && <p id="org-open-locked" className="text-sm text-muted-foreground">{t('openLocked')}</p>}

                <div>
                    <label htmlFor="org-manage-slots" className="block text-sm font-medium mb-2">{t('memberSlots')}</label>
                    <input
                        id="org-manage-slots"
                        type="number"
                        min="0"
                        value={formData.slots}
                        onChange={(e) => setFormData(prev => ({ ...prev, slots: parseInt(e.target.value) || 0 }))}
                        className={field}
                        disabled={locked}
                        aria-describedby={locked ? 'org-locked' : undefined}
                    />
                </div>
            </div>

            <div className="flex justify-end gap-3">
                <Link
                    href={`/organization/${organization.id}-${organization.slug}`}
                    className="px-6 py-2.5 rounded-xl border hover:bg-muted transition-colors font-medium"
                >
                    {tCommon('cancel')}
                </Link>
                <button
                    type="submit"
                    disabled={isLoading}
                    className="px-6 py-2.5 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors disabled:opacity-50 flex items-center gap-2"
                >
                    {isLoading && <Loader2 size={16} className="animate-spin" />}
                    {tCommon('saveChanges')}
                </button>
            </div>
        </form>
        </>
    );
}
