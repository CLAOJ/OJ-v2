'use client';

import { useId, useState } from 'react';
import { useTranslations } from 'next-intl';
import { FilePlus } from 'lucide-react';
import { Link } from '@/navigation';

/**
 * "New problem" where the organization has no right to it. Why, and the way to ask,
 * shows on hover, focus, tap and long press; it stays open while the link is reached.
 */
export function LockedProblemButton({ href, waiting }: { href: string; /** It was asked for already. */ waiting: boolean }) {
    const t = useTranslations('Organization');
    const [open, setOpen] = useState(false);
    const id = useId();
    return (
        <div
            className="relative"
            onMouseEnter={() => setOpen(true)}
            onMouseLeave={() => setOpen(false)}
            onFocus={() => setOpen(true)}
            onBlur={e => { if (!e.currentTarget.contains(e.relatedTarget)) setOpen(false); }}
            onKeyDown={e => { if (e.key === 'Escape') setOpen(false); }}
        >
            <button type="button" aria-disabled="true" aria-describedby={id} onClick={() => setOpen(true)}
                // The phone's own menu would cover the explanation.
                onContextMenu={e => { e.preventDefault(); setOpen(true); }}
                className="flex min-h-11 cursor-help select-none items-center gap-2 rounded-xl border border-dashed px-4 py-3 font-medium text-muted-foreground opacity-70">
                <FilePlus size={18} aria-hidden />{t('newProblem')}
            </button>
            <div id={id} role="note" className={`absolute left-0 top-full z-30 w-72 max-w-[calc(100vw-4rem)] pt-1 ${open ? 'block' : 'hidden'}`}>
                <div className="rounded-md border bg-popover p-3 text-sm text-popover-foreground shadow-md">
                    <p>{t('createNeedsPermission')}</p>
                    <Link href={href} className="mt-1 inline-flex min-h-10 items-center font-medium text-primary underline underline-offset-4 sm:min-h-8">{t(waiting ? 'right.view' : 'right.ask')}</Link>
                </div>
            </div>
        </div>
    );
}
