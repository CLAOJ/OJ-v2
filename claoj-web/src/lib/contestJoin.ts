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
    post: Post = (url, body) => api.post(url, body),
    ask: Ask = (m) => window.prompt(m),
): Promise<void> {
    const url = `/contest/${key}/join`;
    try {
        await post(url, {});
    } catch (err) {
        const msg = (err as { response?: { data?: { error?: string } } }).response?.data?.error;
        const code = msg === 'access code required' ? ask(promptText) : null;
        if (!code) throw err;
        await post(url, { access_code: code });
    }
}

/** The API refuses to join while a mock exam is running. */
export const isInMockExam = (err: unknown) =>
    (err as { response?: { data?: { code?: string } } }).response?.data?.code === 'attempt_running';
