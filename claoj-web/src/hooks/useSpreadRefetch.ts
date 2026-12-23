import { useCallback, useEffect, useRef } from 'react';

// The API shares one scoreboard for 2 s (rankingTTL in claoj/api/v2/contest_ranking.go):
// refetching sooner than this after an event could still read the old one.
export const REFETCH_MIN_MS = 2000;
export const REFETCH_SPREAD_MS = 3000;

/**
 * Turns a burst of live events into one refetch, at a random moment 2-5 s later,
 * so the viewers of a contest do not all hit the API at once.
 */
export function useSpreadRefetch(refetch: () => void): () => void {
    const latest = useRef(refetch);
    useEffect(() => { latest.current = refetch; });
    const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
    useEffect(() => () => { if (timer.current) clearTimeout(timer.current); }, []);
    const lastEvent = useRef(0);

    return useCallback(() => {
        const schedule = () => {
            timer.current = setTimeout(() => {
                timer.current = null;
                latest.current();
                // An event this recent may be missing from what we just read.
                if (Date.now() - lastEvent.current < REFETCH_MIN_MS) schedule();
            }, REFETCH_MIN_MS + Math.random() * REFETCH_SPREAD_MS);
        };
        lastEvent.current = Date.now();
        if (!timer.current) schedule();
    }, []);
}
