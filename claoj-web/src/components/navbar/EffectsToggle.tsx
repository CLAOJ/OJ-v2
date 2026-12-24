'use client';

import { useTranslations } from 'next-intl';
import { Flower2, Snowflake } from 'lucide-react';
import { cn } from '@/lib/utils';
import { useSeasonalEffects } from '@/hooks/useSeasonalEffects';
import type { Season } from '@/lib/season';

interface EffectsToggleProps {
    season: Season;
    variant?: 'default' | 'mobile';
}

/** Turns the falling snow/petals on or off. Hidden for reduced motion, which already hides them. */
export default function EffectsToggle({ season, variant = 'default' }: EffectsToggleProps) {
    const t = useTranslations('Navbar');
    const { enabled, setEnabled } = useSeasonalEffects();
    const mobile = variant === 'mobile';
    const Icon = season === 'noel' ? Snowflake : Flower2;

    return (
        <button
            onClick={() => setEnabled(!enabled)}
            className={cn(
                'motion-reduce:hidden',
                mobile
                    ? 'flex items-center gap-2 p-3 rounded bg-muted text-sm font-bold'
                    : 'p-2 rounded-full hover:bg-accent/10 transition-colors text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary',
            )}
            aria-label={t('holidayEffects')}
            aria-pressed={enabled}
            title={enabled ? t('turnOffEffects') : t('turnOnEffects')}
        >
            <span className="relative block">
                <Icon size={18} className={cn(!enabled && 'opacity-50')} />
                {!enabled && <span className="absolute left-1/2 top-1/2 h-0.5 w-5 -translate-x-1/2 -translate-y-1/2 -rotate-45 rounded bg-current" />}
            </span>
            {mobile && <span>{t('effectsWithState', { state: enabled ? t('effectsOn') : t('effectsOff') })}</span>}
        </button>
    );
}
