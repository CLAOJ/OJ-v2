import { cache } from 'react';
import { NextIntlClientProvider } from 'next-intl';
import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { messagesFor } from '@/i18n/scope';
import type { CourseStats, LearnPath } from '@/lib/lessons';
import type { LessonTracks } from '@/lib/lessonTrack';
import { fetchPublic } from '@/lib/serverFetch';
import { pageMetadata } from '@/lib/seo';
import CoursePageContent from './CoursePageContent';

// cache(): generateMetadata and the page share one backend call per request.
const fetchPath = cache((slug: string) => fetchPublic<LearnPath>(`/lessons?course=${encodeURIComponent(slug)}`));

type Props = { params: Promise<{ locale: string; slug: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale, slug } = await params;
  const { data, missing } = await fetchPath(slug);
  if (missing) notFound();

  const meta = await pageMetadata(locale, 'course', `/learn/khoa/${slug}`, {
    title: data?.course.title ?? slug,
    summary: data?.course.summary || data?.course.title || slug,
  });
  // The API failed: no text in the server HTML, so keep it out of the index.
  return data ? meta : { ...meta, robots: { index: false, follow: true } };
}

export default async function CoursePage({ params }: Props) {
  const { locale, slug } = await params;
  // Anonymous, so the HTML is safe to cache; progress is fetched in the browser.
  const [messages, { data, missing }, { data: tracks }, { data: stats }] = await Promise.all([
    messagesFor(locale),
    fetchPath(slug),
    fetchPublic<LessonTracks>('/lesson-tracks'),
    fetchPublic<CourseStats>(`/lesson-stats?course=${encodeURIComponent(slug)}`),
  ]);
  if (missing) notFound();

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <CoursePageContent slug={slug} initial={data} tracks={tracks?.tracks.filter((x) => x.course === slug)} stats={stats} />
    </NextIntlClientProvider>
  );
}
