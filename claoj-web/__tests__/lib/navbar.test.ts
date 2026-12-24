import {
    buildNavLinks,
    findActiveKeys,
    isActiveLink,
    normalizeNavPath,
    translateDbLabel,
    FALLBACK_NAV_LINKS,
    type NavigationItem,
    type NavLink,
} from '@/lib/navbar';

const item = (over: Partial<NavigationItem>): NavigationItem => ({
    key: 'k',
    label: 'K',
    path: '/k/',
    regex: '',
    ...over,
});

describe('normalizeNavPath', () => {
    it.each([
        ['/problems/', '/problems'],
        ['/submissions/', '/submissions'],
        ['/users/', '/users'],
        ['/organizations/', '/organizations'],
        ['/contests/', '/contests'],
        ['/status/', '/status'],
        ['/', '/'],
        ['/about/', '/about'],
        ['/devlog/', '/devlog'],
        ['/wiki', '/wiki'],
        ['/some/unknown/page/', '/some/unknown/page'],
        ['', '/'],
        ['#', '#'],
    ])('%s -> %s', (input, expected) => {
        expect(normalizeNavPath(input)).toBe(expected);
    });

    it('leaves external links untouched', () => {
        expect(normalizeNavPath('https://status.claoj.edu.vn')).toBe('https://status.claoj.edu.vn');
        expect(normalizeNavPath('http://example.org/page/')).toBe('http://example.org/page/');
    });
});

describe('buildNavLinks', () => {
    it('keeps "#" rows as groups and drops one left without children', () => {
        const links = buildNavLinks([
            item({ key: 'wiki', path: '/wiki/' }),
            item({ key: 'more', path: '#', children: [item({ key: 'org', path: '/organizations/' })] }),
            item({ key: 'more2', path: '#', children: [item({ key: 'about', path: '/about/' })] }),
            item({ key: 'empty', path: '#', children: [item({ key: 'dup', path: '/wiki/' })] }),
        ]);
        expect(links.map((l) => l.key)).toEqual(['wiki', 'more', 'more2']);
        expect([...findActiveKeys(links, '/organizations')]).toEqual(['more', 'org']);
    });

    it('keeps the DB order and labels and normalizes paths', () => {
        const links = buildNavLinks([
            item({ key: 'home', label: 'Home', path: '/', regex: '^/$' }),
            item({ key: 'problem', label: 'Problems', path: '/problems/', regex: '^/problems/' }),
            item({ key: 'judge', label: 'Judges', path: '/status/' }),
        ]);
        expect(links.map((l) => l.href)).toEqual(['/', '/problems', '/status']);
        expect(links.map((l) => l.label)).toEqual(['Home', 'Problems', 'Judges']);
    });

    it('keeps children nested under their parent, in API order', () => {
        const links = buildNavLinks([
            item({ key: 'contest', path: '/contests/' }),
            item({
                key: 'about',
                label: 'About',
                path: '/about/',
                children: [
                    item({ key: 'ServerStat', path: 'https://status.claoj.edu.vn' }),
                    item({ key: 'status', path: '/status/' }),
                    item({ key: 'devlog', path: '/devlog/' }),
                ],
            }),
        ]);
        // Children are never lifted into the top-level row.
        expect(links.map((l) => l.key)).toEqual(['contest', 'about']);
        expect(links[1].children?.map((l) => l.key)).toEqual(['ServerStat', 'status', 'devlog']);
        expect(links[1].children?.map((l) => l.href)).toEqual([
            'https://status.claoj.edu.vn',
            '/status',
            '/devlog',
        ]);
        expect(links[0].children).toBeUndefined();
    });

    it('appends extras top level and drops duplicates by normalized path', () => {
        const links = buildNavLinks(
            [
                item({ key: 'problem', path: '/problems/' }),
                item({ key: 'about', path: '/about/', children: [item({ key: 'status', path: '/status/' })] }),
            ],
            [
                { key: 'problems', href: '/problems', tKey: 'problems' },
                { key: 'ratings', href: '/ratings', tKey: 'ratings' },
            ],
        );
        expect(links.map((l) => l.key)).toEqual(['problem', 'about', 'ratings']);
        expect(links[1].children?.map((l) => l.key)).toEqual(['status']);
        expect(links[2].tKey).toBe('ratings');
    });

    it('falls back to the static links when the endpoint is unavailable', () => {
        expect(buildNavLinks(null)).toEqual(FALLBACK_NAV_LINKS);
        expect(buildNavLinks(undefined)).toEqual(FALLBACK_NAV_LINKS);
        expect(buildNavLinks([]).map((l) => l.href)).toEqual([
            '/problems',
            '/contests',
            '/submissions',
            '/users',
            '/ratings',
            '/organizations',
            '/status',
        ]);
    });

    it('still appends v2-only entries on the fallback path', () => {
        const links = buildNavLinks(null, [{ key: 'report', href: '/ticket/create', tKey: 'report' }]);
        expect(links.at(-1)?.href).toBe('/ticket/create');
        // Ratings is already in the fallback, so it is not duplicated.
        expect(links.filter((l) => l.href === '/ratings')).toHaveLength(1);
    });
});

describe('translateDbLabel', () => {
    // v1 renders the label through gettext: known labels follow the catalog,
    // arbitrary admin labels stay verbatim.
    const viLabels = {
        Problems: 'Bài tập',
        Organizations: 'Tổ chức',
        About: 'Thông tin',
        Judges: 'Máy chấm',
    };

    it('translates a known DB label', () => {
        expect(translateDbLabel('Problems', viLabels)).toBe('Bài tập');
        expect(translateDbLabel('Organizations', viLabels)).toBe('Tổ chức');
    });

    it('renders an unknown DB label verbatim', () => {
        expect(translateDbLabel('Wiki', viLabels)).toBe('Wiki');
        expect(translateDbLabel('devlog', viLabels)).toBe('devlog');
        expect(translateDbLabel('Server Status', viLabels)).toBe('Server Status');
        expect(translateDbLabel('Problems', undefined)).toBe('Problems');
    });

    it('leaves English unchanged (identity catalog)', () => {
        const enLabels = { Problems: 'Problems', Organizations: 'Organizations' };
        expect(translateDbLabel('Problems', enLabels)).toBe('Problems');
        expect(translateDbLabel('Server Status', enLabels)).toBe('Server Status');
    });

    it('translates parent and child DB labels', () => {
        const links = buildNavLinks(
            [
                item({
                    key: 'about',
                    label: 'About',
                    path: '/about/',
                    children: [item({ key: 'status', label: 'Judges', path: '/status/' })],
                }),
            ],
            [],
            viLabels,
        );
        expect(links[0].label).toBe('Thông tin');
        expect(links[0].children?.[0].label).toBe('Máy chấm');
    });

    it('is applied to DB rows, never to v2-only entries', () => {
        const links = buildNavLinks(
            [item({ key: 'problem', label: 'Problems', path: '/problems/' })],
            [{ key: 'ratings', href: '/ratings', tKey: 'ratings' }],
            viLabels,
        );
        expect(links[0].label).toBe('Bài tập');
        expect(links[1].label).toBeUndefined();
        expect(links[1].tKey).toBe('ratings');
    });
});

describe('active item', () => {
    it('uses the regex, tolerating the missing v2 trailing slash', () => {
        const link = { key: 'problem', href: '/problems', regex: '^/problems/' };
        expect(isActiveLink(link, '/problems')).toBe(true);
        expect(isActiveLink(link, '/problems/123')).toBe(true);
        expect(isActiveLink(link, '/users')).toBe(false);
    });

    it('treats a compiling regex as authoritative', () => {
        expect(isActiveLink({ key: 'p', href: '/problems', regex: '^/contest/' }, '/problems')).toBe(false);
    });

    it('falls back to the path prefix when the regex cannot compile', () => {
        const link = { key: 'wiki', href: '/wiki', regex: '(?x)^/wiki/' };
        expect(isActiveLink(link, '/wiki')).toBe(true);
        expect(isActiveLink(link, '/wiki/page')).toBe(true);
    });

    it('matches the path prefix without a regex, and "/" only exactly', () => {
        expect(isActiveLink({ key: 'u', href: '/users' }, '/users/abc')).toBe(true);
        expect(isActiveLink({ key: 'home', href: '/' }, '/problems')).toBe(false);
        expect(isActiveLink({ key: 'home', href: '/' }, '/')).toBe(true);
    });

    it('never activates an external link', () => {
        expect(isActiveLink({ key: 's', href: 'https://status.claoj.edu.vn' }, '/anything')).toBe(false);
    });

    it('marks only the first matching row, like v1', () => {
        const links = [
            { key: 'all', href: '/all', regex: '^/' },
            { key: 'problem', href: '/problems', regex: '^/problems/' },
        ];
        expect([...findActiveKeys(links, '/problems')]).toEqual(['all']);
        expect([...findActiveKeys(links, '/elsewhere')]).toEqual(['all']);
        expect(findActiveKeys([], '/problems').size).toBe(0);
    });

    it('keeps the parent active when one of its children matches', () => {
        const links = [
            {
                key: 'about',
                href: '/about',
                regex: '^/about/$',
                children: [{ key: 'devlog', href: '/devlog', regex: '^/devlog/' }],
            } as NavLink,
        ];

        expect([...findActiveKeys(links, '/devlog')]).toEqual(['about', 'devlog']);
        expect([...findActiveKeys(links, '/about')]).toEqual(['about']);
    });

    it('does not activate a parent when no child matches', () => {
        const links = [
            {
                key: 'about',
                href: '/about',
                regex: '^/about/$',
                children: [{ key: 'devlog', href: '/devlog', regex: '^/devlog/' }],
            } as NavLink,
        ];
        expect([...findActiveKeys(links, '/problems')]).toEqual([]);
    });
});