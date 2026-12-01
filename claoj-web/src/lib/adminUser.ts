// Pure state/mapping helpers for the admin user editor. Kept free of React so
// the tab gating, self-edit guards and PATCH payload are unit-tested.
import type { AdminUserDetail, AdminUserUpdateRequest } from '@/types';

export type UserEditorTab = 'identity' | 'access' | 'profile' | 'security';

const ALL_TABS: readonly UserEditorTab[] = ['identity', 'access', 'profile', 'security'];

/**
 * Group/permission writes and the 2FA endpoint are superuser-only on the
 * backend, so those tabs are dropped for a non-superuser viewer.
 */
export function visibleUserEditorTabs(isSuperuser: boolean): UserEditorTab[] {
    return isSuperuser ? [...ALL_TABS] : ['identity', 'profile'];
}

export interface UserFlagGuard {
    is_active: boolean;
    is_staff: boolean;
    is_superuser: boolean;
    /** Why the three flag controls are locked; null when they are editable. */
    hint: 'self' | 'superuser' | null;
}

/**
 * Backend rules: nobody may deactivate or demote themselves, and only a
 * superuser may change staff/superuser/active on someone else.
 */
export function userFlagGuard(isSelf: boolean, viewerIsSuperuser: boolean): UserFlagGuard {
    if (isSelf) return { is_active: false, is_staff: false, is_superuser: false, hint: 'self' };
    if (!viewerIsSuperuser) return { is_active: false, is_staff: false, is_superuser: false, hint: 'superuser' };
    return { is_active: true, is_staff: true, is_superuser: true, hint: null };
}

/** Editable fields of the Identity and Profile tabs. */
export interface UserEditorForm {
    username: string;
    email: string;
    first_name: string;
    last_name: string;
    is_active: boolean;
    is_staff: boolean;
    is_superuser: boolean;
    username_display_override: string;
    about: string;
    notes: string;
    user_script: string;
    timezone: string;
    language_id: number;
    ace_theme: string;
    site_theme: string;
    mute: boolean;
    is_unlisted: boolean;
    display_rank: string;
    ban_reason: string;
}

export function userDetailToForm(d: AdminUserDetail): UserEditorForm {
    return {
        username: d.username,
        email: d.email,
        first_name: d.first_name ?? '',
        last_name: d.last_name ?? '',
        is_active: d.is_active,
        is_staff: d.is_staff,
        is_superuser: d.is_superuser,
        username_display_override: d.username_display_override ?? '',
        about: d.about ?? '',
        notes: d.notes ?? '',
        user_script: d.user_script ?? '',
        timezone: d.timezone ?? '',
        language_id: d.language_id ?? 0,
        ace_theme: d.ace_theme ?? '',
        site_theme: d.site_theme ?? '',
        mute: d.mute,
        is_unlisted: d.is_unlisted,
        display_rank: d.display_rank ?? '',
        ban_reason: d.ban_reason ?? '',
    };
}

/**
 * Form → PATCH body. Flags are only sent when the guard allows them, so the
 * disabled controls never trip the backend's self-demotion/403 guards.
 * `language_id` 0 means "unset", which PATCH cannot express (it validates the
 * id exists), so it is omitted rather than rejected.
 *
 * username/email are sent only when they changed: a legacy account may hold a
 * value the current rules reject, and echoing it back unchanged would fail the
 * whole save.
 */
export function formToPatch(
    form: UserEditorForm,
    guard: UserFlagGuard,
    initial: UserEditorForm
): AdminUserUpdateRequest {
    const patch: AdminUserUpdateRequest = {
        first_name: form.first_name,
        last_name: form.last_name,
        username_display_override: form.username_display_override,
        about: form.about,
        notes: form.notes,
        user_script: form.user_script,
        timezone: form.timezone,
        ace_theme: form.ace_theme,
        site_theme: form.site_theme,
    };
    // Moderation columns are sent only when they changed: the backend derives
    // mute/is_unlisted/display_rank/ban_reason from restrictions and refuses a
    // different value it owns, while echoing the current one is a no-op.
    if (form.mute !== initial.mute) patch.mute = form.mute;
    if (form.is_unlisted !== initial.is_unlisted) patch.is_unlisted = form.is_unlisted;
    if (form.display_rank !== initial.display_rank) patch.display_rank = form.display_rank;
    if (form.ban_reason !== initial.ban_reason) patch.ban_reason = form.ban_reason;
    if (form.username.trim() !== initial.username) patch.username = form.username.trim();
    if (form.email.trim() !== initial.email) patch.email = form.email.trim();
    if (form.language_id > 0) patch.language_id = form.language_id;
    if (guard.is_active) patch.is_active = form.is_active;
    if (guard.is_staff) patch.is_staff = form.is_staff;
    if (guard.is_superuser) patch.is_superuser = form.is_superuser;
    return patch;
}

/** Case-insensitive search over a permission's name, codename and app label. */
export function filterPermissions<T extends { codename: string; name: string; app_label: string }>(
    permissions: T[],
    term: string
): T[] {
    const q = term.trim().toLowerCase();
    if (!q) return permissions;
    return permissions.filter(p =>
        [p.name, p.codename, p.app_label].some(v => v.toLowerCase().includes(q))
    );
}

/** Order-insensitive id-list comparison. */
export function sameIds(a: number[], b: number[]): boolean {
    if (a.length !== b.length) return false;
    const set = new Set(a);
    return b.every(id => set.has(id));
}

/**
 * Backend rule mirrored in the editor: a non-superuser may not edit another
 * staff/superuser account at all (identity edits are a takeover primitive).
 */
export function isReadOnlyTarget(
    target: { username: string; is_staff: boolean; is_superuser: boolean },
    viewer: { username?: string; isSuperuser: boolean }
): boolean {
    if (viewer.isSuperuser) return false;
    if (viewer.username && viewer.username === target.username) return false;
    return target.is_staff || target.is_superuser;
}

export interface UserSavePlan {
    /** Null when the identity/profile form matches the loaded detail. */
    patch: AdminUserUpdateRequest | null;
    /** Null when the group membership is unchanged. */
    groupIds: number[] | null;
    /** Null when the direct permissions are unchanged. */
    permissionIds: number[] | null;
}

/** One Save covers every tab: include each part only when it changed. */
export function buildUserSavePlan(
    detail: AdminUserDetail,
    form: UserEditorForm,
    guard: UserFlagGuard,
    groupIds: number[],
    permissionIds: number[]
): UserSavePlan {
    const initial = userDetailToForm(detail);
    const formChanged = (Object.keys(initial) as (keyof UserEditorForm)[])
        .some(key => initial[key] !== form[key]);
    return {
        patch: formChanged ? formToPatch(form, guard, initial) : null,
        groupIds: sameIds(groupIds, detail.group_ids) ? null : groupIds,
        permissionIds: sameIds(permissionIds, detail.permission_ids) ? null : permissionIds,
    };
}
