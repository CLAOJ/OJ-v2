import type { OwnOrganization } from '@/lib/organizations';

export interface APIResponse<T> {
    status: string;
    data: T;
}

export interface PaginatedList<T> {
    data: T[];
    /** Total matching rows. Absent on endpoints that don't report a count. */
    total?: number;
    /** Set instead of `total` by endpoints that skip the count. */
    has_more?: boolean;
}

export interface Problem {
    code: string;
    name: string;
    points: number;
    partial: boolean;
    user_count: number;
    ac_rate: number;
    date?: string;
    group: string;
    /** Type full names, sorted; empty when the problem has none. Missing from
     *  servers (and cached pages) older than the types column. */
    /** slug: judge_problemtype.name, keys the English name (lib/topicName). */
    types?: { slug?: string; name: string }[];
    is_solved: boolean;
    /** Visible to its organizations only; solving it does not count for the streak. */
    is_organization_private?: boolean;
    /** Its listed organizations; empty for a public problem. */
    organizations?: { id: number; slug: string; name: string }[];
}

/** A problem group or type — the public taxonomy the list filters use. */
export interface ProblemTaxonomy {
    id: number;
    name: string;
    full_name: string;
}

/** A problem suggestion awaiting review (GET /problems/suggest). */
export interface SuggestedProblem {
    code: string;
    name: string;
    points: number;
    date: string | null;
    suggester: string;
}

export interface ProblemDetail extends Problem {
    id: number;
    description: string;
    is_full_markup: boolean;
    time_limit: number;
    memory_limit: number;
    group: string;
    languages: {
        key: string;
        name: string;
        /** File extension without the dot, e.g. "cpp" (used by file-only languages). */
        extension?: string;
        file_only?: boolean;
        /** Max upload size in MB; 0 means file submissions are disabled. */
        file_size_limit?: number;
    }[];
    types: { slug?: string; name: string }[];
    authors: { username: string }[];
    is_solved: boolean;
    is_attempted: boolean;
    pdf_url?: string;
    /** v1 problem.html license link: /license/<key>, labelled display or name. */
    license?: LicenseRef | null;
    /** The viewer may edit this problem (v1 Problem.is_editable_by). */
    can_edit?: boolean;
    is_public?: boolean;
    /** Why nobody can submit to it; empty when they can. */
    locked?: '' | 'tests' | 'languages';
    /** For its editors, how the sample code did; empty for others and when it needs none. */
    sample?: SampleState | '';
    /** The languages that do not follow the limits above; memory in KB. */
    language_limits?: { language: string; time_limit: number; memory_limit: number }[];
    /** The viewer has at least one ticket on this problem (see /tickets?problem=). */
    has_tickets?: boolean;
    /** Input/output file names when the judge uses file I/O; null for standard I/O. */
    file_io?: { input: string; output: string } | null;
    /** Visible to its organizations only; solving it does not count for the streak. */
    is_organization_private?: boolean;
    /** Sent only to editors; hides the "Edit test data" link. */
    is_manually_managed?: boolean;
}

/** A judge_license row as the problem page needs it. */
export interface LicenseRef {
    id: number;
    key: string;
    name: string;
    link: string;
    display: string;
}

export interface LicenseDetail extends LicenseRef {
    icon: string;
    text: string;
}

export interface Submission {
    id: number;
    user: string;
    problem: string;
    problem_name: string;
    language: string;
    // Lifecycle state from the judge: 'QU' | 'P' | 'G' | 'D' | 'CE' | 'IE' | 'AB'
    // | 'SB' (submitted, deliberately not graded yet).
    // 'D' ("done") is not a verdict — the verdict lives in `result`.
    status: string;
    // Verdict once graded: 'AC' | 'WA' | 'TLE' | ... — null while still queued/grading.
    result: string | null;
    // Points earned (may be fractional); null while ungraded. The API returns
    // `points`, not `score`.
    points: number | null;
    time: number | null;
    memory: number | null;
    date: string;
    // Test-case points earned / available, on the scale of the problem's test data.
    case_points: number;
    case_total: number;
    // Tests passed / run, 0/0 until graded; absent from an API older than these fields.
    tests_passed?: number;
    tests_total?: number;
    // Source size in bytes as submitted; only in the shortest-solutions list.
    source_size?: number;
}

export interface SubmissionDetail {
    id: number;
    problem: string;
    problem_name?: string;
    user: string;
    date: string;
    language: string;
    language_name?: string;
    status: string;
    result: string | null;
    points: number | null;
    time: number | null;
    memory: number | null;
    source: string;
    case_points: number;
    case_total: number;
    test_cases: TestCase[];
    error?: string;
}

export interface TestCase {
    case: number;
    status: string;
    time: number | null;
    memory: number | null;
    points: number | null;
    total: number | null;
    feedback: string;
}

export interface User {
    id: number;
    username: string;
    is_admin: boolean;
    is_staff: boolean;
    /** Superuser or holder of judge.organization_admin (GET /user/me). */
    can_organization_admin?: boolean;
    /** Present on GET /user/me; is_admin mirrors it. */
    is_superuser?: boolean;
    /** Effective Django permission codenames; staff only (GET /user/me). */
    permissions?: string[];
    /** Pages of the admin menu that open for this person, below /admin/. */
    admin_pages?: string[];
    /** True while a superuser is viewing the site as this account (GET /user/me). */
    is_impersonating?: boolean;
    /** Active restrictions the caller can see and appeal (GET /user/me). */
    restrictions?: import('@/lib/restriction').Restriction[];
    /** Username of the superuser driving the impersonation, if any. */
    impersonator_username?: string;
    rating?: number | null;
    performance_points?: number;
    /** GET /user/me: uploaded avatar, else Gravatar. Absent on login responses. */
    avatar_url?: string;
    /** GET /user/me: the caller's own profile stats (blog gate, etc.). */
    profile?: {
        /** judge_profile id (author/curator pickers use these, not user.id). */
        id?: number;
        points?: number;
        rating?: number | null;
        about?: string | null;
        timezone?: string;
        problem_count?: number;
        /** Show the themes of Vietnamese occasions on the site in English. */
        vietnamese_occasions?: boolean;
    };
    /** GET /user/me: organizations the caller administers (post-as choices). */
    admin_of?: { id: number; name: string; slug: string }[];
    /** GET /user/me: every organization the caller is in, unlisted ones too. */
    organizations?: OwnOrganization[];
}

export interface UserDetail {
    username: string;
    display_name: string;
    /** auth_user.first_name, shown by v1 as the full name. */
    full_name?: string;
    about: string | null;
    avatar_url: string;
    points: number;
    performance_points: number;
    contribution_points: number;
    rating: number | null;
    problem_count: number;
    display_rank: string;
    rank: number;
    rating_rank: number | null;
    organizations: { id: number; name: string }[];
    last_access: string;
    date_joined: string;
    /** Its points add up to contribution_points. Absent from an API older than this page. */
    contribution_breakdown?: ContributionBreakdown;
}

export type ContributionBreakdown = Record<
    'problems' | 'contests' | 'editorials' | 'suggestions' | 'exams' | 'tickets' | 'comments' | 'blogs',
    { count: number; points: number }
>;

export interface Contest {
    key: string;
    name: string;
    start_time: string;
    end_time: string;
    is_rated: boolean;
    format?: string;
    /** Microseconds (Django DurationField). The admin API uses seconds. */
    time_limit?: number;
    user_count: number;
    is_joined: boolean;
    tags?: { id: number; name: string; color: string }[];
    /** Signed up for the start reminder (upcoming contests). */
    is_registered?: boolean;
    registered_count?: number;
    /** Participants stay inside it, because it is rated or in strict mode. */
    strict?: boolean;
    has_access_code?: boolean;
    /** Only for certain people or organizations. */
    is_private?: boolean;
    /** Not in lists for whoever has not joined it. */
    unlisted?: boolean;
    /** They left this strict contest and cannot come back before it ends. */
    left?: boolean;
    /** Their own time in it is over while it still runs. */
    time_up?: boolean;
    /** Results come out only at the end. */
    delayed_results?: boolean;
    /** Which submission counts; null without delayed results. */
    counted?: 'last' | 'best' | null;
}

export interface ContestCalendarItem {
    key: string;
    name: string;
    start_time: string;
    end_time: string;
    is_rated: boolean;
    format: string;
    day: number;
}

export interface ContestCalendarResponse {
    year: number;
    month: number;
    month_name: string;
    days_in_month: number;
    first_day_of_week: number;
    contests: ContestCalendarItem[];
}

export interface ContestDetail extends Contest {
    description: string;
    summary: string;
    is_joined: boolean;
    /** v1 profile.current_contest points at this contest (join/leave session). */
    is_in_contest?: boolean;
    is_virtual?: boolean;
    /** The viewer is in a strict participation now. */
    strict_run?: boolean;
    /** When the results the viewer waits for are due, while they are hidden. */
    results_at?: string | null;
    /** Participants may ask the organizers while it runs. */
    use_clarifications?: boolean;
    /** The viewer may not comment on its page now. */
    comments_locked?: boolean;
    scoreboard_visibility?: ScoreboardVisibility;
    /** The viewer's own window while in the contest (a virtual run starts at join). */
    participation_start?: string | null;
    participation_end?: string | null;
    /** v1 Contest.is_editable_by: shows the Edit button. */
    can_edit?: boolean;
    is_visible?: boolean;
    problem_count?: number;
    is_active?: boolean;
    problems: {
        code: string;
        name: string;
        points: number;
        order: number;
        ac_rate: number;
        is_solved: boolean;
        /** As on the scoreboard: letters or numbers, by the format. */
        label?: string;
    }[];
    now?: string;
    /** Added by fetchContest: how far the server's clock is ahead of this device's. */
    clock?: number;
    announcements?: {
        id: number;
        title: string;
        description: string;
        date: string;
    }[];
}

export interface RankingRow {
    username: string;
    display_name?: string;
    organization?: { id: number; name: string; short_name: string } | null;
    score: number;
    cumtime: number;
    rank: number;
    rating?: number | null;
    rating_change?: number | null;
    performance?: number | null;
    breakdown: BreakdownItem[];
    is_disqualified?: boolean;
    is_virtual?: boolean;
    participation_id?: number;
}

export interface BreakdownItem {
    points: number;
    penalty?: number;
    /** Points on top of `points` (ECOO). */
    bonus?: number;
    solved?: boolean;
    label?: string;
    /** Seconds from the participation start (judge_contestparticipation.format_data). */
    time?: number;
    /** Submitted to a pretest-only problem without pretests: not graded yet. */
    submitted?: boolean;
}

export interface RankingResponse {
    contest: string;
    problems: { code?: string; label: string; points: number; is_pretested?: boolean }[];
    rankings: RankingRow[];
    /** Set when scoreboard_visibility hides the standings for now. */
    scoreboard_hidden?: boolean;
    /** Delayed results: not out before the end, or some not yet after it. */
    results_hidden?: boolean;
    results_pending?: boolean;
}

/** One row of GET /contest/:key/rank/:problem (v1 ContestRankedSubmission). */
export interface ContestProblemRankRow {
    rank: number;
    id: number;
    user: string;
    display_name: string;
    points: number;
    time: number | null;
    memory: number | null;
    language: string;
    date: string;
    result: string | null;
    status: string;
}

/** GET /contest/:key/rank/:problem: best submission per user for one problem. */
export interface ContestProblemRankResponse {
    contest: string;
    contest_name?: string;
    problem: { code: string; label: string; points: number; name?: string };
    data: ContestProblemRankRow[];
    total: number;
    scoreboard_hidden?: boolean;
}

/** GET /contest/:key/participations row. */
export interface ContestParticipation {
    contest: string;
    user: string;
    display_name: string;
    score: number;
    cumtime: number;
    is_disqualified: boolean;
    is_virtual: boolean;
}
export interface Comment {
    id: number;
    body: string;
    score: number;
    time: string;
    parent_id?: number;
    author: string;
    hidden?: boolean;
}

export type CommentPageType = 'problem' | 'editorial' | 'blog' | 'all';

export interface CommentCreateRequest {
    page: string;
    body: string;
    parent_id?: number;
}

export interface BlogPost {
    id: number;
    title: string;
    slug: string;
    authors: { username: string; rating?: number | null; avatar_url?: string }[];
    publish_on: string;
    summary: string;
    content?: string;
    score: number;
    visible: boolean;
    sticky: boolean;
    comment_count?: number;
}

export interface BlogPostDetail extends BlogPost {
    content: string;
    /** Social preview image, empty when unset. */
    og_image?: string;
    /** Publish state + owning organization, for the author's edit form. */
    organization_id?: number | null;
    organization_name?: string;
    /** True when the viewer may edit (author, org admin, or staff). */
    can_edit?: boolean;
}

/** POST /blogs — v1 BlogPostForm fields. */
export interface BlogPostCreateRequest {
    title: string;
    content: string;
    publish_on?: string;
    visible?: boolean;
    organization_id?: number | null;
}

/** PATCH /blog/:id — null detaches the post from its organization. */
export interface BlogPostUpdateRequest {
    title?: string;
    content?: string;
    publish_on?: string;
    visible?: boolean;
    organization_id?: number | null;
}

export interface BlogFeedItem {
    id: number;
    title: string;
    link: string;
    description: string;
    pubDate: string;
    author: string;
}

export interface BlogVoteRequest {
    delta: 1 | -1;
}

export interface SolvedProblem {
    code: string;
    name: string;
    points: number;
    date: string;
    language: string;
    case_points: number;
    case_total: number;
}

/** One day of the profile submission heatmap (dense, oldest first). */
export interface UserActivityDay {
    date: string;
    count: number;
}

/** GET /user/:username/analytics — only the fields the profile page reads. */
export interface UserAnalytics {
    username: string;
    activity: UserActivityDay[];
    activity_year: UserActivityDay[];
    active_days: number;
    performance_points: number;
    contribution_points: number;
}

/** GET /user/:username/solved-stats: solved problems by topic and point value. */
export interface UserSolvedStats {
    /** Most solved first; "uncategorized" is left out. */
    topics: { id: number; slug: string; name: string; solved: number; total: number }[];
    /** One row per problem point value the user solved. */
    difficulty: { points: number; solved: number }[];
}

/** GET /user/:username/streak */
export interface UserStreak {
    current: number;
    longest: number;
    freezes: number;
    state: 'normal' | 'paused' | 'grace';
    grace_until: string | null;
    solved_today: boolean;
    frozen_days: string[];
    /** New problems solved per day (YYYY-MM-DD, the user's timezone), whole history. */
    solved_counts: Record<string, number>;
    /** Today in the user's timezone, YYYY-MM-DD. */
    today: string;
    /** Next midnight in the user's timezone (RFC 3339). */
    day_ends_at: string;
}

export interface StreakLeaderboardEntry {
    rank: number;
    username: string;
    current: number;
    longest: number;
}

export interface StreakLeaderboardResponse {
    total: number;
    page: number;
    limit: number;
    data: StreakLeaderboardEntry[];
}

export interface RatingHistoryEntry {
    /** rating = competed (rank/contest); decay = missed a rated contest. */
    kind: 'rating' | 'decay';
    date: string;
    /** Displayed rating after this event. */
    rating: number;
    contest: string;
    contest_key: string;
    /** Contest rank for rating entries; 0 for decay entries. */
    rank: number;
    /** Points removed for decay entries; 0 for rating entries. */
    amount: number;
}

export interface RatingLeaderboardEntry {
    rank: number;
    username: string;
    rating: number;
    contests_attended: number;
    highest_rating: number;
    avatar_url: string;
}

export interface RatingLeaderboardResponse {
    total: number;
    page: number;
    limit: number;
    /** Whether high ratings fall without rated contests. */
    decay_enabled?: boolean;
    data: RatingLeaderboardEntry[];
}

export interface RatingDetail {
    username: string;
    current_rating: number | null;
    rating_rank: number;
    contests_attended: number;
    highest_rating: number;
    lowest_rating: number;
    recent_changes: RatingChange[];
}

export interface RatingChange {
    date: string;
    contest: string;
    contest_key: string;
    rank: number;
    rating: number;
    performance: number;
}

// ============================================================
// ADMIN TYPES
// ============================================================

export interface ContestTag {
    id: number;
    name: string;
    color: string;
    description: string;
}

export interface AdminContestTag extends ContestTag {
    contest_count?: number;
    contest_ids?: number[];
    contests?: { id: number; key: string; name: string }[];
}

export interface AdminContestTagCreateRequest {
    name: string;
    color: string;
    description?: string;
    contest_ids?: number[];
}

export interface AdminContestTagUpdateRequest {
    name?: string;
    color?: string;
    description?: string;
    contest_ids?: number[];
}

export interface AdminUserGroupRef {
    id: number;
    name: string;
}

/** Row shape of GET /admin/registrations. */
export interface AdminRegistration {
    /** auth_user.id — what the activate/resend endpoints take. */
    user_id: number;
    username: string;
    email: string;
    is_active: boolean;
    date_joined: string;
    has_pending_token: boolean;
}

/** Row shape of GET /admin/users. */
export interface AdminUser {
    id: number;
    username: string;
    email: string;
    points: number;
    performance_points: number;
    problem_count: number;
    rating: number | null;
    is_staff: boolean;
    is_super_user: boolean;
    is_active: boolean;
    is_unlisted: boolean;
    slots?: number;
    is_muted: boolean;
    date_joined: string;
    last_access: string;
    last_login: string | null;
    display_rank: string;
    ban_reason: string | null;
    groups: AdminUserGroupRef[];
    /** Admin area access does not fit the permissions: "missing" or "extra", '' when it does. */
    access?: '' | 'missing' | 'extra';
}

export interface AdminUserPermissionRef {
    id: number;
    /** "app_label.codename", e.g. "judge.change_profile". */
    codename: string;
}

/** One user_restriction row as the admin API returns it. */
export interface AdminRestriction {
    id: number;
    kind: import('@/lib/restriction').Restriction['kind'];
    reason: string;
    starts_at: string;
    ends_at: string | null;
    issued_by: number | null;
    issuer: string;
    lifted_at: string | null;
    lifted_by: number | null;
    lifter: string;
    source: string;
    appeal_ticket_id: number | null;
    active: boolean;
}

export interface AdminRestrictionCreateRequest {
    kind: AdminRestriction['kind'];
    reason: string;
    /** RFC3339, or null for a permanent restriction. */
    ends_at: string | null;
    source?: string;
}

/** Detail shape of GET /admin/user/:id (no secrets). */
export interface AdminUserDetail {
    id: number;
    username: string;
    email: string;
    first_name: string;
    last_name: string;
    display_name: string;
    about: string;
    timezone: string;
    language_id: number | null;
    ace_theme: string;
    site_theme: string;
    notes: string;
    user_script: string;
    username_display_override: string;
    points: number;
    performance_points: number;
    contribution_points: number;
    rating: number | null;
    problem_count: number;
    display_rank: string;
    /** The choice: "user" for automatic, "none", or a key. */
    name_style?: string;
    /** What the name shows, '' for the rating colour. */
    name_style_shown?: string;
    /** "banned" or "restricted" while a restriction sets it. */
    name_style_locked?: string;
    /** Styles that may be given now. */
    name_style_options?: string[];
    /** Of role, admin area access, groups and own permissions. */
    new_permission_ids?: number[];
    access_version?: string;
    is_staff: boolean;
    is_super_user: boolean;
    is_superuser: boolean;
    is_active: boolean;
    is_unlisted: boolean;
    mute: boolean;
    is_muted: boolean;
    ban_reason: string | null;
    is_totp_enabled: boolean;
    is_webauthn_enabled: boolean;
    webauthn_credential_count: number;
    groups: AdminUserGroupRef[];
    group_ids: number[];
    permissions: AdminUserPermissionRef[];
    permission_ids: number[];
    organizations: { id: number; name?: string }[];
    last_access: string;
    last_login: string | null;
    date_joined: string;
}

export interface AdminContest {
    id: number;
    key: string;
    name: string;
    description: string;
    summary: string;
    start_time: string;
    end_time: string;
    is_visible: boolean;
    is_rated: boolean;
    user_count: number;
    format_name: string;
    format_config: Record<string, unknown>;
    is_organization_private: boolean;
    hide_problem_tags: boolean;
    run_pretests_only: boolean;
    time_limit: number | null;
    access_code: string | null;
    author_ids: number[];
    curator_ids: number[];
    tester_ids: number[];
    tag_ids?: number[];
    locked_after?: string | null;
}

// ============================================================
// ADMIN DETAIL CONTRACTS (flat snake_case, see api/v2/admin_problem.go,
// api/v2/admin_contest.go)
// ============================================================

export interface UserRef {
    id: number;
    username: string;
}

/** id/name pair for organization and class chips (see service/contest/types.go). */
export interface NamedRef {
    id: number;
    name: string;
}

/** v1 single-char codes, see judge/models/problem.py. */
export type SubmissionSourceVisibilityMode = 'A' | 'S' | 'O' | 'F';
export type TestcaseVisibilityMode = 'A' | 'C' | 'O';
/** v1 Contest.SCOREBOARD_VISIBILITY codes, see judge/models/contest.py. */
export type ScoreboardVisibility = 'V' | 'C' | 'P';

/** What a problem can lack before it can be public. */
export type Missing = 'statement' | 'languages' | 'tests';

export interface AdminProblemDetail {
    id: number;
    code: string;
    name: string;
    description: string;
    points: number;
    partial: boolean;
    is_public: boolean;
    time_limit: number;
    memory_limit: number;
    group_id: number;
    is_manually_managed: boolean;
    pdf_url: string;
    author_ids: number[];
    curator_ids: number[];
    tester_ids: number[];
    type_ids: number[];
    allowed_lang_ids: number[];
    authors: UserRef[];
    curators: UserRef[];
    testers: UserRef[];
    source: string;
    date: string | null;
    license_id: number | null;
    og_image: string;
    summary: string;
    is_full_markup: boolean;
    submission_source_visibility_mode: SubmissionSourceVisibilityMode;
    testcase_visibility_mode: TestcaseVisibilityMode;
    is_organization_private: boolean;
    organization_ids: number[];
    banned_user_ids: number[];
    suggester_id: number | null;
    banned_users: UserRef[];
    /** The viewer only fills in the draft of an own suggestion; the server ignores the other fields. */
    draft_only?: boolean;
    /** The viewer edits it for its organization. */
    organization_only?: boolean;
    /** What it needs before it can be public. */
    missing?: Missing[];
    /** The viewer may make it public. */
    can_publish?: boolean;
    /** Solvers can be kept from it again; not by everyone who may edit it. */
    can_hide?: boolean;
    language_limits?: ProblemLanguageLimit[];
    /** How its sample code did; empty when it needs none. */
    sample?: SampleState | '';
    /** Check codes that did not do what is expected, while the sample code is ok. */
    failed_checks?: string[];
}

/** The own limits of a language, memory in KB. Both null: none (any more). */
export interface ProblemLanguageLimit {
    language_id: number;
    time_limit: number | null;
    memory_limit: number | null;
}

/** The state of a code that a setter keeps with a problem (claoj/service/solution). */
export type SampleState = 'none' | 'language' | 'new' | 'running' | 'outdated' | 'failed' | 'ok';

export interface AdminProblemUpdateRequest {
    /** Only the languages whose own limits change. */
    language_limits?: ProblemLanguageLimit[];
    code?: string;
    name?: string;
    description?: string;
    points?: number;
    partial?: boolean;
    is_public?: boolean;
    time_limit?: number;
    memory_limit?: number;
    is_manually_managed?: boolean;
    pdf_url?: string;
    group_id?: number;
    author_ids?: number[];
    curator_ids?: number[];
    tester_ids?: number[];
    type_ids?: number[];
    allowed_lang_ids?: number[];
    source?: string;
    date?: string | null;
    license_id?: number | null;
    og_image?: string;
    summary?: string;
    is_full_markup?: boolean;
    submission_source_visibility_mode?: SubmissionSourceVisibilityMode;
    testcase_visibility_mode?: TestcaseVisibilityMode;
    is_organization_private?: boolean;
    organization_ids?: number[];
    banned_user_ids?: number[];
    suggester_id?: number | null;
    /** Nullable columns: a null alone means "no change" on PATCH. */
    clear_date?: boolean;
    clear_license_id?: boolean;
    clear_suggester_id?: boolean;
}

export interface ContestAnnouncement {
    id: number;
    contest_id: number;
    title: string;
    description: string;
    date: string;
}

export interface AdminContestProblemRow {
    id: number;
    problem_id: number;
    code: string;
    name: string;
    points: number;
    partial: boolean;
    is_pretested: boolean;
    order: number;
    /** null = no limit. */
    max_submissions: number | null;
    /** Why nobody can submit to it. */
    locked?: 'tests' | 'languages';
}

export interface AdminContestDetail {
    /** The viewer edits it for its organization. */
    organization_only?: boolean;
    id: number;
    key: string;
    name: string;
    description: string;
    summary: string;
    start_time: string;
    end_time: string;
    /** Per-participant window in seconds; null = whole contest. */
    time_limit: number | null;
    is_visible: boolean;
    is_rated: boolean;
    format_name: string;
    format_config: Record<string, unknown> | null;
    access_code: string;
    hide_problem_tags: boolean;
    hide_problem_authors: boolean;
    run_pretests_only: boolean;
    strict: boolean;
    unlisted: boolean;
    delayed_results: boolean;
    counted: 'last' | 'best';
    show_short_display: boolean;
    use_clarifications: boolean;
    push_announcements: boolean;
    scoreboard_visibility: ScoreboardVisibility;
    scoreboard_cache_timeout: number;
    points_precision: number;
    rating_floor: number | null;
    rating_ceiling: number | null;
    performance_ceiling_override: number | null;
    rate_all: boolean;
    is_private: boolean;
    is_organization_private: boolean;
    limit_join_organizations: boolean;
    og_image: string;
    logo_override_image: string;
    problem_label_script: string;
    locked_after: string | null;
    author_ids: number[];
    curator_ids: number[];
    tester_ids: number[];
    tag_ids: number[];
    organization_ids: number[];
    banned_user_ids: number[];
    private_contestant_ids: number[];
    view_scoreboard_user_ids: number[];
    join_organization_ids: number[];
    class_ids: number[];
    authors: UserRef[];
    curators: UserRef[];
    testers: UserRef[];
    banned_users: UserRef[];
    private_contestants: UserRef[];
    view_scoreboard_users: UserRef[];
    join_organizations: NamedRef[];
    organizations: NamedRef[];
    classes: NamedRef[];
    problems: AdminContestProblemRow[];
    /** True once the contest has judge_rating rows (button says Re-rate). */
    rated?: boolean;
}

/** One row of the ordered full problem list sent on contest create/update. */
export interface ContestProblemInput {
    problem_id: number;
    points?: number;
    partial?: boolean;
    is_pretested?: boolean;
    /** Per participant; 0 removes the limit. */
    max_submissions?: number;
}

export interface AdminContestUpdateRequest {
    key?: string;
    name?: string;
    description?: string;
    summary?: string;
    start_time?: string;
    end_time?: string;
    /** Seconds; 0 clears. */
    time_limit?: number;
    is_visible?: boolean;
    is_rated?: boolean;
    format_name?: string;
    format_config?: string;
    access_code?: string;
    hide_problem_tags?: boolean;
    hide_problem_authors?: boolean;
    run_pretests_only?: boolean;
    strict?: boolean;
    unlisted?: boolean;
    delayed_results?: boolean;
    counted?: 'last' | 'best';
    show_short_display?: boolean;
    use_clarifications?: boolean;
    push_announcements?: boolean;
    scoreboard_visibility?: ScoreboardVisibility;
    scoreboard_cache_timeout?: number;
    points_precision?: number;
    rating_floor?: number;
    rating_ceiling?: number;
    performance_ceiling_override?: number;
    rate_all?: boolean;
    is_private?: boolean;
    is_organization_private?: boolean;
    limit_join_organizations?: boolean;
    og_image?: string;
    logo_override_image?: string;
    problem_label_script?: string;
    author_ids?: number[];
    curator_ids?: number[];
    tester_ids?: number[];
    tag_ids?: number[];
    organization_ids?: number[];
    banned_user_ids?: number[];
    private_contestant_ids?: number[];
    view_scoreboard_user_ids?: number[];
    join_organization_ids?: number[];
    class_ids?: number[];
    problems?: ContestProblemInput[];
    /** Nullable rating columns: an omitted value alone means "no change" on PATCH. */
    clear_rating_floor?: boolean;
    clear_rating_ceiling?: boolean;
    clear_performance_ceiling_override?: boolean;
}

export interface AdminProblem {
    id: number;
    code: string;
    name: string;
    description: string;
    points: number;
    partial: boolean;
    is_public: boolean;
    group_id: number;
    group_name: string;
    user_count: number;
    ac_rate: number;
    is_manually_managed: boolean;
    time_limit: number;
    memory_limit: number;
    type_ids: number[];
    allowed_langs: number[];
    pdf_url: string;
    date: string | null;
    authors: UserRef[];
    missing?: Missing[];
}

export interface AdminJudge {
    id: number;
    name: string;
    online: boolean;
    is_blocked: boolean;
    is_disabled: boolean;
    auth_key?: string;
    last_ip: string;
    ping?: number;
    load?: number;
}

export interface AdminJudgeDetail extends AdminJudge {
    start_time?: string;
    description: string;
    /** Runtimes the agent reported on its last handshake. */
    runtimes: { key: string; name: string; version: string }[];
    /** Routing: grades the shared queue. */
    normal: boolean;
    /** Routing: joins every contest created later. */
    new_contests: boolean;
    /** Routing: contests this judge is dedicated to. */
    contest_ids: number[];
    contests: { id: number; key: string; name: string }[];
}

/** Judge routing fields accepted by create and update. */
export interface AdminJudgeRoutingRequest {
    normal?: boolean;
    new_contests?: boolean;
    contest_ids?: number[];
}

export interface AdminJudgeCreateRequest extends AdminJudgeRoutingRequest {
    name: string;
    auth_key?: string;
    description?: string;
}

export interface AdminUserCreateRequest {
    username: string;
    email: string;
    password: string;
    full_name?: string;
    is_active?: boolean;
}

export interface AdminJudgeUpdateRequest extends AdminJudgeRoutingRequest {
    name?: string;
    auth_key?: string;
    description?: string;
}

export interface AdminOrganization {
    id: number;
    name: string;
    slug: string;
    short_name: string;
    is_open: boolean;
    is_unlisted: boolean;
    slots?: number;
    logo_override_image?: string;
    member_count: number;
    performance_points: number;
}

/** GET /admin/organization/:id — the full editable shape. */
export interface AdminOrganizationDetail extends AdminOrganization {
    about: string;
    access_code: string | null;
    creation_date: string;
    admins: { id: number; username: string }[];
    can_create_problems: boolean;
    is_private?: boolean;
}

/** GET /admin/classes row (picker source for contest class ids + class list). */
export interface AdminClass {
    id: number;
    name: string;
    slug: string;
    description: string;
    is_active: boolean;
    access_code: string | null;
    organization_id: number;
    organization_name: string;
    admin_count: number;
    member_count: number;
}

/** A profile reference in a class's admins/members lists. */
export interface ClassPersonRef {
    id: number;
    username: string;
}

/** GET /admin/class/:id - the editable shape. */
export interface AdminClassDetail extends AdminClass {
    admins: ClassPersonRef[];
    members: ClassPersonRef[];
}

export interface AdminClassCreateRequest {
    name: string;
    slug?: string;
    organization_id: number;
    description?: string;
    is_active?: boolean;
    access_code?: string | null;
    admin_ids?: number[];
    member_ids?: number[];
}

export type AdminClassUpdateRequest = Partial<Omit<AdminClassCreateRequest, 'organization_id'>>;

export interface AdminSubmission {
    id: number;
    user: string;
    problem: string;
    problem_name?: string;
    language: string;
    status: string;
    result: string | null;
    score: number | null;
    time: number | null;
    memory: number | null;
    date: string;
    is_pretested: boolean;
}

/** GET /admin/submission/:id */
export interface AdminSubmissionTestCase {
    id: number;
    case: number;
    status: string;
    time: number | null;
    memory: number | null;
    points: number | null;
    total: number | null;
    feedback: string;
}

export interface AdminSubmissionDetail {
    id: number;
    user: string;
    problem: string;
    problem_name: string;
    language_id: number;
    language: string;
    language_name: string;
    date: string;
    time: number | null;
    memory: number | null;
    points: number | null;
    status: string;
    result: string | null;
    error: string | null;
    case_points: number;
    case_total: number;
    current_testcase: number;
    batch: boolean;
    is_pretested: boolean;
    judged_on_id: number | null;
    judged_on: string;
    judged_date: string | null;
    rejudged_date: string | null;
    locked_after: string | null;
    is_locked: boolean;
    is_archived: boolean;
    contest_object_id: number | null;
    contest_key: string;
    contest_name: string;
    source: string;
    test_cases: AdminSubmissionTestCase[];
}

/** GET /admin/problem/:code/diff — one row per submission, per-test-case results. */
export interface AdminProblemDiffCase {
    case: number;
    status: string;
    points: number | null;
    total: number | null;
}

export interface AdminProblemDiffSubmission {
    id: number;
    user: string;
    date: string;
    language: string;
    status: string;
    result: string | null;
    points: number | null;
    time: number | null;
    cases: AdminProblemDiffCase[];
}

export interface AdminProblemDiffResponse {
    problem: string;
    problem_name: string;
    submissions: AdminProblemDiffSubmission[];
}

/** PATCH /admin/submission/:id */
export interface AdminSubmissionUpdateRequest {
    language_id?: number;
    status?: string;
    result?: string | null;
    points?: number;
    case_points?: number;
    case_total?: number;
    judged_on_id?: number | null;
    judged_date?: string | null;
    error?: string;
    contest_object_id?: number | null;
    source?: string;
    locked_after?: string | null;
    is_archived?: boolean;
}

export interface AdminUserUpdateRequest {
    username?: string;
    email?: string;
    first_name?: string;
    last_name?: string;
    is_active?: boolean;
    is_staff?: boolean;
    is_superuser?: boolean;
    username_display_override?: string;
    about?: string;
    notes?: string;
    user_script?: string;
    timezone?: string;
    language_id?: number;
    ace_theme?: string;
    site_theme?: string;
    mute?: boolean;
    is_unlisted?: boolean;
    display_rank?: string;
    ban_reason?: string;
    remove_organization_ids?: number[];
    add_organization_ids?: number[];
}

export interface AdminContestCreateRequest {
    key: string;
    name: string;
    description: string;
    summary?: string;
    start_time: string;
    end_time: string;
    time_limit?: number;
    is_visible?: boolean;
    is_rated?: boolean;
    format_name?: string;
    format_config?: string;
    access_code?: string;
    hide_problem_tags?: boolean;
    hide_problem_authors?: boolean;
    run_pretests_only?: boolean;
    strict?: boolean;
    unlisted?: boolean;
    delayed_results?: boolean;
    counted?: 'last' | 'best';
    show_short_display?: boolean;
    use_clarifications?: boolean;
    push_announcements?: boolean;
    scoreboard_visibility?: ScoreboardVisibility;
    scoreboard_cache_timeout?: number;
    points_precision?: number;
    rating_floor?: number;
    rating_ceiling?: number;
    performance_ceiling_override?: number;
    rate_all?: boolean;
    is_private?: boolean;
    is_organization_private?: boolean;
    limit_join_organizations?: boolean;
    og_image?: string;
    logo_override_image?: string;
    problem_label_script?: string;
    author_ids?: number[];
    curator_ids?: number[];
    tester_ids?: number[];
    tag_ids?: number[];
    organization_ids?: number[];
    banned_user_ids?: number[];
    private_contestant_ids?: number[];
    view_scoreboard_user_ids?: number[];
    join_organization_ids?: number[];
    class_ids?: number[];
    problems?: ContestProblemInput[];
}

export interface AdminProblemCreateRequest {
    code: string;
    /** The statement is a PDF that is uploaded next: the description may be empty. */
    pdf_later?: boolean;
    name: string;
    description: string;
    points: number;
    partial?: boolean;
    is_public?: boolean;
    time_limit: number;
    memory_limit: number;
    group_id?: number;
    type_ids?: number[];
    author_ids?: number[];
    allowed_lang_ids?: number[];
    is_manually_managed?: boolean;
    pdf_url?: string;
    source?: string;
    date?: string | null;
    license_id?: number | null;
    og_image?: string;
    summary?: string;
    is_full_markup?: boolean;
    submission_source_visibility_mode?: SubmissionSourceVisibilityMode;
    testcase_visibility_mode?: TestcaseVisibilityMode;
    is_organization_private?: boolean;
    organization_ids?: number[];
    banned_user_ids?: number[];
    suggester_id?: number | null;
    curator_ids?: number[];
    tester_ids?: number[];
}

// ============================================================
// PUBLIC ORGANIZATION TYPES
// ============================================================

export interface Organization {
    id: number;
    name: string;
    slug: string;
    short_name: string;
    about?: string;
    is_open: boolean;
    is_unlisted: boolean;
    slots?: number;
    member_count: number;
    performance_points: number;
    logo_override_image?: string;
}

export interface OrganizationDetail extends Organization {
    /** People outside do not know that it exists. */
    is_private?: boolean;
    /** It takes no requests to join. */
    requests_paused?: boolean;
    /** The viewer is only invited to this private organization, and sees no more than its introduction. */
    viewer_introduction?: boolean;
    user_id: number;
    /** True when the viewer is a member (unlisted members are not in `members`). */
    viewer_is_member?: boolean;
    /** True when the viewer administers this organization. */
    viewer_is_admin?: boolean;
    viewer_is_deputy?: boolean;
    viewer_can_post?: boolean;
    /** Why a member may not write posts. */
    viewer_post_reason?: '' | 'off' | 'banned';
    /** The viewer's invitation, while it waits or once it expired. */
    viewer_invitation?: { id: number; invited_by: string; sent_at: string; expires_at: string; state: 'waiting' | 'expired' } | null;
    /** What the viewer may create here. */
    viewer_rights?: {
        problems: boolean;
        contests: boolean;
        /** What the codes and keys that its administrators choose start with. */
        prefix?: string;
        /** For its administrators while it may not create problems: the request that waits, or when to ask again. */
        request?: number | null;
        request_mine?: boolean;
        again?: string | null;
    };
    /** The viewer's latest join request, if any. */
    viewer_request?: OrganizationRequest | null;
    members: OrganizationMember[];
    admins: OrganizationMember[];
}

/** Matches GET /organization/:id/requests rows. */
export interface OrganizationRequest {
    id: number;
    user_id: number;
    username: string;
    /** ISO timestamp of the request. */
    time: string;
    reason: string;
    /** P = pending, A = approved, R = rejected, W = withdrawn. */
    state: 'P' | 'A' | 'R' | 'W';
    rejected_before?: boolean;
    /** Who put requests of this person aside; empty when nobody did. */
    ignored_by?: string;
}

export interface OrganizationMember {
    id: number;
    username: string;
    display_name?: string;
    role: string;
    joined_at: string;
    points: number;
    problem_count: number;
    rating: number | null;
    performance_points: number;
}

/** Matches GET /organization/:id/problems (the public problem-list row shape). */
export interface OrganizationProblemRow {
    code: string;
    name: string;
    points: number;
    partial: boolean;
    user_count: number;
    ac_rate: number;
    group: string;
    is_solved: boolean;
}

/** Matches GET /organization/:id/contests (past contests of the organization). */
export interface OrganizationContestRow {
    key: string;
    name: string;
    start_time: string;
    end_time: string;
    is_rated: boolean;
    format: string;
    user_count: number;
}

// ============================================================
// TICKET TYPES
// ============================================================

// Matches GET /api/tickets item shape: { id, title, is_open, is_contributive, created, assignees }
export interface Ticket {
    id: number;
    title: string;
    is_open: boolean;
    is_contributive?: boolean;
    created: string;
    assignees?: string[];
}

// Matches GET /api/ticket/:id: flat object with creator (username string) and messages
export interface TicketDetail extends Ticket {
    creator: string;
    messages: TicketMessage[];
    notes?: string;
    linked_item?: {
        type: 'problem' | 'contest';
        code?: string;
        key?: string;
        name: string;
    };
}

// Matches ticket message shape: { id, user_id, body, time, username }
export interface TicketMessage {
    id: number;
    /** Author's judge_profile id; absent from the public GET /ticket/:id payload. */
    user_id?: number;
    body: string;
    time: string;
    username: string;
    avatar_url?: string;
}

export interface TicketCreateRequest {
    title: string;
    body: string;
    problem_code?: string;
}

export interface AdminTicket {
    id: number;
    title: string;
    is_open: boolean;
    is_contributive: boolean;
    created: string;
    user: string;
    assignees: string[];
    notes: string;
}

export interface AdminTicketDetail {
    id: number;
    title: string;
    creator: string;
    /** judge_profile.id of the creator, for the user picker. */
    creator_id: number;
    is_open: boolean;
    is_contributive: boolean;
    notes: string;
    created: string;
    assignees: string[];
    /** judge_profile.id per entry of `assignees` (same order), for the assign picker. */
    assignee_ids: number[];
    messages: TicketMessage[];
    linked_type: 'problem' | 'contest' | '';
    linked_id: number;
    /** "code – name" / "key – name", empty when unlinked. */
    linked_label: string;
    /** Public site path, e.g. /problem/P1, empty when unlinked. */
    linked_path: string;
}

export interface AdminTicketUpdateRequest {
    title?: string;
    user_id?: number;
    linked_type?: 'problem' | 'contest' | '';
    linked_id?: number;
}

export interface AdminTicketMessageUpdateRequest {
    body?: string;
    /** judge_profile id of the message author. */
    user_id?: number;
}

// ============================================================
// USER LIST TYPES
// ============================================================

// Matches GET /api/users item shape (no id/display_name/organizations in the payload)
export interface UserListItem {
    username: string;
    display_name?: string;
    points: number;
    performance_points: number;
    rating?: number | null;
    problem_count: number;
    contribution_points: number;
    display_rank: string;
    avatar_url?: string;
    organizations?: { id: number; short_name: string }[];
}

// ============================================================
// GROUP & PERMISSION TYPES
// ============================================================

export interface PermissionInfo {
    id: number;
    /** With its app, e.g. "judge.add_problem". */
    codename: string;
    name: string;
    app_label: string;
    model: string;
    /** Row of the picker; missing when the permission is not offered. */
    object?: string;
    /** Level that switches it on, 0 for a special permission. */
    level: number;
    danger: boolean;
}

export interface PermissionObject {
    key: string;
    area: string;
    /** Without "none"; a level includes those before it. */
    levels: string[];
}

export interface Group {
    id: number;
    name: string;
    user_count: number;
    permission_count: number;
    /** Key of its name style, '' for none. */
    name_style: string;
    /** Permissions that came with a release and wait for a decision. */
    new_permissions?: number;
}

export interface GroupDetail {
    id: number;
    name: string;
    permission_ids: number[];
    users: { id: number; username: string }[];
    name_style: string;
    version: string;
    new_permission_ids?: number[];
}

export interface GroupMember {
    id: number;
    username: string;
    email: string;
    is_active: boolean;
    points: number;
}

export interface GroupMembersResponse extends AdminListResponse<GroupMember> {
    group_id: number;
    group_name: string;
    page: number;
    page_size: number;
    has_more: boolean;
}

// ============================================================
// PROBLEM DATA MANAGEMENT TYPES
// ============================================================

export interface ProblemTestCase {
    id: number;
    order: number;
    input_file: string;
    output_file: string;
    points?: number;
    is_pretest?: boolean;
}

export interface ProblemData {
    code: string;
    test_cases: ProblemTestCase[];
    checker: string;
    grader: string;
    generator: string;
    feedback: string;
    checker_args?: string;
    grader_args?: string;
    has_custom_checker: boolean;
    has_custom_grader: boolean;
    has_custom_header: boolean;
    has_generator_yml: boolean;
    has_init_yml: boolean;
}

export interface ProblemDataFile {
    name: string;
    path: string;
    is_dir: boolean;
    size?: number;
}

export interface ProblemDataUpdateRequest {
    checker_data?: string;
    grader_data?: string;
    header_data?: string;
    generator_data?: string;
    generator_yml_data?: string;
    feedback?: string;
    checker_args?: string;
    grader_args?: string;
}

export interface TestCaseContent {
    id: number;
    order: number;
    input_data: string;
    output_data: string;
    /** Either file was longer than the preview limit and is cut short. */
    truncated?: boolean;
    encoding: string;
}

export interface TestCaseUpdateRequest {
    input_data?: string;
    output_data?: string;
    order?: number;
    points?: number;
    is_pretest?: boolean;
    type?: string;
}

export interface TestCaseReorderRequest {
    test_cases: { id: number; order: number }[];
}

// ============================================================
// SOLUTION/EDITORIAL TYPES
// ============================================================

export interface Solution {
    id: number;
    problem_id: number;
    content: string;
    pdf_url?: string;
    summary: string;
    authors: { id: number; username: string }[];
    is_official: boolean;
    publish_on?: string;
    language: string;
}

export interface AdminSolution {
    id: number;
    problem_id: number;
    problem_code: string;
    problem_name: string;
    summary: string;
    is_public: boolean;
    is_official: boolean;
    publish_on?: string;
    language: string;
}

export interface AdminSolutionDetail extends Solution {
    problem_code: string;
    problem_name: string;
    is_public: boolean;
    valid_until?: string;
}

export interface SolutionCreateRequest {
    problem_id: number;
    content: string;
    summary?: string;
    author_ids?: number[];
    is_public?: boolean;
    is_official?: boolean;
    publish_on?: string;
    valid_until?: string;
    language?: string;
}

export interface SolutionUpdateRequest {
    content?: string;
    summary?: string;
    author_ids?: number[];
    is_public?: boolean;
    is_official?: boolean;
    /** null clears the stored timestamp (the Go handler accepts null and ""). */
    publish_on?: string | null;
    valid_until?: string | null;
    language?: string;
}

export interface CommentRevision {
    id: number;
    editor: string;
    time: string;
    body: string;
    reason?: string;
}

export interface CommentUpdateRequest {
    body: string;
    reason?: string;
}

// ============================================================
// API TOKEN TYPES
// ============================================================

export interface APITokenResponse {
    has_token: boolean;
    token: string;
    message?: string;
    created_at?: string | null;
}

export interface APITokenGenerateResponse {
    token: string;
    message: string;
    warning: string;
}

// ============================================================
// WEBAUTHN TYPES
// ============================================================

export interface WebAuthnCredential {
    id: number;
    name: string;
    cred_id: string;
    counter: number;
}

export interface WebAuthnStatus {
    enabled: boolean;
    credentials_count: number;
}

export interface WebAuthnSetupResponse {
    options: PublicKeyCredentialCreationOptions;
}

export interface WebAuthnLoginResponse {
    options: PublicKeyCredentialRequestOptions;
    username: string;
}

export interface WebAuthnCredentialCreationResponse {
    id: string;
    rawId: number[];
    type: string;
    clientExtensionResults: Record<string, unknown>;
    response: {
        attestationObject: number[];
        clientDataJSON: number[];
    };
    name: string;
}

export interface WebAuthnCredentialAssertionResponse {
    id: string;
    rawId: number[];
    type: string;
    clientExtensionResults: Record<string, unknown>;
    response: {
        authenticatorData: number[];
        clientDataJSON: number[];
        signature: number[];
        userHandle: number[] | null;
    };
}

// WebAuthn credential summary for list display
export interface WebAuthnCredentialSummary {
    id: number;
    name: string;
    created_at: string;
}

// ============================================================
// PROBLEM CLARIFICATION TYPES (Task #33)
// ============================================================

export interface ProblemClarification {
    id: number;
    description: string;
    date: string;
}

// ============================================================
// PROBLEM TRANSLATION TYPES
// ============================================================

export interface ProblemTranslation {
    id: number;
    problem_id: number;
    language: string;
    name: string;
    description: string;
}

// ============================================================
// ADMIN COMMENT TYPES
// ============================================================

export interface AdminComment {
    id: number;
    author_id: number;
    username: string;
    page: string;
    body: string;
    score: number;
    hidden: boolean;
    time: string;
    parent_id?: number;
    revisions: number;
}

export interface AdminCommentUpdateRequest {
    body?: string;
    hidden?: boolean;
    author_id?: number;
    page?: string;
    reason?: string;
}

// ============================================================
// ADMIN LANGUAGE TYPES
// ============================================================

export interface AdminLanguage {
    id: number;
    key: string;
    name: string;
    short_name?: string;
    common_name: string;
    ace: string;
    pygments: string;
    extension: string;
    file_only: boolean;
    file_size_limit: number;
    include_in_problem: boolean;
    info: string;
    template: string;
    description: string;
}

export type AdminLanguageDetail = AdminLanguage;

export interface AdminLanguageCreateRequest {
    key: string;
    name: string;
    short_name?: string;
    common_name: string;
    ace: string;
    pygments: string;
    template?: string;
    description?: string;
    extension: string;
    file_only?: boolean;
    file_size_limit?: number;
    include_in_problem?: boolean;
    info?: string;
}

export interface AdminLanguageUpdateRequest {
    key?: string;
    name?: string;
    short_name?: string;
    common_name?: string;
    ace?: string;
    pygments?: string;
    template?: string;
    description?: string;
    extension?: string;
    file_only?: boolean;
    file_size_limit?: number;
    include_in_problem?: boolean;
    info?: string;
}

// ============================================================
// ADMIN BLOG POST TYPES
// ============================================================

export interface AdminBlogPost {
    id: number;
    title: string;
    slug: string;
    author_names: string[];
    publish_on: string;
    visible: boolean;
    sticky: boolean;
    global_post: boolean;
    organization_id?: number;
    organization_name?: string;
    score: number;
}

export interface AdminBlogPostDetail {
    id: number;
    title: string;
    slug: string;
    content: string;
    summary: string;
    author_ids: number[];
    author_names: string[];
    publish_on: string;
    visible: boolean;
    sticky: boolean;
    global_post: boolean;
    og_image: string;
    organization_id: number | null;
    organization_name?: string;
    score: number;
}

export interface AdminBlogPostCreateRequest {
    title: string;
    slug: string;
    content: string;
    summary: string;
    author_ids?: number[];
    publish_on: string;
    visible?: boolean;
    sticky?: boolean;
    global_post?: boolean;
    og_image?: string;
    /** null detaches the post from any organization. */
    organization_id?: number | null;
}

export interface AdminBlogPostUpdateRequest {
    title?: string;
    slug?: string;
    content?: string;
    summary?: string;
    author_ids?: number[];
    publish_on?: string;
    visible?: boolean;
    sticky?: boolean;
    global_post?: boolean;
    og_image?: string;
    /** null clears the organization; omitting the key leaves it unchanged. */
    organization_id?: number | null;
}

// ============================================================
// ADMIN LICENSE TYPES
// ============================================================

export interface AdminLicense {
    id: number;
    key: string;
    name: string;
    link: string;
    display: string;
    icon: string;
}

export interface AdminLicenseDetail {
    id: number;
    key: string;
    name: string;
    link: string;
    display: string;
    icon: string;
    text: string;
}

export interface AdminLicenseCreateRequest {
    key: string;
    link: string;
    name: string;
    display?: string;
    icon?: string;
    text?: string;
}

export interface AdminLicenseUpdateRequest {
    key?: string;
    link?: string;
    name?: string;
    display?: string;
    icon?: string;
    text?: string;
}

// ============================================================
// ADMIN PROBLEM TAXONOMY TYPES
// ============================================================

export interface AdminProblemGroup {
    id: number;
    name: string;
    full_name: string;
    problem_count?: number;
    is_active?: boolean;
}

export interface AdminProblemType {
    id: number;
    name: string;
    full_name: string;
    problem_count?: number;
    is_active?: boolean;
    problem_ids?: number[];
    problems?: { id: number; code: string; name: string }[];
}

export interface AdminProblemGroupCreateRequest {
    name: string;
    full_name: string;
}

export interface AdminProblemTypeCreateRequest {
    name: string;
    full_name: string;
    problem_ids?: number[];
}

export interface AdminProblemGroupUpdateRequest {
    name?: string;
    full_name?: string;
}

export interface AdminProblemTypeUpdateRequest {
    name?: string;
    full_name?: string;
    problem_ids?: number[];
}

// ============================================================
// ADMIN LIST RESPONSE TYPES
// ============================================================

export interface AdminListResponse<T> {
    data: T[];
    total: number;
}

export type AdminCommentListResponse = AdminListResponse<AdminComment>;
export type AdminLanguageListResponse = AdminListResponse<AdminLanguage>;
export type AdminBlogPostListResponse = AdminListResponse<AdminBlogPost>;
export type AdminLicenseListResponse = AdminListResponse<AdminLicense>;
export type AdminProblemGroupListResponse = AdminListResponse<AdminProblemGroup>;
export type AdminProblemTypeListResponse = AdminListResponse<AdminProblemType>;
export type AdminUserListResponse = AdminListResponse<AdminUser>;
export type AdminRegistrationListResponse = AdminListResponse<AdminRegistration>;
export type AdminContestListResponse = AdminListResponse<AdminContest>;
export type AdminProblemListResponse = AdminListResponse<AdminProblem>;
export type AdminJudgeListResponse = AdminListResponse<AdminJudge>;
export type AdminOrganizationListResponse = AdminListResponse<AdminOrganization>;
export type AdminClassListResponse = AdminListResponse<AdminClass>;
export type AdminSubmissionListResponse = AdminListResponse<AdminSubmission>;
export type AdminSolutionListResponse = AdminListResponse<AdminSolution>;
// GET /api/admin/tickets returns { items, total } (not { data, total })
export interface AdminTicketListResponse {
    items: AdminTicket[];
    total: number;
}

// ============================================================
// NAVIGATION BAR TYPES (Task #51)
// ============================================================

export interface AdminNavigationBar {
    id: number;
    key: string;
    label: string;
    path: string;
    regex: string;
    parent_id?: number | null;
    order: number;
    /** Names by language. */
    labels?: Record<string, string> | null;
    level: number;
    parent?: {
        id: number;
        label: string;
    };
}

export interface AdminNavigationBarDetail {
    id: number;
    key: string;
    label: string;
    path: string;
    regex: string;
    parent_id?: number | null;
    parent_label?: string;
    order: number;
    /** Names by language. */
    labels?: Record<string, string> | null;
    level: number;
    lft: number;
    rght: number;
    tree_id: number;
}

export interface AdminNavigationBarCreateRequest {
    key: string;
    label: string;
    path: string;
    regex?: string;
    parent_id?: number;
    labels?: Record<string, string>;
}

export interface AdminNavigationBarUpdateRequest {
    label?: string;
    path?: string;
    regex?: string;
    parent_id?: number | null;
    labels?: Record<string, string>;
}

export type AdminNavigationBarListResponse = AdminListResponse<AdminNavigationBar>;

// ============================================================
// ADMIN MISC CONFIG TYPES (Task #52)
// ============================================================

export interface AdminMiscConfig {
    id: number;
    key: string;
    value: string;
}

export interface AdminMiscConfigDetail {
    id: number;
    key: string;
    value: string;
}

export interface AdminMiscConfigCreateRequest {
    key: string;
    value?: string;
}


export interface AdminMiscConfigUpdateRequest {
    key?: string;
    value: string;
}

export type AdminMiscConfigListResponse = AdminListResponse<AdminMiscConfig>;

// ============================================================
// ADMIN FLAT PAGE + REDIRECT TYPES (v1 contrib tables)
// ============================================================

export interface AdminFlatPage {
    id: number;
    url: string;
    title: string;
    registration_required: boolean;
}

export interface AdminFlatPageDetail extends AdminFlatPage {
    content: string;
    enable_comments: boolean;
    template_name: string;
}

export interface AdminFlatPageCreateRequest {
    url: string;
    title: string;
    content?: string;
    registration_required?: boolean;
}

export interface AdminFlatPageUpdateRequest {
    url?: string;
    title?: string;
    content?: string;
    registration_required?: boolean;
}

export type AdminFlatPageListResponse = AdminListResponse<AdminFlatPage>;

export interface AdminRedirect {
    id: number;
    old_path: string;
    new_path: string;
}

export interface AdminRedirectCreateRequest {
    old_path: string;
    new_path: string;
}

export interface AdminRedirectUpdateRequest {
    old_path?: string;
    new_path?: string;
}

export type AdminRedirectListResponse = AdminListResponse<AdminRedirect>;

// ============================================================
// PERFORMANCE POINTS BREAKDOWN TYPES (Task #42)
// ============================================================

export interface PPBreakdownProblem {
    code: string;
    name: string;
    points: number;
    weight: number;
    contribution: number;
}

export interface PPBreakdown {
    performance_points: number;
    problems: PPBreakdownProblem[];
    bonus: {
        solved_count: number;
        bonus_points: number;
    };
    weighted_sum: number;
    total: number;
}

// ============================================================
// CONTEST STATISTICS TYPES (Task #24)
// ============================================================

export interface ContestProblemStats {
    problem_code: string;
    problem_label: string;
    points: number;
    max_score: number;
    is_solved: boolean;
    attempt_count: number;
    first_submit_time: string | null;
    solve_time: number | null;
    time_in_seconds: number;
}

export interface ContestStats {
    contest_key: string;
    contest_name: string;
    participation_id: number;
    score: number;
    cumtime: number;
    rank: number;
    total_participants: number;
    percentile: number;
    average_score: number;
    solved_count: number;
    total_problems: number;
    total_attempts: number;
    average_solve_time: number;
    problems: ContestProblemStats[];
    average_solve_times_by_problem: Record<string, number>;
}

// ============================================================
// PHASE 6 ADMIN LEFTOVERS (org requests, comment locks)
// ============================================================

/** GET /admin/organization-requests row (v1 OrganizationRequestAdmin). */
export interface AdminOrganizationRequest {
    id: number;
    username: string;
    organization_id: number;
    organization: string;
    organization_slug: string;
    /** Django stored state: P pending, A approved, R rejected. */
    state: 'P' | 'A' | 'R';
    time: string;
    reason: string;
}

export type AdminOrganizationRequestListResponse = AdminListResponse<AdminOrganizationRequest>;

/** GET /admin/comment-locks row (v1 judge_commentlock). */
export interface AdminCommentLock {
    id: number;
    page: string;
}

export type AdminCommentLockListResponse = AdminListResponse<AdminCommentLock>;

// ============================================================
// PUBLIC RUNTIME TYPES (v1 /runtimes + /runtimes/matrix)
// ============================================================

export interface RuntimeEntry {
    name: string;
    versions: string[];
}

export interface RuntimeLanguage {
    id: number;
    key: string;
    name: string;
    short_name: string | null;
    description: string;
    runtimes: RuntimeEntry[];
}

export interface RuntimeMatrixCell {
    judge: string;
    language_id: number;
    runtimes: RuntimeEntry[];
    is_latest: boolean;
}

export interface RuntimeMatrix {
    judges: string[];
    languages: { id: number; name: string }[];
    cells: RuntimeMatrixCell[];
}

// ============================================================
// ACHIEVEMENTS
// ============================================================

/** GET /user/:username/achievements — one tile per visible achievement. */
export interface AchievementItem {
    key: string;
    name: string;
    description: string;
    icon: string;
    colour: string;
    levels: number[];
    level: number;
    unlocked_at: string | null;
    value: number;
    next_threshold: number | null;
    rarity: number;
    rarity_by_level: number[];
    holders: number;
    holders_by_level: number[];
    hidden: boolean;
}

export interface UserAchievementsResponse {
    items: AchievementItem[];
    hidden_remaining: number;
    featured: string[];
}

export interface AdminAchievement {
    id: number;
    key: string;
    builtin: boolean;
    kind: 'builtin' | 'manual' | 'template';
    template: string;
    params: Record<string, number> | null;
    name_vi: string;
    name_en: string;
    desc_vi: string;
    desc_en: string;
    icon: string;
    colour: string;
    hidden: boolean;
    active: boolean;
    levels: number[];
    holders: number[];
    created_at: string;
}

export interface AdminAchievementListResponse {
    data: AdminAchievement[];
}

export interface AdminAchievementCreateRequest {
    name_vi: string;
    name_en: string;
    desc_vi?: string;
    desc_en?: string;
    icon?: string;
    colour?: string;
    hidden?: boolean;
    active?: boolean;
    kind: 'manual' | 'template';
    template?: string;
    params?: Record<string, number>;
}

export type AdminAchievementUpdateRequest = Partial<AdminAchievementCreateRequest>;
