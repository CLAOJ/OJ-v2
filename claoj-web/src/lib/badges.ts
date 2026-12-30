import { useQuery } from '@tanstack/react-query';
import { useAuth } from '@/components/providers/AuthProvider';
import api from '@/lib/api';

/** What waits for the signed-in person (claoj/api/v2/badges.go). */
export interface Badges {
    /** Every item once, also one that shows in two places. */
    total: number;
    /** Unseen answers to problems and exams they suggested. */
    suggestions: number;
    /** To organizations, not answered yet. */
    invitations: number;
    /** Unseen answers to their requests for a new organization. */
    organization_requests: number;
    /** Those they run. */
    organizations: { id: number; slug: string; requests: number; questions: number; decisions: number }[];
    /** Questions in contests of theirs outside organizations they run. */
    contests: { key: string; name: string; questions: number }[];
}

export const BADGES_KEY = ['me-badges'];

export function useBadges(enabled = true) {
    const { user } = useAuth();
    return useQuery({
        queryKey: BADGES_KEY,
        queryFn: async () => (await api.get<Badges>('/me/badges')).data,
        enabled: enabled && !!user,
        staleTime: 30_000,
        refetchOnWindowFocus: true,
        retry: false,
    }).data;
}

export const waitingIn = (org?: Badges['organizations'][number]) => (org ? org.requests + org.questions + org.decisions : 0);
