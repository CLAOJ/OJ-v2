'use client';

import { useCallback, useMemo } from 'react';
import { usePathname, useSearchParams } from 'next/navigation';
import { buildListQuery, readListParams, type ListFilters } from '@/lib/listQuery';

export { buildListQuery, readListParams, type ListFilters };

/**
 * List page + filters kept in the URL so a filtered view is linkable and
 * survives reload. Changing a filter resets to page 1. Pass a module-level
 * constant for `keys`.
 */
export function useListParams(keys: readonly string[]) {
    const pathname = usePathname();
    const searchParams = useSearchParams();
    const { page, filters } = useMemo(
        () => readListParams(new URLSearchParams(searchParams.toString()), keys),
        [searchParams, keys]
    );

    // history.replaceState, not router.replace: Next syncs useSearchParams
    // without a server (RSC) round trip, so typing in a search box no longer
    // fires one request per keystroke (rate-limited with 429). Data comes from
    // react-query in the callers, not from the server component.
    const go = useCallback(
        (p: number, f: ListFilters) => window.history.replaceState(null, '', pathname + buildListQuery(p, f)),
        [pathname]
    );
    const setFilters = useCallback((patch: ListFilters) => go(1, { ...filters, ...patch }), [go, filters]);
    const setPage = useCallback((p: number) => go(p, filters), [go, filters]);
    const reset = useCallback(() => go(1, {}), [go]);

    return { page, filters, setFilters, setPage, reset };
}
