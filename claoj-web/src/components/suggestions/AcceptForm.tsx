'use client';

import { useMemo, useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { Check } from 'lucide-react';
import { toast } from 'sonner';
import { useAuth } from '@/components/providers/AuthProvider';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Select } from '@/components/ui/Select';
import api from '@/lib/api';
import { slugify } from '@/lib/lessons';
import { hasPerm } from '@/lib/permissions';
import { reviewApi, suggestionApi, suggestionError, type AcceptInput, type SuggestionDetail, type SuggestionError } from '@/lib/suggestions';
import { ErrorNote, Field, FormContext, useErrorText, useFocusError } from './form';

interface Row {
    code: string;
    name: string;
    points: string;
    pages: string;
}

/** A problem code made of a name: letters, digits and _, at most 32. */
export const codeOf = (name: string) => slugify(name).replace(/-/g, '_').slice(0, 32).replace(/_$/, '');

/** Codes that differ from each other, for the problems of one exam. */
export function codesOf(names: string[]): string[] {
    const out: string[] = [];
    for (const name of names) {
        const base = codeOf(name) || 'problem';
        let code = base;
        for (let n = 2; out.includes(code); n++) code = `${base.slice(0, 29)}_${n}`;
        out.push(code);
    }
    return out;
}

/** What the reviewer confirms before the site makes the drafts or the organization. */
export function AcceptForm({ detail, onDone }: { detail: SuggestionDetail; onDone: () => void }) {
    const t = useTranslations('Suggest');
    const text = useErrorText();
    const { user } = useAuth();
    const { problem, exam, organization, right } = detail.content;
    const drafts = !organization && !right;
    const [rows, setRows] = useState<Row[]>(() => {
        const problems = problem ? [problem] : exam?.problems ?? [];
        const codes = codesOf(problems.map(p => p.name));
        return problems.map((p, i) => ({ code: codes[i], name: p.name, points: '1', pages: '' }));
    });
    const [group, setGroup] = useState('');
    const [slug, setSlug] = useState(() => organization?.slug ?? (exam ? slugify(exam.name) : ''));
    const [category, setCategory] = useState(exam?.category_id ? String(exam.category_id) : exam?.category_name ? 'new' : '');
    const [newCategory, setNewCategory] = useState(exam?.category_name ?? '');
    const [allowProblems, setAllowProblems] = useState(!!organization?.problems);
    const [error, setError] = useState<SuggestionError | null>(null);
    const [busy, setBusy] = useState(false);
    const busyRef = useRef(false);
    const form = useFocusError(error);
    const canAddCategory = hasPerm(user, 'judge.publish_exam');
    const { data: groups } = useQuery({
        queryKey: ['problem-groups'],
        queryFn: async () => (await api.get<{ data: { id: number; name: string; full_name?: string }[] }>('/problem-groups?page_size=500')).data,
        enabled: drafts,
        staleTime: 300_000,
    });
    const { data: choices } = useQuery({ queryKey: ['exam-choices'], queryFn: suggestionApi.examChoices, enabled: !!exam, staleTime: 300_000 });
    const context = useMemo(() => ({ id: 'accept', error, files: {}, addFile: () => {}, busy: () => {} }), [error]);

    const set = (i: number, changes: Partial<Row>) => {
        setRows(now => now.map((r, j) => (i === j ? { ...r, ...changes } : r)));
        setError(null);
    };
    const accept = async (e: React.FormEvent) => {
        e.preventDefault();
        if (busyRef.current) return;
        busyRef.current = true;
        setBusy(true);
        setError(null);
        const problems = rows.map(r => ({ code: r.code.trim(), name: r.name.trim(), points: Number(r.points.replace(',', '.')) || 0, group_id: Number(group) || 0, pages: r.pages.trim() }));
        const wrongPoints = rows.findIndex((r, i) => !exam?.problems[i]?.existing && r.points.trim() !== '' && !(Number(r.points.replace(',', '.')) > 0));
        if (wrongPoints >= 0) {
            setError({ code: 'bad_points', field: exam ? `problems.${wrongPoints}.points` : 'points', args: {} });
            busyRef.current = false;
            setBusy(false);
            return;
        }
        const input: AcceptInput = { version: detail.version };
        if (problem) Object.assign(input, problems[0]);
        else if (exam) Object.assign(input, { slug, problems, ...(category === 'new' ? { new_category: newCategory } : { category_id: Number(category) || 0 }) });
        else if (organization) Object.assign(input, { slug, allow_problems: allowProblems });
        try {
            const { notes } = await reviewApi.accept(detail.suggestion.id, input);
            toast.success(t(notes.length ? 'review.acceptedNotes' : 'review.accepted'));
            onDone();
            window.scrollTo({ top: 0 });
        } catch (err) {
            const wrong = suggestionError(err);
            // A lone problem has no list to point into.
            setError(problem ? { ...wrong, field: wrong.code.includes('code') || wrong.code === 'files_exist' ? 'code' : wrong.field } : wrong);
            if (wrong.code === 'changed') {
                toast.error(text(wrong));
                onDone();
            }
        } finally {
            busyRef.current = false;
            setBusy(false);
        }
    };

    const problemFields = (i: number, at: string) => (
        <div className="grid grid-cols-[minmax(0,1fr)_5.5rem] gap-3">
            <Field path={`${at}code`} label={t('review.code')} className={exam ? '' : 'col-span-2'}>
                {input => <Input {...input} value={rows[i].code} maxLength={32} autoCapitalize="none" spellCheck={false} className="font-mono" onChange={e => set(i, { code: e.target.value })} />}
            </Field>
            {exam && (
                <Field path={`${at}pages`} label={t('review.pages')}>
                    {input => <Input {...input} value={rows[i].pages} placeholder="2-3" onChange={e => set(i, { pages: e.target.value })} />}
                </Field>
            )}
            <Field path={`${at}name`} label={t('fields.name')}>
                {input => <Input {...input} value={rows[i].name} maxLength={100} onChange={e => set(i, { name: e.target.value })} />}
            </Field>
            <Field path={`${at}points`} label={t('review.points')}>
                {input => <Input {...input} inputMode="decimal" value={rows[i].points} onChange={e => set(i, { points: e.target.value })} />}
            </Field>
        </div>
    );

    return (
        <FormContext.Provider value={context}>
            <form ref={form} onSubmit={accept} noValidate aria-labelledby="accept" className="space-y-4 rounded-md border bg-card p-4">
                <h2 id="accept" className="text-sm font-semibold">{t('review.accept')}</h2>
                <p className="text-xs text-muted-foreground">{t(right ? 'review.acceptRightHint' : organization ? 'review.acceptOrganizationHint' : 'review.acceptHint')}</p>
                {problem && problemFields(0, '')}
                {(exam || organization) && (
                    <Field path="slug" label={t('fields.slug')}>
                        {input => <Input {...input} value={slug} maxLength={organization ? 60 : 100} spellCheck={false} autoCapitalize="none" className="font-mono" onChange={e => { setSlug(e.target.value); setError(null); }} />}
                    </Field>
                )}
                {organization && (
                    <label className="flex min-h-11 cursor-pointer items-start gap-3 text-sm sm:min-h-0">
                        <input type="checkbox" className="mt-0.5 size-5 shrink-0 rounded sm:size-4" checked={allowProblems} onChange={e => setAllowProblems(e.target.checked)} />
                        <span>
                            <span className="block font-medium">{t('review.allowProblems')}</span>
                            <span className="text-xs text-muted-foreground">{t(organization.problems ? 'review.askedForProblems' : 'review.notAskedForProblems')}</span>
                        </span>
                    </label>
                )}
                {exam && (
                    <>
                        <Field path="category_id" label={t('fields.category')} hint={exam.category_name ? t('proposedCategory', { name: exam.category_name }) : undefined}>
                            {input => (
                                <>
                                    <Select {...input} value={category === 'new' && !canAddCategory ? '' : category} onChange={e => { setCategory(e.target.value); setError(null); }}>
                                        <option value="">{t('choose')}</option>
                                        {choices?.categories.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
                                        {canAddCategory && <option value="new">{t('newCategory')}</option>}
                                    </Select>
                                    {category === 'new' && canAddCategory && (
                                        <Input value={newCategory} maxLength={100} aria-label={t('fields.newCategory')} onChange={e => { setNewCategory(e.target.value); setError(null); }} />
                                    )}
                                </>
                            )}
                        </Field>
                        <p className="text-xs text-muted-foreground">{t('review.pagesHint')}</p>
                        <ol className="space-y-3">
                            {exam.problems.map((p, i) => (
                                <li key={i} className="space-y-3 rounded-md border p-3">
                                    <h3 className="text-sm font-medium [overflow-wrap:anywhere]">{t('problemN', { n: i + 1 })}{p.existing && ` · ${p.existing} (${t('alreadyHere')})`}</h3>
                                    {!p.existing && problemFields(i, `problems.${i}.`)}
                                </li>
                            ))}
                        </ol>
                    </>
                )}
                {drafts && (
                    <Field path="group_id" label={t('review.group')}>
                        {input => (
                            <Select {...input} value={group} onChange={e => setGroup(e.target.value)}>
                                <option value="">{t('review.defaultGroup')}</option>
                                {groups?.data.map(g => <option key={g.id} value={g.id}>{g.full_name || g.name}</option>)}
                            </Select>
                        )}
                    </Field>
                )}
                {error && <ErrorNote error={error} />}
                <Button type="submit" loading={busy} disabled={busy}>{!busy && <Check size={16} aria-hidden />}{t(busy ? 'review.accepting' : right ? 'review.acceptRight' : organization ? 'review.acceptOrganization' : 'review.acceptDraft')}</Button>
            </form>
        </FormContext.Provider>
    );
}
