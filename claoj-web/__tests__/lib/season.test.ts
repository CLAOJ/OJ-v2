import { describe, expect, it } from '@jest/globals';
import { visitorSeason } from '@/lib/season';

describe('visitorSeason', () => {
    const themes = { theme: 'martyrs-day', english_theme: 'default' };

    it('shows every occasion in Vietnamese, whatever the cookie says', () => {
        for (const [session, cookie] of [[false, undefined], [true, undefined], [true, '1']] as const) {
            expect(visitorSeason(themes, 'vi', session, cookie)).toMatchObject({ season: 'martyrs-day', choiceMatters: false });
        }
    });

    it('shows every occasion in English only with a session and the cookie, as the nginx cache key has it', () => {
        expect(visitorSeason(themes, 'en', true, '1')).toEqual({ season: 'martyrs-day', wantsAll: true, choiceMatters: true });
        for (const [session, cookie] of [[true, undefined], [true, '0'], [true, '77'], [false, '1']] as const) {
            expect(visitorSeason(themes, 'en', session, cookie)).toEqual({ season: null, wantsAll: false, choiceMatters: true });
        }
    });

    it('shows the theme for English when both have one, and knows when the choice is moot', () => {
        expect(visitorSeason({ theme: 'tet', english_theme: 'valentine' }, 'en', false, undefined).season).toBe('valentine');
        expect(visitorSeason({ theme: 'noel', english_theme: 'noel' }, 'en', true, undefined)).toMatchObject({ season: 'noel', choiceMatters: false });
    });

    it('uses the one theme an older API sends, and none when the API is down', () => {
        expect(visitorSeason({ theme: 'noel' }, 'en', false, undefined).season).toBe('noel');
        expect(visitorSeason({}, 'vi', false, undefined).season).toBeNull();
    });
});
