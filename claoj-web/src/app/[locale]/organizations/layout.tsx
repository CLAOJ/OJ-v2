import type { Metadata } from 'next';
import { sectionLayout } from '@/components/providers/ScopedIntl';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string }>;
}): Promise<Metadata> {
  const { locale } = await params;
  return pageMetadata(locale, 'organizations', '/organizations');
}

// The reader's requests look as on the pages of the Suggest section.
export default sectionLayout(['Suggest.item', 'Suggest.states', 'Suggest.unseen']);
