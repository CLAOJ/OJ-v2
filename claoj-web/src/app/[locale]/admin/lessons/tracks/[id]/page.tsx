'use client';

import { useTranslations } from 'next-intl';
import { useParams } from 'next/navigation';
import { useQuery } from '@tanstack/react-query';
import { TrackForm } from '@/components/admin/TrackForm';
import { useAuth } from '@/components/providers/AuthProvider';
import { ErrorState } from '@/components/ui/ErrorState';
import { useAdminCourse } from '@/hooks/useAdminCourse';
import { apiErrorMessage } from '@/lib/apiError';
import { adminLessonApi } from '@/lib/lessons';
import { hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';

export default function EditTrackPage() {
    const t = useTranslations('Admin');
    const canPublish = hasPerm(useAuth().user, 'judge.publish_lesson');
    const { id } = useParams<{ id: string }>();
    const isNew = id === 'new';
    const { course, error: courseError, refetch: refetchCourses } = useAdminCourse();
    // Read once per visit: the form owns the text and the version from here on.
    const { data, error: loadError, refetch } = useQuery({
        queryKey: ['admin-lesson-track', id, course?.id],
        queryFn: async () => {
            const [tracks, lessons] = await Promise.all([adminLessonApi.tracks(course!.id), adminLessonApi.list(course!.id)]);
            return { ...tracks.data, stages: lessons.data.stages };
        },
        enabled: !!course,
        gcTime: 0,
        staleTime: Infinity,
    });
    const error = courseError ?? loadError;
    const track = data?.tracks.find(x => String(x.id) === id) ?? null;

    return (
        <div className="space-y-6">
            <h1 className="text-3xl font-bold">{t(isNew ? 'lessons.newTrack' : 'lessons.editTrack')}</h1>
            {course && <p className="text-muted-foreground">{t('lessons.courseNamed', { title: course.title })}</p>}
            {!data || !course ? (
                error ? <ErrorState message={apiErrorMessage(error, t('lessons.tracksLoadError'))} onRetry={() => (course ? refetch() : refetchCourses())} />
                    : <p className="text-muted-foreground">{t('common.loading')}</p>
            ) : (track || isNew) && (canPublish || !track?.is_public) ? (
                <TrackForm key={id} courseId={course.id} track={track} position={data.tracks.length + 1} stages={data.stages}
                    requires={data.requires} canPublish={canPublish} />
            ) : (
                <div className="rounded-lg border bg-muted/40 p-4 space-y-2">
                    <p>{t(track ? 'lessons.trackLocked' : 'lessons.trackMissing')}</p>
                    <Link href={`/admin/lessons/tracks?khoa=${course.id}`} className="text-primary underline">{t('common.back')}</Link>
                </div>
            )}
        </div>
    );
}
