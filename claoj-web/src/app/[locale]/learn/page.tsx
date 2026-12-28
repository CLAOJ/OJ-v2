import { NextIntlClientProvider } from 'next-intl';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import type { CourseStats, LearnPath } from '@/lib/lessons';
import type { LessonTracks } from '@/lib/lessonTrack';
import { fetchPublic } from '@/lib/serverFetch';
import { pageMetadata } from '@/lib/seo';
import LearnPageContent from './LearnPageContent';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string }>;
}): Promise<Metadata> {
  const { locale } = await params;
  return pageMetadata(locale, 'learn', '/learn');
}

export default async function LearnPage({
  params,
}: {
  params: Promise<{ locale: string }>;
}) {
  const { locale } = await params;
  // Anonymous, so the HTML is safe to cache; progress is fetched in the browser.
  const [messages, { data }, { data: tracks }, { data: stats }] = await Promise.all([
    messagesFor(locale),
    fetchPublic<LearnPath>('/lessons'),
    fetchPublic<LessonTracks>('/lesson-tracks'),
    fetchPublic<CourseStats>('/lesson-stats'),
  ]);

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <LearnPageContent initial={data} tracks={tracks?.tracks} stats={stats} />
    </NextIntlClientProvider>
  );
}
