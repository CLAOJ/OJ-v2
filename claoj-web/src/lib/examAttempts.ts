import { useEffect, useState } from 'react';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useAuth } from '@/components/providers/AuthProvider';
import api from '@/lib/api';

// The JSON of claoj/api/v2/exam_attempt.go.
export type ExamMode = 'practice' | 'exam';

/** `slug` is null when the exam is no longer public. */
interface AttemptExam { slug: string | null; name: string }

export interface RunningAttempt {
    id: number;
    exam: AttemptExam;
    day: number;
    mode: ExamMode;
    started_at: string;
    ends_at: string;
    problems: { code: string; name: string; submissions: number }[];
}

export interface AttemptSummary {
    id: number;
    exam: AttemptExam;
    day: number;
    mode: ExamMode;
    minutes: number;
    own_minutes: boolean;
    started_at: string;
    seconds: number;
    /** null while something is not judged or still held back. */
    score: number | null;
    max_score: number;
    pending: boolean;
    best: boolean;
}

export interface ExamCutoff { name: string; score: number }

export interface ExamComparison {
    cutoffs: ExamCutoff[];
    comparable: boolean;
    /** The best of each day added up; null until every day has one. */
    score: number | null;
    missing_days: number[];
    reached: string | null;
}

export interface AttemptList {
    data: AttemptSummary[];
    total: number;
    comparison: ExamComparison | null;
    /** Only when asked about one exam. */
    best?: { day: number; score: number; max_score: number }[];
}

/** `code` and `name` are null for a problem the viewer may no longer see. */
export interface AttemptProblem {
    code: string | null;
    name: string | null;
    max_score: number;
    score: number | null;
    pending: boolean;
    submissions: number;
    submission_id: number | null;
    /** Everything submitted in the attempt, oldest first, compile errors too. */
    submission_ids: number[];
    seconds: number | null;
    solved_before: boolean;
    has_editorial: boolean;
}

export interface AttemptDetail extends AttemptSummary {
    now: string;
    ends_at: string;
    running: boolean;
    comparison: ExamComparison | null;
    /** Next to the other attempts at the same exam and day; null when there is nothing to compare. */
    standing: { higher_than: number; attempts: number } | null;
    problems: AttemptProblem[];
}

export const examAttemptApi = {
    current: () => api.get<{ now: string; attempt: RunningAttempt | null }>('/me/exam-attempt'),
    start: (slug: string, body: { mode: ExamMode; day?: number; minutes?: number }) =>
        api.post<{ id: number }>(`/exam/${encodeURIComponent(slug)}/attempts`, body),
    finish: (id: number) => api.post(`/me/exam-attempt/${id}/finish`),
    list: (page: number, pageSize: number) => api.get<AttemptList>(`/me/exam-attempts?page=${page}&page_size=${pageSize}`),
    /** The newest 100 at one exam. */
    ofExam: (slug: string) => api.get<AttemptList>(`/me/exam-attempts?exam=${encodeURIComponent(slug)}`),
    detail: (id: string) => api.get<AttemptDetail>(`/exam-attempt/${encodeURIComponent(id)}`),
};

export const CURRENT_ATTEMPT = ['exam-attempt-running'];

/** The attempt or contest and its end by this device's clock, whatever that clock says. */
export function toLocalEnd<T extends { ends_at: string }>(now: string, running: T, received = Date.now()): T & { localEnd: number } {
    return { ...running, localEnd: received + Date.parse(running.ends_at) - Date.parse(now) };
}

/** The reader's running attempt; undefined until that is known, null for none. */
export function useRunningAttempt() {
    const { user } = useAuth();
    const { data } = useQuery({
        queryKey: [...CURRENT_ATTEMPT, user?.username],
        queryFn: async () => {
            const { now, attempt } = (await examAttemptApi.current()).data;
            return attempt && toLocalEnd(now, attempt);
        },
        enabled: !!user,
        staleTime: 30_000,
        // Another device may finish it; and a clock that was wrong gets corrected.
        refetchInterval: query => (query.state.data ? 60_000 : false),
        refetchOnWindowFocus: true,
    });
    return user ? data : null;
}

/** To call after a submission: the attempt counts it, and must not say that nothing was sent. */
export function useRecountAttempt() {
    const queryClient = useQueryClient();
    return () => { queryClient.invalidateQueries({ queryKey: CURRENT_ATTEMPT }); };
}

/** A shorter attempt does not count towards achievements (minExamTime in claoj/achievement/rules_exam.go). */
export const MIN_COUNTED_MINUTES = 30;

/** Whole minutes since the attempt began. */
export const minutesSpent = (a: RunningAttempt & { localEnd: number }, now = Date.now()) =>
    Math.max(0, Math.floor((now - a.localEnd + Date.parse(a.ends_at) - Date.parse(a.started_at)) / 60_000));

/** Milliseconds until `end`, every second. */
export function useTimeLeft(end: number): number {
    const [now, setNow] = useState(() => Date.now());
    useEffect(() => {
        const timer = setInterval(() => setNow(Date.now()), 1000);
        return () => clearInterval(timer);
    }, []);
    return Math.max(0, end - now);
}

/** The last of the announced marks (15, 5 and 1 minutes) that has passed, or null. */
export const timeMark = (left: number): 15 | 5 | 1 | null =>
    left <= 60_000 ? 1 : left <= 5 * 60_000 ? 5 : left <= 15 * 60_000 ? 15 : null;
