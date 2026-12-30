'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { ErrorState } from '@/components/ui/ErrorState';
import { useAuth } from '@/components/providers/AuthProvider';
import { examAttemptApi } from '@/lib/examAttempts';
import { groupByDay } from '@/lib/exams';
import { formatPts } from '@/lib/utils';
import { Link } from '@/navigation';
import { AttemptTable } from './AttemptTable';
import { Comparison } from './Cutoffs';

/** The reader's own ended attempts at an exam; nothing before the first one. */
export function MyAttempts({ slug, dayCount }: { slug: string; /** 0 for an exam without days. */ dayCount: number }) {
    const t = useTranslations('ExamAttempts');
    const { user } = useAuth();
    const { data, error, refetch } = useQuery({
        queryKey: ['exam-attempts', slug, user?.username],
        queryFn: async () => (await examAttemptApi.ofExam(slug)).data,
        enabled: !!user,
        refetchInterval: query => (query.state.data?.data.some(a => a.pending) ? 5000 : false),
    });
    if (!user) return null;
    if (error && !data) return <ErrorState message={t('listError')} onRetry={() => { refetch(); }} />;
    if (!data?.data.length) return null;

    const best = data.best ?? [];
    const sum = (key: 'score' | 'max_score') => formatPts(best.reduce((total, b) => total + b[key], 0));
    return (
        <section className="space-y-3">
            <div className="flex flex-wrap items-baseline justify-between gap-x-4">
                <h2 className="text-xl font-semibold">{t('mine')}</h2>
                <Link href="/exam-attempts" className="inline-flex min-h-10 items-center text-sm text-primary underline-offset-4 hover:underline sm:min-h-0">{t('all')}</Link>
            </div>
            {dayCount > 1 && best.length > 0 && (
                <p className="text-sm">{t('daysTotal', { score: sum('score'), max: sum('max_score'), done: best.length, count: dayCount })}</p>
            )}
            {groupByDay([...data.data].sort((a, b) => a.day - b.day)).map(({ day, problems: attempts }) => (
                <div key={day} className="space-y-2">
                    {day > 0 && <h3 className="font-semibold">{t('day', { day })}</h3>}
                    <AttemptTable attempts={attempts} />
                </div>
            ))}
            {data.comparison && <Comparison comparison={data.comparison} />}
        </section>
    );
}
