export type ListFilters = Record<string, string>;

/** Pure: page (>= 1) and the named, non-empty filters from a query string. */
export function readListParams(sp: URLSearchParams, keys: readonly string[]): { page: number; filters: ListFilters } {
    const page = Math.max(1, parseInt(sp.get('page') ?? '1', 10) || 1);
    const filters: ListFilters = {};
    for (const k of keys) {
        const v = sp.get(k);
        if (v) filters[k] = v;
    }
    return { page, filters };
}

/** Pure: query string for page + non-empty filters; page 1 is implied. */
export function buildListQuery(page: number, filters: ListFilters): string {
    const sp = new URLSearchParams();
    for (const [k, v] of Object.entries(filters)) if (v) sp.set(k, v);
    if (page > 1) sp.set('page', String(page));
    const s = sp.toString();
    return s ? `?${s}` : '';
}
