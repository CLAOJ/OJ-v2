import type { Metadata } from 'next';
import { getTranslations } from 'next-intl/server';
import { pageMetadata } from '@/lib/seo';
import { fetchOrganizationName } from '@/lib/serverFetch';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; id: string }>;
}): Promise<Metadata> {
  const { locale, id } = await params;
  const { data: org } = await fetchOrganizationName(id);
  const t = await getTranslations({ locale, namespace: 'SEO.organizationBlog' });
  return pageMetadata(locale, 'organizationBlog', `/organization/${id}/blog`, {
    name: org?.name ?? t('fallback'),
  });
}

export default function Layout({ children }: { children: React.ReactNode }) {
  return children;
}