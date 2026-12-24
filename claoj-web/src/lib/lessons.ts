import { useQuery } from '@tanstack/react-query';
import { useAuth } from '@/components/providers/AuthProvider';
import api from '@/lib/api';

// The JSON of claoj/api/v2/lesson.go.
export interface LessonItem {
    slug: string;
    title: string;
    summary: string;
    number: number;
    required_total: number;
    required_solved: number;
    is_complete: boolean;
}

export interface LessonStage {
    id: number;
    title: string;
    summary: string;
    lessons: LessonItem[];
}

export interface LessonLink {
    slug: string;
    title: string;
}

export interface LearnPath {
    signed_in: boolean;
    stages: LessonStage[];
    total: number;
    completed: number;
    solved_count: number;
    next: (LessonLink & { number: number }) | null;
}

export interface LessonProblem {
    code: string;
    name: string;
    points: number;
    is_required: boolean;
    is_solved: boolean;
    has_editorial: boolean;
}

export interface LessonDetail {
    signed_in: boolean;
    slug: string;
    title: string;
    summary: string;
    content: string;
    number: number;
    is_complete: boolean;
    updated_at: string;
    author: string | null;
    stage: { id: number; title: string };
    problems: LessonProblem[];
    prev: LessonLink | null;
    next: LessonLink | null;
}

export const lessonApi = {
    path: () => api.get<LearnPath>('/lessons'),
    detail: (slug: string) => api.get<LessonDetail>(`/lesson/${encodeURIComponent(slug)}`),
};

/**
 * A lesson read that starts from the server's anonymous copy and, for a signed-in
 * reader, refetches with their progress. `personal` is false while the data is
 * a guest's, so its zeros are never shown as the reader's.
 */
export function useLessonQuery<T extends { signed_in: boolean }>(key: string, fetch: () => Promise<{ data: T }>, initial: T | null) {
    const { user, loading } = useAuth();
    const query = useQuery({
        queryKey: ['lessons', key, user?.username ?? null],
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
        // Progress changes with every submission.
        staleTime: user ? 0 : 5 * 60 * 1000,
    });
    return {
        data: query.data ?? initial,
        personal: !!user && !!query.data?.signed_in,
        guest: !user && !loading,
        error: query.error,
        retry: () => { query.refetch(); },
    };
}
