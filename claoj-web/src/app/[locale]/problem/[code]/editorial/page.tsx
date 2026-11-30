import { cache } from 'react';
import { NextIntlClientProvider } from 'next-intl';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import type { Solution } from '@/types';
import EditorialPageContent from './EditorialPageContent';
import { fetchPublic, notFoundForGuest } from '@/lib/serverFetch';
import { editorialMetaValues, pageMetadata } from '@/lib/seo';

// cache(): generateMetadata and the page share one backend call per request.
// Anonymous on purpose (public data only); a signed-in user on an editorial the
// guest cannot see gets an empty `initial` and the client refetches.
const fetchSolution = cache((code: string) => fetchPublic<Solution>(`/problem/${code}/solution`));
const fetchProblem = cache((code: string) => fetchPublic<{ name: string }>(`/problem/${code}`));

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; code: string }>;
}): Promise<Metadata> {
  const { locale, code } = await params;

  const { data: solution, missing } = await fetchSolution(code);
  await notFoundForGuest(missing);

  const { data: problem } = await fetchProblem(code);
  const meta = await pageMetadata(locale, 'editorial', `/problem/${code}/editorial`, editorialMetaValues(code, problem?.name));
  // Not public yet (API 403) or the API failed: the server HTML has no editorial
  // text, so keep the empty shell out of the index.
  return solution ? meta : { ...meta, robots: { index: false, follow: true } };
}

export default async function ProblemEditorialPage({
  params,
}: {
  params: Promise<{ locale: string; code: string }>;
}) {
  const { locale, code } = await params;
  const messages = await messagesFor(locale);

  const { data: solution, missing } = await fetchSolution(code);
  await notFoundForGuest(missing);

  const { data: problem } = await fetchProblem(code);

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <EditorialPageContent
        code={code}
        initial={solution ? { solution, problemName: problem?.name ?? '' } : null}
      />
    </NextIntlClientProvider>
  );
}
