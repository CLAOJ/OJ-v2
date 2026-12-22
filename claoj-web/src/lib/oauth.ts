/** Absolute URL of the API's OAuth start endpoint, which 302s to the provider. */
export function oauthStartUrl(provider: string, mode?: 'link'): string {
    const base = process.env.NEXT_PUBLIC_API_URL || `${window.location.origin}/api`;
    return `${base}/auth/oauth/${provider}${mode === 'link' ? '?mode=link' : ''}`;
}

export function startOAuthLink(provider: string): void {
    rememberOAuthLinkMode();
    window.location.href = oauthStartUrl(provider, 'link');
}

/** Sign-in, not link: a marker left by an abandoned Connect attempt would
 *  otherwise make this sign-in look like a link when it comes back. */
export function startOAuthSignIn(provider: string): void {
    forgetOAuthLinkMode();
    window.location.href = oauthStartUrl(provider);
}

/**
 * The provider redirects back to the callback without saying whether the user
 * started from Settings or from the sign-in page, so the Connect button leaves
 * a one-shot marker that the callback consumes.
 */
const LINK_MODE_KEY = 'oauthLinkMode';

export function rememberOAuthLinkMode(): void {
    try {
        sessionStorage.setItem(LINK_MODE_KEY, '1');
    } catch {
        // Private mode / storage disabled: the callback falls back to sign-in mode.
    }
}

export function forgetOAuthLinkMode(): void {
    try {
        sessionStorage.removeItem(LINK_MODE_KEY);
    } catch {
        // Private mode / storage disabled: nothing was stored to begin with.
    }
}

export function consumeOAuthLinkMode(): boolean {
    try {
        const marked = sessionStorage.getItem(LINK_MODE_KEY) === '1';
        sessionStorage.removeItem(LINK_MODE_KEY);
        return marked;
    } catch {
        return false;
    }
}

/** Hands the browser to another site, leaving no page to come back to. */
export function leaveTo(url: string): void {
    window.location.replace(url);
}

/**
 * Column count for the OAuth button grid on the credential pages: one button
 * needs no grid at all, and three providers still have to fit a narrow card.
 */
export function oauthGridClass(providerCount: number): string {
    if (providerCount <= 1) return '';
    return providerCount === 2 ? 'grid-cols-2' : 'grid-cols-3';
}