import { useQuery } from '@tanstack/react-query';
import { useSearchParams } from 'next/navigation';
import { adminLessonApi } from '@/lib/lessons';

/** The course the lesson admin works on: that of `?khoa=<id>`, else the first. */
export function useAdminCourse() {
    const wanted = useSearchParams().get('khoa');
    const { data: courses, error, refetch } = useQuery({
        queryKey: ['admin-courses'],
        queryFn: async () => (await adminLessonApi.courses()).data.courses,
    });
    return { courses, course: courses?.find(c => String(c.id) === wanted) ?? courses?.[0], error, refetch };
}
