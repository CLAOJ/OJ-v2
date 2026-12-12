import { useSyncExternalStore } from 'react';

/** A phone or tablet: the main pointer is a finger and nothing can hover. */
export const TOUCH_QUERY = '(hover: none) and (pointer: coarse)';

/**
 * Whether `query` matches, kept current as it changes. null on the server and
 * during hydration, when the answer is not known yet.
 */
export function useMediaQuery(query: string): boolean | null {
    return useSyncExternalStore(
        (onChange) => {
            const mql = window.matchMedia(query);
            mql.addEventListener('change', onChange);
            return () => mql.removeEventListener('change', onChange);
        },
        () => window.matchMedia(query).matches,
        () => null
    );
}
