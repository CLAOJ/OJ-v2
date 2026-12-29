'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { ArrowLeft } from 'lucide-react';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { adminExamApi, type ExamSuggestion } from '@/lib/exams';
import { hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';

export default function ExamSuggestionsPage() {
    const t = useTranslations('Admin');
    const canPublish = hasPerm(useAuth().user, 'judge.publish_exam');
    const [busy, setBusy] = useState('');
    const { data, error, refetch } = useQuery({
        queryKey: ['admin-exam-suggestions'],
        queryFn: async () => (await adminExamApi.suggestions()).data,
        staleTime: 0,
    });

    const act = async (s: ExamSuggestion, action: (key: string) => Promise<unknown>) => {
        setBusy(s.key);
        try {
            await action(s.key);
        } catch {
            toast.error(t('lessons.actionError'));
        }
        await refetch();
        setBusy('');
    };

    const row = (s: ExamSuggestion, dismissed: boolean) => {
        const locked = !!s.exam?.is_public && !canPublish;
        const facts = [
            data!.categories.find(c => c.id === s.category_id)?.name ?? t('exams.noCategory'),
            s.year ?? t('exams.noYear'),
            data!.places.find(p => p.code === s.place)?.name,
        ];
        return (
            <li key={s.key} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
                <div className="min-w-0 flex-1 basis-60">
                    <p className="font-medium [overflow-wrap:anywhere]">{s.exam ? t('exams.addTo', { title: s.exam.name }) : s.name}</p>
                    {!s.exam && <p className="text-sm text-muted-foreground">{facts.filter(Boolean).join(' · ')}</p>}
                    <details className="text-sm">
                        <summary className="cursor-pointer py-2.5 text-muted-foreground sm:py-0">
                            {t('exams.problemCount', { count: s.problems.length })}
                        </summary>
                        <ol className="mt-1 list-decimal space-y-0.5 pl-6">
                            {s.problems.map(p => (
                                <li key={p.problem_id}>
                                    <Link href={`/problem/${p.code}`} target="_blank" className="hover:text-primary hover:underline">{p.name}</Link>
                                    {p.day > 0 && <span className="text-muted-foreground"> · {t('exams.day', { day: p.day })}</span>}
                                </li>
                            ))}
                        </ol>
                    </details>
                    {locked && <p className="text-xs text-muted-foreground">{t('exams.additionLocked')}</p>}
                </div>
                <div className="flex gap-2">
                    {dismissed ? (
                        <Button variant="outline" size="sm" disabled={!!busy} aria-label={t('exams.restoreNamed', { title: s.name })}
                            onClick={() => act(s, adminExamApi.restore)}>{t('exams.restore')}</Button>
                    ) : (
                        <>
                            <Button variant="outline" size="sm" disabled={!!busy} aria-label={t('exams.dismissNamed', { title: s.name })}
                                onClick={() => act(s, adminExamApi.dismiss)}>{t('exams.dismiss')}</Button>
                            {!locked && (
                                <Link href={`/admin/exams/${s.exam?.id ?? 'new'}?suggestion=${encodeURIComponent(s.key)}`}
                                    aria-label={t('exams.reviewNamed', { title: s.name })}
                                    className="inline-flex h-10 items-center rounded-md bg-primary px-3 text-sm font-medium text-primary-foreground hover:bg-primary/90 sm:h-9">
                                    {t('exams.review')}
                                </Link>
                            )}
                        </>
                    )}
                </div>
            </li>
        );
    };

    return (
        <div className="space-y-6">
            <Link href="/admin/exams" className="inline-flex items-center gap-2 py-2 text-sm text-muted-foreground hover:text-foreground">
                <ArrowLeft className="h-4 w-4" />
                {t('exams.backToList')}
            </Link>
            <div>
                <h1 className="text-3xl font-bold">{t('exams.suggestions')}</h1>
                <p className="mt-1 text-muted-foreground">{t('exams.suggestionsSubtitle')}</p>
            </div>

            {error && <ErrorState message={t('exams.suggestionsError')} onRetry={() => refetch()} />}
            {!data ? (
                !error && <p className="text-muted-foreground">{t('common.loading')}</p>
            ) : (
                <>
                    {data.data.length === 0 ? <p className="text-muted-foreground">{t('exams.noSuggestions')}</p> : (
                        <ul className="divide-y rounded-md border bg-card">{data.data.map(s => row(s, false))}</ul>
                    )}
                    {data.unmatched.length > 0 && (
                        <details className="rounded-md border bg-card">
                            <summary className="cursor-pointer px-4 py-3 font-medium">{t('exams.unmatched', { count: data.unmatched.length })}</summary>
                            <p className="px-4 pb-2 text-sm text-muted-foreground">{t('exams.unmatchedHelp')}</p>
                            <ul className="divide-y border-t">
                                {data.unmatched.map(p => (
                                    <li key={p.problem_id} className="flex flex-wrap items-center gap-x-3 px-4 py-2 text-sm">
                                        <Link href={`/problem/${p.code}`} target="_blank" className="inline-flex min-h-10 items-center hover:text-primary hover:underline sm:min-h-0">{p.name}</Link>
                                        <span className="text-muted-foreground"><span className="font-mono">{p.code}</span> · {p.group}</span>
                                    </li>
                                ))}
                            </ul>
                        </details>
                    )}
                    {data.dismissed.length > 0 && (
                        <details className="rounded-md border bg-card">
                            <summary className="cursor-pointer px-4 py-3 font-medium">{t('exams.dismissed', { count: data.dismissed.length })}</summary>
                            <ul className="divide-y border-t">{data.dismissed.map(s => row(s, true))}</ul>
                        </details>
                    )}
                </>
            )}
        </div>
    );
}
