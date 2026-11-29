import { cache } from 'react';
import { NextIntlClientProvider } from 'next-intl';
import { getLocale } from 'next-intl/server';
import { messagesFor } from '@/i18n/scope';
import type { Metadata } from 'next';
import type { BlogPostDetail } from '@/types';
import BlogPageContent from './BlogPageContent';
import { ArticleJsonLd } from '@/components/seo';
import { parseLeadingId } from '@/utils/route';
import { fetchPublic, notFoundForGuest } from '@/lib/serverFetch';

const SITE_URL = process.env.SITE_URL || 'https://claoj.edu.vn';

// Fetch blog post data for metadata (server-side)
// cache(): generateMetadata and the page share one backend call per request.
// Anonymous on purpose (public data only); the client refetches the
// visitor's own view on mount.
const fetchBlogPost = cache((id: string) => fetchPublic<BlogPostDetail>(`/blog/${id}`));

export async function generateMetadata({
  params,
}: {
  params: Promise<{ locale: string; slug: string }>;
}): Promise<Metadata> {
  const { locale, slug } = await params;
  const id = parseLeadingId(slug);

  // Try to fetch blog post data
  const { data: post, missing } = await fetchBlogPost(id);
  await notFoundForGuest(missing);

  if (post) {
    const title = post.title;
    const description = post.summary || post.content.slice(0, 200) + '...';
    const authorNames = post.authors?.map((a: { username: string }) => a.username).join(', ') || 'CLAOJ';
    const canonical = `${SITE_URL}/post/${post.id}-${post.slug}`;

    return {
      title,
      description,
      alternates: { canonical },
      openGraph: {
        title,
        description,
        type: 'article',
        publishedTime: post.publish_on,
        authors: authorNames ? [`@${authorNames}`] : [],
        locale: locale === 'vi' ? 'vi_VN' : 'en_US',
        url: `${SITE_URL}/post/${slug}`,
        siteName: 'CLAOJ',
      },
    };
  }

  return {
    title: `Blog Post`,
    description: 'Competitive programming blog post on CLAOJ',
  };
}

export default async function BlogPage({
  params,
}: {
  params: Promise<{ locale: string; slug: string }>;
}) {
  const { locale } = await params;
  const messages = await messagesFor(locale);
  const { slug } = await params;
  const id = parseLeadingId(slug);

  // Fetch blog post data for JSON-LD
  const { data: post, missing } = await fetchBlogPost(id);
  await notFoundForGuest(missing);

  return (
    <NextIntlClientProvider locale={locale} messages={messages}>
      {post && <ArticleJsonLd article={post} />}
      <BlogPageContent params={params} initial={post} />
    </NextIntlClientProvider>
  );
}
