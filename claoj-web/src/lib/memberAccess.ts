// What a person may do and which style the name has: the draft of the tab
// "Groups & permissions". The server decides; this only proposes and previews.
import type { AdminUserDetail, Group, PermissionInfo } from '@/types';
import { needsAdminArea } from '@/lib/permissionLevels';
import { sameIds } from '@/lib/adminUser';

export interface AccessDraft {
    is_superuser: boolean;
    is_staff: boolean;
    group_ids: number[];
    permission_ids: number[];
    name_style: string;
    /** New permissions that this person shall not get. */
    dismissed: number[];
}

/** What the API takes. */
export type AccessChanges = Partial<Omit<AccessDraft, 'dismissed'>> & { dismiss_permission_ids?: number[] };

export const AUTOMATIC = 'user';
export const NO_STYLE = 'none';
export const BUILT_IN_STYLES = ['banned', 'restricted', 'admin'];

export const accessDraft = (d: AdminUserDetail): AccessDraft => ({
    is_superuser: d.is_superuser,
    is_staff: d.is_staff,
    group_ids: d.group_ids,
    permission_ids: d.permission_ids,
    name_style: d.name_style ?? AUTOMATIC,
    dismissed: [],
});

/** Only what changed, or null when nothing did. */
export function accessChanges(from: AccessDraft, to: AccessDraft): AccessChanges | null {
    const out: AccessChanges = {};
    if (from.is_superuser !== to.is_superuser) out.is_superuser = to.is_superuser;
    if (from.is_staff !== to.is_staff) out.is_staff = to.is_staff;
    if (!sameIds(from.group_ids, to.group_ids)) out.group_ids = to.group_ids;
    if (!sameIds(from.permission_ids, to.permission_ids)) out.permission_ids = to.permission_ids;
    if (from.name_style !== to.name_style) out.name_style = to.name_style;
    if (to.dismissed.length > 0) out.dismiss_permission_ids = to.dismissed;
    return Object.keys(out).length > 0 ? out : null;
}

/** Whether groups or permissions of the draft need the admin area. */
export function needsAdmin(a: Pick<AccessDraft, 'group_ids' | 'permission_ids'>, groups: Group[], permissions: PermissionInfo[]): boolean {
    return groups.some(g => g.needs_admin && a.group_ids.includes(g.id)) || needsAdminArea(permissions, a.permission_ids);
}

/**
 * Admin area access after groups or permissions changed: what they need, or
 * the first value again once they need what they needed at first.
 */
export function proposedStaff(first: AccessDraft, next: AccessDraft, groups: Group[], permissions: PermissionInfo[]): boolean {
    const needs = needsAdmin(next, groups, permissions);
    return needs === needsAdmin(first, groups, permissions) ? first.is_staff : needs;
}

/** Optional styles that a person in these groups may be given: free ones, and those of the groups. */
export function allowedStyles(styles: string[], groups: Group[], groupIds: number[]): string[] {
    return styles.filter(key => {
        if (BUILT_IN_STYLES.includes(key)) return false;
        const owners = groups.filter(g => g.name_style === key);
        return owners.length === 0 || owners.some(g => groupIds.includes(g.id));
    });
}

/** What "Automatic" shows, '' for the rating colour. `groups` are in their order. */
export function automaticStyle(superuser: boolean, groups: Group[], groupIds: number[]): string {
    if (superuser) return 'admin';
    return groups.find(g => g.name_style && groupIds.includes(g.id))?.name_style ?? '';
}
