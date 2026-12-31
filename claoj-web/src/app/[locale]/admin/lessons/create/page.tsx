'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { LessonForm } from '@/components/admin/LessonForm';
import { ErrorState } from '@/components/ui/ErrorState';
import { useAdminCourse } from '@/hooks/useAdminCourse';
import { adminLessonApi, type AdminCourse, type AdminLessonStage } from '@/lib/lessons';
import { apiErrorMessage } from '@/lib/apiError';

export default function CreateLessonPage() {
    const t = useTranslations('Admin');
    const { course, error: courseError, refetch: refetchCourses } = useAdminCourse();
    const { data: stages, error: loadError, refetch } = useQuery({
        queryKey: ['admin-lessons', course?.id],
        queryFn: async () => (await adminLessonApi.list(course!.id)).data.stages,
        enabled: !!course,
    });
    const error = courseError ?? loadError;
    // Once the form is shown, a later reload must not take it (and its text) away,
    // nor move it to another course.
    const [form, setForm] = useState<{ course: AdminCourse; stages: AdminLessonStage[] } | null>(null);
    if (course && stages?.length && stages !== form?.stages && (!form || form.course.id === course.id)) setForm({ course, stages });
    const shown = form?.course ?? course;

    return (
        <div className="space-y-6">
            <h1 className="text-3xl font-bold">{t('lessons.createTitle')}</h1>
            {shown && <p className="text-muted-foreground">{t('lessons.courseNamed', { title: shown.title })}</p>}
            {form ? (
                <LessonForm lesson={null} stages={form.stages} courseId={form.course.id} />
            ) : stages ? (
                <p className="text-muted-foreground">{t('lessons.noStages')}</p>
            ) : error ? (
                <ErrorState message={apiErrorMessage(error, t('lessons.loadError'))} onRetry={() => (course ? refetch() : refetchCourses())} />
            ) : (
                <p className="text-muted-foreground">{t('common.loading')}</p>
            )}
        </div>
    );
}
