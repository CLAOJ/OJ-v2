'use client';

import { useTranslations } from 'next-intl';
import { Flower2, Palette, Snowflake, Sparkles } from 'lucide-react';
import { cn } from '@/lib/utils';
import { useSeasonalEffects } from '@/hooks/useSeasonalEffects';
import { SEASONS, type Season } from '@/lib/season';

interface EffectsToggleProps {
    season: Season;
    variant?: 'default' | 'mobile';
}

/** Steps through the whole holiday theme, the theme with nothing falling, and the normal look. */
export default function EffectsToggle({ season, variant = 'default' }: EffectsToggleProps) {
    const t = useTranslations('Navbar');
    const { ready, view: known, next, cycle } = useSeasonalEffects(season);
    const falls = SEASONS[season].falling.length > 0;
    const view = ready ? known : falls ? 'full' : 'still'; // what most visitors have
    const mobile = variant === 'mobile';
    const Icon = view === 'still' ? Palette : season === 'noel' ? Snowflake : season === 'tet' ? Flower2 : Sparkles;
    const label = t('holidayTheme', { state: t(`holidayThemeViews.${view}`) });
    const nextLabel = t('holidayThemeNext', { state: t(`holidayThemeViews.${ready ? next : falls ? 'still' : 'none'}`) });

    return (
        <button
            onClick={cycle}
            className={
                mobile
                    ? 'flex items-center gap-2 p-3 rounded bg-muted text-sm font-bold'
                    : 'p-2 rounded-full hover:bg-accent/10 transition-colors text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary'
            }
            aria-label={label}
            title={nextLabel}
        >
            <span className="relative block">
                <Icon size={18} className={cn(view === 'none' && 'opacity-50')} />
                {view === 'none' && <span className="absolute left-1/2 top-1/2 h-0.5 w-5 -translate-x-1/2 -translate-y-1/2 -rotate-45 rounded bg-current" />}
            </span>
            {mobile && (
                <span className="text-left">
                    <span className="block">{label}</span>
                    <span className="block font-normal text-muted-foreground">{nextLabel}</span>
                </span>
            )}
        </button>
    );
}
