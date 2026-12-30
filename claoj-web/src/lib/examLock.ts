import { useEffect } from 'react';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { contestHome, useActiveContest, type ActiveContest } from '@/lib/activeContest';
import { useRunningAttempt, type RunningAttempt } from '@/lib/examAttempts';
import { useRouter } from '@/navigation';

type Place = Pick<RunningAttempt, 'id' | 'exam' | 'problems'>;

/** The page to work from; an exam that is no longer public has none of its own. */
export const attemptHome = (a: Place) => (a.exam.slug ? `/exams/${a.exam.slug}` : `/exam-attempts/${a.id}`);

const ACCOUNT = /^\/(settings|email\/change|auth\/renew)(\/|$)/;

const decoded = (pathname: string) => {
    try { return decodeURIComponent(pathname); } catch { return pathname; /* compare it as it is */ }
};

/**
 * The account, the given problems and any submission: only a submission's page
 * can tell whose it is and when it was made.
 */
function openInAny(path: string, codes: string[]): boolean {
    if (ACCOUNT.test(path) || /^\/submission\/[^/]+$/.test(path)) return true;
    const problem = /^\/problem\/([^/]+)(\/print)?$/.exec(path);
    return !!problem && codes.includes(problem[1]);
}

/** Whether a page stays open during an exam mode attempt (FR-033 of the mock exams). */
export function openInExamMode(pathname: string, a: Place): boolean {
    const path = decoded(pathname);
    return path === attemptHome(a) || path === `/exam-attempts/${a.id}` || openInAny(path, a.problems.map(p => p.code));
}

/**
 * Whether a page stays open during a strict contest. The list of submissions
 * passes: its page closes itself unless it shows the student's own ones.
 */
export function openInStrictContest(pathname: string, c: Pick<ActiveContest, 'key' | 'problems'>): boolean {
    const path = decoded(pathname);
    return path === contestHome(c) || path.startsWith(`${contestHome(c)}/`) || path === '/submissions' || openInAny(path, c.problems);
}

/** What someone in exam mode or in a strict contest has to stay with. */
export interface Lock {
    kind: 'exam' | 'contest';
    /** Where every closed page leads. */
    home: string;
    /** Their own submissions in it. */
    mine: string;
    /** Set for a contest. */
    contestKey?: string;
    problems: string[];
    startedAt: string;
    isOpen: (pathname: string) => boolean;
}

/**
 * The mock exam or contest that closes the rest of the website, else null. Not
 * for staff viewing the site as a student: they are not the one taking part.
 */
export function useLock(): Lock | null {
    const { user } = useAuth();
    const attempt = useRunningAttempt();
    const contest = useActiveContest();
    if (!user || user.impersonator_username) return null;
    if (attempt?.mode === 'exam') {
        return {
            kind: 'exam', home: attemptHome(attempt), mine: `/exam-attempts/${attempt.id}`, problems: attempt.problems.map(p => p.code),
            startedAt: attempt.started_at, isOpen: path => openInExamMode(path, attempt),
        };
    }
    if (contest?.strict) {
        return {
            kind: 'contest', home: contestHome(contest), contestKey: contest.key, problems: contest.problems,
            mine: `/submissions?contest=${encodeURIComponent(contest.key)}&user=${encodeURIComponent(user.username)}`,
            startedAt: contest.started_at, isOpen: path => openInStrictContest(path, contest),
        };
    }
    return null;
}

/** The list of a contest's submissions; only the student's own while the contest is strict for them. */
export const contestSubmissions = (key: string, lock: Lock | null) =>
    (lock?.contestKey === key ? lock.mine : `/submissions?contest=${encodeURIComponent(key)}`);

/** Leaves for `to` unless it is null, saying why if the page is one that `closedBy` closes. */
export function useLeaveFor(to: string | null, closedBy: Lock['kind'] | null) {
    const router = useRouter();
    const t = useTranslations('ExamAttempts');
    useEffect(() => {
        if (to === null) return;
        if (closedBy) toast.info(t(closedBy === 'exam' ? 'pageClosed' : 'pageClosedContest'), { id: 'exam-lock' });
        router.replace(to);
        // eslint-disable-next-line react-hooks/exhaustive-deps -- once for each page that is left
    }, [to, closedBy]);
}
