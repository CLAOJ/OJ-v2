import * as React from 'react';
import { render } from '@testing-library/react';
import { describe, it, expect, jest } from '@jest/globals';
import { usePathname } from '@/navigation';
import { SeasonalEffects } from '@/components/providers/SeasonalEffects';
import { toSeason } from '@/lib/season';

jest.mock('@/navigation', () => ({ usePathname: jest.fn() }));

const showsOn = (path: string) => {
    (usePathname as jest.MockedFunction<typeof usePathname>).mockReturnValue(path);
    return render(<SeasonalEffects season="tet" />).container.querySelector('.season-fall') !== null;
};

describe('SeasonalEffects', () => {
    it('stays off pages where people read statements or code', () => {
        for (const path of ['/problem/aplusb', '/problem/aplusb/submit', '/contest/abc', '/submission/1', '/admin']) {
            expect([path, showsOn(path)]).toEqual([path, false]);
        }
        for (const path of ['/', '/problems', '/contests', '/user/x']) {
            expect([path, showsOn(path)]).toEqual([path, true]);
        }
    });

    it('treats an unknown theme as the normal look', () => {
        expect(toSeason('noel')).toBe('noel');
        expect(toSeason('default')).toBeNull();
        expect(toSeason(undefined)).toBeNull();
    });
});
