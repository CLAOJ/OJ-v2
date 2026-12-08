'use client';

import { useTranslations } from 'next-intl';
import type { AchievementItem } from '@/types';
import { achievementIcon } from './icons';
import { formatRarity, isRare, toRoman } from '@/lib/achievements';
import { cn } from '@/lib/utils';

function levelLabel(item: AchievementItem): string {
    if (item.levels.length === 0) return '';
    return toRoman(item.level || 1);
}

/** Badge grid. The owner sees every badge (locked ones greyed) with progress
 *  toward the next level; everyone else sees only the badges the user has,
 *  each with what its level takes. */
export function AchievementGrid({ items: all, hiddenRemaining, newKeys = [], isOwner = false }: { items: AchievementItem[]; hiddenRemaining: number; newKeys?: string[]; isOwner?: boolean }) {
    const t = useTranslations('achievements');
    const items = isOwner ? all : all.filter((item) => item.level > 0);

    return (
        <div className="space-y-4">
            {items.length === 0 ? (
                <p className="text-center text-muted-foreground italic py-12 border border-dashed rounded-md bg-muted/20">
                    {t('noneUnlocked')}
                </p>
            ) : (
                <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-3 gap-3">
                    {items.map((item) => {
                        const Icon = achievementIcon(item.icon);
                        const unlocked = item.level > 0;
                        const isNew = unlocked && newKeys.includes(item.key);
                        const next = item.next_threshold;
                        const progress = next && next > 0 ? Math.min(100, Math.round((item.value / next) * 100)) : 100;
                        const levelled = item.levels.length > 0;
                        const maxed = levelled && unlocked && next == null;
                        const rare = isRare(item.rarity);
                        const byLevel = item.rarity_by_level.length
                            ? item.rarity_by_level.map((pct, i) => `${toRoman(i + 1)} ${formatRarity(pct)} (${item.holders_by_level[i] ?? 0})`).join(' · ')
                            : undefined;
                        return (
                            <div
                                key={item.key}
                                title={byLevel}
                                className={cn(
                                    'flex gap-3 rounded-md border p-3 transition-colors',
                                    unlocked ? 'bg-card' : 'bg-muted/20 opacity-70',
                                    isNew && 'ring-2 ring-amber-500 ring-offset-1 ring-offset-background'
                                )}
                                style={unlocked ? { borderColor: item.colour } : undefined}
                            >
                                <div
                                    className={cn('shrink-0 w-12 h-12 rounded-md flex items-center justify-center border', !unlocked && 'grayscale')}
                                    style={{ color: unlocked ? item.colour : undefined, borderColor: unlocked ? item.colour : undefined }}
                                >
                                    <Icon size={26} />
                                </div>
                                <div className="min-w-0 flex-1 flex flex-col gap-1">
                                    <div className="flex items-center gap-2">
                                        <p className="text-sm font-semibold truncate">{item.name}</p>
                                        {item.levels.length > 0 && unlocked && (
                                            <span className="text-xs font-bold tabular-nums" style={{ color: item.colour }}>
                                                {levelLabel(item)}
                                            </span>
                                        )}
                                        {isNew && (
                                            <span className="rounded bg-amber-500 px-1.5 py-0.5 text-[10px] font-bold uppercase text-white">
                                                {t('new')}
                                            </span>
                                        )}
                                    </div>
                                    <p className="text-xs text-muted-foreground">{item.description}</p>
                                    {!isOwner && levelled && (
                                        <p className="text-[11px] text-muted-foreground tabular-nums">
                                            {t('levelNeeds', { level: toRoman(item.level || 1), n: item.levels[Math.max(item.level, 1) - 1] })}
                                        </p>
                                    )}
                                    {isOwner && (levelled || !unlocked) && (next != null || maxed) && (
                                        <div className="space-y-1">
                                            <div className="h-1.5 rounded-full bg-muted overflow-hidden">
                                                <div
                                                    className={cn('h-full rounded-full', !unlocked && 'bg-primary')}
                                                    style={{ width: `${progress}%`, backgroundColor: unlocked ? item.colour : undefined }}
                                                />
                                            </div>
                                            <p className="text-[11px] text-muted-foreground tabular-nums">
                                                {maxed ? t('maxed', { value: item.value }) : t('progress', { value: item.value, next: next ?? 0 })}
                                            </p>
                                        </div>
                                    )}
                                    {/* mt-auto: rarity sits on the card's bottom edge, so a row of
                                        cards with different text lengths still lines up. */}
                                    <p className={cn('mt-auto text-[11px] font-medium', rare ? 'text-amber-500' : 'text-muted-foreground')}>
                                        {t('rarity', { pct: formatRarity(item.rarity), n: item.holders })}
                                    </p>
                                </div>
                            </div>
                        );
                    })}
                </div>
            )}
            {isOwner && hiddenRemaining > 0 && (
                <p className="text-sm text-muted-foreground border border-dashed rounded-md bg-muted/20 px-3 py-2">
                    🔒 {t('hiddenRemaining', { n: hiddenRemaining })}
                </p>
            )}
        </div>
    );
}