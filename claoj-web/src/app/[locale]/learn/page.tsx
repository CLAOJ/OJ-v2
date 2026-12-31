import { NextIntlClientProvider } from 'next-intl';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import type { Courses } from '@/lib/lessons';
import { fetchPublic } from '@/lib/serverFetch';
import { pageMetadata } from '@/lib/seo';
import CoursesPageContent from './CoursesPageContent';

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
  const [messages, { data }] = await Promise.all([messagesFor(locale), fetchPublic<Courses>('/courses')]);

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <CoursesPageContent initial={data} />
    </NextIntlClientProvider>
  );
}
