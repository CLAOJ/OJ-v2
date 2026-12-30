'use client';

import { useState } from 'react';
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import { AttemptBar } from '@/components/exams/AttemptBar';
import { AttemptTable } from '@/components/exams/AttemptTable';
import { ErrorState } from '@/components/ui/ErrorState';
import { PaginationBar } from '@/components/ui/PaginationBar';
import { examAttemptApi } from '@/lib/examAttempts';
import { Link } from '@/navigation';

const PAGE_SIZE = 20;

export default function ExamAttemptsPage() {
    const t = useTranslations('ExamAttempts');
    const [page, setPage] = useState(1);
    const { data, error, refetch } = useQuery({
        queryKey: ['exam-attempts', 'all', page],
        queryFn: async () => (await examAttemptApi.list(page, PAGE_SIZE)).data,
        placeholderData: keepPreviousData,
        refetchInterval: query => (query.state.data?.data.some(a => a.pending) ? 5000 : false),
    });
    return (
        <div className="mx-auto max-w-4xl space-y-6">
            <h1 className="text-3xl font-bold">{t('mine')}</h1>
            <AttemptBar />
            {error && !data ? <ErrorState message={t('listError')} onRetry={() => { refetch(); }} />
                : !data ? <LoadingSpinner />
                    : data.total === 0 ? (
                        <p className="rounded-md border bg-card p-6 text-center text-sm text-muted-foreground">
                            {t('none')}{' '}
                            <Link href="/exams" className="inline-flex min-h-10 items-center text-primary underline-offset-4 hover:underline sm:min-h-0">{t('chooseExam')}</Link>
                        </p>
                    ) : (
                        <>
                            <AttemptTable attempts={data.data} showExam />
                            {data.total > PAGE_SIZE && <PaginationBar page={page} onPageChange={setPage} total={data.total} pageSize={PAGE_SIZE} />}
                        </>
                    )}
        </div>
    );
}
