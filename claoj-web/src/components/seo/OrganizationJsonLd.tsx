/**
 * Organization JSON-LD Component
 * Adds structured data for the CLAOJ organization using Organization schema
 */

import JsonLd from './JsonLd';
import { SITE_URL } from '@/lib/seo';

export default function OrganizationJsonLd() {
  const organizationData = {
    '@context': 'https://schema.org',
    '@type': 'Organization',
    name: 'CLAOJ',
    url: SITE_URL,
    logo: {
      '@type': 'ImageObject',
      url: `${SITE_URL}/static/icons/og_img.png`,
      width: 1200,
      height: 630,
    },
    sameAs: [
      'https://github.com/claoj',
    ],
    description: 'Hệ thống chấm bài tự động CLAOJ, nơi học sinh rèn luyện Tin học cho các kỳ thi HSG, Tin học trẻ, Olympic 30/4.',
  };

  return <JsonLd data={organizationData} />;
}
