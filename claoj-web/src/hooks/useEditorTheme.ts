'use client';

import { useCallback, useSyncExternalStore } from 'react';
import { useTheme } from 'next-themes';
import { EDITOR_PALETTES, knownEditorTheme } from '@/lib/editorThemes';

// The code editor theme, kept in this browser only: nothing is saved to the
// account. An Ace theme key, or "auto" (follow the site theme) when unset.

const KEY = 'claoj:editor-theme';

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

function read(): string | null {
    try {
        return localStorage.getItem(KEY) ?? unsaved;
    } catch {
        return unsaved;
    }
}

export function useEditorTheme() {
    const { resolvedTheme } = useTheme();
    const theme = knownEditorTheme(useSyncExternalStore(subscribe, read, () => null));
    // The site is dark unless it has resolved to light (dark is the default).
    const dark = theme === 'auto' ? resolvedTheme !== 'light' : EDITOR_PALETTES[theme].dark;

    // Every editor on the page, and the settings page, switch at once.
    const setTheme = useCallback((next: string) => {
        unsaved = next;
        try {
            localStorage.setItem(KEY, next);
        } catch {
            // Kept in `unsaved` instead.
        }
        listeners.forEach(fn => fn());
    }, []);

    return { theme, dark, setTheme };
}
