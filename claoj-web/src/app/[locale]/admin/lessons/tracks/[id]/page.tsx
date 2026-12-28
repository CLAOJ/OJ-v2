'use client';

import { useTranslations } from 'next-intl';
import { useParams } from 'next/navigation';
import { useQuery } from '@tanstack/react-query';
import { TrackForm } from '@/components/admin/TrackForm';
import { useAuth } from '@/components/providers/AuthProvider';
import { ErrorState } from '@/components/ui/ErrorState';
import { apiErrorMessage } from '@/lib/apiError';
import { adminLessonApi } from '@/lib/lessons';
import { hasPerm } from '@/lib/permissions';
import { Link } from '@/navigation';

export default function EditTrackPage() {
    const t = useTranslations('Admin');
    const canPublish = hasPerm(useAuth().user, 'judge.publish_lesson');
    const { id } = useParams<{ id: string }>();
    const isNew = id === 'new';
    // Read once per visit: the form owns the text and the version from here on.
    const { data, error, refetch } = useQuery({
        queryKey: ['admin-lesson-track', id],
        queryFn: async () => {
            const [tracks, lessons] = await Promise.all([adminLessonApi.tracks(), adminLessonApi.list()]);
            return { ...tracks.data, stages: lessons.data.stages };
        },
        gcTime: 0,
        staleTime: Infinity,
    });
    const track = data?.tracks.find(x => String(x.id) === id) ?? null;

    return (
        <div className="space-y-6">
            <h1 className="text-3xl font-bold">{t(isNew ? 'lessons.newTrack' : 'lessons.editTrack')}</h1>
            {!data ? (
                error ? <ErrorState message={apiErrorMessage(error, t('lessons.tracksLoadError'))} onRetry={() => refetch()} />
                    : <p className="text-muted-foreground">{t('common.loading')}</p>
            ) : (track || isNew) && (canPublish || !track?.is_public) ? (
                <TrackForm key={id} track={track} position={data.tracks.length + 1} stages={data.stages}
                    requires={data.requires} canPublish={canPublish} />
            ) : (
                <div className="rounded-lg border bg-muted/40 p-4 space-y-2">
                    <p>{t(track ? 'lessons.trackLocked' : 'lessons.trackMissing')}</p>
                    <Link href="/admin/lessons/tracks" className="text-primary underline">{t('common.back')}</Link>
                </div>
            )}
        </div>
    );
}
