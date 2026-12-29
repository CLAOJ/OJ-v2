'use client';

import { useLocale, useTranslations } from 'next-intl';
import { ArrowDown, ArrowUp, Minus } from 'lucide-react';
import { change, type Trend, type Trends } from '@/lib/overview';
import { cn } from '@/lib/utils';

export const PERIODS = [7, 30] as const;

/** Submissions and active people against the period before. */
export function TrendTiles({ trends, days, onDays, busy }: { trends: Trends; days: number; onDays: (days: number) => void; busy?: boolean }) {
    const t = useTranslations('Overview');
    return (
        <section aria-labelledby="trends" className="space-y-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <h2 id="trends" className="font-semibold">{t('trends')}</h2>
                <div role="group" aria-label={t('period')} className="flex gap-1 rounded-md bg-muted p-1">
                    {PERIODS.map(d => (
                        <button key={d} type="button" aria-pressed={d === days} onClick={() => onDays(d)}
                            className={cn('min-h-10 rounded px-3 text-sm sm:min-h-8', d === days ? 'bg-background font-medium shadow-sm' : 'text-muted-foreground hover:text-foreground')}>
                            {t('days', { count: d })}
                        </button>
                    ))}
                </div>
            </div>
            <dl className={cn('grid grid-cols-2 divide-x rounded-md border bg-card transition-opacity', busy && 'opacity-60')} aria-busy={busy}>
                <Tile label={t('submissions')} trend={trends.submissions} days={trends.days} />
                <Tile label={t('active')} trend={trends.active} days={trends.days} hint={t('activeHint')} />
            </dl>
        </section>
    );
}

function Tile({ label, trend, days, hint }: { label: string; trend: Trend; days: number; hint?: string }) {
    const t = useTranslations('Overview');
    const locale = useLocale();
    const percent = change(trend);
    const direction = percent === null || trend.now > trend.before ? 'up' : trend.now < trend.before ? 'down' : 'same';
    const Icon = { up: ArrowUp, down: ArrowDown, same: Minus }[direction];
    return (
        <div className="px-4 py-3">
            <dt className="text-xs text-muted-foreground" title={hint}>{label}</dt>
            <dd className="mt-0.5 flex flex-wrap items-baseline gap-x-3">
                <span className="text-2xl font-semibold tabular-nums">{trend.now.toLocaleString(locale)}</span>
                <span className={cn('inline-flex items-center gap-1 text-sm', direction === 'up' && 'text-success', direction === 'down' && 'text-destructive', direction === 'same' && 'text-muted-foreground')}>
                    <Icon size={14} aria-hidden />
                    {percent === null ? t('new') : t(direction, { percent: Math.abs(percent) })}
                </span>
                <span className="basis-full text-xs text-muted-foreground">{t('before', { count: trend.before.toLocaleString(locale), days })}</span>
            </dd>
        </div>
    );
}
