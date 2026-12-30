'use client';

import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { adminTicketApi, adminUserApi, adminErrorMessage } from '@/lib/adminApi';
import { searchProblems, searchContests, searchUsers } from '@/lib/adminSearch';
import { EntityPicker } from '@/components/admin/EntityPicker';
import { useGuardedClose } from '@/hooks/useGuardedClose';
import { ConfirmDialog } from '@/components/ui/ConfirmDialog';
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { AdminTicketDetail, AdminTicketMessageUpdateRequest, AdminTicketUpdateRequest, TicketMessage } from '@/types';
import { Skeleton } from '@/components/ui/Skeleton';
import { ErrorState } from '@/components/ui/ErrorState';
import { Badge } from '@/components/ui/Badge';
import { Link, useRouter } from '@/navigation';
import { useParams } from 'next/navigation';
import { cn } from '@/lib/utils';
import { adminHref } from '@/lib/adminLinks';
import { ticketStatus, type TicketStatus } from '@/lib/ticketStatus';
import { TicketStatusIcon } from '@/components/tickets/TicketStatus';
import { toast } from 'sonner';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import {
    Ticket as TicketIcon,
    ArrowLeft,
    AlertCircle,
    CheckCircle2,
    MessageSquare,
    Clock,
    User,
    Send,
    Loader2,
    UserPlus,
    FileText,
    XCircle,
    Trash2,
    Users,
    Pencil,
    Save,
    X
} from 'lucide-react';
import { motion } from 'framer-motion';
import { useDebounce } from '@/hooks/useDebounce';
import { useSeededDraft } from '@/hooks/useSeededDraft';
import { apiErrorMessage } from '@/lib/apiError';
import type { ApiError } from '@/lib/api';

dayjs.extend(relativeTime);

/** The admin page of the problem or contest it is about. */
const linkedAdminHref = (ticket: AdminTicketDetail) => ticket.linked_type
    ? adminHref[ticket.linked_type](decodeURIComponent(ticket.linked_path.split('/').pop() ?? ''))
    : ticket.linked_path;

/** Title, creator and linked item are the v1-editable ticket fields; `time` stays read-only. */
function TicketDetailsForm({ ticket, onSaved }: { ticket: AdminTicketDetail; onSaved: () => void }) {
    const t = useTranslations('Admin.Tickets');
    const [title, setTitle] = useState(ticket.title);
    const [creatorIds, setCreatorIds] = useState<number[]>(ticket.creator_id ? [ticket.creator_id] : []);
    const [linkedType, setLinkedType] = useState<'problem' | 'contest' | ''>(ticket.linked_type || '');
    // Selections are kept per type so toggling problem -> contest -> problem
    // does not throw the previous pick away.
    const [linkedSelections, setLinkedSelections] = useState<Record<string, number[]>>(
        () => (ticket.linked_type && ticket.linked_id ? { [ticket.linked_type]: [ticket.linked_id] } : {})
    );
    const linkedIds = linkedSelections[linkedType] ?? [];
    const setLinkedIds = (ids: number[]) => setLinkedSelections(prev => ({ ...prev, [linkedType]: ids }));
    const linkedIncomplete = linkedType !== '' && !linkedIds[0];

    const saveMutation = useMutation({
        mutationFn: () => {
            // Only send what changed: an untouched (possibly orphaned) link must
            // survive a save, and user_id is a judge_profile id, so 0 is invalid.
            const data: AdminTicketUpdateRequest = {};
            if (title !== ticket.title) data.title = title;
            if (creatorIds[0] && creatorIds[0] !== ticket.creator_id) data.user_id = creatorIds[0];
            const linkedChanged = linkedType !== (ticket.linked_type || '')
                || (linkedType !== '' && linkedIds[0] !== ticket.linked_id);
            if (linkedChanged) {
                data.linked_type = linkedType;
                data.linked_id = linkedType === '' ? 0 : linkedIds[0];
            }
            return adminTicketApi.update(ticket.id, data);
        },
        onSuccess: () => {
            toast.success(t('detailsSaved'));
            onSaved();
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('detailsSaveFailed'))),
    });

    const linkedSearch = linkedType === 'contest' ? searchContests : searchProblems;
    const linkedQueryKey = linkedType === 'contest' ? 'contests' : 'problems';
    const linkedLabel = linkedType === 'contest' ? t('linkedContestOption') : t('linkedProblemOption');
    const linkedInitial = ticket.linked_type === linkedType && ticket.linked_id
        ? [{ id: ticket.linked_id, label: ticket.linked_label }]
        : [];

    return (
        <div className="space-y-4">
            <div className="space-y-2">
                <label htmlFor="ticket-title" className="text-sm font-medium text-muted-foreground block">{t('titleLabel')}</label>
                {/* A textarea so a long title wraps instead of being cut off; still one line of text. */}
                <textarea
                    id="ticket-title"
                    rows={1}
                    value={title}
                    onChange={(e) => setTitle(e.target.value.replace(/\s*\n\s*/g, ' '))}
                    className="w-full field-sizing-content resize-none rounded-md border bg-background px-3 py-2 text-base sm:text-sm focus:outline-none focus:ring-2 focus:ring-ring/40"
                />
            </div>

            <div className="grid gap-4 md:grid-cols-2">
                <EntityPicker
                    id="ticket-creator"
                    label={t('creatorLabel')}
                    value={creatorIds}
                    onChange={setCreatorIds}
                    search={searchUsers}
                    queryKey="users"
                    initialOptions={ticket.creator_id ? [{ id: ticket.creator_id, label: ticket.creator }] : []}
                    single
                    clearable={false}
                />
                <div className="space-y-2">
                    <label htmlFor="ticket-linked-type" className="text-sm font-medium text-muted-foreground block">{t('linkedItemLabel')}</label>
                    <select
                        id="ticket-linked-type"
                        value={linkedType}
                        onChange={(e) => setLinkedType(e.target.value as 'problem' | 'contest' | '')}
                        className="w-full h-11 sm:h-9 px-3 rounded-md border bg-card text-base sm:text-sm focus:outline-none focus:ring-2 focus:ring-ring/40"
                    >
                        <option value="">{t('linkedNoneOption')}</option>
                        <option value="problem">{t('linkedProblemOption')}</option>
                        <option value="contest">{t('linkedContestOption')}</option>
                    </select>
                    {linkedType !== '' && (
                        <EntityPicker
                            id="ticket-linked-item"
                            label={linkedLabel}
                            value={linkedIds}
                            onChange={setLinkedIds}
                            search={linkedSearch}
                            queryKey={linkedQueryKey}
                            initialOptions={linkedInitial}
                            single
                            clearable={false}
                        />
                    )}
                    {ticket.linked_path && (
                        <Link
                            href={linkedAdminHref(ticket)}
                            className="inline-flex items-center gap-1 text-sm text-primary hover:underline"
                        >
                            <Pencil size={14} />
                            {ticket.linked_label}
                        </Link>
                    )}
                </div>
            </div>

            <div className="flex justify-end">
                <button
                    onClick={() => saveMutation.mutate()}
                    disabled={saveMutation.isPending || !title.trim() || linkedIncomplete}
                    className="px-6 py-2 rounded-xl bg-primary text-primary-foreground font-medium text-sm hover:bg-primary/90 transition-all flex items-center gap-2 disabled:opacity-50"
                >
                    {saveMutation.isPending ? <Loader2 size={16} className="animate-spin" /> : <Save size={16} />}
                    {t('saveDetailsButton')}
                </button>
            </div>
        </div>
    );
}

interface MessageBubbleProps {
    ticketId: number;
    message: TicketMessage;
    isOP: boolean;
    onDelete: (message: TicketMessage) => void;
    onChanged: () => void;
}

function MessageBubble({ ticketId, message, isOP, onDelete, onChanged }: MessageBubbleProps) {
    const t = useTranslations('Admin.Tickets');
    const [editing, setEditing] = useState(false);
    const [draft, setDraft] = useState(message.body);
    const [authorIds, setAuthorIds] = useState<number[]>(message.user_id == null ? [] : [message.user_id]);

    const updateMutation = useMutation({
        mutationFn: (body: string) => {
            const data: AdminTicketMessageUpdateRequest = { body };
            // Only send the author when the picker changed it (profile id).
            if (authorIds[0] && authorIds[0] !== message.user_id) data.user_id = authorIds[0];
            return adminTicketApi.updateMessage(ticketId, message.id, data);
        },
        onSuccess: () => {
            toast.success(t('messageSaved'));
            setEditing(false);
            onChanged();
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('messageSaveFailed'))),
    });

    return (
        <motion.div
            initial={{ opacity: 0, y: 20 }}
            animate={{ opacity: 1, y: 0 }}
            className={cn(
                "flex gap-4",
                isOP ? "flex-row" : "flex-row-reverse"
            )}
        >
            <div className={cn(
                "w-12 h-12 rounded-md flex items-center justify-center flex-shrink-0 font-semibold text-lg overflow-hidden",
                isOP ? "bg-primary/10 text-primary" : "bg-muted text-muted-foreground"
            )}>
                {message.avatar_url
                    ? <img src={message.avatar_url} alt="" className="w-full h-full object-cover" />
                    : message.username[0]?.toUpperCase()}
            </div>
            <div className={cn(
                "flex-1 min-w-0 bg-card border rounded-md p-4 sm:p-6",
                isOP ? "" : "bg-muted/30"
            )}>
                <div className="flex flex-wrap items-center gap-x-3 gap-y-1 mb-3">
                    <span className="font-medium">{message.username}</span>
                    {isOP && (
                        <Badge className="text-xs font-medium bg-primary/10 text-primary border-primary/20">
                            <User size={12} className="inline mr-1" /> {t('ticketOwnerBadge')}
                        </Badge>
                    )}
                    <div className="flex items-center gap-1 ml-auto">
                        {!editing && (
                            <>
                                <button
                                    onClick={() => { setDraft(message.body); setEditing(true); }}
                                    aria-label={t('editMessage')}
                                    title={t('editMessage')}
                                    className="p-1.5 rounded-md text-muted-foreground hover:bg-muted hover:text-foreground transition-colors"
                                >
                                    <Pencil size={14} />
                                </button>
                                <button
                                    onClick={() => onDelete(message)}
                                    aria-label={t('deleteMessage')}
                                    title={t('deleteMessage')}
                                    className="p-1.5 rounded-md text-muted-foreground hover:bg-destructive/10 hover:text-destructive transition-colors"
                                >
                                    <Trash2 size={14} />
                                </button>
                            </>
                        )}
                        <span className="text-xs text-muted-foreground font-mono ml-2">
                            {dayjs(message.time).format('ll HH:mm')}
                        </span>
                    </div>
                </div>
                {editing ? (
                    <div className="space-y-3">
                        <EntityPicker
                            id={`message-author-${message.id}`}
                            label={t('messageAuthorLabel')}
                            value={authorIds}
                            onChange={setAuthorIds}
                            search={searchUsers}
                            queryKey="users"
                            initialOptions={message.user_id == null ? [] : [{ id: message.user_id, label: message.username }]}
                            single
                            clearable={false}
                        />
                        <textarea
                            value={draft}
                            onChange={(e) => setDraft(e.target.value)}
                            rows={4}
                            className="w-full bg-background border border-muted-foreground/10 rounded-md px-4 py-3 text-base sm:text-sm focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none resize-none"
                        />
                        <div className="flex justify-end gap-2">
                            <button
                                onClick={() => { setDraft(message.body); setEditing(false); }}
                                disabled={updateMutation.isPending}
                                className="px-4 py-2 rounded-xl bg-muted text-muted-foreground font-medium text-sm hover:bg-muted/80 transition-all flex items-center gap-2 disabled:opacity-50"
                            >
                                <X size={14} /> {t('cancelMessageButton')}
                            </button>
                            <button
                                onClick={() => updateMutation.mutate(draft)}
                                disabled={updateMutation.isPending || !draft.trim()}
                                className="px-4 py-2 rounded-xl bg-primary text-primary-foreground font-medium text-sm hover:bg-primary/90 transition-all flex items-center gap-2 disabled:opacity-50"
                            >
                                {updateMutation.isPending ? <Loader2 size={14} className="animate-spin" /> : <Save size={14} />}
                                {t('saveMessageButton')}
                            </button>
                        </div>
                    </div>
                ) : (
                    <div className="prose prose-sm dark:prose-invert max-w-none text-muted-foreground">
                        <p className="whitespace-pre-wrap break-words leading-relaxed">{message.body}</p>
                    </div>
                )}
            </div>
        </motion.div>
    );
}

export default function AdminTicketDetailPage() {
    const t = useTranslations('Admin.Tickets');
    const tc = useTranslations('Admin');
    const router = useRouter();
    const params = useParams();
    const id = params?.id as string;
    const queryClient = useQueryClient();
    // A hand-typed or stale link can carry anything in the id slot; parseInt of
    // that is NaN and the API answers 400, so the page would offer a Retry that
    // can never succeed. Ask only for a numeric id, otherwise show not found.
    const validId = /^\d+$/.test(id ?? '');
    const [replyContent, setReplyContent] = useState('');
    const [showAssignModal, setShowAssignModal] = useState(false);
    const [selectedAssignees, setSelectedAssignees] = useState<number[]>([]);
    const [userSearch, setUserSearch] = useState('');
    const debouncedUserSearch = useDebounce(userSearch.trim(), 250);
    // Names learned from the ticket and from every search result set, so a
    // chip keeps its username after the search that produced it is replaced.
    const [pickedNames, setPickedNames] = useState<Map<number, string>>(new Map());
    const [showDelete, setShowDelete] = useState(false);
    const [messageToDelete, setMessageToDelete] = useState<TicketMessage | null>(null);

    const { data: ticket, isLoading, isError, error, refetch } = useQuery({
        queryKey: ['admin-ticket', id],
        queryFn: async () => (await adminTicketApi.detail(parseInt(id))).data,
        enabled: validId,
    });

    // The notes box is a draft owned by the admin. It is seeded once per
    // ticket; replying, toggling status or assigning invalidates this same
    // query, and a refetch must not revert what is being typed.
    const notesDraft = useSeededDraft<string>(ticket ? id : null, ticket ? (ticket.notes || '') : undefined);
    const notesContent = notesDraft.value ?? '';
    const setNotesContent = notesDraft.setValue;

    // Assignees are a set: order does not change what saving would store.
    const sortedAssignees = (ids: number[]) => [...ids].sort((a, b) => a - b).join(',');
    const assignDirty = sortedAssignees(selectedAssignees) !== sortedAssignees(ticket?.assignee_ids ?? []);
    const guardedCloseAssign = useGuardedClose(assignDirty, () => setShowAssignModal(false));

    const { data: users } = useQuery({
        queryKey: ['admin-users-search', debouncedUserSearch],
        queryFn: async () => {
            if (!debouncedUserSearch) return { data: [], total: 0 };
            const res = await adminUserApi.list(1, 20, { search: debouncedUserSearch });
            return res.data;
        },
        enabled: showAssignModal
    });

    const replyMutation = useMutation({
        mutationFn: async (body: string) => {
            const res = await api.post(`/ticket/${id}/message`, { body });
            return res.data;
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-ticket', id] });
            setReplyContent('');
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('messageSaveFailed'))),
    });

    const statusMutation = useMutation({
        mutationFn: async (status: TicketStatus) => {
            const res = await adminTicketApi.setStatus(parseInt(id), status);
            return res.data;
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-ticket', id] });
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('statusChangeFailed'))),
    });

    const updateNotesMutation = useMutation({
        mutationFn: async (notes: string) => {
            const res = await adminTicketApi.updateNotes(parseInt(id), notes);
            return res.data;
        },
        onSuccess: (_data, notes) => {
            // The draft now matches what the server holds: it is no longer dirty.
            notesDraft.commit(notes);
            queryClient.invalidateQueries({ queryKey: ['admin-ticket', id] });
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('notesSaveFailed'))),
    });

    const deleteMessageMutation = useMutation({
        mutationFn: (messageId: number) => adminTicketApi.deleteMessage(parseInt(id), messageId),
        onSuccess: () => {
            toast.success(t('messageDeleted'));
            queryClient.invalidateQueries({ queryKey: ['admin-ticket', id] });
            setMessageToDelete(null);
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('messageDeleteFailed'))),
    });

    const assignMutation = useMutation({
        mutationFn: async (profileIds: number[]) => {
            const res = await adminTicketApi.assign(parseInt(id), profileIds);
            return res.data;
        },
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-ticket', id] });
            setShowAssignModal(false);
            setSelectedAssignees([]);
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('assignFailed'))),
    });

    const deleteMutation = useMutation({
        mutationFn: () => adminTicketApi.delete(parseInt(id)),
        onSuccess: () => {
            queryClient.removeQueries({ queryKey: ['admin-ticket', id] });
            queryClient.invalidateQueries({ queryKey: ['admin-tickets'] });
            router.push('/admin/tickets');
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('deleteTicketError'))),
    });

    if (!validId) {
        return (
            <div className="max-w-2xl mx-auto text-center py-20">
                <TicketIcon size={64} className="mx-auto text-muted-foreground opacity-20 mb-4" />
                <h2 className="text-2xl font-semibold mb-2">{t('notFoundTitle')}</h2>
                <p className="text-muted-foreground mb-6">{t('notFoundDesc')}</p>
                <Link
                    href="/admin/tickets"
                    className="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors"
                >
                    <ArrowLeft size={18} />
                    {t('backToTickets')}
                </Link>
            </div>
        );
    }

    if (isLoading) {
        return (
            <div className="max-w-6xl mx-auto space-y-8 mt-4 pb-20">
                <Skeleton className="h-12 w-48 rounded-xl" />
                <Skeleton className="h-64 rounded-md" />
                <Skeleton className="h-96 rounded-md" />
            </div>
        );
    }

    // Cached details survive a failed background refetch (React Query v5), so
    // an unsaved title/creator/link edit or a message being edited stays.
    if (isError && !ticket && (error as ApiError)?.response?.status !== 404) {
        return (
            <ErrorState
                message={apiErrorMessage(error, t('loadFailed'))}
                onRetry={() => refetch()}
            />
        );
    }

    if (!ticket) {
        return (
            <div className="max-w-2xl mx-auto text-center py-20">
                <TicketIcon size={64} className="mx-auto text-muted-foreground opacity-20 mb-4" />
                <h2 className="text-2xl font-semibold mb-2">{t('notFoundTitle')}</h2>
                <p className="text-muted-foreground mb-6">{t('notFoundDesc')}</p>
                <Link
                    href="/admin/tickets"
                    className="inline-flex items-center gap-2 px-6 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-colors"
                >
                    <ArrowLeft size={18} />
                    {t('backToTickets')}
                </Link>
            </div>
        );
    }

    const handleReply = () => {
        if (!replyContent.trim()) return;
        replyMutation.mutate(replyContent);
    };

    const handleNotesBlur = () => {
        // Only save a draft the admin actually edited. After someone else
        // changes the notes, a refetch leaves an untouched draft stale; saving
        // it would silently revert their change.
        if (notesContent === (notesDraft.seeded ?? '')) return;
        updateNotesMutation.mutate(notesContent);
    };

    const handleAssign = () => {
        assignMutation.mutate(selectedAssignees);
    };

    const toggleAssignee = (user: { id: number; username: string }, selected: boolean) => {
        if (selected) {
            setSelectedAssignees(prev => [...prev, user.id]);
            setPickedNames(prev => new Map(prev).set(user.id, user.username));
        } else {
            setSelectedAssignees(prev => prev.filter(id => id !== user.id));
        }
    };

    const assigneeLabel = (profileId: number) =>
        pickedNames.get(profileId)
        ?? users?.data?.find(u => u.id === profileId)?.username
        ?? `#${profileId}`;

    const openAssignModal = () => {
        setSelectedAssignees(ticket.assignee_ids ?? []);
        setPickedNames(new Map(
            (ticket.assignee_ids ?? []).map((profileId, i) =>
                [profileId, ticket.assignees[i] ?? `#${profileId}`] as const),
        ));
        setUserSearch('');
        setShowAssignModal(true);
    };

    const currentStatus = ticketStatus(ticket);

    return (
        <div className="max-w-6xl mx-auto space-y-8 mt-4 pb-20">
            {/* Back Button */}
            <Link
                href="/admin/tickets"
                className="inline-flex items-center gap-2 text-sm font-medium text-muted-foreground hover:text-primary transition-colors"
            >
                <ArrowLeft size={16} />
                {t('backToAdminTickets')}
            </Link>

            {/* Header */}
            <div className="bg-card border rounded-md p-4 sm:p-8 shadow-sm">
                <div className="flex flex-col sm:flex-row sm:items-start justify-between gap-4 mb-6">
                    <div className="flex items-center gap-4 flex-wrap">
                        <TicketStatusIcon
                            is_open={ticket.is_open}
                            is_contributive={ticket.is_contributive}
                            size={32}
                        />
                        <div className="flex flex-wrap items-center gap-4 text-muted-foreground">
                            <div className="flex items-center gap-2">
                                <Clock size={14} />
                                <span className="text-xs font-medium ">{t('createdLabel', { time: dayjs(ticket.created).fromNow() })}</span>
                            </div>
                            <div className="flex items-center gap-2">
                                <MessageSquare size={14} />
                                <span className="text-xs font-medium ">{t('messagesCount', { count: ticket.messages.length })}</span>
                            </div>
                        </div>
                    </div>
                    <div className="flex items-center gap-1 rounded-xl border bg-muted/40 p-1">
                        {([
                            { status: 'open' as const, label: t('openBadge'), Icon: AlertCircle },
                            { status: 'closed' as const, label: t('closedBadge'), Icon: XCircle },
                            { status: 'resolved' as const, label: t('resolvedBadge'), Icon: CheckCircle2 },
                        ]).map(({ status, label, Icon }) => (
                            <button
                                key={status}
                                type="button"
                                onClick={() => statusMutation.mutate(status)}
                                disabled={statusMutation.isPending || currentStatus === status}
                                aria-pressed={currentStatus === status}
                                className={cn(
                                    "flex-auto px-2 sm:px-3 py-2 max-sm:min-h-10 rounded-lg font-medium text-sm whitespace-nowrap flex items-center justify-center gap-2 transition-all",
                                    currentStatus === status
                                        ? status === 'resolved'
                                            ? "bg-success/15 text-success"
                                            : status === 'open'
                                                ? "bg-warning/15 text-warning"
                                                : "bg-background text-foreground shadow-sm"
                                        : "text-muted-foreground hover:text-foreground hover:bg-muted"
                                )}
                            >
                                <Icon size={16} className="max-sm:hidden" />
                                {label}
                            </button>
                        ))}
                    </div>
                </div>

                <h1 className="text-xl font-semibold tracking-tight [overflow-wrap:anywhere] sm:text-3xl">{ticket.title}</h1>
                <p className="mt-2 text-sm text-muted-foreground">
                    <span data-name className="font-medium text-foreground">{ticket.creator}</span>
                    {ticket.linked_path && <> · <Link href={linkedAdminHref(ticket)} className="text-primary underline-offset-4 hover:underline">{ticket.linked_label}</Link></>}
                </p>
            </div>

            {/* Messages */}
            <div className="space-y-6">
                {ticket.messages.length > 0 ? (
                    ticket.messages.map((message) => (
                        <MessageBubble
                            key={message.id}
                            ticketId={ticket.id}
                            message={message}
                            isOP={message.username === ticket.creator}
                            onDelete={setMessageToDelete}
                            onChanged={() => queryClient.invalidateQueries({ queryKey: ['admin-ticket', id] })}
                        />
                    ))
                ) : (
                    <div className="text-center py-12 text-muted-foreground border-2 border-dashed rounded-md">
                        <MessageSquare size={48} className="mx-auto mb-4 opacity-10" />
                        <p className="font-medium">{t('noMessagesYet')}</p>
                    </div>
                )}
            </div>

            {/* Reply Form */}
            {ticket.is_open && (
                <div className="bg-card border rounded-md p-4 sm:p-8 shadow-sm">
                    <h3 className="text-xl font-semibold mb-4 flex items-center gap-2">
                        <MessageSquare size={20} className="text-primary" />
                        {t('replyTitle')}
                    </h3>
                    <div className="space-y-4">
                        <textarea
                            value={replyContent}
                            onChange={(e) => setReplyContent(e.target.value)}
                            placeholder={t('replyPlaceholder')}
                            rows={6}
                            className="w-full bg-muted/30 border border-muted-foreground/10 rounded-md px-4 py-3 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none resize-none"
                        />
                        <div className="flex justify-end">
                            <button
                                onClick={handleReply}
                                disabled={replyMutation.isPending || !replyContent.trim()}
                                className="px-6 py-3 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-all flex items-center gap-2 disabled:opacity-50 "
                            >
                                {replyMutation.isPending ? (
                                    <Loader2 size={18} className="animate-spin" />
                                ) : (
                                    <Send size={18} />
                                )}
                                {t('sendReplyButton')}
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {/* Internal Notes */}
            <div className="bg-card border rounded-md p-4 sm:p-8 shadow-sm">
                <h3 className="text-xl font-semibold mb-4 flex items-center gap-2">
                    <FileText size={20} className="text-primary" />
                    {t('internalNotesTitle')}
                </h3>
                <textarea
                    value={notesContent}
                    onChange={(e) => setNotesContent(e.target.value)}
                    onBlur={handleNotesBlur}
                    placeholder={t('notesPlaceholder')}
                    rows={4}
                    className="w-full bg-muted/30 border border-muted-foreground/10 rounded-md px-4 py-3 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none resize-none"
                />
                {updateNotesMutation.isPending && (
                    <p className="text-xs text-muted-foreground mt-2">{t('savingIndicator')}</p>
                )}
            </div>

            {/* Rarely changed */}
            <div className="bg-card border rounded-md p-4 sm:p-8 shadow-sm">
                <h2 className="text-xl font-semibold mb-4">{t('detailsTitle')}</h2>
                <TicketDetailsForm
                    key={ticket.id}
                    ticket={ticket}
                    onSaved={() => queryClient.invalidateQueries({ queryKey: ['admin-ticket', id] })}
                />

                {/* Assignees */}
                <div className="mt-6 pt-6 border-t flex flex-wrap items-center gap-4">
                    <div className="flex items-center gap-2 text-muted-foreground">
                        <Users size={14} />
                        <span className="text-xs font-medium ">{t('assigneesLabel')}</span>
                    </div>
                    {ticket.assignees.length > 0 ? (
                        <div className="flex flex-wrap gap-2">
                            {ticket.assignees.map((assignee) => (
                                <Badge key={assignee} variant="secondary" className="text-xs font-medium ">
                                    <User size={12} className="inline mr-1" /> {assignee}
                                </Badge>
                            ))}
                        </div>
                    ) : (
                        <span className="text-xs font-medium text-muted-foreground/50">{t('unassigned')}</span>
                    )}
                    <button
                        onClick={openAssignModal}
                        className="ml-auto px-4 py-2 rounded-xl bg-primary/10 text-primary font-medium text-sm hover:bg-primary/20 transition-all flex items-center gap-2"
                    >
                        <UserPlus size={14} />
                        {t('manageAssigneesButton')}
                    </button>
                </div>
            </div>

            {/* Danger zone */}
            <div className="flex items-center justify-between gap-4 border border-destructive/30 rounded-md p-4">
                <p className="text-sm text-muted-foreground">{t('deleteTicketHint')}</p>
                <button
                    onClick={() => { deleteMutation.reset(); setShowDelete(true); }}
                    className="px-4 py-2 rounded-xl bg-destructive/10 text-destructive hover:bg-destructive/20 font-medium text-sm shrink-0 flex items-center gap-2 transition-all"
                >
                    <Trash2 size={16} />
                    {t('deleteTicketButton')}
                </button>
            </div>

            <ConfirmDialog
                isOpen={showDelete}
                onClose={() => setShowDelete(false)}
                onConfirm={() => deleteMutation.mutate()}
                title={t('deleteTicketTitle')}
                description={t('deleteTicketConfirm')}
                confirmText={tc('common.delete')}
                cancelText={tc('common.cancel')}
                isLoading={deleteMutation.isPending}
            >
                {deleteMutation.isError && (
                    <p role="alert" className="text-sm text-destructive">
                        {adminErrorMessage(deleteMutation.error, t('deleteTicketError'))}
                    </p>
                )}
            </ConfirmDialog>

            <ConfirmDialog
                isOpen={messageToDelete !== null}
                onClose={() => setMessageToDelete(null)}
                onConfirm={() => messageToDelete && deleteMessageMutation.mutate(messageToDelete.id)}
                title={t('deleteMessageTitle')}
                description={t('deleteMessageConfirm')}
                confirmText={tc('common.delete')}
                cancelText={tc('common.cancel')}
                isLoading={deleteMessageMutation.isPending}
            />

            {/* Assign Modal: mounted only while open, like the other pop-ups, so
                a close that lands in the same commit as the discard confirm's
                teardown restores focus to the opener instead of the dying panel. */}
            {showAssignModal && (
                <Dialog
                    open
                    onOpenChange={(open) => { if (!open) void guardedCloseAssign(); }}
                    className="max-w-lg"
                >
                    <DialogHeader>
                        <DialogTitle className="flex items-center gap-2">
                            <Users size={20} className="text-primary" />
                            {t('assignModalTitle')}
                        </DialogTitle>
                        <DialogClose ariaLabel={tc('common.close')} />
                    </DialogHeader>

                    <DialogContent className="space-y-4">
                        <input
                            data-dialog-initial-focus
                            type="text"
                            placeholder={t('searchUsersPlaceholder')}
                            aria-label={t('searchUsersPlaceholder')}
                            className="w-full h-12 bg-muted/30 border border-muted-foreground/10 rounded-md px-4 text-base sm:text-sm font-medium focus:ring-2 focus:ring-primary/20 focus:border-primary/30 transition-all outline-none"
                            value={userSearch}
                            onChange={(e) => setUserSearch(e.target.value)}
                        />
                        {selectedAssignees.length > 0 && (
                            <ul className="flex flex-wrap gap-1.5">
                                {selectedAssignees.map((profileId) => (
                                    <li
                                        key={profileId}
                                        className="inline-flex items-center gap-1 rounded-md border bg-muted/50 pl-2 pr-1 py-0.5 text-sm"
                                    >
                                        <span>{assigneeLabel(profileId)}</span>
                                        <button
                                            type="button"
                                            aria-label={tc('picker.remove', { label: assigneeLabel(profileId) })}
                                            onClick={() => setSelectedAssignees(selectedAssignees.filter(id => id !== profileId))}
                                            className="inline-flex items-center justify-center p-0.5 rounded hover:bg-muted text-muted-foreground hover:text-foreground max-sm:min-h-10 max-sm:min-w-10"
                                        >
                                            <X size={14} />
                                        </button>
                                    </li>
                                ))}
                            </ul>
                        )}
                        <div className="space-y-2">
                            {users?.data?.map((user) => (
                                <label
                                    key={user.id}
                                    className={cn(
                                        "flex items-center gap-3 p-4 rounded-md border cursor-pointer transition-all",
                                        selectedAssignees.includes(user.id)
                                            ? "bg-primary/10 border-primary"
                                            : "bg-muted/30 border-transparent hover:bg-muted"
                                    )}
                                >
                                    <input
                                        type="checkbox"
                                        checked={selectedAssignees.includes(user.id)}
                                        onChange={(e) => toggleAssignee(user, e.target.checked)}
                                        className="w-4 h-4 rounded"
                                    />
                                    <span className="font-medium">{user.username}</span>
                                    {user.is_staff && (
                                        <Badge variant="secondary" className="text-xs font-medium ">
                                            {t('staffBadge')}
                                        </Badge>
                                    )}
                                </label>
                            ))}
                        </div>
                    </DialogContent>

                    <DialogFooter>
                        <button
                            type="button"
                            onClick={() => void guardedCloseAssign()}
                            className="px-6 py-3 max-sm:min-h-10 rounded-xl bg-muted text-muted-foreground font-medium hover:bg-muted/80 transition-all"
                        >
                            {tc('common.cancel')}
                        </button>
                        <button
                            type="button"
                            onClick={handleAssign}
                            disabled={assignMutation.isPending}
                            className="px-6 py-3 max-sm:min-h-10 rounded-xl bg-primary text-primary-foreground font-medium hover:bg-primary/90 transition-all flex items-center justify-center gap-2 disabled:opacity-50"
                        >
                            {assignMutation.isPending && <Loader2 size={18} className="animate-spin" />}
                            {t('assignButton')}
                        </button>
                    </DialogFooter>
                </Dialog>
            )}
        </div>
    );
}