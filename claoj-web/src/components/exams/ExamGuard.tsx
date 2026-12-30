'use client';

import LoadingSpinner from '@/components/common/LoadingSpinner';
import { ContestBar } from '@/components/contests/ContestBar';
import { contestHome, CURRENT_CONTEST, useActiveContest, useAskAtEnd } from '@/lib/activeContest';
import { useRunningAttempt } from '@/lib/examAttempts';
import { attemptHome, useLeaveFor, useLock } from '@/lib/examLock';
import { usePathname } from '@/navigation';
import { AttemptBar } from './AttemptBar';

/**
 * Around every page. During a mock exam the list of exams leads to that exam, and
 * in a contest the list of contests to that contest; exam mode and strict
 * contests also close every page that is not part of them. This helps a student
 * to stay with it; what must not be seen is hidden by the API.
 */
export function ExamGuard({ children }: { children: React.ReactNode }) {
    const pathname = usePathname();
    const attempt = useRunningAttempt();
    const contest = useActiveContest();
    const lock = useLock();
    const home = attempt && pathname === '/exams' ? attemptHome(attempt)
        : contest && pathname === '/contests' ? contestHome(contest) : null;
    const closed = home === null && !!lock && !lock.isOpen(pathname);
    const to = closed ? lock.home : home;
    useLeaveFor(to, closed ? lock.kind : null);
    useAskAtEnd(contest?.localEnd, CURRENT_CONTEST);

    if (to !== null) return <LoadingSpinner />;
    return (
        <>
            {/* The settings have no clock of their own. */}
            {pathname === '/settings' && (
                <div className="mx-auto max-w-4xl"><AttemptBar className="mb-4" /><ContestBar /></div>
            )}
            {children}
        </>
    );
}
