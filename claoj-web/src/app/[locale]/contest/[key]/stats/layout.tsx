import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';
import { fetchContestName } from '@/lib/serverFetch';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; key: string }>;
}): Promise<Metadata> {
  const { locale, key } = await params;
  const { data: contest } = await fetchContestName(key);
  const meta = await pageMetadata(locale, 'contestStats', `/contest/${key}/stats`, { name: contest?.name ?? key });
  // Every contest stats page is noindex: it duplicates the contest's own
  // scoreboard/problem content with no unique text of its own (GSC soft-404s).
  return { ...meta, robots: { index: false, follow: true } };
}

export default function Layout({ children }: { children: React.ReactNode }) {
  return children;
}