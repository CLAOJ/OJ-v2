// Pure mappers between the admin API detail shapes and the edit forms.
// Kept free of React so the round-trips are unit-tested.
import type {
    AdminProblemDetail,
    AdminProblemCreateRequest,
    AdminProblemUpdateRequest,
    AdminContestDetail,
    AdminContestUpdateRequest,
    AdminContestCreateRequest,
    AdminComment,
    AdminCommentUpdateRequest,
    AdminNavigationBarDetail,
    AdminNavigationBarCreateRequest,
    AdminNavigationBarUpdateRequest,
    ContestProblemInput,
    ProblemLanguageLimit,
} from '@/types';
import type { ProblemFormData } from '@/components/admin/ProblemForm';
import type { ContestFormData } from '@/components/admin/ContestForm';

/** What the API accepts as a time limit: 0.001 to 60 seconds, in whole milliseconds. */
export const validTimeLimit = (seconds: number) =>
    seconds >= 0.001 && seconds <= 60 && Math.abs(seconds * 1000 - Math.round(seconds * 1000)) < 1e-6;

/** The own limits of a language as they stand in the boxes: seconds and MB. Empty ones follow the problem. */
export interface OwnLimit { time: string; memory: string }
export const NO_OWN_LIMIT: OwnLimit = { time: '', memory: '' };

/** Which of the two the API would refuse. A stored one from before today's rules stays valid until it is changed. */
export function ownLimitWrong({ time, memory }: OwnLimit, saved: OwnLimit = NO_OWN_LIMIT): keyof OwnLimit | undefined {
    if (time.trim() && time !== saved.time && !validTimeLimit(Number(time))) return 'time';
    return memory.trim() && memory !== saved.memory && !(Number(memory) >= 1) ? 'memory' : undefined;
}

/** The API stores both numbers of an own limit: an empty one takes the limit of the problem. Memory in KB. */
function ownLimitRow(id: string, { time, memory }: OwnLimit, { time_limit, memory_limit }: ProblemFormData): ProblemLanguageLimit {
    if (!time.trim() && !memory.trim()) return { language_id: Number(id), time_limit: null, memory_limit: null };
    return {
        language_id: Number(id),
        time_limit: time.trim() ? Number(time) : time_limit,
        memory_limit: memory.trim() ? Math.round(Number(memory) * 1024) : memory_limit,
    };
}

const pad = (n: number) => String(n).padStart(2, '0');

/** ISO timestamp → `datetime-local` value in the browser's time zone. */
export function toLocalInput(iso: string): string {
    if (!iso) return '';
    const d = new Date(iso);
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

/** `datetime-local` value (browser time zone) → RFC 3339 UTC. */
export function fromLocalInput(local: string): string {
    return new Date(local).toISOString();
}

export function problemToFormData(p: AdminProblemDetail): ProblemFormData {
    return {
        code: p.code,
        name: p.name,
        description: p.description,
        points: p.points,
        partial: p.partial,
        time_limit: p.time_limit,
        memory_limit: p.memory_limit,
        group_id: p.group_id,
        type_ids: [...p.type_ids],
        author_ids: [...p.author_ids],
        allowed_lang_ids: [...p.allowed_lang_ids],
        pdf_url: p.pdf_url,
        source: p.source,
        date: p.date ? toLocalInput(p.date) : '',
        license_id: p.license_id ?? undefined,
        og_image: p.og_image,
        summary: p.summary,
        is_full_markup: p.is_full_markup,
        submission_source_visibility_mode: p.submission_source_visibility_mode,
        testcase_visibility_mode: p.testcase_visibility_mode,
        is_organization_private: p.is_organization_private,
        organization_ids: [...p.organization_ids],
        banned_user_ids: [...p.banned_user_ids],
        suggester_id: p.suggester_id ?? undefined,
        curator_ids: [...p.curator_ids],
        tester_ids: [...p.tester_ids],
        language_limits: Object.fromEntries((p.language_limits ?? []).map(l =>
            [l.language_id, { time: String(l.time_limit ?? ''), memory: l.memory_limit === null ? '' : String(l.memory_limit / 1024) }])),
    };
}

function sharedProblemFields(data: ProblemFormData) {
    return {
        name: data.name,
        description: data.description,
        points: data.points,
        partial: data.partial,
        time_limit: data.time_limit,
        memory_limit: data.memory_limit,
        pdf_url: data.pdf_url ?? '',
        group_id: data.group_id,
        type_ids: data.type_ids ?? [],
        author_ids: data.author_ids ?? [],
        allowed_lang_ids: data.allowed_lang_ids ?? [],
        source: data.source ?? '',
        date: data.date ? fromLocalInput(data.date) : null,
        license_id: data.license_id ?? null,
        og_image: data.og_image ?? '',
        summary: data.summary ?? '',
        is_full_markup: data.is_full_markup ?? false,
        submission_source_visibility_mode: data.submission_source_visibility_mode,
        testcase_visibility_mode: data.testcase_visibility_mode,
        is_organization_private: data.is_organization_private ?? false,
        organization_ids: data.organization_ids ?? [],
        banned_user_ids: data.banned_user_ids ?? [],
        suggester_id: data.suggester_id ?? null,
        curator_ids: data.curator_ids ?? [],
        tester_ids: data.tester_ids ?? [],
    };
}

export function problemFormToCreate(data: ProblemFormData): AdminProblemCreateRequest {
    return { ...sharedProblemFields(data), code: data.code, pdf_later: !!data.pdf_later, is_manually_managed: !!data.is_manually_managed };
}

/** The same value; lists of ids have no order. */
const same = (a: unknown, b: unknown) => Array.isArray(a) && Array.isArray(b)
    ? a.length === b.length && a.every(v => b.includes(v))
    : a === b;

/**
 * Only what the form changed since `saved`, the values it was opened with: a field
 * that somebody else changed meanwhile, or that the form cannot show exactly, stays.
 *
 * PATCH ignores a null on `date`/`license_id`/`suggester_id` (nil = no change),
 * so an emptied field has to say so with its clear flag instead.
 */
export function problemFormToUpdate(data: ProblemFormData, saved: ProblemFormData): AdminProblemUpdateRequest {
    const before = new Map<string, unknown>(Object.entries(problemFormToCreate(saved)));
    const changed = Object.entries(problemFormToCreate(data)).filter(([key, value]) => !same(value, before.get(key)));
    const was = saved.language_limits ?? {};
    const limits = Object.entries(data.language_limits ?? {})
        .filter(([id, { time, memory }]) => time !== (was[Number(id)]?.time ?? '') || memory !== (was[Number(id)]?.memory ?? ''))
        .map(([id, limit]) => ownLimitRow(id, limit, data));
    return {
        ...Object.fromEntries(changed.map(([key, value]) => value === null ? [`clear_${key}`, true] : [key, value])),
        ...(limits.length > 0 && { language_limits: limits }),
    };
}

export function contestToFormData(c: AdminContestDetail): ContestFormData {
    return {
        key: c.key,
        name: c.name,
        description: c.description,
        summary: c.summary,
        start_time: toLocalInput(c.start_time),
        end_time: toLocalInput(c.end_time),
        time_limit: c.time_limit ? Math.round(c.time_limit / 60) : undefined,
        is_visible: c.is_visible,
        is_rated: c.is_rated,
        format_name: c.format_name || 'default',
        format_config: c.format_config ? JSON.stringify(c.format_config) : '',
        access_code: c.access_code || '',
        hide_problem_tags: c.hide_problem_tags,
        run_pretests_only: c.run_pretests_only,
        strict: c.strict,
        unlisted: c.unlisted,
        delayed_results: c.delayed_results,
        // Only delayed results have the choice; turning them on starts with "last".
        counted: c.delayed_results ? c.counted : 'last',
        is_organization_private: c.is_organization_private,
        rate_all: c.rate_all,
        rating_floor: c.rating_floor ?? undefined,
        rating_ceiling: c.rating_ceiling ?? undefined,
        performance_ceiling_override: c.performance_ceiling_override ?? undefined,
        scoreboard_visibility: c.scoreboard_visibility,
        scoreboard_cache_timeout: c.scoreboard_cache_timeout,
        points_precision: c.points_precision,
        is_private: c.is_private,
        hide_problem_authors: c.hide_problem_authors,
        show_short_display: c.show_short_display,
        use_clarifications: c.use_clarifications,
        push_announcements: c.push_announcements,
        limit_join_organizations: c.limit_join_organizations,
        og_image: c.og_image,
        logo_override_image: c.logo_override_image,
        problem_label_script: c.problem_label_script,
        author_ids: [...c.author_ids],
        curator_ids: [...c.curator_ids],
        tester_ids: [...c.tester_ids],
        tag_ids: [...c.tag_ids],
        problems: c.problems.map(p => ({
            problem_id: p.problem_id,
            points: p.points,
            partial: p.partial,
            is_pretested: p.is_pretested,
            max_submissions: p.max_submissions ?? undefined,
        })),
        organization_ids: [...c.organization_ids],
        banned_user_ids: [...c.banned_user_ids],
        private_contestant_ids: [...c.private_contestant_ids],
        view_scoreboard_user_ids: [...c.view_scoreboard_user_ids],
        join_organization_ids: [...c.join_organization_ids],
        class_ids: [...c.class_ids],
    };
}

/** Minutes from the form → seconds for the API (undefined when empty). */
const minutesToSeconds = (m: number | undefined) =>
    m && Number.isFinite(m) && m > 0 ? Math.round(m * 60) : undefined;

function sharedContestFields(data: ContestFormData) {
    return {
        name: data.name,
        description: data.description,
        summary: data.summary,
        start_time: fromLocalInput(data.start_time),
        end_time: fromLocalInput(data.end_time),
        is_visible: data.is_visible,
        is_rated: data.is_rated,
        format_name: data.format_name,
        format_config: data.format_config ?? '',
        access_code: data.access_code ?? '',
        hide_problem_tags: data.hide_problem_tags,
        run_pretests_only: data.run_pretests_only,
        strict: data.strict ?? false,
        unlisted: data.unlisted ?? false,
        delayed_results: data.delayed_results ?? false,
        ...(data.delayed_results ? { counted: data.counted ?? 'last' } : {}),
        is_organization_private: data.is_organization_private,
        rate_all: data.rate_all ?? false,
        rating_floor: data.rating_floor,
        rating_ceiling: data.rating_ceiling,
        performance_ceiling_override: data.performance_ceiling_override,
        scoreboard_visibility: data.scoreboard_visibility || 'V',
        scoreboard_cache_timeout: data.scoreboard_cache_timeout ?? 0,
        // 0 is a valid precision, so only an empty field is left out.
        points_precision: data.points_precision,
        is_private: data.is_private ?? false,
        hide_problem_authors: data.hide_problem_authors ?? false,
        show_short_display: data.show_short_display ?? false,
        // Omitted = the backend's v1 default (clarifications on).
        use_clarifications: data.use_clarifications,
        push_announcements: data.push_announcements ?? false,
        limit_join_organizations: data.limit_join_organizations ?? false,
        og_image: data.og_image ?? '',
        logo_override_image: data.logo_override_image ?? '',
        problem_label_script: data.problem_label_script ?? '',
        author_ids: data.author_ids ?? [],
        curator_ids: data.curator_ids ?? [],
        tester_ids: data.tester_ids ?? [],
        tag_ids: data.tag_ids ?? [],
        organization_ids: data.organization_ids ?? [],
        banned_user_ids: data.banned_user_ids ?? [],
        private_contestant_ids: data.private_contestant_ids ?? [],
        view_scoreboard_user_ids: data.view_scoreboard_user_ids ?? [],
        join_organization_ids: data.join_organization_ids ?? [],
        class_ids: data.class_ids ?? [],
    };
}

/** An emptied limit is sent as 0: the API reads an omitted one as "no change". */
const contestProblems = (data: ContestFormData): ContestProblemInput[] =>
    (data.problems ?? []).map(p => ({ ...p, max_submissions: p.max_submissions ?? 0 }));

/**
 * PATCH ignores an omitted rating floor/ceiling (nil = no change), so an
 * emptied field has to say so with its clear flag instead.
 */
export function contestFormToUpdate(data: ContestFormData, existing?: AdminContestDetail): AdminContestUpdateRequest {
    const clearFloor = data.rating_floor == null && existing?.rating_floor != null;
    const clearCeiling = data.rating_ceiling == null && existing?.rating_ceiling != null;
    const clearPerformance = data.performance_ceiling_override == null && existing?.performance_ceiling_override != null;
    return {
        ...sharedContestFields(data),
        key: data.key,
        time_limit: minutesToSeconds(data.time_limit) ?? 0,
        problems: contestProblems(data),
        rating_floor: clearFloor ? undefined : data.rating_floor,
        rating_ceiling: clearCeiling ? undefined : data.rating_ceiling,
        performance_ceiling_override: clearPerformance ? undefined : data.performance_ceiling_override,
        ...(clearFloor ? { clear_rating_floor: true } : {}),
        ...(clearCeiling ? { clear_rating_ceiling: true } : {}),
        ...(clearPerformance ? { clear_performance_ceiling_override: true } : {}),
    };
}

export function contestFormToCreate(data: ContestFormData): AdminContestCreateRequest {
    return {
        ...sharedContestFields(data),
        key: data.key,
        time_limit: minutesToSeconds(data.time_limit),
        problems: contestProblems(data),
    };
}

/**
 * PATCH only the fields the admin changed. An unchanged page must not be sent:
 * a stored v1 page code the backend pattern rejects would otherwise 400 a
 * body-only edit.
 */
export function commentUpdatePayload(
    current: AdminComment,
    next: { body: string; hidden: boolean; authorId?: number; page: string; reason: string },
): AdminCommentUpdateRequest {
    const data: AdminCommentUpdateRequest = {};
    if (next.body !== current.body) data.body = next.body;
    if (next.hidden !== current.hidden) data.hidden = next.hidden;
    if (next.authorId && next.authorId !== current.author_id) data.author_id = next.authorId;
    if (next.page !== current.page) data.page = next.page;
    if (next.reason) data.reason = next.reason;
    return data;
}

/**
 * PATCH only the fields the admin changed. An unchanged regex must not be
 * resent: a stored v1 Python-only pattern fails Go's compile check and would
 * block every other edit.
 */
export function navigationBarUpdatePayload(
    next: AdminNavigationBarCreateRequest,
    existing: AdminNavigationBarDetail,
): AdminNavigationBarUpdateRequest {
    const data: AdminNavigationBarUpdateRequest = {};
    if (next.label !== existing.label) data.label = next.label;
    if (next.path !== existing.path) data.path = next.path;
    if ((next.regex ?? '') !== (existing.regex ?? '')) data.regex = next.regex ?? '';
    if ((next.parent_id ?? null) !== (existing.parent_id ?? null)) data.parent_id = next.parent_id ?? null;
    const labels = Object.entries(next.labels ?? {}).filter(([language, name]) => name.trim() !== (existing.labels?.[language] ?? ''));
    if (labels.length) data.labels = Object.fromEntries(labels);
    return data;
}
