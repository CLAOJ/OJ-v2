'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { LessonForm } from '@/components/admin/LessonForm';
import { ErrorState } from '@/components/ui/ErrorState';
import { adminLessonApi } from '@/lib/lessons';
import { apiErrorMessage } from '@/lib/apiError';

export default function CreateLessonPage() {
    const t = useTranslations('Admin');
    const { data: stages, error, refetch } = useQuery({
        queryKey: ['admin-lessons'],
        queryFn: async () => (await adminLessonApi.list()).data.stages,
    });
    // Once the form is shown, a later reload must not take it (and its text) away.
    const [formStages, setFormStages] = useState(stages);
    if (stages?.length && stages !== formStages) setFormStages(stages);

    return (
        <div className="space-y-6">
            <h1 className="text-3xl font-bold">{t('lessons.createTitle')}</h1>
            {formStages?.length ? (
                <LessonForm lesson={null} stages={formStages} />
            ) : stages ? (
                <p className="text-muted-foreground">{t('lessons.noStages')}</p>
            ) : error ? (
                <ErrorState message={apiErrorMessage(error, t('lessons.loadError'))} onRetry={() => refetch()} />
            ) : (
                <p className="text-muted-foreground">{t('common.loading')}</p>
            )}
        </div>
    );
}
