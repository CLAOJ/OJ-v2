'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQueryClient } from '@tanstack/react-query';
import api, { apiErrorMessage } from '@/lib/api';
import type { AchievementItem } from '@/types';
import { achievementIcon } from './icons';
import { Button } from '@/components/ui/Button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/Dialog';
import { toast } from 'sonner';
import { cn } from '@/lib/utils';

/** Up to three pinned badges above the profile tabs; the owner can pick them. */
export function FeaturedBadges({
    username,
    items,
    featured,
    isOwner,
}: {
    username: string;
    items: AchievementItem[];
    featured: string[];
    isOwner: boolean;
}) {
    const t = useTranslations('achievements');
    const queryClient = useQueryClient();
    const [open, setOpen] = useState(false);
    const [selected, setSelected] = useState<string[]>(featured);
    const [saving, setSaving] = useState(false);

    const byKey = new Map(items.map((item) => [item.key, item]));
    const shown = featured.map((key) => byKey.get(key)).filter((item): item is AchievementItem => !!item);
    const unlocked = items.filter((item) => item.level > 0);

    if (!isOwner && shown.length === 0) return null;

    const toggle = (key: string) => {
        setSelected((current) => {
            if (current.includes(key)) return current.filter((k) => k !== key);
            if (current.length >= 3) return current;
            return [...current, key];
        });
    };

    const save = async () => {
        setSaving(true);
        try {
            await api.put('/me/featured-achievements', { keys: selected });
            await queryClient.invalidateQueries({ queryKey: ['user', username, 'achievements'] });
            setOpen(false);
        } catch (error) {
            toast.error(apiErrorMessage(error, t('save')));
        } finally {
            setSaving(false);
        }
    };

    return (
        <div className="flex items-center gap-3 flex-wrap bg-card border rounded-md px-3 py-2 shadow-sm">
            <span className="text-xs font-semibold text-muted-foreground">{t('featured')}</span>
            <div className="flex items-center gap-2">
                {shown.map((item) => {
                    const Icon = achievementIcon(item.icon);
                    return (
                        <span
                            key={item.key}
                            className="w-8 h-8 rounded-md border flex items-center justify-center"
                            style={{ color: item.colour, borderColor: item.colour }}
                            title={item.name}
                        >
                            <Icon size={18} />
                        </span>
                    );
                })}
                {shown.length === 0 && <span className="text-xs text-muted-foreground italic">{t('noneUnlocked')}</span>}
            </div>
            {isOwner && (
                <>
                    <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        className="ml-auto"
                        onClick={() => {
                            setSelected(featured);
                            setOpen(true);
                        }}
                    >
                        {t('chooseFeatured')}
                    </Button>
                    <Dialog open={open} onOpenChange={setOpen}>
                        <DialogContent>
                            <DialogHeader>
                                <DialogTitle>{t('chooseFeatured')}</DialogTitle>
                                <DialogDescription>{t('featuredLimit')}</DialogDescription>
                            </DialogHeader>
                            <div className="max-h-72 overflow-y-auto divide-y divide-muted/50">
                                {unlocked.map((item) => {
                                    const Icon = achievementIcon(item.icon);
                                    const checked = selected.includes(item.key);
                                    return (
                                        <button
                                            key={item.key}
                                            type="button"
                                            onClick={() => toggle(item.key)}
                                            className={cn(
                                                'w-full flex items-center gap-3 py-2 text-left text-sm',
                                                checked && 'text-primary font-medium'
                                            )}
                                        >
                                            <span
                                                className={cn('w-4 h-4 rounded border flex items-center justify-center text-[10px]', checked && 'bg-primary text-primary-foreground')}
                                            >
                                                {checked ? '✓' : ''}
                                            </span>
                                            <Icon size={16} style={{ color: item.colour }} />
                                            <span className="truncate">{item.name}</span>
                                        </button>
                                    );
                                })}
                                {unlocked.length === 0 && (
                                    <p className="py-6 text-center text-sm text-muted-foreground italic">{t('noneUnlocked')}</p>
                                )}
                            </div>
                            <DialogFooter>
                                <Button type="button" variant="outline" onClick={() => setOpen(false)}>
                                    {t('cancel')}
                                </Button>
                                <Button type="button" onClick={save} disabled={saving}>
                                    {t('save')}
                                </Button>
                            </DialogFooter>
                        </DialogContent>
                    </Dialog>
                </>
            )}
        </div>
    );
}