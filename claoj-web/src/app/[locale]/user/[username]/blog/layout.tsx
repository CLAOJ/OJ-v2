import type { Metadata } from 'next';
import { pageMetadata } from '@/lib/seo';

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; username: string }>;
}): Promise<Metadata> {
  const { locale, username } = await params;
  return pageMetadata(locale, 'userBlog', `/user/${username}/blog`, { username });
}

export default function Layout({ children }: { children: React.ReactNode }) {
  return children;
}