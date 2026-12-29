'use client';

import LoadingSpinner from '@/components/common/LoadingSpinner';
import { useRunningAttempt } from '@/lib/examAttempts';
import { attemptHome, openInExamMode, useExamLock, useLeaveFor } from '@/lib/examLock';
import { usePathname } from '@/navigation';
import { AttemptBar } from './AttemptBar';

/**
 * Around every page. During a mock exam the list of exams leads to that exam;
 * exam mode also closes every page that is not part of it. This helps a student
 * to stay with the exam; what must not be seen is hidden by the API.
 */
export function ExamGuard({ children }: { children: React.ReactNode }) {
    const pathname = usePathname();
    const attempt = useRunningAttempt();
    const lock = useExamLock();
    const list = pathname === '/exams';
    const closed = !list && !!lock && !openInExamMode(pathname, lock);
    const leave = !!attempt && (list || closed);
    useLeaveFor(leave ? attemptHome(attempt) : null, closed);

    if (leave) return <LoadingSpinner />;
    return (
        <>
            {/* The settings have no clock of their own. */}
            {pathname === '/settings' && <AttemptBar className="mx-auto mb-4 max-w-4xl" />}
            {children}
        </>
    );
}
