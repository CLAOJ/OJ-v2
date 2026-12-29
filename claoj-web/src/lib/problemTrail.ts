// The list a problem was opened from, so that solving it leads to the next one.
// Kept for the tab only; without storage there is simply no next problem.
const KEY = 'problemTrail';

export interface ProblemTrail {
    /** Back to the list, filters included. */
    href: string;
    /** Name of the exam; none for the problem list. */
    name?: string;
    items: { code: string; name: string; solved: boolean }[];
}

export function saveTrail(trail: Omit<ProblemTrail, 'href'>): void {
    try {
        const href = window.location.pathname + window.location.search;
        sessionStorage.setItem(KEY, JSON.stringify({ href, ...trail }));
    } catch { /* storage is off */ }
}

export function readTrail(): string | null {
    try {
        return sessionStorage.getItem(KEY);
    } catch {
        return null;
    }
}

/** What to do after solving `code`: null when it was not opened from a list. */
export function afterSolving(saved: string | null, code: string): { href: string; name?: string; next: { code: string; name: string } | null } | null {
    try {
        const trail = JSON.parse(saved ?? '') as ProblemTrail;
        const at = trail.items.findIndex(p => p.code === code);
        if (at < 0 || !/^\/(?!\/)/.test(trail.href)) return null;
        return { href: trail.href, name: trail.name, next: trail.items.slice(at + 1).find(p => !p.solved) ?? null };
    } catch {
        return null;
    }
}
