'use client';

import { useCallback, useSyncExternalStore } from 'react';

const listeners = new Set<() => void>();
// Used when the browser refuses storage (private mode): lasts until the page is left.
const unsaved = new Map<string, boolean>();

function subscribe(fn: () => void) {
    listeners.add(fn);
    window.addEventListener('storage', fn); // another tab changed it
    return () => {
        listeners.delete(fn);
        window.removeEventListener('storage', fn);
    };
}

/** A yes or no that this browser remembers; `fallback` until it is chosen. */
export function useStoredFlag(key: string, fallback: boolean): [boolean, (on: boolean) => void] {
    const read = () => {
        try {
            const stored = localStorage.getItem(key);
            if (stored !== null) return stored === '1';
        } catch { /* no storage */ }
        return unsaved.get(key) ?? fallback;
    };
    const value = useSyncExternalStore(subscribe, read, () => fallback);
    const set = useCallback((on: boolean) => {
        unsaved.set(key, on);
        try { localStorage.setItem(key, on ? '1' : '0'); } catch { /* no storage */ }
        listeners.forEach(fn => fn());
    }, [key]);
    return [value, set];
}
