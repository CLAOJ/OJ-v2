import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import en from '@/i18n/en.json';
import vi from '@/i18n/vi.json';
import { difference, hiddenCount, levelOf, matches, needsAdminArea, newIn, permissionRows, withLevel } from '@/lib/permissionLevels';
import { accessChanges, allowedStyles, automaticStyle, needsAdmin, proposedStaff, type AccessDraft } from '@/lib/memberAccess';
import type { Group, PermissionInfo } from '@/types';

const perm = (id: number, object: string | undefined, level: number, needs_admin = false): PermissionInfo =>
    ({ id, codename: `p${id}`, name: `P${id}`, app_label: 'judge', model: 'x', object, level, danger: false, needs_admin });

const objects = [
    { key: 'problems', area: 'content', levels: ['own', 'all'] },
    { key: 'members', area: 'community', levels: ['view', 'manage'] },
    { key: 'audit', area: 'system', levels: ['view'] },
];
// 1, 2: own; 3: all; 4: special; 5: view; 6: manage; 9 is not offered.
const permissions = [perm(1, 'problems', 1), perm(2, 'problems', 1), perm(3, 'problems', 2), perm(4, 'problems', 0),
    perm(5, 'members', 1, true), perm(6, 'members', 2, true), perm(9, undefined, 0)];
const rows = permissionRows(objects, permissions);
const problems = rows[0];

describe('levels', () => {
    it('leaves out objects that this site has no permission for', () => {
        expect(rows.map(r => r.key)).toEqual(['problems', 'members']);
    });

    it.each([[[], 0], [[1, 2], 1], [[1, 2, 3], 2], [[1], 'custom'], [[3], 'custom'], [[4], 0], [[1, 2, 4, 5], 1]] as [number[], number | string][])(
        'level of %j is %s', (ids, level) => expect(levelOf(problems, new Set(ids))).toBe(level));

    // The API has the same rule: TestExamPermissionGroups_NewPermission.
    it.each([[[1, 2], [3], 1, []], [[1, 2], [3, 1], 1, []], [[1], [2], 1, [2]], [[1, 2], [2], 1, []], [[1], [3, 2], 1, [2]], [[], [1], 0, []], [[2], [3], 'custom', []]] as [number[], number[], number | string, number[]][])(
        '%j with %j new is at %s and is asked about %j', (ids, waiting, level, asked) => {
            expect(levelOf(problems, new Set(ids), waiting)).toBe(level);
            expect(newIn(problems, new Set(ids), waiting).map(p => p.id)).toEqual(asked);
        });

    it('replaces only the ordinary permissions of the row', () => {
        expect(withLevel(problems, [3, 4, 5, 9], 1).sort()).toEqual([1, 2, 4, 5, 9]);
        expect(withLevel(problems, [1, 2, 3, 4, 9], 0).sort()).toEqual([4, 9]);
    });

    it('counts what is chosen and not offered, and what changed', () => {
        expect(hiddenCount(rows, [1, 9])).toBe(1);
        expect(difference([1, 2], [2, 3, 4])).toEqual({ added: 2, removed: 1 });
        expect(needsAdminArea(permissions, [1, 9])).toBe(false);
        expect(needsAdminArea(permissions, [1, 5])).toBe(true);
    });

    it('finds words without accents, in any order', () => {
        expect(matches('de thi', ['Xuất bản đề thi'])).toBe(true);
        expect(matches('thi đề', ['Xuất bản đề thi'])).toBe(true);
        expect(matches('kỳ thi', ['Xuất bản đề thi'])).toBe(false);
    });
});

describe('names of the catalogue', () => {
    const source = readFileSync(join(__dirname, '../../../claoj/auth/catalogue.go'), 'utf8');
    const body = source.slice(source.indexOf('func buildCatalogue'));
    const codenames = [...new Set([...body.matchAll(/"(?:judge|auth|admin|flatpages|redirects)\.(\w+)"/g)].map(m => m[1]))].concat('manage_suggestions');
    const keys = [...source.matchAll(/^\t\{"(\w+)", "(\w+)", \[\]string\{(.*)\}\}/gm)];

    it.each([['vi', vi], ['en', en]])('%s names every permission, object and level', (_l, messages) => {
        const names = messages.Permissions as unknown as Record<string, Record<string, string>>;
        expect(codenames.length).toBeGreaterThan(100);
        expect(Object.keys(names.perm).sort()).toEqual([...codenames].sort());
        expect(Object.keys(names.object).sort()).toEqual(keys.map(m => m[1]).sort());
        for (const [, , area, levels] of keys) {
            expect(names.area[area]).toBeTruthy();
            for (const level of levels.matchAll(/\w+/g)) expect(names.level[level[0]]).toBeTruthy();
        }
    });
});

describe('access of a member', () => {
    const group = (id: number, needs_admin: boolean, name_style = ''): Group =>
        ({ id, name: `G${id}`, user_count: 0, permission_count: 0, needs_admin, name_style });
    const groups = [group(1, true, 'staff'), group(2, false, 'teacher'), group(3, false)];
    const first: AccessDraft = { is_superuser: false, is_staff: false, group_ids: [], permission_ids: [], name_style: 'user', dismissed: [] };

    it('needs the admin area by a group or by a permission', () => {
        expect(needsAdmin({ group_ids: [2, 3], permission_ids: [1] }, groups, permissions)).toBe(false);
        expect(needsAdmin({ group_ids: [1], permission_ids: [] }, groups, permissions)).toBe(true);
        expect(needsAdmin({ group_ids: [], permission_ids: [5] }, groups, permissions)).toBe(true);
    });

    it('proposes what the change needs, and the first value again when it is undone', () => {
        expect(proposedStaff(first, { ...first, group_ids: [1] }, groups, permissions)).toBe(true);
        const extra = { ...first, is_staff: true };
        expect(proposedStaff(extra, { ...extra, group_ids: [2] }, groups, permissions)).toBe(true);
        const member = { ...first, is_staff: true, group_ids: [1] };
        expect(proposedStaff(member, { ...member, group_ids: [] }, groups, permissions)).toBe(false);
    });

    it('offers free styles and those of the groups, never built-in ones', () => {
        const all = ['admin', 'banned', 'restricted', 'staff', 'teacher', 'free'];
        expect(allowedStyles(all, groups, [])).toEqual(['free']);
        expect(allowedStyles(all, groups, [2])).toEqual(['teacher', 'free']);
    });

    it('shows admin for a superuser, else the style of the highest group', () => {
        expect(automaticStyle(true, groups, [2])).toBe('admin');
        expect(automaticStyle(false, groups, [3, 2, 1])).toBe('staff');
        expect(automaticStyle(false, groups, [3])).toBe('');
    });

    it('sends only what changed', () => {
        expect(accessChanges(first, { ...first })).toBeNull();
        expect(accessChanges({ ...first, group_ids: [1, 2] }, { ...first, group_ids: [2, 1], is_staff: true })).toEqual({ is_staff: true });
    });
});
