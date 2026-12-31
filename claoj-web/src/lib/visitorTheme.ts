import { cookies } from 'next/headers';
import api from '@/lib/api';
import { greetingOf, OCCASIONS_COOKIE, visitorSeason, type SiteThemes } from '@/lib/season';

// Kept for a minute per worker: an admin's change shows on the next page load
// after it expires, and the HTML already carries it, so no default-colour flash.
let cache: { at: number; themes: SiteThemes } | null = null;
async function getThemes(): Promise<SiteThemes> {
    if (cache && Date.now() - cache.at < 60_000) return cache.themes;
    try {
        const res = await api.get<SiteThemes>('/site-theme', { timeout: 2000 });
        cache = { at: Date.now(), themes: res.data ?? {} };
        return cache.themes;
    } catch {
        return cache?.themes ?? {};
    }
}

/**
 * The theme of whoever asks for a page. Page HTML is shared between visitors by nginx,
 * so what is read here must be part of its cache key: the session cookies and the
 * occasions cookie are (v2.conf). `greeting` is not for the shared pages' HTML: it
 * belongs to the page of a submission, which is rendered for each visitor.
 */
export async function getVisitor(locale: string) {
    const [themes, cookieStore] = await Promise.all([getThemes(), cookies()]);
    // Without a session cookie the visitor is certainly logged out, so the navbar
    // can show Log in / Sign up in the HTML instead of after the /user/me probe.
    const hasSession = cookieStore.has('access_token') || cookieStore.has('refresh_token');
    const visitor = visitorSeason(themes, locale, hasSession, cookieStore.get(OCCASIONS_COOKIE)?.value);
    return { hasSession, ...visitor, greeting: greetingOf(themes, visitor.season, locale) };
}
