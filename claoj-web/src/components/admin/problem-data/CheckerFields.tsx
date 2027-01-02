'use client';

import { useState, type ReactNode } from 'react';
import { useTranslations } from 'next-intl';
import { ChevronDown, Info } from 'lucide-react';
import { Select } from '@/components/ui/Select';
import { extensionOf, FIELDS, languagesFor, MAX_PRECISION, otherOptions, parseArgs, setOption, type Args, type GradingOptions } from '@/lib/graderArgs';
import { FieldError, errorProps } from '../FormErrorList';
import { inputClass } from '../problem-steps/Fold';

export const labelClass = 'block text-sm font-medium mb-2';
export const hintClass = 'text-xs text-muted-foreground mt-1';

interface ArgsProps {
    /** The options as JSON text; `saved` is how they are stored. */
    text: string;
    saved: string;
    onText: (text: string) => void;
}

/** The fields keep their last values while the text in the advanced box is not valid. */
function useArgs(text: string): { args: Args; valid: boolean } {
    const parsed = parseArgs(text);
    const [last, setLast] = useState({ text, args: parsed ?? {} });
    if (parsed && last.text !== text) setLast({ text, args: parsed });
    return { args: parsed ?? last.args, valid: !!parsed };
}

/** The language and the kind of a program of the setter, beside its file. */
export function ProgramFields({ id, file, options, interactor, text, saved, onText, children }: ArgsProps & {
    id: string;
    /** The name of the chosen file, or else of the stored one. */
    file: string;
    options: GradingOptions;
    interactor?: boolean;
    /** The field for the file. */
    children: ReactNode;
}) {
    const t = useTranslations('Admin.problemData');
    const { args, valid } = useArgs(text);
    const fitting = languagesFor(file, options.languages, !!interactor);
    const python = extensionOf(file) === '.py';
    const first = python && interactor ? 'PY3' : 'CPP17';
    const language = typeof args.lang === 'string' ? args.lang : first;
    const kind = typeof args.type === 'string' ? args.type : 'default';
    const kinds = interactor ? options.interactor_kinds : options.kinds;
    const known = options.languages.find(l => l.key === language);
    return (
        <div className="grid items-start gap-4 sm:grid-cols-2">
            <div className="sm:col-span-2">{children}</div>
            <div>
                <label htmlFor={`${id}-language`} className={labelClass}>{t('languageLabel')}</label>
                {python && !interactor ? (
                    <Select id={`${id}-language`} busy="Python" aria-describedby={`${id}-language-hint`} />
                ) : (
                    <Select id={`${id}-language`} value={language} disabled={!valid || (fitting.length === 1 && fitting[0].key === language)}
                        aria-describedby={`${id}-language-hint`}
                        onChange={e => onText(setOption(text, 'lang', e.target.value, saved, first))}>
                        {!fitting.some(l => l.key === language) && <option value={language}>{known ? known.name : t('notOffered', { value: language })}</option>}
                        {fitting.map(l => <option key={l.key} value={l.key}>{l.name}</option>)}
                    </Select>
                )}
                <p id={`${id}-language-hint`} className={hintClass}>{t(python && !interactor ? 'pythonInside' : 'languageHint')}</p>
            </div>
            {!(python && !interactor) && (
                <div>
                    <label htmlFor={`${id}-kind`} className={labelClass}>{t('kindLabel')}</label>
                    <Select id={`${id}-kind`} value={kind} disabled={!valid} aria-describedby={`${id}-kind-hint`}
                        onChange={e => onText(setOption(text, 'type', e.target.value, saved, 'default'))}>
                        {!kinds.includes(kind) && <option value={kind}>{t('notOffered', { value: kind })}</option>}
                        {kinds.map(k => <option key={k} value={k}>{t(`kinds.${k}`)}</option>)}
                    </Select>
                    <p id={`${id}-kind-hint`} className={hintClass}>{kinds.includes(kind) ? t(`kindHints.${kind}`) : ''}</p>
                </div>
            )}
        </div>
    );
}

/** The one option that a built-in comparison takes, if it takes one. */
export function OptionField({ checker, text, saved, onText, onWrong }: ArgsProps & { checker: string; onWrong: (wrong: boolean) => void }) {
    const t = useTranslations('Admin.problemData');
    const { args, valid } = useArgs(text);
    const [typed, setTyped] = useState<{ value: string; text: string } | null>(null);
    const [name, standard] = Object.entries(FIELDS[checker] ?? {})[0] ?? [];
    if (!name || checker === 'bridged') return null;
    const set = (value: unknown) => onText(setOption(text, name, value, saved, standard));

    if (name === 'precision') {
        const shown = typed?.text === text ? typed.value : String(args.precision ?? '');
        const wrong = shown !== '' && !(/^\d{1,2}$/.test(shown) && Number(shown) <= MAX_PRECISION);
        const message = wrong ? t('precisionWrong', { max: MAX_PRECISION }) : undefined;
        return (
            <div>
                <label htmlFor="checker-precision" className={labelClass}>{t('precisionLabel')}</label>
                <input id="checker-precision" inputMode="numeric" className={`${inputClass} sm:w-40`} value={shown} placeholder={String(standard)} disabled={!valid}
                    {...errorProps('checker-precision', message)}
                    onChange={e => {
                        const next = e.target.value.trim();
                        const ok = next === '' || (/^\d{1,2}$/.test(next) && Number(next) <= MAX_PRECISION);
                        setTyped(ok ? null : { value: next, text });
                        onWrong(!ok);
                        if (ok) set(next === '' ? undefined : Number(next));
                    }} />
                <FieldError id="checker-precision" message={message} />
                <p className={hintClass}>{t('precisionHint')}</p>
            </div>
        );
    }
    if (name === 'split_on') {
        return (
            <div>
                <label htmlFor="checker-split" className={labelClass}>{t('splitLabel')}</label>
                <Select id="checker-split" className="sm:w-64" value={String(args.split_on ?? standard)} disabled={!valid} onChange={e => set(e.target.value)}>
                    {!['lines', 'whitespace'].includes(String(args.split_on ?? standard)) && <option value={String(args.split_on)}>{t('notOffered', { value: String(args.split_on) })}</option>}
                    <option value="lines">{t('splitLines')}</option>
                    <option value="whitespace">{t('splitWords')}</option>
                </Select>
            </div>
        );
    }
    return (
        <label className="flex min-h-10 cursor-pointer items-center gap-2">
            <input type="checkbox" className="h-5 w-5 rounded" checked={!!(args[name] ?? standard)} disabled={!valid} onChange={e => set(e.target.checked)} />
            <span className="text-sm">{t(name === 'pe_allowed' ? 'namesSpacing' : 'skipsEmptyLines')}</span>
        </label>
    );
}

/** All options as JSON, folded: nothing above needs it. */
export function AdvancedArgs({ id, label, fields, text, onText }: Omit<ArgsProps, 'saved'> & {
    id: string;
    label: string;
    /** The options that have a field above. */
    fields?: Args;
}) {
    const t = useTranslations('Admin.problemData');
    const args = parseArgs(text);
    const others = otherOptions(args ?? {}, fields);
    const message = args ? undefined : t('argsInvalid');
    return (
        <details className="group/args">
            <summary className="flex min-h-10 cursor-pointer list-none flex-wrap items-center gap-x-2 text-sm font-medium [&::-webkit-details-marker]:hidden">
                <ChevronDown size={16} aria-hidden className="-rotate-90 text-muted-foreground transition-transform group-open/args:rotate-0 motion-reduce:transition-none" />
                {t('advanced')}
                {message && <span className="font-normal text-destructive group-open/args:hidden">{message}</span>}
                {others.length > 0 && <span className="inline-flex items-center gap-1 font-normal text-muted-foreground"><Info size={14} aria-hidden />{t('otherOptions', { list: others.join(', ') })}</span>}
            </summary>
            <div className="mt-2">
                <label htmlFor={id} className={labelClass}>{label}</label>
                <textarea id={id} rows={2} spellCheck={false} autoCapitalize="none" className={`${inputClass} font-mono text-sm`} value={text} placeholder="{}"
                    {...errorProps(id, message)} onChange={e => onText(e.target.value)} />
                <FieldError id={id} message={message} />
                <p className={hintClass}>{t('advancedHint')}</p>
            </div>
        </details>
    );
}
