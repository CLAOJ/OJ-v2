'use client';

import { useTranslations } from 'next-intl';
import { ArrowRight } from 'lucide-react';
import { Link } from '@/navigation';
import LoadingSpinner from '@/components/common/LoadingSpinner';
import Progress from '@/components/lessons/Progress';
import { Badge } from '@/components/ui/Badge';
import { Card } from '@/components/ui/Card';
import { ErrorState } from '@/components/ui/ErrorState';
import { lessonApi, useLessonQuery, type Course, type Courses } from '@/lib/lessons';

export default function CoursesPageContent({ initial }: { initial: Courses | null }) {
    const t = useTranslations('Learn');
    const { data, personal, error, retry } = useLessonQuery('courses', lessonApi.courses, initial);
    const courses = data?.courses ?? [];

    return (
        <div className="mx-auto max-w-5xl space-y-4">
            <header className="space-y-2">
                <h1 className="text-3xl font-bold">{t('title')}</h1>
                {courses.length > 1 && <p className="text-muted-foreground">{t('coursesHint')}</p>}
            </header>
            {error && <ErrorState onRetry={retry} />}
            {!data && !error && <LoadingSpinner />}
            {data && courses.length === 0 && (
                <Card className="p-6 text-center text-muted-foreground">{t('noCourses')}</Card>
            )}
            <ul className="grid gap-4 md:grid-cols-2">
                {courses.map((course) => <CourseCard key={course.slug} course={course} personal={personal} />)}
            </ul>
        </div>
    );
}

function CourseCard({ course, personal }: { course: Course; personal: boolean }) {
    const t = useTranslations('Learn');
    const href = `/learn/khoa/${course.slug}`;
    const joined = personal && course.enrolled_at !== null;
    // A follower's next lesson is the track's, which the course page knows.
    const next = joined && !course.following ? course.next : null;

    return (
        <li>
            <Card className="flex h-full flex-col gap-3 p-5">
                <h2 className="text-xl font-semibold">
                    <Link href={href} className="hover:text-primary hover:underline">{course.title}</Link>
                </h2>
                {course.summary && <p className="text-muted-foreground">{course.summary}</p>}
                {course.lessons > 0
                    ? <p className="text-sm text-muted-foreground">{t('lessonCount', { count: course.lessons })}</p>
                    : <Badge variant="secondary" className="self-start">{t('comingSoon')}</Badge>}
                <div className="mt-auto space-y-3">
                    {joined && course.total > 0 && <Progress label={t('progress')} of={course.title} done={course.completed} total={course.total} />}
                    <Link href={next ? `/learn/${next.slug}` : href} aria-label={next ? undefined : `${t('viewCourse')}: ${course.title}`} className="inline-flex min-h-11 items-center gap-1.5 font-medium text-primary hover:underline sm:min-h-9">
                        {next ? t('continue', { number: next.number, title: next.title }) : t('viewCourse')}
                        <ArrowRight size={16} className="shrink-0" aria-hidden />
                    </Link>
                </div>
            </Card>
        </li>
    );
}
