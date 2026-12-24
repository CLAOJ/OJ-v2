import api from '@/lib/api';
import { slugify } from '@/lib/lessons';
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
