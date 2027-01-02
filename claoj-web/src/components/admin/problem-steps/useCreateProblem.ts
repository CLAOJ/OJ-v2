import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import type { ProblemFormData } from '@/components/admin/ProblemForm';
import { useLeaveGuard } from '@/hooks/useLeaveGuard';
import { useRouter } from '@/navigation';
import { adminProblemDataApi } from '@/lib/adminApi';
import { problemFormToCreate } from '@/lib/adminForms';
import { problemRefusal } from '@/lib/problemRefusal';
import type { AdminProblemCreateRequest } from '@/types';

/** A problem that is there, hidden, and lacks the PDF that was chosen for it. */
export interface WithoutPdf {
    code: string;
    file: File;
    why: string;
    /** It is there now, and the next page opens. */
    sent?: boolean;
}

/**
 * Makes a problem, sends the PDF of its statement and leads on. When only the PDF
 * failed, `left` holds it: the problem must not be made again.
 */
export function useCreateProblem(create: (data: AdminProblemCreateRequest) => Promise<string>, editor: boolean) {
    const t = useTranslations('Admin');
    const tForm = useTranslations('Admin.problemForm');
    const router = useRouter();
    const [left, setLeft] = useState<WithoutPdf | null>(null);
    useLeaveGuard(!!left && !left.sent, t('problemForm.pdf.leave'));

    const goOn = (code: string) => {
        toast.success(t('problems.createdNext'));
        router.push(editor ? `/admin/problems/${code}/edit?part=settings` : `/problem/${code}`);
    };
    const send = async (code: string, file: File) => {
        try {
            await adminProblemDataApi.uploadPdf(code, file);
        } catch (error) {
            setLeft({ code, file, why: problemRefusal(error, tForm, tForm('pdf.notSent')).message });
            return;
        }
        setLeft(was => was && { ...was, sent: true });
        goOn(code);
    };
    const made = useMutation({
        mutationFn: async ({ data, file }: { data: ProblemFormData; file?: File }) => {
            const code = await create(problemFormToCreate(data));
            if (file) await send(code, file);
            else goOn(code);
        },
    });
    const again = useMutation({ mutationFn: ({ code, file }: WithoutPdf) => send(code, file) });
    return {
        /** Rejects when no problem was made. */
        submit: (data: ProblemFormData, _saved: ProblemFormData, file?: File) => made.mutateAsync({ data, file }),
        isPending: made.isPending,
        left,
        again: () => { if (left) again.mutate(left); },
        sending: again.isPending || !!left?.sent,
    };
}
