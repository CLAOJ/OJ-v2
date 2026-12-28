'use client';

import { useTheme } from 'next-themes';
import { useTranslations } from 'next-intl';
import Logo from '@/components/navbar/Logo';
import { SEASON_IMAGES } from '@/components/providers/SeasonalEffects';
import type { Season } from '@/lib/season';

/**
 * The site as it looks in one theme, painted from the site's own tokens so the
 * colours are that theme's whatever theme the site itself shows.
 *
 * `data-season` on the box sets the body tokens (`[data-season='x']`, and the
 * `.light` block when the site is in light mode). The bar needs it too: with Tet
 * on `<html>`, `[data-season='noel'] .site-nav` would also match a bar inside a
 * Noel box, and the later Tet rule would win, so the bar carries its own season
 * and globals.css reaches it with a stronger selector.
 */
export function ThemePreview({ season }: { season: Season }) {
    const t = useTranslations('Admin.siteTheme');
    const { resolvedTheme } = useTheme();

    return (
        <div
            data-season={season}
            aria-hidden="true"
            className={`overflow-hidden rounded-lg border ${resolvedTheme === 'light' ? 'light' : ''}`}
        >
            <div className="site-nav relative bg-card p-3" data-season={season}>
                <Logo season={season} />
            </div>
            <div className="flex items-center justify-between gap-3 bg-background p-3">
                <div className="space-y-2">
                    <span className="inline-block rounded-md bg-primary px-2 py-1 text-xs font-medium text-primary-foreground">
                        {t('previewButton')}
                    </span>
                    <span className="block text-xs font-semibold text-accent">{t('previewAccent')}</span>
                </div>
                <div className="flex items-end gap-1">
                    {SEASON_IMAGES[season].map((name) => (
                        <img key={name} src={`/static/seasonal/${name}.svg`} alt="" className="h-8 w-8" />
                    ))}
                </div>
            </div>
        </div>
    );
}
