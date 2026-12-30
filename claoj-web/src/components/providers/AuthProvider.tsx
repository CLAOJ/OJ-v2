'use client';

import React, { createContext, useCallback, useContext, useEffect, useRef, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import api, { webauthnApi } from '@/lib/api';
import { credentialJSON, requestOptions } from '@/lib/webauthn';
import { requiresLogin, splitLocale } from '@/lib/loginRequired';
import axios, { AxiosRequestConfig } from 'axios';
import { User } from '@/types';

// Extended axios config for internal options
interface ApiRequestConfig extends AxiosRequestConfig {
    _skipAuthRedirect?: boolean;
}

interface AuthContextType {
    user: User | null;
    loading: boolean;
    login: (username: string, password: string, rememberMe?: boolean) => Promise<LoginResponse>;
    loginTotp: (username: string, code: string) => Promise<User>;
    loginWebAuthn: (username: string) => Promise<User>;
    /** Re-read the session from the API. Needed by flows that obtain the
     *  session cookies outside the password form (the OAuth callback), where
     *  nothing else would tell the client it is signed in. */
    refresh: () => Promise<User | null>;
    /** Reads the rights of the session again in the background. Nothing renders
     *  when they are the same, and an ended session is left for the next real
     *  request to find: a form that is open must not close for it. */
    recheck: () => Promise<void>;
    /** Seed the TOTP step from a token minted by another flow (OAuth callback),
     *  so `loginTotp` has something to prove the first step with. */
    seedTotpToken: (token: string | null) => void;
    logout: () => Promise<void>;
    /** Drop the client's copy of a session that is already gone server-side —
     *  the signed-in state and the private query data that came with it —
     *  without the page-leave redirect `logout()` performs. */
    clearSession: () => void;
}

interface LoginResponse {
    requiresTotp?: boolean;
    username?: string;
    user?: User;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

// hasSession: the server saw an access/refresh cookie. Without one the visitor
// is certainly logged out, so the mount-time /user/me probe (a 401 plus a
// failed /auth/refresh per guest page load) is skipped.
export function AuthProvider({ children, hasSession = true }: { children: React.ReactNode; hasSession?: boolean }) {
    const [user, setUser] = useState<User | null>(null);
    const [loading, setLoading] = useState(hasSession);
    // QueryProvider mounts above this provider (app/[locale]/layout.tsx).
    const queryClient = useQueryClient();
    // Whose data the query cache holds, per /user/me.
    const cacheOwner = useRef<number | null>(null);
    // Proof of the password step, required by /auth/totp/verify.
    const totpToken = useRef<string | null>(null);

    const login = async (username: string, password: string, rememberMe?: boolean): Promise<LoginResponse> => {
        const res = await api.post('/auth/login', { username, password, remember_me: rememberMe });
        const { requires_totp, requiresTotp } = res.data;

        // Check if TOTP is required
        if (requires_totp || requiresTotp) {
            totpToken.current = res.data.totp_token ?? null;
            return { requiresTotp: true, username: res.data.username };
        }

        // Tokens are set via httpOnly cookies by the server - no localStorage storage
        const userData = res.data.user as User;
        setUser(userData);
        // Broadcast auth state change for other tabs/components
        if (typeof window !== 'undefined') {
            window.dispatchEvent(new Event('auth-state-change'));
        }
        return { user: userData };
    };

    const loginTotp = async (username: string, code: string): Promise<User> => {
        const res = await api.post('/auth/totp/verify', { username, code, totp_token: totpToken.current });
        // Tokens are set via httpOnly cookies by the server - no localStorage storage
        const userData = res.data.user as User;
        setUser(userData);
        // Broadcast auth state change for other tabs/components
        if (typeof window !== 'undefined') {
            window.dispatchEvent(new Event('auth-state-change'));
        }
        return userData;
    };

    const loginWebAuthn = async (username: string): Promise<User> => {
        // Begin login
        const beginRes = await webauthnApi.beginLogin(username);
        const credential = await navigator.credentials.get({
            publicKey: requestOptions(beginRes.data.options),
        }) as PublicKeyCredential;
        const finishRes = await webauthnApi.finishLogin(credentialJSON(credential));
        // Tokens are set via httpOnly cookies by the server
        const userData = finishRes.data.user as User;
        setUser(userData);
        // Broadcast auth state change for other tabs/components
        if (typeof window !== 'undefined') {
            window.dispatchEvent(new Event('auth-state-change'));
        }
        return userData;
    };

    // The session is dead (revoked by the server, or by an endpoint that closed
    // it itself): drop the client copy and let every listener re-probe.
    const clearSession = () => {
        setUser(null);
        // Everything cached is private to a session that no longer exists. A
        // caller that keeps navigating (account delete) would otherwise render
        // the previous user's data under the signed-out state.
        queryClient.clear();
        // Broadcast auth state change for other tabs/components
        if (typeof window !== 'undefined') {
            window.dispatchEvent(new Event('auth-state-change'));
        }
    };

    const logout = async () => {
        // Call logout endpoint to revoke tokens and clear cookies
        try {
            await api.post('/auth/logout');
        } catch (err) {
            // Logout error - continue to clear user state anyway
        }
        clearSession();
        // A login-only page can't stay open logged out: send it to login
        // (full load also drops cached private query data).
        if (typeof window !== 'undefined') {
            const { pathname } = window.location;
            if (requiresLogin(pathname)) {
                window.location.assign(`${splitLocale(pathname).prefix}/login`);
            }
        }
    };

    // Re-read the signed-in user from the API. Used on mount, when another
    // component/tab broadcasts a change, and by flows that receive the session
    // cookies outside the password form (the OAuth callback).
    const refresh = useCallback(async (background = false): Promise<User | null> => {
        if (typeof window === 'undefined') return null;

        try {
            // If the access token is invalid the API interceptor refreshes it
            // and retries; only a surviving 401 means there is no session.
            const res = await api.get('/user/me', { _skipAuthRedirect: true } as ApiRequestConfig);

            if (res.status === 200 && res.data) {
                const userData = res.data as User;
                // Another account (impersonation start/exit, a new login): drop
                // what the previous one could see; open views load again.
                if (cacheOwner.current !== null && cacheOwner.current !== userData.id) {
                    void queryClient.resetQueries();
                }
                cacheOwner.current = userData.id;
                setUser(now => JSON.stringify(now) === JSON.stringify(userData) ? now : userData);
                return userData;
            }
        } catch (err) {
            if (axios.isAxiosError(err)) {
                if (err.code === 'ERR_NETWORK' || !err.response) {
                    // Offline: keep whatever the client already knows.
                } else if (err.response.status === 401 && !background) {
                    // No access token AND no refresh token, or both invalid/expired:
                    // the interceptor already tried to refresh, so the visitor is out.
                    // Logged out in another tab: this one's private data goes too.
                    if (cacheOwner.current !== null) {
                        cacheOwner.current = null;
                        void queryClient.resetQueries();
                    }
                    setUser(null);
                }
                // Other HTTP errors (403, 500, ...) - don't clear auth state
            }
        }
        return null;
    }, [queryClient]);

    const checking = useRef(false);
    const recheck = useCallback(async () => {
        if (checking.current) return;
        checking.current = true;
        try { await refresh(true); } finally { checking.current = false; }
    }, [refresh]);

    // The OAuth callback receives a `totp_token` from the API without a password
    // step, so the ref /auth/totp/verify reads has to be seeded explicitly.
    const seedTotpToken = (token: string | null) => {
        totpToken.current = token;
    };

    // Check auth status on mount and when auth-state-change event fires
    useEffect(() => {
        let isSubscribed = true;

        // hasSession describes the page load only; after a change event there
        // may be a session, so those always ask.
        const checkAuth = async (probe: boolean) => {
            if (probe) await refresh();
            if (isSubscribed) setLoading(false);
        };

        checkAuth(hasSession);

        // Listen for auth state changes from other components/tabs. Tabs share
        // the session cookies, so one left alone would show the old account's
        // name over the new account's data.
        const channel = typeof BroadcastChannel === 'undefined' ? null : new BroadcastChannel('auth-state-change');
        if (channel) channel.onmessage = () => { checkAuth(true); };
        const handleAuthChange = () => {
            channel?.postMessage(null);
            checkAuth(true);
        };
        window.addEventListener('auth-state-change', handleAuthChange);

        return () => {
            isSubscribed = false;
            window.removeEventListener('auth-state-change', handleAuthChange);
            channel?.close();
        };
    }, [hasSession, refresh]);

    // NOTE: there is deliberately no periodic background refresh here.
    //
    // A 10-minute setInterval used to fire `POST /auth/refresh` directly,
    // bypassing the single-flight lock in lib/api.ts. Because that lock is
    // module-scoped it is per-tab anyway, so two open tabs would present the
    // same refresh token within the same instant. The backend rotates on every
    // refresh and treats a second use of an already-rotated token as replay,
    // revoking the entire token family (api/v2/auth/auth.go) - which logged the
    // user out at random.
    //
    // The response interceptor in lib/api.ts already refreshes on demand when a
    // request 401s, which is the only moment a fresh access token is actually
    // needed. Proactive refreshing bought nothing and caused the races.

    return (
        <AuthContext.Provider value={{ user, loading, login, loginTotp, loginWebAuthn, refresh, recheck, seedTotpToken, logout, clearSession }}>
            {children}
        </AuthContext.Provider>
    );
}

export const useAuth = () => {
    const context = useContext(AuthContext);
    if (context === undefined) {
        throw new Error('useAuth must be used within an AuthProvider');
    }
    return context;
};
