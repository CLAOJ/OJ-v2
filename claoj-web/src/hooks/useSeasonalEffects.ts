'use client';

import { useSyncExternalStore } from 'react';
import { useMediaQuery } from '@/hooks/useMediaQuery';
import { SEASONS, SEASON_VIEW_KEY, type Season } from '@/lib/season';

/** How much of the holiday theme a visitor sees: all of it, all but the falling pictures, or the normal look. */
export type SeasonView = 'full' | 'still' | 'none';

// Kept in this browser only. Full when unset.

const listeners = new Set<() => void>();
// Used when the browser refuses storage (private mode): lasts until the page is left.
let unsaved: SeasonView | null = null;

function subscribe(fn: () => void) {
    listeners.add(fn);
    // Another tab changed it.
    window.addEventListener('storage', fn);
    return () => {
        listeners.delete(fn);
        window.removeEventListener('storage', fn);
    };
}

function read(): SeasonView {
    if (unsaved) return unsaved;
    let saved: string | null = null;
    try {
        saved = localStorage.getItem(SEASON_VIEW_KEY);
    } catch {
        // Nothing chosen yet.
    }
    if (saved === 'none') return 'none';
    // 'off' was saved when the button only stopped the falling pictures.
    return saved === 'still' || saved === 'off' ? 'still' : 'full';
}

function setView(view: SeasonView) {
    try {
        localStorage.setItem(SEASON_VIEW_KEY, view);
        unsaved = null;
    } catch {
        unsaved = view;
    }
    listeners.forEach(fn => fn());
}

export function useSeasonalEffects(season: Season) {
    // Not known on the server and during hydration. Nothing falls until then, so a
    // visitor who turned the pictures off never sees them flash.
    const known = useSyncExternalStore<SeasonView | null>(subscribe, read, () => null);
    const saved = known ?? 'still';
    // Nothing falls for reduced motion (globals.css) or in some themes, so there are only two steps.
    const reducedMotion = useMediaQuery('(prefers-reduced-motion: reduce)');
    const reduced = reducedMotion || SEASONS[season].falling.length === 0;
    const view: SeasonView = reduced && saved === 'full' ? 'still' : saved;
    const next: SeasonView = view === 'full' ? 'still' : view === 'still' ? 'none' : 'full';
    return { ready: known !== null, view, next: reduced && next === 'full' ? 'still' as const : next, cycle: () => setView(next) };
}
