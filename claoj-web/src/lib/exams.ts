import api from '@/lib/api';
import type { ExamCutoff } from '@/lib/examAttempts';

// The JSON of claoj/api/v2/exam.go.
export interface ExamListItem {
    slug: string;
    name: string;
    category: { slug: string; name: string };
    year: number;
    date: string | null;
    scope: '' | 'province' | 'national' | 'international';
    place: { code: string; name: string } | null;
    /** Problems the reader may see; every other number below covers only these. */
    problem_count: number;
    /** Problems the real exam had, if known. */
    original_count: number | null;
    solved_count: number;
    /** People who sat it for at least a quarter of its time. Absent from an API older than this page. */
    taker_count?: number;
    points_min: number;
    points_max: number;
}

export interface ExamList {
    signed_in: boolean;
    data: ExamListItem[];
    total: number;
    categories: { slug: string; name: string; count: number; first_year: number; last_year: number }[];
    years: { year: number; count: number }[];
    places: { code: string; name: string; count: number; merged_into: string }[];
}

export interface ExamProblem {
    id: number;
    code: string;
    name: string;
    /** 0 when the exam has no days. */
    day: number;
    points: number;
    /** In the exam; null when the editor gave none (then 100 counts). */
    max_score: number | null;
    ac_rate: number;
    user_count: number;
    has_editorial: boolean;
    is_solved: boolean;
    is_attempted: boolean;
}

export interface ExamDetail extends ExamListItem {
    signed_in: boolean;
    duration: number | null;
    source: string;
    note: string;
    cutoffs: ExamCutoff[];
    problems: ExamProblem[];
}

/** By problem code. */
export type ExamTopics = Record<string, { slug: string; name: string }[]>;

export interface ProblemExam {
    slug: string;
    name: string;
    problems: { code: string; name: string }[];
}

/** The filters that the address of /exams may hold, besides `page`. */
export const EXAM_FILTERS = ['search', 'category', 'year', 'place', 'sort'] as const;
export const EXAM_PAGE_SIZE = 20;

export const examApi = {
    /** `query` as made by buildListQuery. */
    list: (query: string) => api.get<ExamList>(`/exams${query}`),
    detail: (slug: string) => api.get<ExamDetail>(`/exam/${encodeURIComponent(slug)}`),
    topics: (slug: string) => api.get<{ data: ExamTopics }>(`/exam/${encodeURIComponent(slug)}/topics`),
    ofProblem: (code: string) => api.get<{ data: ProblemExam[]; signed_in: boolean }>(`/problem/${encodeURIComponent(code)}/exams`),
};

/** Consecutive problems of the same day; one group when the exam has no days. */
export function groupByDay<T extends { day: number }>(problems: T[]): { day: number; problems: T[] }[] {
    const days: { day: number; problems: T[] }[] = [];
    for (const p of problems) {
        const last = days[days.length - 1];
        if (last?.day === p.day) last.problems.push(p);
        else days.push({ day: p.day, problems: [p] });
    }
    return days;
}

/** The day of an exam, "2025-06-06", in the reader's language and in no time zone. */
export const formatExamDate = (date: string, locale: string) =>
    new Date(`${date}T00:00:00Z`).toLocaleDateString(locale, { timeZone: 'UTC', year: 'numeric', month: 'long', day: 'numeric' });

// The way back from an exam goes to the list as the reader left it.
const LAST_LIST = 'exams-list';
export function rememberExamList(query: string) {
    try { sessionStorage.setItem(LAST_LIST, query); } catch { /* storage is off: the plain list will do */ }
}
export function lastExamList(): string {
    try { return `/exams${sessionStorage.getItem(LAST_LIST) ?? ''}`; } catch { return '/exams'; }
}

// The JSON of claoj/api/v2/admin_exam.go and exam_suggestion.go.
export interface ExamCategory {
    id: number;
    slug: string;
    name: string;
}

export interface ExamPlace {
    code: string;
    name: string;
    /** Name of the present province, for a former one. */
    merged_into: string;
}

export interface ExamChoices {
    categories: ExamCategory[];
    places: ExamPlace[];
}

export interface AdminExamRow {
    id: number;
    slug: string;
    name: string;
    category_id: number;
    year: number;
    place: string;
    is_public: boolean;
    problem_count: number;
    original_count: number | null;
    updated_at: string;
}

/** `code` and `name` are empty for a problem the editor may not see. */
export interface AdminExamProblem {
    problem_id: number;
    day: number;
    max_score?: number | null;
    code: string;
    name: string;
    /** Left out for a problem that was just added. */
    is_public?: boolean;
}

export interface ExamFields {
    name: string;
    slug: string;
    category_id: number;
    year: number;
    date: string | null;
    scope: ExamListItem['scope'];
    place: string;
    duration: number | null;
    source: string;
    note: string;
    original_count: number | null;
    cutoffs: ExamCutoff[];
    is_public: boolean;
}

export interface ExamInput extends ExamFields {
    problems: { problem_id: number; day: number; max_score: number | null }[];
}

export interface AdminExam extends ExamFields {
    id: number;
    version: number;
    problems: AdminExamProblem[];
}

export interface ExamSuggestion {
    key: string;
    name: string;
    /** null when the names of the problems do not tell; so for `year`. */
    category_id: number | null;
    year: number | null;
    scope: ExamListItem['scope'];
    place: string;
    problems: { problem_id: number; code: string; name: string; day: number }[];
    /** The exam to add the problems to; null suggests a new one. */
    exam: { id: number; name: string; is_public: boolean } | null;
}

export interface ExamSuggestions extends ExamChoices {
    data: ExamSuggestion[];
    dismissed: ExamSuggestion[];
    unmatched: { problem_id: number; code: string; name: string; group: string }[];
}

type CategoryInput = { name: string; slug: string };

export const adminExamApi = {
    list: () => api.get<ExamChoices & { data: AdminExamRow[] }>('/admin/exams'),
    detail: (id: number) => api.get<AdminExam>(`/admin/exam/${id}`),
    create: (data: ExamInput) => api.post<{ id: number }>('/admin/exams', data),
    update: (id: number, data: ExamInput & { version: number }) => api.patch<{ version: number }>(`/admin/exam/${id}`, data),
    remove: (id: number) => api.delete(`/admin/exam/${id}`),
    createCategory: (data: CategoryInput) => api.post<{ id: number }>('/admin/exam-categories', data),
    updateCategory: (id: number, data: CategoryInput) => api.patch(`/admin/exam-category/${id}`, data),
    removeCategory: (id: number) => api.delete(`/admin/exam-category/${id}`),
    /** Every category exactly once. */
    orderCategories: (ids: number[]) => api.put('/admin/exam-category-order', { ids }),
    suggestions: () => api.get<ExamSuggestions>('/admin/exam-suggestions'),
    dismiss: (key: string) => api.post('/admin/exam-suggestions/dismiss', { key }),
    restore: (key: string) => api.post('/admin/exam-suggestions/restore', { key }),
};

/**
 * Moves a problem one step. Across the edge of a day it changes the day and
 * keeps its place, so days stay in order.
 */
export function moveExamProblem<T extends { day: number }>(problems: T[], i: number, by: 1 | -1): T[] {
    const j = i + by;
    if (j < 0 || j >= problems.length) return problems;
    const next = [...problems];
    if (next[i].day !== next[j].day) next[i] = { ...next[i], day: next[j].day };
    else [next[i], next[j]] = [next[j], next[i]];
    return next;
}

/** The problems with days (all from 1) or without (all 0), in the order of their days. */
export const withDays = <T extends { day: number }>(problems: T[], days: boolean): T[] =>
    problems.map(p => ({ ...p, day: days ? p.day || 1 : 0 })).sort((a, b) => a.day - b.day);
