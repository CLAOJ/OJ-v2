'use client';

import { useEffect, useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQueryClient } from '@tanstack/react-query';
import { ArrowDown, ArrowUp, X } from 'lucide-react';
import { toast } from 'sonner';
import { EntityPicker, type EntityOption } from '@/components/admin/EntityPicker';
import Markdown from '@/components/common/Markdown';
import { MarkdownEditor } from '@/components/common/MarkdownEditor';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
import { useLeaveGuard } from '@/hooks/useLeaveGuard';
import {
    adminExamApi, moveExamProblem, withDays,
    type AdminExam, type AdminExamProblem, type ExamChoices, type ExamFields, type ExamInput, type ExamListItem, type ExamSuggestion,
} from '@/lib/exams';
import { slugify } from '@/lib/lessons';
import { searchVisibleProblems } from '@/lib/publicSearch';
import { Link, useRouter } from '@/navigation';

/** The form's state: what may still be empty is null. */
interface Draft extends Omit<ExamFields, 'category_id' | 'year' | 'cutoffs'> {
    category_id: number | null;
    year: number | null;
    cutoffs: { name: string; score: number | null }[];
    problems: AdminExamProblem[];
}

const FIELDS = ['name', 'slug', 'category_id', 'year', 'date', 'scope', 'place', 'duration', 'source', 'note', 'original_count', 'problems', 'max_score', 'cutoffs'];

function toDraft(exam: AdminExam | null): Draft {
    return {
        name: exam?.name ?? '',
        slug: exam?.slug ?? '',
        category_id: exam?.category_id ?? null,
        year: exam?.year ?? null,
        date: exam?.date ?? null,
        scope: exam?.scope ?? '',
        place: exam?.place ?? '',
        duration: exam?.duration ?? null,
        source: exam?.source ?? '',
        note: exam?.note ?? '',
        original_count: exam?.original_count ?? null,
        cutoffs: exam?.cutoffs ?? [],
        is_public: exam?.is_public ?? false,
        problems: exam?.problems ?? [],
    };
}

/** A new exam from a suggestion, or the exam with the suggested problems added. */
function withSuggestion(draft: Draft, s: ExamSuggestion): Draft {
    const added = s.problems.filter(p => !draft.problems.some(q => q.problem_id === p.problem_id));
    const problems = [...draft.problems, ...added];
    const all = { ...draft, problems: withDays(problems, problems.some(p => p.day > 0)) };
    // Full, by its own count: that number is what has to give way.
    if (all.original_count !== null && all.original_count < problems.length) all.original_count = problems.length;
    if (s.exam) return all;
    return { ...all, name: s.name, slug: slugify(s.name), category_id: s.category_id, year: s.year, scope: s.scope, place: s.place };
}

interface ExamFormProps extends ExamChoices {
    /** null for a new exam. */
    exam: AdminExam | null;
    /** Fills the form in; nothing is saved until the editor does. */
    suggestion?: ExamSuggestion;
    canPublish: boolean;
}

export function ExamForm({ exam, suggestion, canPublish, categories, places }: ExamFormProps) {
    const t = useTranslations('Admin');
    const router = useRouter();
    const queryClient = useQueryClient();
    const [draft, setDraft] = useState<Draft>(() => (suggestion ? withSuggestion(toDraft(exam), suggestion) : toDraft(exam)));
    const [slugFollows, setSlugFollows] = useState(!exam);
    const [saved, setSaved] = useState(() => JSON.stringify(toDraft(exam)));
    // Once public, only a publisher may change it. As last saved, not as ticked.
    const [live, setLive] = useState(!!exam?.is_public);
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<{ message: string; field?: string; status?: number } | null>(null);
    const version = useRef(exam?.version ?? 0);
    const savingRef = useRef(false);
    const focusId = useRef<string | null>(null);
    const locked = live && !canPublish;
    useLeaveGuard(!locked && JSON.stringify(draft) !== saved, t('lessons.leaveConfirm'));

    // A moved or removed row takes the focus with it; put it back.
    useEffect(() => {
        if (focusId.current) document.getElementById(focusId.current)?.focus();
        focusId.current = null;
    }, [draft.problems]);

    const set = (changes: Partial<Draft>) => setDraft(d => ({ ...d, ...changes }));
    const number = (value: string) => (value === '' ? null : Number(value));
    const hasDays = draft.problems.some(p => p.day > 0);
    // Allowed: the year is the one in the exam's name, and an olympiad may be held late in the year before.
    const heldIn = Number(draft.date?.slice(0, 4));
    const otherYear = !!heldIn && draft.year !== null && draft.year >= 1980 && heldIn !== draft.year;
    const lastDay = draft.problems.at(-1)?.day ?? 0;

    const addProblem = (_: number[], picked?: EntityOption) => {
        if (!picked || draft.problems.some(p => p.problem_id === picked.id)) return;
        set({ problems: [...draft.problems, { problem_id: picked.id, code: picked.label, name: picked.detail ?? '', day: lastDay }] });
    };
    const setMaxScore = (id: number, max_score: number | null) =>
        set({ problems: draft.problems.map(p => (p.problem_id === id ? { ...p, max_score } : p)) });
    const setCutoff = (i: number, changes: Partial<Draft['cutoffs'][number]>) =>
        set({ cutoffs: draft.cutoffs.map((c, j) => (i === j ? { ...c, ...changes } : c)) });
    const move = (i: number, by: 1 | -1) => {
        focusId.current = `exam-problem-${draft.problems[i].problem_id}-${by < 0 ? 'up' : 'down'}`;
        set({ problems: moveExamProblem(draft.problems, i, by) });
    };
    const remove = (id: number) => {
        focusId.current = 'exam-add-problem';
        set({ problems: draft.problems.filter(p => p.problem_id !== id) });
    };
    const setDay = (id: number, day: number) => {
        focusId.current = `exam-problem-${id}-day`;
        set({ problems: withDays(draft.problems.map(p => (p.problem_id === id ? { ...p, day } : p)), true) });
    };

    const save = async (e: React.FormEvent) => {
        e.preventDefault();
        if (savingRef.current || locked) return;
        savingRef.current = true;
        setSaving(true);
        setError(null);
        const input: ExamInput = {
            ...draft,
            category_id: draft.category_id ?? 0,
            year: draft.year ?? 0,
            cutoffs: draft.cutoffs.map(c => ({ ...c, score: c.score ?? 0 })),
            problems: draft.problems.map(({ problem_id, day, max_score }) => ({ problem_id, day, max_score: max_score ?? null })),
        };
        try {
            if (exam) {
                version.current = (await adminExamApi.update(exam.id, { ...input, version: version.current })).data.version;
                setLive(draft.is_public);
                savingRef.current = false;
                setSaving(false);
            } else {
                // Stays "saving" until the edit page takes over, so it cannot be created twice.
                router.replace(`/admin/exams/${(await adminExamApi.create(input)).data.id}`);
            }
            setSaved(JSON.stringify(draft));
            toast.success(t('exams.saved'));
            queryClient.invalidateQueries({ queryKey: ['admin-exams'] });
        } catch (err) {
            const res = (err as { response?: { status?: number; data?: { field?: string } } }).response;
            const field = res?.data?.field;
            setError({
                status: res?.status,
                field,
                message: res?.status === 401 ? t('lessons.sessionExpired')
                    : field === 'version' ? t('exams.stale')
                        : field === 'slug' && res?.status === 409 ? t('exams.slugTaken')
                            : field && FIELDS.includes(field) ? t(`exams.wrong.${field}`)
                                : t('lessons.saveError'),
            });
            savingRef.current = false;
            setSaving(false);
        }
    };

    const wrong = (field: string) => (error?.field === field ? { 'aria-invalid': true, 'aria-describedby': 'exam-error' } : {});
    const field = (id: string, label: string, control: React.ReactNode, help?: string) => (
        <div className="grid content-start gap-2">
            <Label htmlFor={id}>{label}</Label>
            {control}
            {help && <p className="text-xs text-muted-foreground">{help}</p>}
        </div>
    );
    const problemName = (p: AdminExamProblem) => (p.code ? `${p.code} — ${p.name}` : t('lessons.hiddenProblem', { id: p.problem_id }));

    return (
        <form onSubmit={save} className="space-y-6">
            {live && (
                <p className="rounded-md border border-warning/50 bg-warning/10 px-4 py-3 text-sm">{t(locked ? 'exams.locked' : 'exams.liveWarning')}</p>
            )}
            {suggestion && !locked && (
                <p className="rounded-md border bg-muted/40 px-4 py-3 text-sm">
                    {t(suggestion.exam ? 'exams.fromAddition' : 'exams.fromSuggestion', { count: suggestion.problems.length })}
                </p>
            )}

            <fieldset disabled={saving || locked} className="min-w-0 space-y-6">
                <div className="grid gap-4 rounded-md border bg-card p-4 sm:grid-cols-2 sm:p-6">
                    {field('exam-name', t('exams.name'), (
                        <Input id="exam-name" value={draft.name} maxLength={150} required {...wrong('name')}
                            onChange={e => set(slugFollows ? { name: e.target.value, slug: slugify(e.target.value) } : { name: e.target.value })} />
                    ))}
                    {field('exam-slug', t('lessons.slugLabel'), (
                        <Input id="exam-slug" value={draft.slug} maxLength={100} required className="font-mono" {...wrong('slug')}
                            onChange={e => { setSlugFollows(false); set({ slug: e.target.value }); }} />
                    ), t(live ? 'exams.slugLive' : 'lessons.slugHelp'))}
                    {field('exam-category', t('exams.category'), (
                        <Select id="exam-category" value={draft.category_id ?? ''} required {...wrong('category_id')}
                            onChange={e => set({ category_id: number(e.target.value) })}>
                            <option value="">{t('exams.choose')}</option>
                            {categories.map(c => <option key={c.id} value={c.id}>{c.name}</option>)}
                        </Select>
                    ))}
                    {field('exam-year', t('exams.year'), (
                        <Input id="exam-year" type="number" min={1980} max={2100} value={draft.year ?? ''} required {...wrong('year')}
                            onChange={e => set({ year: number(e.target.value) })} />
                    ))}
                    {field('exam-scope', t('exams.scope'), (
                        <Select id="exam-scope" value={draft.scope} {...wrong('scope')}
                            onChange={e => set({ scope: e.target.value as ExamListItem['scope'], place: '' })}>
                            <option value="">{t('exams.unknown')}</option>
                            <option value="province">{t('exams.scopeProvince')}</option>
                            <option value="national">{t('exams.scopeNational')}</option>
                            <option value="international">{t('exams.scopeInternational')}</option>
                        </Select>
                    ))}
                    {draft.scope === 'province' ? field('exam-place', t('exams.place'), (
                        <Select id="exam-place" value={draft.place} required {...wrong('place')} onChange={e => set({ place: e.target.value })}>
                            <option value="">{t('exams.choose')}</option>
                            <optgroup label={t('exams.presentPlaces')}>
                                {places.filter(p => !p.merged_into).map(p => <option key={p.code} value={p.code}>{p.name}</option>)}
                            </optgroup>
                            <optgroup label={t('exams.formerPlaces')}>
                                {places.filter(p => p.merged_into).map(p => <option key={p.code} value={p.code}>{p.name} → {p.merged_into}</option>)}
                            </optgroup>
                        </Select>
                    ), t('exams.placeHelp')) : <div className="max-sm:hidden" />}
                    {field('exam-date', t('exams.date'), (
                        <>
                            <Input id="exam-date" type="date" value={draft.date ?? ''} aria-describedby={otherYear ? 'exam-other-year' : undefined}
                                {...wrong('date')} onChange={e => set({ date: e.target.value || null })} />
                            <div role="status">
                                {otherYear && (
                                    <p id="exam-other-year" className="rounded-md border border-warning/50 bg-warning/10 px-3 py-2 text-sm">
                                        {t('exams.otherYear', { held: String(heldIn), year: String(draft.year) })}
                                    </p>
                                )}
                            </div>
                        </>
                    ))}
                    {field('exam-duration', t('exams.duration'), (
                        <Input id="exam-duration" type="number" min={1} max={1440} value={draft.duration ?? ''} {...wrong('duration')}
                            onChange={e => set({ duration: number(e.target.value) })} />
                    ), t('exams.durationHelp'))}
                    {field('exam-source', t('exams.source'), (
                        <Input id="exam-source" value={draft.source} maxLength={200} {...wrong('source')} onChange={e => set({ source: e.target.value })} />
                    ))}
                    {field('exam-original', t('exams.originalCount'), (
                        <Input id="exam-original" type="number" min={Math.max(1, draft.problems.length)} max={100} value={draft.original_count ?? ''}
                            {...wrong('original_count')} onChange={e => set({ original_count: number(e.target.value) })} />
                    ), t('exams.originalHelp'))}
                </div>

                <div className="space-y-4 rounded-md border bg-card p-4 sm:p-6">
                    <div className="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
                        <h2 className="text-lg font-semibold">{t('exams.problems')}</h2>
                        {draft.problems.length > 0 && (
                            <label className="flex min-h-10 items-center gap-2 text-sm sm:min-h-0">
                                <input type="checkbox" className="h-4 w-4 accent-primary" checked={hasDays}
                                    onChange={e => set({ problems: withDays(draft.problems, e.target.checked) })} />
                                {t('exams.hasDays')}
                            </label>
                        )}
                    </div>
                    {draft.problems.length === 0 ? (
                        <p className="text-sm text-muted-foreground">{t('exams.noProblems')}</p>
                    ) : (
                        <ol className="divide-y rounded-md border">
                            {draft.problems.map((p, i) => {
                                const title = problemName(p);
                                const id = `exam-problem-${p.problem_id}`;
                                return (
                                    <li key={p.problem_id} className="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2">
                                        <span className="min-w-48 flex-1 text-sm [overflow-wrap:anywhere]">
                                            {i + 1}. {title}{' '}
                                            {p.is_public === false && <Badge variant="warning">{t('exams.notPublic')}</Badge>}
                                        </span>
                                        <Input type="number" min={0.01} max={1000} step={0.01} className="w-28" value={p.max_score ?? ''}
                                            placeholder={t('exams.maxScore')} aria-label={t('exams.maxScoreOf', { title })} {...wrong('max_score')}
                                            onChange={e => setMaxScore(p.problem_id, number(e.target.value))} />
                                        {hasDays && (
                                            <Select id={`${id}-day`} className="w-28" value={p.day} aria-label={t('exams.dayOf', { title })}
                                                onChange={e => setDay(p.problem_id, Number(e.target.value))}>
                                                {[1, 2, 3, 4, 5, 6, 7, 8, 9].map(day => <option key={day} value={day}>{t('exams.day', { day })}</option>)}
                                            </Select>
                                        )}
                                        <div className="flex">
                                            <Button type="button" variant="ghost" size="icon" className="aria-disabled:opacity-40" id={`${id}-up`}
                                                aria-disabled={i === 0} aria-label={t('lessons.problemUp', { title })} onClick={() => move(i, -1)}>
                                                <ArrowUp className="h-4 w-4" />
                                            </Button>
                                            <Button type="button" variant="ghost" size="icon" className="aria-disabled:opacity-40" id={`${id}-down`}
                                                aria-disabled={i === draft.problems.length - 1} aria-label={t('lessons.problemDown', { title })} onClick={() => move(i, 1)}>
                                                <ArrowDown className="h-4 w-4" />
                                            </Button>
                                            <Button type="button" variant="ghost" size="icon" className="text-destructive"
                                                aria-label={t('lessons.removeNamed', { title })} onClick={() => remove(p.problem_id)}>
                                                <X className="h-4 w-4" />
                                            </Button>
                                        </div>
                                    </li>
                                );
                            })}
                        </ol>
                    )}
                    {draft.problems.length > 0 && <p className="text-xs text-muted-foreground">{t('exams.maxScoreHelp')}</p>}
                    {!locked && (
                        <EntityPicker id="exam-add-problem" label={t('exams.addProblem')} value={[]} onChange={addProblem}
                            search={searchVisibleProblems} queryKey="visible-problems" single />
                    )}
                </div>

                <div role="group" aria-labelledby="exam-cutoffs-label" className="space-y-3 rounded-md border bg-card p-4 sm:p-6">
                    <h2 id="exam-cutoffs-label" className="text-lg font-semibold">{t('exams.cutoffs')}</h2>
                    <p className="text-xs text-muted-foreground">{t('exams.cutoffsHelp')}</p>
                    {draft.cutoffs.map((c, i) => (
                        <div key={i} className="flex items-center gap-2">
                            <Input required maxLength={50} value={c.name} className="min-w-0 flex-1" aria-label={t('exams.cutoffName', { n: i + 1 })}
                                {...wrong('cutoffs')} onChange={e => setCutoff(i, { name: e.target.value })} />
                            <Input required type="number" min={0} step={0.01} value={c.score ?? ''} className="w-28" aria-label={t('exams.cutoffScore', { n: i + 1 })}
                                {...wrong('cutoffs')} onChange={e => setCutoff(i, { score: number(e.target.value) })} />
                            <Button type="button" variant="ghost" size="icon" className="shrink-0 text-destructive" aria-label={t('exams.removeCutoff', { n: i + 1 })}
                                onClick={() => {
                                    set({ cutoffs: draft.cutoffs.filter((_, j) => j !== i) });
                                    document.getElementById('exam-add-cutoff')?.focus();
                                }}>
                                <X className="h-4 w-4" />
                            </Button>
                        </div>
                    ))}
                    {draft.cutoffs.length < 10 && (
                        <Button type="button" variant="outline" size="sm" id="exam-add-cutoff"
                            onClick={() => set({ cutoffs: [...draft.cutoffs, { name: '', score: null }] })}>{t('exams.addCutoff')}</Button>
                    )}
                </div>

                <div role="group" aria-labelledby="exam-note-label" className="space-y-2">
                    <span id="exam-note-label" className="block text-sm font-medium">{t('exams.note')}</span>
                    <MarkdownEditor value={draft.note} onChange={note => set({ note })} rows={6} renderPreview={content => <Markdown content={content} />} />
                </div>

                <label className="flex min-h-10 items-center gap-2 text-sm">
                    <input type="checkbox" className="h-4 w-4 accent-primary" checked={draft.is_public} disabled={!canPublish}
                        onChange={e => set({ is_public: e.target.checked })} />
                    {t(canPublish ? 'exams.public' : 'exams.publicLocked')}
                </label>
            </fieldset>

            {error && (
                <div role="alert" id="exam-error" className="space-y-1 rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive">
                    <p>{error.message}</p>
                    {error.status === 401 && (
                        <Link href="/login" target="_blank" rel="noopener" className="underline">{t('lessons.signInNewTab')}</Link>
                    )}
                    {error.field === 'version' && exam && (
                        <Link href={`/admin/exams/${exam.id}`} target="_blank" rel="noopener" className="underline">{t('lessons.openNewest')}</Link>
                    )}
                </div>
            )}

            <div className="flex flex-wrap items-center gap-4">
                {!locked && <Button type="submit" loading={saving} disabled={saving}>{t('common.save')}</Button>}
                {live && exam && <Link href={`/exams/${exam.slug}`} className="inline-flex min-h-10 items-center text-sm text-primary hover:underline">{t('exams.view')}</Link>}
                <Link href="/admin/exams" className="inline-flex min-h-10 items-center text-sm text-muted-foreground hover:text-foreground">{t('common.back')}</Link>
            </div>
        </form>
    );
}
