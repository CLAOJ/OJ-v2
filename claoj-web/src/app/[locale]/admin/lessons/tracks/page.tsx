'use client';

import { useTranslations } from 'next-intl';
import { useQuery } from '@tanstack/react-query';
import { ArrowLeft, Pencil, Plus, Trash2, Waypoints } from 'lucide-react';
import { toast } from 'sonner';
import { CourseBar } from '@/components/admin/CourseBar';
import { useAuth } from '@/components/providers/AuthProvider';
import { useConfirm } from '@/components/providers/ConfirmProvider';
import { Badge } from '@/components/ui/Badge';
import { Button } from '@/components/ui/Button';
import { ErrorState } from '@/components/ui/ErrorState';
import { apiErrorMessage } from '@/lib/apiError';
import { useAdminCourse } from '@/hooks/useAdminCourse';
import { adminLessonApi, type AdminLessonTrack } from '@/lib/lessons';
import { hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';

export default function TrackListPage() {
    const t = useTranslations('Admin');
    const confirm = useConfirm();
    const canPublish = hasPerm(useAuth().user, 'judge.publish_lesson');
    const { course } = useAdminCourse();
    const query = course ? `?khoa=${course.id}` : '';
    const { data: tracks, error, refetch } = useQuery({
        queryKey: ['admin-lesson-tracks', course?.id],
        queryFn: async () => (await adminLessonApi.tracks(course!.id)).data,
        enabled: !!course,
        select: data => data.tracks,
        staleTime: 0,
    });

    const remove = async (track: AdminLessonTrack) => {
        const ok = await confirm(t('lessons.deleteTrackConfirm', { title: track.title }),
            { variant: 'danger', confirmText: t('common.delete') });
        if (!ok) return;
        try {
            await adminLessonApi.removeTrack(track.id);
            toast.success(t('lessons.trackDeleted'));
        } catch (err) {
            toast.error(apiErrorMessage(err, t('lessons.actionError')));
        }
        refetch();
    };

    return (
        <div className="space-y-6">
            <Link href={`/admin/lessons${query}`} className="inline-flex items-center gap-2 py-2 text-sm text-muted-foreground hover:text-foreground">
                <ArrowLeft className="h-4 w-4" />
                {t('lessons.statsBack')}
            </Link>
            <div className="flex flex-wrap items-center justify-between gap-4">
                <div>
                    <h1 className="text-3xl font-bold flex items-center gap-3">
                        <Waypoints className="text-primary" size={30} />
                        {t('lessons.tracks')}
                    </h1>
                    <p className="text-muted-foreground mt-1">{t('lessons.tracksSubtitle')}</p>
                </div>
                <Link href={`/admin/lessons/tracks/new${query}`}
                    className="inline-flex h-11 sm:h-9 items-center gap-2 rounded-md bg-primary px-4 text-sm font-medium text-primary-foreground hover:bg-primary/90">
                    <Plus className="h-4 w-4" />
                    {t('lessons.newTrack')}
                </Link>
            </div>

            <CourseBar />

            {error && <ErrorState message={apiErrorMessage(error, t('lessons.tracksLoadError'))} onRetry={() => refetch()} />}
            {!course ? null : !tracks ? (
                !error && <p className="text-muted-foreground">{t('common.loading')}</p>
            ) : tracks.length === 0 ? (
                <p className="text-muted-foreground">{t('lessons.noTracks')}</p>
            ) : (
                <ul className="divide-y rounded-md border bg-card">
                    {tracks.map(track => (
                        <li key={track.id} className="flex flex-wrap items-center gap-x-4 gap-y-2 px-4 py-3">
                            <span className="min-w-48 flex-1">
                                <span className="block font-medium">{track.title}</span>
                                <span className="text-sm text-muted-foreground">
                                    {t(track.kind === 'exam' ? 'lessons.trackExam' : 'lessons.trackTopic')} · {t('lessons.trackCounts', {
                                        counts: [1, 2, 3].map(n => track.items.filter(it => it.level <= n).length).join(' / '),
                                    })}
                                </span>
                            </span>
                            <Badge variant={track.is_public ? 'success' : 'secondary'}>{t(track.is_public ? 'lessons.live' : 'lessons.draft')}</Badge>
                            <span className="flex">
                                {(canPublish || !track.is_public) && (
                                    <Link href={`/admin/lessons/tracks/${track.id}${query}`} aria-label={t('lessons.editNamed', { title: track.title })}
                                        className="inline-flex h-11 w-11 items-center justify-center rounded-md hover:bg-accent sm:h-9 sm:w-9">
                                        <Pencil className="h-4 w-4" />
                                    </Link>
                                )}
                                {canPublish && !track.is_public && (
                                    <Button type="button" variant="ghost" size="icon" className="text-destructive"
                                        aria-label={t('lessons.deleteNamed', { title: track.title })} onClick={() => remove(track)}>
                                        <Trash2 className="h-4 w-4" />
                                    </Button>
                                )}
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}
