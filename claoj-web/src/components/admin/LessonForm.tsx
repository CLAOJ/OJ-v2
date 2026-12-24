'use client';

import { useEffect, useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQueryClient } from '@tanstack/react-query';
import { toast } from 'sonner';
import { ArrowDown, ArrowUp, X } from 'lucide-react';
import { EntityPicker, type EntityOption } from '@/components/admin/EntityPicker';
import { MarkdownEditor } from '@/components/common/MarkdownEditor';
import LessonContent from '@/components/lessons/LessonContent';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
import { Textarea } from '@/components/ui/Textarea';
import { adminLessonApi, slugify, type AdminLesson, type AdminLessonProblem, type LessonInput } from '@/lib/lessons';
import { searchPublicProblems, searchPublicUsers } from '@/lib/publicSearch';
import { apiErrorMessage } from '@/lib/apiError';
import { Link, useRouter } from '@/navigation';

interface Draft extends Omit<LessonInput, 'problems'> {
    problems: AdminLessonProblem[];
}

interface SaveError {
    message: string;
    status?: number;
    /** Someone else saved first. */
    stale?: boolean;
}

const toInput = ({ problems, ...fields }: Draft): LessonInput => ({
    ...fields,
    problems: problems.map(({ problem_id, is_required }) => ({ problem_id, is_required })),
});

interface LessonFormProps {
    /** null for a new lesson. */
    lesson: AdminLesson | null;
    stages: { id: number; title: string }[];
}

export function LessonForm({ lesson, stages }: LessonFormProps) {
    const t = useTranslations('Admin');
    const router = useRouter();
    const queryClient = useQueryClient();
    const [draft, setDraft] = useState<Draft>(() => ({
        stage_id: lesson?.stage_id ?? stages[0].id,
        slug: lesson?.slug ?? '',
        title: lesson?.title ?? '',
        summary: lesson?.summary ?? '',
        content: lesson?.content ?? '',
        author_id: lesson?.author_id ?? null,
        problems: lesson?.problems ?? [],
    }));
    const published = !!lesson?.published_at;
    const [slugFollows, setSlugFollows] = useState(() => !published && draft.slug === slugify(draft.title));
    const [saved, setSaved] = useState(() => JSON.stringify(toInput(draft)));
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<SaveError | null>(null);
    const savingRef = useRef(false);
    const version = useRef(lesson?.version ?? 0);
    const focusId = useRef<string | null>(null);
    const dirty = JSON.stringify(toInput(draft)) !== saved;

    useEffect(() => {
        if (!dirty) return;
        const warn = (e: BeforeUnloadEvent) => e.preventDefault();
        // beforeunload misses in-app navigation. window.confirm, not useConfirm: the
        // answer is needed before the click goes on.
        const guard = (e: MouseEvent) => {
            if (e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
            const a = (e.target as Element).closest?.('a[href]') as HTMLAnchorElement | null;
            if (!a || (a.target && a.target !== '_self') || a.hasAttribute('download')) return;
            const here = window.location;
            // Another origin unloads the page, which beforeunload already covers.
            if (a.origin !== here.origin) return;
            if (a.hash && a.pathname === here.pathname && a.search === here.search) return;
            if (window.confirm(t('lessons.leaveConfirm'))) return;
            e.preventDefault();
            e.stopPropagation();
        };
        window.addEventListener('beforeunload', warn);
        document.addEventListener('click', guard, true);
        return () => {
            window.removeEventListener('beforeunload', warn);
            document.removeEventListener('click', guard, true);
        };
    }, [dirty, t]);

    // A moved or removed exercise row takes the focus with it; put it back.
    useEffect(() => {
        if (focusId.current) document.getElementById(focusId.current)?.focus();
        focusId.current = null;
    }, [draft.problems]);

    const set = (changes: Partial<Draft>) => setDraft(d => ({ ...d, ...changes }));

    const setTitle = (title: string) => set(slugFollows ? { title, slug: slugify(title) } : { title });

    const problemName = (p: AdminLessonProblem) =>
        p.code ? `${p.code} — ${p.name}` : t('lessons.hiddenProblem', { id: p.problem_id });

    const addProblem = (_: number[], picked?: EntityOption) => {
        if (!picked || draft.problems.some(p => p.problem_id === picked.id)) return;
        set({
            problems: [...draft.problems,
                { problem_id: picked.id, code: picked.label, name: picked.detail ?? '', is_required: true }],
        });
    };

    const moveProblem = (i: number, by: number, control: 'up' | 'down') => {
        const j = i + by;
        if (j < 0 || j >= draft.problems.length) return;
        const problems = [...draft.problems];
        [problems[i], problems[j]] = [problems[j], problems[i]];
        focusId.current = `lesson-problem-${draft.problems[i].problem_id}-${control}`;
        set({ problems });
    };

    const removeProblem = (id: number) => {
        focusId.current = 'lesson-add-problem';
        set({ problems: draft.problems.filter(p => p.problem_id !== id) });
    };

    const save = async (e: React.FormEvent) => {
        e.preventDefault();
        if (savingRef.current) return;
        savingRef.current = true;
        setSaving(true);
        setError(null);
        const input = toInput(draft);
        try {
            if (lesson) {
                const res = await adminLessonApi.update(lesson.id, { ...input, version: version.current });
                version.current = res.data.version;
                setSaved(JSON.stringify(input));
                toast.success(t('lessons.saved'));
                savingRef.current = false;
                setSaving(false);
            } else {
                const res = await adminLessonApi.create(input);
                setSaved(JSON.stringify(input));
                toast.success(t('lessons.saved'));
                // Stays "saving" until the edit page takes over, so it cannot be created twice.
                router.replace(`/admin/lessons/${res.data.id}/edit`);
            }
            queryClient.invalidateQueries({ queryKey: ['admin-lessons'] });
        } catch (err) {
            const status = (err as { response?: { status?: number } }).response?.status;
            // A taken slug is a 409 too; only a newer version means someone else saved.
            let stale = false;
            if (status === 409 && lesson) {
                const newest = await adminLessonApi.detail(lesson.id).catch(() => null);
                stale = !!newest && newest.data.version !== version.current;
            }
            setError({
                status,
                stale,
                message: status === 401 ? t('lessons.sessionExpired') : apiErrorMessage(err, t('lessons.saveError')),
            });
            savingRef.current = false;
            setSaving(false);
        }
    };

    const iconButton = 'aria-disabled:opacity-40';

    return (
        <form onSubmit={save} className="space-y-6">
            {lesson?.is_public && (
                <p className="rounded-md border border-warning/50 bg-warning/10 px-4 py-3 text-sm">{t('lessons.liveWarning')}</p>
            )}

            {/* A new lesson is replaced by its edit page, so typing during that save would be lost. */}
            <fieldset disabled={saving && !lesson} className="space-y-6 min-w-0">
                <div className="bg-card rounded-md border p-4 sm:p-6 grid gap-4 sm:grid-cols-2">
                    <div className="grid gap-2 content-start">
                        <Label htmlFor="lesson-title">{t('lessons.titleLabel')}</Label>
                        <Input id="lesson-title" value={draft.title} maxLength={150} required
                            onChange={e => setTitle(e.target.value)} />
                    </div>
                    <div className="grid gap-2 content-start">
                        <Label htmlFor="lesson-slug">{t('lessons.slugLabel')}</Label>
                        <Input id="lesson-slug" value={draft.slug} maxLength={100} required readOnly={published}
                            aria-describedby="lesson-slug-help" className="font-mono read-only:bg-muted"
                            onChange={e => { setSlugFollows(false); set({ slug: e.target.value }); }} />
                        <p id="lesson-slug-help" className="text-xs text-muted-foreground">
                            {t(published ? 'lessons.slugLocked' : 'lessons.slugHelp')}
                        </p>
                    </div>
                    <div className="grid gap-2 sm:col-span-2">
                        <Label htmlFor="lesson-summary">{t('lessons.summaryLabel')}</Label>
                        <Textarea id="lesson-summary" value={draft.summary} maxLength={300} rows={2}
                            onChange={e => set({ summary: e.target.value })} />
                    </div>
                    <div className="grid gap-2 content-start">
                        <Label htmlFor="lesson-stage">{t('lessons.stageLabel')}</Label>
                        <Select id="lesson-stage" value={draft.stage_id} onChange={e => set({ stage_id: Number(e.target.value) })}>
                            {stages.map(s => <option key={s.id} value={s.id}>{s.title}</option>)}
                        </Select>
                    </div>
                    <div className="space-y-1">
                        <EntityPicker
                            id="lesson-author"
                            label={t('lessons.authorLabel')}
                            value={draft.author_id === null ? [] : [draft.author_id]}
                            onChange={ids => set({ author_id: ids[0] ?? null })}
                            search={searchPublicUsers}
                            queryKey="public-users"
                            initialOptions={lesson?.author?.username ? [{ id: lesson.author.id, label: lesson.author.username }] : []}
                            single
                        />
                        {!lesson && <p className="text-xs text-muted-foreground">{t('lessons.authorHelpNew')}</p>}
                    </div>
                </div>

                <div role="group" aria-labelledby="lesson-content-label" className="space-y-2">
                    <span id="lesson-content-label" className="text-sm font-medium block">{t('lessons.contentLabel')}</span>
                    <MarkdownEditor
                        value={draft.content}
                        onChange={content => set({ content })}
                        rows={20}
                        placeholder={t('lessons.contentPlaceholder')}
                        renderPreview={content => <LessonContent content={content} />}
                    />
                </div>

                <div className="bg-card rounded-md border p-4 sm:p-6 space-y-4">
                    <h2 className="text-lg font-semibold">{t('lessons.problemsLabel')}</h2>
                    {draft.problems.length === 0 ? (
                        <p className="text-sm text-muted-foreground">{t('lessons.noProblems')}</p>
                    ) : (
                        <ol className="divide-y rounded-md border">
                            {draft.problems.map((p, i) => {
                                const name = problemName(p);
                                return (
                                    <li key={p.problem_id} className="flex flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2">
                                        <span className="flex-1 min-w-48 text-sm break-words">{name}</span>
                                        <label className="flex min-h-10 items-center gap-2 text-sm sm:min-h-0">
                                            <input type="checkbox" className="h-4 w-4 accent-primary" checked={p.is_required}
                                                aria-label={t('lessons.requiredNamed', { title: name })}
                                                onChange={e => set({
                                                    problems: draft.problems.map(x => x.problem_id === p.problem_id
                                                        ? { ...x, is_required: e.target.checked } : x),
                                                })} />
                                            {t('lessons.required')}
                                        </label>
                                        <div className="flex">
                                            <Button type="button" variant="ghost" size="icon" className={iconButton}
                                                id={`lesson-problem-${p.problem_id}-up`} aria-disabled={i === 0}
                                                aria-label={t('lessons.problemUp', { title: name })}
                                                onClick={() => moveProblem(i, -1, 'up')}>
                                                <ArrowUp className="h-4 w-4" />
                                            </Button>
                                            <Button type="button" variant="ghost" size="icon" className={iconButton}
                                                id={`lesson-problem-${p.problem_id}-down`}
                                                aria-disabled={i === draft.problems.length - 1}
                                                aria-label={t('lessons.problemDown', { title: name })}
                                                onClick={() => moveProblem(i, 1, 'down')}>
                                                <ArrowDown className="h-4 w-4" />
                                            </Button>
                                            <Button type="button" variant="ghost" size="icon" className="text-destructive"
                                                aria-label={t('lessons.removeNamed', { title: name })}
                                                onClick={() => removeProblem(p.problem_id)}>
                                                <X className="h-4 w-4" />
                                            </Button>
                                        </div>
                                    </li>
                                );
                            })}
                        </ol>
                    )}
                    <EntityPicker
                        id="lesson-add-problem"
                        label={t('lessons.addProblem')}
                        value={[]}
                        onChange={addProblem}
                        search={searchPublicProblems}
                        queryKey="public-problems"
                        single
                    />
                </div>
            </fieldset>

            {error && (
                <div role="alert" className="rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive space-y-1">
                    <p>{error.message}</p>
                    {error.status === 401 && (
                        <Link href="/login" target="_blank" rel="noopener" className="underline">{t('lessons.signInNewTab')}</Link>
                    )}
                    {error.stale && lesson && (
                        <Link href={`/admin/lessons/${lesson.id}/edit`} target="_blank" rel="noopener" className="underline">
                            {t('lessons.openNewest')}
                        </Link>
                    )}
                </div>
            )}

            <div className="flex gap-3">
                <Button type="submit" loading={saving} disabled={saving}>{t('common.save')}</Button>
                <Link href="/admin/lessons" className="inline-flex items-center text-sm text-muted-foreground hover:text-foreground">
                    {t('common.back')}
                </Link>
            </div>
        </form>
    );
}
