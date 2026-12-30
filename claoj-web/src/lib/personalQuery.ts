import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useAuth } from '@/components/providers/AuthProvider';
import api from '@/lib/api';

/**
 * A read that starts from the server's anonymous copy and, for a signed-in
 * reader, refetches with their progress. `personal` is false while the data is
 * a guest's, so its zeros are never shown as the reader's.
 * `keepPrevious` shows the last answer while the one for a new key loads.
 */
export function usePersonalQuery<T extends { signed_in: boolean }>(
    key: readonly unknown[],
    fetch: () => Promise<{ data: T }>,
    initial: T | null,
    { keepPrevious = false, gcTime }: { keepPrevious?: boolean; gcTime?: number } = {},
) {
    const { user, loading } = useAuth();
    const query = useQuery({
        queryKey: [...key, user?.username ?? null],
        queryFn: async () => {
            const { data } = await fetch();
            if (!user || data.signed_in) return data;
            // An expired access token is answered as a guest, not with a 401. This
            // call does get the 401, which refreshes the session; then read once more.
            try {
                await api.get('/user/me', { _skipAuthRedirect: true } as object);
            } catch {
                return data;
            }
            return (await fetch()).data;
        },
        initialData: user ? undefined : initial ?? undefined,
        // Until the reader is known, a request would be a guest's and be sent again.
        enabled: !loading,
        placeholderData: keepPrevious ? keepPreviousData : undefined,
        ...(gcTime === undefined ? {} : { gcTime }),
        // Progress changes with every submission.
        staleTime: user ? 0 : 5 * 60 * 1000,
    });
    const data = query.data ?? initial;
    return {
        data,
        personal: !!user && !!query.data?.signed_in,
        guest: !user && !loading,
        /** The data is still that of the previous key (not just of a guest). */
        stale: query.isPlaceholderData && (!user || !!data?.signed_in),
        error: query.error,
        retry: () => { query.refetch(); },
    };
}
