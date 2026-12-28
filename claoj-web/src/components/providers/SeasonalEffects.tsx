'use client';

import { useLayoutEffect } from 'react';
import { usePathname } from '@/navigation';
import { useSeasonalEffects } from '@/hooks/useSeasonalEffects';
import { cn } from '@/lib/utils';
import { NORMAL_NAV_COLOR, SEASONS, seasonImage, type Season } from '@/lib/season';

// Nothing may drift over a statement, code, a contest or the admin tables.
const QUIET_PAGES = /^\/(problem|contest|submission|admin)(\/|$)/;

/**
 * Falling snow, petals and so on, hidden for reduced motion (globals.css). Also
 * takes the theme's colours off the page for a visitor who chose the normal look.
 */
export function SeasonalEffects({ season }: { season: Season }) {
    const { ready, view } = useSeasonalEffects(season);
    const pathname = usePathname();
    const themed = view !== 'none';

    // The path is a dependency because a new page can bring its own <meta>.
    useLayoutEffect(() => {
        if (!ready) return; // the script in <head> has done it
        const root = document.documentElement;
        if (themed) root.dataset.season = season;
        else delete root.dataset.season;
        document.querySelector('meta[name="theme-color"]')
            ?.setAttribute('content', themed ? SEASONS[season].navColor : NORMAL_NAV_COLOR);
    }, [ready, season, themed, pathname]);

    if (view !== 'full' || QUIET_PAGES.test(pathname)) return null;
    const { falling, upright } = SEASONS[season];

    return (
        <div className={cn('season-fall print:hidden', upright && 'season-sway')} aria-hidden="true">
            {/* Spread by index, not Math.random(), so a re-render moves nothing. */}
            {Array.from({ length: 24 }, (_, i) => {
                const size = 10 + ((i * 7) % 13);
                const duration = 12 + ((i * 5) % 11);
                return (
                    <img
                        key={i}
                        src={seasonImage(falling[i % falling.length])}
                        alt=""
                        width={size}
                        height={size}
                        style={{
                            left: `${(i * 37 + 3) % 100}%`,
                            animationDuration: `${duration}s`,
                            animationDelay: `-${(i * 11) % duration}s`,
                        }}
                    />
                );
            })}
        </div>
    );
}
