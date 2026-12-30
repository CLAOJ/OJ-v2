import { useEffect } from 'react';
import { useQuery, useQueryClient, type QueryKey } from '@tanstack/react-query';
import { useAuth } from '@/components/providers/AuthProvider';
import api from '@/lib/api';
import { clockOffset } from '@/lib/contestView';
import { toLocalEnd } from '@/lib/examAttempts';
import type { ContestDetail } from '@/types';

/** The contest someone is in now (v2.MyContest in claoj/api/v2/contest_join.go). */
export interface ActiveContest {
    key: string;
    name: string;
    virtual: boolean;
    spectating: boolean;
    /** Other pages are closed until the end. */
    strict: boolean;
    delayed_results: boolean;
    /** They may ask the organizers. */
    use_clarifications?: boolean;
    started_at: string;
    ends_at: string;
    /** Codes, in the contest's order. */
    problems: string[];
}

/** What the ['contest', key] query holds. */
export async function fetchContest(key: string): Promise<ContestDetail> {
    const { data } = await api.get<ContestDetail>(`/contest/${key}`);
    return { ...data, clock: clockOffset(data.now) };
}

export const CURRENT_CONTEST = ['contest-running'];

export const contestHome = (c: Pick<ActiveContest, 'key'>) => `/contest/${c.key}`;

/** The reader's active contest; undefined until that is known, null for none. */
export function useActiveContest() {
    const { user } = useAuth();
    const { data } = useQuery({
        queryKey: [...CURRENT_CONTEST, user?.username],
        queryFn: async () => {
            const { now, contest } = (await api.get<{ now: string; contest: ActiveContest | null }>('/me/contest')).data;
            return contest && toLocalEnd(now, contest);
        },
        enabled: !!user,
        staleTime: 30_000,
        // They may leave on another device, and an organizer may move the end.
        refetchInterval: query => (query.state.data ? 60_000 : false),
        refetchOnWindowFocus: true,
    });
    return user ? data : null;
}

/**
 * Asks the server again when the time is up; it decides. At a random moment in
 * the next 3 seconds, as a contest ends for everyone at once.
 */
export function useAskAtEnd(localEnd: number | undefined, queryKey: QueryKey) {
    const queryClient = useQueryClient();
    useEffect(() => {
        if (localEnd === undefined) return;
        const timer = setTimeout(() => queryClient.invalidateQueries({ queryKey }),
            // A timer cannot be longer than this; the query asks every minute anyway.
            Math.min(2 ** 31 - 1, Math.max(1000, localEnd - Date.now() + 500 + Math.random() * 3000)));
        return () => clearTimeout(timer);
        // eslint-disable-next-line react-hooks/exhaustive-deps -- the key is a constant
    }, [localEnd, queryClient]);
}
