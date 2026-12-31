import api from '@/lib/api';
import { currentCourse, learnStart, slugify, type Course } from '@/lib/lessons';
import { searchPublicProblems } from '@/lib/publicSearch';

jest.mock('@/lib/api', () => ({ __esModule: true, default: { get: jest.fn() } }));
jest.mock('@/components/providers/AuthProvider', () => ({ useAuth: jest.fn() }));

describe('slugify', () => {
    it('drops Vietnamese diacritics, đ included', () => {
        expect(slugify('Đồ thị cơ bản')).toBe('do-thi-co-ban');
    });

    it('keeps single hyphens between words and none at the ends', () => {
        expect(slugify('  C++ & Python!  ')).toBe('c-python');
    });

    it('stays within 100 characters without a trailing hyphen', () => {
        expect(slugify(`${'a'.repeat(99)} b`)).toBe('a'.repeat(99));
    });
});

describe('which course', () => {
    const lesson = { slug: 'a', title: 'A', number: 1 };
    const course = (slug: string, joined: string | null, extra: Partial<Course> = {}): Course => ({
        slug, title: slug, summary: '', lessons: 2, first: lesson, enrolled_at: joined, following: false, total: 2, completed: 0, next: lesson, ...extra,
    });

    it('starts a newcomer at the only course, or at the choice', () => {
        const empty = course('empty', null, { lessons: 0, first: null });
        expect(learnStart([])).toBeNull();
        expect(learnStart([empty])).toBeNull();
        expect(learnStart([course('cp', null)])).toEqual({ lesson });
        expect(learnStart([empty, course('cp', null)])).toBe('choose');
        expect(learnStart([course('cp', null), course('cpp', null)])).toBe('choose');
    });

    it('continues the unfinished course joined last', () => {
        const old = course('old', '2026-12-01T00:00:00Z');
        const late = course('late', '2026-12-31T00:00:00+07:00');
        expect(currentCourse([course('cp', null)])).toBeNull();
        expect(currentCourse([late, old])).toBe(late);
        expect(currentCourse([old, { ...late, next: null }])).toBe(old);
        expect(currentCourse([{ ...late, next: null }])).toBeNull();
    });
});

describe('searchPublicProblems', () => {
    // Signed in, staff would also be offered private problems, which cannot be published.
    it('searches as a guest so only public problems come back', async () => {
        (api.get as jest.Mock).mockResolvedValue({ data: { data: [{ id: 5, code: 'aplusb', name: 'A + B' }] } });

        await expect(searchPublicProblems('apl')).resolves.toEqual([{ id: 5, label: 'aplusb', detail: 'A + B' }]);
        expect(api.get).toHaveBeenCalledWith('/problems', {
            params: { search: 'apl', page_size: 20 }, adapter: 'fetch', withCredentials: false,
        });
    });
});
