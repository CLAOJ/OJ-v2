export interface ProblemListQuery {
    search?: string;
    /** 'solved' | 'unsolved' | '' (any). */
    status?: string;
    /** Problem group id; '' for any. */
    group?: string;
    /** Problem type ids; a problem matches any of them. */
    types?: number[];
    /** true = only problems with a public editorial, false = only without. */
    hasEditorial?: boolean;
    pointsMin?: number;
    /** null/undefined = no upper bound. */
    pointsMax?: number | null;
    sort?: string;
    order?: 'asc' | 'desc';
    page?: number;
    pageSize?: number;
}

/**
 * Builds the query string for GET /problems. Empty filters are omitted so the
 * API's own defaults apply; `has_editorial` is only sent when the box is
 * ticked (the API treats "0" as "must have none", not as "any").
 */
export function buildProblemListParams(q: ProblemListQuery): URLSearchParams {
    const params = new URLSearchParams();
    if (q.search) params.set('search', q.search);
    if (q.status) params.set('status', q.status);
    if (q.group) params.set('group', q.group);
    if (q.types && q.types.length > 0) params.set('type', q.types.join(','));
    if (q.hasEditorial) params.set('has_editorial', '1');
    if (q.pointsMin !== undefined) params.set('points_min', String(q.pointsMin));
    if (q.pointsMax !== undefined && q.pointsMax !== null) params.set('points_max', String(q.pointsMax));
    if (q.sort) params.set('sort', q.sort);
    if (q.order) params.set('order', q.order);
    if (q.page !== undefined) params.set('page', String(q.page));
    if (q.pageSize !== undefined) params.set('page_size', String(q.pageSize));
    return params;
}

/** The problems page's first view; the server renders this list into the HTML. */
export const DEFAULT_PROBLEM_PAGE_SIZE = 50;
export const TRENDING_LIMIT = 5;

export function defaultProblemListParams(): URLSearchParams {
    return buildProblemListParams({ pointsMin: 0, sort: 'date', order: 'desc', page: 1, pageSize: DEFAULT_PROBLEM_PAGE_SIZE });
}

/** Adds a problem type to the filter list, ignoring duplicates. */
export function addProblemType(ids: number[], id: number): number[] {
    return ids.includes(id) ? ids : [...ids, id];
}

/** Removes a problem type from the filter list. */
export function removeProblemType(ids: number[], id: number): number[] {
    return ids.filter(x => x !== id);
}

/** Slider ceiling: at it no upper bound is sent, so problems worth more still show. */
export const POINTS_MAX = 100;
export const PROBLEM_PAGE_SIZES = [10, 20, 50];
const SORTS = ['date', 'name', 'points', 'ac_rate', 'user_count', 'solved'];

/** What the reader chose on the problems page. */
export interface ProblemFilters {
    search: string;
    status: string;
    group: string;
    types: number[];
    hasEditorial: boolean;
    pointsMax: number;
    sort: string;
    order: 'asc' | 'desc';
    page: number;
    pageSize: number;
}

const positive = (value: string | null) => {
    const n = Number(value);
    return Number.isInteger(n) && n > 0 ? n : 0;
};

/** Reads /problems?…; anything unknown falls back to the default. The profile links to ?type=ID&sort=solved. */
export function filtersFromAddress(params: { get(name: string): string | null }): ProblemFilters {
    const sort = params.get('sort') ?? '';
    const known = SORTS.includes(sort);
    const status = params.get('status') ?? '';
    const points = params.get('points_max');
    const pageSize = positive(params.get('page_size'));
    return {
        search: params.get('search') ?? '',
        status: ['solved', 'unsolved'].includes(status) ? status : 'all',
        group: String(positive(params.get('group')) || ''),
        types: (params.get('type') ?? '').split(',').map(positive).filter(Boolean),
        hasEditorial: params.get('has_editorial') === '1',
        pointsMax: points !== null && /^\d+$/.test(points) ? Math.min(Number(points), POINTS_MAX) : POINTS_MAX,
        sort: known ? sort : 'date',
        order: known && params.get('order') !== 'desc' ? 'asc' : 'desc',
        page: positive(params.get('page')) || 1,
        pageSize: PROBLEM_PAGE_SIZES.includes(pageSize) ? pageSize : DEFAULT_PROBLEM_PAGE_SIZE,
    };
}

/** The other way round. Defaults are left out, so the plain list keeps the plain address. */
export function filtersToAddress(f: ProblemFilters): string {
    const byDefault = f.sort === 'date' && f.order === 'desc';
    return buildProblemListParams({
        search: f.search,
        status: f.status === 'all' ? '' : f.status,
        group: f.group,
        types: f.types,
        hasEditorial: f.hasEditorial,
        pointsMax: f.pointsMax >= POINTS_MAX ? null : f.pointsMax,
        sort: byDefault ? undefined : f.sort,
        order: byDefault ? undefined : f.order,
        page: f.page > 1 ? f.page : undefined,
        pageSize: f.pageSize === DEFAULT_PROBLEM_PAGE_SIZE ? undefined : f.pageSize,
    }).toString();
}
