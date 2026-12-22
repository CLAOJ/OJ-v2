import { requiresLogin, splitLocale } from '@/lib/loginRequired';

describe('loginRequired', () => {
    it('matches login-only pages with or without a locale prefix', () => {
        expect(requiresLogin('/settings')).toBe(true);
        expect(requiresLogin('/vi/settings/security')).toBe(true);
        expect(requiresLogin('/en/submission/190483')).toBe(true);
        expect(requiresLogin('/vi/oauth/authorize')).toBe(true);
        expect(requiresLogin('/oauth/callback/google')).toBe(false);
        expect(requiresLogin('/vi/problems')).toBe(false);
        expect(requiresLogin('/settingsx')).toBe(false);
    });
    it('splits the locale prefix', () => {
        expect(splitLocale('/vi/settings')).toEqual({ prefix: '/vi', path: '/settings' });
        expect(splitLocale('/vi')).toEqual({ prefix: '/vi', path: '/' });
        expect(splitLocale('/settings')).toEqual({ prefix: '', path: '/settings' });
    });
});
