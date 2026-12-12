'use client';

import { AlertCircle, RefreshCw } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Button } from '@/components/ui/Button';
import { cn } from '@/lib/utils';

type ErrorStateProps = {
    /** What went wrong, usually an API message from `apiErrorMessage`. */
    message?: string;
    /** Re-runs the failed query. The button is hidden without one. */
    onRetry?: () => void;
    retryLabel?: string;
    className?: string;
};

/**
 * The failed-read presentation: a message plus a Retry button that re-runs the
 * query. Distinct from an empty result, so a failed request never looks like
 * "no records". The Retry button is 40px tall on phones (Button size="sm")
 * and keeps the desktop size elsewhere.
 */
export function ErrorState({ message, onRetry, retryLabel, className }: ErrorStateProps) {
    const t = useTranslations('Common');
    return (
        <div
            role="alert"
            className={cn(
                'flex flex-col items-center gap-3 rounded-xl border border-destructive/30 bg-destructive/10 px-4 py-6 text-center text-sm text-destructive',
                className
            )}
        >
            <span className="flex items-center gap-2">
                <AlertCircle className="h-4 w-4 shrink-0" />
                {message ?? t('error_loading_data')}
            </span>
            {onRetry && (
                <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onClick={onRetry}
                    className="border-destructive/40 bg-transparent text-destructive hover:bg-destructive/10"
                >
                    <RefreshCw className="h-4 w-4" />
                    {retryLabel ?? t('retry')}
                </Button>
            )}
        </div>
    );
}
