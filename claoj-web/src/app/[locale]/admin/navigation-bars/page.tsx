'use client';

import { useState, useEffect, useRef, type ReactNode } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { adminNavigationBarApi } from '@/lib/adminApi';
import { useDebounce } from '@/hooks/useDebounce';
import { useLatestRequest } from '@/hooks/useLatestRequest';
import { navigationBarUpdatePayload } from '@/lib/adminForms';
import { NAV_LABELS, NAV_LANGUAGES, navLabel } from '@/lib/navLabels';
import { AdminNavigationBar, AdminNavigationBarCreateRequest, AdminNavigationBarDetail } from '@/types';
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
import { Select } from '@/components/ui/Select';
import { SortableList } from '@/components/ui/SortableList';
import { Textarea } from '@/components/ui/Textarea';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { toast } from 'sonner';
import { Plus, Edit, Trash2, Search, Link as LinkIcon, Layers } from 'lucide-react';
import type { ApiError } from '@/lib/api';
import { apiErrorMessage } from '@/lib/api';

export default function NavigationBarsAdminPage() {
    const t = useTranslations('Admin');
    const { user } = useAuth();
    // Mirrors the API's judge.change_navigationbar gate on writes.
    const canWrite = hasPerm(user, 'judge.change_navigationbar');
    const [navBars, setNavBars] = useState<AdminNavigationBar[]>([]);
    const [total, setTotal] = useState(0);
    const [page, setPage] = useState(1);
    const pageSize = 100; // the most that the API gives, to put all of them in order
    const [loading, setLoading] = useState(false);
    const [search, setSearch] = useState('');
    const debouncedSearch = useDebounce(search.trim(), 300);
    const beginRequest = useLatestRequest();

    const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);
    const [editingDetail, setEditingDetail] = useState<AdminNavigationBarDetail | null>(null);
    const [deleteConfirmId, setDeleteConfirmId] = useState<number | null>(null);

    const [formData, setFormData] = useState<AdminNavigationBarCreateRequest>({
        key: '',
        label: '',
        path: '',
        regex: '',
        parent_id: undefined,
        labels: {},
    });
    const [samplePath, setSamplePath] = useState('/problems');

    // The order is saved as soon as an item is let go, one save after the other.
    const latest = useRef<AdminNavigationBar[]>([]);
    const savedOrder = useRef('');
    const saving = useRef<Promise<void>>(Promise.resolve());
    const show = (rows: AdminNavigationBar[]) => {
        latest.current = rows;
        setNavBars(rows);
    };
    /** Puts the items of one level into this order; the others keep their places. */
    const reorder = (ids: number[]) => {
        const next = ids.map(id => latest.current.find(nb => nb.id === id)!);
        show(latest.current.map(nb => (ids.includes(nb.id) ? next.shift()! : nb)));
    };
    const saveOrder = () => {
        const ids = latest.current.map(nb => nb.id);
        if (ids.join() === savedOrder.current) return;
        savedOrder.current = ids.join();
        saving.current = saving.current
            .then(async () => {
                await adminNavigationBarApi.order(ids);
                toast.success(t('navigationBars.orderSaved'), { id: 'navigation-order' });
            })
            .catch(error => {
                toast.error(apiErrorMessage(error, t('navigationBars.orderFailed')));
                // Not awaited: loading waits for this very save.
                setTimeout(loadNavBars);
            });
    };

    const loadNavBars = async () => {
        const isLatest = beginRequest();
        setLoading(true);
        try {
            await saving.current;
            const response = await adminNavigationBarApi.list(page, pageSize, debouncedSearch || undefined);
            // Typing 'a' then 'ab' sends two requests; the older one can answer
            // last, so only the newest generation may touch state.
            if (!isLatest()) return;
            show(response.data.data);
            savedOrder.current = response.data.data.map(nb => nb.id).join();
            setTotal(response.data.total);
        } catch (error) {
            if (!isLatest()) return;
            toast.error(apiErrorMessage(error, t('navigationBars.loadFailed')));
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
        loadNavBars();
    }, [page, debouncedSearch]);

    const openCreateDialog = () => {
        setEditingDetail(null);
        setFormData({
            key: '',
            label: '',
            path: '',
            regex: '',
            parent_id: undefined,
            labels: {},
        });
        setIsCreateDialogOpen(true);
    };

    const openEditDialog = async (navBar: AdminNavigationBar) => {
        try {
            const response = await adminNavigationBarApi.detail(navBar.id);
            setFormData({
                key: response.data.key,
                label: response.data.label,
                path: response.data.path,
                regex: response.data.regex ?? '',
                parent_id: response.data.parent_id ?? undefined,
                labels: response.data.labels ?? {},
            });
            setEditingDetail(response.data);
            setIsCreateDialogOpen(true);
        } catch (error) {
            toast.error(apiErrorMessage(error, t('navigationBars.loadDetailFailed')));
        }
    };

    // A nav bar cannot be moved under itself or one of its descendants.
    const excludedParentIds = (() => {
        const excluded = new Set<number>();
        if (!editingDetail) return excluded;
        excluded.add(editingDetail.id);
        let changed = true;
        while (changed) {
            changed = false;
            for (const nb of navBars) {
                if (nb.parent_id != null && excluded.has(nb.parent_id) && !excluded.has(nb.id)) {
                    excluded.add(nb.id);
                    changed = true;
                }
            }
        }
        return excluded;
    })();

    // Preview the highlight regex against a sample path, same syntax as Go's
    // regexp package on the server.
    const regexPreview: 'empty' | 'invalid' | 'match' | 'no-match' = (() => {
        if (!formData.regex) return 'empty';
        try {
            return new RegExp(formData.regex).test(samplePath) ? 'match' : 'no-match';
        } catch {
            return 'invalid';
        }
    })();
    // A stored v1 pattern that does not compile in JS must stay saveable; only
    // a pattern the admin just typed is blocked.
    const regexBlocksSave = regexPreview === 'invalid'
        && (formData.regex ?? '') !== (editingDetail?.regex ?? '');

    const handleCreate = async () => {
        try {
            await adminNavigationBarApi.create(formData);
            toast.success(t('navigationBars.createSuccess'));
            setIsCreateDialogOpen(false);
            loadNavBars();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('navigationBars.createError'));
        }
    };

    const handleUpdate = async () => {
        if (!editingDetail) return;

        try {
            await adminNavigationBarApi.update(editingDetail.id, navigationBarUpdatePayload(formData, editingDetail));
            toast.success(t('navigationBars.updateSuccess'));
            setIsCreateDialogOpen(false);
            loadNavBars();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('navigationBars.updateError'));
        }
    };

    const handleDelete = async (id: number) => {
        try {
            await adminNavigationBarApi.delete(id);
            toast.success(t('navigationBars.deleteSuccess'));
            setDeleteConfirmId(null);
            loadNavBars();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('navigationBars.deleteError'));
        }
    };

    const totalPages = Math.ceil(total / pageSize);
    const locale = useLocale();
    const languageName = (language: string) => t(`navigationBars.languages.${language}`);
    // Only a complete list can be put in order.
    const complete = !appliedSearch && page === 1 && total <= navBars.length;
    const known = new Set(navBars.map(nb => nb.id));
    const isRoot = (nb: AdminNavigationBar) => nb.parent_id == null || !known.has(nb.parent_id);

    const row = (navBar: AdminNavigationBar, handle?: ReactNode) => {
        const others = NAV_LANGUAGES.filter(language => language !== locale);
        const translated = NAV_LANGUAGES.some(language => navBar.labels?.[language] || NAV_LABELS[language][navBar.label]);
        return (
            <div className="flex items-center gap-x-3 px-4 py-2">
                {handle}
                <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-6 gap-y-1">
                    <div className="min-w-40 flex-1">
                        <span className="font-medium [overflow-wrap:anywhere]">{navLabel(navBar, locale)}</span>
                        {others.map(language => (
                            <span key={language} className="block text-sm text-muted-foreground [overflow-wrap:anywhere]">
                                {languageName(language)}: {navLabel(navBar, language)}
                            </span>
                        ))}
                        {!translated && <Badge variant="warning" className="mt-1">{t('navigationBars.untranslated')}</Badge>}
                    </div>
                    <div className="flex min-w-0 basis-56 flex-wrap items-center gap-x-3 gap-y-1 text-sm text-muted-foreground">
                        <span className="inline-flex min-w-0 items-center gap-1.5 [overflow-wrap:anywhere]"><LinkIcon size={14} aria-hidden className="shrink-0" />{navBar.path}</span>
                        {!complete && navBar.parent && <Badge variant="secondary">{t('navigationBars.under', { label: navBar.parent.label })}</Badge>}
                    </div>
                </div>
                {canWrite && (
                    <div className="flex shrink-0">
                        <Button variant="ghost" size="icon" onClick={() => openEditDialog(navBar)} title={t('common.edit')} aria-label={t('navigationBars.editNamed', { label: navBar.label })}>
                            <Edit className="h-4 w-4" />
                        </Button>
                        <Button variant="ghost" size="icon" onClick={() => setDeleteConfirmId(navBar.id)} className="text-destructive hover:text-destructive"
                            title={t('common.delete')} aria-label={t('navigationBars.deleteNamed', { label: navBar.label })}>
                            <Trash2 className="h-4 w-4" />
                        </Button>
                    </div>
                )}
            </div>
        );
    };
    /** The items under one parent, each with its own children below it. */
    const level = (items: AdminNavigationBar[], nested = false): ReactNode => items.length > 0 && (
        <SortableList
            ids={items.map(nb => nb.id)}
            onReorder={reorder}
            onDrop={saveOrder}
            handleLabel={id => t('navigationBars.moveLabel', { label: navLabel(items.find(nb => nb.id === id)!, locale) })}
            className={nested ? 'ml-8 divide-y border-l border-t' : 'divide-y'}
            itemClassName="relative bg-card"
        >
            {(_id, i, handle) => (
                <>
                    {row(items[i], canWrite && items.length > 1 ? handle : undefined)}
                    {level(navBars.filter(nb => nb.parent_id === items[i].id), true)}
                </>
            )}
        </SortableList>
    );

    return (
        <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                    <h1 className="text-3xl font-bold flex items-center gap-3">
                        <Layers className="text-primary" size={32} />
                        {t('navigationBars.title')}
                    </h1>
                    <p className="text-muted-foreground mt-1">
                        {t('navigationBars.subtitle')}
                    </p>
                </div>
                <Button onClick={openCreateDialog} disabled={!canWrite}>
                    <Plus className="h-4 w-4 mr-2" />
                    {t('navigationBars.addButton')}
                </Button>
            </div>
            {!canWrite && (
                <p className="text-xs text-muted-foreground">{t('navigationBars.writeHint')}</p>
            )}

            {/* Search */}
            <div className="relative">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                <Input
                    placeholder={t('navigationBars.searchPlaceholder')}
                    aria-label={t('navigationBars.searchPlaceholder')}
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    className="pl-10"
                />
            </div>

            <div className="space-y-2">
                {canWrite && navBars.length > 1 && (
                    <p className="text-sm text-muted-foreground">{t(complete ? 'navigationBars.orderHint' : 'navigationBars.orderNeedsAll')}</p>
                )}
                <div className="overflow-hidden rounded-md border bg-card" aria-busy={loading}>
                    {navBars.length === 0
                        ? <p className="px-4 py-8 text-center text-muted-foreground">{t(loading ? 'common.loading' : 'navigationBars.noNavBarsFound')}</p>
                        : complete ? level(navBars.filter(isRoot))
                            : <ul className="divide-y">{navBars.map(nb => <li key={nb.id}>{row(nb)}</li>)}</ul>}
                </div>
            </div>

            {totalPages > 1 && (
                <div className="flex justify-end gap-2">
                    <Button variant="outline" size="sm" disabled={page === 1} onClick={() => setPage(page - 1)}>{t('common.previous')}</Button>
                    <Button variant="outline" size="sm" disabled={page >= totalPages} onClick={() => setPage(page + 1)}>{t('common.next')}</Button>
                </div>
            )}

            {/* Create/Edit Dialog */}
            <Dialog open={isCreateDialogOpen} onOpenChange={(open) => {
                setIsCreateDialogOpen(open);
                if (!open) setEditingDetail(null);
            }}>
                <DialogContent className="max-w-lg">
                    <DialogHeader>
                        <DialogTitle>
                            {editingDetail ? t('navigationBars.editDialogTitle') : t('navigationBars.createDialogTitle')}
                        </DialogTitle>
                        <DialogDescription>
                            {editingDetail ? t('navigationBars.editDialogDesc') : t('navigationBars.createDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-4 py-4">
                        <div className="grid grid-cols-1 items-start gap-4 sm:grid-cols-2">
                            <div className="grid gap-2">
                                <Label htmlFor="key">{t('navigationBars.keyLabel')}</Label>
                                <Input
                                    id="key"
                                    value={formData.key}
                                    onChange={(e) => setFormData({
                ...formData, key: e.target.value })}
                                    placeholder={t('navigationBars.keyPlaceholder')}
                                    maxLength={10}
                                    disabled={!!editingDetail}
                                />
                                <p className="text-xs text-muted-foreground">{t('navigationBars.keyHint')}</p>
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="label">{t('navigationBars.labelLabel')}</Label>
                                <Input
                                    id="label"
                                    value={formData.label}
                                    onChange={(e) => setFormData({
                ...formData, label: e.target.value })}
                                    placeholder={t('navigationBars.labelPlaceholder')}
                                    maxLength={20}
                                />
                            </div>
                        </div>

                        <fieldset className="grid gap-2">
                            <legend className="mb-2 text-sm font-medium leading-none">{t('navigationBars.translations')}</legend>
                            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2">
                                {NAV_LANGUAGES.map(language => (
                                    <div key={language} className="grid gap-2">
                                        <Label htmlFor={`label-${language}`} className="text-muted-foreground">{languageName(language)}</Label>
                                        <Input
                                            id={`label-${language}`}
                                            value={formData.labels?.[language] ?? ''}
                                            maxLength={40}
                                            placeholder={navLabel({ label: formData.label }, language)}
                                            onChange={e => setFormData({ ...formData, labels: { ...formData.labels, [language]: e.target.value } })}
                                        />
                                    </div>
                                ))}
                            </div>
                            <p className="text-xs text-muted-foreground">{t('navigationBars.translationsHint')}</p>
                        </fieldset>

                        <div className="grid gap-2">
                            <Label htmlFor="path">{t('navigationBars.pathLabel')}</Label>
                            <Input
                                id="path"
                                value={formData.path}
                                onChange={(e) => setFormData({
                ...formData, path: e.target.value })}
                                placeholder={t('navigationBars.pathPlaceholder')}
                            />
                        </div>

                        <div className="grid gap-2">
                            <Label htmlFor="regex">{t('navigationBars.regexLabel')}</Label>
                            <Textarea
                                id="regex"
                                rows={2}
                                className="font-mono"
                                value={formData.regex ?? ''}
                                onChange={(e) => setFormData({
                ...formData, regex: e.target.value })}
                                placeholder={t('navigationBars.regexPlaceholder')}
                            />
                            <p className="text-xs text-muted-foreground">{t('navigationBars.regexHint')}</p>
                            <div className="flex items-center gap-2">
                                <Input
                                    aria-label={t('navigationBars.regexPreviewLabel')}
                                    value={samplePath}
                                    onChange={(e) => setSamplePath(e.target.value)}
                                    className="sm:h-9 font-mono"
                                />
                                <Badge
                                    variant={
                                        regexPreview === 'match' ? 'success'
                                            : regexPreview === 'invalid' ? 'destructive'
                                                : regexPreview === 'no-match' ? 'warning' : 'outline'
                                    }
                                    className="shrink-0"
                                >
                                    {regexPreview === 'empty' && t('navigationBars.regexPreviewEmpty')}
                                    {regexPreview === 'invalid' && t('navigationBars.regexPreviewInvalid')}
                                    {regexPreview === 'match' && t('navigationBars.regexPreviewMatch')}
                                    {regexPreview === 'no-match' && t('navigationBars.regexPreviewNoMatch')}
                                </Badge>
                            </div>
                        </div>

                        <div>
                            <div className="grid gap-2">
                                <Label htmlFor="parent">{t('navigationBars.parentLabel')}</Label>
                                <Select
                                    id="parent"
                                    value={formData.parent_id ?? ''}
                                    onChange={(e) => setFormData({
                ...formData, parent_id: e.target.value ? Number(e.target.value) : undefined })}
                                >
                                    <option value="">{t('navigationBars.parentNone')}</option>
                                    {/* The current parent can sit on another page; inject it from the detail so the select is not blank. */}
                                    {editingDetail?.parent_id != null && !navBars.some((nb) => nb.id === editingDetail.parent_id) && (
                                        <option value={editingDetail.parent_id}>
                                            {'\u00A0'.repeat(Math.max(0, editingDetail.level - 1) * 2)}{editingDetail.parent_label}
                                        </option>
                                    )}
                                    {/* shortcut: options come from the loaded page (50), upgrade to a full fetch if nav items ever exceed one page */}
                                    {navBars
                                        .filter((nb) => !excludedParentIds.has(nb.id))
                                        .map((nb) => (
                                            <option key={nb.id} value={nb.id}>
                                                {'\u00A0'.repeat(nb.level * 2)}{nb.label}
                                            </option>
                                        ))}
                                </Select>
                            </div>
                        </div>
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => {
                            setIsCreateDialogOpen(false);
                            setEditingDetail(null);
                        }}>
                            {t('common.cancel')}
                        </Button>
                        <Button onClick={editingDetail ? handleUpdate : handleCreate} disabled={regexBlocksSave}>
                            {editingDetail ? t('common.saveChanges') : t('common.create')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            {/* Delete Confirmation Dialog */}
            <Dialog open={deleteConfirmId !== null} onOpenChange={() => setDeleteConfirmId(null)}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{t('navigationBars.deleteDialogTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('navigationBars.deleteDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setDeleteConfirmId(null)}>
                            {t('common.cancel')}
                        </Button>
                        <Button
                            variant="destructive"
                            onClick={() => deleteConfirmId && handleDelete(deleteConfirmId)}
                        >
                            {t('common.delete')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </div>
    );
}
