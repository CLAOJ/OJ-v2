'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import api from '@/lib/api';

export type NewAchievements = { count: number; keys: string[] };

const KEY = ['achievements', 'new'];

/** The signed-in user's unlocks and level-ups not seen yet. */
export function useNewAchievements(enabled = true) {
    return useQuery({
        queryKey: KEY,
        queryFn: async () => (await api.get<NewAchievements>('/me/achievements/new')).data,
        enabled,
        staleTime: 60_000,
        refetchInterval: 5 * 60_000,
    });
}

/**
 * Claims everything new (opening one's own Achievements tab). The keys passed
 * to mutate stay readable as `variables`, to keep those badges highlighted.
 */
export function useMarkAchievementsSeen() {
    const queryClient = useQueryClient();
    return useMutation<unknown, Error, string[]>({
        mutationFn: () => api.post('/me/achievements/seen'),
        onSuccess: () => queryClient.setQueryData<NewAchievements>(KEY, { count: 0, keys: [] }),
    });
}
