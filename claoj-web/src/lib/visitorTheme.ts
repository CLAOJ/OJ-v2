import { cookies } from 'next/headers';
import api from '@/lib/api';
import { greetingOf, OCCASIONS_COOKIE, visitorSeason, type SiteThemes } from '@/lib/season';

// Kept for a minute per worker: an admin's change shows on the next page load
// after it expires, and the HTML already carries it, so no default-colour flash.
// The layout and a page ask at the same time, so they share the request under way.
let cache: { at: number; themes: SiteThemes } | null = null;
let pending: Promise<SiteThemes> | null = null;
async function getThemes(): Promise<SiteThemes> {
    if (cache && Date.now() - cache.at < 60_000) return cache.themes;
    pending ??= api.get<SiteThemes>('/site-theme', { timeout: 2000 })
        .then(res => {
            cache = { at: Date.now(), themes: res.data ?? {} };
            return cache.themes;
        })
        .catch(() => cache?.themes ?? {})
        .finally(() => { pending = null; });
    return pending;
}

/**
 * The theme of whoever asks for a page. Page HTML is shared between visitors by nginx,
 * so what is read here must be part of its cache key: the session cookies and the
 * occasions cookie are (v2.conf). `greeting` depends on nothing else, and must not: a
 * submission page that logged-out visitors open is shared too.
 */
export async function getVisitor(locale: string) {
    const [themes, cookieStore] = await Promise.all([getThemes(), cookies()]);
    // Without a session cookie the visitor is certainly logged out, so the navbar
    // can show Log in / Sign up in the HTML instead of after the /user/me probe.
    const hasSession = cookieStore.has('access_token') || cookieStore.has('refresh_token');
    const visitor = visitorSeason(themes, locale, hasSession, cookieStore.get(OCCASIONS_COOKIE)?.value);
    return { hasSession, ...visitor, greeting: greetingOf(themes, visitor.season, locale) };
}
