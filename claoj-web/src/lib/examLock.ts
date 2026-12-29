import { useEffect } from 'react';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { useRunningAttempt, type RunningAttempt } from '@/lib/examAttempts';
import { useRouter } from '@/navigation';

type Place = Pick<RunningAttempt, 'id' | 'exam' | 'problems'>;

/** The page to work from; an exam that is no longer public has none of its own. */
export const attemptHome = (a: Place) => (a.exam.slug ? `/exams/${a.exam.slug}` : `/exam-attempts/${a.id}`);

const ACCOUNT = /^\/(settings|email\/change|auth\/renew)(\/|$)/;

/**
 * Whether a page stays open during an exam mode attempt (FR-033). Any submission
 * passes here: only its page can tell whose it is and when it was made.
 */
export function openInExamMode(pathname: string, a: Place): boolean {
    let path = pathname;
    try { path = decodeURIComponent(pathname); } catch { /* compare it as it is */ }
    if (path === attemptHome(a) || path === `/exam-attempts/${a.id}`) return true;
    if (ACCOUNT.test(path) || /^\/submission\/[^/]+$/.test(path)) return true;
    const problem = /^\/problem\/([^/]+)(\/print)?$/.exec(path);
    return !!problem && a.problems.some(p => p.code === problem[1]);
}

/**
 * The running attempt when it closes the rest of the website, else null. Not for
 * staff viewing the site as a student: they are not the one sitting the exam.
 */
export function useExamLock() {
    const { user } = useAuth();
    const attempt = useRunningAttempt();
    return attempt?.mode === 'exam' && !user?.impersonator_username ? attempt : null;
}

/** Leaves for `to` unless it is null, saying why if the page is one that exam mode closes. */
export function useLeaveFor(to: string | null, closed: boolean) {
    const router = useRouter();
    const t = useTranslations('ExamAttempts');
    useEffect(() => {
        if (to === null) return;
        if (closed) toast.info(t('pageClosed'), { id: 'exam-lock' });
        router.replace(to);
        // eslint-disable-next-line react-hooks/exhaustive-deps -- once for each page that is left
    }, [to, closed]);
}
