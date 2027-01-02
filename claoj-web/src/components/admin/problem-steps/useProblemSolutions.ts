import { useEffect, useRef } from 'react';
import { useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { apiErrorMessage } from '@/lib/apiError';
import { problemSolutionsApi, type ProblemSolutions } from '@/lib/problemSolutions';
import type { AdminProblemDetail } from '@/types';

/** Below the key of the problem: whatever makes that old makes the runs old too. */
export const solutionsKey = (code: string) => ['admin-problem-detail', code, 'solutions'];

/** Tests, checker or codes are other ones now: whatever tells how the problem stands is read again. */
export function problemChanged(queryClient: QueryClient, code: string) {
    for (const queryKey of [['admin-problem-detail', code], ['problem-check', code], ['admin-problems']]) void queryClient.invalidateQueries({ queryKey });
}

const runs = (all?: ProblemSolutions) => !!all?.data.some(s => s.state === 'running');

/**
 * The sample code and the check codes, followed while they run; the problem is read
 * again when they come to an end. Without `always` they are only asked for while they run.
 */
export function useProblemSolutions(problem: Pick<AdminProblemDetail, 'code' | 'sample'>, always = false) {
    const { code } = problem;
    const queryClient = useQueryClient();
    const wanted = (all?: ProblemSolutions) => always || problem.sample === 'running' || runs(all);
    const query = useQuery({
        queryKey: solutionsKey(code),
        queryFn: () => problemSolutionsApi.list(code),
        enabled: q => wanted(q.state.data),
        refetchInterval: q => runs(q.state.data) ? 1500 : false,
    });

    // The bar shows the state of the sample code as the problem has it.
    const { data } = query;
    const state = data && (data.data.find(s => s.is_main)?.state ?? 'none');
    const running = runs(data);
    const ran = useRef(running);
    useEffect(() => {
        const ended = ran.current && !running;
        ran.current = running;
        if (ended) {
            for (const queryKey of [['problem-check', code], ['admin-problems']]) void queryClient.invalidateQueries({ queryKey });
        }
        if (ended || (wanted(data) && state && state !== problem.sample)) void queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', code], exact: true });
        // eslint-disable-next-line react-hooks/exhaustive-deps -- only when a code changes its state
    }, [state, running]);
    return query;
}

/** Why a code could not be saved or judged, in words. */
export function useSolutionRefusal() {
    const t = useTranslations('Admin.problemSample');
    const tRestriction = useTranslations('Restriction');
    return (error: unknown) => {
        const reason = (error as { response?: { data?: { code?: string } } }).response?.data?.code;
        return reason && t.has(`refusals.${reason}`) ? t(`refusals.${reason}`) : apiErrorMessage(error, t('tryAgain'), tRestriction);
    };
}
