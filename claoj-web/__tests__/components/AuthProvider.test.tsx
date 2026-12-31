import { describe, it, expect, beforeEach, jest } from '@jest/globals';

// jest.Mock from @jest/globals defaults to UnknownFunction, which types resolved values as never.
type AnyMock = jest.Mock<(...args: any[]) => any>;
import { renderHook, act, waitFor } from '@testing-library/react';
import React from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { AuthProvider, useAuth } from '@/components/providers/AuthProvider';
import { User } from '@/types';

// Mock the api module
jest.mock('@/lib/api', () => ({
    __esModule: true,
    default: {
        post: jest.fn(),
        get: jest.fn(),
        interceptors: {
            request: {
                use: jest.fn(),
            },
            response: {
                use: jest.fn(),
            },
        },
        defaults: {
            baseURL: '/api',
        },
    },
    webauthnApi: {
        beginLogin: jest.fn(),
        finishLogin: jest.fn(),
    },
}));

import api from '@/lib/api';

// AuthProvider reads the query client (`clearSession` empties it), so it is
// nested the way the root layout nests it: QueryProvider above AuthProvider.
function createWrapper(client: QueryClient = new QueryClient()) {
    const Wrapper = ({ children }: { children: React.ReactNode }) => (
        <QueryClientProvider client={client}>
            <AuthProvider>{children}</AuthProvider>
        </QueryClientProvider>
    );
    Wrapper.displayName = 'AuthProviderWrapper';
    return Wrapper;
}

const wrapper = createWrapper();

describe('AuthProvider', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        jest.useFakeTimers();
    });

    afterEach(() => {
        jest.useRealTimers();
    });

    describe('login', () => {
        it('should set user on successful login', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };
            const mockResponse = {
                access_token: 'mock_access_token',
                refresh_token: 'mock_refresh_token',
                user: mockUser,
            };

            (api.post as AnyMock).mockResolvedValue({ data: mockResponse });

            const { result } = renderHook(() => useAuth(), { wrapper });

            await act(async () => {
                await result.current.login('testuser', 'password123');
            });

            await waitFor(() => {
                expect(result.current.user).toEqual(mockUser);
            });
        });

        it('should pass rememberMe flag to login API', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };
            const mockResponse = {
                access_token: 'mock_access_token',
                refresh_token: 'mock_refresh_token',
                user: mockUser,
            };

            (api.post as AnyMock).mockResolvedValue({ data: mockResponse });

            const { result } = renderHook(() => useAuth(), { wrapper });

            await act(async () => {
                await result.current.login('testuser', 'password123', true);
            });

            expect(api.post).toHaveBeenCalledWith('/auth/login', {
                username: 'testuser',
                password: 'password123',
                remember_me: true,
            });
        });

        it('should default rememberMe to false when not provided', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };
            const mockResponse = {
                access_token: 'mock_access_token',
                refresh_token: 'mock_refresh_token',
                user: mockUser,
            };

            (api.post as AnyMock).mockResolvedValue({ data: mockResponse });

            const { result } = renderHook(() => useAuth(), { wrapper });

            await act(async () => {
                await result.current.login('testuser', 'password123');
            });

            expect(api.post).toHaveBeenCalledWith('/auth/login', {
                username: 'testuser',
                password: 'password123',
                remember_me: undefined,
            });
        });

        it('should handle TOTP requirement response', async () => {
            const mockResponse = {
                requires_totp: true,
                username: 'testuser',
                message: 'Please enter your TOTP code',
            };

            (api.post as AnyMock).mockResolvedValue({ data: mockResponse });

            const { result } = renderHook(() => useAuth(), { wrapper });

            let loginResult;
            await act(async () => {
                loginResult = await result.current.login('testuser', 'password123');
            });

            expect(loginResult).toEqual({
                requiresTotp: true,
                username: 'testuser',
            });
            expect(result.current.user).toBeNull();
        });

        it('should throw error on failed login', async () => {
            (api.post as AnyMock).mockRejectedValue(new Error('Invalid credentials'));

            const { result } = renderHook(() => useAuth(), { wrapper });

            await expect(result.current.login('testuser', 'wrongpassword')).rejects.toThrow();
        });
    });

    describe('loginTotp', () => {
        it('should set user on successful TOTP verification', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };
            const mockResponse = {
                access_token: 'mock_access_token',
                refresh_token: 'mock_refresh_token',
                user: mockUser,
            };

            (api.post as AnyMock).mockResolvedValue({ data: mockResponse });

            const { result } = renderHook(() => useAuth(), { wrapper });

            await act(async () => {
                const user = await result.current.loginTotp('testuser', '123456');
                expect(user).toEqual(mockUser);
            });

            await waitFor(() => {
                expect(result.current.user).toEqual(mockUser);
            });
        });
    });

    describe('logout', () => {
        it('should clear user on logout', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };
            const mockResponse = {
                access_token: 'mock_access_token',
                refresh_token: 'mock_refresh_token',
                user: mockUser,
            };

            (api.post as AnyMock).mockResolvedValue({ data: mockResponse });

            const { result } = renderHook(() => useAuth(), { wrapper });

            // First login
            await act(async () => {
                await result.current.login('testuser', 'password123');
            });

            await waitFor(() => {
                expect(result.current.user).toEqual(mockUser);
            });

            // Mock logout API call
            (api.post as AnyMock).mockResolvedValue({ data: {} });

            // Then logout
            await act(async () => {
                await result.current.logout();
            });

            await waitFor(() => {
                expect(result.current.user).toBeNull();
            });
        });

        it('should clear user even if logout API fails', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };
            const mockResponse = {
                access_token: 'mock_access_token',
                refresh_token: 'mock_refresh_token',
                user: mockUser,
            };

            (api.post as AnyMock).mockResolvedValueOnce({ data: mockResponse });

            const { result } = renderHook(() => useAuth(), { wrapper });

            // First login
            await act(async () => {
                await result.current.login('testuser', 'password123');
            });

            await waitFor(() => {
                expect(result.current.user).toEqual(mockUser);
            });

            // Mock logout API failure
            (api.post as AnyMock).mockRejectedValue(new Error('Network error'));

            // Then logout - should still clear user
            await act(async () => {
                await result.current.logout();
            });

            await waitFor(() => {
                expect(result.current.user).toBeNull();
            });
        });
    });

    describe('clearSession', () => {
        // Closing the account ends the session on the server itself, so
        // DangerZone uses clearSession rather than logout(): no second
        // /auth/logout call and none of logout's page-leave behaviour, so the
        // caller is free to show a toast and send the user home.
        it('clears the user and the private query cache without calling the logout endpoint', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };

            (api.post as AnyMock).mockResolvedValue({ data: { user: mockUser } });

            const client = new QueryClient();
            client.setQueryData(['submissions', 'testuser'], [{ id: 1 }]);

            const { result } = renderHook(() => useAuth(), { wrapper: createWrapper(client) });

            await act(async () => {
                await result.current.login('testuser', 'password123');
            });
            await waitFor(() => expect(result.current.user).toEqual(mockUser));
            expect(client.getQueryData(['submissions', 'testuser'])).toEqual([{ id: 1 }]);

            await act(async () => {
                result.current.clearSession();
            });

            expect(result.current.user).toBeNull();
            expect(api.post).not.toHaveBeenCalledWith('/auth/logout');
            // No full page load on this path, so the cache has to go with it.
            expect(client.getQueryData(['submissions', 'testuser'])).toBeUndefined();
        });
    });

    describe('switching account (impersonation)', () => {
        const admin: User = { id: 1, username: 'root', is_admin: true, is_staff: true };
        const target: User = { id: 2, username: 'pupil', is_admin: false, is_staff: false };
        const asUser = (u: User) => (api.get as AnyMock).mockResolvedValue({ status: 200, data: u });

        it("drops the previous account's cached data, and keeps it when the account is the same", async () => {
            asUser(admin);
            const client = new QueryClient();
            const { result } = renderHook(() => useAuth(), { wrapper: createWrapper(client) });
            await waitFor(() => expect(result.current.user).toEqual(admin));
            client.setQueryData(['tickets'], ["someone else's ticket"]);

            await act(async () => { window.dispatchEvent(new Event('auth-state-change')); });
            expect(client.getQueryData(['tickets'])).toEqual(["someone else's ticket"]);

            asUser(target);
            await act(async () => { window.dispatchEvent(new Event('auth-state-change')); });
            expect(result.current.user).toEqual(target);
            expect(client.getQueryData(['tickets'])).toBeUndefined();
        });

        it('follows the session in a tab that was opened logged out', async () => {
            const client = new QueryClient();
            const { result } = renderHook(() => useAuth(), {
                wrapper: ({ children }: { children: React.ReactNode }) => (
                    <QueryClientProvider client={client}>
                        <AuthProvider hasSession={false}>{children}</AuthProvider>
                    </QueryClientProvider>
                ),
            });
            expect(api.get).not.toHaveBeenCalled(); // guests are not probed on load

            asUser(admin);
            await act(async () => { window.dispatchEvent(new Event('auth-state-change')); });
            expect(result.current.user).toEqual(admin);
            client.setQueryData(['tickets'], ["someone else's ticket"]);

            asUser(target);
            await act(async () => { window.dispatchEvent(new Event('auth-state-change')); });
            expect(result.current.user).toEqual(target);
            expect(client.getQueryData(['tickets'])).toBeUndefined();
        });

        it('drops cached data when the session ended in another tab', async () => {
            asUser(admin);
            const client = new QueryClient();
            const { result } = renderHook(() => useAuth(), { wrapper: createWrapper(client) });
            await waitFor(() => expect(result.current.user).toEqual(admin));
            client.setQueryData(['tickets'], ["someone else's ticket"]);

            (api.get as AnyMock).mockRejectedValue({ response: { status: 401 }, isAxiosError: true });
            await act(async () => { window.dispatchEvent(new Event('auth-state-change')); });
            expect(result.current.user).toBeNull();
            expect(client.getQueryData(['tickets'])).toBeUndefined();
        });

        it('tells other tabs, and follows a switch made in one', async () => {
            const channels: { onmessage: (() => void) | null; postMessage: jest.Mock; close: jest.Mock }[] = [];
            const original = globalThis.BroadcastChannel;
            globalThis.BroadcastChannel = function () {
                const ch = { onmessage: null, postMessage: jest.fn(), close: jest.fn() };
                channels.push(ch);
                return ch;
            } as unknown as typeof BroadcastChannel;
            try {
                asUser(admin);
                const { result } = renderHook(() => useAuth(), { wrapper: createWrapper() });
                await waitFor(() => expect(result.current.user).toEqual(admin));

                asUser(target);
                await act(async () => { channels[0].onmessage?.(); });
                expect(result.current.user).toEqual(target);
                expect(channels[0].postMessage).not.toHaveBeenCalled(); // no echo between tabs

                await act(async () => { window.dispatchEvent(new Event('auth-state-change')); });
                expect(channels[0].postMessage).toHaveBeenCalledTimes(1);
            } finally {
                globalThis.BroadcastChannel = original;
            }
        });
    });

    describe('checkAuth (initial load)', () => {
        it('should set user from /user/me response (user data in res.data)', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };

            // /user/me returns user directly in res.data, not res.data.user
            (api.get as AnyMock).mockResolvedValue({
                status: 200,
                data: mockUser,
            });

            const { result } = renderHook(() => useAuth(), { wrapper });

            await waitFor(() => {
                expect(result.current.loading).toBe(false);
            });

            expect(result.current.user).toEqual(mockUser);
        });

        it('should handle 401 response gracefully', async () => {
            (api.get as AnyMock).mockRejectedValue({
                response: { status: 401 },
                isAxiosError: true,
            });

            const { result } = renderHook(() => useAuth(), { wrapper });

            await waitFor(() => {
                expect(result.current.loading).toBe(false);
            });

            expect(result.current.user).toBeNull();
        });

        it('should handle network error gracefully', async () => {
            (api.get as AnyMock).mockRejectedValue({
                code: 'ERR_NETWORK',
                isAxiosError: true,
            });

            const { result } = renderHook(() => useAuth(), { wrapper });

            await waitFor(() => {
                expect(result.current.loading).toBe(false);
            });

            expect(result.current.user).toBeNull();
        });
    });

    describe('periodic token refresh', () => {
        // The provider used to fire /auth/refresh on a 10-minute interval,
        // bypassing the single-flight lock in lib/api.ts. That lock is
        // module-scoped (so per-tab anyway), and the backend rotates the
        // refresh token on every call while treating a second use of an
        // already-rotated token as replay -- revoking the whole token family.
        // Two open tabs were therefore enough to log the user out at random.
        // Refresh is now driven solely by the 401 interceptor, on demand.
        it('should not refresh in the background while a user is logged in', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };

            (api.get as AnyMock).mockResolvedValue({
                status: 200,
                data: mockUser,
            });

            (api.post as AnyMock).mockResolvedValue({ data: {} });

            const { result } = renderHook(() => useAuth(), { wrapper });

            await waitFor(() => {
                expect(result.current.user).toEqual(mockUser);
            });

            // Well past the old 10-minute interval, and then some.
            act(() => {
                jest.advanceTimersByTime(60 * 60 * 1000);
            });

            expect(api.post).not.toHaveBeenCalledWith(
                '/auth/refresh',
                expect.anything(),
                expect.anything()
            );
        });

        it('should not call /auth/refresh when user is not logged in', async () => {
            (api.get as AnyMock).mockRejectedValue({
                response: { status: 401 },
                isAxiosError: true,
            });

            (api.post as AnyMock).mockResolvedValue({ data: {} });

            renderHook(() => useAuth(), { wrapper });

            await waitFor(() => {
                expect(api.get).toHaveBeenCalled();
            });

            // Fast-forward 10 minutes
            act(() => {
                jest.advanceTimersByTime(10 * 60 * 1000);
            });

            // Should not call refresh since user is null
            expect(api.post).not.toHaveBeenCalledWith('/auth/refresh', expect.anything(), expect.anything());
        });

        it('should handle refresh errors silently', async () => {
            const mockUser: User = {
                id: 1,
                username: 'testuser',
                is_admin: false,
                is_staff: false,
            };

            (api.get as AnyMock).mockResolvedValue({
                status: 200,
                data: mockUser,
            });

            (api.post as AnyMock).mockRejectedValue(new Error('Refresh failed'));

            const { result } = renderHook(() => useAuth(), { wrapper });

            await waitFor(() => {
                expect(result.current.user).toEqual(mockUser);
            });

            // Fast-forward 10 minutes - should not throw
            await act(async () => {
                jest.advanceTimersByTime(10 * 60 * 1000);
            });

            // User should still be set (error is silent)
            expect(result.current.user).toEqual(mockUser);
        });
    });

    describe('recheck', () => {
        const staff = { id: 1, username: 'ann', is_admin: false, is_staff: true, admin_pages: ['tickets'] };
        const get = api.get as AnyMock;
        const start = async () => {
            get.mockResolvedValue({ status: 200, data: { ...staff } });
            const { result } = renderHook(() => useAuth(), { wrapper: createWrapper() });
            await waitFor(() => expect(result.current.user).toEqual(staff));
            return result;
        };

        it('renders nothing again while the rights are the same, and follows a change', async () => {
            const result = await start();
            const before = result.current.user;
            get.mockResolvedValue({ status: 200, data: { ...staff } });
            await act(() => result.current.recheck());
            expect(result.current.user).toBe(before);
            get.mockResolvedValue({ status: 200, data: { ...staff, admin_pages: [] } });
            await act(() => result.current.recheck());
            expect(result.current.user?.admin_pages).toEqual([]);
        });

        it.each([401, 500])('keeps the person on the page after %s', async status => {
            const result = await start();
            get.mockRejectedValue({ isAxiosError: true, response: { status } });
            await act(() => result.current.recheck());
            expect(result.current.user).toEqual(staff);
        });
    });
});
