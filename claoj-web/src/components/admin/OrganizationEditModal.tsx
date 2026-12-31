'use client';

import { useEffect, useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useGuardedClose } from '@/hooks/useGuardedClose';
import { toast } from 'sonner';
import {
    adminOrganizationApi,
    adminErrorMessage,
    type AdminOrganizationCreateRequest,
    type AdminOrganizationUpdateRequest,
} from '@/lib/adminApi';
import { searchUsers } from '@/lib/adminSearch';
import { EntityPicker } from '@/components/admin/EntityPicker';
import { PrivacySettings } from '@/components/organization/PrivacySettings';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import type { AdminOrganizationDetail } from '@/types';
import { Link } from '@/navigation';
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { Edit, Trash2, RefreshCw, ExternalLink } from 'lucide-react';
import dayjs from 'dayjs';
import { formatPts } from '@/lib/utils';

interface OrganizationEditModalProps {
    /** null creates a new organization; an id edits that organization. */
    organizationId: number | null;
    onClose: () => void;
}

interface OrgForm {
    name: string;
    slug: string;
    short_name: string;
    about: string;
    is_open: boolean;
    is_unlisted: boolean;
    slots: string;
    access_code: string;
    logo_override_image: string;
    admins: number[];
    can_create_problems: boolean;
}

const EMPTY_FORM: OrgForm = {
    name: '',
    slug: '',
    short_name: '',
    about: '',
    is_open: false,
    is_unlisted: true,
    slots: '',
    access_code: '',
    logo_override_image: '',
    admins: [],
    can_create_problems: false,
};

const inputClass = 'w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base';

export default function OrganizationEditModal({ organizationId, onClose }: OrganizationEditModalProps) {
    const t = useTranslations('Admin');
    // The form owns the draft, so it reports back whether closing would drop edits.
    const [dirty, setDirty] = useState(false);
    const guardedClose = useGuardedClose(dirty, onClose);
    const isEdit = organizationId !== null;
    const { data: detail, isLoading, isError } = useQuery({
        queryKey: ['admin-organization', organizationId],
        queryFn: async () => (await adminOrganizationApi.get(organizationId as number)).data,
        enabled: isEdit,
    });

    return (
        <Dialog
            open
            onOpenChange={(open) => { if (!open) void guardedClose(); }}
            className="max-w-2xl"
        >
            <DialogHeader>
                <DialogTitle>
                    {isEdit ? t('organizations.editModalTitle') : t('organizations.createModalTitle')}
                </DialogTitle>
                <DialogClose ariaLabel={t('common.close')} />
            </DialogHeader>

            {isEdit && isLoading ? (
                <DialogContent>
                    <p role="status" className="text-muted-foreground py-8 text-center">{t('common.loading')}</p>
                </DialogContent>
            ) : isEdit && isError ? (
                <DialogContent>
                    <p role="alert" className="text-destructive py-8 text-center">{t('organizations.loadFailed')}</p>
                </DialogContent>
            ) : (
                <OrganizationForm
                    organizationId={organizationId}
                    detail={detail}
                    onClose={guardedClose}
                    onSaved={onClose}
                    onDirtyChange={setDirty}
                />
            )}
        </Dialog>
    );
}

interface OrganizationFormProps {
    organizationId: number | null;
    detail?: AdminOrganizationDetail;
    /** Cancel: asks before dropping edits. */
    onClose: () => void;
    /** The save/delete already happened, so close without asking. */
    onSaved: () => void;
    onDirtyChange?: (dirty: boolean) => void;
}

function OrganizationForm({ organizationId, detail, onClose, onSaved, onDirtyChange }: OrganizationFormProps) {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const queryClient = useQueryClient();
    const isEdit = organizationId !== null;
    // Mirrors the judge.organization_admin gate on the API, which rejects
    // changes to admins/is_open/slots without it.
    const { user } = useAuth();
    const canManage = user?.can_organization_admin === true;

    // Mounted once with the loaded detail, so initial state needs no effect.
    const [seeded, setSeeded] = useState<OrgForm>(() => detail ? {
        name: detail.name,
        slug: detail.slug,
        short_name: detail.short_name,
        about: detail.about ?? '',
        is_open: detail.is_open,
        is_unlisted: detail.is_unlisted,
        slots: detail.slots == null ? '' : String(detail.slots),
        access_code: detail.access_code ?? '',
        logo_override_image: detail.logo_override_image ?? '',
        admins: (detail.admins ?? []).map(a => a.id),
        can_create_problems: detail.can_create_problems ?? false,
    } : EMPTY_FORM);
    const [form, setForm] = useState<OrgForm>(seeded);

    const isPrivate = !!detail?.is_private;

    // The parent guards the Dialog, so it has to know whether there is a draft.
    const dirty = JSON.stringify(form) !== JSON.stringify(seeded);
    useEffect(() => { onDirtyChange?.(dirty); }, [dirty, onDirtyChange]);

    const invalidate = () => {
        queryClient.invalidateQueries({ queryKey: ['admin-organizations'] });
        queryClient.invalidateQueries({ queryKey: ['admin-organization', organizationId] });
    };

    const saveMutation = useMutation({
        mutationFn: async () => {
            const slots = form.slots.trim() === '' ? undefined : Number(form.slots);
            if (isEdit) {
                const payload: AdminOrganizationUpdateRequest = {
                    name: form.name,
                    slug: form.slug,
                    short_name: form.short_name,
                    about: form.about,
                    // While it is private these two follow from it.
                    ...(isPrivate ? {} : { is_open: form.is_open, is_unlisted: form.is_unlisted }),
                    access_code: form.access_code,
                    logo_override_image: form.logo_override_image,
                    admins: form.admins,
                };
                if (form.can_create_problems !== seeded.can_create_problems) payload.can_create_problems = form.can_create_problems;
                if (slots !== undefined) payload.slots = slots;
                else payload.clear_slots = true;
                return adminOrganizationApi.update(organizationId as number, payload);
            }
            const create: AdminOrganizationCreateRequest = {
                name: form.name,
                slug: form.slug,
                short_name: form.short_name,
                about: form.about,
                is_open: form.is_open,
                is_unlisted: form.is_unlisted,
                access_code: form.access_code,
                logo_override_image: form.logo_override_image,
                admins: form.admins,
                slots,
            };
            return adminOrganizationApi.create(create);
        },
        onSuccess: () => {
            invalidate();
            toast.success(t('organizations.saved'));
            onSaved();
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('organizations.saveFailed'))),
    });

    const recalcMutation = useMutation({
        mutationFn: () => adminOrganizationApi.recalculate(organizationId as number),
        onSuccess: (res) => {
            invalidate();
            toast.success(t('organizations.recalculated', { points: res.data.performance_points }));
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('organizations.recalcFailed'))),
    });

    const deleteMutation = useMutation({
        mutationFn: () => adminOrganizationApi.delete(organizationId as number),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-organizations'] });
            onSaved();
        },
        onError: (error) => toast.error(adminErrorMessage(error, t('organizations.deleteFailed'))),
    });

    const handleDelete = async () => {
        if (await confirm(t('organizations.deleteConfirm'), { variant: 'danger' })) {
            deleteMutation.mutate();
        }
    };

    const isValid = form.name.trim() !== '' && form.slug.trim() !== '' && form.short_name.trim() !== '';

    return (
        <>
            <DialogContent className="space-y-4">
                {isEdit && detail && (
                    <PrivacySettings organizationId={detail.id} name={detail.name} onSaved={({ is_open, is_unlisted }) => {
                        setSeeded(prev => ({ ...prev, is_open, is_unlisted }));
                        setForm(prev => ({ ...prev, is_open, is_unlisted }));
                    }} />
                )}
                <div>
                    <label htmlFor="org-edit-name" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('organizations.nameLabel')}
                    </label>
                    <input
                        id="org-edit-name"
                        type="text"
                        className={inputClass}
                        value={form.name}
                        onChange={(e) => setForm({ ...form, name: e.target.value })}
                    />
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div>
                        <label htmlFor="org-edit-slug" className="text-sm font-medium text-muted-foreground block mb-2">
                            {t('organizations.slugLabel')}
                        </label>
                        <input
                            id="org-edit-slug"
                            type="text"
                            className={inputClass}
                            value={form.slug}
                            onChange={(e) => setForm({ ...form, slug: e.target.value })}
                        />
                    </div>
                    <div>
                        <label htmlFor="org-edit-short-name" className="text-sm font-medium text-muted-foreground block mb-2">
                            {t('organizations.shortNameLabel')}
                        </label>
                        <input
                            id="org-edit-short-name"
                            type="text"
                            className={inputClass}
                            value={form.short_name}
                            onChange={(e) => setForm({ ...form, short_name: e.target.value })}
                        />
                    </div>
                </div>

                <div>
                    <label htmlFor="org-edit-about" className="text-sm font-medium text-muted-foreground block mb-2">
                        {t('organizations.aboutLabel')}
                    </label>
                    <textarea
                        id="org-edit-about"
                        className={`${inputClass} min-h-[100px] text-base sm:text-sm`}
                        value={form.about}
                        onChange={(e) => setForm({ ...form, about: e.target.value })}
                    />
                </div>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div className="flex items-center gap-4">
                        <label className="flex items-center gap-2 cursor-pointer max-sm:min-h-10">
                            <input
                                type="checkbox"
                                className="rounded w-5 h-5"
                                checked={!isPrivate && form.is_open}
                                disabled={isPrivate || !canManage}
                                onChange={(e) => setForm({ ...form, is_open: e.target.checked })}
                            />
                            <span className="text-sm font-medium">{t('organizations.openLabel')}</span>
                        </label>
                        <label className="flex items-center gap-2 cursor-pointer max-sm:min-h-10">
                            <input
                                type="checkbox"
                                className="rounded w-5 h-5"
                                checked={isPrivate || form.is_unlisted}
                                disabled={isPrivate}
                                onChange={(e) => setForm({ ...form, is_unlisted: e.target.checked })}
                            />
                            <span className="text-sm font-medium">{t('organizations.unlistedLabel')}</span>
                        </label>
                    </div>
                    <div>
                        <label htmlFor="org-edit-slots" className="text-sm font-medium text-muted-foreground block mb-2">
                            {t('organizations.slotsLabel')}
                        </label>
                        <input
                            id="org-edit-slots"
                            type="number"
                            min={0}
                            className={inputClass}
                            value={form.slots}
                            disabled={!canManage}
                            onChange={(e) => setForm({ ...form, slots: e.target.value })}
                        />
                    </div>
                </div>
                {!canManage && (
                    <p className="text-xs text-muted-foreground">{t('organizations.fieldGateHint')}</p>
                )}

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                    <div>
                        <label htmlFor="org-edit-access-code" className="text-sm font-medium text-muted-foreground block mb-2">
                            {t('organizations.accessCodeLabel')}
                        </label>
                        <input
                            id="org-edit-access-code"
                            type="text"
                            maxLength={7}
                            className={inputClass}
                            value={form.access_code}
                            onChange={(e) => setForm({ ...form, access_code: e.target.value })}
                        />
                    </div>
                    <div>
                        <label htmlFor="org-edit-logo" className="text-sm font-medium text-muted-foreground block mb-2">
                            {t('organizations.logoLabel')}
                        </label>
                        <input
                            id="org-edit-logo"
                            type="text"
                            placeholder={t('organizations.logoPlaceholder')}
                            className={inputClass}
                            value={form.logo_override_image}
                            onChange={(e) => setForm({ ...form, logo_override_image: e.target.value })}
                        />
                    </div>
                </div>

                <EntityPicker
                    id="org-admins"
                    label={t('organizations.adminsLabel')}
                    value={form.admins}
                    onChange={(admins) => setForm({ ...form, admins })}
                    search={searchUsers}
                    queryKey="users"
                    initialOptions={(detail?.admins ?? []).map(a => ({ id: a.id, label: a.username }))}
                    disabled={!canManage}
                />

                {isEdit && (
                    <label className="flex cursor-pointer items-start gap-3 max-sm:min-h-10">
                        <input type="checkbox" className="mt-0.5 size-5 shrink-0 rounded" checked={form.can_create_problems}
                            disabled={!hasPerm(user, 'judge.add_organization')} onChange={(e) => setForm({ ...form, can_create_problems: e.target.checked })} />
                        <span>
                            <span className="block text-sm font-medium">{t('organizations.canCreateProblems')}</span>
                            <span className="block text-xs text-muted-foreground">{t('organizations.canCreateProblemsHint')}</span>
                        </span>
                    </label>
                )}

                {isEdit && detail && (
                    <div className="bg-muted/30 rounded-xl p-4 space-y-2 text-sm">
                        <div className="flex justify-between">
                            <span className="text-muted-foreground">{t('organizations.membersLabel')}</span>
                            <span className="font-medium">{detail.member_count}</span>
                        </div>
                        <div className="flex justify-between items-center">
                            <span className="text-muted-foreground">{t('organizations.performancePointsLabel')}</span>
                            <span className="font-medium flex items-center gap-3">
                                {formatPts(detail.performance_points)}
                                <button
                                    type="button"
                                    onClick={() => recalcMutation.mutate()}
                                    disabled={recalcMutation.isPending}
                                    className="px-2 py-1 rounded-lg border text-xs hover:bg-muted transition-colors flex items-center gap-1 disabled:opacity-50"
                                >
                                    <RefreshCw size={12} />
                                    {t('organizations.recalculate')}
                                </button>
                            </span>
                        </div>
                        <div className="flex justify-between">
                            <span className="text-muted-foreground">{t('organizations.creationDateLabel')}</span>
                            <span className="font-medium">{dayjs(detail.creation_date).format('L HH:mm')}</span>
                        </div>
                        <Link
                            href={`/organization/${detail.id}`}
                            target="_blank"
                            className="inline-flex items-center gap-1 text-primary hover:underline"
                        >
                            <ExternalLink size={14} />
                            {t('organizations.viewOnSite')}
                        </Link>
                    </div>
                )}
            </DialogContent>

            <DialogFooter className="sm:items-center sm:justify-between">
                {isEdit ? (
                    <button
                        type="button"
                        onClick={handleDelete}
                        disabled={deleteMutation.isPending}
                        className="px-4 py-2 max-sm:min-h-10 rounded-xl bg-destructive/10 text-destructive hover:bg-destructive/20 flex items-center gap-2 font-medium disabled:opacity-50"
                    >
                        <Trash2 size={18} />
                        {t('common.delete')}
                    </button>
                ) : <span />}

                <div className="flex gap-2">
                    <button type="button" onClick={onClose} className="px-4 py-2 max-sm:min-h-10 rounded-xl hover:bg-muted transition-colors">
                        {t('common.cancel')}
                    </button>
                    <button
                        type="button"
                        onClick={() => saveMutation.mutate()}
                        disabled={saveMutation.isPending || !isValid}
                        className="px-4 py-2 max-sm:min-h-10 rounded-xl bg-primary text-primary-foreground hover:bg-primary/90 transition-colors flex items-center gap-2 font-medium disabled:opacity-50"
                    >
                        <Edit size={18} />
                        {saveMutation.isPending
                            ? t('common.saving')
                            : isEdit ? t('common.saveChanges') : t('common.create')}
                    </button>
                </div>
            </DialogFooter>
        </>
    );
}