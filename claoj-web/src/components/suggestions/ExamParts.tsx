'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';
import { ArrowDown, ArrowUp, Plus, Trash2, X } from 'lucide-react';
import { EntityPicker } from '@/components/admin/EntityPicker';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import { Textarea } from '@/components/ui/Textarea';
import { searchVisibleProblems } from '@/lib/publicSearch';
import { emptyExamProblem, matchGroups, suggestionApi, type ExamDraft, type ExamProblemDraft, type SuggestionFile } from '@/lib/suggestions';
import { FileField } from './FileField';
import { Field, More, useForm } from './form';
import { ProblemParts } from './ProblemParts';

const MAX_PROBLEMS = 30;

export function ExamParts({ value, set }: {
    value: ExamDraft;
    set: (changes: Partial<ExamDraft> | ((e: ExamDraft) => Partial<ExamDraft>)) => void;
}) {
    const t = useTranslations('Suggest');
    const { files } = useForm();
    const { data: choices, isError } = useQuery({ queryKey: ['exam-choices'], queryFn: suggestionApi.examChoices, staleTime: 300_000 });
    const groups = (value.tests.file && files[value.tests.file]?.report.groups) || [];
    const newCategory = value.category_name !== undefined;

    const setProblem = (key: string) => (changes: Partial<ExamProblemDraft> | ((p: ExamProblemDraft) => Partial<ExamProblemDraft>)) =>
        set(e => ({ problems: e.problems.map(p => (p.key === key ? { ...p, ...(typeof changes === 'function' ? changes(p) : changes) } : p)) }));
    const move = (i: number, by: 1 | -1) => set(e => {
        const problems = [...e.problems];
        [problems[i], problems[i + by]] = [problems[i + by], problems[i]];
        return { problems };
    });
    const add = () => set(e => {
        const added = emptyExamProblem(e.problems.at(-1)?.points);
        const folder = matchGroups([...e.problems, added], groups).at(-1);
        return { problems: [...e.problems, { ...added, folder }] };
    });
    // Tests for several problems: match them, or make the list from them when it is still empty.
    const takeTests = (file: SuggestionFile) => {
        const found = file.report.groups ?? [];
        if (!found.length) return;
        set(e => {
            const own = e.problems.filter(p => !p.existing);
            if (e.problems.every(p => !p.name.trim() && !p.existing)) {
                return { problems: found.slice(0, MAX_PROBLEMS).map((g, i) => ({ ...(e.problems[i] ?? emptyExamProblem(e.problems.at(-1)?.points)), name: g.name, folder: g.folder })) };
            }
            const matched = matchGroups(own.map(p => ({ name: p.name })), found);
            return { problems: e.problems.map(p => (p.existing ? p : { ...p, folder: matched[own.indexOf(p)] })) };
        });
    };

    return (
        <>
            <div className="grid gap-4 sm:grid-cols-2">
                <Field path="name" label={t('fields.examName')} className="sm:col-span-2">
                    {input => <Input {...input} value={value.name} maxLength={150} placeholder={t('hints.examName')} onChange={e => set({ name: e.target.value })} />}
                </Field>
                <Field path="date" label={t('fields.date')}>
                    {input => <Input {...input} type="date" min="1980-01-01" max="2100-12-31" value={value.date} onChange={e => set({ date: e.target.value })} />}
                </Field>
                <Field path="category" label={t('fields.category')} hint={isError ? t('hints.categoryFailed') : undefined}>
                    {input => (
                        <>
                            <Select {...input} value={newCategory ? 'new' : value.category_id || ''} onChange={e => set(
                                e.target.value === 'new' ? { category_id: undefined, category_name: '' } : { category_id: Number(e.target.value) || undefined, category_name: undefined },
                            )}>
                                <option value="">{t('choose')}</option>
                                {choices?.categories.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
                                <option value="new">{t('newCategory')}</option>
                            </Select>
                            {newCategory && (
                                <Input data-focus aria-invalid={input['aria-invalid']} value={value.category_name} maxLength={100} aria-label={t('fields.newCategory')} placeholder={t('fields.newCategory')}
                                    onChange={e => set({ category_name: e.target.value })} />
                            )}
                        </>
                    )}
                </Field>
            </div>

            <FileField path="paper" label={t('fields.paper')} kind="pdf" value={value.paper} onChange={paper => set({ paper })} />

            <Field path="problems" label={t('fields.problems')} group>
                {() => (
                    <>
                        <ol className="grid gap-3">
                            {value.problems.map((p, i) => (
                                <ExamProblem key={p.key} value={p} index={i} count={value.problems.length} set={setProblem(p.key)} move={by => move(i, by)}
                                    remove={() => set(e => ({ problems: e.problems.filter(q => q.key !== p.key) }))}
                                    folders={groups} />
                            ))}
                        </ol>
                        {value.problems.length < MAX_PROBLEMS && (
                            <Button type="button" variant="outline" className="justify-self-start" onClick={add}><Plus size={16} aria-hidden />{t('addProblem')}</Button>
                        )}
                    </>
                )}
            </Field>

            <FileField path="tests" label={t('fields.allTests')} kind="archive" optional value={value.tests} onFile={takeTests}
                onChange={tests => set(e => ({ tests, problems: tests.file ? e.problems : e.problems.map(p => ({ ...p, folder: undefined })) }))} hint={t('hints.allTests')} />

            <Field path="note" label={t('fields.note')} optional>
                {input => <Textarea {...input} rows={2} value={value.note ?? ''} placeholder={t('hints.note')} onChange={e => set({ note: e.target.value })} />}
            </Field>
        </>
    );
}

function ExamProblem({ value: p, index, count, set, move, remove, folders }: {
    value: ExamProblemDraft;
    index: number;
    count: number;
    set: (changes: Partial<ExamProblemDraft> | ((p: ExamProblemDraft) => Partial<ExamProblemDraft>)) => void;
    move: (by: 1 | -1) => void;
    remove: () => void;
    folders: { name: string; folder: string; tests: number }[];
}) {
    const t = useTranslations('Suggest');
    const { id } = useForm();
    const at = `problems.${index}.`;
    const title = t('problemN', { n: index + 1 });
    const linked = p.existing !== undefined;
    return (
        <li className="grid gap-3 rounded-md border p-3 sm:p-4">
            <div className="flex items-center gap-1">
                <h3 className="flex-1 text-sm font-semibold">{title}</h3>
                <Button type="button" variant="ghost" size="icon" disabled={index === 0} aria-label={t('moveUp', { title })} onClick={() => move(-1)}><ArrowUp size={16} /></Button>
                <Button type="button" variant="ghost" size="icon" disabled={index === count - 1} aria-label={t('moveDown', { title })} onClick={() => move(1)}><ArrowDown size={16} /></Button>
                <Button type="button" variant="ghost" size="icon" className="text-destructive" disabled={count === 1} aria-label={t('removeNamed', { name: title })} onClick={remove}><Trash2 size={16} /></Button>
            </div>
            <div className="grid grid-cols-[minmax(0,1fr)_6rem] gap-3">
                {linked && !p.existing ? (
                    <div data-field={`${at}existing`} className="min-w-0">
                        <EntityPicker id={`${id}-existing-${p.key}`} label={t('fields.existing')} value={[]} single queryKey="visible-problems" search={searchVisibleProblems}
                            onChange={(_, picked) => { if (picked) set({ existing: picked.label, name: picked.detail ?? '' }); }} />
                    </div>
                ) : linked ? (
                    <Field path={`${at}existing`} label={t('fields.existing')} group>
                        {() => (
                            <div className="flex min-h-11 items-center gap-2 rounded-md border px-3 text-sm sm:min-h-9">
                                <span className="min-w-0 flex-1 [overflow-wrap:anywhere]"><span className="font-mono">{p.existing}</span>{p.name && ` — ${p.name}`}</span>
                                <Button type="button" variant="ghost" size="icon" className="-mr-3 shrink-0" aria-label={t('removeNamed', { name: p.existing! })} onClick={() => set({ existing: '', name: '' })}><X size={16} /></Button>
                            </div>
                        )}
                    </Field>
                ) : (
                    <Field path={`${at}name`} label={t('fields.name')}>
                        {input => <Input {...input} value={p.name} maxLength={100} onChange={e => set({ name: e.target.value })} />}
                    </Field>
                )}
                <Field path={`${at}points`} label={t('fields.points')}>
                    {input => <Input {...input} inputMode="decimal" value={p.points} onChange={e => set({ points: e.target.value })} />}
                </Field>
            </div>
            <label className="flex min-h-11 cursor-pointer items-center gap-2 text-sm sm:min-h-0">
                <input type="checkbox" className="h-4 w-4 accent-primary" checked={linked} onChange={e => set({ existing: e.target.checked ? '' : undefined })} />
                {t('alreadyHere')}
            </label>
            {!linked && folders.length > 0 && !p.archive.file && !p.archive.link && (
                <Field path={`${at}folder`} label={t('fields.folder')}>
                    {input => (
                        <Select {...input} value={p.folder ?? ''} onChange={e => set({ folder: e.target.value })}>
                            <option value="">{t('noFolder')}</option>
                            {folders.map(g => <option key={g.folder} value={g.folder}>{t('folderTests', { name: g.name, count: g.tests })}</option>)}
                        </Select>
                    )}
                </Field>
            )}
            {!linked && (
                <More title={t('moreProblem')} hint={t('moreProblemHint')}>
                    <ProblemParts value={p} set={set as React.ComponentProps<typeof ProblemParts>['set']} at={at} modes={['paper', 'pdf', 'text', 'package']} />
                </More>
            )}
        </li>
    );
}
