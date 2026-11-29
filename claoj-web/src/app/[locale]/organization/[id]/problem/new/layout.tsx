import type { Metadata } from 'next';
import { sectionLayout } from '@/components/providers/ScopedIntl';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; id: string }>;
}): Promise<Metadata> {
  const { locale } = await params;
  return pageMetadata(locale, 'orgNewProblem');
}

// Reuses the admin form components, which read the Admin namespace.
export default sectionLayout(['Admin']);