// Holiday themes. Colours live under `[data-season]` in globals.css, the days
// each one is shown on in claoj/api/v2/site_theme.go.
interface SeasonLook {
    /** `.site-nav` background, for the phone browser bar. */
    navColor: string;
    /** What drifts down the page: files in public/static/seasonal. */
    falling: string[];
    /** Rock the falling images instead of turning them over. */
    upright?: boolean;
    /** Decorations on the navbar logo. */
    logo: { image: string; className: string }[];
}

const look = (l: SeasonLook) => l;

export const SEASONS = {
    noel: look({
        navColor: '#0e3927',
        falling: ['snowflake'],
        logo: [{ image: 'santa-hat', className: '-left-2.5 -top-2.5 w-8 -rotate-12' }],
    }),
    tet: look({
        navColor: '#811313',
        falling: ['mai', 'dao'], // v1's tet_new.js blossoms
        logo: [
            { image: 'mai', className: '-left-2 -top-2 w-5' },
            { image: 'dao', className: '-top-2 left-2 w-3.5' },
            { image: 'dao', className: '-bottom-1.5 left-6 w-4' },
        ],
    }),
    // 14/2
    valentine: look({
        navColor: '#3f2118',
        falling: ['pink-heart', 'bonbon', 'choco-heart'],
        upright: true,
        logo: [
            { image: 'choco-heart', className: '-left-2.5 -top-2 w-6 -rotate-12' },
            { image: 'pink-heart', className: '-bottom-1.5 left-5 w-3.5 rotate-12' },
        ],
    }),
    // 8/3
    'women-day': look({
        navColor: '#472460',
        falling: ['mimosa', 'violet'],
        logo: [
            { image: 'mimosa', className: '-left-2.5 -top-2 w-6' },
            { image: 'violet', className: '-bottom-1.5 left-5 w-4' },
        ],
    }),
    // 30/4
    reunification: look({
        navColor: '#9d151a',
        falling: ['dove'],
        upright: true,
        logo: [{ image: 'mtgpmnvn-flag', className: '-left-3 -top-2 w-7' }],
    }),
    // 22/6
    birthday: look({
        navColor: '#144752',
        falling: ['confetti-pink', 'confetti-gold', 'confetti-teal'],
        logo: [{ image: 'party-hat', className: '-left-2 -top-3 w-6 -rotate-12' }],
    }),
    // 2/9
    independence: look({
        navColor: '#9f1814',
        falling: ['star'],
        upright: true,
        logo: [{ image: 'star', className: '-left-2.5 -top-2 w-6' }],
    }),
    // 20/10
    'vn-women-day': look({
        navColor: '#761e43',
        falling: ['lotus', 'petal'],
        upright: true,
        logo: [{ image: 'non-la', className: '-left-2.5 -top-2.5 w-8 -rotate-12' }],
    }),
    // 31/10
    halloween: look({
        navColor: '#211434',
        falling: ['bat', 'pumpkin'],
        upright: true,
        logo: [{ image: 'witch-hat', className: '-left-2.5 -top-2.5 w-8 -rotate-12' }],
    }),
    // 20/11
    'teacher-day': look({
        navColor: '#1b3c35',
        falling: ['paper-plane', 'sunflower'],
        upright: true,
        logo: [{ image: 'graduation-cap', className: '-left-3 -top-2.5 w-8 -rotate-12' }],
    }),
    // 24/11
    'culture-day': look({
        navColor: '#4b2e1b',
        falling: ['bronze-drum', 'lotus'],
        upright: true,
        logo: [{ image: 'bronze-drum', className: '-left-2.5 -top-2 w-6' }],
    }),
};

/** `.site-nav` without a theme. */
export const NORMAL_NAV_COLOR = '#263238';

/** localStorage: how much of the theme this visitor sees (useSeasonalEffects.ts). */
export const SEASON_VIEW_KEY = 'claoj:seasonal-effects';

// Runs in <head>, before anything is painted, so a visitor who chose the normal
// look sees no flash of the theme. The server cannot do it: nginx gives the same
// cached page to every guest.
export const SEASON_VIEW_SCRIPT =
    `try{if(localStorage.getItem('${SEASON_VIEW_KEY}')==='none')document.documentElement.removeAttribute('data-season')}catch(e){}`;

export type Season = keyof typeof SEASONS;

export const seasonImage = (name: string) => `/static/seasonal/${name}.svg`;

/** The theme from GET /site-theme; null = the normal look. */
export const toSeason = (theme: unknown): Season | null =>
    typeof theme === 'string' && Object.hasOwn(SEASONS, theme) ? (theme as Season) : null;
