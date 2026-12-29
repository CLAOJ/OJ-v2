'use client';

import { useRef } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { FileText, LayoutTemplate } from 'lucide-react';
import { toast } from 'sonner';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { MarkdownEditor } from '@/components/common/MarkdownEditor';
import { Button } from '@/components/ui/Button';
import { Select } from '@/components/ui/Select';
import { TagSelect } from '@/components/ui/TagSelect';
import { Textarea } from '@/components/ui/Textarea';
import api from '@/lib/api';
import { byteLength, MAX_STATEMENT, type ProblemDraft, type StatementMode, type SuggestionFile } from '@/lib/suggestions';
import { FileField } from './FileField';
import { Choices, Field, More, useForm } from './form';

export const useProblemTypes = () => useQuery({
    queryKey: ['problem-types'],
    queryFn: async () => (await api.get<{ data: { id: number; full_name: string }[] }>('/problem-types?page_size=500')).data,
    staleTime: 300_000,
});

export const useLanguages = () => useQuery({
    queryKey: ['suggestion-languages'],
    queryFn: async () => (await api.get<{ data: { key: string; name: string }[] }>('/languages')).data.data,
    staleTime: 300_000,
});

/** Statement, tests and the optional parts of one problem. */
export function ProblemParts({ value, set, at = '', modes }: {
    value: ProblemDraft;
    set: (changes: Partial<ProblemDraft> | ((p: ProblemDraft) => Partial<ProblemDraft>)) => void;
    /** Start of its field names, such as "problems.2.". */
    at?: string;
    modes: StatementMode[];
}) {
    const t = useTranslations('Suggest');
    const { id } = useForm();
    const { data: types } = useProblemTypes();
    const { data: languages } = useLanguages();
    const markdown = useRef<HTMLInputElement>(null);
    const confirm = useConfirm();
    const text = value.statement ?? '';

    const takeName = (file: SuggestionFile) => {
        if (file.report.package && file.report.name) set(p => (p.name.trim() ? {} : { name: file.report.name }));
    };
    const readMarkdown = async (file: File) => {
        const read = await file.slice(0, MAX_STATEMENT + 1).text();
        // A PDF or another file that is not text.
        if (read.startsWith('%PDF') || read.includes('\0')) {
            toast.error(t('errors.bad_file_text'));
            return;
        }
        if (text.trim() && !(await confirm(t('replaceText'), { variant: 'warning', confirmText: t('replace') }))) return;
        set({ statement: read });
    };

    return (
        <>
            <Field path={`${at}statement`} label={t('fields.statement')} group>
                {({ id: field, ...aria }) => (
                    <div className="grid gap-3">
                        <Choices name={`${id}-${at}mode`} value={value.mode} onChange={mode => set({ mode })}
                            options={modes.map(mode => ({ value: mode, label: t(`modes.${mode}`) }))} />
                        {value.mode === 'paper' && <p className="text-xs text-muted-foreground">{t('hints.paperMode')}</p>}
                        {value.mode === 'pdf' && (
                            <FileField path={`${at}statement_file`} label={t('fields.statementPdf')} kind="pdf" value={value.statement_file}
                                onChange={statement_file => set({ statement_file })} />
                        )}
                        {value.mode === 'text' && (
                            <div className="grid gap-2">
                                <div className="flex flex-wrap gap-2">
                                    <Button type="button" variant="outline" size="sm" onClick={() => set(p => ({ statement: p.statement?.trim() ? `${p.statement}\n\n${t('template')}` : t('template') }))}>
                                        <LayoutTemplate size={16} aria-hidden />{t('insertTemplate')}
                                    </Button>
                                    <Button type="button" variant="outline" size="sm" onClick={() => markdown.current?.click()}>
                                        <FileText size={16} aria-hidden />{t('openMarkdown')}
                                    </Button>
                                    <input ref={markdown} type="file" accept=".md,.markdown,.txt,text/markdown,text/plain" className="sr-only" tabIndex={-1} aria-hidden
                                        onChange={e => {
                                            const file = e.target.files?.[0];
                                            e.target.value = '';
                                            if (file) readMarkdown(file);
                                        }} />
                                </div>
                                <MarkdownEditor value={text} onChange={statement => set({ statement })} rows={12} placeholder={t('hints.statementText')}
                                    textareaProps={{ id: field, 'aria-label': t('fields.statement'), ...aria }} />
                                {byteLength(text) > MAX_STATEMENT && <p role="alert" className="text-sm text-destructive">{t('errors.too_long', { max: MAX_STATEMENT })}</p>}
                            </div>
                        )}
                        {value.mode === 'package' && (
                            <FileField path={`${at}archive`} label={t('fields.package')} kind="archive" value={value.archive}
                                onChange={archive => set({ archive })} onFile={takeName} hint={t('hints.package')} />
                        )}
                    </div>
                )}
            </Field>

            <More title={t('more')} hint={t(value.mode === 'package' ? 'moreHintPackage' : 'moreHint')}>
                {value.mode !== 'package' && (
                    <FileField path={`${at}archive`} label={t('fields.tests')} kind="archive" value={value.archive}
                        onChange={archive => set({ archive })} onFile={takeName} hint={t('hints.tests')} />
                )}
                <Field path={`${at}types`} label={t('fields.types')}>
                    {({ id: field, ...aria }) => (
                        <TagSelect id={field} errorId={aria['aria-describedby']} value={value.types ?? []} onChange={ids => set({ types: ids })}
                            options={(types?.data ?? []).map(x => ({ id: x.id, label: x.full_name }))}
                            placeholder={t('hints.types')} removeLabel={label => t('removeNamed', { name: label })} />
                    )}
                </Field>
                <Field path={`${at}solution`} label={t('fields.solution')}>
                    {input => <Textarea {...input} rows={4} value={value.solution ?? ''} placeholder={t('hints.solution')} onChange={e => set({ solution: e.target.value })} />}
                </Field>
                <div className="grid gap-4 sm:grid-cols-[minmax(0,1fr)_12rem]">
                    <Field path={`${at}code`} label={t('fields.code')}>
                        {input => (
                            <Textarea {...input} rows={6} spellCheck={false} className="font-mono" value={value.code ?? ''}
                                onChange={e => set(p => ({ code: e.target.value, language: p.language || (languages?.find(l => l.key === 'CPP17') ?? languages?.[0])?.key }))} />
                        )}
                    </Field>
                    <Field path={`${at}language`} label={t('fields.language')}>
                        {input => (
                            <Select {...input} value={value.language ?? ''} onChange={e => set({ language: e.target.value })}>
                                <option value="">{t('choose')}</option>
                                {languages?.map(l => <option key={l.key} value={l.key}>{l.name}</option>)}
                            </Select>
                        )}
                    </Field>
                </div>
                <Field path={`${at}note`} label={t('fields.note')}>
                    {input => <Textarea {...input} rows={2} value={value.note ?? ''} placeholder={t('hints.note')} onChange={e => set({ note: e.target.value })} />}
                </Field>
            </More>
        </>
    );
}
