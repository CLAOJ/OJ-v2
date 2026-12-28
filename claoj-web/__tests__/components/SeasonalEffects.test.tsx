import { existsSync, readFileSync } from 'node:fs';
import * as React from 'react';
import { renderToString } from 'react-dom/server';
import { fireEvent, render, screen } from '@testing-library/react';
import { beforeEach, describe, it, expect, jest } from '@jest/globals';
import { usePathname } from '@/navigation';
import { SeasonalEffects } from '@/components/providers/SeasonalEffects';
import EffectsToggle from '@/components/navbar/EffectsToggle';
import { NORMAL_NAV_COLOR, SEASONS, SEASON_VIEW_KEY, SEASON_VIEW_SCRIPT, seasonImage, toSeason } from '@/lib/season';

jest.mock('@/navigation', () => ({ usePathname: jest.fn() }));
jest.mock('next-intl', () => ({
    useTranslations: () => (key: string, args?: { state: string }) => (args ? `${key} ${args.state}` : key),
}));

const showsOn = (path: string) => {
    (usePathname as jest.MockedFunction<typeof usePathname>).mockReturnValue(path);
    return render(<SeasonalEffects season="tet" />).container.querySelector('.season-fall') !== null;
};

describe('SeasonalEffects', () => {
    it('stays off pages where people read statements or code', () => {
        for (const path of ['/problem/aplusb', '/problem/aplusb/submit', '/contest/abc', '/submission/1', '/admin']) {
            expect([path, showsOn(path)]).toEqual([path, false]);
        }
        for (const path of ['/', '/problems', '/contests', '/user/x']) {
            expect([path, showsOn(path)]).toEqual([path, true]);
        }
    });

    describe('the navbar button', () => {
        const root = document.documentElement;
        const setReducedMotion = (reduced: boolean) => {
            const normal = window.matchMedia;
            window.matchMedia = ((query: string) => ({ ...normal(query), matches: reduced })) as typeof window.matchMedia;
            return () => { window.matchMedia = normal; };
        };
        const state = () => [root.dataset.season, document.querySelector('.season-fall') !== null, localStorage.getItem(SEASON_VIEW_KEY)];

        beforeEach(() => {
            localStorage.clear();
            root.dataset.season = 'tet';
            document.head.innerHTML = '<meta name="theme-color" content="#811313">';
        });

        it('steps through the whole theme, nothing falling and the normal look, and remembers it', () => {
            expect(showsOn('/')).toBe(true);
            render(<EffectsToggle season="tet" />);
            const press = () => fireEvent.click(screen.getByRole('button'));
            const navColor = () => document.querySelector('meta')!.getAttribute('content');

            press();
            expect(state()).toEqual(['tet', false, 'still']);
            press();
            expect(state()).toEqual([undefined, false, 'none']);
            expect(navColor()).toBe(NORMAL_NAV_COLOR);
            press();
            expect(state()).toEqual(['tet', true, 'full']);
            expect(navColor()).toBe(SEASONS.tet.navColor);
        });

        it('keeps the choice of someone who had turned the falling pictures off', () => {
            localStorage.setItem(SEASON_VIEW_KEY, 'off');
            expect(showsOn('/')).toBe(false);
            expect(root.dataset.season).toBe('tet');
        });

        it('works in a browser that refuses to store the choice', () => {
            const refuse = jest.spyOn(Storage.prototype, 'setItem').mockImplementation(() => { throw new Error('full'); });
            localStorage.clear();
            render(<EffectsToggle season="tet" />);
            expect(showsOn('/')).toBe(true);
            fireEvent.click(screen.getByRole('button'));
            fireEvent.click(screen.getByRole('button'));
            expect(root.dataset.season).toBeUndefined();
            refuse.mockRestore();
            fireEvent.click(screen.getByRole('button'));
            expect(root.dataset.season).toBe('tet');
        });

        it('has two steps for reduced motion, where nothing falls anyway', () => {
            const restore = setReducedMotion(true);
            try {
                expect(showsOn('/')).toBe(false);
                render(<EffectsToggle season="tet" />);
                fireEvent.click(screen.getByRole('button'));
                expect(root.dataset.season).toBeUndefined();
                fireEvent.click(screen.getByRole('button'));
                expect(root.dataset.season).toBe('tet');
            } finally {
                restore();
            }
        });

        it('has two steps for a theme with nothing falling, and keeps an earlier choice until a click', () => {
            const showQuiet = () => {
                document.body.innerHTML = '';
                root.dataset.season = 'martyrs-day';
                (usePathname as jest.MockedFunction<typeof usePathname>).mockReturnValue('/');
                return render(<><SeasonalEffects season="martyrs-day" /><EffectsToggle season="martyrs-day" /></>);
            };
            const press = () => fireEvent.click(screen.getByRole('button'));

            showQuiet();
            expect(state()).toEqual(['martyrs-day', false, null]);
            press();
            expect(state()).toEqual([undefined, false, 'none']);
            press();
            expect(state()).toEqual(['martyrs-day', false, 'full']);

            for (const saved of ['still', 'none']) {
                localStorage.setItem(SEASON_VIEW_KEY, saved);
                showQuiet();
                expect(state()).toEqual([saved === 'none' ? undefined : 'martyrs-day', false, saved]);
            }
        });

        it('names the right next step before the choice is known', () => {
            const html = (season: 'martyrs-day' | 'mid-autumn') => renderToString(<EffectsToggle season={season} />);
            expect(html('martyrs-day')).toContain('title="holidayThemeNext holidayThemeViews.none"');
            expect(html('mid-autumn')).toContain('title="holidayThemeNext holidayThemeViews.still"');
        });

        it('takes the theme off before the first paint', () => {
            for (const [saved, season] of [[null, 'tet'], ['full', 'tet'], ['still', 'tet'], ['off', 'tet'], ['none', undefined]] as const) {
                localStorage.clear();
                if (saved) localStorage.setItem(SEASON_VIEW_KEY, saved);
                root.dataset.season = 'tet';
                new Function(SEASON_VIEW_SCRIPT)();
                expect([saved, root.dataset.season]).toEqual([saved, season]);
            }
        });
    });

    it('treats an unknown theme as the normal look', () => {
        expect(toSeason('noel')).toBe('noel');
        expect(toSeason('default')).toBeNull();
        expect(toSeason(undefined)).toBeNull();
    });
});

describe('SEASONS', () => {
    const css = readFileSync('src/app/[locale]/globals.css', 'utf8');

    it.each(Object.entries(SEASONS))('%s has its colours and pictures', (key, look) => {
        expect(toSeason(key)).toBe(key);
        for (const name of [...look.falling, ...look.logo.map(l => l.image)]) {
            expect([name, existsSync(`public${seasonImage(name)}`)]).toEqual([name, true]);
        }
        // The phone browser bar must match the navbar in globals.css.
        const nav = css.match(new RegExp(`\\[data-season='${key}'\\] \\{[^}]*--nav: ([^;]+);[^}]*--nav-trim: `));
        const [h, s, l] = nav![1].split(' ').map(parseFloat);
        const channel = (n: number) => {
            const k = (n + h / 30) % 12;
            const a = (s / 100) * Math.min(l / 100, 1 - l / 100);
            return Math.round(255 * (l / 100 - a * Math.max(-1, Math.min(k - 3, 9 - k, 1))));
        };
        const hex = [1, 3, 5].map(i => parseInt(look.navColor.slice(i, i + 2), 16));
        [0, 8, 4].forEach((n, i) => expect(Math.abs(channel(n) - hex[i])).toBeLessThanOrEqual(1));
    });

    // The tokens an element with these selectors gets, var() resolved.
    const tokens = (...selectors: string[]) => {
        const all: Record<string, string> = {};
        for (const selector of selectors) {
            for (const block of plain.split(`\n  ${selector} {`).slice(1)) {
                for (const [, name, value] of block.split('}')[0].matchAll(/--([\w-]+):\s*([^;]+);/g)) all[name] = value;
            }
        }
        const read = (name: string): string => all[name].replace(/var\(--([\w-]+)\)/g, (_, n) => read(n));
        return read;
    };
    const luminance = (color: string) => {
        const [h, s, l] = color.split(' ').map(parseFloat);
        return [0, 8, 4].reduce((sum, n, i) => {
            const k = (n + h / 30) % 12;
            const c = l / 100 - (s / 100) * Math.min(l / 100, 1 - l / 100) * Math.max(-1, Math.min(k - 3, 9 - k, 1));
            return sum + [0.2126, 0.7152, 0.0722][i] * (c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
        }, 0);
    };
    const plain = css.replace(/\/\*[^]*?\*\//g, '');

    it.each(Object.keys(SEASONS))('%s keeps text readable in light and dark', (key) => {
        const own = `[data-season='${key}']`;
        const dark = [':root', '[data-season]', own];
        const looks = {
            dark: tokens(...dark),
            light: tokens(':root', '.light', '[data-season]', own, '.light[data-season]', `.light${own}`),
            navbar: tokens(...dark, '[data-season] .site-nav'),
        };
        const low: string[] = [];
        for (const [look, read] of Object.entries(looks)) {
            const on = look === 'navbar' ? ['card', 'muted'] : ['background', 'card', 'muted', 'secondary'];
            const pairs = ['foreground', 'muted-foreground', 'primary', 'accent'].flatMap(text => on.map(back => [text, back]));
            // The dark error red is not the themes' own: it is low on the normal look too.
            if (look === 'light') pairs.push(...on.map(back => ['destructive', back]));
            for (const [text, back] of [...pairs, ['primary-foreground', 'primary'], ['accent-foreground', 'accent']]) {
                const [a, b] = [luminance(read(text)), luminance(read(back))];
                const contrast = (Math.max(a, b) + 0.05) / (Math.min(a, b) + 0.05);
                if (contrast < 4.5) low.push(`${look}: ${text} on ${back} ${contrast.toFixed(2)}`);
            }
        }
        expect(low).toEqual([]);
    });
});
