import { cache } from 'react';
import { NextIntlClientProvider } from 'next-intl';
import { getLocale, getTranslations } from 'next-intl/server';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import type { ContestDetail } from '@/types';
import ContestPageContent from './ContestPageContent';
import { ContestJsonLd } from '@/components/seo';
import { contestFormatLabel } from '@/lib/utils';
import { fetchPublic, notFoundForGuest } from '@/lib/serverFetch';

const SITE_URL = process.env.SITE_URL || 'https://claoj.edu.vn';

// Fetch contest data for metadata (server-side)
// cache(): generateMetadata and the page share one backend call per request.
// Anonymous on purpose (public data only); the client refetches the
// visitor's own view on mount.
const fetchContest = cache((key: string) => fetchPublic<ContestDetail>(`/contest/${key}`));

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; key: string }>;
}): Promise<Metadata> {
  const { locale, key } = await params;

  // Try to fetch contest data
  const { data: contest, missing } = await fetchContest(key);
  await notFoundForGuest(missing);

  const t = await getTranslations({ locale, namespace: 'SEO.contest' });

  if (contest) {
    // start_time/end_time arrive as ISO strings; comparing a Date with a string is always false.
    const now = Date.now();
    const isRunning = now > Date.parse(contest.start_time) && now < Date.parse(contest.end_time);
    const isPast = now > Date.parse(contest.end_time);
    const status = t(isPast ? 'ended' : isRunning ? 'ongoing' : 'upcoming');
    // 'default' picks the message's own wording ("Kỳ thi CLAOJ").
    const format = contestFormatLabel(contest.format, 'default');

    const title = contest.name;
    const description = contest.summary || t('description', { name: contest.name, format, status });

    return {
      title,
      description,
      alternates: { canonical: `${SITE_URL}/contest/${key}` },
      openGraph: {
        title,
        description,
        type: 'website',
        locale: locale === 'vi' ? 'vi_VN' : 'en_US',
        url: `${SITE_URL}/contest/${key}`,
        siteName: 'CLAOJ',
      },
    };
  }

  // Signed-in visitor on a contest the anonymous fetch cannot see.
  const title = `${t('title')} ${key}`;
  return {
    title,
    openGraph: { title, type: 'website', locale: locale === 'vi' ? 'vi_VN' : 'en_US', siteName: 'CLAOJ' },
  };
}

export default async function ContestPage({
  params,
}: {
  params: Promise<{ locale: string; key: string }>;
}) {
  const { locale } = await params;
  const messages = await messagesFor(locale);
  const { key } = await params;

  // Fetch contest data for JSON-LD
  const { data: contest, missing } = await fetchContest(key);
  await notFoundForGuest(missing);

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      {contest && <ContestJsonLd contest={contest} />}
      <ContestPageContent params={params} initial={contest} />
    </NextIntlClientProvider>
  );
}
