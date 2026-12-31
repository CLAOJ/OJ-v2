'use client';

import { useTranslations } from 'next-intl';
import { useParams } from 'next/navigation';
import { useQuery } from '@tanstack/react-query';
import { LessonForm } from '@/components/admin/LessonForm';
import { ErrorState } from '@/components/ui/ErrorState';
import { useAuth } from '@/components/providers/AuthProvider';
import { adminLessonApi } from '@/lib/lessons';
import { apiErrorMessage } from '@/lib/apiError';
import { hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';

export default function EditLessonPage() {
    const t = useTranslations('Admin');
    const { user } = useAuth();
    const id = Number(useParams().id);
    // Read once per visit: the form owns the text and the version from here on,
    // and a cached copy would save with a version that is already behind.
    const lesson = useQuery({
        queryKey: ['admin-lesson', id],
        queryFn: async () => (await adminLessonApi.detail(id)).data,
        gcTime: 0,
        staleTime: Infinity,
    });
    const courseId = lesson.data?.course_id;
    const stages = useQuery({
        queryKey: ['admin-lessons', courseId],
        queryFn: async () => (await adminLessonApi.list(courseId!)).data.stages,
        enabled: courseId !== undefined,
        staleTime: 0,
    });
    const error = lesson.error ?? stages.error;
    const locked = lesson.data?.is_public && !hasPerm(user, 'judge.publish_lesson');

    return (
        <div className="space-y-6">
            <h1 className="text-3xl font-bold">{t('lessons.editTitle')}</h1>
            {lesson.data && stages.data && stages.isFetchedAfterMount ? (
                locked ? (
                    <div className="rounded-lg border bg-muted/40 p-4 space-y-2">
                        <p className="font-medium">{lesson.data.title}</p>
                        <p>{t('lessons.liveLocked')}</p>
                        <Link href={`/admin/lessons?khoa=${courseId}`} className="text-primary underline">{t('common.back')}</Link>
                    </div>
                ) : (
                    <LessonForm key={id} lesson={lesson.data} stages={stages.data} courseId={lesson.data.course_id} />
                )
            ) : error ? (
                <ErrorState
                    message={apiErrorMessage(error, t('lessons.loadError'))}
                    onRetry={() => (lesson.data ? stages.refetch() : lesson.refetch())}
                />
            ) : (
                <p className="text-muted-foreground">{t('common.loading')}</p>
            )}
        </div>
    );
}
