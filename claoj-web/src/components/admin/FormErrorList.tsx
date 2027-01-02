'use client';

import { useEffect, useRef } from 'react';
import { useTranslations } from 'next-intl';
import { AlertTriangle } from 'lucide-react';

export interface FormErrorEntry {
    message: string;
    /** The name of the field, and the ids under which it may be on the page. None for an error of the whole form. */
    field?: { label: string; ids: string[]; /** Brings it on the page first. */ show?: () => void };
}

/** Every error of a long form at its top; an entry leads to its field. */
export function FormErrorList({ errors, attempt }: {
    errors: FormErrorEntry[];
    /** Counts the failed attempts to save: each brings the list into view and reads it out. */
    attempt: number;
}) {
    const t = useTranslations('Admin.formErrors');
    const ref = useRef<HTMLDivElement>(null);
    useEffect(() => {
        if (attempt > 0) ref.current?.focus();
    }, [attempt]);
    if (errors.length === 0) return null;

    const go = ({ ids, show }: NonNullable<FormErrorEntry['field']>) => {
        show?.();
        const target = ids.map(id => document.getElementById(id)).find(Boolean);
        const focus = (tries: number) => {
            for (let fold = target?.closest('details'); fold; fold = fold.parentElement?.closest('details')) fold.open = true;
            target?.focus();
            // Its part is hidden until the page has been drawn again.
            if (target && document.activeElement !== target && tries > 0) requestAnimationFrame(() => focus(tries - 1));
        };
        focus(30);
    };
    return (
        <div
            ref={ref}
            tabIndex={-1}
            role="group"
            aria-labelledby="form-errors-title"
            className="scroll-mt-24 rounded-md border border-destructive/40 bg-destructive/10 p-4 outline-none focus-visible:ring-2 focus-visible:ring-destructive/40"
        >
            <p id="form-errors-title" className="flex items-center gap-2 font-medium">
                <AlertTriangle size={18} aria-hidden className="shrink-0 text-destructive" />
                {t('title', { count: errors.length })}
            </p>
            <ul className="mt-1 text-sm">
                {errors.map(({ field, message }) => (
                    <li key={field?.label ?? message}>
                        {field ? (
                            <button
                                type="button"
                                onClick={() => go(field)}
                                className="min-h-10 py-1 text-left underline-offset-4 hover:underline sm:min-h-8"
                            >
                                <span className="font-medium">{field.label}:</span> {message}
                            </button>
                        ) : <p className="py-1.5">{message}</p>}
                    </li>
                ))}
            </ul>
        </div>
    );
}

/** The message under a field. Give the field errorProps(id, message). */
export function FieldError({ id, message }: { id: string; message?: string }) {
    return message ? <p id={`${id}-error`} role="alert" className="text-destructive text-xs mt-1">{message}</p> : null;
}

export const errorProps = (id: string, message?: string) => ({
    'aria-invalid': !!message,
    'aria-describedby': message ? `${id}-error` : undefined,
});
