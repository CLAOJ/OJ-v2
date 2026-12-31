'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { UserPlus } from 'lucide-react';
import { adminGroupsApi, type GroupUpdateRequest } from '@/lib/adminApi';
import { searchUsers } from '@/lib/adminSearch';
import { apiErrorMessage, type ApiError } from '@/lib/api';
import { invalidateAccess, useAdminGroups, useAdminPermissions } from '@/hooks/useAdminGroups';
import { useDebounce } from '@/hooks/useDebounce';
import { useGuardedClose } from '@/hooks/useGuardedClose';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useNameStyles } from '@/components/providers/NameStyles';
import { PermissionPicker, PermissionSummary } from '@/components/admin/PermissionPicker';
import { StyledName } from '@/components/admin/StyledName';
import { Button } from '@/components/ui/Button';
import { Dialog, DialogClose, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
import { Skeleton } from '@/components/ui/Skeleton';
import { difference } from '@/lib/permissionLevels';
import { sameIds } from '@/lib/adminUser';
import { BUILT_IN_STYLES } from '@/lib/memberAccess';
import type { GroupDetail, PermissionInfo, PermissionObject } from '@/types';

/** What a 409 of the group routes says, if it is one. */
export function conflictOf(err: unknown) {
    const res = (err as ApiError)?.response;
    if (res?.status !== 409) return null;
    return res.data as { code?: string; count?: number; usernames?: string[] };
}

interface GroupEditorProps {
    /** null for a new group. */
    groupId: number | null;
    canManage: boolean;
    onClose: () => void;
    /** Goes on with the new group, to give it members and a style. */
    onCreated: (id: number) => void;
}

export function GroupEditor({ groupId, canManage, onClose, onCreated }: GroupEditorProps) {
    const t = useTranslations('AdminGroups');
    const [dirty, setDirty] = useState(false);
    const close = useGuardedClose(dirty, onClose);
    const perms = useAdminPermissions();
    const detail = useQuery({
        queryKey: ['admin-group', groupId],
        queryFn: async () => (await adminGroupsApi.detail(groupId as number)).data,
        enabled: groupId !== null,
        // The form and its version start from this, so never from an earlier visit.
        gcTime: 0,
        staleTime: 0,
    });
    const failed = (perms.isError && !perms.data) || (detail.isError && !detail.data);
    const ready = perms.data && (groupId === null || detail.data);

    return (
        <Dialog open onOpenChange={open => { if (!open) close(); }} className="max-w-3xl">
            <DialogHeader>
                <DialogTitle>{groupId === null ? t('createGroup') : canManage ? t('editNamed', { name: detail.data?.name ?? '' }) : detail.data?.name ?? ''}</DialogTitle>
                <DialogClose ariaLabel={t('close')} />
            </DialogHeader>
            <DialogContent>
                {failed ? (
                    <ErrorState message={t('loadFailed')} onRetry={() => { if (perms.isError) perms.refetch(); if (detail.isError) detail.refetch(); }} />
                ) : !ready ? (
                    <Skeleton className="h-96 rounded-md" />
                ) : (
                    <GroupForm
                        key={groupId ?? 'new'}
                        group={detail.data}
                        {...perms.data!}
                        canManage={canManage}
                        onDirty={setDirty}
                        onClose={onClose}
                        onCancel={close}
                        onCreated={onCreated}
                    />
                )}
            </DialogContent>
        </Dialog>
    );
}

function GroupForm({ group, objects, permissions, canManage, onDirty, onClose, onCancel, onCreated }: {
    group?: GroupDetail;
    objects: PermissionObject[];
    permissions: PermissionInfo[];
    canManage: boolean;
    onDirty: (dirty: boolean) => void;
    onClose: () => void;
    onCancel: () => void;
    onCreated: (id: number) => void;
}) {
    const t = useTranslations('AdminGroups');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    // What the group was when the form opened: a refetch must not move it, or
    // the version would no longer tell that somebody else changed the group.
    const [first] = useState({
        name: group?.name ?? '', style: group?.name_style ?? '', ids: group?.permission_ids ?? [],
        version: group?.version,
    });
    const [name, setName] = useState(first.name);
    const [style, setStyle] = useState(first.style);
    const [ids, setIds] = useState<number[]>(first.ids);
    const [dismissed, setDismissed] = useState<number[]>([]);
    const [waitingFirst] = useState(group?.new_permission_ids ?? []);
    const waiting = waitingFirst.filter(id => !dismissed.includes(id));
    const [error, setError] = useState('');

    const { data: styles } = useNameStyles();
    const optional = Object.keys(styles?.styles ?? {}).filter(k => !BUILT_IN_STYLES.includes(k));

    const change = <T,>(set: (v: T) => void, next: { name?: string; style?: string; ids?: number[]; dismissed?: number[] }) => (v: T) => {
        set(v);
        setError('');
        const now = { name, style, ids, dismissed, ...next };
        onDirty(now.name !== first.name || now.style !== first.style || !sameIds(now.ids, first.ids) || now.dismissed.length > 0);
    };
    const changeName = (v: string) => change(setName, { name: v })(v);
    const changeStyle = (v: string) => change(setStyle, { style: v })(v);
    const changeIds = (v: number[]) => change(setIds, { ids: v })(v);
    const dismiss = (v: number[]) => change(setDismissed, { dismissed: [...dismissed, ...v] })([...dismissed, ...v]);

    const { added, removed } = difference(first.ids, ids);
    const dirty = name !== first.name || style !== first.style || added + removed > 0 || dismissed.length > 0;

    const save = useMutation({
        mutationFn: async () => {
            if (!group) return (await adminGroupsApi.create({ name: name.trim(), permission_ids: ids })).data.id;
            const data: GroupUpdateRequest = { version: first.version };
            if (name.trim() !== first.name) data.name = name.trim();
            if (style !== first.style) data.name_style = style;
            if (added + removed > 0) data.permission_ids = ids;
            if (dismissed.length > 0) data.dismiss_permission_ids = dismissed;
            for (;;) {
                try {
                    await adminGroupsApi.update(group.id, data);
                    break;
                } catch (err) {
                    const conflict = conflictOf(err);
                    if (conflict?.code === 'changed' && data.version) {
                        if (!await confirm(t('changedByOther'), { title: t('changedTitle'), confirmText: t('overwrite') })) return null;
                        data.version = undefined;
                    } else if (conflict?.code === 'style_in_use' && !data.confirm) {
                        const text = t('styleInUse', { count: conflict.count ?? 0, names: (conflict.usernames ?? []).join(', ') });
                        if (!await confirm(text, { title: t('styleInUseTitle'), confirmText: t('continue') })) return null;
                        data.confirm = true;
                    } else throw err;
                }
            }
            return group.id;
        },
        onSuccess: id => {
            if (id === null) return;
            toast.success(t('saved'));
            invalidateAccess(queryClient);
            onDirty(false);
            if (group) onClose();
            else onCreated(id);
        },
        onError: err => setError(conflictOf(err)?.code === 'name_taken' ? t('nameTaken') : apiErrorMessage(err, t('saveFailed'))),
    });

    return (
        <form
            onSubmit={e => {
                e.preventDefault();
                if (!name.trim()) setError(t('nameRequired'));
                else save.mutate();
            }}
        >
            <div className="space-y-6">
                <div className="grid gap-4 sm:grid-cols-2">
                    <div className="space-y-1.5">
                        <Label htmlFor="group-name">{t('groupName')}</Label>
                        <Input id="group-name" value={name} maxLength={150} disabled={!canManage} placeholder={t('groupNamePlaceholder')} onChange={e => changeName(e.target.value)} />
                    </div>
                    {group ? (
                        <div className="space-y-1.5">
                            <Label htmlFor="group-style">{t('nameStyle')}</Label>
                            <Select id="group-style" value={style} disabled={!canManage} onChange={e => changeStyle(e.target.value)}>
                                <option value="">{t('noStyle')}</option>
                                {[...new Set([...optional, style].filter(Boolean))].map(k => <option key={k} value={k}>{k}</option>)}
                            </Select>
                            {style && (
                                <p className="text-sm">
                                    <StyledName name={t('exampleName')} look={styles?.styles[style]} />
                                </p>
                            )}
                        </div>
                    ) : <CopyFrom onCopy={changeIds} />}
                </div>

                {group && <GroupMembersEditor group={group} canManage={canManage} />}

                <section className="space-y-2">
                    <h3 className="font-semibold">{t('permissions')}</h3>
                    <PermissionPicker objects={objects} permissions={permissions} value={ids} onChange={changeIds} disabled={!canManage || save.isPending} waiting={waiting} onDismiss={dismiss} />
                </section>
            </div>

            <div className="sticky -bottom-1 z-10 mt-6 space-y-3 border-t bg-popover pb-2 pt-3">
                <p className="line-clamp-3 text-sm text-muted-foreground" data-testid="group-summary">
                    <PermissionSummary objects={objects} permissions={permissions} value={ids} waiting={waiting} />
                </p>
                {error && <p role="alert" className="text-sm text-destructive">{error}</p>}
                <div className="flex flex-wrap items-center justify-end gap-2">
                    {dirty && (
                        <span role="status" className="mr-auto text-sm text-muted-foreground">
                            {added + removed > 0 ? t('unsavedPermissions', { added, removed }) : t('unsaved')}
                        </span>
                    )}
                    <Button type="button" variant="outline" onClick={onCancel} disabled={save.isPending}>
                        {canManage ? t('cancel') : t('close')}
                    </Button>
                    {canManage && (
                        <Button type="submit" loading={save.isPending} disabled={!!group && !dirty}>
                            {group ? t('save') : t('create')}
                        </Button>
                    )}
                </div>
            </div>
        </form>
    );
}

function CopyFrom({ onCopy }: { onCopy: (ids: number[]) => void }) {
    const t = useTranslations('AdminGroups');
    const { data: groups = [] } = useAdminGroups();
    const [from, setFrom] = useState('');
    const copy = useMutation({
        mutationFn: async (id: number) => (await adminGroupsApi.detail(id)).data.permission_ids,
        onSuccess: onCopy,
        onError: err => { setFrom(''); toast.error(apiErrorMessage(err, t('loadFailed'))); },
    });
    if (groups.length === 0) return null;
    return (
        <div className="space-y-1.5">
            <Label htmlFor="group-copy">{t('copyFrom')}</Label>
            <Select
                id="group-copy"
                value={from}
                disabled={copy.isPending}
                onChange={e => {
                    setFrom(e.target.value);
                    if (e.target.value) copy.mutate(Number(e.target.value));
                }}
            >
                <option value="">{t('copyNone')}</option>
                {groups.map(g => <option key={g.id} value={g.id}>{g.name}</option>)}
            </Select>
        </div>
    );
}

/** Members join and leave at once. The search only finds people to add; the list shows the first 100 members. */
function GroupMembersEditor({ group, canManage }: { group: GroupDetail; canManage: boolean }) {
    const t = useTranslations('AdminGroups');
    const queryClient = useQueryClient();
    const [term, setTerm] = useState('');
    const debounced = useDebounce(term.trim(), 300);

    const { data, isLoading, isError, refetch } = useQuery({
        queryKey: ['admin-group-members', group.id],
        queryFn: async () => (await adminGroupsApi.members(group.id, 1, 100)).data,
    });
    const members = data?.data ?? [];
    const total = data?.total ?? members.length;

    const apply = useMutation({
        mutationFn: ({ id, join }: { id: number; join: boolean }) =>
            join ? adminGroupsApi.addMember(group.id, id) : adminGroupsApi.removeMember(group.id, id),
        onSuccess: () => {
            setTerm('');
            invalidateAccess(queryClient, !!group.name_style);
        },
        onError: (err, { join }) => toast.error(apiErrorMessage(err, join ? t('addMemberFailed') : t('removeMemberFailed'))),
    });

    const { data: found = [], isFetching: searching } = useQuery({
        queryKey: ['admin-user-search-for-group', group.id, debounced],
        queryFn: () => searchUsers(debounced),
        enabled: canManage && debounced.length >= 2,
    });
    const addable = found.filter(c => !members.some(m => m.id === c.id));

    return (
        <section className="space-y-2">
            <h3 className="font-semibold">{t('memberCount', { count: total })}</h3>
            {canManage && (
                <Input
                    value={term}
                    onChange={e => setTerm(e.target.value)}
                    // Enter would save the group.
                    onKeyDown={e => { if (e.key === 'Enter') e.preventDefault(); }}
                    placeholder={t('searchUsersPlaceholder')}
                    aria-label={t('addMember')}
                />
            )}
            {canManage && debounced.length >= 2 && (
                <div className="max-h-44 divide-y overflow-y-auto rounded-md border">
                    {searching ? <p className="p-3 text-sm text-muted-foreground">{t('loading')}</p>
                        : addable.length === 0 ? <p className="p-3 text-sm text-muted-foreground">{t('noUsersFound')}</p>
                            : addable.map(u => (
                                <button
                                    key={u.id}
                                    type="button"
                                    disabled={apply.isPending}
                                    onClick={() => apply.mutate({ id: u.id, join: true })}
                                    className="flex min-h-10 w-full items-center justify-between gap-2 px-3 py-2 text-left text-sm hover:bg-muted/50"
                                >
                                    <span className="min-w-0 truncate">{u.label}</span>
                                    <UserPlus aria-hidden size={14} className="shrink-0 text-primary" />
                                </button>
                            ))}
                </div>
            )}

            {isError ? <ErrorState message={t('membersFailed')} onRetry={() => refetch()} /> : (
                <ul className="max-h-56 divide-y overflow-y-auto rounded-md border">
                    {isLoading ? <li className="p-3 text-sm text-muted-foreground">{t('loading')}</li>
                        : total === 0 ? <li className="p-3 text-sm text-muted-foreground">{t('noMembers')}</li>
                            : members.map(m => (
                                <li key={m.id} className="flex items-center justify-between gap-3 px-3 py-1.5">
                                    <span className="min-w-0">
                                        <span className="block truncate text-sm font-medium">{m.username}</span>
                                        <span className="block truncate text-xs text-muted-foreground">{m.email}</span>
                                    </span>
                                    {canManage && (
                                        <Button
                                            type="button"
                                            variant="ghost"
                                            size="sm"
                                            className="shrink-0 text-destructive hover:text-destructive"
                                            aria-label={t('removeMemberNamed', { name: m.username })}
                                            disabled={apply.isPending}
                                            onClick={() => apply.mutate({ id: m.id, join: false })}
                                        >
                                            {t('removeMember')}
                                        </Button>
                                    )}
                                </li>
                            ))}
                </ul>
            )}
            <p className="text-xs text-muted-foreground">
                {total > members.length && !isLoading && !isError ? `${t('membersShowing', { shown: members.length, total })} ` : ''}
                {canManage && t('membersApplyImmediately')}
            </p>
        </section>
    );
}
