import { useCallback, useSyncExternalStore } from 'react';

/**
 * Live result of a CSS media query. `assumeMatches` is what the server render
 * and the hydration render report, while the browser has not answered yet; the
 * real value lands in the same commit that follows hydration, so a caller that
 * must not move between the two can answer as wide until it knows otherwise.
 */
export function useMediaQuery(query: string, assumeMatches = false): boolean {
    const subscribe = useCallback((onChange: () => void) => {
        const mql = window.matchMedia(query);
        mql.addEventListener('change', onChange);
        return () => mql.removeEventListener('change', onChange);
    }, [query]);
    const getSnapshot = useCallback(() => window.matchMedia(query).matches, [query]);
    return useSyncExternalStore(subscribe, getSnapshot, () => assumeMatches);
}
