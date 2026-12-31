'use client';

import { useEffect, useRef, useState } from 'react';
import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { toast } from 'sonner';
import { ArrowDown, ArrowUp, ChartColumn, Edit, Plus, Route, Trash2, Waypoints } from 'lucide-react';
import { CourseBar } from '@/components/admin/CourseBar';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/Dialog';
import { ErrorState } from '@/components/ui/ErrorState';
import { Input } from '@/components/ui/Input';
import { Label } from '@/components/ui/Label';
import { Select } from '@/components/ui/Select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/Table';
import { Textarea } from '@/components/ui/Textarea';
import { useAdminCourse } from '@/hooks/useAdminCourse';
import { adminLessonApi, type AdminLessonRow, type AdminLessonStage, type LessonOrder } from '@/lib/lessons';
import { apiErrorMessage } from '@/lib/apiError';
import { formatDateTime } from '@/lib/date';
import { canWriteLessons, hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';

type StageDraft = { id: number | null; title: string; summary: string };

const toOrder = (stages: AdminLessonStage[]): LessonOrder =>
    stages.map(s => ({ id: s.id, lessons: s.lessons.map(l => l.id) }));

/** Swaps items i and i + by; null when that leaves the list. */
function swapped<T>(list: T[], i: number, by: number): T[] | null {
    if (i + by < 0 || i + by >= list.length) return null;
    const out = [...list];
    [out[i], out[i + by]] = [out[i + by], out[i]];
    return out;
}

interface MoveButtonsProps {
    /** Id prefix of the two buttons, for putting the focus back. */
    id: string;
    upLabel: string;
    downLabel: string;
    first: boolean;
    last: boolean;
    blocked: boolean;
    onMove: (by: number, control: 'up' | 'down') => void;
}

// aria-disabled, not disabled: a row that reaches the end keeps the focus.
function MoveButtons({ id, upLabel, downLabel, first, last, blocked, onMove }: MoveButtonsProps) {
    return (
        <>
            <Button type="button" variant="ghost" size="icon" id={`${id}-up`} aria-disabled={first || blocked}
                className="aria-disabled:opacity-40" aria-label={upLabel} onClick={() => onMove(-1, 'up')}>
                <ArrowUp className="h-4 w-4" />
            </Button>
            <Button type="button" variant="ghost" size="icon" id={`${id}-down`} aria-disabled={last || blocked}
                className="aria-disabled:opacity-40" aria-label={downLabel} onClick={() => onMove(1, 'down')}>
                <ArrowDown className="h-4 w-4" />
            </Button>
        </>
    );
}

export default function LessonListPage() {
    const t = useTranslations('Admin');
    const { user } = useAuth();
    const confirm = useConfirm();
    const canPublish = hasPerm(user, 'judge.publish_lesson');
    const { course } = useAdminCourse();
    const { data: stages, error, refetch, isError, isFetching, isFetchedAfterMount } = useQuery({
        queryKey: ['admin-lessons', course?.id],
        queryFn: async () => (await adminLessonApi.list(course!.id)).data.stages,
        enabled: !!course,
        staleTime: 0,
    });
    // A reorder sends the whole list, so a stale one would undo moves already saved.
    const canReorder = isFetchedAfterMount && !isFetching && !isError;
    const [stageDraft, setStageDraft] = useState<StageDraft | null>(null);
    const [savingStage, setSavingStage] = useState(false);
    // A new object each time, so the same control can be focused again.
    const [focusOn, setFocusOn] = useState<{ id: string; from: Element | null } | null>(null);
    const busy = useRef(false);

    // Moving a row (above all to another stage) or deleting it drops the focus.
    // Set only after the reload, so the row is already in its new place.
    useEffect(() => {
        if (!focusOn) return;
        // Leave it alone if the user has moved on, e.g. into a dialog.
        const active = document.activeElement;
        if (active === document.body || active === focusOn.from) document.getElementById(focusOn.id)?.focus();
    }, [focusOn]);

    // One write at a time, then reload whatever happened: after a 409 the list
    // on screen is the stale one.
    const run = async (action: () => Promise<unknown>, success: string, focus?: string) => {
        if (busy.current) return false;
        busy.current = true;
        const from = document.activeElement;
        let ok = false;
        try {
            await action();
            toast.success(success);
            ok = true;
        } catch (err) {
            toast.error(apiErrorMessage(err, t('lessons.actionError')));
        }
        await refetch();
        busy.current = false;
        if (focus) setFocusOn({ id: focus, from });
        return ok;
    };

    const reorder = (order: LessonOrder | null, focus: string) => {
        if (order && canReorder) run(() => adminLessonApi.reorder(course!.id, order), t('lessons.orderSaved'), focus);
    };

    const moveStage = (i: number, by: number, control: 'up' | 'down') => {
        reorder(swapped(toOrder(stages!), i, by), `stage-${stages![i].id}-${control}`);
    };

    const moveLesson = (s: number, i: number, by: number, control: 'up' | 'down') => {
        const order = toOrder(stages!);
        const lessons = swapped(order[s].lessons, i, by);
        if (!lessons) return;
        order[s].lessons = lessons;
        reorder(order, `lesson-${stages![s].lessons[i].id}-${control}`);
    };

    const moveToStage = (id: number, target: number) => {
        const order = toOrder(stages!).map(s => ({
            id: s.id,
            lessons: [...s.lessons.filter(x => x !== id), ...(s.id === target ? [id] : [])],
        }));
        reorder(order, `lesson-${id}-stage`);
    };

    const unpublish = async (l: AdminLessonRow) => {
        if (!await confirm(t('lessons.unpublishConfirm', { title: l.title }), { confirmText: t('lessons.unpublish') })) return;
        run(() => adminLessonApi.unpublish(l.id), t('lessons.unpublished'), `lesson-${l.id}-publish`);
    };

    const remove = async (l: AdminLessonRow) => {
        const ok = await confirm(t('lessons.deleteConfirm', { title: l.title }),
            { variant: 'danger', confirmText: t('common.delete') });
        if (ok) run(() => adminLessonApi.remove(l.id), t('lessons.deleted'), 'lessons-new');
    };

    const removeStage = async (s: AdminLessonStage) => {
        const ok = await confirm(t('lessons.deleteStageConfirm', { title: s.title }),
            { variant: 'danger', confirmText: t('common.delete') });
        if (ok) run(() => adminLessonApi.removeStage(s.id), t('lessons.stageDeleted'), 'lessons-new');
    };

    const saveStage = async (e: React.FormEvent) => {
        e.preventDefault();
        const { id, ...data } = stageDraft!;
        setSavingStage(true);
        const ok = await run(
            () => id === null ? adminLessonApi.createStage({ ...data, course_id: course!.id }) : adminLessonApi.updateStage(id, data),
            t('lessons.stageSaved'));
        setSavingStage(false);
        if (ok) setStageDraft(null);
    };

    const query = course ? `?khoa=${course.id}` : '';

    return (
        <div className="space-y-6">
            <div className="flex flex-col md:flex-row justify-between items-start md:items-center gap-4">
                <div>
                    <h1 className="text-3xl font-bold flex items-center gap-3">
                        <Route className="text-primary" size={30} />
                        {t('lessons.title')}
                    </h1>
                    <p className="text-muted-foreground mt-1">{t('lessons.subtitle')}</p>
                </div>
                <div className="flex flex-wrap gap-2">
                    <Link href={`/admin/lessons/stats${query}`}
                        className="inline-flex h-11 sm:h-9 items-center gap-2 rounded-md border px-4 text-sm font-medium hover:bg-accent">
                        <ChartColumn className="h-4 w-4" />
                        {t('lessons.stats')}
                    </Link>
                    <Link href={`/admin/lessons/tracks${query}`}
                        className="inline-flex h-11 sm:h-9 items-center gap-2 rounded-md border px-4 text-sm font-medium hover:bg-accent">
                        <Waypoints className="h-4 w-4" />
                        {t('lessons.tracks')}
                    </Link>
                    {canPublish && course && (
                        <Button variant="outline" onClick={() => setStageDraft({ id: null, title: '', summary: '' })}>
                            <Plus className="h-4 w-4" />
                            {t('lessons.newStage')}
                        </Button>
                    )}
                    {canWriteLessons(user) && (
                        <Link href={`/admin/lessons/create${query}`} id="lessons-new"
                            className="inline-flex h-11 sm:h-9 items-center gap-2 rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground hover:bg-primary/90">
                            <Plus className="h-4 w-4" />
                            {t('lessons.newLesson')}
                        </Link>
                    )}
                </div>
            </div>

            <CourseBar canManage={canPublish} />

            {stages && isError && (
                <ErrorState message={apiErrorMessage(error, t('lessons.loadError'))} onRetry={() => refetch()} />
            )}

            {!course ? null : !stages ? (
                error
                    ? <ErrorState message={apiErrorMessage(error, t('lessons.loadError'))} onRetry={() => refetch()} />
                    : <p className="text-muted-foreground">{t('common.loading')}</p>
            ) : stages.length === 0 ? (
                <p className="text-muted-foreground">{t('lessons.noStages')}</p>
            ) : stages.map((stage, s) => (
                <section key={stage.id} className="space-y-2">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                            <h2 className="text-xl font-semibold">{stage.title}</h2>
                            {stage.summary && <p className="text-sm text-muted-foreground">{stage.summary}</p>}
                        </div>
                        {canPublish && (
                            <div className="flex">
                                <MoveButtons id={`stage-${stage.id}`} first={s === 0} last={s === stages.length - 1}
                                    blocked={!canReorder}
                                    upLabel={t('lessons.moveStageUp', { title: stage.title })}
                                    downLabel={t('lessons.moveStageDown', { title: stage.title })}
                                    onMove={(by, control) => moveStage(s, by, control)} />
                                <Button type="button" variant="ghost" size="icon"
                                    aria-label={t('lessons.editStageNamed', { title: stage.title })}
                                    onClick={() => setStageDraft({ id: stage.id, title: stage.title, summary: stage.summary })}>
                                    <Edit className="h-4 w-4" />
                                </Button>
                                <Button type="button" variant="ghost" size="icon" className="text-destructive"
                                    aria-label={t('lessons.deleteStageNamed', { title: stage.title })}
                                    onClick={() => removeStage(stage)}>
                                    <Trash2 className="h-4 w-4" />
                                </Button>
                            </div>
                        )}
                    </div>
                    <div className="border rounded-lg overflow-x-auto">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>{t('lessons.colTitle')}</TableHead>
                                    <TableHead>{t('lessons.colAuthor')}</TableHead>
                                    <TableHead>{t('lessons.colProblems')}</TableHead>
                                    <TableHead>{t('lessons.colStatus')}</TableHead>
                                    <TableHead className="hidden 2xl:table-cell">{t('lessons.colUpdated')}</TableHead>
                                    <TableHead className="text-right">{t('common.actions')}</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {stage.lessons.length === 0 ? (
                                    <TableRow>
                                        <TableCell colSpan={6} className="text-center py-6 text-muted-foreground">
                                            {t('lessons.emptyStage')}
                                        </TableCell>
                                    </TableRow>
                                ) : stage.lessons.map((l, i) => (
                                    <TableRow key={l.id}>
                                        <TableCell className="font-medium min-w-48">{l.title}</TableCell>
                                        <TableCell>{l.author?.username || '—'}</TableCell>
                                        <TableCell>{l.problem_count}</TableCell>
                                        <TableCell>
                                            <Badge variant={l.is_public ? 'success' : 'secondary'} className="whitespace-nowrap">
                                                {t(l.is_public ? 'lessons.live' : 'lessons.draft')}
                                            </Badge>
                                        </TableCell>
                                        <TableCell className="hidden 2xl:table-cell text-sm text-muted-foreground whitespace-nowrap">
                                            {formatDateTime(l.updated_at)}
                                        </TableCell>
                                        <TableCell>
                                            <div className="flex items-center justify-end gap-1">
                                                {(canPublish || !l.is_public) && (
                                                    <Link href={`/admin/lessons/${l.id}/edit`}
                                                        aria-label={t('lessons.editNamed', { title: l.title })}
                                                        className="inline-flex h-11 w-11 sm:h-9 sm:w-9 items-center justify-center rounded-md hover:bg-accent">
                                                        <Edit className="h-4 w-4" />
                                                    </Link>
                                                )}
                                                {canPublish && (
                                                    <>
                                                        <Button type="button" variant="outline" size="sm" id={`lesson-${l.id}-publish`}
                                                            aria-label={t(l.is_public ? 'lessons.unpublishNamed' : 'lessons.publishNamed', { title: l.title })}
                                                            onClick={() => l.is_public
                                                                ? unpublish(l)
                                                                : run(() => adminLessonApi.publish(l.id), t('lessons.published'))}>
                                                            {t(l.is_public ? 'lessons.unpublish' : 'lessons.publish')}
                                                        </Button>
                                                        <MoveButtons id={`lesson-${l.id}`} first={i === 0}
                                                            last={i === stage.lessons.length - 1} blocked={!canReorder}
                                                            upLabel={t('lessons.moveUp', { title: l.title })}
                                                            downLabel={t('lessons.moveDown', { title: l.title })}
                                                            onMove={(by, control) => moveLesson(s, i, by, control)} />
                                                        <Select id={`lesson-${l.id}-stage`} className="w-40 pr-9 text-ellipsis aria-disabled:opacity-50"
                                                            aria-disabled={!canReorder}
                                                            aria-label={t('lessons.stageOf', { title: l.title })}
                                                            value={stage.id}
                                                            onChange={e => moveToStage(l.id, Number(e.target.value))}>
                                                            {stages.map(x => <option key={x.id} value={x.id}>{x.title}</option>)}
                                                        </Select>
                                                        {!l.is_public && (
                                                            <Button type="button" variant="ghost" size="icon" className="text-destructive"
                                                                aria-label={t('lessons.deleteNamed', { title: l.title })}
                                                                onClick={() => remove(l)}>
                                                                <Trash2 className="h-4 w-4" />
                                                            </Button>
                                                        )}
                                                    </>
                                                )}
                                            </div>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </div>
                </section>
            ))}

            <Dialog open={stageDraft !== null} onOpenChange={open => { if (!open) setStageDraft(null); }}>
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>{t(stageDraft?.id == null ? 'lessons.newStage' : 'lessons.editStageTitle')}</DialogTitle>
                        <DialogDescription>{t('lessons.stageDialogDesc')}</DialogDescription>
                    </DialogHeader>
                    {stageDraft && (
                        <form onSubmit={saveStage} className="grid gap-4">
                            <div className="grid gap-2">
                                <Label htmlFor="stage-title">{t('lessons.stageTitle')}</Label>
                                <Input id="stage-title" value={stageDraft.title} maxLength={100} required
                                    onChange={e => setStageDraft({ ...stageDraft, title: e.target.value })} />
                            </div>
                            <div className="grid gap-2">
                                <Label htmlFor="stage-summary">{t('lessons.stageSummary')}</Label>
                                <Textarea id="stage-summary" value={stageDraft.summary}
                                    onChange={e => setStageDraft({ ...stageDraft, summary: e.target.value })} />
                            </div>
                            <DialogFooter>
                                <Button type="button" variant="outline" onClick={() => setStageDraft(null)}>{t('common.cancel')}</Button>
                                <Button type="submit" loading={savingStage} disabled={savingStage}>{t('common.save')}</Button>
                            </DialogFooter>
                        </form>
                    )}
                </DialogContent>
            </Dialog>
        </div>
    );
}
