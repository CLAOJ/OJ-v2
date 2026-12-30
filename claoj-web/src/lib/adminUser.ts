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
 * Form → PATCH body with only the fields that changed. An unchanged one must
 * not be echoed: it would undo what somebody else changed meanwhile, e.g. make
 * an account active that was just banned, and a legacy username or email that
 * the rules reject today would fail the whole save.
 *
 * The status is left out when the guard locked it. `language_id` 0 means
 * "unset", which PATCH cannot express (it validates the id exists).
 */
export function formToPatch(
    form: UserEditorForm,
    guard: UserFlagGuard,
    initial: UserEditorForm
): AdminUserUpdateRequest {
    const next = { ...form, username: form.username.trim(), email: form.email.trim() };
    const changed = (Object.keys(initial) as (keyof UserEditorForm)[]).filter(key =>
        next[key] !== initial[key] && (key !== 'is_active' || guard.is_active) && (key !== 'language_id' || next.language_id > 0));
    return Object.fromEntries(changed.map(key => [key, next[key]]));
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
    const patch = formToPatch(form, guard, userDetailToForm(detail));
    return Object.keys(patch).length > 0 ? patch : null;
}
