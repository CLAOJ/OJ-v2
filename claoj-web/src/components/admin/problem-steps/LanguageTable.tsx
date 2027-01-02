'use client';

import { useState } from 'react';
import type { UseFormReturn } from 'react-hook-form';
import { useTranslations } from 'next-intl';
import { cn } from '@/lib/utils';
import { NO_OWN_LIMIT, ownLimitWrong, type OwnLimit } from '@/lib/adminForms';
import { FieldError, errorProps } from '../FormErrorList';
import type { ProblemFormData } from '../ProblemForm';
import { Fold, inputClass } from './Fold';

interface Language { id: number; name: string; key: string }

/** The allowed languages, each with the limits that are its own. Empty boxes follow the problem. */
export function LanguageTable({ form, languages, limits, saved }: {
    form: UseFormReturn<ProblemFormData>;
    languages: Language[];
    /** False: who may not set own limits, or a problem that is not stored yet. */
    limits: boolean;
    saved?: Record<number, OwnLimit>;
}) {
    const t = useTranslations('Admin.problemSteps.languages');
    const tCommon = useTranslations('Common');
    const { watch, setValue, formState: { errors, isSubmitted } } = form;
    const [search, setSearch] = useState('');
    const allowed = watch('allowed_lang_ids') ?? [];
    const own = watch('language_limits') ?? {};
    const all = languages.length > 0 && languages.every(l => allowed.includes(l.id));
    const withOwn = languages.filter(l => allowed.includes(l.id) && (own[l.id]?.time || own[l.id]?.memory)).map(l => l.name);
    const shown = languages.filter(l => l.name.toLowerCase().includes(search.trim().toLowerCase()));
    const message = errors.language_limits?.message as string | undefined;

    const allow = (ids: number[]) => setValue('allowed_lang_ids', ids);
    const set = (id: number, change: Partial<OwnLimit>) =>
        setValue('language_limits', { ...own, [id]: { ...NO_OWN_LIMIT, ...own[id], ...change } }, { shouldValidate: isSubmitted });

    return (
        <Fold
            title={t(limits ? 'titleOwn' : 'title')}
            set={t('allowed', { count: allowed.length, total: languages.length }) + (limits && withOwn.length > 0 ? ` · ${t('own', { names: withOwn.join(', ') })}` : '')}
        >
            <div className="flex flex-wrap items-center gap-x-4 gap-y-2">
                {limits && <p className="min-w-0 flex-1 basis-60 text-sm text-muted-foreground">{t('hint')}</p>}
                {languages.length > 10 && (
                    <input type="search" aria-label={t('search')} placeholder={t('search')} value={search} onChange={e => setSearch(e.target.value)} className={cn(inputClass, 'sm:w-56')} />
                )}
                <button
                    type="button"
                    onClick={() => allow(all ? [] : languages.map(l => l.id))}
                    disabled={languages.length === 0}
                    className="min-h-10 text-sm font-medium text-primary hover:underline disabled:opacity-50"
                >
                    {all ? tCommon('deselectAll') : tCommon('selectAll')}
                </button>
            </div>
            <FieldError id="language-limits" message={message} />
            {limits && (
                <div aria-hidden className="hidden grid-cols-[minmax(0,1fr)_8rem_8rem_9rem] gap-3 text-xs font-medium text-muted-foreground sm:grid">
                    <span>{t('name')}</span><span>{t('time')}</span><span>{t('memory')}</span><span />
                </div>
            )}
            <ul id="allowed-languages" aria-label={t('title')} className={cn('!mt-2', limits ? 'divide-y' : 'grid gap-x-4 sm:grid-cols-2 lg:grid-cols-3')}>
                {shown.map(({ id, name }) => {
                    const on = allowed.includes(id);
                    const limit = own[id] ?? NO_OWN_LIMIT;
                    const wrong = message ? ownLimitWrong(limit, saved?.[id]) : undefined;
                    const box = (kind: 'time' | 'memory', common: number) => (
                        <label className="min-w-0">
                            <span className="text-xs text-muted-foreground sm:sr-only">{t(kind)}<span className="sr-only"> {name}</span></span>
                            <input
                                id={`own-${kind}-${id}`}
                                type="text"
                                inputMode="decimal"
                                disabled={!on}
                                value={limit[kind]}
                                placeholder={String(common)}
                                onChange={e => set(id, { [kind]: e.target.value.replace(',', '.') })}
                                {...errorProps('language-limits', wrong === kind ? message : undefined)}
                                className={cn(inputClass, 'tabular-nums disabled:opacity-50')}
                            />
                        </label>
                    );
                    return (
                        <li key={id} className={cn(limits && 'grid grid-cols-2 items-center gap-x-3 gap-y-2 py-2 sm:grid-cols-[minmax(0,1fr)_8rem_8rem_9rem]')}>
                            <label className="flex min-h-10 min-w-0 cursor-pointer items-center gap-2.5 max-sm:col-span-2">
                                <input type="checkbox" className="h-5 w-5 shrink-0 rounded" checked={on} onChange={e => allow(e.target.checked ? [...allowed, id] : allowed.filter(l => l !== id))} />
                                <span className="min-w-0 break-words text-sm">{name}</span>
                            </label>
                            {limits && <>
                                {box('time', watch('time_limit'))}
                                {box('memory', watch('memory_limit'))}
                                {on && (limit.time || limit.memory) ? (
                                    <button type="button" onClick={() => set(id, NO_OWN_LIMIT)} className="min-h-10 text-left text-xs font-medium text-primary hover:underline max-sm:col-span-2">
                                        {t('useCommon')}<span className="sr-only"> {name}</span>
                                    </button>
                                ) : <span className="max-sm:hidden" />}
                            </>}
                        </li>
                    );
                })}
            </ul>
        </Fold>
    );
}
