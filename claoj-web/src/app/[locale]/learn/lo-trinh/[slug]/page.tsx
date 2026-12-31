import { cache } from 'react';
import { NextIntlClientProvider } from 'next-intl';
import type { Metadata } from 'next';
import { notFound } from 'next/navigation';
import { messagesFor } from '@/i18n/scope';
import type { LearnPath } from '@/lib/lessons';
import type { LessonTracks } from '@/lib/lessonTrack';
import { fetchPublic } from '@/lib/serverFetch';
import { pageMetadata } from '@/lib/seo';
import TrackPageContent from './TrackPageContent';

// cache(): generateMetadata and the page share one backend call per request.
const fetchTracks = cache(() => fetchPublic<LessonTracks>('/lesson-tracks'));

type Props = { params: Promise<{ locale: string; slug: string }> };

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { locale, slug } = await params;
  const { data } = await fetchTracks();
  const track = data?.tracks.find((x) => x.slug === slug);
  if (data && !track) notFound();

  const meta = await pageMetadata(locale, 'track', `/learn/lo-trinh/${slug}`, {
    title: track?.title ?? slug,
    summary: track?.summary || track?.title || slug,
  });
  // The API failed: no text in the server HTML, so keep it out of the index.
  return track ? meta : { ...meta, robots: { index: false, follow: true } };
}

export default async function TrackPage({ params }: Props) {
  const { locale, slug } = await params;
  const [messages, { data: tracks }] = await Promise.all([messagesFor(locale), fetchTracks()]);
  const track = tracks?.tracks.find((x) => x.slug === slug);
  if (tracks && !track) notFound();
  const path = track ? (await fetchPublic<LearnPath>(`/lessons?course=${encodeURIComponent(track.course)}`)).data : null;

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <TrackPageContent slug={slug} initialPath={path} initialTracks={tracks} />
    </NextIntlClientProvider>
  );
}
