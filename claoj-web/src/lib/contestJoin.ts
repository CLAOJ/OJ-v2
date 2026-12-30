import api from './api';

type Post = (url: string, body: object) => Promise<unknown>;
type Ask = (message: string) => string | null;

/**
 * Joins a contest, asking for the access code when the backend requires one
 * and retrying once with it. Any other failure (or a cancelled prompt) rejects
 * with the original error so callers keep their toast handling.
 */
export async function joinContest(
    key: string,
    promptText: string,
    body: { strict?: boolean } = {},
    post: Post = (url, data) => api.post(url, data),
    ask: Ask = (m) => window.prompt(m),
): Promise<void> {
    const url = `/contest/${key}/join`;
    try {
        await post(url, body);
    } catch (err) {
        const msg = (err as { response?: { data?: { error?: string } } }).response?.data?.error;
        const code = msg === 'access code required' ? ask(promptText) : null;
        if (!code) throw err;
        await post(url, { ...body, access_code: code });
    }
}

/** What refused to let someone into a contest or an exam, with a page to open it. */
export interface JoinConflict {
    kind: 'exam' | 'contest';
    name: string | null;
    href: string;
}

/** The running exam or contest that a 409 names; null for any other error. */
export function joinConflict(err: unknown): JoinConflict | null {
    const data = (err as { response?: { data?: { code?: string; exam?: { slug: string | null; name: string }; contest?: { key: string; name: string } } } }).response?.data;
    switch (data?.code) {
        case 'attempt_running':
            return { kind: 'exam', name: data.exam?.name ?? null, href: data.exam?.slug ? `/exams/${data.exam.slug}` : '/exam-attempts' };
        case 'contest_running':
        case 'in_contest':
            return { kind: 'contest', name: data.contest?.name ?? null, href: data.contest ? `/contest/${data.contest.key}` : '/contests' };
    }
    return null;
}

/** They left this strict contest, so it stays closed until its end. */
export const hasLeftContest = (err: unknown) =>
    (err as { response?: { data?: { code?: string } } }).response?.data?.code === 'contest_left';

/** What to know before entering a contest. */
export interface ContestRules {
    start_time: string;
    end_time: string;
    /** Microseconds. */
    time_limit?: number | null;
    strict?: boolean;
    delayed_results?: boolean;
    counted?: 'last' | 'best' | null;
    /** How far the server's clock is ahead of this device's. */
    clock?: number;
}

export interface JoinNotice {
    virtual: boolean;
    /** The student chooses whether a virtual run of a strict contest is strict. */
    choice: boolean;
    strict: boolean;
    delayed: boolean;
    counted: 'last' | 'best';
    /** How long the student has, in milliseconds. */
    duration: number;
}

/** What to say before entering; null when there is nothing to warn about. */
export function joinNotice(c: ContestRules, now = Date.now()): JoinNotice | null {
    const start = Date.parse(c.start_time);
    const end = Date.parse(c.end_time);
    const virtual = now >= end;
    const strict = !virtual && !!c.strict;
    const delayed = !!c.delayed_results;
    if (!virtual && !strict && !delayed) return null;
    const limit = c.time_limit ? c.time_limit / 1000 : end - start;
    return {
        virtual, strict, delayed, choice: virtual && !!c.strict, counted: c.counted ?? 'last',
        duration: virtual ? limit : Math.min(limit, end - Math.max(now, start)),
    };
}
