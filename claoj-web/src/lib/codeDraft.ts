// Unsent code is kept per problem and language in this browser. What was
// submitted is not a draft: only "Resubmit" on the submission brings it back.

// Every read and write tolerates blocked storage.
export const store = {
    get: (k: string) => { try { return localStorage.getItem(k); } catch { return null; } },
    set: (k: string, v: string) => { try { localStorage.setItem(k, v); } catch { /* storage blocked */ } },
    del: (k: string) => { try { localStorage.removeItem(k); } catch { /* storage blocked */ } },
};

const draftKey = (problem: string, lang: string) => `claoj-draft:${problem}:${lang}`;
/** The mock exam attempt or strict contest the draft was written in, '0' outside of one, '?' while that was not known. */
const attemptKey = (problem: string, lang: string) => `claoj-draft-attempt:${problem}:${lang}`;

/** Names the running attempt or strict contest with this problem; null without one, undefined until that is known. */
type AttemptId = number | string | null | undefined;

export interface DraftRules {
    /** The visitor has submitted to this problem before. */
    attempted: boolean;
    attempt: AttemptId;
}

/** The unsent code to continue with, or null to start afresh. */
export function loadDraft(problem: string, lang: string, { attempted, attempt }: DraftRules): string | null {
    const writtenIn = store.get(attemptKey(problem, lang));
    // An exam or a strict contest starts with an empty editor, whatever was written before it.
    if (attempt && writtenIn !== String(attempt) && writtenIn !== '?') return null;
    // Drafts without this mark are from before submitting removed them, so one of
    // a problem already submitted to is most likely that solution.
    if (attempted && writtenIn === null) return null;
    return store.get(draftKey(problem, lang));
}

/** The editor shows a saved draft that should not be loaded. */
export const isStaleDraft = (problem: string, lang: string, code: string, rules: DraftRules) =>
    store.get(draftKey(problem, lang)) === code && loadDraft(problem, lang, rules) === null;

/** Keeps the mark of a draft that did not change: opening a page is not writing. */
export function saveDraft(problem: string, lang: string, code: string, attempt: AttemptId) {
    if (store.get(draftKey(problem, lang)) === code && store.get(attemptKey(problem, lang)) !== '?') return;
    store.set(draftKey(problem, lang), code);
    store.set(attemptKey(problem, lang), attempt === undefined ? '?' : String(attempt ?? 0));
}

export function dropDraft(problem: string, lang: string) {
    store.del(draftKey(problem, lang));
    store.del(attemptKey(problem, lang));
}

/** localStorage: the language that was picked last, on any problem. */
export const LANG_KEY = 'claoj-problem-lang';

/** What to start a code in: the language picked last, then a C++ variant. */
export function preferredLanguage<T extends { key: string }>(allowed: T[]): T | undefined {
    const last = store.get(LANG_KEY);
    return allowed.find(l => l.key === last)
        ?? allowed.find(l => l.key === 'CPP17')
        ?? allowed.find(l => l.key.startsWith('CPP'))
        ?? allowed[0];
}
