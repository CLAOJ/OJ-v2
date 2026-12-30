'use client';

import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { AlertTriangle, ArrowDown, ArrowUp, Edit, Eye, Plus, Shield, Trash2 } from 'lucide-react';
import { adminGroupsApi, adminUserApi } from '@/lib/adminApi';
import { apiErrorMessage } from '@/lib/api';
import { invalidateAccess, useAdminGroups } from '@/hooks/useAdminGroups';
import { useAuth } from '@/components/providers/AuthProvider';
import { useNameStyles } from '@/components/providers/NameStyles';
import { conflictOf, GroupEditor } from '@/components/admin/GroupEditor';
import { StyledName } from '@/components/admin/StyledName';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { ConfirmDialog } from '@/components/ui/ConfirmDialog';
import { ErrorState } from '@/components/ui/ErrorState';
import { Skeleton } from '@/components/ui/Skeleton';
import { SortableList } from '@/components/ui/SortableList';
import { Link } from '@/navigation';
import type { Group } from '@/types';

export default function AdminGroupsPage() {
    const t = useTranslations('AdminGroups');
    const queryClient = useQueryClient();
    const { user } = useAuth();
    const canManage = !!user?.is_admin;
    const { data: groups, isLoading, isError, refetch } = useAdminGroups();
    const { data: styles } = useNameStyles();
    /** null: closed, 0: a new group. */
    const [editing, setEditing] = useState<number | null>(null);
    const [deleting, setDeleting] = useState<Group | null>(null);
    /** The order while it is changed, before the server has it. */
    const [draft, setDraft] = useState<number[] | null>(null);

    const byId = new Map((groups ?? []).map(g => [g.id, g]));
    const serverOrder = (groups ?? []).map(g => g.id);
    const order = draft && draft.length === serverOrder.length && draft.every(id => byId.has(id)) ? draft : serverOrder;

    const reorder = useMutation({
        mutationFn: (ids: number[]) => adminGroupsApi.reorder(ids),
        onError: err => toast.error(conflictOf(err)?.code === 'changed' ? t('orderChanged') : apiErrorMessage(err, t('saveFailed'))),
        onSettled: async () => {
            await queryClient.invalidateQueries({ queryKey: ['admin-groups'] });
            queryClient.invalidateQueries({ queryKey: ['name-styles'] });
            setDraft(null);
        },
    });
    const move = (from: number, to: number) => {
        const next = [...order];
        next.splice(to, 0, ...next.splice(from, 1));
        setDraft(next);
        reorder.mutate(next);
    };

    return (
        <div className="space-y-6">
            <div className="flex flex-col items-start justify-between gap-4 md:flex-row md:items-center">
                <div>
                    <h1 className="flex items-center gap-3 text-3xl font-semibold">
                        <Shield className="text-primary" size={32} />
                        {t('title')}
                    </h1>
                    <p className="mt-1 text-muted-foreground">{t('subtitle')}</p>
                </div>
                {canManage && (
                    <Button onClick={() => setEditing(0)}>
                        <Plus className="mr-2 h-4 w-4" />
                        {t('createGroup')}
                    </Button>
                )}
            </div>

            <AccessLinks />

            {isLoading ? (
                <div className="space-y-3">{[1, 2, 3].map(i => <Skeleton key={i} className="h-20 rounded-md" />)}</div>
            ) : isError && !groups ? (
                <ErrorState message={t('loadFailed')} onRetry={() => refetch()} />
            ) : order.length === 0 ? (
                <p className="py-12 text-center text-muted-foreground">{t('noGroups')}</p>
            ) : (
                <>
                    <SortableList
                        ids={order}
                        onReorder={setDraft}
                        onDrop={() => { if (draft) reorder.mutate(draft); }}
                        handleLabel={id => t('moveNamed', { name: byId.get(id)?.name ?? '' })}
                        className="divide-y rounded-md border"
                        itemClassName="relative bg-card first:rounded-t-md last:rounded-b-md"
                    >
                        {(id, i, handle) => {
                            const g = byId.get(id)!;
                            return (
                                <div className="flex flex-wrap items-center gap-x-3 gap-y-1 p-3">
                                    {canManage && order.length > 1 && handle}
                                    <div className="min-w-0 flex-1 basis-40">
                                        <div className="flex flex-wrap items-center gap-x-2">
                                            <button type="button" onClick={() => setEditing(id)} className="min-w-0 break-words text-left font-semibold underline-offset-4 hover:text-primary hover:underline">
                                                {g.name}
                                            </button>
                                            {g.name_style && (
                                                <span className="text-sm"><StyledName name={g.name_style} look={styles?.styles[g.name_style]} /></span>
                                            )}
                                            {!!g.new_permissions && <Badge variant="warning">{t('newPermissions', { count: g.new_permissions })}</Badge>}
                                        </div>
                                        <p className="text-sm text-muted-foreground">
                                            {[
                                                t('memberCount', { count: g.user_count }),
                                                t('permissionCount', { count: g.permission_count }),
                                                g.needs_admin && t('needsAdmin'),
                                            ].filter(Boolean).join(' · ')}
                                        </p>
                                    </div>
                                    <div className="ml-auto flex shrink-0">
                                        {canManage && order.length > 1 && (
                                            <>
                                                <Button variant="ghost" size="icon" disabled={i === 0 || reorder.isPending} onClick={() => move(i, i - 1)} aria-label={t('moveUp', { name: g.name })} title={t('moveUp', { name: g.name })}>
                                                    <ArrowUp className="h-4 w-4" />
                                                </Button>
                                                <Button variant="ghost" size="icon" disabled={i === order.length - 1 || reorder.isPending} onClick={() => move(i, i + 1)} aria-label={t('moveDown', { name: g.name })} title={t('moveDown', { name: g.name })}>
                                                    <ArrowDown className="h-4 w-4" />
                                                </Button>
                                            </>
                                        )}
                                        <Button variant="ghost" size="icon" onClick={() => setEditing(id)} aria-label={t(canManage ? 'editNamed' : 'viewNamed', { name: g.name })}>
                                            {canManage ? <Edit className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                                        </Button>
                                        {canManage && (
                                            <Button variant="ghost" size="icon" className="text-destructive hover:text-destructive" onClick={() => setDeleting(g)} aria-label={t('deleteNamed', { name: g.name })}>
                                                <Trash2 className="h-4 w-4" />
                                            </Button>
                                        )}
                                    </div>
                                </div>
                            );
                        }}
                    </SortableList>
                    <p className="text-sm text-muted-foreground">{t('orderHint')}</p>
                </>
            )}

            {editing !== null && (
                <GroupEditor
                    key={editing}
                    groupId={editing || null}
                    canManage={canManage}
                    onClose={() => setEditing(null)}
                    onCreated={setEditing}
                />
            )}
            {deleting && <DeleteGroup group={deleting} onClose={() => setDeleting(null)} />}
        </div>
    );
}

/** People whose admin area access does not fit their permissions, whatever their groups. */
function AccessLinks() {
    const t = useTranslations('AdminGroups');
    const { data } = useQuery({
        queryKey: ['admin-users', 'access-mismatch'],
        queryFn: async () => (await adminUserApi.list(1, 1, { access: 'mismatch' })).data.total,
        retry: false,
    });
    if (!data) return null;
    return (
        <p role="status" className="flex flex-wrap items-center gap-x-2 rounded-md border border-warning/40 bg-warning/10 p-3 text-sm">
            <AlertTriangle aria-hidden className="h-4 w-4 shrink-0 text-warning" />
            {t('mismatch', { count: data })}
            <Link href="/admin/users?access=mismatch" className="inline-flex min-h-10 items-center font-medium text-primary underline-offset-4 hover:underline sm:min-h-0">
                {t('mismatchShow')}
            </Link>
        </p>
    );
}

function DeleteGroup({ group, onClose }: { group: Group; onClose: () => void }) {
    const t = useTranslations('AdminGroups');
    const queryClient = useQueryClient();
    const [removeAccess, setRemoveAccess] = useState(true);
    const { data, isLoading, isError, refetch } = useQuery({
        queryKey: ['admin-group', group.id, 'deletion'],
        queryFn: async () => (await adminGroupsApi.deletion(group.id)).data,
        staleTime: 0,
    });
    const remove = useMutation({
        mutationFn: () => adminGroupsApi.delete(group.id, removeAccess && !!data?.extra_access),
        onSuccess: () => {
            toast.success(t('deleted'));
            onClose();
            invalidateAccess(queryClient);
        },
        onError: err => toast.error(apiErrorMessage(err, t('deleteFailed'))),
    });
    return (
        <ConfirmDialog
            isOpen
            onClose={onClose}
            onConfirm={() => { if (data) remove.mutate(); }}
            title={t('deleteGroup')}
            description={t('confirmDelete', { name: group.name, count: data?.members ?? group.user_count })}
            confirmText={t('deleteGroup')}
            cancelText={t('cancel')}
            isLoading={remove.isPending || isLoading}
        >
            {isError ? <ErrorState message={t('loadFailed')} onRetry={() => refetch()} /> : data && (data.extra_access > 0 || data.freed_style) ? (
                <div className="space-y-3 text-sm">
                    {data.extra_access > 0 && (
                        <label className="flex min-h-10 cursor-pointer items-center gap-2">
                            <input type="checkbox" className="h-4 w-4 shrink-0" checked={removeAccess} onChange={e => setRemoveAccess(e.target.checked)} />
                            {t('deleteTakesAccess', { count: data.extra_access })}
                        </label>
                    )}
                    {data.freed_style && <p>{t('deleteFreesStyle', { style: data.freed_style })}</p>}
                </div>
            ) : null}
        </ConfirmDialog>
    );
}
