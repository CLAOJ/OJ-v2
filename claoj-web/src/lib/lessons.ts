import { useQuery } from '@tanstack/react-query';
import { useAuth } from '@/components/providers/AuthProvider';
import api from '@/lib/api';
import type { LessonTracks } from '@/lib/lessonTrack';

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
    /** The reader joined the path; only then is progress shown. */
    enrolled: boolean;
    /** The track the reader follows; one at a time. */
    following: { slug: string; title: string } | null;
    stages: LessonStage[];
    total: number;
    completed: number;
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

export interface LessonRating {
    /** null while there are too few ratings to say anything. */
    average: number | null;
    count: number;
    /** The reader's own stars. */
    mine?: number;
}

export interface CourseStats {
    enrolled: number;
    /** People who completed none, <25%, <50%, <75%, <100% and all lessons; null while there are few people. */
    histogram: number[] | null;
    rating: LessonRating;
}

export interface LessonDetail {
    signed_in: boolean;
    id: number;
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
    rating: LessonRating;
    /** How many visible comments. */
    comments: number;
    prev: LessonLink | null;
    next: LessonLink | null;
}

export const formatStars = (average: number, locale: string) =>
    average.toLocaleString(locale, { minimumFractionDigits: 1, maximumFractionDigits: 1 });

export const lessonApi = {
    path: () => api.get<LearnPath>('/lessons'),
    tracks: () => api.get<LessonTracks>('/lesson-tracks'),
    enroll: () => api.post('/me/learn'),
    unenroll: () => api.delete('/me/learn'),
    follow: (slug: string) => api.put('/me/learn/track', { slug }),
    unfollow: () => api.delete('/me/learn/track'),
    rate: (slug: string, stars: number) => api.put(`/me/lesson/${encodeURIComponent(slug)}/rating`, { stars }),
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


// The JSON of claoj/api/v2/admin_lesson.go.
export interface AdminLessonRow {
    id: number;
    slug: string;
    title: string;
    is_public: boolean;
    author: { id: number; username: string } | null;
    problem_count: number;
    updated_at: string;
}

export interface AdminLessonStage {
    id: number;
    title: string;
    summary: string;
    lessons: AdminLessonRow[];
}

/** `code` and `name` are empty for a problem the viewer may not see. */
export interface AdminLessonProblem {
    problem_id: number;
    code: string;
    name: string;
    is_required: boolean;
}

export interface LessonInput {
    stage_id: number;
    slug: string;
    title: string;
    summary: string;
    content: string;
    /** null credits the caller on create and clears the author on update. */
    author_id: number | null;
    problems: { problem_id: number; is_required: boolean }[];
    /** Ids of the lessons to learn first. */
    requires: number[];
}

export interface AdminLesson extends Omit<LessonInput, 'problems'> {
    id: number;
    author: { id: number; username: string } | null;
    problems: AdminLessonProblem[];
    is_public: boolean;
    published_at: string | null;
    version: number;
}

export interface LessonStats {
    /** Everyone below joined the course; the other counts are among them. */
    enrolled: number;
    started: number;
    completed: number;
    /** Lessons that can be completed, i.e. with a required problem. */
    total: number;
    stages: {
        id: number;
        title: string;
        total: number;
        completed: number;
        lessons: { slug: string; title: string; number: number; required_total: number; completed: number }[];
    }[];
}

export interface LessonTrackInput {
    slug: string;
    title: string;
    summary: string;
    note: string;
    kind: 'exam' | 'topic';
    after_lesson_id: number | null;
    position: number;
    is_public: boolean;
    items: { lesson_id: number; level: number }[];
}

export interface AdminLessonTrack extends LessonTrackInput {
    id: number;
    version: number;
}

export interface AdminLessonTracks {
    tracks: AdminLessonTrack[];
    requires: { lesson_id: number; requires_id: number }[];
}

export type LessonOrder = { id: number; lessons: number[] }[];

export const adminLessonApi = {
    list: () => api.get<{ stages: AdminLessonStage[] }>('/admin/lessons'),
    stats: () => api.get<LessonStats>('/admin/lesson-stats'),
    detail: (id: number) => api.get<AdminLesson>(`/admin/lesson/${id}`),
    create: (data: LessonInput) => api.post<{ id: number }>('/admin/lessons', data),
    update: (id: number, data: LessonInput & { version: number }) =>
        api.patch<{ version: number }>(`/admin/lesson/${id}`, data),
    publish: (id: number) => api.post(`/admin/lesson/${id}/publish`),
    unpublish: (id: number) => api.post(`/admin/lesson/${id}/unpublish`),
    remove: (id: number) => api.delete(`/admin/lesson/${id}`),
    createStage: (data: { title: string; summary: string }) => api.post<{ id: number }>('/admin/lesson-stages', data),
    updateStage: (id: number, data: { title: string; summary: string }) => api.patch(`/admin/lesson-stage/${id}`, data),
    removeStage: (id: number) => api.delete(`/admin/lesson-stage/${id}`),
    tracks: () => api.get<AdminLessonTracks>('/admin/lesson-tracks'),
    createTrack: (data: LessonTrackInput) => api.post<{ id: number }>('/admin/lesson-tracks', data),
    updateTrack: (id: number, data: LessonTrackInput & { version: number }) =>
        api.patch<{ version: number }>(`/admin/lesson-track/${id}`, data),
    removeTrack: (id: number) => api.delete(`/admin/lesson-track/${id}`),
    /** The whole order: every stage and every lesson exactly once. */
    reorder: (stages: LessonOrder) => api.put('/admin/lesson-order', { stages }),
};

/** A lesson URL slug from a title: "Đồ thị cơ bản" -> "do-thi-co-ban". */
export function slugify(title: string): string {
    return title
        .normalize('NFD')
        .replace(/\p{M}/gu, '')
        .toLowerCase()
        .replace(/đ/g, 'd') // đ has no decomposition
        .replace(/[^a-z0-9]+/g, '-')
        .replace(/^-/, '')
        .slice(0, 100)
        .replace(/-$/, '');
}
