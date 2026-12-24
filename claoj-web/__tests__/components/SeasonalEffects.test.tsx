import * as React from 'react';
import { fireEvent, render, screen } from '@testing-library/react';
import { describe, it, expect, jest } from '@jest/globals';
import { usePathname } from '@/navigation';
import { SeasonalEffects } from '@/components/providers/SeasonalEffects';
import EffectsToggle from '@/components/navbar/EffectsToggle';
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

    it('is turned off and on by the navbar button, and remembers it', () => {
        expect(showsOn('/')).toBe(true);
        render(<EffectsToggle season="tet" />);
        const button = screen.getByRole('button');

        fireEvent.click(button);
        expect(button.getAttribute('aria-pressed')).toBe('false');
        expect(document.querySelector('.season-fall')).toBeNull();
        expect(localStorage.getItem('claoj:seasonal-effects')).toBe('off');

        fireEvent.click(button);
        expect(document.querySelector('.season-fall')).not.toBeNull();
    });

    it('treats an unknown theme as the normal look', () => {
        expect(toSeason('noel')).toBe('noel');
        expect(toSeason('default')).toBeNull();
        expect(toSeason(undefined)).toBeNull();
    });
});
