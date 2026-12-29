'use client';

import { createContext, useCallback, useContext, useEffect, useRef } from 'react';
import { useLocale, useTranslations } from 'next-intl';
import { ChevronRight } from 'lucide-react';
import { Label } from '@/components/ui/Label';
import { formatDate } from '@/lib/date';
import type { SuggestionError, SuggestionFile, SuggestionFiles } from '@/lib/suggestions';
import { cn } from '@/lib/utils';
import { Link } from '@/navigation';

/** What the inputs of one form share. */
interface FormState {
    /** Start of the ids of its inputs. */
    id: string;
    error: SuggestionError | null;
    files: SuggestionFiles;
    addFile: (file: SuggestionFile) => void;
    /** An upload begins (1) or ends (-1): sending waits for it. */
    busy: (by: 1 | -1) => void;
}

export const FormContext = createContext<FormState>({ id: 'form', error: null, files: {}, addFile: () => {}, busy: () => {} });
export const useForm = () => useContext(FormContext);

export function useErrorText() {
    const t = useTranslations('Suggest.errors');
    const locale = useLocale();
    return useCallback((e: SuggestionError) => {
        const args = { max: '', min: '', ...e.args, until: e.args.until ? formatDate(String(e.args.until), 'long', locale) : '' };
        return t.has(e.code) ? t(e.code, args) : t('failed');
    }, [t, locale]);
}

export function ErrorNote({ error, className }: { error: SuggestionError; className?: string }) {
    const t = useTranslations('Suggest');
    const text = useErrorText();
    return (
        <div role="alert" className={cn('rounded-md border border-destructive/40 bg-destructive/10 px-3 py-2 text-sm text-destructive', className)}>
            {text(error)}{' '}
            {error.code === 'duplicate' && error.args.id && (
                <Link href={`/suggest/${error.args.id}`} className="font-medium underline underline-offset-4">{t('openFirst')}</Link>
            )}
        </div>
    );
}

export interface FieldInput {
    id: string;
    'aria-invalid'?: true;
    'aria-describedby'?: string;
}

/** A labelled input. `path` is what the server calls it in an error. */
export function Field({ path, label, hint, optional, className, group, children }: {
    path: string;
    label: string;
    hint?: React.ReactNode;
    optional?: boolean;
    className?: string;
    /** For several inputs under one label. */
    group?: boolean;
    children: (input: FieldInput) => React.ReactNode;
}) {
    const t = useTranslations('Suggest');
    const { id: form, error } = useForm();
    const text = useErrorText();
    const id = `${form}-${path.replaceAll('.', '-')}`;
    const wrong = error?.field === path;
    const described = [wrong && `${id}-error`, hint && `${id}-hint`].filter(Boolean).join(' ') || undefined;
    const title = <>{label}{optional && <span className="font-normal text-muted-foreground"> {t('optional')}</span>}</>;
    return (
        <div data-field={path} className={cn('grid min-w-0 content-start gap-2', className)}
            {...(group && { role: 'group', 'aria-labelledby': `${id}-label`, 'aria-describedby': described })}>
            {group ? <span id={`${id}-label`} className="text-sm font-medium leading-none">{title}</span> : <Label htmlFor={id}>{title}</Label>}
            {children({ id, 'aria-invalid': wrong || undefined, 'aria-describedby': described })}
            {wrong && <p id={`${id}-error`} className="text-sm text-destructive">{text(error)}</p>}
            {hint && <p id={`${id}-hint`} className="text-xs text-muted-foreground">{hint}</p>}
        </div>
    );
}

/** One choice out of a few, always visible. */
export function Choices<T extends string>({ name, value, options, onChange }: {
    name: string;
    value: T;
    options: { value: T; label: string }[];
    onChange: (value: T) => void;
}) {
    return (
        <div className="flex flex-wrap gap-2">
            {options.map(o => (
                <label key={o.value} className={cn(
                    'inline-flex min-h-11 cursor-pointer items-center rounded-md border px-3 text-sm transition-colors focus-within:ring-2 focus-within:ring-ring sm:min-h-9',
                    o.value === value ? 'border-primary bg-primary/10 font-medium text-primary' : 'bg-background hover:bg-muted',
                )}>
                    <input type="radio" name={name} className="sr-only" checked={o.value === value} onChange={() => onChange(o.value)} />
                    {o.label}
                </label>
            ))}
        </div>
    );
}

/** Optional parts, closed at first. */
export function More({ title, hint, open, children }: { title: string; hint?: string; open?: boolean; children: React.ReactNode }) {
    return (
        <details open={open} className="group rounded-md border">
            <summary className="flex min-h-11 cursor-pointer list-none items-center gap-2 px-3 py-2 text-sm font-medium [&::-webkit-details-marker]:hidden">
                <ChevronRight size={16} aria-hidden className="shrink-0 transition-transform group-open:rotate-90" />
                <span>{title}{hint && <span className="font-normal text-muted-foreground"> · {hint}</span>}</span>
            </summary>
            <div className="grid gap-4 border-t p-3 sm:p-4">{children}</div>
        </details>
    );
}

/** Brings the input at fault into view, whatever it is folded into. */
export function useFocusError(error: SuggestionError | null) {
    const ref = useRef<HTMLFormElement>(null);
    useEffect(() => {
        if (!error) return;
        const at = error.field && ref.current?.querySelector<HTMLElement>(`[data-field="${CSS.escape(error.field)}"]`);
        if (!at) return;
        for (let d = at.closest('details'); d; d = d.parentElement?.closest('details') ?? null) d.open = true;
        (at.querySelector<HTMLElement>('[data-focus]') ?? at.querySelector<HTMLElement>('input, textarea, select, button'))?.focus({ preventScroll: true });
        at.scrollIntoView({ block: 'center' });
    }, [error]);
    return ref;
}
