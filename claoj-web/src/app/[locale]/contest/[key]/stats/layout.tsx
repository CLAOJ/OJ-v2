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
  return pageMetadata(locale, 'contestStats', `/contest/${key}/stats`, { name: contest?.name ?? key });
}

export default function Layout({ children }: { children: React.ReactNode }) {
  return children;
}