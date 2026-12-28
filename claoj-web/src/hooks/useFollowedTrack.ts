import { useQuery } from '@tanstack/react-query';
import { lessonApi, type LearnPath } from '@/lib/lessons';
import { trackCount, trackLessonHref, trackNext } from '@/lib/lessonTrack';

/**
 * The track the reader follows, with their progress and next lesson. null when
 * there is none, and when it cannot be loaded: the course's own next lesson serves then.
 */
export function useFollowedTrack(path: LearnPath | null | undefined) {
    const slug = path?.following?.slug;
    const { data, isLoading } = useQuery({
        queryKey: ['lesson-tracks'],
        queryFn: async () => (await lessonApi.tracks()).data,
        enabled: !!slug,
        staleTime: 5 * 60 * 1000,
    });
    const track = data?.tracks.find((x) => x.slug === slug);
    if (!path || !data || !track) return { loading: isLoading, followed: null };
    const lessons = path.stages.flatMap((s) => s.lessons);
    const next = trackNext(track, lessons, data.requires);
    return {
        loading: false,
        followed: {
            slug: track.slug,
            // The chart opens at the level that has the next lesson.
            href: `/learn/lo-trinh/${track.slug}?muc=${next?.level ?? 1}`,
            title: track.title,
            core: trackCount(track, lessons, 1),
            all: trackCount(track, lessons, 3),
            next: next && { number: next.lesson.number, title: next.lesson.title, slug: next.lesson.slug, href: trackLessonHref(next.lesson.slug, track.slug, next.level) },
        },
    };
}
