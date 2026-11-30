/**
 * Person JSON-LD Component
 * Adds structured data for user profile pages using Person schema
 */

import JsonLd from './JsonLd';
import type { UserDetail } from '@/types';
import { SITE_URL } from '@/lib/seo';

interface PersonJsonLdProps {
  user: UserDetail;
}

export function personJsonLd(user: UserDetail) {
  return {
    '@context': 'https://schema.org',
    '@type': 'Person',
    name: user.display_name || user.username,
    alternateName: user.username,
    url: `${SITE_URL}/user/${encodeURIComponent(user.username)}`,
    description: user.about || `Profile of competitive programmer ${user.username} on CLAOJ`,
    memberSince: user.date_joined,
    award: user.rating ? `${user.rating} rating` : undefined,
    knowsAbout: ['competitive programming', 'algorithms', 'problem solving', 'computer science'],
    image: {
      '@type': 'ImageObject',
      url: user.avatar_url.replace(/([?&])s=\d+/, '$1s=400'),
    },
  };
}

export default function PersonJsonLd({ user }: PersonJsonLdProps) {
  return <JsonLd data={personJsonLd(user)} />;
}