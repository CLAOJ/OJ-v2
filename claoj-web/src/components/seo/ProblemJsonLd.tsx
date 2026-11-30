/**
 * Problem JSON-LD
 * Adds structured data for problem pages using LearningResource schema
 */

import JsonLd from './JsonLd';
import type { ProblemDetail } from '@/types';
import { SITE_URL } from '@/lib/seo';

interface ProblemJsonLdProps {
  problem: ProblemDetail;
}

// A problem is an exercise with a name, a page, and the topics it teaches. It is
// not an app: the old SoftwareApplication/offers/aggregateRating shape claimed a
// rating from the AC rate, which is not a rating.
export function problemJsonLd(problem: ProblemDetail) {
  const types = (problem.types ?? []).map((t) => t.name);
  const authors = problem.authors ?? [];

  return {
    '@context': 'https://schema.org',
    '@type': 'LearningResource',
    name: `${problem.code}: ${problem.name}`,
    url: `${SITE_URL}/problem/${problem.code}`,
    inLanguage: 'vi',
    learningResourceType: 'Exercise',
    isAccessibleForFree: true,
    provider: { '@type': 'Organization', name: 'CLAOJ', url: SITE_URL },
    ...(types.length > 0 ? { teaches: types, keywords: types } : {}),
    ...(authors.length > 0
      ? {
          author: authors.map((a) => ({
            '@type': 'Person',
            name: a.username,
            url: `${SITE_URL}/user/${encodeURIComponent(a.username)}`,
          })),
        }
      : {}),
  };
}

export default function ProblemJsonLd({ problem }: ProblemJsonLdProps) {
  return <JsonLd data={problemJsonLd(problem)} />;
}