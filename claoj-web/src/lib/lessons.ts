import api from '@/lib/api';
import type { LessonTracks } from '@/lib/lessonTrack';
import { usePersonalQuery } from '@/lib/personalQuery';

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

export interface NumberedLesson extends LessonLink {
    number: number;
}

export interface Course {
    slug: string;
    title: string;
    summary: string;
    /** Published lessons; `total` counts only those with something to solve. */
    lessons: number;
    first: NumberedLesson | null;
    /** null until the reader joins. */
    enrolled_at: string | null;
    /** The reader follows a track of the course. */
    following: boolean;
    total: number;
    completed: number;
    next: NumberedLesson | null;
}

export interface Courses {
    signed_in: boolean;
    courses: Course[];
}

export interface LearnPath {
    course: { slug: string; title: string; summary: string };
    signed_in: boolean;
    /** The reader joined the course; only then is progress shown. */
    enrolled: boolean;
    /** The track the reader follows; one at a time in each course. */
    following: { slug: string; title: string } | null;
    stages: LessonStage[];
    total: number;
    completed: number;
    next: NumberedLesson | null;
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
    course: { slug: string; title: string };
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
    courses: () => api.get<Courses>('/courses'),
    path: (course: string) => api.get<LearnPath>('/lessons', { params: { course } }),
    tracks: () => api.get<LessonTracks>('/lesson-tracks'),
    enroll: (course: string) => api.post('/me/learn', undefined, { params: { course } }),
    unenroll: (course: string) => api.delete('/me/learn', { params: { course } }),
    follow: (slug: string) => api.put('/me/learn/track', { slug }),
    unfollow: (course: string) => api.delete('/me/learn/track', { params: { course } }),
    rate: (slug: string, stars: number) => api.put(`/me/lesson/${encodeURIComponent(slug)}/rating`, { stars }),
    detail: (slug: string) => api.get<LessonDetail>(`/lesson/${encodeURIComponent(slug)}`),
};

/** A lesson read with the reader's progress; see usePersonalQuery. */
export const useLessonQuery = <T extends { signed_in: boolean }>(key: string, fetch: () => Promise<{ data: T }>, initial: T | null) =>
    usePersonalQuery(['lessons', key], fetch, initial);

/** Where a newcomer starts: the first lesson of the only course that has any, or the list to choose from. */
export function learnStart(courses: Course[]): { lesson: NumberedLesson } | 'choose' | null {
    const firsts = courses.flatMap((c) => c.first ?? []);
    return firsts.length > 1 ? 'choose' : firsts.length === 1 ? { lesson: firsts[0] } : null;
}

/** The course to continue: joined, not finished, and of those the one joined last. */
export function currentCourse(courses: Course[]): Course | null {
    const joinedAt = (c: Course) => Date.parse(c.enrolled_at ?? '');
    const open = courses.filter((c) => c.enrolled_at && c.next);
    return open.sort((a, b) => joinedAt(b) - joinedAt(a))[0] ?? null;
}

// The JSON of claoj/api/v2/admin_course.go.
export interface CourseInput {
    slug: string;
    title: string;
    summary: string;
    position: number;
    is_public: boolean;
}

export interface AdminCourse extends CourseInput {
    id: number;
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
    course_id: number;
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
    courses: () => api.get<{ courses: AdminCourse[] }>('/admin/courses'),
    createCourse: (data: CourseInput) => api.post<{ id: number }>('/admin/courses', data),
    updateCourse: (id: number, data: CourseInput) => api.patch(`/admin/course/${id}`, data),
    removeCourse: (id: number) => api.delete(`/admin/course/${id}`),
    list: (course: number) => api.get<{ stages: AdminLessonStage[] }>('/admin/lessons', { params: { course } }),
    stats: (course: number) => api.get<LessonStats>('/admin/lesson-stats', { params: { course } }),
    detail: (id: number) => api.get<AdminLesson>(`/admin/lesson/${id}`),
    create: (data: LessonInput) => api.post<{ id: number }>('/admin/lessons', data),
    update: (id: number, data: LessonInput & { version: number }) =>
        api.patch<{ version: number }>(`/admin/lesson/${id}`, data),
    publish: (id: number) => api.post(`/admin/lesson/${id}/publish`),
    unpublish: (id: number) => api.post(`/admin/lesson/${id}/unpublish`),
    remove: (id: number) => api.delete(`/admin/lesson/${id}`),
    createStage: (data: { title: string; summary: string; course_id: number }) => api.post<{ id: number }>('/admin/lesson-stages', data),
    updateStage: (id: number, data: { title: string; summary: string }) => api.patch(`/admin/lesson-stage/${id}`, data),
    removeStage: (id: number) => api.delete(`/admin/lesson-stage/${id}`),
    tracks: (course: number) => api.get<AdminLessonTracks>('/admin/lesson-tracks', { params: { course } }),
    createTrack: (data: LessonTrackInput & { course_id: number }) => api.post<{ id: number }>('/admin/lesson-tracks', data),
    updateTrack: (id: number, data: LessonTrackInput & { version: number }) =>
        api.patch<{ version: number }>(`/admin/lesson-track/${id}`, data),
    removeTrack: (id: number) => api.delete(`/admin/lesson-track/${id}`),
    /** The whole order of a course: every stage and every lesson exactly once. */
    reorder: (course: number, stages: LessonOrder) => api.put('/admin/lesson-order', { course_id: course, stages }),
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
