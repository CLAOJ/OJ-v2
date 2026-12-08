import { cache } from 'react';
import { NextIntlClientProvider } from 'next-intl';
import { getLocale, getTranslations } from 'next-intl/server';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import type { ProblemDetail } from '@/types';
import ProblemPageContent from './ProblemPageContent';
import { ProblemJsonLd } from '@/components/seo';
import { fetchPublic, notFoundForGuest } from '@/lib/serverFetch';
import { problemMetaValues } from '@/lib/seo';

const SITE_URL = process.env.SITE_URL || 'https://claoj.edu.vn';

// Fetch problem data for metadata (server-side)
// cache(): generateMetadata and the page share one backend call per request.
// Anonymous on purpose (public data only); the client refetches the
// visitor's own view on mount.
const fetchProblem = cache((code: string) => fetchPublic<ProblemDetail>(`/problem/${code}`));

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; code: string }>;
}): Promise<Metadata> {
  const { locale, code } = await params;

  // Try to fetch problem data
  const { data: problem, missing } = await fetchProblem(code);
  await notFoundForGuest(missing);

  if (problem) {
    const title = `${problem.code}: ${problem.name}`;
    const t = await getTranslations({ locale, namespace: 'SEO.problem' });
    const description = t('description', problemMetaValues(problem));

    return {
      title,
      description,
      alternates: { canonical: `${SITE_URL}/problem/${code}` },
      openGraph: {
        title,
        description,
        type: 'website',
        locale: locale === 'vi' ? 'vi_VN' : 'en_US',
        url: `${SITE_URL}/problem/${code}`,
        siteName: 'CLAOJ',
      },
    };
  }

  // Signed-in visitor on a problem the anonymous fetch cannot see.
  const t = await getTranslations({ locale, namespace: 'SEO.problem' });
  const title = `${t('titlePrefix')} ${code}`;
  return {
    title,
    openGraph: { title, type: 'website', locale: locale === 'vi' ? 'vi_VN' : 'en_US', siteName: 'CLAOJ' },
  };
}

export default async function ProblemPage({
  params,
}: {
  params: Promise<{ locale: string; code: string }>;
}) {
  const { locale } = await params;
  const messages = await messagesFor(locale);
  const { code } = await params;

  // Fetch problem data for JSON-LD
  const { data: problem, missing } = await fetchProblem(code);
  await notFoundForGuest(missing);

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      {problem && <ProblemJsonLd problem={problem} />}
      {/* key: a fresh editor and layout state per problem, so one problem's draft never lands in another. */}
      <ProblemPageContent key={code} params={params} initial={problem} />
    </NextIntlClientProvider>
  );
}
