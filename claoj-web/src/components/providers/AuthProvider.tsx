'use client';

import React, { createContext, useContext, useEffect, useRef, useState } from 'react';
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

    // Check auth status on mount and when auth-state-change event fires
    useEffect(() => {
        let isSubscribed = true;

        const checkAuth = async () => {
            if (typeof window === 'undefined') {
                setLoading(false);
                return;
            }

            try {
                // Try to get user info
                // If access token is invalid, the API interceptor will try to refresh
                // If refresh succeeds, the request will be retried automatically
                // If refresh fails, we'll get a 401 error here
                const res = await api.get('/user/me', { _skipAuthRedirect: true } as ApiRequestConfig);

                if (res.status === 200 && res.data && isSubscribed) {
                    // User is authenticated
                    setUser(res.data as User);
                }
            } catch (err) {
                // Handle different error scenarios
                if (axios.isAxiosError(err)) {
                    if (err.code === 'ERR_NETWORK' || !err.response) {
                        // Network error - keep current user state, user might be offline
                        // Don't clear user on network errors
                    } else if (err.response?.status === 401) {
                        // 401 means:
                        // 1. No access token AND no refresh token, OR
                        // 2. Access token invalid AND refresh token invalid/expired
                        //
                        // The API interceptor already tried to refresh if possible
                        // If we still get 401, clear user state - user is not authenticated
                        if (isSubscribed) {
                            setUser(null);
                        }
                    }
                    // Other HTTP errors (403, 500, etc.) - don't clear auth state
                }
                // Non-Axios errors - silently handled
            } finally {
                if (isSubscribed) {
                    setLoading(false);
                }
            }
        };

        if (hasSession) checkAuth();

        // Listen for auth state changes from other components/tabs
        const handleAuthChange = () => {
            checkAuth();
        };
        window.addEventListener('auth-state-change', handleAuthChange);

        return () => {
            isSubscribed = false;
            window.removeEventListener('auth-state-change', handleAuthChange);
        };
    }, [hasSession]);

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
        <AuthContext.Provider value={{ user, loading, login, loginTotp, loginWebAuthn, logout, clearSession }}>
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
