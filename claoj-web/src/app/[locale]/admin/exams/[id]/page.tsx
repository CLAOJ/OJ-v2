'use client';

import { useTranslations } from 'next-intl';
import { useParams, useSearchParams } from 'next/navigation';
import { useQuery } from '@tanstack/react-query';
import { ExamForm } from '@/components/admin/ExamForm';
import { useAuth } from '@/components/providers/AuthProvider';
import { ErrorState } from '@/components/ui/ErrorState';
import { adminExamApi } from '@/lib/exams';
import { hasPerm } from '@/lib/permissions';
import { suggestionApi } from '@/lib/suggestions';
import { Link } from '@/navigation';

/** `/admin/exams/new` or `/admin/exams/<id>`, filled in from `?suggestion=<key>` if there is one. */
export default function EditExamPage() {
    const t = useTranslations('Admin');
    const canPublish = hasPerm(useAuth().user, 'judge.publish_exam');
    const { id } = useParams<{ id: string }>();
    const key = useSearchParams().get('suggestion');
    const isNew = id === 'new';
    // Read once per visit: the form owns the text and the version from here on.
    const { data, error, refetch } = useQuery({
        queryKey: ['admin-exam', id, key],
        queryFn: async () => {
            const [exam, list] = await Promise.all([
                isNew ? null : adminExamApi.detail(Number(id)),
                // The list of exams is not for who only edits the draft of a suggestion.
                key ? adminExamApi.suggestions() : { data: await suggestionApi.examChoices() },
            ]);
            const found = 'dismissed' in list.data ? [...list.data.data, ...list.data.dismissed].find(s => s.key === key) : undefined;
            const suggestion = found && (found.exam ? String(found.exam.id) === id : isNew) ? found : undefined;
            return { exam: exam?.data ?? null, suggestion, categories: list.data.categories, places: list.data.places };
        },
        gcTime: 0,
        staleTime: Infinity,
    });
    const missing = (error as { response?: { status?: number } } | null)?.response?.status === 404;

    return (
        <div className="space-y-6">
            <h1 className="text-3xl font-bold">{t(isNew ? 'exams.new' : 'exams.edit')}</h1>
            {data ? (
                <>
                    {key && !data.suggestion && <p className="rounded-md border bg-muted/40 px-4 py-3 text-sm">{t('exams.suggestionGone')}</p>}
                    <ExamForm key={id} {...data} canPublish={canPublish} />
                </>
            ) : missing ? (
                <div className="space-y-2 rounded-lg border bg-muted/40 p-4">
                    <p>{t('exams.missing')}</p>
                    <Link href="/admin/exams" className="text-primary underline">{t('common.back')}</Link>
                </div>
            ) : error ? <ErrorState message={t('exams.loadError')} onRetry={() => refetch()} />
                : <p className="text-muted-foreground">{t('common.loading')}</p>}
        </div>
    );
}
