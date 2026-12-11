import { useCallback, useSyncExternalStore } from 'react';

/**
 * Live result of a CSS media query. False on the server and during hydration;
 * the real value lands in the same commit, so the layout does not flash.
 */
export function useMediaQuery(query: string): boolean {
    const subscribe = useCallback((onChange: () => void) => {
        const mql = window.matchMedia(query);
        mql.addEventListener('change', onChange);
        return () => mql.removeEventListener('change', onChange);
    }, [query]);
    const getSnapshot = useCallback(() => window.matchMedia(query).matches, [query]);
    return useSyncExternalStore(subscribe, getSnapshot, () => false);
}
