// Pure state/mapping helpers for the admin user editor. Kept free of React so
// the tab gating, self-edit guards and PATCH payload are unit-tested.
import type { AdminUserDetail, AdminUserUpdateRequest } from '@/types';

export type UserEditorTab = 'identity' | 'access' | 'profile' | 'security';

const ALL_TABS: readonly UserEditorTab[] = ['identity', 'access', 'profile', 'security'];

/**
 * The 2FA endpoint is superuser-only on the backend, so its tab is dropped for
 * everyone else. In the access tab they see only the name style.
 */
export function visibleUserEditorTabs(isSuperuser: boolean): UserEditorTab[] {
    return isSuperuser ? [...ALL_TABS] : ['identity', 'access', 'profile'];
}

export interface UserFlagGuard {
    is_active: boolean;
    /** Why the control is locked; null when it is editable. */
    hint: 'self' | 'superuser' | null;
}

/**
 * Backend rules: nobody may deactivate themselves, and only a superuser may
 * change that on someone else.
 */
export function userFlagGuard(isSelf: boolean, viewerIsSuperuser: boolean): UserFlagGuard {
    if (isSelf) return { is_active: false, hint: 'self' };
    if (!viewerIsSuperuser) return { is_active: false, hint: 'superuser' };
    return { is_active: true, hint: null };
}

/** Editable fields of the Identity and Profile tabs. */
export interface UserEditorForm {
    username: string;
    email: string;
    first_name: string;
    last_name: string;
    is_active: boolean;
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
    ban_reason: string;
}

export function userDetailToForm(d: AdminUserDetail): UserEditorForm {
    return {
        username: d.username,
        email: d.email,
        first_name: d.first_name ?? '',
        last_name: d.last_name ?? '',
        is_active: d.is_active,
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
    // mute/is_unlisted/ban_reason from restrictions and refuses a
    // different value it owns, while echoing the current one is a no-op.
    if (form.mute !== initial.mute) patch.mute = form.mute;
    if (form.is_unlisted !== initial.is_unlisted) patch.is_unlisted = form.is_unlisted;
    if (form.ban_reason !== initial.ban_reason) patch.ban_reason = form.ban_reason;
    if (form.username.trim() !== initial.username) patch.username = form.username.trim();
    if (form.email.trim() !== initial.email) patch.email = form.email.trim();
    if (form.language_id > 0) patch.language_id = form.language_id;
    if (guard.is_active) patch.is_active = form.is_active;
    return patch;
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

/** PATCH of the identity and profile tabs, or null when nothing changed. */
export function formPatch(detail: AdminUserDetail, form: UserEditorForm, guard: UserFlagGuard): AdminUserUpdateRequest | null {
    const initial = userDetailToForm(detail);
    const changed = (Object.keys(initial) as (keyof UserEditorForm)[]).some(key => initial[key] !== form[key]);
    return changed ? formToPatch(form, guard, initial) : null;
}
