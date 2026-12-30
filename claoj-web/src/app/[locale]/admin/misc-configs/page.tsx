'use client';

import { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import { adminMiscConfigApi } from '@/lib/adminApi';
import { useDebounce } from '@/hooks/useDebounce';
import { useLatestRequest } from '@/hooks/useLatestRequest';
import { AdminMiscConfig, AdminMiscConfigUpdateRequest } from '@/types';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/Dialog';
import { Label } from '@/components/ui/Label';
import { toast } from 'sonner';
import { Plus, Edit, Trash2, Search, Settings } from 'lucide-react';
import type { ApiError } from '@/lib/api';
import { apiErrorMessage } from '@/lib/api';

interface FormData {
    key: string;
    value: string;
}

export default function MiscConfigsAdminPage() {
    const t = useTranslations('Admin');
    const { user } = useAuth();
    const [miscConfigs, setMiscConfigs] = useState<AdminMiscConfig[]>([]);
    const [total, setTotal] = useState(0);
    const [page, setPage] = useState(1);
    const [pageSize] = useState(50);
    const [loading, setLoading] = useState(false);
    const [search, setSearch] = useState('');
    const debouncedSearch = useDebounce(search.trim(), 300);
    const beginRequest = useLatestRequest();

    const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);
    const [editingConfig, setEditingConfig] = useState<AdminMiscConfig | null>(null);
    const [deleteConfirmId, setDeleteConfirmId] = useState<number | null>(null);
    // One request at a time per handler: Save/Create/Delete disable while in flight.
    const [saving, setSaving] = useState(false);
    const [deleting, setDeleting] = useState(false);

    const [formData, setFormData] = useState<FormData>({
        key: '',
        value: '',
    });

    const loadMiscConfigs = async () => {
        const isLatest = beginRequest();
        setLoading(true);
        try {
            const response = await adminMiscConfigApi.list(page, pageSize, debouncedSearch || undefined);
            if (!isLatest()) return;
            setMiscConfigs(response.data.data);
            setTotal(response.data.total);
        } catch (error) {
            if (!isLatest()) return;
            toast.error(apiErrorMessage(error, t('miscConfigs.loadFailed')));
        } finally {
            if (isLatest()) setLoading(false);
        }
    };

    // Reset to page 1 in the same render the filter changes so the fetch below
    // never runs with a stale page (same pattern as languages/redirects).
    const [appliedSearch, setAppliedSearch] = useState(debouncedSearch);
    if (appliedSearch !== debouncedSearch) {
        setAppliedSearch(debouncedSearch);
        setPage(1);
    }

    useEffect(() => {
        loadMiscConfigs();
    }, [page, appliedSearch]);

    // "Add" must never inherit an edit target: the dialog would keep the
    // previous config's values and save over it.
    const closeFormDialog = () => {
        setIsCreateDialogOpen(false);
        setEditingConfig(null);
    };

    const openCreateDialog = () => {
        setFormData({
            key: '',
            value: '',
        });
        setEditingConfig(null);
        setIsCreateDialogOpen(true);
    };

    const openEditDialog = async (config: AdminMiscConfig) => {
        try {
            const response = await adminMiscConfigApi.detail(config.id);
            setFormData({
                key: response.data.key,
                value: response.data.value,
            });
            setEditingConfig(config);
            setIsCreateDialogOpen(true);
        } catch (error) {
            toast.error(apiErrorMessage(error, t('miscConfigs.loadDetailFailed')));
        }
    };

    const handleCreate = async () => {
        if (saving) return;
        setSaving(true);
        try {
            await adminMiscConfigApi.create(formData);
            toast.success(t('miscConfigs.createSuccess'));
            closeFormDialog();
            loadMiscConfigs();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('miscConfigs.createError'));
        } finally {
            setSaving(false);
        }
    };

    const handleUpdate = async () => {
        if (!editingConfig || saving) return;

        setSaving(true);
        try {
            const updateData: AdminMiscConfigUpdateRequest = {
                key: formData.key,
                value: formData.value || '',
            };
            await adminMiscConfigApi.update(editingConfig.id, updateData);
            toast.success(t('miscConfigs.updateSuccess'));
            closeFormDialog();
            loadMiscConfigs();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('miscConfigs.updateError'));
        } finally {
            setSaving(false);
        }
    };

    const handleDelete = async (id: number) => {
        if (deleting) return;
        setDeleting(true);
        try {
            await adminMiscConfigApi.delete(id);
            toast.success(t('miscConfigs.deleteSuccess'));
            setDeleteConfirmId(null);
            loadMiscConfigs();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('miscConfigs.deleteError'));
        } finally {
            setDeleting(false);
        }
    };

    const totalPages = Math.ceil(total / pageSize);

    return (
        <div className="space-y-6">
            <div className="flex items-center justify-between">
                <div>
                    <h1 className="text-3xl font-bold flex items-center gap-3">
                        <Settings className="text-primary" size={32} />
                        {t('miscConfigs.title')}
                    </h1>
                    <p className="text-muted-foreground mt-1">
                        {t('miscConfigs.subtitle')}
                    </p>
                </div>
                {hasPerm(user, 'judge.add_miscconfig') && (
                    <Button onClick={openCreateDialog}>
                        <Plus className="h-4 w-4 mr-2" />
                        {t('miscConfigs.addButton')}
                    </Button>
                )}
            </div>

            {/* Search */}
            <div className="relative">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                <Input
                    placeholder={t('miscConfigs.searchPlaceholder')}
                    aria-label={t('miscConfigs.searchPlaceholder')}
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    className="pl-10"
                />
            </div>

            {/* Misc Configs Table */}
            <div className="border rounded-lg overflow-x-auto">
                <table className="w-full text-left">
                    <thead className="bg-muted/50 border-b">
                        <tr>
                            <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-bold uppercase text-muted-foreground">{t('miscConfigs.colKey')}</th>
                            <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-xs font-bold uppercase text-muted-foreground">{t('miscConfigs.colValue')}</th>
                            <th className="px-3 xl:px-6 py-2.5 xl:py-4 text-right text-xs font-bold uppercase text-muted-foreground">{t('common.actions')}</th>
                        </tr>
                    </thead>
                    <tbody>
                        {loading ? (
                            <tr>
                                <td colSpan={3} className="text-center py-8">
                                    {t('common.loading')}
                                </td>
                            </tr>
                        ) : miscConfigs.length === 0 ? (
                            <tr>
                                <td colSpan={3} className="text-center py-8 text-muted-foreground">
                                    {t('miscConfigs.noConfigsFound')}
                                </td>
                            </tr>
                        ) : (
                            miscConfigs.map((config) => (
                                <tr key={config.id} className="border-b hover:bg-muted/30">
                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                        <code className="text-xs bg-muted px-2 py-1 rounded font-mono">{config.key}</code>
                                    </td>
                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4">
                                        <span className="text-sm font-mono break-all">{config.value || <span className="text-muted-foreground italic">{t('miscConfigs.emptyValue')}</span>}</span>
                                    </td>
                                    <td className="px-3 xl:px-6 py-2.5 xl:py-4 text-right">
                                        <div className="flex justify-end gap-2">
                                            {hasPerm(user, 'judge.change_miscconfig') && (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => openEditDialog(config)}
                                                    aria-label={t('common.edit')}
                                                >
                                                    <Edit className="h-4 w-4" />
                                                </Button>
                                            )}
                                            {hasPerm(user, 'judge.delete_miscconfig') && (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => setDeleteConfirmId(config.id)}
                                                    aria-label={t('common.delete')}
                                                    className="text-destructive hover:text-destructive"
                                                >
                                                    <Trash2 className="h-4 w-4" />
                                                </Button>
                                            )}
                                        </div>
                                    </td>
                                </tr>
                            ))
                        )}
                    </tbody>
                </table>
            </div>

            {/* Pagination */}
            <div className="flex items-center justify-between">
                <div className="text-sm text-muted-foreground">
                    {t('common.showingRange', { from: (page - 1) * pageSize + 1, to: Math.min(page * pageSize, total), total })}
                </div>
                <div className="flex gap-2">
                    <Button
                        variant="outline"
                        size="sm"
                        disabled={page === 1}
                        onClick={() => setPage(page - 1)}
                    >
                        {t('common.previous')}
                    </Button>
                    <Button
                        variant="outline"
                        size="sm"
                        disabled={page >= totalPages}
                        onClick={() => setPage(page + 1)}
                    >
                        {t('common.next')}
                    </Button>
                </div>
            </div>

            {/* Create/Edit Dialog */}
            <Dialog open={isCreateDialogOpen} onOpenChange={(open) => {
                setIsCreateDialogOpen(open);
                if (!open) setEditingConfig(null);
            }}>
                <DialogContent className="max-w-lg">
                    <DialogHeader>
                        <DialogTitle>
                            {editingConfig ? t('miscConfigs.editDialogTitle') : t('miscConfigs.createDialogTitle')}
                        </DialogTitle>
                        <DialogDescription>
                            {editingConfig ? t('miscConfigs.editDialogDesc') : t('miscConfigs.createDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-4 py-4">
                        <div className="grid gap-2">
                            <Label htmlFor="key">{t('miscConfigs.keyLabel')}</Label>
                            <Input
                                id="key"
                                value={formData.key}
                                onChange={(e) => setFormData({ ...formData, key: e.target.value })}
                                placeholder={t('miscConfigs.keyPlaceholder')}
                            />
                            <p className="text-xs text-muted-foreground">{t('miscConfigs.keyHint')}</p>
                        </div>

                        <div className="grid gap-2">
                            <Label htmlFor="value">{t('miscConfigs.valueLabel')}</Label>
                            <Input
                                id="value"
                                value={formData.value}
                                onChange={(e) => setFormData({ ...formData, value: e.target.value })}
                                placeholder={t('miscConfigs.valuePlaceholder')}
                            />
                        </div>
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={closeFormDialog}>
                            {t('common.cancel')}
                        </Button>
                        <Button onClick={editingConfig ? handleUpdate : handleCreate} loading={saving} disabled={saving}>
                            {editingConfig ? t('common.saveChanges') : t('common.create')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            {/* Delete Confirmation Dialog */}
            <Dialog open={deleteConfirmId !== null} onOpenChange={() => setDeleteConfirmId(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{t('miscConfigs.deleteDialogTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('miscConfigs.deleteDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setDeleteConfirmId(null)}>
                            {t('common.cancel')}
                        </Button>
                        <Button
                            variant="destructive"
                            onClick={() => deleteConfirmId !== null && handleDelete(deleteConfirmId)}
                            loading={deleting}
                            disabled={deleting}
                        >
                            {t('common.delete')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    );
}
