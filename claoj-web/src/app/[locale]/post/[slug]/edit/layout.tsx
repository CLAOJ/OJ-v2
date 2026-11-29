import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; slug: string }>;
}): Promise<Metadata> {
  const { locale } = await params;
  return pageMetadata(locale, 'postEdit');
}

export default function Layout({ children }: { children: React.ReactNode }) {
  return children;
}