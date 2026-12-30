import { useEffect, useRef } from 'react';
import { usePathname } from '@/navigation';
import { useAuth } from '@/components/providers/AuthProvider';
import { PERMISSION_REFUSED } from '@/lib/api';

/** Below a minute, so that the menu is right within one. */
const EVERY_MS = 45_000;
/** A page with several refused requests asks once. */
const AFTER_REFUSAL_MS = 5_000;

/**
 * Keeps the rights of the signed-in person fresh while the admin area is open:
 * on another page, back in the tab, after a refusal and every 45 seconds.
 */
export function useFreshAccess() {
    const { recheck, loading } = useAuth();
    const pathname = usePathname();

    // On a full load the provider is asking already.
    const asked = useRef(loading ? pathname : null);
    useEffect(() => {
        if (asked.current !== pathname) void recheck();
        asked.current = null;
    }, [recheck, pathname]);

    useEffect(() => {
        let refusedAt = -Infinity;
        const whenVisible = () => { if (document.visibilityState === 'visible') void recheck(); };
        const onRefused = () => {
            if (Date.now() - refusedAt < AFTER_REFUSAL_MS) return;
            refusedAt = Date.now();
            void recheck();
        };
        const timer = setInterval(whenVisible, EVERY_MS);
        document.addEventListener('visibilitychange', whenVisible);
        window.addEventListener('focus', whenVisible);
        window.addEventListener(PERMISSION_REFUSED, onRefused);
        return () => {
            clearInterval(timer);
            document.removeEventListener('visibilitychange', whenVisible);
            window.removeEventListener('focus', whenVisible);
            window.removeEventListener(PERMISSION_REFUSED, onRefused);
        };
    }, [recheck]);
}
