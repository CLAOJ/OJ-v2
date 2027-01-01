import api from './api';
import { uploadDirect } from './directUpload';
import type { ContestSort, ProblemSort, SortOrder, UserSort } from './listSort';
import type { TicketStatus } from './ticketStatus';
import type { Greeting, Season } from './season';
import type { AccessChanges } from './memberAccess';
import type {
    AdminUserDetail,
    AdminUserUpdateRequest,
    AdminContest,
    AdminContestCreateRequest,
    AdminProblem,
    AdminProblemCreateRequest,
    AdminProblemDiffResponse,
    AdminJudge,
    AdminJudgeDetail,
    AdminJudgeUpdateRequest,
    AdminJudgeCreateRequest,
    AdminUserCreateRequest,
    AdminRestriction,
    AdminRestrictionCreateRequest,
    AdminOrganizationDetail,
    AdminClassListResponse,
    AdminClassDetail,
    AdminClassCreateRequest,
    AdminClassUpdateRequest,
    AdminOrganizationRequestListResponse,
    AdminCommentLock,
    AdminCommentLockListResponse,
    AdminSubmissionDetail,
    AdminSubmissionUpdateRequest,
    Group,
    GroupDetail,
    GroupMembersResponse,
    PermissionInfo,
    PermissionObject,
    ProblemData,
    ProblemDataFile,
    ProblemDataUpdateRequest,
    TestCaseContent,
    TestCaseUpdateRequest,
    TestCaseReorderRequest,
    AdminSolution,
    AdminSolutionDetail,
    SolutionCreateRequest,
    SolutionUpdateRequest,
    AdminTicket,
    AdminTicketDetail,
    AdminTicketUpdateRequest,
    AdminTicketMessageUpdateRequest,
    AdminComment,
    AdminCommentUpdateRequest,
    AdminLanguage,
    AdminLanguageCreateRequest,
    AdminLanguageUpdateRequest,
    AdminLanguageDetail,
    AdminBlogPost,
    AdminBlogPostCreateRequest,
    AdminBlogPostUpdateRequest,
    AdminBlogPostDetail,
    AdminLicense,
    AdminLicenseCreateRequest,
    AdminLicenseUpdateRequest,
    AdminLicenseDetail,
    AdminUserListResponse,
    AdminRegistrationListResponse,
    AdminContestListResponse,
    AdminProblemListResponse,
    AdminJudgeListResponse,
    AdminOrganizationListResponse,
    AdminSubmissionListResponse,
    AdminCommentListResponse,
    AdminLanguageListResponse,
    AdminBlogPostListResponse,
    AdminLicenseListResponse,
    AdminProblemGroupListResponse,
    AdminProblemTypeListResponse,
    AdminProblemGroup,
    AdminProblemType,
    AdminProblemGroupCreateRequest,
    AdminProblemGroupUpdateRequest,
    AdminProblemTypeCreateRequest,
    AdminProblemTypeUpdateRequest,
    AdminSolutionListResponse,
    AdminTicketListResponse,
    AdminNavigationBar,
    AdminNavigationBarDetail,
    AdminNavigationBarCreateRequest,
    AdminNavigationBarUpdateRequest,
    AdminNavigationBarListResponse,
    AdminMiscConfig,
    AdminMiscConfigDetail,
    AdminMiscConfigCreateRequest,
    AdminMiscConfigUpdateRequest,
    AdminMiscConfigListResponse,
    AdminFlatPageDetail,
    AdminFlatPageCreateRequest,
    AdminFlatPageUpdateRequest,
    AdminFlatPageListResponse,
    AdminRedirect,
    AdminRedirectCreateRequest,
    AdminRedirectUpdateRequest,
    AdminRedirectListResponse,
    LanguageLimit,
    AdminLanguageLimit,
    AdminLanguageLimitCreateRequest,
    AdminLanguageLimitUpdateRequest,
    AdminLanguageLimitListResponse,
    AdminAchievement,
    AdminAchievementListResponse,
    AdminAchievementCreateRequest,
    AdminAchievementUpdateRequest,
    AdminProblemDetail,
    AdminProblemUpdateRequest,
    AdminContestDetail,
    AdminContestUpdateRequest,
    ContestAnnouncement,
} from '@/types';
import type {
    BurstFlagDetail,
    BurstFlagListResponse,
    BurstFlagStatus,
} from '@/lib/burstFlag';

/** Builds a query string from non-empty params. */
function qs(params: Record<string, string | number | undefined>): string {
    const sp = new URLSearchParams();
    for (const [k, v] of Object.entries(params)) {
        if (v !== undefined && v !== '') sp.set(k, String(v));
    }
    return sp.toString();
}

// ============================================================
// ADMIN PROBLEM DATA API
// ============================================================

export interface ProblemTestCase {
    id: number;
    order: number;
    input_file: string;
    output_file: string;
}

const UPLOAD_CHUNK = 4 << 20; // backend accepts up to 8 MiB per slice
const MULTIPART = { headers: { 'Content-Type': 'multipart/form-data' } };

export interface PolygonUpload {
    upload_id: string;
    chunks: number;
}

// Sends a file in slices to <url>/chunk, 3 tries each; the caller then names it by upload_id.
export async function uploadSlices(url: string, file: File, onProgress?: (percent: number) => void, slice = UPLOAD_CHUNK): Promise<PolygonUpload> {
    const uploadId = crypto.randomUUID().replace(/-/g, '');
    const chunks = Math.ceil(file.size / slice);
    for (let i = 0; i < chunks; i++) {
        const part = new FormData();
        part.append('upload_id', uploadId);
        part.append('index', String(i));
        part.append('chunk', file.slice(i * slice, (i + 1) * slice), 'chunk');
        for (let attempt = 1; ; attempt++) {
            try {
                await api.post(`${url}/chunk`, part, MULTIPART);
                break;
            } catch (err) {
                if (attempt >= 3) throw err;
            }
        }
        onProgress?.(Math.round(((i + 1) * 100) / chunks));
    }
    return { upload_id: uploadId, chunks };
}

/** Whether the judges were given the changed tests; the change is saved either way. */
export interface JudgeSync {
    judge_synced?: boolean;
    judge_sync_error?: string;
}

export const adminProblemDataApi = {
    detail: (code: string) =>
        api.get<ProblemData>(`/admin/problem/${code}/data`),

    // A .zip over UPLOAD_CHUNK goes up in slices (POST .../data/chunk, 3 tries
    // each) and is then named by upload_id, so no single request is big enough
    // to hit the 100 s Cloudflare timeout on a slow path.
    upload: async (code: string, formData: FormData, onProgress?: (percent: number) => void) => {
        const url = `/admin/problem/${code}/data`;
        const files = [...formData.values()].filter((v): v is File => v instanceof File);
        const zip = files.length === 1 && files[0].name.toLowerCase().endsWith('.zip') && files[0].size > UPLOAD_CHUNK ? files[0] : null;
        if (!zip) return api.post<{ success: boolean; test_cases: ProblemTestCase[] } & JudgeSync>(url, formData, MULTIPART);

        const { upload_id, chunks } = await uploadSlices(url, zip, onProgress);
        const finish = new FormData();
        for (const [k, v] of formData) if (!(v instanceof File)) finish.append(k, v);
        finish.append('upload_id', upload_id);
        finish.append('chunks', String(chunks));
        finish.append('filename', zip.name);
        return api.post<{ success: boolean; test_cases: ProblemTestCase[] } & JudgeSync>(url, finish, MULTIPART);
    },

    deleteTestCase: (code: string, testCaseId: number) =>
        api.delete<JudgeSync>(`/admin/problem/${code}/data/testcase/${testCaseId}`),

    deleteAllTestCases: (code: string) =>
        api.delete<{ deleted: number } & JudgeSync>(`/admin/problem/${code}/data/testcases`),

    downloadAll: (code: string) =>
        api.get<Blob>(`/admin/problem/${code}/data/download`, { responseType: 'blob' }),

    reorder: (code: string, data: TestCaseReorderRequest) =>
        api.patch<{ success: boolean; test_cases: ProblemTestCase[] } & JudgeSync>(`/admin/problem/${code}/data/reorder`, data),

    /** Gives the judges the tests again, after a change they did not get. */
    sync: (code: string) =>
        api.post<JudgeSync>(`/admin/problem/${code}/data/sync`),

    files: (code: string) =>
        api.get<{ files: ProblemDataFile[] }>(`/admin/problem/${code}/data/files`),

    getFileContent: (code: string, path: string) =>
        api.get<{ content: string; encoding?: string }>(`/admin/problem/${code}/data/file/${encodeURIComponent(path)}`),

    deleteFile: (code: string, path: string) =>
        api.delete(`/admin/problem/${code}/data/file/${encodeURIComponent(path)}`),

    getTestCaseContent: (code: string, testCaseId: number) =>
        api.get<TestCaseContent>(`/admin/problem/${code}/data/testcase/${testCaseId}/content`),

    updateTestCase: (code: string, testCaseId: number, data: TestCaseUpdateRequest) =>
        api.patch<{ success: boolean } & JudgeSync>(`/admin/problem/${code}/data/testcase/${testCaseId}`, data),

    // PDF Statement endpoints
    uploadPdf: async (code: string, file: File) => {
        const direct = await uploadDirect(`/admin/uploads/sign?purpose=pdf&problem=${encodeURIComponent(code)}`, file,
            key => api.post<{ message: string; pdf_url: string; pdf_path?: string }>(`/admin/problem/${code}/pdf/commit`, { key }));
        if (direct) return direct;
        const formData = new FormData();
        formData.append('pdf_file', file);
        return api.post<{ message: string; pdf_url: string; pdf_path?: string }>(`/admin/problem/${code}/pdf`, formData, {
            headers: { 'Content-Type': 'multipart/form-data' }
        });
    },

    deletePdf: (code: string) =>
        api.delete<{ message: string }>(`/admin/problem/${code}/pdf`),
};

// ============================================================
// ADMIN POLYGON IMPORT API
// ============================================================

/** A note about a package or, with `error` in place of `text`, a refusal. */
export interface PolygonMessage {
    code: string;
    args: Record<string, string> | null;
    text: string;
}

export interface PolygonPreview {
    short_name: string;
    name: string;
    time_limit: number; // seconds
    memory_limit: number; // KB
    tests: number;
    subtasks: { points: number; tests: number; needs: number[] }[];
    checker: 'standard' | 'testlib' | 'interactive';
    statement: { kind: 'pdf' | 'latex' | 'none'; language: string };
    notes: PolygonMessage[];
}

export interface PolygonImportOptions {
    code: string;
    name: string;
    points: number;
    group_id?: number;
    allowed_lang_ids: number[];
}

const POLYGON_URL = '/admin/problems/import-polygon';

export const adminPolygonApi = {
    upload: (file: File, onProgress?: (percent: number) => void) => uploadSlices(POLYGON_URL, file, onProgress),

    preview: (upload: PolygonUpload) => api.post<PolygonPreview>(`${POLYGON_URL}/preview`, upload),

    create: (upload: PolygonUpload, options: PolygonImportOptions) =>
        api.post<{ success: boolean; problem: { code: string } }>(POLYGON_URL, { ...upload, ...options }),
};

// ============================================================
// ADMIN USER API
// ============================================================


export const adminUserApi = {
    list: (page: number = 1, pageSize: number = 50, filters: {
        search?: string;
        staff?: 'true' | 'false';
        superuser?: 'true' | 'false';
        active?: 'true' | 'false';
        group_id?: number;
        sort?: UserSort;
        order?: SortOrder;
    } = {}) =>
        api.get<AdminUserListResponse>(`/admin/users?${qs({ page, page_size: pageSize, ...filters })}`),

    detail: (id: number) =>
        api.get<AdminUserDetail>(`/admin/user/${id}`),

    update: (id: number, data: AdminUserUpdateRequest) =>
        api.patch(`/admin/user/${id}`, data),

    /** Role, groups, permissions and name style, all or nothing. */
    /** `version` is `access_version` of the detail: 409 `changed` when somebody else changed the rights since. */
    saveAccess: (id: number, access: AccessChanges & { version?: string }) =>
        api.put<{ success: boolean; version: string }>(`/admin/user/${id}/access`, access),

    /** Disable-only: enabling 2FA must go through the user's own setup flow. */
    setSecurity: (id: number, flags: { totp_enabled?: false; webauthn_enabled?: false }) =>
        api.post<{
            success: boolean;
            is_totp_enabled: boolean;
            is_webauthn_enabled: boolean;
            webauthn_credential_count: number;
        }>(`/admin/user/${id}/security`, flags),

    delete: (id: number) =>
        api.delete(`/admin/user/${id}`),

    ban: (id: number, reason: string) =>
        api.post(`/admin/user/${id}/ban`, { reason }),

    create: (data: AdminUserCreateRequest) =>
        api.post<{ success: boolean; user: { id: number; username: string } }>('/admin/users', data),

    setPassword: (id: number, password: string) =>
        api.post<{ success: boolean }>(`/admin/user/${id}/password`, { password }),

    unban: (id: number) =>
        api.post(`/admin/user/${id}/unban`),

    /** Restrictions of one profile, newest first (judge.restrict_user). */
    listRestrictions: (id: number) =>
        api.get<{ data: AdminRestriction[] }>(`/admin/user/${id}/restrictions`),

    createRestriction: (id: number, data: AdminRestrictionCreateRequest) =>
        api.post<AdminRestriction>(`/admin/user/${id}/restrictions`, data),

    liftRestriction: (restrictionId: number) =>
        api.post<{ success: boolean }>(`/admin/restriction/${restrictionId}/lift`),

    /** Superuser only: open an impersonated session as judge_profile id. */
    impersonate: (id: number) =>
        api.post<{ success: boolean; user: { id: number; username: string } }>(`/admin/impersonate/${id}`),

    exitImpersonation: () =>
        api.post<{ success: boolean; user: { id: number; username: string } }>('/admin/impersonate/exit'),
};

// ============================================================
// ADMIN BURST FLAGS API (judge.restrict_user)
// ============================================================

export const adminBurstApi = {
    list: (status: BurstFlagStatus = 'open') =>
        api.get<BurstFlagListResponse>(`/admin/burst-flags?status=${status}`),

    detail: (id: number) =>
        api.get<BurstFlagDetail>(`/admin/burst-flag/${id}`),

    decide: (id: number, data: { status: 'dismissed' | 'actioned'; note: string }) =>
        api.post<{ success: boolean }>(`/admin/burst-flag/${id}/decision`, data),

    archive: (id: number) =>
        api.post<{ success: boolean }>(`/admin/burst-flag/${id}/archive`),

    referenceCheck: (id: number, problemIds?: number[]) =>
        api.post<{ success: boolean }>(`/admin/burst-flag/${id}/reference-check`,
            problemIds ? { problem_ids: problemIds } : {}),

    reportUrl: (id: number, reportPath: string, file = 'index.html') =>
        `${api.defaults.baseURL}/admin/burst-flag/${id}/report/${reportPath}/${file}`,
};

// ============================================================
// ADMIN REGISTRATION (account activation) API
// ============================================================

export const adminRegistrationApi = {
    list: (page: number = 1, pageSize: number = 50, filters: {
        search?: string;
        status?: 'pending' | 'active' | 'all';
        order?: SortOrder;
    } = {}) =>
        api.get<AdminRegistrationListResponse>(`/admin/registrations?${qs({ page, page_size: pageSize, ...filters })}`),

    /** :userId is auth_user.id. Idempotent; no-op when already active. */
    activate: (userId: number) =>
        api.post<{ success: boolean; already_active: boolean }>(`/admin/registration/${userId}/activate`),

    /** Superuser only; 400 when the account is already active. */
    resend: (userId: number) =>
        api.post<{ success: boolean }>(`/admin/registration/${userId}/resend`),
};

// ============================================================
// ADMIN CONTEST API
// ============================================================


export const adminContestApi = {
    list: (page: number = 1, pageSize: number = 50, filters: {
        search?: string;
        status?: 'upcoming' | 'ongoing' | 'past';
        sort?: ContestSort;
        order?: SortOrder;
    } = {}) =>
        api.get<AdminContestListResponse>(`/admin/contests?${qs({ page, page_size: pageSize, ...filters })}`),

    detail: (key: string) =>
        api.get<AdminContestDetail>(`/admin/contest/${key}`),

    create: (data: AdminContestCreateRequest) =>
        api.post<{ success: boolean; contest: AdminContest }>('/admin/contests', data),

    update: (key: string, data: AdminContestUpdateRequest) =>
        api.patch(`/admin/contest/${key}`, data),

    delete: (key: string) =>
        api.delete(`/admin/contest/${key}`),
    lock: (key: string, lockedAfter: string | null) =>
        api.post<{ success: boolean; message: string; locked: boolean }>(`/admin/contest/${key}/lock`, { locked_after: lockedAfter }),

    rate: (key: string) =>
        api.post<{ queued: boolean }>(`/admin/contest/${key}/rate`),

    ratingDecay: () =>
        api.get<{ enabled: boolean }>('/admin/rating-decay'),

    setRatingDecay: (enabled: boolean) =>
        api.put<{ enabled: boolean }>('/admin/rating-decay', { enabled }),

    clone: (key: string, data: {
        new_key: string;
        new_name: string;
        copy_problems?: boolean;
        copy_settings?: boolean;
        new_start_time?: string;
        new_end_time?: string;
    }) =>
        api.post<{ success: boolean; message: string; new_contest: AdminContest }>(`/admin/contest/${key}/clone`, data),

    disqualifyParticipation: (key: string, participationId: number) =>
        api.post<{ message: string; participation: { id: number; is_disqualified: boolean } }>(
            `/admin/contest/${key}/participation/${participationId}/disqualify`
        ),

    undisqualifyParticipation: (key: string, participationId: number) =>
        api.post<{ message: string; participation: { id: number; is_disqualified: boolean } }>(
            `/admin/contest/${key}/participation/${participationId}/undisqualify`
        ),
};

// ============================================================
// ADMIN CONTEST ANNOUNCEMENTS API
// ============================================================

export const announcementApi = {
    list: (key: string) =>
        api.get<{ data: ContestAnnouncement[] }>(`/admin/contest/${key}/announcements`),

    create: (key: string, data: { title: string; description: string }) =>
        api.post<ContestAnnouncement>(`/admin/contest/${key}/announcements`, data),

    update: (key: string, id: number, data: { title: string; description: string }) =>
        api.patch<ContestAnnouncement>(`/admin/contest/${key}/announcements/${id}`, data),

    delete: (key: string, id: number) =>
        api.delete<{ message: string }>(`/admin/contest/${key}/announcements/${id}`),
};

// ============================================================
// ADMIN PROBLEM API
// ============================================================


export const adminProblemApi = {
    list: (page: number = 1, pageSize: number = 50, filters: {
        search?: string;
        is_public?: 'true' | 'false';
        group_id?: number;
        creator?: string;
        year?: number;
        sort?: ProblemSort;
        order?: SortOrder;
    } = {}) =>
        api.get<AdminProblemListResponse>(`/admin/problems?${qs({ page, page_size: pageSize, ...filters })}`),

    detail: (code: string) =>
        api.get<AdminProblemDetail>(`/admin/problem/${code}`),

    // Setter diff matrix source: every submission's per-test-case results.
    diff: (code: string, user?: string) =>
        api.get<AdminProblemDiffResponse>(`/admin/problem/${code}/diff?${qs({ user })}`),

    create: (data: AdminProblemCreateRequest) =>
        api.post<{ success: boolean; problem: AdminProblem }>('/admin/problems', data),

    update: (code: string, data: AdminProblemUpdateRequest) =>
        api.patch(`/admin/problem/${code}`, data),

    delete: (code: string) =>
        api.delete(`/admin/problem/${code}`),

    clone: (code: string, data: {
        new_code: string;
        new_name: string;
        copy_data?: boolean;
        copy_authors?: boolean;
        copy_settings?: boolean;
        new_description?: string;
        new_summary?: string;
    }) =>
        api.post<{ success: boolean; new_problem: { id: number; code: string; name: string } }>(
            `/admin/problem/${code}/clone`,
            data
        ),
};

// ============================================================
// ADMIN JUDGE API
// ============================================================


export const adminJudgeApi = {
    list: (page: number = 1, pageSize: number = 50) =>
        api.get<AdminJudgeListResponse>(`/admin/judges?page=${page}&page_size=${pageSize}`),

    detail: (id: number) =>
        api.get<AdminJudgeDetail>(`/admin/judge/${id}`),

    block: (id: number) =>
        api.post(`/admin/judge/${id}/block`),

    unblock: (id: number) =>
        api.post(`/admin/judge/${id}/unblock`),

    enable: (id: number) =>
        api.post(`/admin/judge/${id}/enable`),

    disable: (id: number) =>
        api.post(`/admin/judge/${id}/disable`),

    update: (id: number, data: AdminJudgeUpdateRequest) =>
        api.patch(`/admin/judge/${id}`, data),

    create: (data: AdminJudgeCreateRequest) =>
        api.post<{ id: number; name: string; auth_key: string }>('/admin/judges', data),

    delete: (id: number) =>
        api.delete<{ success: boolean }>(`/admin/judge/${id}`),
};

// ============================================================
// ADMIN ORGANIZATION API
// ============================================================


export interface AdminOrganizationUpdateRequest {
    name?: string;
    slug?: string;
    short_name?: string;
    about?: string;
    is_open?: boolean;
    is_unlisted?: boolean;
    slots?: number;
    clear_slots?: boolean;
    access_code?: string;
    logo_override_image?: string;
    admins?: number[];
    can_create_problems?: boolean;
}

export interface AdminOrganizationCreateRequest {
    name: string;
    slug: string;
    short_name: string;
    about?: string;
    is_open?: boolean;
    is_unlisted?: boolean;
    slots?: number;
    access_code?: string;
    logo_override_image?: string;
    admins?: number[];
}

export const adminOrganizationApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string) =>
        api.get<AdminOrganizationListResponse>(`/admin/organizations?${qs({ page, page_size: pageSize, search })}`),

    get: (id: number) =>
        api.get<AdminOrganizationDetail>(`/admin/organization/${id}`),

    create: (data: AdminOrganizationCreateRequest) =>
        api.post<AdminOrganizationDetail>('/admin/organizations', data),

    update: (id: number, data: AdminOrganizationUpdateRequest) =>
        api.patch<AdminOrganizationDetail>(`/admin/organization/${id}`, data),

    recalculate: (id: number) =>
        api.post<{ performance_points: number }>(`/admin/organization/${id}/recalculate`),

    delete: (id: number) =>
        api.delete(`/admin/organization/${id}`),
};

// ============================================================
// ADMIN CLASS API (contest picker source + v1 ClassAdmin CRUD)
// ============================================================

export const adminClassApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string, organizationId?: number) =>
        api.get<AdminClassListResponse>(`/admin/classes?${qs({ page, page_size: pageSize, search, organization_id: organizationId })}`),

    detail: (id: number) =>
        api.get<AdminClassDetail>(`/admin/class/${id}`),

    create: (data: AdminClassCreateRequest) =>
        api.post<{ message: string; class: AdminClassDetail }>('/admin/classes', data),

    update: (id: number, data: AdminClassUpdateRequest) =>
        api.patch<{ message: string; class: AdminClassDetail }>(`/admin/class/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/class/${id}`),
};

// ============================================================
// ADMIN ORGANIZATION REQUESTS (read-only; v1 OrganizationRequestAdmin)
// ============================================================

export const adminOrganizationRequestApi = {
    list: (page: number = 1, pageSize: number = 20, filters: { search?: string; state?: string } = {}) =>
        api.get<AdminOrganizationRequestListResponse>(`/admin/organization-requests?${qs({ page, page_size: pageSize, ...filters })}`),
};

// ============================================================
// ADMIN COMMENT LOCKS (v1 judge_commentlock)
// ============================================================

export const adminCommentLockApi = {
    list: (page: number = 1, pageSize: number = 20, search?: string) =>
        api.get<AdminCommentLockListResponse>(`/admin/comment-locks?${qs({ page, page_size: pageSize, search })}`),

    create: (page: string) =>
        api.post<{ message: string; lock: AdminCommentLock }>('/admin/comment-locks', { page }),

    update: (id: number, page: string) =>
        api.patch<{ message: string; lock: AdminCommentLock }>(`/admin/comment-lock/${id}`, { page }),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/comment-lock/${id}`),
};

export interface AdminStreakFreeze {
    id: number;
    day: string;
    quantity: number;
    reason: string;
    user: { id: number; username: string } | null;
    created_at: string;
}

export const adminStreakFreezeApi = {
    list: () => api.get<{ data: AdminStreakFreeze[] }>('/admin/streak-freezes'),

    create: (body: { day: string; quantity: number; reason: string; username?: string }) =>
        api.post<{ message: string; grant: AdminStreakFreeze }>('/admin/streak-freezes', body),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/streak-freeze/${id}`),
};

// ============================================================
// ADMIN SUBMISSION API
// ============================================================


export interface BatchRejudgeRequest {
    submission_ids?: number[];
    filters?: {
        user_id?: number;
        problem_id?: number;
        problem_code?: string;
        language_id?: number;
        status?: string;
        result?: string;
        from_date?: string;
        to_date?: string;
    };
    dry_run?: boolean;
}

export interface BatchRejudgeResponse {
    success?: boolean;
    count: number;
    message: string;
}


export interface BatchRescoreRequest {
    submission_ids?: number[];
    problem_id?: number;
    user_id?: number;
    dry_run?: boolean;
}

export interface BatchRescoreResponse {
    rescored: number;
    total: number;
    message: string;
}

export const adminSubmissionApi = {
    list: (page: number = 1, pageSize: number = 50, filters: { user?: string; problem?: string; result?: string; status?: string; language?: string } = {}) =>
        api.get<AdminSubmissionListResponse>(`/admin/submissions?${qs({ page, page_size: pageSize, ...filters })}`),

    detail: (id: number) =>
        api.get<AdminSubmissionDetail>(`/admin/submission/${id}`),

    update: (id: number, data: AdminSubmissionUpdateRequest) =>
        api.patch<{ success: boolean; message: string }>(`/admin/submission/${id}`, data),

    bulkDelete: (ids: number[]) =>
        api.post<{ success: boolean; deleted: number; message: string }>('/admin/submissions/bulk-delete', { ids }),

    rejudge: (id: number) =>
        api.post(`/admin/submission/${id}/rejudge`),

    abort: (id: number) =>
        api.post<{ success: boolean; message: string }>(`/admin/submission/${id}/abort`),

    delete: (id: number) =>
        api.delete<{ success: boolean; message: string }>(`/admin/submission/${id}`),

    batchRejudge: (data: BatchRejudgeRequest) =>
        api.post<BatchRejudgeResponse>('/admin/submissions/batch-rejudge', data),

    rescore: (id: number) =>
        api.post<{ message: string; submission_id: number }>(`/admin/submission/${id}/rescore`),

    batchRescore: (data: BatchRescoreRequest) =>
        api.post<BatchRescoreResponse>('/admin/submissions/batch-rescore', data),

    rescoreAll: (problemCode: string) =>
        api.post<BatchRescoreResponse>(`/admin/problem/${problemCode}/rescore-all`),

};

// ============================================================
// ADMIN GROUPS & PERMISSIONS API
// ============================================================


export interface GroupCreateRequest {
    name: string;
    permission_ids: number[];
}

export interface GroupUpdateRequest {
    name?: string;
    permission_ids?: number[];
    /** Key of an optional style, '' for none. */
    name_style?: string;
    /** From the detail: 409 `changed` when somebody else changed the group since. */
    version?: string;
    /** Accepts that people outside the group lose the style (409 `style_in_use`). */
    confirm?: boolean;
    /** New permissions that the group shall not get. */
    dismiss_permission_ids?: number[];
}

export const adminGroupsApi = {
    list: () =>
        api.get<{ data: Group[] }>('/admin/groups'),

    detail: (id: number) =>
        api.get<GroupDetail>(`/admin/group/${id}`),

    create: (data: GroupCreateRequest) =>
        api.post<{ id: number; name: string }>('/admin/groups', data),

    update: (id: number, data: GroupUpdateRequest) =>
        api.patch<{ success: boolean }>(`/admin/group/${id}`, data),

    deletion: (id: number) =>
        api.get<{ members: number; freed_style: string }>(`/admin/group/${id}/deletion`),

    delete: (id: number) =>
        api.delete(`/admin/group/${id}`),

    /** All groups, the highest first. */
    reorder: (ids: number[]) =>
        api.put('/admin/group-order', { ids }),

    /** Makes these the groups of an optional name style. */
    setStyleGroups: (style: string, groupIds: number[], confirm = false) =>
        api.put(`/admin/name-style/${style}/groups`, { group_ids: groupIds, confirm }),

    permissions: () =>
        api.get<{ data: PermissionInfo[]; objects?: PermissionObject[] }>('/admin/permissions'),

    members: (id: number, page: number = 1, pageSize: number = 100, search: string = '') =>
        api.get<GroupMembersResponse>(
            `/admin/group/${id}/members?${qs({ page, page_size: pageSize, search })}`
        ),

    addMember: (groupId: number, profileId: number) =>
        api.post<void>(`/admin/group/${groupId}/members`, { user_id: profileId }),

    removeMember: (groupId: number, profileId: number) =>
        api.delete<void>(`/admin/group/${groupId}/members/${profileId}`),
};

// ============================================================
// ADMIN SOLUTION API
// ============================================================


export const adminSolutionApi = {
    list: (page: number = 1, pageSize: number = 50) =>
        api.get<AdminSolutionListResponse>(`/admin/solutions?page=${page}&page_size=${pageSize}`),

    /** The editorial row of one problem (v1 allows at most one per problem). */
    forProblem: (code: string) =>
        api.get<AdminSolutionListResponse>(`/admin/solutions?problem=${encodeURIComponent(code)}&page_size=1`),

    detail: (id: number) =>
        api.get<AdminSolutionDetail>(`/admin/solution/${id}`),

    create: (data: SolutionCreateRequest) =>
        api.post<{ success: boolean; solution: { id: number } }>('/admin/solutions', data),

    update: (id: number, data: SolutionUpdateRequest) =>
        api.patch<{ success: boolean }>(`/admin/solution/${id}`, data),

    delete: (id: number) =>
        api.delete(`/admin/solution/${id}`),
};

// ============================================================
// ADMIN TICKET API
// ============================================================


export interface AdminTicketAssignRequest {
    profile_ids: number[];
}

export const adminTicketApi = {
    list: (page: number = 1, pageSize: number = 50, filters?: {
        search?: string;
        status?: 'open' | 'closed';
        assigned?: 'true' | 'false';
        is_contributive?: 'true' | 'false';
    }) => {
        const params = new URLSearchParams({
            page: page.toString(),
            page_size: pageSize.toString(),
            ...filters,
        });
        return api.get<AdminTicketListResponse>(`/admin/tickets?${params.toString()}`);
    },

    detail: (id: number) =>
        api.get<AdminTicketDetail>(`/admin/ticket/${id}`),

    assign: (id: number, profileIds: number[]) =>
        api.post<{ message: string }>(`/admin/ticket/${id}/assign`, { profile_ids: profileIds }),

    toggleOpen: (id: number) =>
        api.post<{ message: string; is_open: boolean }>(`/admin/ticket/${id}/toggle`),

    setStatus: (id: number, status: TicketStatus) =>
        api.post<{ message: string; status: TicketStatus; is_open: boolean; is_contributive: boolean }>(
            `/admin/ticket/${id}/status`,
            { status },
        ),

    setContributive: (id: number, isContributive: boolean) =>
        api.post<{ message: string; is_contributive: boolean }>(`/admin/ticket/${id}/set-contributive`, { is_contributive: isContributive }),

    updateNotes: (id: number, notes: string) =>
        api.patch<{ message: string }>(`/admin/ticket/${id}/notes`, { notes }),

    update: (id: number, data: AdminTicketUpdateRequest) =>
        api.patch<{ message: string }>(`/admin/ticket/${id}`, data),

    updateMessage: (id: number, messageId: number, data: AdminTicketMessageUpdateRequest) =>
        api.patch<{ message: string }>(`/admin/ticket/${id}/message/${messageId}`, data),

    deleteMessage: (id: number, messageId: number) =>
        api.delete<{ message: string }>(`/admin/ticket/${id}/message/${messageId}`),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/ticket/${id}`),
};

// ============================================================
// ADMIN COMMENT API
// ============================================================


export const adminCommentApi = {
    list: (page: number = 1, pageSize: number = 50, filters?: {
        search?: string;
        hidden?: 'true' | 'false';
        page_type?: 'problem' | 'editorial' | 'contest' | 'blog' | 'lesson';
    }) => {
        const params = new URLSearchParams({
            page: page.toString(),
            page_size: pageSize.toString(),
            ...filters,
        });
        return api.get<AdminCommentListResponse>(`/admin/comments?${params.toString()}`);
    },

    update: (id: number, data: AdminCommentUpdateRequest) =>
        api.patch<{ message: string; comment: { id: number; body: string; hidden: boolean } }>(`/admin/comment/${id}`, data),

    bulkHide: (ids: number[], hidden: boolean) =>
        api.post<{ updated: number; hidden: boolean }>('/admin/comments/bulk-hide', { ids, hidden }),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/comment/${id}`),
};

// ============================================================
// ADMIN LANGUAGE API
// ============================================================


export const adminLanguageApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string) =>
        api.get<AdminLanguageListResponse>(`/admin/languages?${qs({ page, page_size: pageSize, search })}`),

    detail: (id: number) =>
        api.get<AdminLanguageDetail>(`/admin/language/${id}`),

    create: (data: AdminLanguageCreateRequest) =>
        api.post<{ message: string; language: { id: number; key: string } }>('/admin/languages', data),

    update: (id: number, data: AdminLanguageUpdateRequest) =>
        api.patch<{ message: string; language: { id: number; key: string } }>(`/admin/language/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/language/${id}`),
};

// ============================================================
// ADMIN BLOG POST API
// ============================================================


export const adminBlogPostApi = {
    list: (page: number = 1, pageSize: number = 50, filters: {
        search?: string;
        visible?: 'true' | 'false';
    } = {}) =>
        api.get<AdminBlogPostListResponse>(`/admin/blog-posts?${qs({ page, page_size: pageSize, ...filters })}`),

    detail: (id: number) =>
        api.get<AdminBlogPostDetail>(`/admin/blog-post/${id}`),

    create: (data: AdminBlogPostCreateRequest) =>
        api.post<{ message: string; blog_post: { id: number; slug: string } }>('/admin/blog-posts', data),

    update: (id: number, data: AdminBlogPostUpdateRequest) =>
        api.patch<{ message: string; blog_post: { id: number; slug: string } }>(`/admin/blog-post/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/blog-post/${id}`),
};

// ============================================================
// ADMIN MARKDOWN MEDIA API
// ============================================================

export const adminMediaApi = {
    uploadImage: async (file: File) => {
        const direct = await uploadDirect('/admin/uploads/sign?purpose=image', file,
            key => api.post<{ url: string }>('/admin/markdown/image/commit', { key, name: file.name }));
        if (direct) return direct;
        const formData = new FormData();
        formData.append('image', file);
        return api.post<{ url: string }>('/admin/markdown/image', formData, {
            headers: { 'Content-Type': 'multipart/form-data' },
        });
    },
};

// ============================================================
// ADMIN LICENSE API
// ============================================================


export const adminLicenseApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string) =>
        api.get<AdminLicenseListResponse>(`/admin/licenses?${qs({ page, page_size: pageSize, search })}`),

    detail: (id: number) =>
        api.get<AdminLicenseDetail>(`/admin/license/${id}`),

    create: (data: AdminLicenseCreateRequest) =>
        api.post<{ message: string; license: { id: number; key: string } }>('/admin/licenses', data),

    update: (id: number, data: AdminLicenseUpdateRequest) =>
        api.patch<{ message: string; license: { id: number; key: string } }>(`/admin/license/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/license/${id}`),
};

// ============================================================
// ADMIN PROBLEM TAXONOMY API
// ============================================================



export const adminProblemGroupApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string) =>
        api.get<AdminProblemGroupListResponse>(`/admin/problem-groups?${qs({ page, page_size: pageSize, search })}`),

    detail: (id: number) =>
        api.get<AdminProblemGroup>(`/admin/problem-group/${id}`),

    create: (data: AdminProblemGroupCreateRequest) =>
        api.post<{ message: string; group: { id: number; name: string } }>('/admin/problem-groups', data),

    update: (id: number, data: AdminProblemGroupUpdateRequest) =>
        api.patch<{ message: string; group: { id: number; name: string } }>(`/admin/problem-group/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/problem-group/${id}`),
};

export const adminProblemTypeApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string) =>
        api.get<AdminProblemTypeListResponse>(`/admin/problem-types?${qs({ page, page_size: pageSize, search })}`),

    detail: (id: number) =>
        api.get<AdminProblemType>(`/admin/problem-type/${id}`),

    create: (data: AdminProblemTypeCreateRequest) =>
        api.post<{ message: string; type: { id: number; name: string } }>('/admin/problem-types', data),

    update: (id: number, data: AdminProblemTypeUpdateRequest) =>
        api.patch<{ message: string; type: { id: number; name: string } }>(`/admin/problem-type/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/problem-type/${id}`),
};

// ============================================================
// ADMIN NAVIGATION BAR API (Task #51)
// ============================================================

export const adminNavigationBarApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string) =>
        api.get<AdminNavigationBarListResponse>(`/admin/navigation-bars?${qs({ page, page_size: pageSize, search })}`),

    detail: (id: number) =>
        api.get<AdminNavigationBarDetail>(`/admin/navigation-bar/${id}`),

    create: (data: AdminNavigationBarCreateRequest) =>
        api.post<{ message: string; navigation_bar: { id: number; key: string } }>('/admin/navigation-bars', data),

    order: (ids: number[]) => api.put('/admin/navigation-bars/order', { ids }),

    update: (id: number, data: AdminNavigationBarUpdateRequest) =>
        api.patch<{ message: string }>(`/admin/navigation-bar/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/navigation-bar/${id}`),
};

// ============================================================
// ADMIN MISC CONFIG API (Task #52)
// ============================================================

export const adminMiscConfigApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string) => {
        const params = new URLSearchParams({
            page: page.toString(),
            page_size: pageSize.toString(),
            ...(search ? { search } : {}),
        });
        return api.get<AdminMiscConfigListResponse>(`/admin/misc-configs?${params.toString()}`);
    },

    detail: (id: number) =>
        api.get<AdminMiscConfigDetail>(`/admin/misc-config/${id}`),

    create: (data: AdminMiscConfigCreateRequest) =>
        api.post<AdminMiscConfigDetail>('/admin/misc-configs', data),

    update: (id: number, data: AdminMiscConfigUpdateRequest) =>
        api.patch<AdminMiscConfigDetail>(`/admin/misc-config/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/misc-config/${id}`),
};

// ============================================================
// ADMIN CONTRIBUTION POINTS API
// ============================================================

/** Points per source, such as { problem_author: 20 }. */
export type ContributionValues = Record<string, number>;

export const adminContributionApi = {
    get: () =>
        api.get<{ values: ContributionValues; defaults: ContributionValues }>('/admin/contribution-values'),

    /** Needs every value. `pending`: saved, but the totals follow later. */
    save: (values: ContributionValues) =>
        api.put<{ values: ContributionValues; updated: number; pending: boolean }>('/admin/contribution-values', { values }),

    recalculate: () =>
        api.post<{ updated: number }>('/admin/contribution-values/recalculate'),
};

// ============================================================
// ADMIN SITE THEME API
// ============================================================

/**
 * One booked run. `start` and `end` are YYYY-MM-DD in the solar calendar or, with `lunar`,
 * the Vietnamese lunar one; a yearly row may leave out the year (MM-DD). Of two rows on the
 * same day, the one that comes first shows.
 */
export type ThemeSchedule = { theme: Season; start: string; end: string; yearly: boolean; lunar: boolean };
export type SiteThemeInput = { mode: 'schedule' | 'manual'; theme: Season | 'default'; schedule: ThemeSchedule[]; english: Season[]; greetings: Record<Season, Greeting> };

/**
 * What both admin site-theme endpoints answer: the stored config plus the day it
 * was read for. Every row carries `from`/`until` -- the run holding today, or else
 * its next one, both empty when none is left -- so the page can tell a row that is
 * running from one that is over. `suggested` has the usual days of each theme, without
 * a year. `english` names the themes that people using the site in English see without
 * asking. `greetings` are the texts in force, empty for none.
 */
export type SiteThemeConfig = Omit<SiteThemeInput, 'schedule'> & {
    schedule: (ThemeSchedule & { from: string; until: string })[];
    active: Season | 'default';
    today: string;
    suggested: Omit<ThemeSchedule, 'yearly'>[];
    lunar_last_year: number;
    default_greetings: Record<Season, Greeting>;
    /** How many characters a greeting may have. */
    greeting_max: number;
};

type ThemeDays = Pick<ThemeSchedule, 'start' | 'end'>;
/**
 * What unsaved rows come to. `from`/`until` are the solar days of the run at hand, `dated`
 * is that run with its years and `switched` the same days in the other calendar. A row with
 * a `code` would be refused and has none of them. `clashes` are the days that two rows
 * (1-based) share in the next 12 months.
 */
export type SiteThemePreview = {
    rows: { code: '' | 'theme' | 'date' | 'order' | 'too_long'; from: string; until: string; dated: ThemeDays; switched: ThemeDays }[];
    clashes: { rows: [number, number]; from: string; until: string }[];
};

export const adminSiteThemeApi = {
    get: () => api.get<SiteThemeConfig>('/admin/site-theme'),

    /** A refusal is 400 with `code` and the 1-based `rows` it names. */
    save: (config: SiteThemeInput) => api.put<SiteThemeConfig>('/admin/site-theme', config),

    /** Works rows out without saving them. */
    preview: (schedule: ThemeSchedule[]) => api.post<SiteThemePreview>('/admin/site-theme/preview', { schedule }),
};

// ============================================================
// ADMIN FLAT PAGE + REDIRECT API (v1 contrib tables)
// ============================================================

export const adminFlatPageApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string) =>
        api.get<AdminFlatPageListResponse>(`/admin/flat-pages?${qs({ page, page_size: pageSize, search })}`),

    detail: (id: number) =>
        api.get<AdminFlatPageDetail>(`/admin/flat-page/${id}`),

    create: (data: AdminFlatPageCreateRequest) =>
        api.post<{ message: string; flat_page: { id: number; url: string } }>('/admin/flat-pages', data),

    update: (id: number, data: AdminFlatPageUpdateRequest) =>
        api.patch<{ message: string }>(`/admin/flat-page/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/flat-page/${id}`),
};

export const adminRedirectApi = {
    list: (page: number = 1, pageSize: number = 50, search?: string) =>
        api.get<AdminRedirectListResponse>(`/admin/redirects?${qs({ page, page_size: pageSize, search })}`),

    detail: (id: number) =>
        api.get<AdminRedirect>(`/admin/redirect/${id}`),

    create: (data: AdminRedirectCreateRequest) =>
        api.post<{ message: string; redirect: { id: number; old_path: string } }>('/admin/redirects', data),

    update: (id: number, data: AdminRedirectUpdateRequest) =>
        api.patch<{ message: string }>(`/admin/redirect/${id}`, data),

    delete: (id: number) =>
        api.delete<{ message: string }>(`/admin/redirect/${id}`),
};

// ============================================================
// ADMIN OAUTH APP API ("Sign in with CLAOJ")
// ============================================================

export interface AdminOAuthAppInput {
    name: string;
    website: string;
    redirect_uris: string[];
    allow_email: boolean;
    enabled?: boolean;
}

export interface AdminOAuthApp extends AdminOAuthAppInput {
    id: string;
    enabled: boolean;
    builtin: boolean;
    created_at: string;
    /** Only in the answers that make a new secret. */
    secret?: string;
}

export const adminOAuthAppApi = {
    list: () => api.get<{ data: AdminOAuthApp[] }>('/admin/oauth-apps'),
    create: (data: AdminOAuthAppInput) => api.post<AdminOAuthApp>('/admin/oauth-apps', data),
    update: (id: string, data: Partial<AdminOAuthAppInput>) => api.patch<AdminOAuthApp>(`/admin/oauth-apps/${id}`, data),
    delete: (id: string) => api.delete<{ message: string }>(`/admin/oauth-apps/${id}`),
    newSecret: (id: string) => api.post<AdminOAuthApp>(`/admin/oauth-apps/${id}/secret`),
};

// ============================================================
// ADMIN LANGUAGE LIMIT API (Task #35)
// ============================================================

export const adminLanguageLimitApi = {
    list: (page: number = 1, pageSize: number = 50, problemId?: number) => {
        const params = new URLSearchParams({
            page: page.toString(),
            page_size: pageSize.toString(),
            ...(problemId ? { problem_id: problemId.toString() } : {}),
        });
        return api.get<AdminLanguageLimitListResponse>(`/admin/language-limits?${params.toString()}`);
    },

    detail: (id: number) =>
        api.get<AdminLanguageLimit>(`/admin/language-limit/${id}`),

    create: (data: AdminLanguageLimitCreateRequest) =>
        api.post<{ data: AdminLanguageLimit; success: boolean; message: string }>(`/admin/language-limits`, data),

    update: (id: number, data: AdminLanguageLimitUpdateRequest) =>
        api.patch<{ data: AdminLanguageLimit; success: boolean; message: string }>(`/admin/language-limit/${id}`, data),

    delete: (id: number) =>
        api.delete<{ success: boolean; message: string }>(`/admin/language-limit/${id}`),
};

// ============================================================
// ADMIN AUDIT LOG API
// ============================================================

export interface AuditLogEntry {
    id: string; // stream ID, e.g. "1721300000000-0"
    user_id: number;
    username: string;
    action: string;
    resource: string;
    resource_id: string;
    ip_address: string;
    user_agent: string;
    details: string;
    status: string;
    created_at: string;
}

export interface AuditLogFilters {
    action?: string;
    exclude_action?: string; // e.g. VIEW, so read traffic can't crowd out changes
    resource?: string;
    status?: string;
    user_id?: string;
    start_date?: string; // YYYY-MM-DD
    end_date?: string;
}

export const adminAuditLogApi = {
    // Mounted at /audit-logs (not /admin/...) behind the admin route gate.
    list: (page: number = 1, pageSize: number = 50, filters: AuditLogFilters = {}) => {
        const params = new URLSearchParams({ page: page.toString(), page_size: pageSize.toString() });
        Object.entries(filters).forEach(([k, v]) => { if (v) params.set(k, v); });
        return api.get<{ results: AuditLogEntry[]; total: number }>(`/audit-logs?${params.toString()}`);
    },
};

// ============================================================
// ADMIN CONTEST MOSS API (v1 ContestMoss parity)
// ============================================================

export interface ContestMossResult {
    problem_code: string;
    problem_name: string;
    language: string;
    submission_count: number;
    report_path: string | null;
}

export const adminMossApi = {
    list: (key: string) =>
        api.get<{ running: boolean; results: ContestMossResult[]; error: string }>(`/admin/contest/${key}/plagiarism`),
    run: (key: string) =>
        api.post<{ queued: boolean }>(`/admin/contest/${key}/plagiarism`),
    clear: (key: string) =>
        api.delete<{ deleted: number }>(`/admin/contest/${key}/plagiarism`),
    reportUrl: (key: string, reportPath: string, file = 'index.html') =>
        `${api.defaults.baseURL}/admin/contest/${key}/plagiarism/report/${reportPath}/${file}`,
    // Optional LLM second opinion written next to the report; 404 when the LLM is off.
    llmReview: (key: string, reportPath: string) =>
        api.get<LLMReview>(`/admin/contest/${key}/plagiarism/report/${reportPath}/llm.json`),
    // AI-submission suspects (ai.json); 404 when no run yet.
    aiReport: (key: string) =>
        api.get<AIReport>(`/admin/contest/${key}/plagiarism/report/ai.json`),
    references: (key: string) =>
        api.get<{ references: AIReference[] }>(`/admin/contest/${key}/plagiarism/references`),
    addReference: (key: string, body: { problem_code: string; language: string; source: string }) =>
        api.post<{ id: number }>(`/admin/contest/${key}/plagiarism/references`, body),
    deleteReference: (key: string, id: number) =>
        api.delete<{ deleted: number }>(`/admin/contest/${key}/plagiarism/references/${id}`),
    // Drops the generated references of one problem; the next run regenerates them.
    regenerate: (key: string, problemCode: string) =>
        api.delete<{ deleted: number }>(`/admin/contest/${key}/plagiarism/references`, { params: { problem_code: problemCode, origin: 'generated' } }),
};

// LLM review output. It is advice for admins, never a final verdict.
export type ReviewVerdict = 'clean' | 'suspicious' | 'likely_cheat' | 'error' | 'not_reviewed';

export type ReviewEvidence = {
    kind: 'ai' | 'copy' | 'other';
    text: string;
    submissions: number[];
};

export type Review = {
    verdict: ReviewVerdict;
    summary: string;
    evidence: ReviewEvidence[] | null;
    problems?: { submission: number; verdict: 'own' | 'unclear' | 'not_own' }[];
    note?: string;
};

export type AIRow = Review & {
    username: string;
    facts: {
        rewrites: number;
        above_history: boolean | null;
        prev_max_points: number | null;
        rating_before: number | null;
        speed_inversion: boolean;
    };
    matches: {
        submission_id: number;
        other_user: string;
        other_submission_id: number;
        pct: number;
        earlier: boolean;
        ai_ref: boolean;
    }[] | null;
};

export interface AIProblem {
    problem_code: string;
    language: string;
    generated: number;
    admin: number;
    note: string;
}

export interface AIReport {
    generated_at: string;
    model: string;
    rows: AIRow[] | null;
    problems: AIProblem[] | null;
}

export interface AIReference {
    id: number;
    problem_code: string;
    language: string;
    origin: string;
    model: string;
    source: string;
    created_at: string;
}

export interface LLMReviewPair {
    match: number; // match_<n>.html
    a: string;
    b: string;
    score: number;
    verdict: 'likely_copied' | 'shared_template' | 'independent' | 'unclear' | 'error';
    confidence: number;
    reasons: string[] | null;
    error?: string;
    deep?: {verdict: string; confidence: number; shared: string; reasons: string[]; overlap_small: number; overlap_large: number};
}

export interface LLMReview {
    model: string;
    generated_at: string;
    pairs: LLMReviewPair[];
}

// Backend messages for 400/403/409 are written for end users; anything else gets the fallback.
export function adminErrorMessage(err: unknown, fallback: string): string {
    const res = (err as { response?: { status?: number; data?: { error?: unknown } } })?.response;
    const msg = res?.data?.error;
    return [400, 403, 409].includes(res?.status ?? 0) && typeof msg === 'string' && msg ? msg : fallback;
}

// ============================================================
// ADMIN ACHIEVEMENTS API
// ============================================================

export const adminAchievementApi = {
    list: () => api.get<AdminAchievementListResponse>('/admin/achievements'),

    create: (data: AdminAchievementCreateRequest) =>
        api.post<{ data: AdminAchievement }>('/admin/achievements', data),

    update: (id: number, data: AdminAchievementUpdateRequest) =>
        api.patch<{ data: AdminAchievement }>(`/admin/achievements/${id}`, data),

    award: (id: number, username: string) =>
        api.post<{ success: boolean }>(`/admin/achievements/${id}/award`, { username }),

    revoke: (id: number, username: string) =>
        api.delete<{ success: boolean }>(`/admin/achievements/${id}/award`, { data: { username } }),
};
