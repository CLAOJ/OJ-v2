'use client';

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { Loader2, Play } from 'lucide-react';
import { solutionsKey, useSolutionRefusal } from '@/components/admin/problem-steps/useProblemSolutions';
import { problemSolutionsApi } from '@/lib/problemSolutions';

/** Judges the sample code and the check codes again; useProblemSolutions follows them. */
export function RejudgeButton({ code }: { code: string }) {
    const t = useTranslations('Admin.problemSample');
    const queryClient = useQueryClient();
    const refusal = useSolutionRefusal();
    const run = useMutation({
        mutationFn: () => problemSolutionsApi.run(code),
        onSuccess: all => {
            queryClient.setQueryData(solutionsKey(code), all);
            void queryClient.invalidateQueries({ queryKey: ['admin-problem-detail', code], exact: true });
        },
        onError: error => { toast.error(refusal(error)); },
    });
    return (
        <button
            type="button"
            onClick={() => run.mutate()}
            disabled={run.isPending}
            className="inline-flex min-h-10 items-center gap-2 rounded-lg border bg-card px-4 text-sm font-medium hover:bg-muted disabled:opacity-50 max-sm:min-h-11"
        >
            {run.isPending ? <Loader2 size={16} aria-hidden className="animate-spin" /> : <Play size={16} aria-hidden />}{t('runAgain')}
        </button>
    );
}
