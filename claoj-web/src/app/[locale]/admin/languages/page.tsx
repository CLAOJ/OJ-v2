'use client';

import { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import { adminLanguageApi } from '@/lib/adminApi';
import { useDebounce } from '@/hooks/useDebounce';
import { useLatestRequest } from '@/hooks/useLatestRequest';
import { AdminLanguage, AdminLanguageCreateRequest, AdminLanguageUpdateRequest } from '@/types';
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
import { Switch } from '@/components/ui/Switch';
import { MarkdownImageButton } from '@/components/admin/MarkdownImageButton';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { toast } from 'sonner';
import { Plus, Edit, Trash2, Search } from 'lucide-react';
import type { ApiError } from '@/lib/api';
import { apiErrorMessage } from '@/lib/api';

export default function LanguageAdminPage() {
    const t = useTranslations('Admin');
    const { user } = useAuth();
    // Mirrors the API: create is superuser-only, delete needs
    // judge.delete_language, update needs judge.change_language.
    const canCreate = !!user?.is_superuser;
    const canEdit = hasPerm(user, 'judge.change_language');
    const canDelete = hasPerm(user, 'judge.delete_language');
    const [languages, setLanguages] = useState<AdminLanguage[]>([]);
    const [total, setTotal] = useState(0);
    const [page, setPage] = useState(1);
    const [pageSize] = useState(20);
    const [loading, setLoading] = useState(false);
    const [search, setSearch] = useState('');
    const debouncedSearch = useDebounce(search.trim(), 300);
    const beginRequest = useLatestRequest();

    const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);
    const [editingLanguage, setEditingLanguage] = useState<AdminLanguage | null>(null);
    const [isEditDialogOpen, setIsEditDialogOpen] = useState(false);
    const [deleteConfirmId, setDeleteConfirmId] = useState<number | null>(null);
    // One request at a time per handler: Save/Create/Delete disable while in flight.
    const [saving, setSaving] = useState(false);
    const [deleting, setDeleting] = useState(false);

    // Form state
    const [formData, setFormData] = useState<AdminLanguageCreateRequest>({
        key: '',
        name: '',
        short_name: '',
        common_name: '',
        ace: '',
        pygments: '',
        extension: '',
        file_only: false,
        file_size_limit: 0,
        include_in_problem: false,
        info: '',
        template: '',
        description: '',
    });

    const loadLanguages = async () => {
        const isLatest = beginRequest();
        setLoading(true);
        try {
            const response = await adminLanguageApi.list(page, pageSize, debouncedSearch || undefined);
            if (!isLatest()) return;
            setLanguages(response.data.data);
            setTotal(response.data.total);
        } catch (error) {
            if (!isLatest()) return;
            toast.error(apiErrorMessage(error, t('languages.loadFailed')));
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
        loadLanguages();
    }, [page, debouncedSearch]);

    const openCreateDialog = () => {
        setFormData({
            key: '',
            name: '',
            short_name: '',
            common_name: '',
            ace: '',
            pygments: '',
            extension: '',
            file_only: false,
            file_size_limit: 0,
            include_in_problem: false,
            info: '',
            template: '',
            description: '',
        });
        // "Add" must never inherit an edit target: the shared form disables the
        // key field whenever one is set.
        setEditingLanguage(null);
        setIsCreateDialogOpen(true);
    };

    const closeCreateDialog = () => {
        setIsCreateDialogOpen(false);
        setEditingLanguage(null);
    };

    const closeEditDialog = () => {
        setIsEditDialogOpen(false);
        setEditingLanguage(null);
    };

    const openEditDialog = async (lang: AdminLanguage) => {
        try {
            const response = await adminLanguageApi.detail(lang.id);
            setFormData({
                key: response.data.key,
                name: response.data.name,
                short_name: response.data.short_name || '',
                common_name: response.data.common_name,
                ace: response.data.ace,
                pygments: response.data.pygments,
                extension: response.data.extension,
                file_only: response.data.file_only,
                file_size_limit: response.data.file_size_limit,
                include_in_problem: response.data.include_in_problem,
                info: response.data.info,
                template: response.data.template,
                description: response.data.description,
            });
            setEditingLanguage(lang);
            setIsEditDialogOpen(true);
        } catch (error) {
            toast.error(apiErrorMessage(error, t('languages.loadDetailFailed')));
        }
    };

    const handleCreate = async () => {
        if (saving) return;
        setSaving(true);
        try {
            await adminLanguageApi.create(formData);
            toast.success(t('languages.createSuccess'));
            closeCreateDialog();
            loadLanguages();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('languages.createError'));
        } finally {
            setSaving(false);
        }
    };

    const handleUpdate = async () => {
        if (!editingLanguage || saving) return;

        setSaving(true);
        try {
            const updateData: AdminLanguageUpdateRequest = {
                key: formData.key,
                name: formData.name,
                short_name: formData.short_name || undefined,
                common_name: formData.common_name,
                ace: formData.ace,
                pygments: formData.pygments,
                extension: formData.extension,
                file_only: formData.file_only,
                file_size_limit: formData.file_size_limit,
                include_in_problem: formData.include_in_problem,
                info: formData.info,
                template: formData.template,
                description: formData.description,
            };
            await adminLanguageApi.update(editingLanguage.id, updateData);
            toast.success(t('languages.updateSuccess'));
            closeEditDialog();
            loadLanguages();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('languages.updateError'));
        } finally {
            setSaving(false);
        }
    };

    const handleDelete = async (id: number) => {
        if (deleting) return;
        setDeleting(true);
        try {
            await adminLanguageApi.delete(id);
            toast.success(t('languages.deleteSuccess'));
            setDeleteConfirmId(null);
            // Removing the only row on a page would leave it empty: step back
            // and let the page state refetch the previous page.
            if (languages.length === 1 && page > 1) setPage(page - 1);
            else loadLanguages();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('languages.deleteError'));
        } finally {
            setDeleting(false);
        }
    };

    const totalPages = Math.ceil(total / pageSize);

    const renderFormFields = () => (
        <div className="grid gap-4 py-4">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div className="grid gap-2">
                    <Label htmlFor="key">{t('languages.keyLabel')}</Label>
                    <Input
                        id="key"
                        value={formData.key}
                        onChange={(e) => setFormData({ ...formData, key: e.target.value })}
                        placeholder={t('languages.keyPlaceholder')}
                    />
                    {editingLanguage && <p className="text-xs text-muted-foreground">{t('languages.keyChangeHint')}</p>}
                </div>
                <div className="grid gap-2">
                    <Label htmlFor="name">{t('languages.nameLabel')}</Label>
                    <Input
                        id="name"
                        value={formData.name}
                        onChange={(e) => setFormData({ ...formData, name: e.target.value })}
                        placeholder={t('languages.namePlaceholder')}
                    />
                </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div className="grid gap-2">
                    <Label htmlFor="short_name">{t('languages.shortNameLabel')}</Label>
                    <Input
                        id="short_name"
                        value={formData.short_name}
                        onChange={(e) => setFormData({ ...formData, short_name: e.target.value })}
                        placeholder={t('languages.shortNamePlaceholder')}
                    />
                </div>
                <div className="grid gap-2">
                    <Label htmlFor="common_name">{t('languages.commonNameLabel')}</Label>
                    <Input
                        id="common_name"
                        value={formData.common_name}
                        onChange={(e) => setFormData({ ...formData, common_name: e.target.value })}
                        placeholder={t('languages.commonNamePlaceholder')}
                    />
                </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                <div className="grid gap-2">
                    <Label htmlFor="ace">{t('languages.aceLabel')}</Label>
                    <Input
                        id="ace"
                        value={formData.ace}
                        onChange={(e) => setFormData({ ...formData, ace: e.target.value })}
                        placeholder={t('languages.acePlaceholder')}
                    />
                </div>
                <div className="grid gap-2">
                    <Label htmlFor="pygments">{t('languages.pygmentsLabel')}</Label>
                    <Input
                        id="pygments"
                        value={formData.pygments}
                        onChange={(e) => setFormData({ ...formData, pygments: e.target.value })}
                        placeholder={t('languages.pygmentsPlaceholder')}
                    />
                </div>
                <div className="grid gap-2">
                    <Label htmlFor="extension">{t('languages.extensionLabel')}</Label>
                    <Input
                        id="extension"
                        value={formData.extension}
                        onChange={(e) => setFormData({ ...formData, extension: e.target.value })}
                        placeholder={t('languages.extensionPlaceholder')}
                    />
                </div>
            </div>

            <div className="grid gap-2">
                <Label htmlFor="info">{t('languages.infoLabel')}</Label>
                <Input
                    id="info"
                    value={formData.info}
                    onChange={(e) => setFormData({ ...formData, info: e.target.value })}
                    placeholder={t('languages.infoPlaceholder')}
                />
            </div>

            <div className="grid gap-2">
                <div className="flex items-center justify-between">
                    <Label htmlFor="description">{t('languages.descriptionLabel')}</Label>
                    <MarkdownImageButton
                        id="description"
                        value={formData.description ?? ''}
                        onChange={(v) => setFormData((prev) => ({ ...prev, description: v }))}
                    />
                </div>
                <Textarea
                    id="description"
                    value={formData.description}
                    onChange={(e) => setFormData({ ...formData, description: e.target.value })}
                    rows={3}
                    placeholder={t('languages.descriptionPlaceholder')}
                />
            </div>

            <div className="grid gap-2">
                <Label htmlFor="template">{t('languages.templateLabel')}</Label>
                <Textarea
                    id="template"
                    value={formData.template}
                    onChange={(e) => setFormData({ ...formData, template: e.target.value })}
                    rows={6}
                    className="font-mono"
                    placeholder={t('languages.templatePlaceholder')}
                />
            </div>

            <div className="flex gap-6 pt-2">
                <div className="flex items-center gap-2">
                    <Switch
                        id="file_only"
                        checked={formData.file_only}
                        onCheckedChange={(checked) => setFormData({ ...formData, file_only: checked })}
                    />
                    <Label htmlFor="file_only">{t('languages.fileOnlyLabel')}</Label>
                </div>
                <div className="flex items-center gap-2">
                    <Switch
                        id="include_in_problem"
                        checked={formData.include_in_problem}
                        onCheckedChange={(checked) => setFormData({ ...formData, include_in_problem: checked })}
                    />
                    <Label htmlFor="include_in_problem">{t('languages.includeInProblemLabel')}</Label>
                </div>
            </div>

            <div className="grid gap-2">
                <Label htmlFor="file_size_limit">{t('languages.fileSizeLimitLabel')}</Label>
                <Input
                    id="file_size_limit"
                    type="number"
                    value={formData.file_size_limit}
                    onChange={(e) => setFormData({ ...formData, file_size_limit: parseInt(e.target.value) || 0 })}
                />
            </div>
        </div>
    );

    return (
        <div className="space-y-6">
            <div className="flex items-center justify-between">
                <div>
                    <h1 className="text-3xl font-bold">{t('languages.title')}</h1>
                    <p className="text-muted-foreground mt-1">
                        {t('languages.subtitle')}
                    </p>
                </div>
                <Button onClick={openCreateDialog} disabled={!canCreate}>
                    <Plus className="h-4 w-4 mr-2" />
                    {t('languages.addButton')}
                </Button>
            </div>
            {!canCreate && (
                <p className="text-xs text-muted-foreground">{t('languages.createHint')}</p>
            )}

            {/* Search */}
            <div className="relative">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                <Input
                    placeholder={t('languages.searchPlaceholder')}
                    aria-label={t('languages.searchPlaceholder')}
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    className="pl-10"
                />
            </div>

            {/* Languages Table */}
            <div className="border rounded-lg overflow-hidden">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('languages.colKey')}</TableHead>
                            <TableHead>{t('languages.colName')}</TableHead>
                            <TableHead>{t('languages.colCommonName')}</TableHead>
                            <TableHead>{t('languages.colAce')}</TableHead>
                            <TableHead>{t('languages.colExtension')}</TableHead>
                            <TableHead>{t('languages.colFileOnly')}</TableHead>
                            <TableHead>{t('languages.colIncludeInProblem')}</TableHead>
                            <TableHead className="text-right">{t('common.actions')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {loading ? (
                            <TableRow>
                                <TableCell colSpan={8} className="text-center py-8">
                                    {t('common.loading')}
                                </TableCell>
                            </TableRow>
                        ) : languages.length === 0 ? (
                            <TableRow>
                                <TableCell colSpan={8} className="text-center py-8 text-muted-foreground">
                                    {t('languages.noLanguagesFound')}
                                </TableCell>
                            </TableRow>
                        ) : (
                            languages.map((lang) => (
                                <TableRow key={lang.id}>
                                    <TableCell className="font-mono font-bold">{lang.key}</TableCell>
                                    <TableCell>
                                        <div>
                                            <div className="font-medium">{lang.name}</div>
                                            {lang.short_name && (
                                                <div className="text-xs text-muted-foreground">{lang.short_name}</div>
                                            )}
                                        </div>
                                    </TableCell>
                                    <TableCell>{lang.common_name}</TableCell>
                                    <TableCell><code className="text-xs">{lang.ace}</code></TableCell>
                                    <TableCell><code className="text-xs">.{lang.extension}</code></TableCell>
                                    <TableCell>
                                        <Badge variant={lang.file_only ? 'default' : 'secondary'}>
                                            {lang.file_only ? t('common.yes') : t('common.no')}
                                        </Badge>
                                    </TableCell>
                                    <TableCell>
                                        <Badge variant={lang.include_in_problem ? 'default' : 'secondary'}>
                                            {lang.include_in_problem ? t('common.yes') : t('common.no')}
                                        </Badge>
                                    </TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-2">
                                            {canEdit && (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => openEditDialog(lang)}
                                                    title={t('common.edit')}
                                                    aria-label={t('common.edit')}
                                                >
                                                    <Edit className="h-4 w-4" />
                                                </Button>
                                            )}
                                            {canDelete && (
                                                <Button
                                                    variant="ghost"
                                                    size="sm"
                                                    onClick={() => setDeleteConfirmId(lang.id)}
                                                    className="text-destructive hover:text-destructive"
                                                    title={t('common.delete')}
                                                    aria-label={t('common.delete')}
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

            {/* Create Dialog */}
            <Dialog open={isCreateDialogOpen} onOpenChange={(open) => {
                setIsCreateDialogOpen(open);
                if (!open) setEditingLanguage(null);
            }}>
                <DialogContent className="max-w-2xl">
                    <DialogHeader>
                        <DialogTitle>{t('languages.createDialogTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('languages.createDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    {renderFormFields()}
                    <DialogFooter>
                        <Button variant="outline" onClick={closeCreateDialog}>
                            {t('common.cancel')}
                        </Button>
                        <Button onClick={handleCreate} loading={saving} disabled={saving}>
                            {t('common.create')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            {/* Edit Dialog */}
            <Dialog open={isEditDialogOpen} onOpenChange={(open) => {
                setIsEditDialogOpen(open);
                if (!open) setEditingLanguage(null);
            }}>
                <DialogContent className="max-w-2xl">
                    <DialogHeader>
                        <DialogTitle>{t('languages.editDialogTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('languages.editDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    {renderFormFields()}
                    <DialogFooter>
                        <Button variant="outline" onClick={closeEditDialog}>
                            {t('common.cancel')}
                        </Button>
                        <Button onClick={handleUpdate} loading={saving} disabled={saving}>
                            {t('common.saveChanges')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            {/* Delete Confirmation Dialog */}
            <Dialog open={deleteConfirmId !== null} onOpenChange={() => setDeleteConfirmId(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{t('languages.deleteDialogTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('languages.deleteDialogDesc')}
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
