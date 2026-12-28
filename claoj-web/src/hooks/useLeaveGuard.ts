import { useEffect } from 'react';

/** Asks before a form with unsaved changes is left, by a link or by closing the page. */
export function useLeaveGuard(dirty: boolean, message: string) {
    useEffect(() => {
        if (!dirty) return;
        const warn = (e: BeforeUnloadEvent) => e.preventDefault();
        // beforeunload misses in-app navigation. window.confirm, not useConfirm: the
        // answer is needed before the click goes on.
        const guard = (e: MouseEvent) => {
            if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
            const a = (e.target as Element).closest?.('a[href]') as HTMLAnchorElement | null;
            if (!a || (a.target && a.target !== '_self') || a.hasAttribute('download')) return;
            const here = window.location;
            // Another origin unloads the page, which beforeunload already covers.
            if (a.origin !== here.origin) return;
            if (a.hash && a.pathname === here.pathname && a.search === here.search) return;
            if (window.confirm(message)) return;
            e.preventDefault();
            e.stopPropagation();
        };
        window.addEventListener('beforeunload', warn);
        document.addEventListener('click', guard, true);
        return () => {
            window.removeEventListener('beforeunload', warn);
            document.removeEventListener('click', guard, true);
        };
    }, [dirty, message]);
}
