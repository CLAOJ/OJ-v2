'use client';

import { Lock } from 'lucide-react';
import { useTranslations } from 'next-intl';
import { Link } from '@/navigation';
import { cn } from '@/lib/utils';
import type { ProblemDetail } from '@/types';

/** Why nobody can submit to this problem now, and for its editors where to change that. */
export function LockedNotice({ problem, id, className }: {
    problem: Pick<ProblemDetail, 'code' | 'locked' | 'can_edit'>;
    id?: string;
    className?: string;
}) {
    const t = useTranslations('Problems.locked');
    if (!problem.locked) return null;
    return (
        <div id={id} className={cn('flex flex-wrap items-center gap-x-3 gap-y-1 rounded-md border border-warning/40 bg-warning/10 px-4 py-2.5 text-sm', className)}>
            <Lock size={16} className="shrink-0 text-warning" aria-hidden />
            <p className="min-w-0 flex-1 basis-60">{t(problem.locked)}</p>
            {problem.can_edit && (
                <Link
                    href={`/admin/problems/${problem.code}/edit?part=${problem.locked === 'tests' ? 'tests' : 'settings'}`}
                    className="font-medium text-primary underline underline-offset-4 max-sm:py-2"
                >
                    {t(problem.locked === 'tests' ? 'addTests' : 'addLanguages')}
                </Link>
            )}
        </div>
    );
}
