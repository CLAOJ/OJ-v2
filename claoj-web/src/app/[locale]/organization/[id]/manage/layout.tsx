import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; id: string }>;
}): Promise<Metadata> {
  const { locale } = await params;
  return pageMetadata(locale, 'orgManage');
}

export default function Layout({ children }: { children: React.ReactNode }) {
  return children;
}