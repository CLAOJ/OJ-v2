import { cache } from 'react';
import { NextIntlClientProvider } from 'next-intl';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import type { LessonDetail } from '@/lib/lessons';
import { fetchPublic, notFoundForGuest } from '@/lib/serverFetch';
import { pageMetadata } from '@/lib/seo';
import LessonPageContent from './LessonPageContent';

// cache(): generateMetadata and the page share one backend call per request.
const fetchLesson = cache((slug: string) => fetchPublic<LessonDetail>(`/lesson/${encodeURIComponent(slug)}`));

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; slug: string }>;
}): Promise<Metadata> {
  const { locale, slug } = await params;
  const { data: lesson, missing } = await fetchLesson(slug);
  await notFoundForGuest(missing);

  const meta = await pageMetadata(locale, 'lesson', `/learn/${slug}`, {
    title: lesson?.title ?? slug,
    summary: lesson?.summary || lesson?.title || slug,
  });
  // No lesson text in the server HTML (missing, or the API failed): keep it out of the index.
  return lesson ? meta : { ...meta, robots: { index: false, follow: true } };
}

export default async function LessonPage({
  params,
}: {
  params: Promise<{ locale: string; slug: string }>;
}) {
  const { locale, slug } = await params;
  const messages = await messagesFor(locale);
  const { data, missing } = await fetchLesson(slug);
  await notFoundForGuest(missing);

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <LessonPageContent slug={slug} initial={data} />
    </NextIntlClientProvider>
  );
}
