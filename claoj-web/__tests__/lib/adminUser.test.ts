import type { AdminUserDetail } from '@/types';
import {
    visibleUserEditorTabs,
    userFlagGuard,
    userDetailToForm,
    formToPatch,
    sameIds,
    isReadOnlyTarget,
    formPatch,
} from '@/lib/adminUser';

const detail: AdminUserDetail = {
    id: 7,
    username: 'alice',
    email: 'alice@example.com',
    first_name: 'Alice',
    last_name: 'A',
    display_name: '',
    about: 'hi',
    timezone: 'UTC',
    language_id: 3,
    ace_theme: 'auto',
    site_theme: 'auto',
    notes: '',
    user_script: '',
    username_display_override: '',
    points: 10,
    performance_points: 10,
    contribution_points: 0,
    rating: null,
    problem_count: 1,
    display_rank: 'user',
    is_staff: false,
    is_super_user: false,
    is_superuser: false,
    is_active: true,
    is_unlisted: false,
    mute: false,
    is_muted: false,
    ban_reason: null,
    is_totp_enabled: false,
    is_webauthn_enabled: false,
    webauthn_credential_count: 0,
    groups: [],
    group_ids: [],
    permissions: [],
    permission_ids: [],
    organizations: [],
    last_access: '2026-01-01T00:00:00Z',
    last_login: null,
    date_joined: '2025-01-01T00:00:00Z',
};

describe('visibleUserEditorTabs', () => {
    it('shows all four tabs to a superuser', () => {
        expect(visibleUserEditorTabs(true)).toEqual(['identity', 'access', 'profile', 'security']);
    });

    it('hides the security tab from everyone else', () => {
        expect(visibleUserEditorTabs(false)).toEqual(['identity', 'access', 'profile']);
    });
});

describe('userFlagGuard', () => {
    it('locks every status control on your own account, even as superuser', () => {
        expect(userFlagGuard(true, true)).toEqual({
            is_active: false,
            hint: 'self',
        });
    });

    it('locks status controls for a non-superuser editing someone else', () => {
        expect(userFlagGuard(false, false)).toMatchObject({
            is_active: false,
            hint: 'superuser',
        });
    });

    it('unlocks status controls for a superuser editing someone else', () => {
        expect(userFlagGuard(false, true)).toEqual({
            is_active: true,
            hint: null,
        });
    });
});

describe('userDetailToForm', () => {
    it('maps the detail response, treating a missing language and ban reason as empty', () => {
        const form = userDetailToForm({ ...detail, language_id: null, ban_reason: null });
        expect(form.language_id).toBe(0);
        expect(form.ban_reason).toBe('');
        expect(form.username).toBe('alice');
        expect(form.mute).toBe(false);
    });

    it('coalesces nullable text fields so textareas never receive null', () => {
        const form = userDetailToForm({
            ...detail,
            first_name: null as unknown as string,
            last_name: null as unknown as string,
            about: null as unknown as string,
            notes: null as unknown as string,
            user_script: null as unknown as string,
            username_display_override: null as unknown as string,
            timezone: null as unknown as string,
            ace_theme: null as unknown as string,
            site_theme: null as unknown as string,
        });
        for (const value of Object.values(form)) {
            if (typeof value === 'string') expect(value).not.toBeNull();
        }
        expect(form.about).toBe('');
        expect(form.notes).toBe('');
    });
});

describe('formToPatch', () => {
    const form = userDetailToForm(detail);

    it('never sends roles: they belong to the access tab', () => {
        const patch = formToPatch({ ...form, first_name: 'New' }, userFlagGuard(false, true), form);
        for (const key of ['is_staff', 'is_superuser', 'display_rank']) expect(patch).not.toHaveProperty(key);
    });

    it('omits the status when the guard locked it', () => {
        const patch = formToPatch(
            { ...form, is_active: false },
            userFlagGuard(true, true),
            form
        );
        expect(patch).not.toHaveProperty('is_active');
    });

    it('sends the status when the guard allows it', () => {
        const patch = formToPatch({ ...form, is_active: false }, userFlagGuard(false, true), form);
        expect(patch.is_active).toBe(false);
    });

    it('trims identity fields and omits an unset language', () => {
        const patch = formToPatch(
            { ...form, username: '  bob ', email: ' b@x.io ', language_id: 0 },
            userFlagGuard(false, true),
            form
        );
        expect(patch.username).toBe('bob');
        expect(patch.email).toBe('b@x.io');
        expect(patch).not.toHaveProperty('language_id');
    });

    it('omits an unchanged username/email so a legacy value cannot block the save', () => {
        const legacy = { ...form, username: 'old.user', email: 'Old User <old@example.com>' };
        const patch = formToPatch({ ...legacy, first_name: 'New' }, userFlagGuard(false, true), legacy);
        expect(patch).not.toHaveProperty('username');
        expect(patch).not.toHaveProperty('email');
        expect(patch.first_name).toBe('New');
    });

    it('sends a set language id', () => {
        expect(formToPatch(form, userFlagGuard(false, true), form).language_id).toBe(3);
    });

    it('omits unchanged moderation fields', () => {
        const patch = formToPatch({ ...form, first_name: 'New' }, userFlagGuard(false, true), form);
        expect(patch).not.toHaveProperty('mute');
        expect(patch).not.toHaveProperty('is_unlisted');
        expect(patch).not.toHaveProperty('ban_reason');
        expect(patch.first_name).toBe('New');
    });

    it('sends moderation fields that changed', () => {
        const patch = formToPatch(
            { ...form, mute: true, is_unlisted: true, ban_reason: 'spam' },
            userFlagGuard(false, true),
            form
        );
        expect(patch.mute).toBe(true);
        expect(patch.is_unlisted).toBe(true);
        expect(patch.ban_reason).toBe('spam');
    });
});

describe('sameIds', () => {
    it('ignores order and rejects different sets', () => {
        expect(sameIds([1, 2], [2, 1])).toBe(true);
        expect(sameIds([1, 2], [1])).toBe(false);
        expect(sameIds([1, 2], [1, 3])).toBe(false);
    });
});

describe('formPatch', () => {
    const guard = userFlagGuard(false, true);

    it('is null when nothing changed', () => {
        expect(formPatch(detail, userDetailToForm(detail), guard)).toBeNull();
    });

    it('does not echo an unchanged legacy username/email in a profile-only save', () => {
        const legacy = { ...detail, username: 'old.user', email: 'Old User <old@example.com>' };
        const patch = formPatch(legacy, { ...userDetailToForm(legacy), about: 'new bio' }, guard);
        expect(patch).toMatchObject({ about: 'new bio' });
        expect(patch).not.toHaveProperty('username');
        expect(patch).not.toHaveProperty('email');
    });
});

describe('isReadOnlyTarget', () => {
    const staffTarget = { username: 'mod', is_staff: true, is_superuser: false };

    it('locks another staff/superuser account for a non-superuser', () => {
        expect(isReadOnlyTarget(staffTarget, { username: 'alice', isSuperuser: false })).toBe(true);
        expect(isReadOnlyTarget({ ...staffTarget, is_staff: false, is_superuser: true }, { isSuperuser: false })).toBe(true);
    });

    it('allows a non-superuser to edit a regular account or their own', () => {
        expect(isReadOnlyTarget({ username: 'bob', is_staff: false, is_superuser: false }, { username: 'alice', isSuperuser: false })).toBe(false);
        expect(isReadOnlyTarget(staffTarget, { username: 'mod', isSuperuser: false })).toBe(false);
    });

    it('never locks anything for a superuser', () => {
        expect(isReadOnlyTarget(staffTarget, { username: 'root', isSuperuser: true })).toBe(false);
    });
});
