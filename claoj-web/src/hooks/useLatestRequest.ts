'use client';

import { useCallback, useRef } from 'react';

/**
 * Guards list fetches against out-of-order responses.
 *
 * ```ts
 * const beginRequest = useLatestRequest();
 * const load = async () => {
 *     const isLatest = beginRequest();
 *     const res = await api.list(page, pageSize, filter);
 *     if (!isLatest()) return; // a newer filter/page already answered
 *     setRows(res.data);
 * };
 * ```
 *
 * Every call to the returned function starts a new generation and returns a
 * predicate that is true only while that generation is still the newest.
 */
export function useLatestRequest() {
    const latest = useRef(0);
    return useCallback(() => {
        latest.current += 1;
        const generation = latest.current;
        return () => generation === latest.current;
    }, []);
}
