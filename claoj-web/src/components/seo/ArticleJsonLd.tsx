/**
 * Article JSON-LD Component
 * Adds structured data for blog post pages using BlogPosting schema
 */

import JsonLd from './JsonLd';
import type { BlogPostDetail } from '@/types';
import { SITE_URL } from '@/lib/seo';

interface ArticleJsonLdProps {
  article: BlogPostDetail;
}

export function articleJsonLd(article: BlogPostDetail) {
  const url = `${SITE_URL}/post/${article.id}-${article.slug}`;

  return {
    '@context': 'https://schema.org',
    '@type': 'BlogPosting',
    headline: article.title,
    description: article.summary || article.content.slice(0, 200) + '...',
    datePublished: article.publish_on,
    author: article.authors.map((a) => ({
      '@type': 'Person',
      name: a.username,
      url: `${SITE_URL}/user/${encodeURIComponent(a.username)}`,
    })),
    publisher: {
      '@type': 'Organization',
      name: 'CLAOJ',
      logo: {
        '@type': 'ImageObject',
        url: `${SITE_URL}/static/icons/og_img.png`,
      },
    },
    url,
    mainEntityOfPage: {
      '@type': 'WebPage',
      '@id': url,
    },
    keywords: 'competitive programming, algorithms, blog, tutorial',
    wordCount: article.content.length,
  };
}

export default function ArticleJsonLd({ article }: ArticleJsonLdProps) {
  return <JsonLd data={articleJsonLd(article)} />;
}