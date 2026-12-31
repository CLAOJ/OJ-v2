'use client';

import { useState } from 'react';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { useAuth } from '@/components/providers/AuthProvider';
import { hasPerm } from '@/lib/permissions';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { useGuardedClose } from '@/hooks/useGuardedClose';
import api from '@/lib/api';
import { searchContests } from '@/lib/adminSearch';
import { EntityPicker } from '@/components/admin/EntityPicker';
import { AdminContestTag, AdminContestTagCreateRequest, AdminContestTagUpdateRequest } from '@/types';
import { Badge } from '@/components/ui/Badge';
import { Skeleton } from '@/components/ui/Skeleton';
import { Dialog, DialogClose, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import {
    Search,
    Tag,
    Plus,
    Edit,
    Trash2,
    Hash
} from 'lucide-react';

export default function AdminContestTagsPage() {
    const t = useTranslations('Admin');
    const { user } = useAuth();
    const confirm = useConfirm();
    const [search, setSearch] = useState('');
    const [showCreateModal, setShowCreateModal] = useState(false);
    const [editingTag, setEditingTag] = useState<AdminContestTag | null>(null);
    const [selectedColor, setSelectedColor] = useState('#3b82f6');

    const queryClient = useQueryClient();

    const { data, isLoading, refetch } = useQuery({
        queryKey: ['admin-contest-tags', search],
        queryFn: async () => {
            const res = await api.get<{
                data: AdminContestTag[];
                total: number;
                page: number;
                page_size: number;
            }>(`/admin/contest-tags?search=${search}`);
            return res.data;
        }
    });

    const createMutation = useMutation({
        mutationFn: (data: AdminContestTagCreateRequest) =>
            api.post('/admin/contest-tags', data),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-contest-tags'] });
            setShowCreateModal(false);
        }
    });

    const updateMutation = useMutation({
        mutationFn: ({ id, data }: { id: number; data: AdminContestTagUpdateRequest }) =>
            api.patch(`/admin/contest-tag/${id}`, data),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-contest-tags'] });
            setEditingTag(null);
        }
    });

    const deleteMutation = useMutation({
        mutationFn: (id: number) =>
            api.delete(`/admin/contest-tag/${id}`),
        onSuccess: () => {
            queryClient.invalidateQueries({ queryKey: ['admin-contest-tags'] });
        }
    });

    const tags = data?.data || [];

    // The list row has no included ids, so the edit modal loads the detail first.
    const openEditTag = async (tag: AdminContestTag) => {
        try {
            const res = await api.get<AdminContestTag>(`/admin/contest-tag/${tag.id}`);
            setEditingTag({ ...tag, ...res.data });
        } catch {
            // Never open with an unknown selection: saving would clear the tag's contests.
            alert(t('contestTags.loadDetailFailed'));
        }
    };

    const filteredTags = tags.filter(t =>
        t.name.toLowerCase().includes(search.toLowerCase()) ||
        t.description.toLowerCase().includes(search.toLowerCase())
    );

    const handleCreate = (tagData: AdminContestTagCreateRequest | AdminContestTagUpdateRequest) => {
        if ('name' in tagData && tagData.name !== undefined) {
            createMutation.mutate(tagData as AdminContestTagCreateRequest);
        }
    };

    const handleUpdate = (tagData: AdminContestTagUpdateRequest) => {
        if (editingTag) {
            updateMutation.mutate({ id: editingTag.id, data: tagData });
        }
    };

    return (
        <div className="space-y-6">
            <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
                <div>
                    <h1 className="text-3xl font-semibold flex items-center gap-3">
                        <Tag className="text-primary" size={32} />
                        {t('contestTags.title')}
                    </h1>
                    <p className="text-muted-foreground mt-1">{t('contestTags.subtitle')}</p>
                </div>

                <div className="flex max-sm:flex-wrap gap-3">
                    <div className="relative w-full md:w-80">
                        <Search className="absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground" size={18} />
                        <input
                            type="text"
                            placeholder={t('contestTags.searchPlaceholder')}
                            aria-label={t('contestTags.searchPlaceholder')}
                            className="w-full h-10 pl-10 pr-4 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                            value={search}
                            onChange={(e) => setSearch(e.target.value)}
                        />
                    </div>
                    {hasPerm(user, 'judge.add_contesttag') && (
                        <button
                            onClick={() => setShowCreateModal(true)}
                            className="px-4 py-2 rounded-xl bg-primary text-primary-foreground hover:bg-primary/90 transition-colors flex shrink-0 items-center gap-2 font-medium"
                        >
                            <Plus size={18} /> {t('contestTags.createButton')}
                        </button>
                    )}
                </div>
            </div>

            {isLoading ? (
                <div className="space-y-4">
                    {[1, 2, 3].map(i => <Skeleton key={i} className="h-16 rounded-md" />)}
                </div>
            ) : (
                <div className="grid gap-4">
                    {filteredTags.length === 0 ? (
                        <div className="text-center py-12 rounded-md border border-dashed bg-muted/30">
                            <Tag size={48} className="mx-auto text-muted-foreground opacity-20" />
                            <p className="text-muted-foreground mt-4">{t('contestTags.noTagsFound')}</p>
                        </div>
                    ) : (
                        filteredTags.map((tag) => (
                            <div key={tag.id} className="bg-card rounded-md p-4 sm:p-6 border hover:border-primary/30 transition-all">
                                <div className="flex flex-wrap items-center justify-between gap-3">
                                    <div className="flex items-center gap-4 min-w-0 flex-1 max-sm:basis-full">
                                        <div
                                            className="shrink-0 w-12 h-12 rounded-xl flex items-center justify-center"
                                            style={{ backgroundColor: tag.color + '20' }}
                                        >
                                            <Hash size={24} style={{ color: tag.color }} />
                                        </div>
                                        <div>
                                            <h3
                                                className="font-semibold text-lg"
                                                style={{ color: tag.color }}
                                            >
                                                #{tag.name}
                                            </h3>
                                            <p className="text-sm text-muted-foreground mt-1">
                                                {tag.description || t('contestTags.noDescription')}
                                            </p>
                                        </div>
                                    </div>
                                    <div className="flex items-center gap-2">
                                        <Badge
                                            variant="secondary"
                                            className="text-xs"
                                            style={{ backgroundColor: tag.color + '20', color: tag.color }}
                                        >
                                            {tag.name}
                                        </Badge>
                                        <span className="text-xs text-muted-foreground">
                                            {t('contestTags.includedContestsCount', { count: tag.contest_count ?? 0 })}
                                        </span>
                                        {hasPerm(user, 'judge.change_contesttag') && (
                                            <button
                                                onClick={() => openEditTag(tag)}
                                                className="p-1.5 min-h-10 min-w-10 sm:min-h-0 sm:min-w-0 max-sm:inline-flex max-sm:items-center max-sm:justify-center hover:bg-primary/10 text-primary rounded-lg transition-colors"
                                                title={t('contestTags.editTitle')}
                                            >
                                                <Edit size={18} />
                                            </button>
                                        )}
                                        {hasPerm(user, 'judge.delete_contesttag') && (
                                            <button
                                                onClick={async () => {
                                                    if (await confirm(t('contestTags.deleteConfirm', { name: tag.name }), { variant: 'danger' })) {
                                                        deleteMutation.mutate(tag.id);
                                                    }
                                                }}
                                                className="p-1.5 min-h-10 min-w-10 sm:min-h-0 sm:min-w-0 max-sm:inline-flex max-sm:items-center max-sm:justify-center hover:bg-destructive/10 text-destructive rounded-lg transition-colors"
                                                title={t('contestTags.deleteTitle')}
                                            >
                                                <Trash2 size={18} />
                                            </button>
                                        )}
                                    </div>
                                </div>
                            </div>
                        ))
                    )}
                </div>
            )}

            {/* Create Modal */}
            {showCreateModal && (
                <CreateEditTagModal
                    tag={null}
                    onClose={() => setShowCreateModal(false)}
                    onSubmit={handleCreate}
                    isLoading={createMutation.isPending}
                />
            )}

            {/* Edit Modal */}
            {editingTag && (
                <CreateEditTagModal
                    tag={editingTag}
                    onClose={() => setEditingTag(null)}
                    onSubmit={handleUpdate}
                    isLoading={updateMutation.isPending}
                />
            )}
        </div>
    );
}

interface CreateEditTagModalProps {
    tag: AdminContestTag | null;
    onClose: () => void;
    onSubmit: (data: AdminContestTagCreateRequest | AdminContestTagUpdateRequest) => void;
    isLoading: boolean;
}

const PRESET_COLORS = [
    '#ef4444', // red
    '#f97316', // orange
    '#f59e0b', // amber
    '#84cc16', // lime
    '#22c55e', // green
    '#10b981', // emerald
    '#14b8a6', // teal
    '#06b6d4', // cyan
    '#3b82f6', // blue
    '#6366f1', // indigo
    '#8b5cf6', // violet
    '#a855f7', // purple
    '#d946ef', // fuchsia
    '#ec4899', // pink
    '#f43f5e', // rose
];

function CreateEditTagModal({ tag, onClose, onSubmit, isLoading }: CreateEditTagModalProps) {
    const t = useTranslations('Admin');
    // The values the form opened with, so closing can tell an untouched form
    // from one with unsaved edits.
    const [seeded] = useState(() => ({
        name: tag?.name || '',
        color: tag?.color || '#3b82f6',
        description: tag?.description || '',
        contestIds: tag?.contest_ids ?? [],
    }));
    const [name, setName] = useState(seeded.name);
    const [color, setColor] = useState(seeded.color);
    const [description, setDescription] = useState(seeded.description);
    const [contestIds, setContestIds] = useState<number[]>(seeded.contestIds);
    const [contestOptions] = useState(
        () => (tag?.contests ?? []).map((c) => ({ id: c.id, label: c.key, detail: c.name })),
    );

    const dirty = name !== seeded.name
        || color !== seeded.color
        || description !== seeded.description
        || JSON.stringify(contestIds) !== JSON.stringify(seeded.contestIds);
    const guardedClose = useGuardedClose(dirty, onClose);

    const handleSubmit = () => {
        if (!name.trim()) {
            alert(t('contestTags.nameRequiredAlert'));
            return;
        }
        onSubmit({
            name: name.trim(),
            color,
            description: description.trim(),
            contest_ids: contestIds,
        });
    };

    return (
        <Dialog
            open
            onOpenChange={(open) => { if (!open) void guardedClose(); }}
            className="max-w-md"
        >
            <DialogHeader>
                <DialogTitle>
                    {tag ? t('contestTags.editModalTitle') : t('contestTags.createModalTitle')}
                </DialogTitle>
                <DialogClose ariaLabel={t('common.close')} />
            </DialogHeader>

            <DialogContent className="space-y-4">
                <div>
                    <label htmlFor="contest-tag-name" className="text-sm font-medium mb-2 block">{t('contestTags.nameLabel')}</label>
                    <input
                        id="contest-tag-name"
                        type="text"
                        className="w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none max-sm:text-base"
                        placeholder={t('contestTags.namePlaceholder')}
                        value={name}
                        onChange={(e) => setName(e.target.value)}
                        maxLength={20}
                    />
                    <p className="text-xs text-muted-foreground mt-1">
                        {t('contestTags.nameHint')}
                    </p>
                </div>

                <div role="group" aria-labelledby="contest-tag-color">
                    <span id="contest-tag-color" className="text-sm font-medium mb-2 block">{t('contestTags.colorLabel')}</span>
                    <div className="flex items-center gap-3 mb-3">
                        <input
                            type="color"
                            value={color}
                            onChange={(e) => setColor(e.target.value)}
                            className="w-12 h-10 rounded-lg border cursor-pointer"
                        />
                        <input
                            type="text"
                            value={color}
                            onChange={(e) => setColor(e.target.value)}
                            className="flex-1 px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none font-mono max-sm:text-base"
                            placeholder={t('contestTags.colorPlaceholder')}
                        />
                    </div>
                    <div className="flex flex-wrap gap-2">
                        {PRESET_COLORS.map((c) => (
                            <button
                                key={c}
                                type="button"
                                aria-label={c}
                                onClick={() => setColor(c)}
                                className={`w-8 h-8 max-sm:h-10 max-sm:w-10 rounded-lg border-2 transition-transform ${
                                    color === c ? 'border-primary scale-110' : 'border-transparent'
                                }`}
                                style={{ backgroundColor: c }}
                            />
                        ))}
                    </div>
                </div>

                <div>
                    <label htmlFor="contest-tag-description" className="text-sm font-medium mb-2 block">{t('contestTags.descriptionLabel')}</label>
                    <textarea
                        id="contest-tag-description"
                        className="w-full px-3 py-2 rounded-xl bg-card border focus:ring-2 focus:ring-primary/20 outline-none min-h-[80px] max-sm:text-base"
                        placeholder={t('contestTags.descriptionPlaceholder')}
                        value={description}
                        onChange={(e) => setDescription(e.target.value)}
                    />
                </div>

                <EntityPicker
                    id="tag_contests"
                    label={t('contestTags.includedContests')}
                    value={contestIds}
                    onChange={setContestIds}
                    search={searchContests}
                    queryKey="contests"
                    initialOptions={contestOptions}
                />

                {/* Preview */}
                <div className="pt-2">
                    <span className="text-sm font-medium mb-2 block">{t('contestTags.previewLabel')}</span>
                    <div className="flex items-center gap-3 p-3 rounded-xl border bg-muted/30">
                        <div
                            className="w-10 h-10 rounded-lg flex items-center justify-center"
                            style={{ backgroundColor: color + '20' }}
                        >
                            <Hash size={20} style={{ color: color }} />
                        </div>
                        <div>
                            <div className="font-medium" style={{ color: color }}>
                                #{name || t('contestTags.previewNameFallback')}
                            </div>
                            <div className="text-xs text-muted-foreground">
                                {description || t('contestTags.previewDescFallback')}
                            </div>
                        </div>
                    </div>
                </div>
            </DialogContent>

            <DialogFooter>
                <button
                    type="button"
                    onClick={() => void guardedClose()}
                    className="px-4 py-2 max-sm:min-h-10 rounded-xl hover:bg-muted transition-colors"
                >
                    {t('common.cancel')}
                </button>
                <button
                    type="button"
                    onClick={handleSubmit}
                    disabled={isLoading || !name.trim()}
                    className="px-4 py-2 max-sm:min-h-10 rounded-xl bg-primary text-primary-foreground hover:bg-primary/90 transition-colors disabled:opacity-50"
                >
                    {isLoading ? t('contestTags.savingButton') : (tag ? t('common.update') : t('common.create'))}
                </button>
            </DialogFooter>
        </Dialog>
    );
}
