import type { PermissionInfo, PermissionObject } from '@/types';

/** One row of the picker: an object, its levels and its permissions on this site. */
export interface PermissionRow {
    key: string;
    area: string;
    /** Without "none". `value` is what the API calls the level. */
    levels: { value: number; name: string }[];
    perms: PermissionInfo[];
}

export type Level = number | 'custom';

const isOrdinary = (p: PermissionInfo) => p.level > 0;

/** The rows in the order of the API. Levels and objects without a permission here are left out. */
export function permissionRows(objects: PermissionObject[], permissions: PermissionInfo[]): PermissionRow[] {
    return objects.map(o => {
        const perms = permissions.filter(p => p.object === o.key);
        return {
            key: o.key,
            area: o.area,
            levels: o.levels
                .map((name, i) => ({ value: i + 1, name }))
                .filter(l => perms.some(p => p.level === l.value)),
            perms,
        };
    }).filter(row => row.perms.length > 0);
}

/**
 * The level whose ordinary permissions are exactly the chosen ones. New ones that
 * wait for a decision do not count (levelAt in the API does the same).
 */
export function levelOf(row: PermissionRow, selected: ReadonlySet<number>, waiting: readonly number[] = []): Level {
    const ordinary = row.perms.filter(p => isOrdinary(p) && (selected.has(p.id) || !waiting.includes(p.id)));
    for (const value of [0, ...row.levels.map(l => l.value)]) {
        if (ordinary.every(p => selected.has(p.id) === (p.level <= value))) return value;
    }
    return 'custom';
}

/** New permissions of the row to decide on: those that the level it is at would include. */
export function newIn(row: PermissionRow, selected: ReadonlySet<number>, waiting: readonly number[]): PermissionInfo[] {
    const level = levelOf(row, selected, waiting);
    return level === 'custom' ? []
        : row.perms.filter(p => isOrdinary(p) && p.level <= level && waiting.includes(p.id) && !selected.has(p.id));
}

/** Replaces only the ordinary permissions of the row: special ones and other rows stay. */
export function withLevel(row: PermissionRow, selected: number[], value: number): number[] {
    const ordinary = row.perms.filter(isOrdinary);
    const ids = new Set(ordinary.map(p => p.id));
    return [...selected.filter(id => !ids.has(id)), ...ordinary.filter(p => p.level <= value).map(p => p.id)];
}

export const specialsOn = (row: PermissionRow, selected: ReadonlySet<number>) =>
    row.perms.filter(p => !isOrdinary(p) && selected.has(p.id));

/** Chosen permissions that the picker does not offer. They are kept when saving. */
export function hiddenCount(rows: PermissionRow[], selected: number[]): number {
    const offered = new Set(rows.flatMap(r => r.perms.map(p => p.id)));
    return selected.filter(id => !offered.has(id)).length;
}

export function difference(before: number[], after: number[]): { added: number; removed: number } {
    const a = new Set(before);
    const b = new Set(after);
    return { added: after.filter(id => !a.has(id)).length, removed: before.filter(id => !b.has(id)).length };
}

/** Whether one of the chosen permissions has an effect only in the admin area. */
export function needsAdminArea(permissions: PermissionInfo[], selected: number[]): boolean {
    const ids = new Set(selected);
    return permissions.some(p => p.needs_admin && ids.has(p.id));
}

/** Lower case without accents, so that "de thi" finds "Đề thi". */
export const searchable = (s: string) =>
    s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase().replace(/đ/g, 'd');

export function matches(term: string, texts: string[]): boolean {
    const words = searchable(term).split(/\s+/).filter(Boolean);
    const text = searchable(texts.join(' '));
    return words.every(w => text.includes(w));
}
