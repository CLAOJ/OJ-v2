import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; code: string }>;
}): Promise<Metadata> {
  const { locale, code } = await params;
  return pageMetadata(locale, 'problemTickets', `/problem/${code}/tickets`, { code });
}

export default function Layout({ children }: { children: React.ReactNode }) {
  return children;
}