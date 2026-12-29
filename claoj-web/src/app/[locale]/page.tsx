import { NextIntlClientProvider } from 'next-intl';
import { getLocale, getTranslations } from 'next-intl/server';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import { fetchPublic } from '@/lib/serverFetch';
import type { LearnPath } from '@/lib/lessons';
import type { BlogPost, Contest } from '@/types';
import HomePageContent from './HomePageContent';

const SITE_URL = process.env.SITE_URL || 'https://claoj.edu.vn';

export async function generateMetadata({ params }: { params: Promise<{ locale: string }> }): Promise<Metadata> {
  const { locale } = await params;
  const t = await getTranslations({ locale, namespace: 'SEO' });

  return {
    title: t('home.title'),
    description: t('home.description'),
    alternates: { canonical: `${SITE_URL}` },
    openGraph: {
      title: t('home.title'),
      description: t('home.description'),
      type: 'website',
      locale: locale === 'vi' ? 'vi_VN' : 'en_US',
      url: `${SITE_URL}`,
      siteName: 'CLAOJ',
    },
  };
}

export default async function HomePage({ params }: { params: Promise<{ locale: string }> }) {
  const { locale } = await params;
  const messages = await messagesFor(locale, ["Admin.banner", "Admin.dashboard.newProblem", "Admin.dashboard.newContest", "Admin.nav.tickets"]);
  // Server-render the feed's first screen so it paints before hydration. A slow
  // or dead API leaves them null: the client then fetches the feed as it always did, and a
  // guest sees no pointer to the first lesson.
  const [blogs, contests, lessons] = await Promise.all([
    fetchPublic<{ data: BlogPost[] }>('/blogs?page_size=5&page=1'),
    fetchPublic<{ results: Contest[] }>('/contests?page_size=100'),
    fetchPublic<LearnPath>('/lessons'),
  ]);

  const first = lessons.data?.stages.flatMap(stage => stage.lessons)[0];

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      <HomePageContent initial={{ posts: blogs.data?.data ?? null, contests: contests.data?.results ?? null, lesson: first ? { slug: first.slug, title: first.title, number: first.number } : null }} />
    </NextIntlClientProvider>
  );
}
