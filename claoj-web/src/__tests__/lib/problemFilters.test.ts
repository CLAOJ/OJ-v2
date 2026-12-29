import { buildProblemListParams, defaultProblemListParams, DEFAULT_PROBLEM_PAGE_SIZE } from '@/lib/problemFilters';
import { filtersFromAddress, filtersToAddress } from '@/lib/problemFilters';

// ProblemsPageContent only uses the server-rendered list when its initial
// filter state serialises to exactly defaultProblemListParams(); if they drift
// the SSR data is silently ignored and the page is slow again.
test('client initial filter state matches the server-rendered default view', () => {
    const clientInitial = buildProblemListParams({
        search: '', status: '', group: '', types: [], hasEditorial: false,
        pointsMin: 0, pointsMax: null, sort: 'date', order: 'desc',
        page: 1, pageSize: DEFAULT_PROBLEM_PAGE_SIZE,
    });
    expect(clientInitial.toString()).toBe(defaultProblemListParams().toString());
    expect(defaultProblemListParams().toString()).toBe('points_min=0&sort=date&order=desc&page=1&page_size=50');
});

describe('the address of the problems page', () => {
    const read = (query: string) => filtersFromAddress(new URLSearchParams(query));

    it('is plain for the default view, and survives a round trip', () => {
        expect(filtersToAddress(read(''))).toBe('');
        const query = 'search=t%E1%BB%95ng&status=unsolved&group=2&type=1%2C5&has_editorial=1&points_max=40&sort=name&order=asc&page=3&page_size=20';
        expect(filtersToAddress(read(query))).toBe(query);
    });

    it('follows the link of the profile, and ignores nonsense', () => {
        expect(read('type=4&sort=solved')).toMatchObject({ types: [4], sort: 'solved', order: 'asc' });
        expect(filtersToAddress(read('status=x&group=-1&type=a,0&points_max=abc&sort=drop&order=asc&page=-2&page_size=7'))).toBe('');
    });
});
