'use client';

import { usePathname } from '@/navigation';
import { useSeasonalEffects } from '@/hooks/useSeasonalEffects';
import type { Season } from '@/lib/season';

export const SEASON_IMAGES: Record<Season, string[]> = {
    noel: ['snowflake'],
    tet: ['mai', 'dao'], // v1's tet_new.js blossoms
};

// Nothing may drift over a statement, code, a contest or the admin tables.
const QUIET_PAGES = /^\/(problem|contest|submission|admin)(\/|$)/;

/** Falling snow or petals. Hidden for reduced motion (globals.css). */
export function SeasonalEffects({ season }: { season: Season }) {
    const { enabled } = useSeasonalEffects();
    const quiet = QUIET_PAGES.test(usePathname());
    if (!enabled || quiet) return null;
    const images = SEASON_IMAGES[season];

    return (
        <div className="season-fall print:hidden" aria-hidden="true">
            {/* Spread by index, not Math.random(), so a re-render moves nothing. */}
            {Array.from({ length: 24 }, (_, i) => {
                const size = 10 + ((i * 7) % 13);
                const duration = 12 + ((i * 5) % 11);
                return (
                    <img
                        key={i}
                        src={`/static/seasonal/${images[i % images.length]}.svg`}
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
