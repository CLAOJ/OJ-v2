import api from '@/lib/api';
import { uploadSlices, type PolygonMessage } from '@/lib/adminApi';
import { store } from '@/lib/codeDraft';
import type { ExamChoices } from '@/lib/exams';

// The JSON of claoj/api/v2/suggestion.go and claoj/suggestion/content.go.
export type SuggestionKind = 'problem' | 'exam' | 'organization' | 'org_problems';
/** What everybody is offered; the right to create problems is asked for on the page of an organization. */
export type OfferedKind = Exclude<SuggestionKind, 'org_problems'>;
export type SuggestionState = 'waiting' | 'changes' | 'accepted' | 'declined' | 'withdrawn';
export type FileKind = 'pdf' | 'archive' | 'proof';

/** An uploaded file (its id) or a link to a cloud drive. */
export interface Material {
    file?: string;
    link?: string;
}

export interface ProblemContent {
    name: string;
    statement?: string;
    statement_file: Material;
    /** Tests, or a full Polygon package. */
    archive: Material;
    types?: number[];
    solution?: string;
    code?: string;
    language?: string;
    note?: string;
}

export interface ExamProblemContent extends ProblemContent {
    /** Code of a problem on the site, used instead of a new one. */
    existing?: string;
    points: number;
    /** Its folder in the common archive. */
    folder?: string;
}

export interface ExamContent {
    name: string;
    date: string;
    category_id?: number;
    category_name?: string;
    paper: Material;
    tests: Material;
    note?: string;
    problems: ExamProblemContent[];
}

export interface OrganizationContent {
    name: string;
    slug: string;
    about: string;
    purpose: string;
    logo?: string;
    proof?: string;
    /** It wants to create problems of its own, which a reviewer decides on. */
    problems?: boolean;
}

/** The right of an organization to create problems. */
export interface RightContent {
    organization_id: number;
    name?: string;
    reason: string;
}

export interface SuggestionContent {
    problem?: ProblemContent;
    exam?: ExamContent;
    organization?: OrganizationContent;
    right?: RightContent;
}

export const CONTACT_TYPES = ['email', 'discord', 'facebook', 'zalo', 'other'] as const;
export interface Contact {
    type: (typeof CONTACT_TYPES)[number];
    value: string;
}

export interface TestGroup {
    name: string;
    folder: string;
    tests: number;
}

export interface SuggestionFile {
    id: string;
    kind: FileKind;
    name: string;
    size: number;
    report: { package: boolean; name: string; tests: number; groups: TestGroup[] | null; problem: string };
}
export type SuggestionFiles = Record<string, SuggestionFile>;

export interface SuggestionRow {
    id: number;
    kind: SuggestionKind;
    state: SuggestionState;
    title: string;
    sent_at: string;
    decided_at: string | null;
    comment: string;
    result_id: number | null;
    result_code: string;
    /** Its suggester may edit the draft made from it. */
    editable: boolean;
    /** Everybody can open what was made; false once it is hidden or deleted. */
    public: boolean;
    spam: boolean;
    author?: string;
    /** The author has not looked at the last answer. */
    unseen?: boolean;
}

export interface SuggestionNote {
    code: string;
    problem?: string;
    detail?: string;
    /** What importing a package said, with the code package_note. */
    message?: PolygonMessage;
}

export interface SuggestionDetail {
    suggestion: SuggestionRow;
    version: number;
    mine: boolean;
    reviewer: boolean;
    content: SuggestionContent;
    contacts: Contact[];
    files: SuggestionFiles;
    files_deleted: boolean;
    events: { action: string; comment: string; actor: string; created_at: string }[];
    // For reviewers.
    author_rating?: number | null;
    notes?: SuggestionNote[];
    drafts?: { code: string; name: string }[];
}

export interface KindEligibility {
    ok: boolean;
    reason: string;
    needs_proof?: boolean;
    /** Without problems of its own, an organization is made without a decision. */
    at_once?: boolean;
}

export interface Eligibility {
    signed_in: boolean;
    rules: { min_rating: number; organization_rating: number };
    rating?: number | null;
    rated?: boolean;
    limits?: {
        waiting: number;
        waiting_max: number;
        today: number;
        today_max: number;
        today_until: string | null;
        blocked_until: string | null;
        organization_waiting: boolean;
        organization_again: string | null;
    };
    contacts?: Contact[];
    problem: KindEligibility;
    exam: KindEligibility;
    organization: KindEligibility;
}

/** Why something cannot be sent; `field` is the input at fault, such as problems.2.points. */
export interface SuggestionError {
    code: string;
    field: string;
    args: Record<string, string | number>;
}

export function suggestionError(err: unknown): SuggestionError {
    const res = (err as { response?: { status?: number; data?: { error?: string; code?: string; field?: string; args?: SuggestionError['args'] | null } } }).response;
    if (!res) return { code: 'offline', field: '', args: {} };
    const code = res.data?.code
        ?? (res.data?.error === 'restricted' ? 'restricted' : res.status === 401 ? 'session' : res.status === 413 ? 'file_too_big' : res.status === 429 ? 'too_fast' : res.data?.field ? 'check' : 'failed');
    return { code, field: res.data?.field ?? '', args: res.data?.args ?? {} };
}

/** Bytes; claoj/suggestion/files.go checks them again. */
export const FILE_LIMITS: Record<FileKind, number> = { pdf: 20 << 20, archive: 256 << 20, proof: 5 << 20 };
export const FILE_ACCEPT: Record<FileKind, string> = { pdf: '.pdf,application/pdf', archive: '.zip,application/zip', proof: 'image/jpeg,image/png,image/webp' };
export const MAX_STATEMENT = 100_000;
export const byteLength = (text: string) => new Blob([text]).size;

const UPLOAD_SLICE = 8 << 20; // 32 of them make the largest archive

export const suggestionApi = {
    eligibility: async () => (await api.get<Eligibility>('/suggestions/eligibility')).data,
    examChoices: async () => (await api.get<ExamChoices>('/exam-choices')).data,
    slug: async (slug: string) => (await api.get<{ free: boolean; valid: boolean }>(`/suggestions/slug/${encodeURIComponent(slug)}`)).data,
    mine: async (page: number) => (await api.get<{ data: SuggestionRow[]; total: number }>(`/suggestions?organizations=false&page=${page}&page_size=10`)).data,
    detail: async (id: string) => (await api.get<SuggestionDetail>(`/suggestion/${encodeURIComponent(id)}`)).data,
    create: (kind: SuggestionKind, content: SuggestionContent, contacts: Contact[]) => api.post<{ id: number; organization_id?: number }>('/suggestions', { kind, content, contacts }),
    update: (id: number, version: number, content: SuggestionContent, contacts: Contact[]) =>
        api.patch<{ version: number; organization_id?: number }>(`/suggestion/${id}`, { content, contacts, version }),
    withdraw: (id: number) => api.post(`/suggestion/${id}/withdraw`),
    upload: async (file: File, kind: FileKind, onProgress: (percent: number) => void) => {
        const upload = await uploadSlices('/suggestions/files', file, onProgress, UPLOAD_SLICE);
        return (await api.post<SuggestionFile>('/suggestions/files', { ...upload, name: file.name, kind })).data;
    },
    fileUrl: (id: string) => `${api.defaults.baseURL}/suggestions/file/${id}`,
};

export interface AcceptProblem {
    code: string;
    name: string;
    points: number;
    group_id: number;
    /** Of the paper of an exam, such as 2-3. */
    pages?: string;
}

export type AcceptInput = Partial<AcceptProblem> & {
    version: number;
    slug?: string;
    allow_problems?: boolean;
    category_id?: number;
    new_category?: string;
    problems?: AcceptProblem[];
};

export type Decision = 'changes' | 'decline' | 'spam' | 'undo_spam';

export const reviewApi = {
    list: async (query: string) =>
        (await api.get<{ data: SuggestionRow[]; total: number; waiting: Partial<Record<SuggestionKind, number>> }>(`/admin/suggestions${query}${query ? '&' : '?'}page_size=20`)).data,
    decide: (id: number, action: Decision, comment: string, version: number) => api.post(`/admin/suggestion/${id}/decision`, { action, comment, version }),
    accept: async (id: number, input: AcceptInput) =>
        (await api.post<{ result_id: number; result_code: string; notes: SuggestionNote[] }>(`/admin/suggestion/${id}/accept`, input)).data,
};

/** Where the draft or organization made from a suggestion is. */
export function resultHref(s: Pick<SuggestionRow, 'kind' | 'result_id' | 'result_code'>, edit: boolean): string {
    if (s.kind === 'organization' || s.kind === 'org_problems') return `/organization/${s.result_id}`;
    if (s.kind === 'exam') return edit ? `/admin/exams/${s.result_id}` : `/exams/${s.result_code}`;
    return edit ? `/admin/problems/${s.result_code}/edit` : `/problem/${s.result_code}`;
}

// What the forms hold.

/** How a statement is given. `paper`: only in the paper of the exam. */
export type StatementMode = 'pdf' | 'text' | 'package' | 'paper';

export interface ProblemDraft extends ProblemContent {
    mode: StatementMode;
}

export interface ExamProblemDraft extends Omit<ExamProblemContent, 'points'>, ProblemDraft {
    points: string;
    /** Stays with the problem while others move. */
    key: string;
}

export interface ExamDraft extends Omit<ExamContent, 'problems'> {
    problems: ExamProblemDraft[];
}

export const emptyProblem = (mode: StatementMode = 'pdf'): ProblemDraft => ({ mode, name: '', statement_file: {}, archive: {} });

let nextKey = 0;
export const emptyExamProblem = (points = ''): ExamProblemDraft => ({ ...emptyProblem('paper'), key: `p${Date.now()}-${nextKey++}`, points });
export const emptyExam = (): ExamDraft => ({ name: '', date: '', paper: {}, tests: {}, problems: [emptyExamProblem()] });

const modeOf = (p: ProblemContent, files: SuggestionFiles, fallback: StatementMode): StatementMode =>
    p.statement ? 'text'
        : p.statement_file.file || p.statement_file.link ? 'pdf'
            : p.archive.file && files[p.archive.file]?.report.package ? 'package'
                : p.archive.link && fallback !== 'paper' ? 'package' : fallback;

export const draftOfProblem = (p: ProblemContent, files: SuggestionFiles): ProblemDraft => ({ ...p, mode: modeOf(p, files, 'pdf') });
export const draftOfExam = (e: ExamContent, files: SuggestionFiles): ExamDraft => ({
    ...e,
    problems: e.problems.map(p => ({ ...emptyExamProblem(String(p.points)), ...p, points: String(p.points), mode: modeOf(p, files, 'paper') })),
});

/** Only what belongs to the chosen way of giving the statement. */
export function problemContent({ mode, ...p }: ProblemDraft): ProblemContent {
    return { ...p, statement: mode === 'text' ? p.statement : '', statement_file: mode === 'pdf' ? p.statement_file : {} };
}

export function examContent(e: ExamDraft): ExamContent {
    return {
        ...e,
        problems: e.problems.map(({ key: _, points, ...p }) => ({
            ...problemContent(p), existing: p.existing, folder: p.folder, points: Number(points.replace(',', '.')) || 0,
        })),
    };
}

const plain = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/đ/g, 'd').replace(/[^a-z0-9]/g, '');

/**
 * Which folder of the common archive holds the tests of which problem: first by
 * name, then the rest in order. A folder that was chosen by hand stays.
 */
export function matchGroups(names: { name: string; folder?: string }[], groups: TestGroup[]): string[] {
    const known = new Set(groups.map(g => g.folder));
    const out = names.map(n => (n.folder && known.has(n.folder) ? n.folder : ''));
    const free = () => groups.filter(g => !out.includes(g.folder));
    names.forEach((n, i) => {
        const name = plain(n.name);
        if (!out[i] && name) out[i] = free().find(g => plain(g.name) === name)?.folder ?? '';
    });
    names.forEach((n, i) => {
        const name = plain(n.name);
        if (!out[i] && name.length > 2) out[i] = free().find(g => plain(g.name).length > 2 && (plain(g.name).includes(name) || name.includes(plain(g.name))))?.folder ?? '';
    });
    names.forEach((_, i) => { if (!out[i]) out[i] = free()[0]?.folder ?? ''; });
    return out;
}

// Typed text is kept on this device until it is sent. Files are not: an unused
// upload is deleted after a day.
const draftKey = (kind: SuggestionKind, user: string) => `claoj-suggest:${kind}:${user}`;

export function loadTyped<T>(kind: SuggestionKind, user: string): T | null {
    try {
        return JSON.parse(store.get(draftKey(kind, user)) ?? 'null');
    } catch {
        return null;
    }
}

export function saveTyped(kind: SuggestionKind, user: string, draft: unknown) {
    store.set(draftKey(kind, user), JSON.stringify(draft, (key, value) => (key === 'file' || key === 'proof' || key === 'folder' ? undefined : value)));
}

export const dropTyped = (kind: SuggestionKind, user: string) => store.del(draftKey(kind, user));

export const formatSize = (bytes: number) =>
    bytes < 1 << 20 ? `${Math.max(1, Math.round(bytes / 1024))} KB` : `${(bytes / (1 << 20)).toFixed(1)} MB`;
