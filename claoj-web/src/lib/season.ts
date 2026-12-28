// Holiday themes. Colours live under `[data-season]` in globals.css.
export const SEASONS = ['noel', 'tet'] as const;
export type Season = (typeof SEASONS)[number];

/** The theme from GET /site-theme; null = the normal look. */
export const toSeason = (theme: unknown): Season | null =>
    theme === 'noel' || theme === 'tet' ? theme : null;

/** `.site-nav` --card of each theme, for the phone browser bar. */
export const SEASON_NAV_COLOR: Record<Season, string> = { noel: '#0e3927', tet: '#811313' };
