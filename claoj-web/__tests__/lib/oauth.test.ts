/**
 * The link-mode marker: the provider redirect never says whether the flow was
 * started from Settings or from the sign-in page, so one is left in
 * sessionStorage and must be consumed (or dropped) exactly once.
 *
 * The start helpers themselves only assign `window.location.href`, which jsdom
 * refuses to navigate; their marker handling is what is exercised here.
 */
import { describe, it, expect, beforeEach, jest } from '@jest/globals';
import { consumeOAuthLinkMode, forgetOAuthLinkMode, rememberOAuthLinkMode } from '@/lib/oauth';

beforeEach(() => {
    sessionStorage.clear();
    jest.clearAllMocks();
});

describe('OAuth link mode marker', () => {
    it('reports link mode once, then forgets it', () => {
        rememberOAuthLinkMode();

        expect(consumeOAuthLinkMode()).toBe(true);
        // One-shot: a second callback (a reload) is a plain sign-in.
        expect(consumeOAuthLinkMode()).toBe(false);
    });

    it('defaults to sign-in mode', () => {
        expect(consumeOAuthLinkMode()).toBe(false);
    });

    it('drops a marker left by an abandoned Connect before a normal sign-in', () => {
        rememberOAuthLinkMode();

        // What startOAuthSignIn does before it navigates: otherwise the login
        // the user starts afterwards would come back and be treated as a link.
        forgetOAuthLinkMode();

        expect(consumeOAuthLinkMode()).toBe(false);
    });
});