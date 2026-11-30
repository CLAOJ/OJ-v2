/**
 * Contest JSON-LD Component
 * Adds structured data for contest pages using Event schema
 */

import JsonLd from './JsonLd';
import type { ContestDetail } from '@/types';
import { SITE_URL } from '@/lib/seo';

interface ContestJsonLdProps {
  contest: ContestDetail;
}

export function contestJsonLd(contest: ContestDetail) {
  return {
    '@context': 'https://schema.org',
    '@type': 'Event',
    name: contest.name,
    description: contest.summary || contest.description || `Participate in ${contest.name} on CLAOJ`,
    startDate: contest.start_time,
    endDate: contest.end_time,
    eventStatus: 'https://schema.org/EventScheduled',
    eventAttendanceMode: 'https://schema.org/OnlineEventAttendanceMode',
    url: `${SITE_URL}/contest/${contest.key}`,
    organizer: {
      '@type': 'Organization',
      name: 'CLAOJ',
      url: SITE_URL,
    },
    performer: {
      '@type': 'Organization',
      name: 'CLAOJ',
    },
    keywords: [
      'competitive programming',
      'contest',
      contest.format || 'ICPC',
      contest.is_rated ? 'rated' : 'unrated',
    ].join(', '),
  };
}

export default function ContestJsonLd({ contest }: ContestJsonLdProps) {
  return <JsonLd data={contestJsonLd(contest)} />;
}