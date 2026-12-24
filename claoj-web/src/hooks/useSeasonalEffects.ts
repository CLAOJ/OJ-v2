'use client';

import { useSyncExternalStore } from 'react';

// Falling snow/petals on or off, kept in this browser only. On when unset.

const KEY = 'claoj:seasonal-effects';

const listeners = new Set<() => void>();
// Used when the browser refuses storage (private mode): lasts until the page is left.
let unsaved: string | null = null;

function subscribe(fn: () => void) {
    listeners.add(fn);
    // Another tab changed it.
    window.addEventListener('storage', fn);
    return () => {
        listeners.delete(fn);
        window.removeEventListener('storage', fn);
    };
}

function read(): boolean {
    try {
        return (localStorage.getItem(KEY) ?? unsaved) !== 'off';
    } catch {
        return unsaved !== 'off';
    }
}

function setEnabled(on: boolean) {
    unsaved = on ? 'on' : 'off';
    try {
        localStorage.setItem(KEY, unsaved);
    } catch {
        // Kept in `unsaved` instead.
    }
    listeners.forEach(fn => fn());
}

export function useSeasonalEffects() {
    // Off on the server, so a visitor who turned it off never sees it flash.
    const enabled = useSyncExternalStore(subscribe, read, () => false);
    return { enabled, setEnabled };
}
