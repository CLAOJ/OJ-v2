import api from '@/lib/api';
import { parseStatement } from '@/lib/statement';
import type { AdminProblemDetail, Missing, SampleState } from '@/types';
import type { Part } from '@/lib/problemSteps';
import type { Expected } from '@/lib/problemSolutions';

type Example = { input: string; output: string };

/** What the setters may want to look at (claoj/api/v2/admin/problem_check.go). */
export type CheckRemark =
    | { code: 'sample'; state: SampleState }
    | { code: 'check_code'; name: string; expected?: Expected; result?: string; state?: SampleState }
    | { code: 'time_limit'; slowest: number; limit: number; propose?: number; language?: number }
    | { code: 'examples'; examples: number[] }
    | { code: 'same_input' | 'empty_tests'; tests: string[] }
    | { code: 'points'; points?: number };

export interface ProblemCheck {
    missing: Missing[];
    remarks: CheckRemark[];
    /** Looked at, and nothing found. */
    checked: CheckRemark['code'][];
    skipped: CheckRemark['code'][];
}

/** Where each remark can be dealt with. */
export const REMARK_PART: Record<CheckRemark['code'], Part> = {
    sample: 'sample', check_code: 'sample', time_limit: 'settings', examples: 'tests', same_input: 'tests', empty_tests: 'tests', points: 'settings',
};

/** The examples of the stored statement; null when there are none that can be read, as in a PDF. */
export function examplesOf(problem: Pick<AdminProblemDetail, 'description' | 'is_full_markup'>): Example[] | null {
    const examples = problem.is_full_markup ? [] : parseStatement(problem.description)?.parts.examples ?? [];
    return examples.length ? examples.map(({ input, output }) => ({ input, output })) : null;
}

const url = (code: string) => `/admin/problem/${encodeURIComponent(code)}`;

export const problemCheckApi = {
    check: (code: string, examples: Example[] | null) => api.post<ProblemCheck>(`${url(code)}/check`, { examples }).then(r => r.data),
    addExamples: (code: string, examples: Example[], subtask?: number) =>
        api.post<{ added: number; judge_synced: boolean; judge_sync_error?: string }>(`${url(code)}/data/examples`, { examples, subtask }).then(r => r.data),
};
