import type { Metadata } from 'next';
import { sectionLayout } from '@/components/providers/ScopedIntl';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string }>;
}): Promise<Metadata> {
  const { locale } = await params;
  return pageMetadata(locale, 'settings');
}

export default sectionLayout(['Settings']);