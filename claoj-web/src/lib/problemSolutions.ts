import api from '@/lib/api';
import type { SampleState } from '@/types';

export type Expected = 'AC' | 'WA' | 'TLE';

export interface SolutionRun {
    status: string;
    /** The worst result of a test, or how the run ended; empty while it runs. */
    result: string;
    slowest: number;
    slowest_case: number;
    memory: number;
    first_failed: number;
    passed: number;
    total: number;
    error: string;
    finished_at: string | null;
    cases: { case: number; batch: number | null; status: string; time: number; memory: number; feedback: string }[];
}

/** A code that the setters keep with a problem: the sample code or a check code. */
export interface ProblemSolution {
    id: number;
    is_main: boolean;
    name: string;
    language: { id: number; key: string; name: string };
    source: string;
    expected: Expected;
    version: number;
    state: SampleState;
    time_limit: number;
    memory_limit: number; // KB
    run: SolutionRun | null;
}

export interface ProblemSolutions {
    data: ProblemSolution[];
    /** What a code can be in. */
    languages: { id: number; key: string; name: string }[];
}

export interface SolutionInput {
    is_main?: boolean;
    name: string;
    language_id: number;
    source: string;
    expected: Expected;
    version?: number;
}

/** How many check codes a problem has room for (claoj/service/solution). */
export const MAX_CHECKS = 5;

const url = (code: string) => `/admin/problem/${encodeURIComponent(code)}/solution`;

export const problemSolutionsApi = {
    list: (code: string) => api.get<ProblemSolutions>(`${url(code)}s`).then(r => r.data),
    add: (code: string, input: SolutionInput) => api.post<ProblemSolutions>(`${url(code)}s`, input).then(r => r.data),
    change: (code: string, id: number, input: SolutionInput) => api.patch<ProblemSolutions>(`${url(code)}/${id}`, input).then(r => r.data),
    remove: (code: string, id: number) => api.delete<ProblemSolutions>(`${url(code)}/${id}`).then(r => r.data),
    /** All of them without ids. */
    run: (code: string, ids: number[] = []) => api.post<ProblemSolutions>(`${url(code)}s/run`, { ids }).then(r => r.data),
};

/** Seconds as people read them: three decimals at most. */
export const seconds = (value: number) => Math.round(value * 1000) / 1000;
