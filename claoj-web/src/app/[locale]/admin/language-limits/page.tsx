'use client';

import { useState, useEffect } from 'react';
import { useTranslations } from 'next-intl';
import { adminLanguageLimitApi, adminProblemApi, adminLanguageApi } from '@/lib/adminApi';
import { useLatestRequest } from '@/hooks/useLatestRequest';
import { AdminLanguageLimit, AdminLanguageLimitCreateRequest, AdminLanguageLimitUpdateRequest } from '@/types';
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
import { Select } from '@/components/ui/Select';
import { toast } from 'sonner';
import { Plus, Edit, Trash2, Search, Settings2 } from 'lucide-react';
import { formatLimitSeconds, formatLimitMemory } from '@/lib/utils';
import type { ApiError } from '@/lib/api';
import { apiErrorMessage } from '@/lib/api';

interface ProblemOption {
    id: number;
    code: string;
    name: string;
}

interface LanguageOption {
    id: number;
    key: string;
    name: string;
}

export default function LanguageLimitsAdminPage() {
    const t = useTranslations('Admin');
    const [limits, setLimits] = useState<AdminLanguageLimit[]>([]);
    const [total, setTotal] = useState(0);
    const [page, setPage] = useState(1);
    const [pageSize] = useState(20);
    const [loading, setLoading] = useState(false);
    const [searchProblemCode, setSearchProblemCode] = useState('');
    // The selected code, resolved to a problem id by a direct lookup: a page of
    // problems is not enough, a deep-linked code may not be on it.
    const [problemId, setProblemId] = useState<number | null>(null);
    const [lookupFailed, setLookupFailed] = useState(false);
    const [lookupAttempt, setLookupAttempt] = useState(0);
    // False until the deep-linked filter is read, so the first list request
    // never goes out as "all problems" just before the filter applies.
    const [filterReady, setFilterReady] = useState(false);
    const beginRequest = useLatestRequest();

    const [problems, setProblems] = useState<ProblemOption[]>([]);
    const [languages, setLanguages] = useState<LanguageOption[]>([]);

    const [isCreateDialogOpen, setIsCreateDialogOpen] = useState(false);
    const [editingLimit, setEditingLimit] = useState<AdminLanguageLimit | null>(null);
    const [isEditDialogOpen, setIsEditDialogOpen] = useState(false);
    const [deleteConfirmId, setDeleteConfirmId] = useState<number | null>(null);
    // One request at a time per handler: Save/Create/Delete disable while in flight.
    const [saving, setSaving] = useState(false);
    const [deleting, setDeleting] = useState(false);

    const [formData, setFormData] = useState<AdminLanguageLimitCreateRequest>({
        problem_id: 0,
        language_id: 0,
        time_limit: 1.0,
        memory_limit: 256,
    });

    const loadProblems = async () => {
        try {
            const response = await adminProblemApi.list(1, 1000);
            setProblems(response.data.data);
        } catch (error) {
            toast.error(apiErrorMessage(error, t('languageLimits.loadProblemsFailed')));
        }
    };

    const loadLanguages = async () => {
        try {
            const response = await adminLanguageApi.list(1, 100);
            setLanguages(response.data.data);
        } catch (error) {
            toast.error(apiErrorMessage(error, t('languageLimits.loadLanguagesFailed')));
        }
    };

    const loadLimits = async () => {
        // Never fall back to "all problems" while the code is unresolved: that
        // silently shows rows for other problems, or an empty later page.
        if (searchProblemCode && problemId === null) return;
        const isLatest = beginRequest();
        setLoading(true);
        try {
            const response = await adminLanguageLimitApi.list(page, pageSize, problemId ?? undefined);
            if (!isLatest()) return;
            setLimits(response.data.data);
            setTotal(response.data.total);
        } catch (error) {
            if (!isLatest()) return;
            toast.error(apiErrorMessage(error, t('languageLimits.loadFailed')));
        } finally {
            if (isLatest()) setLoading(false);
        }
    };

    useEffect(() => {
        loadProblems();
        loadLanguages();
        // Deep link from the problem edit page: /admin/language-limits?problem=CODE
        const preset = new URLSearchParams(window.location.search).get('problem');
        if (preset) setSearchProblemCode(preset);
        setFilterReady(true);
    }, []);

    // Resolve the filter code to an id, directly when the loaded page of
    // problems does not contain it.
    useEffect(() => {
        if (!searchProblemCode) {
            setProblemId(null);
            setLookupFailed(false);
            return;
        }
        const known = problems.find(p => p.code === searchProblemCode);
        if (known) {
            setProblemId(known.id);
            setLookupFailed(false);
            return;
        }
        let cancelled = false;
        setProblemId(null);
        setLookupFailed(false);
        adminProblemApi.detail(searchProblemCode)
            .then(response => {
                if (cancelled) return;
                const problem = response.data;
                setProblems(prev => prev.some(p => p.code === problem.code)
                    ? prev
                    : [...prev, { id: problem.id, code: problem.code, name: problem.name }]);
                setProblemId(problem.id);
            })
            .catch(() => {
                if (cancelled) return;
                // Reported inline, next to the filter: a toast would vanish
                // while the unresolved filter keeps listing the wrong rows.
                setLookupFailed(true);
            });
        return () => { cancelled = true; };
    }, [searchProblemCode, problems, lookupAttempt]);

    useEffect(() => {
        if (!filterReady) return;
        if (searchProblemCode && problemId === null) {
            // Unresolved filter: clear the previous problem's rows instead of
            // presenting them as this problem's limits.
            setLimits(prev => (prev.length ? [] : prev));
            setTotal(0);
            return;
        }
        loadLimits();
    }, [page, problemId, searchProblemCode, filterReady]);

    const openCreateDialog = () => {
        setFormData({
            problem_id: 0,
            language_id: 0,
            time_limit: 1.0,
            memory_limit: 256,
        });
        setIsCreateDialogOpen(true);
    };

    const openEditDialog = (limit: AdminLanguageLimit) => {
        setFormData({
            problem_id: limit.problem_id,
            language_id: limit.language_id,
            time_limit: Number(limit.time_limit) || 0,
            // Stored in KB; the form edits MB.
            memory_limit: Math.round((Number(limit.memory_limit) || 0) / 1024),
        });
        setEditingLimit(limit);
        setIsEditDialogOpen(true);
    };

    const handleCreate = async () => {
        if (!formData.problem_id || !formData.language_id) {
            toast.error(t('languageLimits.selectBothError'));
            return;
        }
        if (saving) return;
        setSaving(true);
        try {
            // Form is in MB; storage/judge expect KB.
            await adminLanguageLimitApi.create({
                ...formData,
                memory_limit: Math.round((Number(formData.memory_limit) || 0) * 1024),
            });
            toast.success(t('languageLimits.createSuccess'));
            setIsCreateDialogOpen(false);
            loadLimits();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('languageLimits.createError'));
        } finally {
            setSaving(false);
        }
    };

    const handleUpdate = async () => {
        if (!editingLimit || saving) return;

        setSaving(true);
        try {
            const updateData: AdminLanguageLimitUpdateRequest = {
                time_limit: formData.time_limit,
                // Form is in MB; storage/judge expect KB.
                memory_limit: Math.round((Number(formData.memory_limit) || 0) * 1024),
            };
            await adminLanguageLimitApi.update(editingLimit.id, updateData);
            toast.success(t('languageLimits.updateSuccess'));
            setIsEditDialogOpen(false);
            loadLimits();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('languageLimits.updateError'));
        } finally {
            setSaving(false);
        }
    };

    const handleDelete = async (id: number) => {
        if (deleting) return;
        setDeleting(true);
        try {
            await adminLanguageLimitApi.delete(id);
            toast.success(t('languageLimits.deleteSuccess'));
            setDeleteConfirmId(null);
            loadLimits();
        } catch (caught) {
            const error = caught as ApiError;
            toast.error(error.response?.data?.error || t('languageLimits.deleteError'));
        } finally {
            setDeleting(false);
        }
    };

    const totalPages = Math.ceil(total / pageSize);
    // The code is selected but its problem id is not known: either still being
    // looked up (show the loading row) or not resolvable (show the error only).
    const filterUnresolved = !!searchProblemCode && problemId === null;
    const awaitingLookup = filterUnresolved && !lookupFailed;

    return (
        <div className="space-y-6">
            <div className="flex items-center justify-between">
                <div>
                    <h1 className="text-3xl font-bold">{t('languageLimits.title')}</h1>
                    <p className="text-muted-foreground mt-1">
                        {t('languageLimits.subtitle')}
                    </p>
                </div>
                <Button onClick={openCreateDialog}>
                    <Plus className="h-4 w-4 mr-2" />
                    {t('languageLimits.addButton')}
                </Button>
            </div>

            {/* Search */}
            <div className="relative">
                <Search className="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground" />
                <Select
                    value={searchProblemCode}
                    onChange={(e) => {
                        setSearchProblemCode(e.target.value);
                        setPage(1);
                    }}
                    aria-label={t('languageLimits.allProblemsOption')}
                    className="pl-10"
                >
                    <option value="">{t('languageLimits.allProblemsOption')}</option>
                    {problems.map((problem) => (
                        <option key={problem.id} value={problem.code}>
                            {problem.code} - {problem.name}
                        </option>
                    ))}
                </Select>
            </div>

            {lookupFailed && searchProblemCode && (
                <div className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-destructive/30 bg-destructive/5 px-4 py-3">
                    <p className="text-sm text-destructive">
                        {t('languageLimits.problemLookupFailed', { code: searchProblemCode })}
                    </p>
                    <Button
                        variant="outline"
                        size="sm"
                        onClick={() => setLookupAttempt(n => n + 1)}
                        className="max-sm:h-11 max-sm:text-base"
                    >
                        {t('common.retry')}
                    </Button>
                </div>
            )}

            {/* Language Limits Table. A failed lookup hides the table: the error
                above says why, so an empty table is not mistaken for "no
                limits", and the previous problem's rows are never shown. */}
            {(filterUnresolved && lookupFailed) ? null : (
            <div className="border rounded-lg overflow-hidden">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead>{t('languageLimits.colProblem')}</TableHead>
                            <TableHead>{t('languageLimits.colLanguage')}</TableHead>
                            <TableHead>{t('languageLimits.colTimeLimit')}</TableHead>
                            <TableHead>{t('languageLimits.colMemoryLimit')}</TableHead>
                            <TableHead className="text-right">{t('common.actions')}</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {(loading || awaitingLookup) ? (
                            <TableRow>
                                <TableCell colSpan={5} className="text-center py-8">
                                    {t('common.loading')}
                                </TableCell>
                            </TableRow>
                        ) : limits.length === 0 ? (
                            <TableRow>
                                <TableCell colSpan={5} className="text-center py-8 text-muted-foreground">
                                    {t('languageLimits.noLimitsFound')}
                                </TableCell>
                            </TableRow>
                        ) : (
                            limits.map((limit) => (
                                <TableRow key={limit.id}>
                                    <TableCell className="font-medium">
                                        {limit.problem_code || t('languageLimits.unknownLabel')} - {limit.problem_name || ''}
                                    </TableCell>
                                    <TableCell>
                                        <div className="flex items-center gap-2">
                                            <span className="font-medium">{limit.language_name || limit.language_key || t('languageLimits.unknownLabel')}</span>
                                        </div>
                                    </TableCell>
                                    <TableCell>{formatLimitSeconds(limit.time_limit) ?? t('languageLimits.unknownLabel')}</TableCell>
                                    <TableCell>{formatLimitMemory(limit.memory_limit) ?? t('languageLimits.unknownLabel')}</TableCell>
                                    <TableCell className="text-right">
                                        <div className="flex justify-end gap-2">
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() => openEditDialog(limit)}
                                                aria-label={t('common.edit')}
                                            >
                                                <Edit className="h-4 w-4" />
                                            </Button>
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() => setDeleteConfirmId(limit.id)}
                                                aria-label={t('common.delete')}
                                                className="text-destructive hover:text-destructive"
                                            >
                                                <Trash2 className="h-4 w-4" />
                                            </Button>
                                        </div>
                                    </TableCell>
                                </TableRow>
                            ))
                        )}
                    </TableBody>
                </Table>
            </div>
            )}

            {/* Pagination */}
            {(filterUnresolved && lookupFailed) ? null : (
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
            )}

            {/* Create Dialog */}
            <Dialog open={isCreateDialogOpen} onOpenChange={setIsCreateDialogOpen}>
                <DialogContent className="max-w-lg">
                    <DialogHeader>
                        <DialogTitle>{t('languageLimits.createDialogTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('languageLimits.createDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-4 py-4">
                        <div className="grid gap-2">
                            <Label htmlFor="problem">{t('languageLimits.problemLabel')}</Label>
                            <Select
                                id="problem"
                                value={formData.problem_id?.toString() || ''}
                                onChange={(e) => setFormData({ ...formData, problem_id: parseInt(e.target.value) })}
                            >
                                <option value="">{t('languageLimits.selectProblemOption')}</option>
                                {problems.map((problem) => (
                                    <option key={problem.id} value={problem.id.toString()}>
                                        {problem.code} - {problem.name}
                                    </option>
                                ))}
                            </Select>
                        </div>

                        <div className="grid gap-2">
                            <Label htmlFor="language">{t('languageLimits.languageLabel')}</Label>
                            <Select
                                id="language"
                                value={formData.language_id?.toString() || ''}
                                onChange={(e) => setFormData({ ...formData, language_id: parseInt(e.target.value) })}
                            >
                                <option value="">{t('languageLimits.selectLanguageOption')}</option>
                                {languages.map((lang) => (
                                    <option key={lang.id} value={lang.id.toString()}>
                                        {lang.name} ({lang.key})
                                    </option>
                                ))}
                            </Select>
                        </div>

                        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div className="grid gap-2">
                                <Label htmlFor="time_limit">{t('languageLimits.timeLimitLabel')}</Label>
                                <Input
                                    id="time_limit"
                                    type="number"
                                    step="0.1"
                                    min="0.1"
                                    value={formData.time_limit}
                                    onChange={(e) => setFormData({ ...formData, time_limit: parseFloat(e.target.value) || 0 })}
                                />
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="memory_limit">{t('languageLimits.memoryLimitLabel')}</Label>
                                <Input
                                    id="memory_limit"
                                    type="number"
                                    min="1"
                                    value={formData.memory_limit}
                                    onChange={(e) => setFormData({ ...formData, memory_limit: parseInt(e.target.value) || 0 })}
                                />
                            </div>
                        </div>
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setIsCreateDialogOpen(false)}>
                            {t('common.cancel')}
                        </Button>
                        <Button onClick={handleCreate} loading={saving} disabled={saving}>
                            {t('common.create')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>

            {/* Edit Dialog */}
            <Dialog open={isEditDialogOpen} onOpenChange={setIsEditDialogOpen}>
                <DialogContent className="max-w-lg">
                    <DialogHeader>
                        <DialogTitle>{t('languageLimits.editDialogTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('languageLimits.editDialogDesc')}
                        </DialogDescription>
                    </DialogHeader>
                    <div className="grid gap-4 py-4">
                        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                            <div className="grid gap-2">
                                <Label htmlFor="edit_time_limit">{t('languageLimits.timeLimitLabel')}</Label>
                                <Input
                                    id="edit_time_limit"
                                    type="number"
                                    step="0.1"
                                    min="0.1"
                                    value={formData.time_limit}
                                    onChange={(e) => setFormData({ ...formData, time_limit: parseFloat(e.target.value) || 0 })}
                                />
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="edit_memory_limit">{t('languageLimits.memoryLimitLabel')}</Label>
                                <Input
                                    id="edit_memory_limit"
                                    type="number"
                                    min="1"
                                    value={formData.memory_limit}
                                    onChange={(e) => setFormData({ ...formData, memory_limit: parseInt(e.target.value) || 0 })}
                                />
                            </div>
                        </div>
                    </div>
                    <DialogFooter>
                        <Button variant="outline" onClick={() => setIsEditDialogOpen(false)}>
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
                        <DialogTitle>{t('languageLimits.deleteDialogTitle')}</DialogTitle>
                        <DialogDescription>
                            {t('languageLimits.deleteDialogDesc')}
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
