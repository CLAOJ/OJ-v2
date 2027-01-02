import { apiErrorMessage } from '@/lib/apiError';
import type { ProblemFormData } from '@/components/admin/ProblemForm';

type Translate = { (key: string, values?: Record<string, string>): string; has: (key: string) => boolean };

/** The fields that a refusal can name (claoj/api/v2/problem_refusal.go), in the order of the form. */
export const FORM_FIELDS = ['name', 'code', 'description', 'points', 'time_limit', 'memory_limit', 'source', 'date', 'og_image', 'pdf_url', 'language_limits'] as const satisfies readonly (keyof ProblemFormData)[];
export type FormField = typeof FORM_FIELDS[number];

/** Why the server did not save a problem, and at which field of the form that belongs. */
export function problemRefusal(error: unknown, t: Translate, fallback: string): { field?: FormField; message: string } {
    const data = (error as { response?: { data?: { code?: unknown; field?: unknown; prefix?: unknown } } })?.response?.data;
    const key = `refusals.${data?.code}`;
    return {
        field: FORM_FIELDS.find(f => f === data?.field),
        message: typeof data?.code === 'string' && t.has(key) ? t(key, { prefix: String(data.prefix ?? '') }) : apiErrorMessage(error, fallback),
    };
}
