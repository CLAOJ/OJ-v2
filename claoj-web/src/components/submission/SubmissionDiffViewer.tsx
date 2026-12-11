'use client';

import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import api from '@/lib/api';
import { Skeleton } from '@/components/ui/Skeleton';
import { GitCompare, AlertCircle, XCircle } from 'lucide-react';
import { cn } from '@/lib/utils';
import { SubmissionInfoCard } from './diff/SubmissionInfoCard';
import { SideBySideDiff } from './diff/SideBySideDiff';
import { UnifiedDiff } from './diff/UnifiedDiff';

interface SubmissionInfo {
    id: number;
    problem: string;
    user: string;
    date: string;
    language: string;
    result: string | null;
    points: number | null;
}

interface DiffLine {
    type: 'add' | 'delete' | 'context';
    line: number;
    content: string;
}

interface SubmissionDiffData {
    submission1: SubmissionInfo;
    submission2: SubmissionInfo;
    unified_diff: string;
    diff_lines: DiffLine[];
    stats: {
        additions: number;
        deletions: number;
    };
}

interface SubmissionDiffViewerProps {
    submission1Id: number;
    submission2Id: number;
    onClose?: () => void;
}

export default function SubmissionDiffViewer({
    submission1Id,
    submission2Id,
    onClose
}: SubmissionDiffViewerProps) {
    const t = useTranslations('Submissions');
    const [viewMode, setViewMode] = useState<'side-by-side' | 'unified'>('side-by-side');

    const { data, isLoading, error } = useQuery({
        queryKey: ['submission-diff', submission1Id, submission2Id],
        queryFn: async () => {
            const res = await api.get<SubmissionDiffData>(
                `/submissions/${submission1Id}/diff/${submission2Id}`
            );
            return res.data;
        },
    });

    if (isLoading) {
        return (
            <div className="space-y-4 p-4">
                <Skeleton className="h-8 w-full" />
                <Skeleton className="h-64 w-full" />
                <Skeleton className="h-64 w-full" />
            </div>
        );
    }

    if (error) {
        return (
            <div className="p-4 text-center space-y-4">
                <AlertCircle size={48} className="mx-auto text-destructive" />
                <h3 className="text-lg font-semibold">{t('diffLoadFailed')}</h3>
                <p className="text-muted-foreground">
                    {(error as Error).message || t('diffCompareFailed')}
                </p>
            </div>
        );
    }

    if (!data) {
        return null;
    }

    return (
        <div className="space-y-6">
            {/* Header with submission info */}
            <div className="flex flex-col lg:flex-row gap-4 items-center justify-between bg-card border rounded-md p-6">
                <div className="flex items-center gap-4">
                    <GitCompare size={24} className="text-muted-foreground" />
                    <h2 className="text-xl font-semibold">{t('submissionComparison')}</h2>
                </div>

                <div className="flex items-center gap-4">
                    <span className="text-sm text-muted-foreground">{t('viewLabel')}</span>
                    <div className="flex gap-2">
                        <button
                            onClick={() => setViewMode('side-by-side')}
                            className={cn(
                                "px-4 py-2 rounded-lg text-sm font-medium transition-colors",
                                viewMode === 'side-by-side'
                                    ? "bg-primary text-primary-foreground"
                                    : "bg-muted text-muted-foreground hover:bg-primary/10"
                            )}
                        >
                            {t('sideBySide')}
                        </button>
                        <button
                            onClick={() => setViewMode('unified')}
                            className={cn(
                                "px-4 py-2 rounded-lg text-sm font-medium transition-colors",
                                viewMode === 'unified'
                                    ? "bg-primary text-primary-foreground"
                                    : "bg-muted text-muted-foreground hover:bg-primary/10"
                            )}
                        >
                            {t('unified')}
                        </button>
                    </div>
                    {onClose && (
                        <button
                            onClick={onClose}
                            className="p-2 hover:bg-muted rounded-lg transition-colors"
                            aria-label={t('closeDiffViewer')}
                        >
                            <XCircle size={20} />
                        </button>
                    )}
                </div>
            </div>

            {/* Submission info cards */}
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <SubmissionInfoCard
                    title={`${t('submissionNumber')}${data.submission1.id}`}
                    submission={data.submission1}
                />
                <SubmissionInfoCard
                    title={`${t('submissionNumber')}${data.submission2.id}`}
                    submission={data.submission2}
                />
            </div>

            {/* Diff stats */}
            <div className="flex gap-4 items-center">
                <div className="flex items-center gap-2 px-4 py-2 rounded-xl bg-destructive/10 border border-destructive/20">
                    <span className="text-sm font-medium text-destructive">
                        {t('deletionsCount', { count: data.stats.deletions })}
                    </span>
                </div>
                <div className="flex items-center gap-2 px-4 py-2 rounded-xl bg-success/10 border border-success/20">
                    <span className="text-sm font-medium text-success">
                        {t('additionsCount', { count: data.stats.additions })}
                    </span>
                </div>
            </div>

            {/* Diff viewer */}
            {viewMode === 'side-by-side' ? (
                <SideBySideDiff diffLines={data.diff_lines} />
            ) : (
                <UnifiedDiff diff={data.unified_diff} />
            )}
        </div>
    );
}
