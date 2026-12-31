'use client';

import { useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { toast } from 'sonner';
import { MarkdownEditor } from '@/components/common/MarkdownEditor';
import LessonContent from '@/components/lessons/LessonContent';
import TrackChart from '@/components/lessons/TrackChart';
import { Button } from '@/components/ui/Button';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
import { Textarea } from '@/components/ui/Textarea';
import { useLeaveGuard } from '@/hooks/useLeaveGuard';
import { apiErrorMessage } from '@/lib/apiError';
import {
    adminLessonApi, slugify, type AdminLessonStage, type AdminLessonTrack, type AdminLessonTracks, type LessonItem, type LessonTrackInput,
} from '@/lib/lessons';
import { buildTrack, trackLevel, type TrackLevel } from '@/lib/lessonTrack';
import { Link, useRouter } from '@/navigation';

interface TrackFormProps {
    courseId: number;
    /** null for a new track. */
    track: AdminLessonTrack | null;
    /** Where a new track goes in the list. */
    position: number;
    stages: AdminLessonStage[];
    requires: AdminLessonTracks['requires'];
    canPublish: boolean;
}

export function TrackForm({ courseId, track, position, stages, requires, canPublish }: TrackFormProps) {
    const t = useTranslations('Admin');
    const router = useRouter();
    const [draft, setDraft] = useState<LessonTrackInput>(() => ({
        slug: track?.slug ?? '',
        title: track?.title ?? '',
        summary: track?.summary ?? '',
        note: track?.note ?? '',
        kind: track?.kind ?? 'exam',
        after_lesson_id: track?.after_lesson_id ?? null,
        position: track?.position ?? position,
        is_public: track?.is_public ?? false,
        items: track?.items ?? [],
    }));
    const [slugFollows, setSlugFollows] = useState(!track);
    const [saved, setSaved] = useState(() => JSON.stringify(draft));
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState('');
    const [previewLevel, setPreviewLevel] = useState<TrackLevel>(1);
    const version = useRef(track?.version ?? 0);
    useLeaveGuard(JSON.stringify(draft) !== saved, t('lessons.leaveConfirm'));

    const set = (changes: Partial<LessonTrackInput>) => setDraft(d => ({ ...d, ...changes }));
    const levelOf = new Map(draft.items.map(it => [it.lesson_id, it.level]));
    const setLevel = (id: number, level: number) => set({
        items: [...draft.items.filter(it => it.lesson_id !== id), ...(level ? [{ lesson_id: id, level }] : [])],
    });

    // What a reader would see: published lessons, numbered in course order.
    const all = stages.flatMap(s => s.lessons);
    const slugs = new Map(all.map(l => [l.id, l.slug]));
    const lessons: LessonItem[] = all.filter(l => l.is_public).map((l, i) => ({
        slug: l.slug, title: l.title, summary: '', number: i + 1, required_total: 0, required_solved: 0, is_complete: false,
    }));
    const numbers = new Map(lessons.map(l => [l.slug, l.number]));
    const bases: Record<string, string[]> = Object.create(null);
    for (const r of requires) (bases[slugs.get(r.lesson_id) ?? ''] ??= []).push(slugs.get(r.requires_id) ?? '');
    const preview = {
        slug: draft.slug,
        // As the server does: a draft start counts as the last published lesson before it.
        after: all.slice(0, all.findIndex(l => l.id === draft.after_lesson_id) + 1).findLast(l => l.is_public)?.slug ?? null,
        items: draft.items.filter(it => numbers.has(slugs.get(it.lesson_id) ?? '')).map(it => ({ slug: slugs.get(it.lesson_id)!, level: it.level })),
    };
    const gaps = buildTrack(preview, lessons, bases, previewLevel).nodes.filter(n => n.missing.length > 0);

    const save = async (e: React.FormEvent) => {
        e.preventDefault();
        if (saving) return;
        setSaving(true);
        setError('');
        try {
            if (track) {
                version.current = (await adminLessonApi.updateTrack(track.id, { ...draft, version: version.current })).data.version;
                setSaving(false);
            } else {
                // Stays "saving" until the edit page takes over, so it cannot be created twice.
                router.replace(`/admin/lessons/tracks/${(await adminLessonApi.createTrack({ ...draft, course_id: courseId })).data.id}?khoa=${courseId}`);
            }
            setSaved(JSON.stringify(draft));
            toast.success(t('lessons.trackSaved'));
        } catch (err) {
            const status = (err as { response?: { status?: number } }).response?.status;
            setError(status === 401 ? t('lessons.sessionExpired') : apiErrorMessage(err, t('lessons.saveError')));
            setSaving(false);
        }
    };

    return (
        <form onSubmit={save} className="space-y-6">
            <fieldset disabled={saving} className="min-w-0 space-y-6">
                <div className="grid gap-4 rounded-md border bg-card p-4 sm:grid-cols-2 sm:p-6">
                    <div className="grid content-start gap-2">
                        <Label htmlFor="track-title">{t('lessons.trackTitle')}</Label>
                        <Input id="track-title" value={draft.title} maxLength={150} required
                            onChange={e => set(slugFollows ? { title: e.target.value, slug: slugify(e.target.value) } : { title: e.target.value })} />
                    </div>
                    <div className="grid content-start gap-2">
                        <Label htmlFor="track-slug">{t('lessons.slugLabel')}</Label>
                        <Input id="track-slug" value={draft.slug} maxLength={100} required className="font-mono"
                            onChange={e => { setSlugFollows(false); set({ slug: e.target.value }); }} />
                        <p className="text-xs text-muted-foreground">{t(track?.is_public ? 'lessons.slugPublished' : 'lessons.slugHelp')}</p>
                    </div>
                    <div className="grid gap-2 sm:col-span-2">
                        <Label htmlFor="track-summary">{t('lessons.summaryLabel')}</Label>
                        <Textarea id="track-summary" value={draft.summary} maxLength={300} rows={2} onChange={e => set({ summary: e.target.value })} />
                    </div>
                    <div className="grid content-start gap-2">
                        <Label htmlFor="track-kind">{t('lessons.trackKind')}</Label>
                        <Select id="track-kind" value={draft.kind} onChange={e => set({ kind: e.target.value as LessonTrackInput['kind'] })}>
                            <option value="exam">{t('lessons.trackExam')}</option>
                            <option value="topic">{t('lessons.trackTopic')}</option>
                        </Select>
                    </div>
                    <div className="grid content-start gap-2">
                        <Label htmlFor="track-position">{t('lessons.trackPosition')}</Label>
                        <Input id="track-position" type="number" min={0} value={draft.position} onChange={e => set({ position: Number(e.target.value) })} />
                    </div>
                    <div className="grid content-start gap-2 sm:col-span-2">
                        <Label htmlFor="track-after">{t('lessons.trackAfter')}</Label>
                        <Select id="track-after" value={draft.after_lesson_id ?? ''}
                            onChange={e => set({ after_lesson_id: e.target.value ? Number(e.target.value) : null })}>
                            <option value="">{t('lessons.trackFromZero')}</option>
                            {all.map(l => <option key={l.id} value={l.id}>{numbers.get(l.slug) ?? t('lessons.draft')} · {l.title}</option>)}
                        </Select>
                    </div>
                    <label className="flex min-h-10 items-center gap-2 text-sm sm:col-span-2">
                        <input type="checkbox" className="h-4 w-4 accent-primary" checked={draft.is_public} disabled={!canPublish}
                            onChange={e => set({ is_public: e.target.checked })} />
                        {t('lessons.trackPublic')}
                    </label>
                </div>

                <div className="space-y-3 rounded-md border bg-card p-4 sm:p-6">
                    <h2 className="text-lg font-semibold">{t('lessons.trackLessons')}</h2>
                    <p className="text-sm text-muted-foreground">{t('lessons.trackLessonsHelp')}</p>
                    {stages.filter(s => s.lessons.length > 0).map(s => (
                        <details key={s.id} className="rounded-md border" open={s.lessons.some(l => levelOf.has(l.id))}>
                            <summary className="cursor-pointer px-3 py-2 font-medium">
                                {s.title} ({s.lessons.filter(l => levelOf.has(l.id)).length}/{s.lessons.length})
                            </summary>
                            <ul className="divide-y border-t">
                                {s.lessons.map(l => (
                                    <li key={l.id} className="flex items-center gap-3 px-3 py-1.5 text-sm">
                                        <label htmlFor={`track-level-${l.id}`} className="min-w-0 flex-1">
                                            {numbers.get(l.slug) ?? t('lessons.draft')} · {l.title}
                                        </label>
                                        <Select id={`track-level-${l.id}`} className="w-36 shrink-0" value={levelOf.get(l.id) ?? 0}
                                            onChange={e => setLevel(l.id, Number(e.target.value))}>
                                            <option value={0}>{t('lessons.trackNone')}</option>
                                            {[1, 2, 3].map(n => <option key={n} value={n}>{t('lessons.trackLevel', { level: n })}</option>)}
                                        </Select>
                                    </li>
                                ))}
                            </ul>
                        </details>
                    ))}
                </div>

                <div className="space-y-3 rounded-md border bg-card p-4 sm:p-6">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <h2 className="text-lg font-semibold">{t('lessons.trackPreview')}</h2>
                        <Select aria-label={t('lessons.trackPreview')} className="w-36" value={previewLevel}
                            onChange={e => setPreviewLevel(trackLevel(e.target.value))}>
                            {[1, 2, 3].map(n => <option key={n} value={n}>{t('lessons.trackLevel', { level: n })}</option>)}
                        </Select>
                    </div>
                    {gaps.length > 0 && (
                        <div className="rounded-md border border-warning/50 bg-warning/10 px-4 py-3 text-sm">
                            <p className="font-medium">{t('lessons.trackGaps')}</p>
                            <ul className="list-disc pl-5">
                                {gaps.map(n => <li key={n.lesson.slug}>{n.lesson.title} ← {n.missing.map(l => l.title).join(', ')}</li>)}
                            </ul>
                        </div>
                    )}
                    <div inert>
                        <TrackChart track={preview} lessons={lessons} requires={bases} level={previewLevel} personal={false} />
                    </div>
                </div>

                <div role="group" aria-labelledby="track-note-label" className="space-y-2">
                    <span id="track-note-label" className="block text-sm font-medium">{t('lessons.trackNote')}</span>
                    <MarkdownEditor value={draft.note} onChange={note => set({ note })} rows={12}
                        renderPreview={content => <LessonContent content={content} />} />
                </div>
            </fieldset>

            {error && <p role="alert" className="rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive">{error}</p>}

            <div className="flex gap-3">
                <Button type="submit" loading={saving} disabled={saving}>{t('common.save')}</Button>
                <Link href={`/admin/lessons/tracks?khoa=${courseId}`} className="inline-flex items-center text-sm text-muted-foreground hover:text-foreground">{t('common.back')}</Link>
            </div>
        </form>
    );
}
