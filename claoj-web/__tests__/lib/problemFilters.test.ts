import {
    buildProblemListParams,
    addProblemType,
    removeProblemType,
    countActiveProblemFilters,
    shouldOpenFilterPanel,
    POINTS_MAX,
    type ProblemFilterState,
} from '@/lib/problemFilters';

describe('buildProblemListParams', () => {
    it('omits empty filters and keeps paging and sorting', () => {
        const params = buildProblemListParams({
            search: '',
            status: '',
            group: '',
            types: [],
            hasEditorial: false,
            sort: 'code',
            order: 'asc',
            page: 2,
            pageSize: 20,
        });
        expect(params.toString()).toBe('sort=code&order=asc&page=2&page_size=20');
    });

    it('joins type ids and sends the editorial flag as 1', () => {
        const params = buildProblemListParams({
            group: '7',
            types: [3, 5],
            hasEditorial: true,
        });
        expect(params.get('group')).toBe('7');
        expect(params.get('type')).toBe('3,5');
        expect(params.get('has_editorial')).toBe('1');
    });

    it('sends numeric point bounds only when present', () => {
        expect(buildProblemListParams({ pointsMin: 0 }).get('points_min')).toBe('0');
        expect(buildProblemListParams({ pointsMax: null }).has('points_max')).toBe(false);
        expect(buildProblemListParams({ pointsMax: 40 }).get('points_max')).toBe('40');
    });
});

describe('problem type tags', () => {
    it('adds without duplicating and removes by id', () => {
        expect(addProblemType([], 3)).toEqual([3]);
        expect(addProblemType([3], 3)).toEqual([3]);
        expect(addProblemType([3], 5)).toEqual([3, 5]);
        expect(removeProblemType([3, 5], 3)).toEqual([5]);
        expect(removeProblemType([3], 9)).toEqual([3]);
    });
});

const defaultFilters: ProblemFilterState = {
    search: '',
    status: 'all',
    group: '',
    types: [],
    hasEditorial: false,
    pointsMin: 0,
    pointsMax: POINTS_MAX,
};

describe('countActiveProblemFilters', () => {
    it('counts nothing on the default view', () => {
        expect(countActiveProblemFilters(defaultFilters)).toBe(0);
        // Whitespace is not a search term.
        expect(countActiveProblemFilters({ ...defaultFilters, search: '   ' })).toBe(0);
    });

    it('counts each facet once, the point range included', () => {
        expect(countActiveProblemFilters({ ...defaultFilters, search: 'dijkstra' })).toBe(1);
        expect(countActiveProblemFilters({ ...defaultFilters, status: 'solved' })).toBe(1);
        expect(countActiveProblemFilters({ ...defaultFilters, group: '7' })).toBe(1);
        expect(countActiveProblemFilters({ ...defaultFilters, types: [3, 5] })).toBe(1);
        expect(countActiveProblemFilters({ ...defaultFilters, hasEditorial: true })).toBe(1);
        expect(countActiveProblemFilters({ ...defaultFilters, pointsMin: 20 })).toBe(1);
        expect(countActiveProblemFilters({ ...defaultFilters, pointsMax: 40 })).toBe(1);
        expect(
            countActiveProblemFilters({ ...defaultFilters, pointsMin: 20, pointsMax: 40 })
        ).toBe(1);
    });

    it('counts a full filter set', () => {
        expect(
            countActiveProblemFilters({
                search: 'tree',
                status: 'unsolved',
                group: '3',
                types: [1],
                hasEditorial: true,
                pointsMin: 10,
                pointsMax: 60,
            })
        ).toBe(6);
    });
});

describe('shouldOpenFilterPanel', () => {
    it('folds the panel on phones only while no filter is applied', () => {
        expect(shouldOpenFilterPanel(false, false)).toBe(false);
        expect(shouldOpenFilterPanel(false, true)).toBe(true);
    });

    it('always keeps the panel open on a wide screen', () => {
        expect(shouldOpenFilterPanel(true, false)).toBe(true);
        expect(shouldOpenFilterPanel(true, true)).toBe(true);
    });
});
