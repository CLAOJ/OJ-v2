import { routing } from '@/navigation';

// Pages a guest can never use (account, admin, authoring, tickets, submission
// source). Shared by proxy.ts (guest redirect) and logout (leave the page).
const LOGIN_REQUIRED = new RegExp('^/(' + [
    'admin', 'settings', 'oauth/authorize', 'notifications', 'exam-attempts', 'tickets', 'ticket',
    'organizations/create', 'suggest/[^/]+', 'post/new',
    'submissions/diff', 'submission/[^/]+',
    'organization/[^/]+/(manage|overview|blog/new|contest/new|problem/new)',
    'post/[^/]+/edit', 'problem/[^/]+/tickets',
].join('|') + ')(/|$)');

/** Splits "/vi/settings" into { prefix: "/vi", path: "/settings" }. */
export function splitLocale(pathname: string): { prefix: string; path: string } {
    for (const l of routing.locales) {
        if (pathname === `/${l}` || pathname.startsWith(`/${l}/`)) {
            return { prefix: `/${l}`, path: pathname.slice(l.length + 1) || '/' };
        }
    }
    return { prefix: '', path: pathname };
}

export function requiresLogin(pathname: string): boolean {
    return LOGIN_REQUIRED.test(splitLocale(pathname).path);
}
