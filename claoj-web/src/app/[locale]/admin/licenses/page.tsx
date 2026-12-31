'use client';

import { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { adminLicenseApi } from '@/lib/adminApi';
import { useDebounce } from '@/hooks/useDebounce';
import { useLatestRequest } from '@/hooks/useLatestRequest';
import { AdminLicense, AdminLicenseCreateRequest, AdminLicenseUpdateRequest } from '@/types';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import {
    Table,
    TableBody,
    TableCell,
    TableHead,
    TableHeader,
    TableRow,
} from '@/components/ui/Table';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/Dialog';
import { Label } from '@/components/ui/Label';
import { Textarea } from '@/components/ui/Textarea';
import { MarkdownImageButton } from '@/components/admin/MarkdownImageButton';
import { toast } from 'sonner';
import { Plus, Edit, Trash2, Search, Scale } from 'lucide-react';
import type { ApiError } from '@/lib/api';
import { apiErrorMessage } from '@/lib/api';

export default function LicenseAdminPage() {
    const t = useTranslations('Admin');
    const { user } = useAuth();
    const [licenses, setLicenses] = useState<AdminLicense[]>([]);
    const [total, setTotal] = useState(0);
    const [page, setPage] = useState(1);
    const [pageSize] = useState(20);
    const [loading, setLoading] = useState(false);
    const [search, setSearch] = useState('');
    const debouncedSearch = useDebounce(search.trim(), 300);
    const beginRequest = useLatestRequest();

    const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);
    const [editingLicense, setEditingLicense] = useState<AdminLicense | null>(null);
    const [isEditDialogOpen, setIsEditDialogOpen] = useState(false);
    const [deleteConfirmId, setDeleteConfirmId] = useState<number | null>(null);
    // One request at a time per handler: Save/Create/Delete disable while in flight.
    const [saving, setSaving] = useState(false);
    const [deleting, setDeleting] = useState(false);

    const [formData, setFormData] = useState<AdminLicenseCreateRequest>({
        key: '',
        link: '',
        name: '',
        display: '',
        icon: '',
        text: '',
    });

    const loadLicenses = async () => {
        const isLatest = beginRequest();
        setLoading(true);
        try {
            const response = await adminLicenseApi.list(page, pageSize, debouncedSearch || undefined);
            // Typing 'a' then 'ab' sends two requests; the older one can answer
            // last, so only the newest generation may touch state.
            if (!isLatest()) return;
            setLicenses(response.data.data);
            setTotal(response.data.total);
        } catch (error) {
            if (!isLatest()) return;
            toast.error(apiErrorMessage(error, t('licenses.loadFailed')));
        } finally {
            if (isLatest()) setLoading(false);
        }
    };

    // Reset to page 1 in the same render a filter changes so the fetch below
    // does not race a stale-page request (same pattern as flat pages).
    const [appliedSearch, setAppliedSearch] = useState(debouncedSearch);
    if (appliedSearch !== debouncedSearch) {
        setAppliedSearch(debouncedSearch);
        setPage(1);
    }

    useEffect(() => {
        loadLicenses();
    }, [page, debouncedSearch]);

    const openCreateDialog = () => {
        setFormData({
            key: '',
            link: '',
            name: '',
            display: '',
            icon: '',
            text: '',
        });
        setEditingLicense(null);
        setIsCreateDialogOpen(true);
    };

    const openEditDialog = async (license: AdminLicense) => {
        try {
            const response = await adminLicenseApi.detail(license.id);
            setFormData({
                key: response.data.key,
                link: response.data.link,
                name: response.data.name,
                display: response.data.display,
                icon: response.data.icon,
                text: response.data.text,
            });
            setEditingLicense(license);
            setIsEditDialogOpen(true);
        } catch (error) {
            toast.error(apiErrorMessage(error, t('licenses.loadDetailFailed')));
        }
    };

    const handleCreate = async () => {
        if (saving) return;
        setSaving(true);
        try {
            await adminLicenseApi.create(formData);
            toast.success(t('licenses.createSuccess'));
            setIsCreateDialogOpen(false);
            loadLicenses();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('licenses.createError'));
        } finally {
            setSaving(false);
        }
    };

    const handleUpdate = async () => {
        if (!editingLicense || saving) return;

        setSaving(true);
        try {
            const updateData: AdminLicenseUpdateRequest = {
                key: formData.key,
                link: formData.link,
                name: formData.name,
                display: formData.display,
                icon: formData.icon,
                text: formData.text,
            };
            await adminLicenseApi.update(editingLicense.id, updateData);
            toast.success(t('licenses.updateSuccess'));
            setIsEditDialogOpen(false);
            loadLicenses();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('licenses.updateError'));
        } finally {
            setSaving(false);
        }
    };

    const handleDelete = async (id: number) => {
        if (deleting) return;
        setDeleting(true);
        try {
            await adminLicenseApi.delete(id);
            toast.success(t('licenses.deleteSuccess'));
            setDeleteConfirmId(null);
            // Removing the only row on a page would leave it empty: step back.
            if (licenses.length === 1 && page > 1) setPage(page - 1);
            else loadLicenses();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('licenses.deleteError'));
        } finally {
            setDeleting(false);
        }
    };

    const totalPages = Math.ceil(total / pageSize);

    return (
        <div className="space-y-6">
            <div className="flex items-center justify-between">
                <div>
                    <h1 className="text-3xl font-bold">{t('licenses.title')}</h1>
                    <p className="text-muted-foreground mt-1">
                        {t('licenses.subtitle')}
                    </p>
                </div>
                {hasPerm(user, 'judge.add_license') && (
                    <Button onClick={openCreateDialog}>
                        <Plus className="h-4 w-4 mr-2" />
                        {t('licenses.addButton')}
                    </Button>
                )}
            </div>

            {/* Search */}
            <div className="relative">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                <Input
                    placeholder={t('licenses.searchPlaceholder')}
                    aria-label={t('licenses.searchPlaceholder')}
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    className="pl-10"
                />
            </div>

            {/* Licenses Table */}
            <div className="border rounded-lg overflow-hidden">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('licenses.colKey')}</TableHead>
                            <TableHead>{t('licenses.colName')}</TableHead>
                            <TableHead>{t('licenses.colDisplay')}</TableHead>
                            <TableHead>{t('licenses.colLink')}</TableHead>
                            <TableHead className="text-right">{t('common.actions')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell colSpan={5} className="text-center py-8">
                                    {t('common.loading')}
                                </TableCell>
                            </TableRow>
                        ) : licenses.length === 0 ? (
                            <TableRow>
                                <TableCell colSpan={5} className="text-center py-8 text-muted-foreground">
                                    {t('licenses.noLicensesFound')}
                                </TableCell>
                            </TableRow>
                        ) : (
                            licenses.map((license) => (
                                <TableRow key={license.id}>
                                    <TableCell className="font-mono font-bold">{license.key}</TableCell>
                                    <TableCell>
                                        <div className="flex items-center gap-2">
                                            {license.icon && (
                                                <img src={license.icon} alt="" className="w-5 h-5" />
                                            )}
                                            <span className="font-medium">{license.name}</span>
                                        </div>
                                    </TableCell>
                                    <TableCell>
                                        {license.display ? (
                                            <Badge variant="default">{license.display}</Badge>
                                        ) : (
                                            <span className="text-muted-foreground">-</span>
                                        )}
                                    </TableCell>
                                    <TableCell>
                                        <a
                                            href={license.link}
                                            target="_blank"
                                            rel="noopener noreferrer"
                                            className="text-primary hover:underline text-sm"
                                        >
                                            <Scale className="inline h-3 w-3 mr-1" />
                                            {t('licenses.linkText')}
                                        </a>
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-2">
                                            {hasPerm(user, 'judge.change_license') && (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => openEditDialog(license)}
                                                    aria-label={t('common.edit')}
                                                >
                                                    <Edit className="h-4 w-4" />
                                                </Button>
                                            )}
                                            {hasPerm(user, 'judge.delete_license') && (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => setDeleteConfirmId(license.id)}
                                                    aria-label={t('common.delete')}
                                                    className="text-destructive hover:text-destructive"
                                                >
                                                    <Trash2 className="h-4 w-4" />
                                                </Button>
                                            )}
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))
                        )}
                    </TableBody>
                </Table>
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
            <Dialog open={isCreateDialogOpen || isEditDialogOpen} onOpenChange={(open) => {
                setIsCreateDialogOpen(open);
                setIsEditDialogOpen(open);
            }}>
                <DialogContent className="max-w-2xl">
                    <DialogHeader>
                        <DialogTitle>
                            {editingLicense ? t('licenses.editDialogTitle') : t('licenses.createDialogTitle')}
                        </DialogTitle>
                        <DialogDescription>
                            {editingLicense ? t('licenses.editDialogDesc') : t('licenses.createDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-4 py-4">
                        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div className="grid gap-2">
                                <Label htmlFor="key">{t('licenses.keyLabel')}</Label>
                                <Input
                                    id="key"
                                    value={formData.key}
                                    onChange={(e) => setFormData({ ...formData, key: e.target.value })}
                                    placeholder={t('licenses.keyPlaceholder')}
                                />
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="name">{t('licenses.nameLabel')}</Label>
                                <Input
                                    id="name"
                                    value={formData.name}
                                    onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                                    placeholder={t('licenses.namePlaceholder')}
                                />
                            </div>
                        </div>

                        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div className="grid gap-2">
                                <Label htmlFor="display">{t('licenses.displayLabel')}</Label>
                                <Input
                                    id="display"
                                    value={formData.display}
                                    onChange={(e) => setFormData({ ...formData, display: e.target.value })}
                                    placeholder={t('licenses.displayPlaceholder')}
                                />
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="icon">{t('licenses.iconLabel')}</Label>
                                <Input
                                    id="icon"
                                    value={formData.icon}
                                    onChange={(e) => setFormData({ ...formData, icon: e.target.value })}
                                    placeholder={t('licenses.iconPlaceholder')}
                                />
                            </div>
                        </div>

                        <div className="grid gap-2">
                            <Label htmlFor="link">{t('licenses.linkLabel')}</Label>
                            <Input
                                id="link"
                                value={formData.link}
                                onChange={(e) => setFormData({ ...formData, link: e.target.value })}
                                placeholder={t('licenses.linkPlaceholder')}
                            />
                        </div>

                        <div className="grid gap-2">
                            <div className="flex items-center justify-between">
                                <Label htmlFor="text">{t('licenses.textLabel')}</Label>
                                <MarkdownImageButton
                                    id="text"
                                    value={formData.text ?? ''}
                                    onChange={(v) => setFormData((prev) => ({ ...prev, text: v }))}
                                />
                            </div>
                            <Textarea
                                id="text"
                                value={formData.text}
                                onChange={(e) => setFormData({ ...formData, text: e.target.value })}
                                rows={10}
                                className="font-mono"
                                placeholder={t('licenses.textPlaceholder')}
                            />
                        </div>
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => {
                            setIsCreateDialogOpen(false);
                            setIsEditDialogOpen(false);
                        }}>
                            {t('common.cancel')}
                        </Button>
                        <Button onClick={editingLicense ? handleUpdate : handleCreate} loading={saving} disabled={saving}>
                            {editingLicense ? t('common.saveChanges') : t('common.create')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            {/* Delete Confirmation Dialog */}
            <Dialog open={deleteConfirmId !== null} onOpenChange={() => setDeleteConfirmId(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{t('licenses.deleteDialogTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('licenses.deleteDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setDeleteConfirmId(null)}>
                            {t('common.cancel')}
                        </Button>
                        <Button
                            variant="destructive"
                            onClick={() => deleteConfirmId && handleDelete(deleteConfirmId)}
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
