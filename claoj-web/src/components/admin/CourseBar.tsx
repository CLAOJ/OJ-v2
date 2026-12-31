'use client';

import { useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQueryClient } from '@tanstack/react-query';
import { Edit, Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Button } from '@/components/ui/Button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
import { Textarea } from '@/components/ui/Textarea';
import { useAdminCourse } from '@/hooks/useAdminCourse';
import { apiErrorMessage } from '@/lib/apiError';
import { adminLessonApi, slugify, type AdminCourse, type CourseInput } from '@/lib/lessons';
import { usePathname, useRouter } from '@/navigation';

type Draft = CourseInput & { id: number | null; slugFollows: boolean };

/** Picks the course the page shows (`?khoa=`); with canManage also adds, edits and deletes courses. */
export function CourseBar({ canManage = false }: { canManage?: boolean }) {
    const t = useTranslations('Admin');
    const { courses, course, error, refetch } = useAdminCourse();
    const queryClient = useQueryClient();
    const confirm = useConfirm();
    const router = useRouter();
    const pathname = usePathname();
    const [draft, setDraft] = useState<Draft | null>(null);
    const [saving, setSaving] = useState(false);
    const set = (changes: Partial<Draft>) => setDraft(d => d && { ...d, ...changes });

    if (!courses) {
        return error ? <ErrorState message={apiErrorMessage(error, t('lessons.coursesLoadError'))} onRetry={() => refetch()} />
            : <p className="text-muted-foreground">{t('common.loading')}</p>;
    }

    const save = async (e: React.FormEvent) => {
        e.preventDefault();
        const { id, slugFollows: _, ...input } = draft!;
        setSaving(true);
        try {
            const saved = { ...input, id: id ?? (await adminLessonApi.createCourse(input)).data.id };
            if (id !== null) await adminLessonApi.updateCourse(id, input);
            // Not left to the refetch: if that fails, the page would show another course.
            queryClient.setQueryData<AdminCourse[]>(['admin-courses'], (old = []) =>
                [...old.filter(c => c.id !== saved.id), saved].sort((a, b) => a.position - b.position || a.id - b.id));
            await refetch();
            if (id === null) router.replace(`${pathname}?khoa=${saved.id}`);
            toast.success(t('lessons.courseSaved'));
            setDraft(null);
        } catch (err) {
            toast.error(apiErrorMessage(err, t('lessons.actionError')));
        }
        setSaving(false);
    };

    const remove = async () => {
        const ok = await confirm(t('lessons.deleteCourseConfirm', { title: course!.title }),
            { variant: 'danger', confirmText: t('common.delete') });
        if (!ok) return;
        try {
            await adminLessonApi.removeCourse(course!.id);
            toast.success(t('lessons.courseDeleted'));
            router.replace(pathname);
        } catch (err) {
            toast.error(apiErrorMessage(err, t('lessons.actionError')));
        }
        refetch();
    };

    return (
        <div className="flex flex-wrap items-center gap-2">
            <Label htmlFor="admin-course">{t('lessons.course')}</Label>
            <Select id="admin-course" className="w-80 max-w-full pr-9 text-ellipsis" value={course?.id ?? ''}
                onChange={e => router.replace(`${pathname}?khoa=${e.target.value}`)}>
                {courses.map(c => (
                    <option key={c.id} value={c.id}>{c.is_public ? c.title : t('lessons.courseHidden', { title: c.title })}</option>
                ))}
            </Select>
            {canManage && (
                <>
                    {course && (
                        <Button type="button" variant="ghost" size="icon" aria-label={t('lessons.editCourse')}
                            onClick={() => setDraft({ id: course.id, slug: course.slug, title: course.title, summary: course.summary, position: course.position, is_public: course.is_public, slugFollows: false })}>
                            <Edit className="h-4 w-4" />
                        </Button>
                    )}
                    {course && !course.is_public && (
                        <Button type="button" variant="ghost" size="icon" className="text-destructive" aria-label={t('lessons.deleteCourse')} onClick={remove}>
                            <Trash2 className="h-4 w-4" />
                        </Button>
                    )}
                    <Button type="button" variant="outline"
                        onClick={() => setDraft({ id: null, slug: '', title: '', summary: '', position: Math.max(0, ...courses.map(c => c.position)) + 1, is_public: false, slugFollows: true })}>
                        <Plus className="h-4 w-4" />
                        {t('lessons.newCourse')}
                    </Button>
                </>
            )}

            <Dialog open={draft !== null} onOpenChange={open => { if (!open) setDraft(null); }}>
                <DialogContent>
                    <DialogHeader className="flex-col items-start gap-1">
                        <DialogTitle>{t(draft?.id == null ? 'lessons.newCourse' : 'lessons.editCourse')}</DialogTitle>
                        <DialogDescription>{t('lessons.courseDialogDesc')}</DialogDescription>
                    </DialogHeader>
                    {draft && (
                        <form onSubmit={save} className="grid gap-4">
                            <div className="grid gap-2">
                                <Label htmlFor="course-title">{t('lessons.courseTitle')}</Label>
                                <Input id="course-title" value={draft.title} maxLength={150} required
                                    onChange={e => set({ title: e.target.value, ...(draft.slugFollows && { slug: slugify(e.target.value) }) })} />
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="course-slug">{t('lessons.slugLabel')}</Label>
                                <Input id="course-slug" value={draft.slug} maxLength={100} required className="font-mono" aria-describedby="course-slug-help"
                                    onChange={e => set({ slug: e.target.value, slugFollows: false })} />
                                <p id="course-slug-help" className="text-xs text-muted-foreground">{t(draft.id === null ? 'lessons.slugHelp' : 'lessons.slugPublished')}</p>
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="course-summary">{t('lessons.summaryLabel')}</Label>
                                <Textarea id="course-summary" value={draft.summary} maxLength={300} rows={2} onChange={e => set({ summary: e.target.value })} />
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="course-position">{t('lessons.trackPosition')}</Label>
                                <Input id="course-position" type="number" min={0} value={draft.position} onChange={e => set({ position: Number(e.target.value) })} />
                            </div>
                            <div className="grid gap-1">
                                <label className="flex min-h-10 items-center gap-2 text-sm">
                                    <input type="checkbox" className="h-4 w-4 accent-primary" checked={draft.is_public} aria-describedby="course-public-help"
                                        onChange={e => set({ is_public: e.target.checked })} />
                                    {t('lessons.trackPublic')}
                                </label>
                                <p id="course-public-help" className="text-xs text-muted-foreground">{t('lessons.coursePublicHelp')}</p>
                            </div>
                            <DialogFooter>
                                <Button type="button" variant="outline" onClick={() => setDraft(null)}>{t('common.cancel')}</Button>
                                <Button type="submit" loading={saving} disabled={saving}>{t('common.save')}</Button>
                            </DialogFooter>
                        </form>
                    )}
                </DialogContent>
            </Dialog>
        </div>
    );
}
