import type { User } from '@/types';

/** Mirrors the API's auth.HasPerm: superusers hold every codename. */
export function hasPerm(user: User | null | undefined, codename: string): boolean {
    return !!user && (!!user.is_superuser || (user.permissions ?? []).includes(codename));
}

/** Either one opens the lesson authoring pages. */
export const LESSON_PERMS = ['judge.edit_lesson', 'judge.publish_lesson'];

export const canWriteLessons = (user: User | null | undefined) => LESSON_PERMS.some(p => hasPerm(user, p));
