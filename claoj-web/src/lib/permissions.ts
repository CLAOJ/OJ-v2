import type { User } from '@/types';

/** Mirrors the API's auth.HasPerm: superusers hold every codename. */
export function hasPerm(user: User | null | undefined, codename: string): boolean {
    return !!user && (!!user.is_superuser || (user.permissions ?? []).includes(codename));
}

/** Either one opens the lesson authoring pages. */
export const LESSON_PERMS = ['judge.edit_lesson', 'judge.publish_lesson'];

export const canWriteLessons = (user: User | null | undefined) => LESSON_PERMS.some(p => hasPerm(user, p));

/** Either one opens the exam editing pages. */
export const EXAM_PERMS = ['judge.edit_exam', 'judge.publish_exam'];

/** Deciding on suggested problems and exams, and on requested organizations. */
export const REVIEW_PERMS = ['judge.manage_suggestions', 'judge.add_organization'];

export const canReview = (user: User | null | undefined) => REVIEW_PERMS.some(p => hasPerm(user, p));

export const canEditExams = (user: User | null | undefined) => EXAM_PERMS.some(p => hasPerm(user, p));
